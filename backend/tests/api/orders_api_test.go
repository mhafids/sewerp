package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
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
	infrahttp "github.com/hikuga/sewerp/backend/internal/infrastructure/http"
	couriersuc "github.com/hikuga/sewerp/backend/internal/modules/couriers/usecases"
	custentities "github.com/hikuga/sewerp/backend/internal/modules/customers/entities"
	custrepo "github.com/hikuga/sewerp/backend/internal/modules/customers/repositories"
	custuc "github.com/hikuga/sewerp/backend/internal/modules/customers/usecases"
	notifuc "github.com/hikuga/sewerp/backend/internal/modules/notifications/usecases"
	ordctl "github.com/hikuga/sewerp/backend/internal/modules/orders/controller"
	"github.com/hikuga/sewerp/backend/internal/modules/orders/entities"
	"github.com/hikuga/sewerp/backend/internal/modules/orders/model"
	ordrepo "github.com/hikuga/sewerp/backend/internal/modules/orders/repositories"
	orduc "github.com/hikuga/sewerp/backend/internal/modules/orders/usecases"
	srgentities "github.com/hikuga/sewerp/backend/internal/modules/surcharges/entities"
	srgrepo "github.com/hikuga/sewerp/backend/internal/modules/surcharges/repositories"
	srguc "github.com/hikuga/sewerp/backend/internal/modules/surcharges/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

// ordersTestEnv bundles the HTTP app with the assets needed to build payloads.
type ordersTestEnv struct {
	app     *fiber.App
	db      *bun.DB
	cfg     config.Config
	custUC  custuc.CustomerUsecase
	srgUC   srguc.SurchargeUsecase
	custID  uuid.UUID
	srgID   uuid.UUID
	suffix  int64
	cleanup func()
}

// setupOrdersTestApp builds the standard test app and additionally mounts the
// orders routes (setupFullTestApp intentionally does not register them).
func setupOrdersTestApp(t *testing.T) ordersTestEnv {
	t.Helper()
	app, db, cfg, cleanup := setupFullTestApp(t)

	envelope, err := crypto.NewEnvelopeCrypto(cfg.KEKs, cfg.ActiveKEKVer)
	require.NoError(t, err)

	custRepo := custrepo.NewCustomerRepository(db)
	custUC := custuc.NewCustomerUsecase(custRepo, envelope, cfg.BlindIndexKey)
	srgUC := srguc.NewSurchargeUsecase(srgrepo.NewSurchargeRepository(db), envelope)
	ordRepo := ordrepo.NewOrderRepository(db, envelope, cfg.BlindIndexKey)
	ordUC := orduc.NewOrderUsecase(ordRepo, custUC, srgUC, couriersuc.CourierUsecase{}, notifuc.NotificationUsecase{}, orduc.OrderOptions{})
	ordCtl := ordctl.NewOrderController(ordUC, sharedmodel.NewStrictValidator())
	idempRepo := custrepo.NewIdempotencyRepository(db)
	infrahttp.RegisterOrderRoutes(app, ordCtl, idempRepo)

	env := ordersTestEnv{
		app: app, db: db, cfg: cfg, custUC: custUC, srgUC: srgUC,
		suffix: time.Now().UnixNano(), cleanup: cleanup,
	}
	env.custID = env.createCustomer(t)
	env.srgID = env.createSurcharge(t)
	return env
}

func (e ordersTestEnv) createCustomer(t *testing.T) uuid.UUID {
	t.Helper()
	suffix := time.Now().UnixNano()
	addrID, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	cust, err := e.custUC.CreateCustomer(context.Background(), custentities.Customer{
		Name:     fmt.Sprintf("Order API Cust %d", suffix),
		Phone:    fmt.Sprintf("08123457%04d", suffix%10000),
		Email:    fmt.Sprintf("order-api-%d@uji.test", suffix),
		Category: custentities.CategoryB2B,
		Status:   custentities.StatusActive,
		Addresses: []custentities.CustomerAddress{{
			ID:             addrID,
			Label:          "Gudang",
			RecipientName:  "Rina API",
			RecipientPhone: "081234567890",
			Street:         "Jl. Order API No. 1",
			City:           "Bandung",
			Province:       "Jawa Barat",
			PostalCode:     "40111",
			IsDefault:      true,
		}},
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = e.db.NewDelete().TableExpr("crm.customer_addresses").Where("customer_id = ?", cust.ID).Exec(context.Background())
		_, _ = e.db.NewDelete().TableExpr("crm.customers").Where("id = ?", cust.ID).Exec(context.Background())
	})
	return cust.ID
}

