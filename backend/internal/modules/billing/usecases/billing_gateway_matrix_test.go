package usecases_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/config"
	infracrypto "github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/database"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/storages"
	"github.com/hikuga/sewerp/backend/internal/integration/sumopod"
	assetentities "github.com/hikuga/sewerp/backend/internal/modules/assets/entities"
	assetrepo "github.com/hikuga/sewerp/backend/internal/modules/assets/repositories"
	"github.com/hikuga/sewerp/backend/internal/modules/billing/entities"
	bilrepo "github.com/hikuga/sewerp/backend/internal/modules/billing/repositories"
	billingusecase "github.com/hikuga/sewerp/backend/internal/modules/billing/usecases"
	notifuc "github.com/hikuga/sewerp/backend/internal/modules/notifications/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

// ---------------------------------------------------------------------------
// Shared test environment
//
// Semua test usecase memakai REPOSITORY BUN REAL di atas DB test (shared &
// persisten — setiap row yang dibuat wajib dibersihkan via t.Cleanup) dan
// REAL sumopod.Client yang menunjuk ke httptest upstream. Tidak ada interface
// fake: variasi skenario gateway murni lewat respons HTTP yang di-canned
// oleh billingGatewayStub.
// ---------------------------------------------------------------------------

// billingGatewayStub mengonfigurasi respons canned dari upstream Sumopod
// palsu. Usecase diuji melalui sumopod.Client asli, sehingga 401/500/JSON
// rusak/timeout/connection refused semuanya diproduksi di batas HTTP.
type billingGatewayStub struct {
	mu           sync.Mutex
	createStatus int
	createBody   string
	statusStatus int
	statusBody   string

	createSleep time.Duration
	statusSleep time.Duration

	createCalls atomic.Int32
	statusCalls atomic.Int32

	capturedMu      sync.Mutex
	lastCreateReq   *sumopod.CreatePaymentRequest
	lastIdempotency string
	lastStatusID    string
}

func (s *billingGatewayStub) setCreate(status int, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.createStatus, s.createBody = status, body
}

func (s *billingGatewayStub) setStatus(status int, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.statusStatus, s.statusBody = status, body
}

func (s *billingGatewayStub) setCreateSleep(d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.createSleep = d
}

func (s *billingGatewayStub) lastCreate() (*sumopod.CreatePaymentRequest, string, string) {
	s.capturedMu.Lock()
	defer s.capturedMu.Unlock()
	return s.lastCreateReq, s.lastIdempotency, s.lastStatusID
}

func (s *billingGatewayStub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/api/v1/payments":
		s.createCalls.Add(1)
		var req sumopod.CreatePaymentRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		s.capturedMu.Lock()
		s.lastCreateReq = &req
		s.lastIdempotency = r.Header.Get("Idempotency-Key")
		s.capturedMu.Unlock()
		s.mu.Lock()
		status, body, sleep := s.createStatus, s.createBody, s.createSleep
		s.mu.Unlock()
		if sleep > 0 {
			time.Sleep(sleep)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/v1/payments/"):
		s.statusCalls.Add(1)
		s.capturedMu.Lock()
		s.lastStatusID = strings.TrimPrefix(r.URL.Path, "/api/v1/payments/")
		s.capturedMu.Unlock()
		s.mu.Lock()
		status, body, sleep := s.statusStatus, s.statusBody, s.statusSleep
		s.mu.Unlock()
		if sleep > 0 {
			time.Sleep(sleep)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	default:
		// Halaman payment-link yang di-fetch FetchQRSVGFromPaymentLink /
		// FetchStatusFromPaymentLink selalu 404 supaya helper best-effort itu
		// mengembalikan "" tanpa keluar dari proses test.
		http.NotFound(w, r)
	}
}

type billingTestEnv struct {
	db        *bun.DB
	repo      bilrepo.BillingRepository
	assetRepo assetrepo.AssetRepository
	envelope  infracrypto.EnvelopeCrypto
	cfg       config.Config
	uc        billingusecase.BillingUsecase
	client    sumopod.Client
	gw        *billingGatewayStub
	srv       *httptest.Server
}

// newBillingTestUC membangun lingkungan test lengkap: DB Bun real (migrasi
// dijalankan), repository billing & asset real, dan sumopod.Client real yang
// menunjuk ke httptest upstream. Konfigurasi dipaksa sandbox agar guard prod
// tidak menghalangi skenario positif.
func newBillingTestUC(t *testing.T) billingTestEnv {
	t.Helper()
	_ = godotenv.Load("../../.env")
	_ = os.Setenv("APP_ENV", "test")
	if os.Getenv("DATABASE_URL") == "" {
		_ = os.Setenv("DATABASE_URL", "postgres://sewerp:sewerp_dev_password@127.0.0.1:5433/sewerp?sslmode=disable")
	}
	if os.Getenv("APP_KEK_V1") == "" {
		_ = os.Setenv("APP_KEK_V1", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	}
	if os.Getenv("APP_ACTIVE_KEK_VERSION") == "" {
		_ = os.Setenv("APP_ACTIVE_KEK_VERSION", "1")
	}
	if os.Getenv("APP_BLIND_INDEX_SECRET") == "" {
		_ = os.Setenv("APP_BLIND_INDEX_SECRET", "ZmVkY2JhOTg3NjU0MzIxMGZlZGNiYTk4NzY1NDMyMTA=")
	}

	cfg, err := config.Load()
	require.NoError(t, err)
	cfg.SumopodEnv = "sandbox"
	cfg.SumopodProdReady = false
	cfg.SumopodBaseURL = "https://api-pay-sandbox.sumopod.com"
	cfg.SumopodAPIKey = "sk_test_key"
	cfg.SumopodWebhookSecret = "whsec_test_secret"

	db, err := database.NewBunDB(cfg.DatabaseURL, cfg.DBPool())
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, database.MigrateUp(context.Background(), db))

	envelope, err := infracrypto.NewEnvelopeCrypto(cfg.KEKs, cfg.ActiveKEKVer)
	require.NoError(t, err)

	gw := &billingGatewayStub{}
	srv := httptest.NewServer(gw)
	t.Cleanup(srv.Close)

	client, err := sumopod.NewClient(srv.URL, "sk_live_test", 3*time.Second)
	require.NoError(t, err)

	repo := bilrepo.NewBillingRepository(db)
	assetRepo := assetrepo.NewAssetRepository(db)
	uc := billingusecase.NewBillingUsecase(repo, assetRepo, storages.Manager{}, envelope, cfg.BlindIndexKey, cfg, client, notifuc.NotificationUsecase{}, billingusecase.BillingOptions{EnableSumopod: true})

	env := billingTestEnv{db: db, repo: repo, assetRepo: assetRepo, envelope: envelope, cfg: cfg, uc: uc, client: client, gw: gw, srv: srv}
	// Respons create default: pending, payment_id unik per test, dan link
	// menunjuk ke stub itu sendiri agar fetch QR SVG tetap hermetik.
	env.cannedCreate(env.uniqueQrisID(t), "pending")
	return env
}

// rebuildUC menyusun ulang usecase dari cfg yang sudah dimutasi test.
func (e billingTestEnv) rebuildUC() billingTestEnv {
	e.uc = billingusecase.NewBillingUsecase(e.repo, e.assetRepo, storages.Manager{}, e.envelope, e.cfg.BlindIndexKey, e.cfg, e.client, notifuc.NotificationUsecase{}, billingusecase.BillingOptions{EnableSumopod: true})
	return e
}

// uniqueQrisID menghasilkan qris_payment_id unik (kolom billing.payments.
// qris_payment_id UNIQUE dan DB ini persisten).
func (e billingTestEnv) uniqueQrisID(t *testing.T) string {
	t.Helper()
	id, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	return "sumo_pay_" + id.String()[:13]
}

// cannedCreate mengatur respons POST /api/v1/payments: payment_id & status
// canned, payment_link_url menunjuk balik ke stub (404 → tanpa QR SVG).
func (e billingTestEnv) cannedCreate(paymentID, status string) {
	body := fmt.Sprintf(`{"payment_id":%q,"order_id":"ORD-1","amount":100000,`+
		`"payment_link_url":%q,"status":%q,"expires_at":%q}`,
		paymentID, e.srv.URL+"/qris/"+paymentID, status,
		time.Now().UTC().Add(2*time.Hour).Format(time.RFC3339))
	e.gw.setCreate(http.StatusOK, body)
}

// insertRow inserts a single row using a map model (Bun's Value() requires a
// model/table, which TableExpr alone does not set).
func (e billingTestEnv) insertRow(ctx context.Context, table string, values map[string]any) error {
	_, err := e.db.NewInsert().Model(&values).TableExpr(table).Exec(ctx)
	return err
}

// seedOrder menyisipkan customer + order minimal (FK orders.customer_id
// RESTRICT ke crm.customers). Cleanup: payments → order → customer.
func (e billingTestEnv) seedOrder(t *testing.T, totalAmount int64) uuid.UUID {
	t.Helper()
	ctx := context.Background()

	custID, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	err = e.insertRow(ctx, "crm.customers", map[string]any{
		"id":                custID,
		"code":              "C-" + custID.String()[24:],
		"name":              "Billing UC Test Customer",
		"category":          "b2b",
		"status":            "active",
		"phone_enc":         "enc",
		"phone_blind_index": custID.String(),
		"encrypted_dek":     "dek",
		"kek_version":       1,
	})
	require.NoError(t, err)

	ordID, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	err = e.insertRow(ctx, "ordering.orders", map[string]any{
		"id":                     ordID,
		"order_number":           "ORD" + ordID.String()[24:36],
		"customer_id":            custID,
		"customer_name_snapshot": "Billing UC Test Customer",
		"status":                 "confirmed",
		"payment_status":         "unpaid",
		"total_amount":           totalAmount,
		"dp_target_amount":       totalAmount / 2,
		"paid_amount":            0,
		"deadline":               "2026-12-31",
	})
	require.NoError(t, err)

	t.Cleanup(func() {
		_, _ = e.db.NewDelete().TableExpr("billing.payments").Where("order_id = ?", ordID).Exec(ctx)
		_, _ = e.db.NewDelete().TableExpr("ordering.orders").Where("id = ?", ordID).Exec(ctx)
		_, _ = e.db.NewDelete().TableExpr("crm.customers").Where("id = ?", custID).Exec(ctx)
	})
	return ordID
}

// seedGateway menyisipkan satu baris billing.payment_gateways dan
// mendaftarkan penghapusannya.
func (e billingTestEnv) seedGateway(t *testing.T, name, provider, channelType, status, environment string) uuid.UUID {
	t.Helper()
	id, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	_, err = e.db.NewInsert().TableExpr("billing.payment_gateways").Model(&map[string]any{
		"id":            id,
		"name":          name,
		"provider":      provider,
		"channel_type":  channelType,
		"status":        status,
		"environment":   environment,
		"fee_type":      "none",
		"encrypted_dek": "dek",
		"kek_version":   1,
	}).Exec(context.Background())
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = e.db.NewDelete().TableExpr("billing.payment_gateways").Where("id = ?", id).Exec(context.Background())
	})
	return id
}

