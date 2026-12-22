package security_test

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"sync"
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
	assetctl "github.com/hikuga/sewerp/backend/internal/modules/assets/controller"
	assetmodel "github.com/hikuga/sewerp/backend/internal/modules/assets/model"
	assetrepo "github.com/hikuga/sewerp/backend/internal/modules/assets/repositories"
	assetuc "github.com/hikuga/sewerp/backend/internal/modules/assets/usecases"
	auditctl "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/controller"
	auditrepo "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/repositories"
	audituc "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/usecases"
	bilctl "github.com/hikuga/sewerp/backend/internal/modules/billing/controller"
	bilmodel "github.com/hikuga/sewerp/backend/internal/modules/billing/model"
	bilrepo "github.com/hikuga/sewerp/backend/internal/modules/billing/repositories"
	biluc "github.com/hikuga/sewerp/backend/internal/modules/billing/usecases"
	custctl "github.com/hikuga/sewerp/backend/internal/modules/customers/controller"
	custmodel "github.com/hikuga/sewerp/backend/internal/modules/customers/model"
	custrepo "github.com/hikuga/sewerp/backend/internal/modules/customers/repositories"
	custuc "github.com/hikuga/sewerp/backend/internal/modules/customers/usecases"
	notifuc "github.com/hikuga/sewerp/backend/internal/modules/notifications/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

func setupBillingSecurityApp(t *testing.T) (*fiber.App, *bun.DB, config.Config, func()) {
	t.Helper()
	_, db, envelope, cleanup := setupSecurityApp(t)
	cfg, err := config.Load()
	require.NoError(t, err)
	cfg.SumopodWebhookSecret = "whsec_security_test"

	storageMgr, err := storages.NewManager(cfg)
	require.NoError(t, err)
	require.NoError(t, database.SeedBilling(context.Background(), db, envelope))

	validator := sharedmodel.NewStrictValidator()
	idempRepo := custrepo.NewIdempotencyRepository(db)
	custRepo := custrepo.NewCustomerRepository(db)
	custUC := custuc.NewCustomerUsecase(custRepo, envelope, cfg.BlindIndexKey)
	custCtl := custctl.NewCustomerController(custUC, custmodel.NewCustomerModelConnector(), validator)

	aRepo := assetrepo.NewAssetRepository(db)
	aUC := assetuc.NewAssetUsecase(aRepo, storageMgr, envelope, assetuc.AssetConfig{
		UploadKeyTTLSeconds: cfg.AssetUploadKeyTTLSeconds,
		LinkTTLSeconds:      cfg.AssetLinkTTLSeconds,
		AccessWindowSeconds: cfg.AssetAccessWindowSeconds,
		StreamTimeoutSec:    cfg.AssetStreamTimeoutSec,
		MaxSizeBytes:        cfg.AssetMaxSizeBytes,
	})
	aCtl := assetctl.NewAssetController(aUC, assetmodel.NewAssetModelConnector(), validator, cfg.AssetMaxSizeBytes)

	sumopodClient, err := sumopod.NewClient(cfg.SumopodBaseURL, "sk_sec_test", 5*time.Second)
	require.NoError(t, err)
	bilRepo := bilrepo.NewBillingRepository(db)
	bilUC := biluc.NewBillingUsecase(bilRepo, aRepo, storageMgr, envelope, cfg.BlindIndexKey, cfg, sumopodClient, notifuc.NotificationUsecase{}, biluc.BillingOptions{EnableSumopod: true, EnableProofAssets: true})
	bilCtl := bilctl.NewBillingController(bilUC, bilmodel.NewBillingModelConnector(), validator)

	auditRepo := auditrepo.NewAuditLogRepository(db)
	auditUC := audituc.NewAuditLogUsecase(auditRepo, envelope)
	auditCtl := auditctl.NewAuditLogController(auditUC, validator)

	app := infrahttp.NewFiberApp(cfg)
	infrahttp.RegisterCustomerRoutes(app, custCtl, idempRepo)
	infrahttp.RegisterAssetRoutes(app, aCtl, idempRepo)
	infrahttp.RegisterBillingRoutes(app, bilCtl, idempRepo)
	infrahttp.RegisterAuditLogRoutes(app, auditCtl)

	return app, db, cfg, cleanup
}