func (e ordersTestEnv) createSurcharge(t *testing.T) uuid.UUID {
	t.Helper()
	srg, err := e.srgUC.CreateSurcharge(context.Background(), srgentities.Surcharge{
		Name:        fmt.Sprintf("Surcharge Order API %d", time.Now().UnixNano()),
		Scope:       srgentities.ScopePerOrder,
		Amount:      5000,
		Description: "Surcharge uji API order",
		Status:      srgentities.StatusActive,
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = e.db.NewDelete().TableExpr("crm.surcharges").Where("id = ?", srg.ID).Exec(context.Background())
	})
	return srg.ID
}

// orderForm builds a valid create/update payload.
func (e ordersTestEnv) orderForm(label string) model.OrderFormRequest {
	return model.OrderFormRequest{
		CustomerID:           e.custID.String(),
		Name:                 fmt.Sprintf("Order %s %d", label, e.suffix),
		Description:          "Order dibuat oleh test API",
		ShippingFee:          15000,
		PerOrderSurchargeIDs: []string{e.srgID.String()},
		Items: []model.OrderDetailItemInput{{
			ProductName:         "Kaos API",
			Description:         "Kaos uji API",
			Mockups:             []model.OrderMockupInput{mockupInput()},
			PerItemSurchargeIDs: []string{},
			Sizes: []model.OrderSizeRowInput{{
				Size:                "M",
				Qty:                 2,
				UnitPrice:           25000,
				PerSizeSurchargeIDs: []string{},
			}},
		}},
	}
}

func mockupInput() model.OrderMockupInput {
	size := int64(4096)
	return model.OrderMockupInput{
		FileName:  "mockup-api.webp",
		MimeType:  "image/webp",
		URL:       "https://storage.test/mockup/mockup-api.webp",
		SizeBytes: &size,
	}
}

func idemHeaders(t *testing.T) map[string]string {
	t.Helper()
	key, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	return map[string]string{"Idempotency-Key": key.String()}
}

func (e ordersTestEnv) cleanupOrder(orderID uuid.UUID) {
	ctx := context.Background()
	_, _ = e.db.NewDelete().TableExpr("ordering.order_blocks").Where("order_id = ?", orderID).Exec(ctx)
	_, _ = e.db.NewDelete().TableExpr("ordering.order_item_sizes").
		Where("order_item_id IN (SELECT id FROM ordering.order_items WHERE order_id = ?)", orderID).Exec(ctx)
	_, _ = e.db.NewDelete().TableExpr("ordering.order_items").Where("order_id = ?", orderID).Exec(ctx)
	_, _ = e.db.NewDelete().TableExpr("ordering.order_shipments").Where("order_id = ?", orderID).Exec(ctx)
	_, _ = e.db.NewDelete().TableExpr("billing.payments").Where("order_id = ?", orderID).Exec(ctx)
	_, _ = e.db.NewDelete().TableExpr("ordering.orders").Where("id = ?", orderID).Exec(ctx)
}

// createOrder POSTs a valid order and returns its id, registering cleanup.
func (e ordersTestEnv) createOrder(t *testing.T) uuid.UUID {
	t.Helper()
	resp, raw := doReq(t, e.app, http.MethodPost, "/api/v1/ordering/orders", e.orderForm("Create"), idemHeaders(t))
	require.Equal(t, http.StatusCreated, resp.StatusCode, string(raw))
	var env sharedmodel.APIResponse[model.OrderResponse]
	require.NoError(t, json.Unmarshal(raw, &env))
	id, err := sharedentities.ParseUUIDv7(env.Data.ID)
	require.NoError(t, err)
	t.Cleanup(func() { e.cleanupOrder(id) })
	return id
}

func (e ordersTestEnv) shipPayload(t *testing.T) model.OrderShipRequest {
	t.Helper()
	courierID, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	size := int64(2048)
	return model.OrderShipRequest{
		CourierID:      courierID.String(),
		WeightGrams:    1000,
		LengthCm:       30,
		WidthCm:        20,
		HeightCm:       10,
		TrackingNumber: fmt.Sprintf("API%d", time.Now().UnixNano()%100000000),
		ReceiptPhotos: []model.OrderReceiptPhotoInput{{
			FileName:  "bukti-api.webp",
			MimeType:  "image/webp",
			URL:       "https://storage.test/bukti/bukti-api.webp",
			SizeBytes: &size,
		}},
	}
}