// seedActiveGateway memastikan channel punya gateway aktif milik test ini
// (DB shared mungkin sudah berisi seed, tapi test harus self-contained).
func (e billingTestEnv) seedActiveGateway(t *testing.T, channelType string) uuid.UUID {
	t.Helper()
	id, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	return e.seedGateway(t, "GW-"+id.String()[:8], "Internal Kasir", channelType, "active", "sandbox")
}

// seedProofAsset menyisipkan upload key + asset bukti pembayaran valid
// (mime image/webp — satu-satunya mime gambar yang diterima constraint DB
// dan usecase). Cleanup: asset dulu (FK payments.proof_asset_id RESTRICT),
// lalu upload key.
func (e billingTestEnv) seedProofAsset(t *testing.T, purpose assetentities.AssetPurpose, mimeType string) uuid.UUID {
	t.Helper()
	ctx := context.Background()

	keyID, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	err = e.insertRow(ctx, "supporting.asset_upload_keys", map[string]any{
		"id":                  keyID,
		"key_hash":            "hash-" + keyID.String(),
		"purpose":             string(assetentities.PurposePaymentProof),
		"declared_file_name":  "slip.png",
		"declared_mime_type":  "image/png",
		"declared_size_bytes": 1024,
		"status":              "used",
		"expires_at":          time.Now().UTC().Add(time.Hour),
		"used_at":             time.Now().UTC(),
	})
	require.NoError(t, err)

	assetID, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	checksum := strings.Repeat("ab", 32) // CHAR(64)
	err = e.insertRow(ctx, "supporting.assets", map[string]any{
		"id":                assetID,
		"purpose":           string(purpose),
		"storage_provider":  "local",
		"storage_key":       "test/" + assetID.String() + ".webp",
		"file_name":         "slip.webp",
		"original_name_enc": "enc",
		"mime_type":         mimeType,
		"size_bytes":        1024,
		"sha256_checksum":   checksum,
		"encrypted_dek":     "dek",
		"kek_version":       1,
		"upload_key_id":     keyID,
	})
	require.NoError(t, err)

	t.Cleanup(func() {
		_, _ = e.db.NewDelete().TableExpr("supporting.assets").Where("id = ?", assetID).Exec(ctx)
		_, _ = e.db.NewDelete().TableExpr("supporting.asset_upload_keys").Where("id = ?", keyID).Exec(ctx)
	})
	return assetID
}

