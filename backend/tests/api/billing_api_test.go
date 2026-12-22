package api_test

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/database"
	infrahttp "github.com/hikuga/sewerp/backend/internal/infrastructure/http"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/storages"
	"github.com/hikuga/sewerp/backend/internal/integration/sumopod"
	assetrepo "github.com/hikuga/sewerp/backend/internal/modules/assets/repositories"
	auditctl "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/controller"
	auditrepo "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/repositories"
	audituc "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/usecases"
	bilctl "github.com/hikuga/sewerp/backend/internal/modules/billing/controller"
	bilmodel "github.com/hikuga/sewerp/backend/internal/modules/billing/model"
	bilrepo "github.com/hikuga/sewerp/backend/internal/modules/billing/repositories"
	biluc "github.com/hikuga/sewerp/backend/internal/modules/billing/usecases"
	custrepo "github.com/hikuga/sewerp/backend/internal/modules/customers/repositories"
	notifctl "github.com/hikuga/sewerp/backend/internal/modules/notifications/controller"
	notifrepo "github.com/hikuga/sewerp/backend/internal/modules/notifications/repositories"
	notifuc "github.com/hikuga/sewerp/backend/internal/modules/notifications/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

func setupBillingTestApp(t *testing.T, cfgOverride func(*config.Config)) (*fiber.App, *bun.DB, config.Config, func()) {
	t.Helper()
	app, db, cfg, cleanup := setupFullTestApp(t)
	if cfgOverride != nil {
		cfgOverride(&cfg)
	}

	envelope, err := crypto.NewEnvelopeCrypto(cfg.KEKs, cfg.ActiveKEKVer)
	require.NoError(t, err)
	storageMgr, err := storages.NewManager(cfg)
	require.NoError(t, err)

	require.NoError(t, database.SeedBilling(context.Background(), db, envelope))

	sumopodClient, err := sumopod.NewClient(cfg.SumopodBaseURL, cfg.SumopodAPIKey, 5*time.Second)
	require.NoError(t, err)

	validator := sharedmodel.NewStrictValidator()
	idempRepo := custrepo.NewIdempotencyRepository(db)
	aRepo := assetrepo.NewAssetRepository(db)
	bilRepo := bilrepo.NewBillingRepository(db)
	bilUC := biluc.NewBillingUsecase(bilRepo, aRepo, storageMgr, envelope, cfg.BlindIndexKey, cfg, sumopodClient, notifuc.NotificationUsecase{}, biluc.BillingOptions{EnableSumopod: true, EnableProofAssets: true})
	bilCtl := bilctl.NewBillingController(bilUC, bilmodel.NewBillingModelConnector(), validator)

	auditRepo := auditrepo.NewAuditLogRepository(db)
	auditUC := audituc.NewAuditLogUsecase(auditRepo, envelope)
	auditCtl := auditctl.NewAuditLogController(auditUC, validator)

	notifRepo := notifrepo.NewNotificationRepository(db)
	notifUC := notifuc.NewNotificationUsecase(notifRepo)
	notifCtl := notifctl.NewNotificationController(notifUC, validator)

	infrahttp.RegisterBillingRoutes(app, bilCtl, idempRepo)
	infrahttp.RegisterAuditLogRoutes(app, auditCtl)
	infrahttp.RegisterNotificationRoutes(app, notifCtl)

	return app, db, cfg, cleanup
}

