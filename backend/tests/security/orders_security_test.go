package security_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/config"
	infrahttp "github.com/hikuga/sewerp/backend/internal/infrastructure/http"
	couriersuc "github.com/hikuga/sewerp/backend/internal/modules/couriers/usecases"
	custentities "github.com/hikuga/sewerp/backend/internal/modules/customers/entities"
	custrepo "github.com/hikuga/sewerp/backend/internal/modules/customers/repositories"
	custuc "github.com/hikuga/sewerp/backend/internal/modules/customers/usecases"
	notifuc "github.com/hikuga/sewerp/backend/internal/modules/notifications/usecases"
	ordctl "github.com/hikuga/sewerp/backend/internal/modules/orders/controller"
	"github.com/hikuga/sewerp/backend/internal/modules/orders/model"
	ordrepo "github.com/hikuga/sewerp/backend/internal/modules/orders/repositories"
	orduc "github.com/hikuga/sewerp/backend/internal/modules/orders/usecases"
	srgentities "github.com/hikuga/sewerp/backend/internal/modules/surcharges/entities"
	srgrepo "github.com/hikuga/sewerp/backend/internal/modules/surcharges/repositories"
	srguc "github.com/hikuga/sewerp/backend/internal/modules/surcharges/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type ordersSecurityEnv struct {
	app    *fiber.App
	db     *bun.DB
	cfg    config.Config
	srgUC  srguc.SurchargeUsecase
	custID uuid.UUID
	srgID  uuid.UUID
}

func setupOrdersSecurityApp(t *testing.T) ordersSecurityEnv {
	t.Helper()
	app, db, envelope, cleanup := setupSecurityApp(t)
	t.Cleanup(cleanup)

	cfg, err := config.Load()
	require.NoError(t, err)

	custRepo := custrepo.NewCustomerRepository(db)
	custUC := custuc.NewCustomerUsecase(custRepo, envelope, cfg.BlindIndexKey)
	srgUC := srguc.NewSurchargeUsecase(srgrepo.NewSurchargeRepository(db), envelope)
	ordRepo := ordrepo.NewOrderRepository(db, envelope, cfg.BlindIndexKey)
	ordUC := orduc.NewOrderUsecase(ordRepo, custUC, srgUC, couriersuc.CourierUsecase{}, notifuc.NotificationUsecase{}, orduc.OrderOptions{})
	ordCtl := ordctl.NewOrderController(ordUC, sharedmodel.NewStrictValidator())
	idempRepo := custrepo.NewIdempotencyRepository(db)
	infrahttp.RegisterOrderRoutes(app, ordCtl, idempRepo)

	env := ordersSecurityEnv{app: app, db: db, cfg: cfg, srgUC: srgUC}

	suffix := time.Now().UnixNano()
	addrID, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	cust, err := custUC.CreateCustomer(context.Background(), custentities.Customer{
		Name:     fmt.Sprintf("Security Order Cust %d", suffix),
		Phone:    fmt.Sprintf("08123458%04d", suffix%10000),
		Email:    fmt.Sprintf("order-sec-%d@uji.test", suffix),
		Category: custentities.CategoryB2B,
		Status:   custentities.StatusActive,
		Addresses: []custentities.CustomerAddress{{
			ID:             addrID,
			Label:          "Gudang",
			RecipientName:  "Rina Sec",
			RecipientPhone: "081234567890",
			Street:         "Jl. Security No. 1",
			City:           "Bandung",
			Province:       "Jawa Barat",
			PostalCode:     "40111",
			IsDefault:      true,
		}},
	})
	require.NoError(t, err)
	env.custID = cust.ID
	t.Cleanup(func() {
		_, _ = db.NewDelete().TableExpr("crm.customer_addresses").Where("customer_id = ?", cust.ID).Exec(context.Background())
		_, _ = db.NewDelete().TableExpr("crm.customers").Where("id = ?", cust.ID).Exec(context.Background())
	})

	srg, err := srgUC.CreateSurcharge(context.Background(), srgentities.Surcharge{
		Name:        fmt.Sprintf("Security Surcharge %d", suffix),
		Scope:       srgentities.ScopePerOrder,
		Amount:      5000,
		Description: "Surcharge uji security order",
		Status:      srgentities.StatusActive,
	})
	require.NoError(t, err)
	env.srgID = srg.ID
	t.Cleanup(func() {
		_, _ = db.NewDelete().TableExpr("crm.surcharges").Where("id = ?", srg.ID).Exec(context.Background())
	})
	return env
}