// deactivateChannel mematikan SEMUA gateway aktif untuk channel tertentu
// (termasuk seed persisten) dan mengembalikan status aslinya di cleanup —
// test berjalan sekuensial dalam satu package sehingga aman.
func (e billingTestEnv) deactivateChannel(t *testing.T, channelType string) {
	t.Helper()
	type gwRow struct {
		ID     uuid.UUID `bun:"id"`
		Status string    `bun:"status"`
	}
	var rows []gwRow
	err := e.db.NewSelect().TableExpr("billing.payment_gateways").
		Column("id", "status").
		Where("channel_type = ? AND status = 'active'", channelType).
		Scan(context.Background(), &rows)
	require.NoError(t, err)
	if len(rows) == 0 {
		return
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	_, err = e.db.NewUpdate().TableExpr("billing.payment_gateways").
		Set("status = 'inactive'").
		Where("id IN (?)", bun.In(ids)).
		Exec(context.Background())
	require.NoError(t, err)
	t.Cleanup(func() {
		for _, r := range rows {
			_, _ = e.db.NewUpdate().TableExpr("billing.payment_gateways").
				Set("status = ?", r.Status).
				Where("id = ?", r.ID).
				Exec(context.Background())
		}
	})
}

// setStatus mengatur respons GET /api/v1/payments/:id.
func (e billingTestEnv) setStatus(status int, body string) { e.gw.setStatus(status, body) }

// paymentCount menghitung baris payment yang tersimpan untuk sebuah order.
func (e billingTestEnv) paymentCount(t *testing.T, orderID uuid.UUID) int32 {
	t.Helper()
	cnt, err := e.db.NewSelect().TableExpr("billing.payments").
		Where("order_id = ?", orderID).
		Count(context.Background())
	require.NoError(t, err)
	return int32(cnt)
}

// ---------------------------------------------------------------------------
// Sumopod HTTP client layer (real client against httptest upstream)
// ---------------------------------------------------------------------------

func sumopodServer(t *testing.T, status int, body string, capture *map[string]string) (sumopod.Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if capture != nil {
			(*capture)["api_key"] = r.Header.Get("X-Api-Key")
			(*capture)["idempotency"] = r.Header.Get("Idempotency-Key")
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	client, err := sumopod.NewClient(srv.URL, "sk_live_test", 5*time.Second)
	require.NoError(t, err)
	return client, srv
}

func TestSumopodClientCreatePaymentPositive(t *testing.T) {
	capture := map[string]string{}
	client, _ := sumopodServer(t, http.StatusOK, `{
		"payment_id":"sumo_pay_001","order_id":"ORD-1","amount":100000,
		"payment_link_url":"https://pay.sumopod.com/qris/001",
		"status":"pending","expires_at":"2026-12-10T12:00:00Z"}`, &capture)

	resp, err := client.CreatePayment(context.Background(), sumopod.CreatePaymentRequest{
		OrderID: "ORD-1", Amount: 100_000, Currency: "IDR",
		PaymentMethodTypeCode: "QRIS",
	}, "idem-key-123")
	require.NoError(t, err)
	require.Equal(t, "sumo_pay_001", resp.PaymentID)
	require.Equal(t, "pending", resp.Status)
	require.Equal(t, "https://pay.sumopod.com/qris/001", resp.PaymentLinkURL)
	// Positive: credentials & idempotency propagate to the gateway
	require.Equal(t, "sk_live_test", capture["api_key"])
	require.Equal(t, "idem-key-123", capture["idempotency"])
}

func TestSumopodClientCreatePaymentUpstream401(t *testing.T) {
	client, _ := sumopodServer(t, http.StatusUnauthorized, `{"message":"invalid api key"}`, nil)
	_, err := client.CreatePayment(context.Background(), sumopod.CreatePaymentRequest{}, "")
	require.Error(t, err)
	var upErr *sumopod.UpstreamError
	require.True(t, errors.As(err, &upErr), "want UpstreamError, got %v", err)
	require.Equal(t, http.StatusUnauthorized, upErr.StatusCode)
	require.Contains(t, upErr.Message, "invalid api key")
	require.Contains(t, err.Error(), "401")
}

func TestSumopodClientCreatePaymentUpstream500MessageTruncated(t *testing.T) {
	longMsg := strings.Repeat("x", 500)
	client, _ := sumopodServer(t, http.StatusInternalServerError, `{"message":"`+longMsg+`"}`, nil)
	_, err := client.CreatePayment(context.Background(), sumopod.CreatePaymentRequest{}, "")
	require.Error(t, err)
	var upErr *sumopod.UpstreamError
	require.True(t, errors.As(err, &upErr))
	require.Equal(t, 500, upErr.StatusCode)
	// Truncation happens on the rendered error string (prefix ~29 chars + max 300).
	require.NotContains(t, err.Error(), strings.Repeat("x", 301), "oversized gateway message must be truncated")
	require.Contains(t, err.Error(), strings.Repeat("x", 300))
	require.LessOrEqual(t, len(err.Error()), 330)
}

func TestSumopodClientCreatePaymentConnectionRefused(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	srv.Close() // port no longer listening
	client, err := sumopod.NewClient(srv.URL, "", 5*time.Second)
	require.NoError(t, err)
	_, err = client.CreatePayment(context.Background(), sumopod.CreatePaymentRequest{}, "")
	require.Error(t, err)
	require.NotErrorIs(t, err, &sumopod.UpstreamError{})
}

func TestSumopodClientCreatePaymentTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"payment_id":"p"}`))
	}))
	t.Cleanup(srv.Close)
	client, err := sumopod.NewClient(srv.URL, "", 100*time.Millisecond)
	require.NoError(t, err)
	_, err = client.CreatePayment(context.Background(), sumopod.CreatePaymentRequest{}, "")
	require.Error(t, err, "slow upstream must hit the client timeout")
}

func TestSumopodClientCreatePaymentMalformedJSON(t *testing.T) {
	client, _ := sumopodServer(t, http.StatusOK, `<html>not json</html>`, nil)
	_, err := client.CreatePayment(context.Background(), sumopod.CreatePaymentRequest{}, "")
	require.Error(t, err)
	require.Contains(t, err.Error(), "decode sumopod response")
}

func TestSumopodClientCreatePaymentNoAPIKeyHeader(t *testing.T) {
	capture := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capture["api_key"] = r.Header.Get("X-Api-Key")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"payment_id":"p"}`))
	}))
	t.Cleanup(srv.Close)
	client, err := sumopod.NewClient(srv.URL, "", 5*time.Second)
	require.NoError(t, err)
	_, err = client.CreatePayment(context.Background(), sumopod.CreatePaymentRequest{}, "")
	require.NoError(t, err)
	require.Empty(t, capture["api_key"], "empty API key must not be sent as header")
}

func TestSumopodClientGetPaymentStatusPositive(t *testing.T) {
	client, _ := sumopodServer(t, http.StatusOK, `{"payment_id":"p1","status":"paid"}`, nil)
	resp, err := client.GetPaymentStatus(context.Background(), "p1")
	require.NoError(t, err)
	require.Equal(t, "paid", resp.Status)
}

// ---------------------------------------------------------------------------
// Usecase: CreateSumopodQRISPayment (positif & negatif, semua method code)
// ---------------------------------------------------------------------------