func createTestOrder(t *testing.T, db *bun.DB, totalAmount int64) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	var custID uuid.UUID
	err := db.NewSelect().TableExpr("crm.customers").Column("id").Limit(1).Scan(ctx, &custID)
	if err != nil || custID == uuid.Nil {
		custID, _ = sharedentities.NewUUIDv7()
		custRow := map[string]any{
			"id":                custID,
			"code":              "C-" + custID.String()[:8],
			"name":              "Billing Test Customer",
			"category":          "b2b",
			"status":            "active",
			"phone_enc":         "enc",
			"phone_blind_index": custID.String(),
			"encrypted_dek":     "dek",
			"kek_version":       1,
		}
		_, err = db.NewInsert().Model(&custRow).TableExpr("crm.customers").Exec(ctx)
		require.NoError(t, err)
	}

	ordID, _ := sharedentities.NewUUIDv7()
	ordRow := map[string]any{
		"id":                     ordID,
		"order_number":           "ORD" + ordID.String()[24:36],
		"customer_id":            custID,
		"customer_name_snapshot": "Billing Test Customer",
		"status":                 "confirmed",
		"payment_status":         "unpaid",
		"total_amount":           totalAmount,
		"dp_target_amount":       totalAmount / 2,
		"paid_amount":            int64(0),
		"deadline":               "2026-12-31",
	}
	_, err = db.NewInsert().Model(&ordRow).TableExpr("ordering.orders").Exec(ctx)
	require.NoError(t, err)
	return ordID
}

func makeValidPNGBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func uploadPaymentProofAsset(t *testing.T, app *fiber.App) string {
	t.Helper()
	pngBytes := makeValidPNGBytes(t)

	// 1. Create upload key
	keyBody, _ := json.Marshal(map[string]any{
		"purpose":             "payment_proof",
		"file_name":           "slip.png",
		"declared_mime_type":  "image/png",
		"declared_size_bytes": len(pngBytes),
	})
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/supporting/assets/upload-keys", bytes.NewReader(keyBody))
	req1.Header.Set("Content-Type", "application/json")
	resp1, err := app.Test(req1, -1)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp1.StatusCode)

	var keyOut struct {
		Data struct {
			UploadKey string `json:"upload_key"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(resp1.Body).Decode(&keyOut))

	// 2. Upload multipart
	var mpBuf bytes.Buffer
	w := multipart.NewWriter(&mpBuf)
	_ = w.WriteField("upload_key", keyOut.Data.UploadKey)
	_ = w.WriteField("purpose", "payment_proof")
	fw, err := w.CreateFormFile("file", "slip.png")
	require.NoError(t, err)
	_, _ = fw.Write(pngBytes)
	require.NoError(t, w.Close())

	idempKey, _ := sharedentities.NewUUIDv7()
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/supporting/assets", &mpBuf)
	req2.Header.Set("Content-Type", w.FormDataContentType())
	req2.Header.Set("Idempotency-Key", idempKey.String())
	resp2, err := app.Test(req2, -1)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp2.StatusCode)

	var assetOut struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(resp2.Body).Decode(&assetOut))
	return assetOut.Data.ID
}

func doJSONReq(t *testing.T, app *fiber.App, method, path, idempKey string, body any) (*http.Response, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if idempKey != "" {
		req.Header.Set("Idempotency-Key", idempKey)
	}
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp, raw
}

func TestBillingPaymentsPositiveAndNegative(t *testing.T) {
	app, db, _, cleanup := setupBillingTestApp(t, nil)
	defer cleanup()

	ordID := createTestOrder(t, db, 1_000_000)
	assetID := uploadPaymentProofAsset(t, app)

	// Positive: manual_transfer + 1 valid photo
	idemp1, _ := sharedentities.NewUUIDv7()
	resp, raw := doJSONReq(t, app, http.MethodPost, "/api/v1/billing/payments", idemp1.String(), map[string]any{
		"transaction": map[string]any{
			"order_id":       ordID.String(),
			"amount":         400_000,
			"method":         "manual_transfer",
			"reference":      "TRX-BCA-001",
			"payment_date":   "2026-12-06",
			"proof_asset_id": assetID,
		},
	})
	require.Equal(t, http.StatusCreated, resp.StatusCode, string(raw))

	var created struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &created))
	require.NotEmpty(t, created.Data.ID)

	// Positive: verify
	respVerify, rawVerify := doJSONReq(t, app, http.MethodPost, "/api/v1/billing/payments/"+created.Data.ID+"/verify", "", nil)
	require.Equal(t, http.StatusOK, respVerify.StatusCode, string(rawVerify))

	// Negative: manual_transfer with 0 photo -> 422
	idemp2, _ := sharedentities.NewUUIDv7()
	respNoPhoto, _ := doJSONReq(t, app, http.MethodPost, "/api/v1/billing/payments", idemp2.String(), map[string]any{
		"order_id":     ordID.String(),
		"amount":       100_000,
		"method":       "manual_transfer",
		"payment_date": "2026-12-06",
	})
	require.Equal(t, http.StatusUnprocessableEntity, respNoPhoto.StatusCode)

	// Negative: amount <= 0 -> 422
	idemp3, _ := sharedentities.NewUUIDv7()
	respZero, _ := doJSONReq(t, app, http.MethodPost, "/api/v1/billing/payments", idemp3.String(), map[string]any{
		"order_id":     ordID.String(),
		"amount":       0,
		"method":       "cash",
		"payment_date": "2026-12-06",
	})
	require.Equal(t, http.StatusUnprocessableEntity, respZero.StatusCode)

	// Negative: amount > remaining (600_000) -> 422
	idemp4, _ := sharedentities.NewUUIDv7()
	respOver, _ := doJSONReq(t, app, http.MethodPost, "/api/v1/billing/payments", idemp4.String(), map[string]any{
		"order_id":     ordID.String(),
		"amount":       700_000,
		"method":       "cash",
		"payment_date": "2026-12-06",
	})
	require.Equal(t, http.StatusUnprocessableEntity, respOver.StatusCode)

	// Negative: void reason < 5 chars -> 422
	respShortVoid, _ := doJSONReq(t, app, http.MethodPost, "/api/v1/billing/payments/"+created.Data.ID+"/void", "", map[string]any{
		"reason": "abc",
	})
	require.Equal(t, http.StatusUnprocessableEntity, respShortVoid.StatusCode)

	// Positive: void with valid reason
	respVoid, rawVoid := doJSONReq(t, app, http.MethodPost, "/api/v1/billing/payments/"+created.Data.ID+"/void", "", map[string]any{
		"void": map[string]any{
			"reason": "Salah nominal transfer, dibatalkan oleh owner",
		},
	})
	require.Equal(t, http.StatusOK, respVoid.StatusCode, string(rawVoid))
}

// TestBillingRecordPaymentBlockedByPendingQRIS memastikan guard pembayaran
// ganda: selama ada payment QRIS Sumopod dengan status pending untuk sebuah
// order, pembayaran baru (manual/cash apalagi QRIS baru) harus ditolak 409
// PAYMENT_PENDING. Setelah pending di-void, pembayaran baru boleh dibuat.
func TestBillingRecordPaymentBlockedByPendingQRIS(t *testing.T) {
	app, db, _, cleanup := setupBillingTestApp(t, nil)
	defer cleanup()

	ordID := createTestOrder(t, db, 1_000_000)
	uploadPaymentProofAsset(t, app)

	// Seed satu payment QRIS pending langsung ke DB (mensimulasikan link
	// Sumopod yang sudah dibuat dan menunggu pelunasan).
	payID, _ := sharedentities.NewUUIDv7()
	payRow := map[string]any{
		"id":                  payID,
		"order_id":            ordID,
		"amount":              int64(500_000),
		"gross_amount":        int64(500_000),
		"gateway_fee":         int64(0),
		"net_amount":          int64(500_000),
		"payment_method":      "qris",
		"status":              "recorded",
		"payment_date":        time.Now().UTC().Format("2006-01-02"),
		"recorded_by_user_id": uuid.Nil,
		"gateway_name":        "Sumopod",
		"qris_payment_id":     "sumopod_pay_pending_" + payID.String(),
		"qris_status":         "pending",
		"expires_at":          time.Now().UTC().Add(24 * time.Hour),
		"encrypted_dek":       "test-dek",
		"kek_version":         int16(1),
	}
	_, err := db.NewInsert().Model(&payRow).TableExpr("billing.payments").Exec(context.Background())
	require.NoError(t, err)

	recordBody := func(idempKey string) (*http.Response, []byte) {
		return doJSONReq(t, app, http.MethodPost, "/api/v1/billing/payments", idempKey, map[string]any{
			"order_id":     ordID.String(),
			"amount":       100_000,
			"method":       "cash",
			"payment_date": "2026-12-06",
		})
	}

	// Negative: pembayaran baru ditolak karena QRIS masih pending.
	idemp1, _ := sharedentities.NewUUIDv7()
	resp, raw := recordBody(idemp1.String())
	require.Equal(t, http.StatusConflict, resp.StatusCode, string(raw))
	require.Contains(t, string(raw), "PAYMENT_PENDING")

	// Positive: void pembayaran pending → pembayaran baru boleh dibuat.
	respVoid, rawVoid := doJSONReq(t, app, http.MethodPost, "/api/v1/billing/payments/"+payID.String()+"/void", "", map[string]any{
		"void": map[string]any{"reason": "Link kedaluwarsa, dibuat ulang oleh admin"},
	})
	require.Equal(t, http.StatusOK, respVoid.StatusCode, string(rawVoid))

	idemp2, _ := sharedentities.NewUUIDv7()
	respOK, rawOK := recordBody(idemp2.String())
	require.Equal(t, http.StatusCreated, respOK.StatusCode, string(rawOK))
}

func TestBillingSumopodQRISAndGatewaysAndAuditLogs(t *testing.T) {
	qrisPayID := "sumopod_pay_" + uuid.NewString()[24:36]
	var seenAPIKey string
	mockSumopod := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenAPIKey = r.Header.Get("X-Api-Key")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"payment_id":       qrisPayID,
			"order_id":         "ord",
			"amount":           100_000,
			"payment_link_url": "https://pay.sumopod.com/qris/sumopod_pay_001",
			"status":           "pending",
			"expires_at":       time.Now().UTC().Add(2 * time.Hour).Format(time.RFC3339),
		})
	}))
	defer mockSumopod.Close()

	whSecret := "whsec_test_billing"
	app, db, _, cleanup := setupBillingTestApp(t, func(c *config.Config) {
		c.SumopodBaseURL = mockSumopod.URL
		c.SumopodAPIKey = "server_secret_sumopod_key"
		c.SumopodWebhookSecret = whSecret
		c.SumopodEnv = "sandbox"
		c.SumopodProdReady = false
	})
	defer cleanup()

	ordID := createTestOrder(t, db, 1_000_000)

	// Positive: QRIS_INSTANT fee calculation (1.5% + 300 = 1800, net = 98200)
	idempQ, _ := sharedentities.NewUUIDv7()
	respQ, rawQ := doJSONReq(t, app, http.MethodPost, "/api/v1/billing/qris/payments", idempQ.String(), map[string]any{
		"order_id":                 ordID.String(),
		"amount":                   100_000,
		"currency":                 "IDR",
		"expires_in_hours":         2,
		"success_return_url":       "https://app.sewerp.test/billing/success",
		"cancel_return_url":        "https://app.sewerp.test/billing/cancel",
		"payment_method_type_code": "QRIS_INSTANT",
	})
	require.Equal(t, http.StatusCreated, respQ.StatusCode, string(rawQ))
	require.Equal(t, "server_secret_sumopod_key", seenAPIKey)

	var qrisOut struct {
		Data struct {
			PaymentID string `json:"payment_id"`
			Amount    int64  `json:"amount"`
			Fee       int64  `json:"fee"`
			NetAmount int64  `json:"net_amount"`
			Status    string `json:"status"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rawQ, &qrisOut))
	require.Equal(t, int64(100_000), qrisOut.Data.Amount)
	require.Equal(t, int64(1800), qrisOut.Data.Fee)
	require.Equal(t, int64(98_200), qrisOut.Data.NetAmount)
	require.Equal(t, "pending", qrisOut.Data.Status)

	// Positive: Webhook HMAC-SHA256 valid -> pending -> paid/verified
	whBody := []byte(`{"payment_id":"` + qrisPayID + `","status":"paid"}`)
	mac := hmac.New(sha256.New, []byte(whSecret))
	_, _ = mac.Write(whBody)
	sig := hex.EncodeToString(mac.Sum(nil))

	reqWH := httptest.NewRequest(http.MethodPost, "/api/v1/billing/qris/webhook", bytes.NewReader(whBody))
	reqWH.Header.Set("Content-Type", "application/json")
	reqWH.Header.Set("X-Sumopod-Signature", sig)
	respWH, err := app.Test(reqWH, -1)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, respWH.StatusCode)

	// Positive: List & toggle payment gateway
	respGW, rawGW := doJSONReq(t, app, http.MethodGet, "/api/v1/billing/payment-gateways?per_page=10", "", nil)
	require.Equal(t, http.StatusOK, respGW.StatusCode, string(rawGW))
	var gwList struct {
		Data []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rawGW, &gwList))
	require.NotEmpty(t, gwList.Data)

	respToggle, rawToggle := doJSONReq(t, app, http.MethodPatch, "/api/v1/billing/payment-gateways/"+gwList.Data[0].ID+"/status", "", map[string]any{
		"status": "inactive",
	})
	require.Equal(t, http.StatusOK, respToggle.StatusCode, string(rawToggle))

	// Positive: Audit log endpoint
	respAudit, rawAudit := doJSONReq(t, app, http.MethodPost, "/api/v1/supporting/audit-logs", "", map[string]any{
		"audit_log": map[string]any{
			"domain":            "billing_sumopod_qris",
			"event":             "create_link_success",
			"order_id":          ordID.String(),
			"masked_payment_id": "sumo***01",
			"status":            "pending",
			"amount":            100_000,
			"fee":               1800,
			"net_amount":        98_200,
			"encrypted_payload": map[string]any{
				"v":   1,
				"alg": "AES-256-GCM",
				"kdf": "PBKDF2-SHA256",
				"iv":  "dGVzdGl2",
				"aad": "sewerp:sumopod:audit",
				"ct":  "dGVzdGN0",
			},
		},
	})
	require.Equal(t, http.StatusCreated, respAudit.StatusCode, string(rawAudit))
}