func TestOrdersAPILifecycle(t *testing.T) {
	env := setupOrdersTestApp(t)
	defer env.cleanup()

	// CREATE
	resp, raw := doReq(t, env.app, http.MethodPost, "/api/v1/ordering/orders", env.orderForm("Lifecycle"), idemHeaders(t))
	require.Equal(t, http.StatusCreated, resp.StatusCode, string(raw))
	var created sharedmodel.APIResponse[model.OrderResponse]
	require.NoError(t, json.Unmarshal(raw, &created))
	require.NotEmpty(t, created.Data.ID)
	require.Equal(t, entities.StatusDraft, entities.OrderWorkflowStatus(created.Data.Status))
	orderID, err := sharedentities.ParseUUIDv7(created.Data.ID)
	require.NoError(t, err)
	t.Cleanup(func() { env.cleanupOrder(orderID) })

	// LIST includes it (scoped by customer to keep the shared DB noise out).
	resp, raw = doReq(t, env.app, http.MethodGet,
		"/api/v1/ordering/orders?customer_ids="+env.custID.String(), nil, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	var list sharedmodel.PaginatedResponse[model.OrderResponse]
	require.NoError(t, json.Unmarshal(raw, &list))
	require.GreaterOrEqual(t, len(list.Data), 1)

	// DETAIL
	resp, raw = doReq(t, env.app, http.MethodGet, "/api/v1/ordering/orders/"+created.Data.ID, nil, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	var detail sharedmodel.APIResponse[model.OrderResponse]
	require.NoError(t, json.Unmarshal(raw, &detail))
	require.Equal(t, created.Data.ID, detail.Data.ID)
	require.NotEmpty(t, detail.Data.Items)

	// UPDATE draft
	upd := env.orderForm("Updated")
	upd.ShippingFee = 20000
	resp, raw = doReq(t, env.app, http.MethodPut, "/api/v1/ordering/orders/"+created.Data.ID, upd, idemHeaders(t))
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))

	// PROCESS -> waiting-payment
	resp, raw = doReq(t, env.app, http.MethodPost, "/api/v1/ordering/orders/"+created.Data.ID+"/process", nil, idemHeaders(t))
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	var processed sharedmodel.APIResponse[model.OrderResponse]
	require.NoError(t, json.Unmarshal(raw, &processed))
	require.Equal(t, entities.StatusWaitingPayment, entities.OrderWorkflowStatus(processed.Data.Status))

	// PAY -> process
	pay := model.OrderPayRequest{Scheme: "cash", PaymentGatewayID: "manual-api-test"}
	resp, raw = doReq(t, env.app, http.MethodPost, "/api/v1/ordering/orders/"+created.Data.ID+"/pay", pay, idemHeaders(t))
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	var paid sharedmodel.APIResponse[model.OrderResponse]
	require.NoError(t, json.Unmarshal(raw, &paid))
	require.Equal(t, entities.StatusProcess, entities.OrderWorkflowStatus(paid.Data.Status))
	require.Equal(t, paid.Data.GrandTotal, paid.Data.PaidAmount)

	// QC
	resp, raw = doReq(t, env.app, http.MethodPatch, "/api/v1/ordering/orders/"+created.Data.ID+"/qc",
		model.OrderQcRequest{QCReady: true}, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))

	// SHIP
	resp, raw = doReq(t, env.app, http.MethodPost, "/api/v1/ordering/orders/"+created.Data.ID+"/ship",
		env.shipPayload(t), idemHeaders(t))
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	var shipped sharedmodel.APIResponse[model.OrderResponse]
	require.NoError(t, json.Unmarshal(raw, &shipped))
	require.Equal(t, entities.StatusShipment, entities.OrderWorkflowStatus(shipped.Data.Status))
	require.NotNil(t, shipped.Data.Shipment)

	// COMPLETE
	resp, raw = doReq(t, env.app, http.MethodPost, "/api/v1/ordering/orders/"+created.Data.ID+"/complete", nil, idemHeaders(t))
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	var completed sharedmodel.APIResponse[model.OrderResponse]
	require.NoError(t, json.Unmarshal(raw, &completed))
	require.Equal(t, entities.StatusCompleted, entities.OrderWorkflowStatus(completed.Data.Status))
}