func TestCreateSumopodQRISPositiveAllMethodCodes(t *testing.T) {
	tests := []struct {
		code     entities.SumopodQrisMethodCode
		amount   int64
		fee      int64
		net      int64
		wantCode string
	}{
		{entities.QRISStandard, 100_000, 1000, 99_000, "QRIS"},        // 0.7% + 300
		{entities.QRISInstant, 100_000, 1800, 98_200, "QRIS_INSTANT"}, // 1.5% + 300
		{entities.QRISStandard, 5_000, 335, 4_665, "QRIS"},            // 35 + 300
		{entities.QRISStandard, 10_000, 370, 9_630, "QRIS"},           // 70 + 300
	}
	for _, tc := range tests {
		t.Run(tc.wantCode, func(t *testing.T) {
			env := newBillingTestUC(t)
			ordID := env.seedOrder(t, 10_000_000)
			qrisID := env.uniqueQrisID(t)
			env.cannedCreate(qrisID, "pending")

			p, err := env.uc.CreateSumopodQRISPayment(context.Background(), billingusecase.CreateQRISInput{
				OrderID: ordID, Amount: tc.amount, Currency: "IDR", ExpiresInHours: 2,
				PaymentMethodTypeCode: tc.code, IdempotencyKey: "idem-1",
			})
			require.NoError(t, err)
			require.Equal(t, "Sumopod", p.GatewayName)
			require.Equal(t, entities.MethodQRIS, p.PaymentMethod)
			require.Equal(t, tc.amount, p.Amount)
			require.Equal(t, tc.amount, p.GrossAmount)
			require.Equal(t, tc.fee, p.GatewayFee)
			require.Equal(t, tc.net, p.NetAmount)
			require.Equal(t, tc.wantCode, p.QRISMethodCode)
			require.NotNil(t, p.QRISStatus)
			require.Equal(t, entities.QRISStatusPending, *p.QRISStatus)
			require.Equal(t, env.srv.URL+"/qris/"+qrisID, p.PaymentLinkURL)
			require.NotEmpty(t, p.PaymentLinkURLEnc, "payment link must be encrypted at rest")

			// The usecase must forward the right values to the gateway client.
			// order_id upstream = UUID v7 BARU, BUKAN ID order internal.
			createReq, idem, _ := env.gw.lastCreate()
			require.NotNil(t, createReq)
			upstreamOID, err := uuid.Parse(createReq.OrderID)
			require.NoError(t, err, "upstream order_id must be a valid UUID")
			require.NotEqual(t, ordID, upstreamOID, "upstream order_id must NOT be the internal order id")
			require.Equal(t, "IDR", createReq.Currency)
			require.Equal(t, "idem-1", idem)
			require.Equal(t, int32(1), env.paymentCount(t, ordID), "payment must be persisted")
		})
	}
}

func TestCreateSumopodQRISNegativeAmountBounds(t *testing.T) {
	env := newBillingTestUC(t)

	ordID, _ := sharedentities.NewUUIDv7()
	for _, amount := range []int64{0, 1, 999, 10_000_001, 50_000_000} {
		_, err := env.uc.CreateSumopodQRISPayment(context.Background(), billingusecase.CreateQRISInput{
			OrderID: ordID, Amount: amount, ExpiresInHours: 1, PaymentMethodTypeCode: entities.QRISStandard,
		})
		require.ErrorIs(t, err, sharedentities.ErrValidation, "amount %d must be rejected", amount)
		require.Contains(t, err.Error(), "Rp 1.000")
	}
	require.Zero(t, env.gw.statusCalls.Load())
}

func TestCreateSumopodQRISNegativeProdGuard(t *testing.T) {
	env := newBillingTestUC(t)
	env.cfg.SumopodProdReady = true // production ready but still pointing to sandbox
	env = env.rebuildUC()

	ordID, _ := sharedentities.NewUUIDv7()
	_, err := env.uc.CreateSumopodQRISPayment(context.Background(), billingusecase.CreateQRISInput{
		OrderID: ordID, Amount: 100_000, ExpiresInHours: 1, PaymentMethodTypeCode: entities.QRISStandard,
	})
	require.ErrorIs(t, err, sharedentities.ErrPreconditionFailed)
	require.Contains(t, err.Error(), "Production")
}

func TestCreateSumopodQRISNegativeNilClient(t *testing.T) {
	env := newBillingTestUC(t)
	uc := billingusecase.NewBillingUsecase(env.repo, env.assetRepo, storages.Manager{}, env.envelope, env.cfg.BlindIndexKey, env.cfg, sumopod.Client{}, notifuc.NotificationUsecase{}, billingusecase.BillingOptions{})
	ordID, _ := sharedentities.NewUUIDv7()
	_, err := uc.CreateSumopodQRISPayment(context.Background(), billingusecase.CreateQRISInput{
		OrderID: ordID, Amount: 100_000, ExpiresInHours: 1,
	})
	require.ErrorIs(t, err, sharedentities.ErrPreconditionFailed)
}

func TestCreateSumopodQRISNegativeUpstreamErrorsBecomeBadGateway(t *testing.T) {
	tests := []struct {
		name string
		set  func(t *testing.T, env billingTestEnv) billingusecase.BillingUsecase
	}{
		{"upstream_401", func(t *testing.T, env billingTestEnv) billingusecase.BillingUsecase {
			env.gw.setCreate(http.StatusUnauthorized, `{"message":"invalid api key"}`)
			return env.uc
		}},
		{"upstream_500", func(t *testing.T, env billingTestEnv) billingusecase.BillingUsecase {
			env.gw.setCreate(http.StatusInternalServerError, `{"message":"internal gateway error"}`)
			return env.uc
		}},
		{"network_down", func(t *testing.T, env billingTestEnv) billingusecase.BillingUsecase {
			env.srv.Close() // connection refused
			return env.uc
		}},
		{"timeout", func(t *testing.T, env billingTestEnv) billingusecase.BillingUsecase {
			env.gw.setCreateSleep(400 * time.Millisecond)
			slowClient, err := sumopod.NewClient(env.srv.URL, "sk_test", 100*time.Millisecond)
			require.NoError(t, err)
			return billingusecase.NewBillingUsecase(env.repo, env.assetRepo, storages.Manager{}, env.envelope, env.cfg.BlindIndexKey, env.cfg, slowClient, notifuc.NotificationUsecase{}, billingusecase.BillingOptions{EnableSumopod: true})
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			env := newBillingTestUC(t)
			uc := tc.set(t, env)
			ordID, _ := sharedentities.NewUUIDv7()
			_, err := uc.CreateSumopodQRISPayment(context.Background(), billingusecase.CreateQRISInput{
				OrderID: ordID, Amount: 100_000, ExpiresInHours: 1,
			})
			require.ErrorIs(t, err, sharedentities.ErrBadGateway)
			require.Contains(t, err.Error(), "sumopod create payment")
			require.Zero(t, env.paymentCount(t, ordID), "failed gateway call must not persist a payment")
		})
	}
}

// ---------------------------------------------------------------------------
// Usecase: GetSumopodQRISStatus (sinkronisasi status dari upstream)
// ---------------------------------------------------------------------------