// TestNotificationsBroadcastCRUD menguji endpoint notifikasi broadcast.
// DB test dipakai bersama antar-run, jadi assertion berbasis DELTA terhadap
// state awal (bukan asumsi tabel kosong).
func TestNotificationsBroadcastCRUD(t *testing.T) {
	app, db, _, cleanup := setupBillingTestApp(t, nil)
	defer cleanup()

	// Pastikan awal bersih: tandai semua sisa notifikasi lama sebagai read.
	_, err := db.NewUpdate().Model(&struct {
		bun.BaseModel `bun:"table:supporting.notifications,alias:n"`
	}{},
	).Set("is_read = true").Where("TRUE").Exec(context.Background())
	require.NoError(t, err)

	// List awal: unread nol.
	resp, raw := doJSONReq(t, app, http.MethodGet, "/api/v1/supporting/notifications", "", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	var list struct {
		Items       []map[string]any `json:"items"`
		UnreadCount int64            `json:"unread_count"`
	}
	require.NoError(t, json.Unmarshal(raw, &list))
	require.Equal(t, int64(0), list.UnreadCount)
	baseCount := int64(len(list.Items))

	// Seed dua notifikasi langsung ke DB (struct dgn tag jsonb agar metadata
	// ter-serialize benar).
	type notifSeedRow struct {
		bun.BaseModel `bun:"table:supporting.notifications"`
		ID            uuid.UUID      `bun:"id,pk,type:uuid"`
		Title         string         `bun:"title"`
		Message       string         `bun:"message"`
		Metadata      map[string]any `bun:"metadata,type:jsonb,nullzero"`
		IsRead        bool           `bun:"is_read"`
	}
	seededIDs := make([]uuid.UUID, 0, 2)
	for i := 0; i < 2; i++ {
		nid, _ := sharedentities.NewUUIDv7()
		seededIDs = append(seededIDs, nid)
		_, err := db.NewInsert().Model(&notifSeedRow{
			ID:       nid,
			Title:    "Order Dibuat",
			Message:  "Order ORD-TEST dibuat.",
			Metadata: map[string]any{"event": "order_created", "tone": "info", "href": "/orders/abc"},
			IsRead:   false,
		}).Exec(context.Background())
		require.NoError(t, err)
	}
	t.Cleanup(func() {
		for _, id := range seededIDs {
			_, _ = db.NewDelete().TableExpr("supporting.notifications").Where("id = ?", id).Exec(context.Background())
		}
	})

	// List: unread +2, item baru ada di urutan teratas dgn tone/href ter-flatten.
	resp2, raw2 := doJSONReq(t, app, http.MethodGet, "/api/v1/supporting/notifications", "", nil)
	require.Equal(t, http.StatusOK, resp2.StatusCode, string(raw2))
	require.NoError(t, json.Unmarshal(raw2, &list))
	require.Equal(t, int64(2), list.UnreadCount)
	// The endpoint caps the list at 50 rows, so once the shared DB already
	// holds enough notifications the delta saturates.
	require.LessOrEqual(t, int64(len(list.Items)), baseCount+2)
	require.GreaterOrEqual(t, int64(len(list.Items)), int64(2))
	require.Equal(t, "info", list.Items[0]["tone"])
	require.Equal(t, "/orders/abc", list.Items[0]["href"])

	// Mark single read.
	id0, err := uuid.Parse(list.Items[0]["id"].(string))
	require.NoError(t, err)
	resp3, raw3 := doJSONReq(t, app, http.MethodPut, "/api/v1/supporting/notifications/"+id0.String()+"/read", "", nil)
	require.Equal(t, http.StatusOK, resp3.StatusCode, string(raw3))
	var readOut struct {
		UnreadCount int64 `json:"unread_count"`
	}
	require.NoError(t, json.Unmarshal(raw3, &readOut))
	require.Equal(t, int64(1), readOut.UnreadCount)

	// Mark all read.
	resp4, raw4 := doJSONReq(t, app, http.MethodPut, "/api/v1/supporting/notifications/read-all", "", nil)
	require.Equal(t, http.StatusOK, resp4.StatusCode, string(raw4))
	var allOut struct {
		UpdatedCount int64 `json:"updated_count"`
		UnreadCount  int64 `json:"unread_count"`
	}
	require.NoError(t, json.Unmarshal(raw4, &allOut))
	require.Equal(t, int64(1), allOut.UpdatedCount)
	require.Equal(t, int64(0), allOut.UnreadCount)

	// Mark read untuk id tidak valid → 422.
	resp5, _ := doJSONReq(t, app, http.MethodPut, "/api/v1/supporting/notifications/not-a-uuid/read", "", nil)
	require.Equal(t, http.StatusUnprocessableEntity, resp5.StatusCode)
}

func TestBillingSumopodProdReadyGuardHTTP412(t *testing.T) {
	app, db, _, cleanup := setupBillingTestApp(t, func(c *config.Config) {
		c.SumopodProdReady = true
		c.SumopodBaseURL = "https://api-pay-sandbox.sumopod.com"
	})
	defer cleanup()

	ordID := createTestOrder(t, db, 1_000_000)
	idempQ, _ := sharedentities.NewUUIDv7()
	resp, raw := doJSONReq(t, app, http.MethodPost, "/api/v1/billing/qris/payments", idempQ.String(), map[string]any{
		"order_id":                 ordID.String(),
		"amount":                   50_000,
		"currency":                 "IDR",
		"expires_in_hours":         1,
		"success_return_url":       "https://app.sewerp.test/ok",
		"cancel_return_url":        "https://app.sewerp.test/cancel",
		"payment_method_type_code": "QRIS",
	})
	require.Equal(t, http.StatusPreconditionFailed, resp.StatusCode, string(raw))
}