func (e ordersSecurityEnv) form(label string) model.OrderFormRequest {
	return model.OrderFormRequest{
		CustomerID:           e.custID.String(),
		Name:                 fmt.Sprintf("Order Sec %s %d", label, time.Now().UnixNano()),
		Description:          "Order keamanan",
		ShippingFee:          15000,
		PerOrderSurchargeIDs: []string{e.srgID.String()},
		Items: []model.OrderDetailItemInput{{
			ProductName:         "Kaos Sec",
			Description:         "Kaos security",
			Mockups:             []model.OrderMockupInput{secMockup()},
			PerItemSurchargeIDs: []string{},
			Sizes: []model.OrderSizeRowInput{{
				Size: "L", Qty: 1, UnitPrice: 25000, PerSizeSurchargeIDs: []string{},
			}},
		}},
	}
}

func secMockup() model.OrderMockupInput {
	size := int64(1024)
	return model.OrderMockupInput{
		FileName: "mockup-sec.webp", MimeType: "image/webp",
		URL: "https://storage.test/mockup/mockup-sec.webp", SizeBytes: &size,
	}
}

func secIdem(t *testing.T) map[string]string {
	t.Helper()
	key, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	return map[string]string{"Idempotency-Key": key.String()}
}

func secReq(t *testing.T, app *fiber.App, method, target string, body any, headers map[string]string) (*http.Response, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(b)
	}
	return secRawReq(t, app, method, target, "application/json", reader, headers)
}

func secRawReq(t *testing.T, app *fiber.App, method, target, contentType string, reader io.Reader, headers map[string]string) (*http.Response, []byte) {
	t.Helper()
	req := httptest.NewRequest(method, target, reader)
	req.Header.Set("Content-Type", contentType)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	_ = resp.Body.Close()
	return resp, raw
}

// secCreateOrder creates a valid order, registering full row cleanup.
func (e ordersSecurityEnv) secCreateOrder(t *testing.T) (uuid.UUID, sharedmodel.APIResponse[model.OrderResponse]) {
	t.Helper()
	resp, raw := secReq(t, e.app, http.MethodPost, "/api/v1/ordering/orders", e.form("Create"), secIdem(t))
	require.Equal(t, http.StatusCreated, resp.StatusCode, string(raw))
	var env sharedmodel.APIResponse[model.OrderResponse]
	require.NoError(t, json.Unmarshal(raw, &env))
	id, err := sharedentities.ParseUUIDv7(env.Data.ID)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx := context.Background()
		_, _ = e.db.NewDelete().TableExpr("ordering.order_blocks").Where("order_id = ?", id).Exec(ctx)
		_, _ = e.db.NewDelete().TableExpr("ordering.order_item_sizes").
			Where("order_item_id IN (SELECT id FROM ordering.order_items WHERE order_id = ?)", id).Exec(ctx)
		_, _ = e.db.NewDelete().TableExpr("ordering.order_items").Where("order_id = ?", id).Exec(ctx)
		_, _ = e.db.NewDelete().TableExpr("ordering.order_shipments").Where("order_id = ?", id).Exec(ctx)
		_, _ = e.db.NewDelete().TableExpr("billing.payments").Where("order_id = ?", id).Exec(ctx)
		_, _ = e.db.NewDelete().TableExpr("ordering.orders").Where("id = ?", id).Exec(ctx)
	})
	return id, env
}