func TestGetQRISStatusPositiveSyncsPendingToPaid(t *testing.T) {
	env := newBillingTestUC(t)
	ordID := env.seedOrder(t, 1_000_000)
	qrisID := env.uniqueQrisID(t)
	env.cannedCreate(qrisID, "pending")

	_, err := env.uc.CreateSumopodQRISPayment(context.Background(), billingusecase.CreateQRISInput{
		OrderID: ordID, Amount: 100_000, ExpiresInHours: 2,
	})
	require.NoError(t, err)

	env.setStatus(http.StatusOK, `{"payment_id":"`+qrisID+`","status":"paid"}`)
	updated, err := env.uc.GetSumopodQRISStatus(context.Background(), qrisID)
	require.NoError(t, err)
	require.NotNil(t, updated.QRISStatus)
	require.Equal(t, entities.QRISStatusPaid, *updated.QRISStatus)

	// Status write harus persisten (dan paid memverifikasi payment).
	persisted, err := env.repo.FindPaymentByQRISID(context.Background(), qrisID)
	require.NoError(t, err)
	require.Equal(t, entities.QRISStatusPaid, *persisted.QRISStatus)
	require.Equal(t, entities.StatusVerified, persisted.Status)
}

func TestGetQRISStatusPositiveRemoteFailureFallsBackToLocal(t *testing.T) {
	env := newBillingTestUC(t)
	ordID := env.seedOrder(t, 1_000_000)
	qrisID := env.uniqueQrisID(t)
	env.cannedCreate(qrisID, "pending")

	_, err := env.uc.CreateSumopodQRISPayment(context.Background(), billingusecase.CreateQRISInput{
		OrderID: ordID, Amount: 100_000, ExpiresInHours: 2,
	})
	require.NoError(t, err)

	env.setStatus(http.StatusInternalServerError, `{"message":"gateway unreachable"}`)
	p, err := env.uc.GetSumopodQRISStatus(context.Background(), qrisID)
	require.NoError(t, err, "upstream failure must not break the status endpoint")
	require.NotNil(t, p.QRISStatus)
	require.Equal(t, entities.QRISStatusPending, *p.QRISStatus)

	// Tidak ada status write ketika upstream gagal.
	persisted, err := env.repo.FindPaymentByQRISID(context.Background(), qrisID)
	require.NoError(t, err)
	require.Equal(t, entities.QRISStatusPending, *persisted.QRISStatus)
	require.Equal(t, int32(1), env.gw.statusCalls.Load())
}

func TestGetQRISStatusNegativeUnknownPayment(t *testing.T) {
	env := newBillingTestUC(t)
	_, err := env.uc.GetSumopodQRISStatus(context.Background(), "does_not_exist")
	require.ErrorIs(t, err, sharedentities.ErrNotFound)
}

func TestGetQRISStatusSkipsUpstreamWhenNotPending(t *testing.T) {
	env := newBillingTestUC(t)
	ordID := env.seedOrder(t, 1_000_000)
	qrisID := env.uniqueQrisID(t)
	env.cannedCreate(qrisID, "paid")

	_, err := env.uc.CreateSumopodQRISPayment(context.Background(), billingusecase.CreateQRISInput{
		OrderID: ordID, Amount: 100_000, ExpiresInHours: 2,
	})
	require.NoError(t, err)

	_, err = env.uc.GetSumopodQRISStatus(context.Background(), qrisID)
	require.NoError(t, err)
	require.Zero(t, env.gw.statusCalls.Load(), "non-pending payment must not hit the gateway")
}

// ---------------------------------------------------------------------------
// Usecase: HandleSumopodWebhook (positif & negatif)
// ---------------------------------------------------------------------------

func webhookSignature(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// setupWebhookUC menyiapkan usecase dengan secret tertentu plus satu payment
// QRIS pending yang sudah tersimpan di DB (dibuat lewat usecase itu sendiri).
func setupWebhookUC(t *testing.T, secret string) (billingTestEnv, string) {
	t.Helper()
	env := newBillingTestUC(t)
	env.cfg.SumopodWebhookSecret = secret
	env = env.rebuildUC()
	ordID := env.seedOrder(t, 1_000_000)
	qrisID := env.uniqueQrisID(t)
	env.cannedCreate(qrisID, "pending")
	_, err := env.uc.CreateSumopodQRISPayment(context.Background(), billingusecase.CreateQRISInput{
		OrderID: ordID, Amount: 100_000, ExpiresInHours: 2,
	})
	require.NoError(t, err)
	return env, qrisID
}

func TestWebhookPositiveValidSignatureAppliesStatus(t *testing.T) {
	env, qrisID := setupWebhookUC(t, "whsec_live_secret")
	body := []byte(`{"payment_id":"` + qrisID + `","status":"paid"}`)

	p, err := env.uc.HandleSumopodWebhook(context.Background(), body, webhookSignature("whsec_live_secret", body), qrisID, entities.QRISStatusPaid)
	require.NoError(t, err)
	require.NotNil(t, p.QRISStatus)
	require.Equal(t, entities.QRISStatusPaid, *p.QRISStatus)

	persisted, err := env.repo.FindPaymentByQRISID(context.Background(), qrisID)
	require.NoError(t, err)
	require.Equal(t, entities.QRISStatusPaid, *persisted.QRISStatus)
	require.NotEmpty(t, persisted.WebhookRawPayloadEnc, "raw webhook payload must be stored encrypted")
	require.NotContains(t, persisted.WebhookRawPayloadEnc, qrisID, "payload must not be stored in plaintext")
}

func TestWebhookNegativeInvalidSignature(t *testing.T) {
	env, qrisID := setupWebhookUC(t, "whsec_live_secret")
	body := []byte(`{"payment_id":"` + qrisID + `","status":"paid"}`)

	_, err := env.uc.HandleSumopodWebhook(context.Background(), body, "deadbeef", qrisID, entities.QRISStatusPaid)
	require.ErrorIs(t, err, sharedentities.ErrUnauthorized)
	persisted, err := env.repo.FindPaymentByQRISID(context.Background(), qrisID)
	require.NoError(t, err)
	require.Equal(t, entities.QRISStatusPending, *persisted.QRISStatus)

	// tampered body: signature made over different content
	_, err = env.uc.HandleSumopodWebhook(context.Background(),
		[]byte(`{"payment_id":"`+qrisID+`","status":"cancelled"}`),
		webhookSignature("whsec_live_secret", body), qrisID, entities.QRISStatusCancelled)
	require.ErrorIs(t, err, sharedentities.ErrUnauthorized)
}

func TestWebhookNegativeEmptySecret(t *testing.T) {
	env, qrisID := setupWebhookUC(t, "")
	body := []byte(`{"payment_id":"` + qrisID + `","status":"paid"}`)
	_, err := env.uc.HandleSumopodWebhook(context.Background(), body, webhookSignature("", body), qrisID, entities.QRISStatusPaid)
	require.ErrorIs(t, err, sharedentities.ErrUnauthorized, "empty configured secret must reject every webhook")
	persisted, err := env.repo.FindPaymentByQRISID(context.Background(), qrisID)
	require.NoError(t, err)
	require.Equal(t, entities.QRISStatusPending, *persisted.QRISStatus)
}

func TestWebhookNegativeUnknownPayment(t *testing.T) {
	env, _ := setupWebhookUC(t, "whsec_live_secret")
	body := []byte(`{"payment_id":"unknown","status":"paid"}`)
	_, err := env.uc.HandleSumopodWebhook(context.Background(), body, webhookSignature("whsec_live_secret", body), "unknown", entities.QRISStatusPaid)
	require.ErrorIs(t, err, sharedentities.ErrNotFound)
}

// ---------------------------------------------------------------------------
// Usecase: RecordPayment (matriks channel: cash / bank_transfer / qris)
// ---------------------------------------------------------------------------

func validProofAssetID(t *testing.T, env billingTestEnv) uuid.UUID {
	t.Helper()
	return env.seedProofAsset(t, assetentities.PurposePaymentProof, "image/webp")
}

func TestRecordPaymentPositiveAllChannels(t *testing.T) {
	tests := []struct {
		name      string
		method    entities.PaymentMethod
		channel   string
		needProof bool
	}{
		{"cash", entities.MethodCash, "cash", false},
		{"bank_transfer", entities.MethodBankTransfer, "bank_transfer", true},
		{"manual_transfer", entities.MethodManualTransfer, "bank_transfer", true},
		{"qris", entities.MethodQRIS, "qris", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			env := newBillingTestUC(t)
			env.seedActiveGateway(t, tc.channel)
			ordID := env.seedOrder(t, 10_000_000)

			in := billingusecase.RecordPaymentInput{
				OrderID: ordID, Amount: 250_000, Method: tc.method,
				ReferenceNumber: "  REF-001  ", PaymentDate: "2026-12-10", RecordedBy: uuid.Must(uuid.NewV7()),
			}
			var proofID uuid.UUID
			if tc.needProof {
				proofID = validProofAssetID(t, env)
				in.ProofAssetID = &proofID
			}
			p, err := env.uc.RecordPayment(context.Background(), in)
			require.NoError(t, err)
			require.Equal(t, entities.StatusRecorded, p.Status)
			require.Equal(t, tc.method, p.PaymentMethod)
			require.Equal(t, "REF-001", p.ReferenceNumber, "reference must be trimmed")
			require.Equal(t, int64(0), p.GatewayFee, "manual channels carry no gateway fee")
			if tc.needProof {
				require.NotNil(t, p.ProofAssetID)
				require.Equal(t, "/api/v1/supporting/assets/"+p.ProofAssetID.String()+"/view", p.ProofFilePath)
				require.NotEmpty(t, p.ProofFilePathEnc)
			} else {
				require.Empty(t, p.ProofFilePath)
			}
			require.Equal(t, int32(1), env.paymentCount(t, ordID))
		})
	}
}