func seedOrderSecurity(t *testing.T, db *bun.DB, totalAmount int64) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	custID, _ := sharedentities.NewUUIDv7()
	custRow := map[string]any{
		"id":                custID,
		"code":              "CS-" + custID.String()[24:36],
		"name":              "Security Customer",
		"category":          "b2b",
		"status":            "active",
		"phone_enc":         "enc",
		"phone_blind_index": custID.String(),
		"encrypted_dek":     "dek",
		"kek_version":       1,
	}
	_, err := db.NewInsert().Model(&custRow).TableExpr("crm.customers").Exec(ctx)
	require.NoError(t, err)

	ordID, _ := sharedentities.NewUUIDv7()
	ordRow := map[string]any{
		"id":                     ordID,
		"order_number":           "SEC" + ordID.String()[24:36],
		"customer_id":            custID,
		"customer_name_snapshot": "Security Customer",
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

func TestBillingSecurityHardening(t *testing.T) {
	app, db, _, cleanup := setupBillingSecurityApp(t)
	defer cleanup()

	ordID := seedOrderSecurity(t, db, 1_000_000)

	// 1. Unknown fields rejected with 400 Bad Request
	idemp1, _ := sharedentities.NewUUIDv7()
	reqUnknown := httptest.NewRequest(http.MethodPost, "/api/v1/billing/payments", bytes.NewBufferString(`{"order_id":"`+ordID.String()+`","amount":10000,"method":"cash","payment_date":"2026-12-06","is_admin":true}`))
	reqUnknown.Header.Set("Content-Type", "application/json")
	reqUnknown.Header.Set("Idempotency-Key", idemp1.String())
	respUnknown, err := app.Test(reqUnknown, -1)
	require.NoError(t, err)
	require.Equal(t, http.StatusBadRequest, respUnknown.StatusCode)

	// Create a valid cash payment
	idemp2, _ := sharedentities.NewUUIDv7()
	reqPay := httptest.NewRequest(http.MethodPost, "/api/v1/billing/payments", bytes.NewBufferString(`{"order_id":"`+ordID.String()+`","amount":200000,"method":"cash","payment_date":"2026-12-06"}`))
	reqPay.Header.Set("Content-Type", "application/json")
	reqPay.Header.Set("Idempotency-Key", idemp2.String())
	respPay, err := app.Test(reqPay, -1)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, respPay.StatusCode)

	// 3. Invalid webhook HMAC -> 401 Unauthorized
	reqBadWH := httptest.NewRequest(http.MethodPost, "/api/v1/billing/qris/webhook", bytes.NewBufferString(`{"payment_id":"pay_1","status":"paid"}`))
	reqBadWH.Header.Set("Content-Type", "application/json")
	reqBadWH.Header.Set("X-Sumopod-Signature", "invalid_hmac_signature")
	respBadWH, _ := app.Test(reqBadWH, -1)
	require.Equal(t, http.StatusUnauthorized, respBadWH.StatusCode)

	// 4. Non-image upload for payment_proof -> 422
	reqPDFKey := httptest.NewRequest(http.MethodPost, "/api/v1/supporting/assets/upload-keys", bytes.NewBufferString(`{"purpose":"payment_proof","file_name":"fake.pdf","declared_mime_type":"application/pdf","declared_size_bytes":100}`))
	reqPDFKey.Header.Set("Content-Type", "application/json")
	respPDFKey, _ := app.Test(reqPDFKey, -1)
	require.Equal(t, http.StatusUnprocessableEntity, respPDFKey.StatusCode)

	// Spoofed PNG upload (HTML bytes claiming image/png) -> 422
	htmlBytes := []byte("<html><script>alert(1)</script></html>")
	reqSpoofKey := httptest.NewRequest(http.MethodPost, "/api/v1/supporting/assets/upload-keys", bytes.NewBufferString(`{"purpose":"payment_proof","file_name":"evil.png","declared_mime_type":"image/png","declared_size_bytes":38}`))
	reqSpoofKey.Header.Set("Content-Type", "application/json")
	respSpoofKey, _ := app.Test(reqSpoofKey, -1)
	require.Equal(t, http.StatusCreated, respSpoofKey.StatusCode)
	var spoofKeyOut struct {
		Data struct {
			UploadKey string `json:"upload_key"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(respSpoofKey.Body).Decode(&spoofKeyOut))

	var mpBuf bytes.Buffer
	w := multipart.NewWriter(&mpBuf)
	_ = w.WriteField("upload_key", spoofKeyOut.Data.UploadKey)
	_ = w.WriteField("purpose", "payment_proof")
	fw, _ := w.CreateFormFile("file", "evil.png")
	_, _ = fw.Write(htmlBytes)
	_ = w.Close()
	idempSpoof, _ := sharedentities.NewUUIDv7()
	reqSpoofUpload := httptest.NewRequest(http.MethodPost, "/api/v1/supporting/assets", &mpBuf)
	reqSpoofUpload.Header.Set("Content-Type", w.FormDataContentType())
	reqSpoofUpload.Header.Set("Idempotency-Key", idempSpoof.String())
	respSpoofUpload, _ := app.Test(reqSpoofUpload, -1)
	require.Equal(t, http.StatusUnprocessableEntity, respSpoofUpload.StatusCode)

	// 5. Race condition: 2 concurrent requests each paying 600_000 on 800_000 remaining -> 1 succeeds (201), 1 rejected (422)
	var wg sync.WaitGroup
	statuses := make([]int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			k, _ := sharedentities.NewUUIDv7()
			r := httptest.NewRequest(http.MethodPost, "/api/v1/billing/payments", bytes.NewBufferString(`{"order_id":"`+ordID.String()+`","amount":600000,"method":"cash","payment_date":"2026-12-06"}`))
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("Idempotency-Key", k.String())
			resp, err := app.Test(r, -1)
			if err == nil {
				statuses[idx] = resp.StatusCode
			}
		}(i)
	}
	wg.Wait()
	require.ElementsMatch(t, []int{http.StatusCreated, http.StatusUnprocessableEntity}, statuses)

	// 6. Encryption at rest: gateway credentials must not be plaintext in DB
	var apiKeyEnc string
	require.NoError(t, db.NewSelect().TableExpr("billing.payment_gateways").Column("api_key_enc").Limit(1).Scan(context.Background(), &apiKeyEnc))
	require.NotContains(t, apiKeyEnc, "sk_sumopod_seed")
	_ = crypto.ErrInvalidCiphertext
}