func TestOrdersSecurityTamperedBlockChain(t *testing.T) {
	env := setupOrdersSecurityApp(t)
	orderID, _ := env.secCreateOrder(t)

	// Tamper with the stored ciphertext of the genesis block.
	_, err := env.db.NewUpdate().TableExpr("ordering.order_blocks").
		Set("payload_enc = ?", "dGFtcGVyZWQtY2lwaGVydGV4dA==").
		Where("order_id = ?", orderID).Exec(context.Background())
	require.NoError(t, err)

	resp, raw := secReq(t, env.app, http.MethodGet, "/api/v1/ordering/orders/"+orderID.String(), nil, nil)
	// Either the detail is returned with chain_valid=false, or the service
	// refuses with a clean error. In no case may ciphertext leak to the client.
	require.NotEqual(t, http.StatusInternalServerError, resp.StatusCode, string(raw))
	require.NotContains(t, string(raw), "dGFtcGVyZWQtY2lwaGVydGV4dA==")
	if resp.StatusCode == http.StatusOK {
		var detail sharedmodel.APIResponse[model.OrderResponse]
		require.NoError(t, json.Unmarshal(raw, &detail))
		require.False(t, detail.Data.ChainValid, "tampered chain must not validate")
	}
}

func TestOrdersSecurityUnknownFieldAndXSS(t *testing.T) {
	env := setupOrdersSecurityApp(t)

	body := map[string]any{
		"customer_id": env.custID.String(),
		"name":        "Valid Name",
		"items":       []any{},
		"is_admin":    true,
	}
	resp, raw := secReq(t, env.app, http.MethodPost, "/api/v1/ordering/orders", body, secIdem(t))
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, string(raw))
	require.Contains(t, string(raw), "UNKNOWN_FIELD")

	// Script payload: accepted as inert text or rejected, never reflected
	// unescaped by the JSON encoder.
	xss := env.form("XSS")
	xss.Name = `<script>alert(1)</script>`
	resp, raw = secReq(t, env.app, http.MethodPost, "/api/v1/ordering/orders", xss, secIdem(t))
	require.NotEqual(t, http.StatusInternalServerError, resp.StatusCode, string(raw))
	require.NotContains(t, string(raw), "<script>")
}

func TestOrdersSecurityIdempotencyMismatch(t *testing.T) {
	env := setupOrdersSecurityApp(t)
	headers := secIdem(t)

	resp, raw := secReq(t, env.app, http.MethodPost, "/api/v1/ordering/orders", env.form("First"), headers)
	require.Equal(t, http.StatusCreated, resp.StatusCode, string(raw))

	// Same key, different payload → mismatch.
	resp, raw = secReq(t, env.app, http.MethodPost, "/api/v1/ordering/orders", env.form("Second"), headers)
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, string(raw))
	require.Contains(t, string(raw), "IDEMPOTENCY_MISMATCH")
}

func TestOrdersSecurityPathTraversalFileName(t *testing.T) {
	env := setupOrdersSecurityApp(t)

	form := env.form("Traversal")
	form.Items[0].Mockups[0].FileName = "../../../../etc/passwd"
	resp, raw := secReq(t, env.app, http.MethodPost, "/api/v1/ordering/orders", form, secIdem(t))
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, string(raw))
	require.True(t,
		strings.Contains(string(raw), "VALIDATION_FAILED") || strings.Contains(string(raw), "UNKNOWN_FIELD"),
		string(raw))
}

func TestOrdersSecurityPerPageClamped(t *testing.T) {
	env := setupOrdersSecurityApp(t)

	resp, raw := secReq(t, env.app, http.MethodGet, "/api/v1/ordering/orders?per_page=100000", nil, nil)
	require.NotEqual(t, http.StatusInternalServerError, resp.StatusCode, string(raw))
	if resp.StatusCode == http.StatusOK {
		var list sharedmodel.PaginatedResponse[model.OrderResponse]
		require.NoError(t, json.Unmarshal(raw, &list))
		require.LessOrEqual(t, list.Meta.PerPage, sharedmodel.MaxPerPage)
		require.LessOrEqual(t, len(list.Data), sharedmodel.MaxDeliverableRows)
	} else {
		require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, string(raw))
	}
}