func TestRecordPaymentRejectedWhenQRISPending(t *testing.T) {
	// Order masih punya link QRIS Sumopod pending → pembayaran baru (apapun
	// channelnya) harus ditolak dengan ErrPaymentPending, sebelum validasi
	// gateway/proof dijalankan.
	env := newBillingTestUC(t)
	env.seedActiveGateway(t, "cash")
	ordID := env.seedOrder(t, 1_000_000)
	qrisID := env.uniqueQrisID(t)
	env.cannedCreate(qrisID, "pending")
	_, err := env.uc.CreateSumopodQRISPayment(context.Background(), billingusecase.CreateQRISInput{
		OrderID: ordID, Amount: 100_000, ExpiresInHours: 2,
	})
	require.NoError(t, err)

	p, err := env.uc.RecordPayment(context.Background(), billingusecase.RecordPaymentInput{
		OrderID: ordID, Amount: 250_000, Method: entities.MethodCash,
		PaymentDate: "2026-12-10", RecordedBy: uuid.Must(uuid.NewV7()),
	})
	require.Zero(t, p)
	require.ErrorIs(t, err, sharedentities.ErrPaymentPending)
	require.Equal(t, int32(1), env.paymentCount(t, ordID), "no payment row may be created")
}

func TestRecordPaymentAllowedWhenNoPendingQRIS(t *testing.T) {
	env := newBillingTestUC(t)
	env.seedActiveGateway(t, "cash")
	ordID := env.seedOrder(t, 1_000_000)

	p, err := env.uc.RecordPayment(context.Background(), billingusecase.RecordPaymentInput{
		OrderID: ordID, Amount: 250_000, Method: entities.MethodCash,
		PaymentDate: "2026-12-10", RecordedBy: uuid.Must(uuid.NewV7()),
	})
	require.NoError(t, err)
	require.Equal(t, entities.StatusRecorded, p.Status)
}

func TestRecordPaymentNegativeInactiveGatewayAllChannels(t *testing.T) {
	tests := []struct {
		name    string
		method  entities.PaymentMethod
		channel string
	}{
		{"cash", entities.MethodCash, "cash"},
		{"bank_transfer", entities.MethodBankTransfer, "bank_transfer"},
		{"manual_transfer", entities.MethodManualTransfer, "bank_transfer"},
		{"qris", entities.MethodQRIS, "qris"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// All gateways toggled inactive (e.g. via payment-gateway PATCH).
			env := newBillingTestUC(t)
			env.deactivateChannel(t, tc.channel)
			_, err := env.uc.RecordPayment(context.Background(), billingusecase.RecordPaymentInput{
				OrderID: uuid.Must(uuid.NewV7()), Amount: 100_000, Method: tc.method,
			})
			require.ErrorIs(t, err, sharedentities.ErrValidation)
			require.Contains(t, err.Error(), "dinonaktifkan di Payment Gateway")
		})
	}
}

func TestRecordPaymentNegativeAmountNonPositive(t *testing.T) {
	env := newBillingTestUC(t)
	for _, amount := range []int64{0, -1, -100_000} {
		_, err := env.uc.RecordPayment(context.Background(), billingusecase.RecordPaymentInput{
			OrderID: uuid.Must(uuid.NewV7()), Amount: amount, Method: entities.MethodCash,
		})
		require.ErrorIs(t, err, sharedentities.ErrValidation)
	}
}

func TestRecordPaymentNegativeBankTransferWithoutProof(t *testing.T) {
	env := newBillingTestUC(t)
	env.seedActiveGateway(t, "bank_transfer")
	_, err := env.uc.RecordPayment(context.Background(), billingusecase.RecordPaymentInput{
		OrderID: uuid.Must(uuid.NewV7()), Amount: 100_000, Method: entities.MethodBankTransfer,
	})
	require.ErrorIs(t, err, sharedentities.ErrValidation)
	require.Contains(t, err.Error(), "bukti transfer")
}

func TestRecordPaymentNegativeProofPathTraversal(t *testing.T) {
	env := newBillingTestUC(t)
	env.seedActiveGateway(t, "cash")
	for _, path := range []string{"../../etc/passwd", "/safe/\x00null"} {
		_, err := env.uc.RecordPayment(context.Background(), billingusecase.RecordPaymentInput{
			OrderID: uuid.Must(uuid.NewV7()), Amount: 100_000, Method: entities.MethodCash,
			ProofFilePath: path,
		})
		require.ErrorIs(t, err, sharedentities.ErrValidation, "path %q must be rejected", path)
	}
}

