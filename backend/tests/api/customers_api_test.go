package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/hikuga/sewerp/backend/tests/testdb"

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

func setupTestApp(t *testing.T) (*fiber.App, func()) {
	t.Helper()
	require.NoError(t, testdb.Configure("api"))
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

	ctx := context.Background()
	require.NoError(t, database.MigrateUp(ctx, db))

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
	return app, func() { _ = db.Close() }
}

func doReq(t *testing.T, app *fiber.App, method, target string, body any, headers map[string]string) (*http.Response, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, target, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	respBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	_ = resp.Body.Close()
	return resp, respBytes
}

func newUUIDv7String(t *testing.T) string {
	t.Helper()
	u, err := uuid.NewV7()
	require.NoError(t, err)
	return u.String()
}

func TestCustomersAPIScenarios(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()

	// 1. Create with mandatory Idempotency-Key
	createPayload := map[string]any{
		"name":     "PT Uji Coba API",
		"phone":    "081234560001",
		"email":    "api@ujicoba.id",
		"category": "b2b",
		"status":   "active",
		"notes":    "Test create",
		"addresses": []map[string]any{
			{
				"label":           "Kantor",
				"recipient_name":  "Rina",
				"recipient_phone": "081234560001",
				"street":          "Jl. Asia Afrika No. 10",
				"city":            "Bandung",
				"province":        "Jawa Barat",
				"postal_code":     "40111",
				"is_default":      true,
			},
		},
	}

	idempKey := newUUIDv7String(t)
	resp, raw := doReq(t, app, http.MethodPost, "/api/v1/crm/customers", createPayload, map[string]string{
		"Idempotency-Key": idempKey,
	})
	require.Equal(t, http.StatusCreated, resp.StatusCode, string(raw))

	var createdEnv struct {
		Data model.CustomerResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &createdEnv))
	require.Equal(t, "PT Uji Coba API", createdEnv.Data.Name)
	require.NotEmpty(t, createdEnv.Data.Code)

	// 2. Idempotency replay
	respReplay, rawReplay := doReq(t, app, http.MethodPost, "/api/v1/crm/customers", createPayload, map[string]string{
		"Idempotency-Key": idempKey,
	})
	require.Equal(t, http.StatusCreated, respReplay.StatusCode)
	require.Equal(t, "true", respReplay.Header.Get("X-Idempotency-Replayed"))
	require.JSONEq(t, string(raw), string(rawReplay))

	// 3. Detail view-only
	respDetail, rawDetail := doReq(t, app, http.MethodGet, "/api/v1/crm/customers/"+createdEnv.Data.ID, nil, nil)
	require.Equal(t, http.StatusOK, respDetail.StatusCode, string(rawDetail))

	// 4. Update with Idempotency-Key
	updatePayload := createPayload
	updatePayload["name"] = "PT Uji Coba API Updated"
	updKey := newUUIDv7String(t)
	respUpd, rawUpd := doReq(t, app, http.MethodPut, "/api/v1/crm/customers/"+createdEnv.Data.ID, updatePayload, map[string]string{
		"Idempotency-Key": updKey,
	})
	require.Equal(t, http.StatusOK, respUpd.StatusCode, string(rawUpd))
	var updatedEnv struct {
		Data model.CustomerResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rawUpd, &updatedEnv))
	require.Equal(t, "PT Uji Coba API Updated", updatedEnv.Data.Name)

	// 5. Lookup (limit 20)
	respLookup, rawLookup := doReq(t, app, http.MethodGet, "/api/v1/crm/customers/search?q=Uji", nil, nil)
	require.Equal(t, http.StatusOK, respLookup.StatusCode, string(rawLookup))
	var lookupEnv struct {
		Data []model.CustomerLookupItem `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rawLookup, &lookupEnv))
	require.LessOrEqual(t, len(lookupEnv.Data), 20)
	require.NotEmpty(t, lookupEnv.Data)

	// 6. List with pagination, filters, search, order_by
	respList, rawList := doReq(t, app, http.MethodGet, fmt.Sprintf("/api/v1/crm/customers?page=1&per_page=10&status=active&category=b2b&sort_by=name&sort_dir=asc"), nil, nil)
	require.Equal(t, http.StatusOK, respList.StatusCode, string(rawList))
	var listEnv sharedmodel.PaginatedResponse[model.CustomerResponse]
	require.NoError(t, json.Unmarshal(rawList, &listEnv))
	require.Equal(t, 1, listEnv.Meta.Page)
	require.Equal(t, 10, listEnv.Meta.PerPage)
	require.Equal(t, 1000, listEnv.Meta.MaxDeliverable)

	// 7. 1000-record pagination cap enforcement
	respCap, _ := doReq(t, app, http.MethodGet, "/api/v1/crm/customers?page=11&per_page=100", nil, nil)
	require.Equal(t, http.StatusUnprocessableEntity, respCap.StatusCode)

	// 8. Cleanup (soft delete)
	respDel, _ := doReq(t, app, http.MethodDelete, "/api/v1/crm/customers/"+createdEnv.Data.ID, nil, nil)
	require.Equal(t, http.StatusOK, respDel.StatusCode)
}
