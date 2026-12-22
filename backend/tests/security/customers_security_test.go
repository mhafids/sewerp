package security_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/hikuga/sewerp/backend/tests/testdb"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/database"
	infrahttp "github.com/hikuga/sewerp/backend/internal/infrastructure/http"
	"github.com/hikuga/sewerp/backend/internal/modules/customers/controller"
	"github.com/hikuga/sewerp/backend/internal/modules/customers/model"
	"github.com/hikuga/sewerp/backend/internal/modules/customers/repositories"
	"github.com/hikuga/sewerp/backend/internal/modules/customers/usecases"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

func setupSecurityApp(t *testing.T) (*fiber.App, *bun.DB, crypto.EnvelopeCrypto, func()) {
	t.Helper()
	require.NoError(t, testdb.Configure("security"))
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
	db, err := database.NewBunDB(cfg.DatabaseURL, cfg.DBPool())
	require.NoError(t, err)
	require.NoError(t, database.MigrateUp(context.Background(), db))

	envelope, err := crypto.NewEnvelopeCrypto(cfg.KEKs, cfg.ActiveKEKVer)
	require.NoError(t, err)

	custRepo := repositories.NewCustomerRepository(db)
	idempRepo := repositories.NewIdempotencyRepository(db)
	custUC := usecases.NewCustomerUsecase(custRepo, envelope, cfg.BlindIndexKey)
	custConn := model.NewCustomerModelConnector()
	validator := sharedmodel.NewStrictValidator()
	custCtl := controller.NewCustomerController(custUC, custConn, validator)

	app := infrahttp.NewFiberApp(cfg)
	infrahttp.RegisterCustomerRoutes(app, custCtl, idempRepo)
	return app, db, envelope, func() { _ = db.Close() }
}

func sendRaw(t *testing.T, app *fiber.App, method, target, contentType string, body []byte, headers map[string]string) (*http.Response, []byte) {
	t.Helper()
	req := httptest.NewRequest(method, target, bytes.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	_ = resp.Body.Close()
	return resp, b
}

func TestDEKKEKCiphertextAndTampering(t *testing.T) {
	app, db, envelope, cleanup := setupSecurityApp(t)
	defer cleanup()

	secretPhone := "081999888777"
	secretEmail := "rahasia@enterprise.co.id"
	secretStreet := "Jl. Rahasia Negara No. 99"

	payload, _ := json.Marshal(map[string]any{
		"name":     "PT Enkripsi Aman",
		"phone":    secretPhone,
		"email":    secretEmail,
		"category": "b2b",
		"status":   "active",
		"notes":    "Confidential enterprise note",
		"addresses": []map[string]any{
			{
				"label":           "HQ",
				"recipient_name":  "Direktur",
				"recipient_phone": secretPhone,
				"street":          secretStreet,
				"city":            "Jakarta",
				"province":        "DKI Jakarta",
				"postal_code":     "10110",
				"is_default":      true,
			},
		},
	})

	k1, _ := uuid.NewV7()
	resp, raw := sendRaw(t, app, http.MethodPost, "/api/v1/crm/customers", "application/json", payload, map[string]string{
		"Idempotency-Key": k1.String(),
	})
	require.Equal(t, http.StatusCreated, resp.StatusCode, string(raw))

	var env struct {
		Data model.CustomerResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &env))
	defer func() {
		_, _ = sendRaw(t, app, http.MethodDelete, "/api/v1/crm/customers/"+env.Data.ID, "", nil, nil)
	}()

	// Verify zero plaintext PII in PostgreSQL
	var row struct {
		PhoneEnc     string `bun:"phone_enc"`
		EmailEnc     string `bun:"email_enc"`
		NotesEnc     string `bun:"notes_enc"`
		EncryptedDEK string `bun:"encrypted_dek"`
	}
	err := db.NewSelect().
		TableExpr("crm.customers").
		Column("phone_enc", "email_enc", "notes_enc", "encrypted_dek").
		Where("id = ?", env.Data.ID).
		Scan(context.Background(), &row)
	require.NoError(t, err)
	phoneEnc, emailEnc, notesEnc, encDEK := row.PhoneEnc, row.EmailEnc, row.NotesEnc, row.EncryptedDEK
	require.NotContains(t, phoneEnc, secretPhone)
	require.NotContains(t, emailEnc, secretEmail)
	require.NotContains(t, notesEnc, "Confidential")

	// Tamper ciphertext -> must fail GCM auth
	tampered := "AAAA" + phoneEnc[4:]
	dek, err := envelope.UnwrapDEK(encDEK, 1, env.Data.ID)
	require.NoError(t, err)
	defer crypto.ZeroBytes(dek)

	_, err = envelope.DecryptField(dek, tampered, env.Data.ID+":phone")
	require.ErrorIs(t, err, crypto.ErrInvalidCiphertext)

	// Wrong AAD (column swap) -> must fail GCM auth
	_, err = envelope.DecryptField(dek, phoneEnc, env.Data.ID+":email")
	require.ErrorIs(t, err, crypto.ErrInvalidCiphertext)

	// Wrong KEK -> must fail
	wrongEnv, err := crypto.NewEnvelopeCrypto(map[int16][]byte{1: bytes.Repeat([]byte{0xAA}, 32)}, 1)
	require.NoError(t, err)
	_, err = wrongEnv.UnwrapDEK(encDEK, 1, env.Data.ID)
	require.ErrorIs(t, err, crypto.ErrInvalidCiphertext)
}