func TestRecordPaymentNegativeProofAssetProblems(t *testing.T) {
	tests := []struct {
		name    string
		seed    func(t *testing.T, env billingTestEnv) *uuid.UUID
		wantMsg string
	}{
		{"asset_not_found", func(t *testing.T, env billingTestEnv) *uuid.UUID {
			missing, _ := sharedentities.NewUUIDv7()
			return &missing
		}, "tidak ditemukan"},
		{"wrong_purpose", func(t *testing.T, env billingTestEnv) *uuid.UUID {
			id := env.seedProofAsset(t, assetentities.PurposeDesign, "image/webp")
			return &id
		}, "purpose payment_proof"},
		{"bad_mime", func(t *testing.T, env billingTestEnv) *uuid.UUID {
			id := env.seedProofAsset(t, assetentities.PurposePaymentProof, "application/pdf")
			return &id
		}, "image/jpeg"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			env := newBillingTestUC(t)
			env.seedActiveGateway(t, "bank_transfer")
			proofID := tc.seed(t, env)
			_, err := env.uc.RecordPayment(context.Background(), billingusecase.RecordPaymentInput{
				OrderID: uuid.Must(uuid.NewV7()), Amount: 100_000, Method: entities.MethodBankTransfer,
				ProofAssetID: proofID,
			})
			require.ErrorIs(t, err, sharedentities.ErrValidation)
			require.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func TestRecordPaymentNegativeAssetIDPathMismatch(t *testing.T) {
	env := newBillingTestUC(t)
	env.seedActiveGateway(t, "bank_transfer")
	assetID := validProofAssetID(t, env)
	otherID := uuid.Must(uuid.NewV7())
	_, err := env.uc.RecordPayment(context.Background(), billingusecase.RecordPaymentInput{
		OrderID: uuid.Must(uuid.NewV7()), Amount: 100_000, Method: entities.MethodBankTransfer,
		ProofAssetID:  &assetID,
		ProofFilePath: "/api/v1/supporting/assets/" + otherID.String() + "/view",
	})
	require.ErrorIs(t, err, sharedentities.ErrValidation)
	require.Contains(t, err.Error(), "berbeda")
}

func TestRecordPaymentNegativePathOnlyWithoutAsset(t *testing.T) {
	env := newBillingTestUC(t)
	env.seedActiveGateway(t, "cash")
	_, err := env.uc.RecordPayment(context.Background(), billingusecase.RecordPaymentInput{
		OrderID: uuid.Must(uuid.NewV7()), Amount: 100_000, Method: entities.MethodCash,
		ProofFilePath: "https://evil.example/upload.png",
	})
	require.ErrorIs(t, err, sharedentities.ErrValidation)
	require.Contains(t, err.Error(), "merujuk ke asset gambar")
}

// ---------------------------------------------------------------------------
// Payment gateway runtime environment (Sumopod vs non-Sumopod)
// ---------------------------------------------------------------------------

func TestGatewayRuntimeEnvSandboxVsProduction(t *testing.T) {
	env := newBillingTestUC(t)
	gwID := env.seedGateway(t, "QRIS-UC-ENV", "Sumopod", "qris", "active", "sandbox")

	// Sandbox config: gateway must surface sandbox + requires API replacement.
	gw, err := env.uc.GetPaymentGatewayDetail(context.Background(), gwID)
	require.NoError(t, err)
	require.Equal(t, "sandbox", gw.Environment)
	require.False(t, gw.IsProdReady)
	require.True(t, gw.RequiresAPIRepacement)

	// Production config: gateway must surface production + no replacement needed.
	prodCfg := config.Config{
		SumopodEnv: "production", SumopodProdReady: true,
		SumopodBaseURL: "https://api-pay.sumopod.com",
	}
	prodUC := billingusecase.NewBillingUsecase(env.repo, env.assetRepo, storages.Manager{}, env.envelope, env.cfg.BlindIndexKey, prodCfg, sumopod.Client{}, notifuc.NotificationUsecase{}, billingusecase.BillingOptions{})
	gw2, err := prodUC.GetPaymentGatewayDetail(context.Background(), gwID)
	require.NoError(t, err)
	require.Equal(t, "production", gw2.Environment)
	require.True(t, gw2.IsProdReady)
	require.False(t, gw2.RequiresAPIRepacement)
}

func TestGatewayRuntimeEnvNonSumopodUntouched(t *testing.T) {
	env := newBillingTestUC(t)
	gwID := env.seedGateway(t, "Tunai (Cash) UC", "Internal Kasir", "cash", "active", "production")
	gw, err := env.uc.GetPaymentGatewayDetail(context.Background(), gwID)
	require.NoError(t, err)
	require.Equal(t, "production", gw.Environment, "non-Sumopod gateway env must not be overridden")
}

// ---------------------------------------------------------------------------
// Regresi: Sumopod error envelope (error/details/code) & return URL localhost
// ---------------------------------------------------------------------------

func TestSumopodClientParsesValidationEnvelope(t *testing.T) {
	// Sumopod 400 INVALID_REQUEST uses error/details/code, not message.
	client, _ := sumopodServer(t, http.StatusBadRequest,
		`{"error":"Invalid request body","code":"INVALID_REQUEST","details":"Field validation for 'SuccessReturnURL' failed on the 'redirecturl' tag"}`, nil)
	_, err := client.CreatePayment(context.Background(), sumopod.CreatePaymentRequest{}, "")
	var upErr *sumopod.UpstreamError
	require.True(t, errors.As(err, &upErr))
	require.Equal(t, 400, upErr.StatusCode)
	require.Contains(t, upErr.Error(), "Invalid request body", "root cause must surface in the 502 detail")

	// Sumopod 409 ALREADY_EXISTS (duplicate order_id with new idempotency key).
	client2, _ := sumopodServer(t, http.StatusConflict, `{"error":"order_id already exists","code":"ALREADY_EXISTS"}`, nil)
	_, err = client2.CreatePayment(context.Background(), sumopod.CreatePaymentRequest{}, "new-key")
	var upErr2 *sumopod.UpstreamError
	require.True(t, errors.As(err, &upErr2))
	require.Equal(t, 409, upErr2.StatusCode)
	require.Contains(t, upErr2.Error(), "order_id already exists")
}

func TestSumopodClientOmitsEmptyReturnURLs(t *testing.T) {
	var received map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&received)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"payment_id":"p1","status":"pending"}`))
	}))
	t.Cleanup(srv.Close)
	client, err := sumopod.NewClient(srv.URL, "k", 5*time.Second)
	require.NoError(t, err)
	_, err = client.CreatePayment(context.Background(), sumopod.CreatePaymentRequest{
		OrderID: "ORD-1", Amount: 50_000, Currency: "IDR", ExpiresInHours: 24,
		PaymentMethodTypeCode: "QRIS",
	}, "")
	require.NoError(t, err)
	require.NotContains(t, received, "success_return_url", "empty return URLs must be omitted from the payload")
}

func TestCreateSumopodQRISOmitsLocalhostReturnURLs(t *testing.T) {
	env := newBillingTestUC(t)
	ordID := env.seedOrder(t, 1_000_000)
	qrisID := env.uniqueQrisID(t)
	env.cannedCreate(qrisID, "pending")

	p, err := env.uc.CreateSumopodQRISPayment(context.Background(), billingusecase.CreateQRISInput{
		OrderID:               ordID,
		Amount:                100_000,
		ExpiresInHours:        24,
		SuccessReturnURL:      "http://localhost:3000/billing/success",
		CancelReturnURL:       "http://127.0.0.1:3000/billing/cancel",
		PaymentMethodTypeCode: entities.QRISStandard,
	})
	require.NoError(t, err, "localhost return URLs must not fail the payment")
	createReq, _, _ := env.gw.lastCreate()
	require.NotNil(t, createReq)
	require.Empty(t, createReq.SuccessReturnURL, "localhost success URL must be omitted")
	require.Empty(t, createReq.CancelReturnURL, "loopback cancel URL must be omitted")
	require.Equal(t, "pending", string(*p.QRISStatus))
}

func TestCreateSumopodQRISKeepsPublicReturnURLs(t *testing.T) {
	env := newBillingTestUC(t)
	ordID := env.seedOrder(t, 1_000_000)
	qrisID := env.uniqueQrisID(t)
	env.cannedCreate(qrisID, "pending")

	_, err := env.uc.CreateSumopodQRISPayment(context.Background(), billingusecase.CreateQRISInput{
		OrderID:               ordID,
		Amount:                100_000,
		ExpiresInHours:        24,
		SuccessReturnURL:      "https://app.sewerp.com/billing/success",
		CancelReturnURL:       "https://app.sewerp.com/billing/cancel",
		PaymentMethodTypeCode: entities.QRISStandard,
	})
	require.NoError(t, err)
	createReq, _, _ := env.gw.lastCreate()
	require.NotNil(t, createReq)
	require.Equal(t, "https://app.sewerp.com/billing/success", createReq.SuccessReturnURL)
	require.Equal(t, "https://app.sewerp.com/billing/cancel", createReq.CancelReturnURL)
}

func TestSanitizeReturnURLMatrix(t *testing.T) {
	tests := []struct {
		raw  string
		keep bool
	}{
		{"https://app.sewerp.com/billing/success", true},
		{"http://app.sewerp.com/ok", true},
		{"http://localhost:3000/billing/success", false},
		{"http://127.0.0.1:3000/ok", false},
		{"https://192.168.1.10/ok", false},
		{"https://10.0.0.5/ok", false},
		{"https://myshop.local/ok", false},
		{"ftp://app.sewerp.com/ok", false},
		{":::", false},
		{"", false},
		{"   ", false},
	}
	for _, tc := range tests {
		got := billingusecase.SanitizeReturnURL(tc.raw)
		if tc.keep {
			require.Equal(t, tc.raw, got, "URL %q must be kept", tc.raw)
		} else {
			require.Empty(t, got, "URL %q must be omitted", tc.raw)
		}
	}
}

// ---------------------------------------------------------------------------
// Regresi: reuse link QRIS aktif (tidak create ulang ke Sumopod)
// ---------------------------------------------------------------------------

func TestCreateSumopodQRISReusesExistingPendingLink(t *testing.T) {
	env := newBillingTestUC(t)
	ordID := env.seedOrder(t, 1_000_000)
	qrisID := env.uniqueQrisID(t)
	env.cannedCreate(qrisID, "pending")

	in := billingusecase.CreateQRISInput{OrderID: ordID, Amount: 100_000, ExpiresInHours: 24}
	first, err := env.uc.CreateSumopodQRISPayment(context.Background(), in)
	require.NoError(t, err)

	// Second attempt with a DIFFERENT idempotency key but the same order:
	// the pending link must be reused, no new upstream payment.
	second, err := env.uc.CreateSumopodQRISPayment(context.Background(), in)
	require.NoError(t, err)
	require.Equal(t, first.ID, second.ID)
	require.Equal(t, first.QRISPaymentID, second.QRISPaymentID)
	require.Equal(t, env.srv.URL+"/qris/"+qrisID, second.PaymentLinkURL)
	require.Equal(t, int32(1), env.paymentCount(t, ordID), "exactly one payment row")
	require.Equal(t, int32(1), env.gw.createCalls.Load(), "exactly one upstream create call")
}

func TestCreateSumopodQRISCreatesNewWhenPriorExpired(t *testing.T) {
	env := newBillingTestUC(t)
	ordID := env.seedOrder(t, 1_000_000)
	qrisID := env.uniqueQrisID(t)
	env.cannedCreate(qrisID, "pending")

	in := billingusecase.CreateQRISInput{OrderID: ordID, Amount: 100_000, ExpiresInHours: 24}
	first, err := env.uc.CreateSumopodQRISPayment(context.Background(), in)
	require.NoError(t, err)

	// Simulate a stale link: the row stays pending in the DB but its expiry
	// is already past. The pending finder (any expiry) still returns it, the
	// gateway reports it expired upstream, so auto-heal must flip it locally
	// and create a fresh link.
	past := time.Now().UTC().Add(-1 * time.Hour)
	_, err = env.db.NewUpdate().TableExpr("billing.payments").
		Set("expires_at = ?", past).
		Where("id = ?", first.ID).
		Exec(context.Background())
	require.NoError(t, err)
	env.setStatus(http.StatusOK, `{"payment_id":"`+qrisID+`","status":"expired"}`)
	env.cannedCreate(env.uniqueQrisID(t), "pending")

	second, err := env.uc.CreateSumopodQRISPayment(context.Background(), in)
	require.NoError(t, err)
	require.NotEqual(t, first.ID, second.ID, "expired link must not be reused")
	require.Equal(t, int32(2), env.gw.createCalls.Load())
}

func TestCreateSumopodQRISCreatesNewWhenPriorVoided(t *testing.T) {
	env := newBillingTestUC(t)
	ordID := env.seedOrder(t, 1_000_000)
	qrisID := env.uniqueQrisID(t)
	env.cannedCreate(qrisID, "pending")

	in := billingusecase.CreateQRISInput{OrderID: ordID, Amount: 100_000, ExpiresInHours: 24}
	first, err := env.uc.CreateSumopodQRISPayment(context.Background(), in)
	require.NoError(t, err)

	// Void the payment: FindPendingQRISPaymentByOrderID never returns voided
	// rows, so the second create must produce a fresh link.
	_, err = env.uc.VoidPayment(context.Background(), first.ID, uuid.Must(uuid.NewV7()), "voided for reuse regression test")
	require.NoError(t, err)
	env.cannedCreate(env.uniqueQrisID(t), "pending")

	second, err := env.uc.CreateSumopodQRISPayment(context.Background(), in)
	require.NoError(t, err)
	require.NotEqual(t, first.ID, second.ID, "voided link must not be reused")
}

func TestSumopodClientParsesPaymentCodeWhenPresent(t *testing.T) {
	client, _ := sumopodServer(t, http.StatusOK,
		`{"payment_id":"p9","order_id":"ORD-9","amount":50000,"fee":650,"net_amount":49350,
		  "payment_link_url":"https://pay.sumopod.com/qris/9","status":"pending",
		  "expires_at":"2026-12-11T10:00:00Z","payment_code":"00020101021226...QRIS-STR","payment_code_type":"QR_TEXT"}`, nil)
	resp, err := client.GetPaymentStatus(context.Background(), "p9")
	require.NoError(t, err)
	require.Equal(t, "00020101021226...QRIS-STR", resp.PaymentCode)
	require.Equal(t, "QR_TEXT", resp.PaymentCodeType)
}