func TestOrdersAPIArchiveAndDelete(t *testing.T) {
	env := setupOrdersTestApp(t)
	defer env.cleanup()

	orderID := env.createOrder(t)
	path := "/api/v1/ordering/orders/" + orderID.String()

	resp, raw := doReq(t, env.app, http.MethodPatch, path+"/archive",
		model.OrderArchiveRequest{Archived: true}, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))

	resp, raw = doReq(t, env.app, http.MethodDelete, path, nil, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))

	resp, raw = doReq(t, env.app, http.MethodGet, path, nil, nil)
	require.Equal(t, http.StatusNotFound, resp.StatusCode, string(raw))
}

func TestOrdersAPINegativeCases(t *testing.T) {
	env := setupOrdersTestApp(t)
	defer env.cleanup()

	t.Run("missing idempotency key", func(t *testing.T) {
		resp, raw := doReq(t, env.app, http.MethodPost, "/api/v1/ordering/orders", env.orderForm("NoKey"), nil)
		require.Equal(t, http.StatusBadRequest, resp.StatusCode, string(raw))
		require.Contains(t, string(raw), "IDEMPOTENCY_KEY_MISSING")
	})

	t.Run("invalid idempotency key", func(t *testing.T) {
		resp, raw := doReq(t, env.app, http.MethodPost, "/api/v1/ordering/orders", env.orderForm("BadKey"),
			map[string]string{"Idempotency-Key": "not-a-uuid"})
		require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, string(raw))
		require.Contains(t, string(raw), "IDEMPOTENCY_KEY_INVALID")
	})

	t.Run("validation errors", func(t *testing.T) {
		bad := env.orderForm("Bad")
		bad.Name = ""
		resp, raw := doReq(t, env.app, http.MethodPost, "/api/v1/ordering/orders", bad, idemHeaders(t))
		require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, string(raw))
	})

	t.Run("unknown field rejected", func(t *testing.T) {
		body := map[string]any{
			"customer_id": env.custID.String(),
			"name":        "Unknown Field Order",
			"items":       []any{},
			"hacker":      "yes",
		}
		resp, raw := doReq(t, env.app, http.MethodPost, "/api/v1/ordering/orders", body, idemHeaders(t))
		require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, string(raw))
		require.Contains(t, string(raw), "UNKNOWN_FIELD")
	})

	t.Run("invalid uuid path", func(t *testing.T) {
		resp, raw := doReq(t, env.app, http.MethodGet, "/api/v1/ordering/orders/not-a-uuid", nil, nil)
		require.Equal(t, http.StatusNotFound, resp.StatusCode, string(raw))
	})

	t.Run("unknown order id", func(t *testing.T) {
		missing, err := sharedentities.NewUUIDv7()
		require.NoError(t, err)
		resp, raw := doReq(t, env.app, http.MethodGet, "/api/v1/ordering/orders/"+missing.String(), nil, nil)
		require.Equal(t, http.StatusNotFound, resp.StatusCode, string(raw))
	})

	t.Run("invalid status filter", func(t *testing.T) {
		resp, raw := doReq(t, env.app, http.MethodGet, "/api/v1/ordering/orders?status=bogus", nil, nil)
		require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, string(raw))
	})

	t.Run("malformed json", func(t *testing.T) {
		resp, raw := sendRaw(t, env.app, http.MethodPost, "/api/v1/ordering/orders",
			"application/json", []byte(`{"name":`), idemHeaders(t))
		require.Equal(t, http.StatusBadRequest, resp.StatusCode, string(raw))
	})

	t.Run("ship before process", func(t *testing.T) {
		orderID := env.createOrder(t)
		resp, raw := doReq(t, env.app, http.MethodPost,
			"/api/v1/ordering/orders/"+orderID.String()+"/ship", env.shipPayload(t), idemHeaders(t))
		require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, string(raw))
	})

	t.Run("pay a draft order", func(t *testing.T) {
		orderID := env.createOrder(t)
		pay := model.OrderPayRequest{Scheme: "cash", PaymentGatewayID: "manual-api-test"}
		resp, raw := doReq(t, env.app, http.MethodPost,
			"/api/v1/ordering/orders/"+orderID.String()+"/pay", pay, idemHeaders(t))
		require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, string(raw))
	})
}

// sendRaw posts a raw body (doReq only marshals Go values, which cannot
// produce malformed JSON).
func sendRaw(t *testing.T, app *fiber.App, method, target, contentType string, body []byte, headers map[string]string) (*http.Response, []byte) {
	t.Helper()
	req := httptest.NewRequest(method, target, bytes.NewReader(body))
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