func TestStrictValidationAndSecurityHardening(t *testing.T) {
	app, _, _, cleanup := setupSecurityApp(t)
	defer cleanup()

	// 1. Security Headers check
	respHealth, _ := sendRaw(t, app, http.MethodGet, "/healthz", "", nil, nil)
	require.Equal(t, http.StatusOK, respHealth.StatusCode)
	require.Equal(t, "nosniff", respHealth.Header.Get("X-Content-Type-Options"))
	require.Equal(t, "DENY", respHealth.Header.Get("X-Frame-Options"))
	require.NotEmpty(t, respHealth.Header.Get("X-Request-Id"))

	// 2. Missing Idempotency-Key
	respMissingKey, _ := sendRaw(t, app, http.MethodPost, "/api/v1/crm/customers", "application/json", []byte(`{}`), nil)
	require.Equal(t, http.StatusBadRequest, respMissingKey.StatusCode)

	// 3. Invalid Idempotency-Key (UUIDv4 instead of UUIDv7)
	k4 := uuid.New()
	respBadKey, _ := sendRaw(t, app, http.MethodPost, "/api/v1/crm/customers", "application/json", []byte(`{}`), map[string]string{
		"Idempotency-Key": k4.String(),
	})
	require.Equal(t, http.StatusUnprocessableEntity, respBadKey.StatusCode)

	// 4. Unknown field / mass-assignment rejection
	k7, _ := uuid.NewV7()
	unknownFieldBody := []byte(`{"name":"Test","phone":"081234567890","category":"b2b","status":"active","is_admin":true,"addresses":[{"label":"HQ","recipient_name":"A","recipient_phone":"081234567890","street":"Jl. Test No 1","city":"Bandung","province":"Jabar","postal_code":"40111","is_default":true}]}`)
	respUnknown, _ := sendRaw(t, app, http.MethodPost, "/api/v1/crm/customers", "application/json", unknownFieldBody, map[string]string{
		"Idempotency-Key": k7.String(),
	})
	require.Equal(t, http.StatusUnprocessableEntity, respUnknown.StatusCode)

	// 5. Unsupported Content-Type
	k7b, _ := uuid.NewV7()
	respCT, _ := sendRaw(t, app, http.MethodPost, "/api/v1/crm/customers", "text/plain", []byte(`hello`), map[string]string{
		"Idempotency-Key": k7b.String(),
	})
	require.Equal(t, http.StatusUnsupportedMediaType, respCT.StatusCode)

	// 6. Unknown query param & SQLi in sort_by
	respQ, _ := sendRaw(t, app, http.MethodGet, "/api/v1/crm/customers?admin=true", "", nil, nil)
	require.Equal(t, http.StatusUnprocessableEntity, respQ.StatusCode)

	respSQLi, _ := sendRaw(t, app, http.MethodGet, "/api/v1/crm/customers?sort_by=name;DROP%20TABLE%20crm.customers", "", nil, nil)
	require.Equal(t, http.StatusUnprocessableEntity, respSQLi.StatusCode)
}
