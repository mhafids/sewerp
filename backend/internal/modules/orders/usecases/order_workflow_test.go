package usecases

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/database"
	couriersuc "github.com/hikuga/sewerp/backend/internal/modules/couriers/usecases"
	custentities "github.com/hikuga/sewerp/backend/internal/modules/customers/entities"
	custrepo "github.com/hikuga/sewerp/backend/internal/modules/customers/repositories"
	custuc "github.com/hikuga/sewerp/backend/internal/modules/customers/usecases"
	notifuc "github.com/hikuga/sewerp/backend/internal/modules/notifications/usecases"
	"github.com/hikuga/sewerp/backend/internal/modules/orders/entities"
	"github.com/hikuga/sewerp/backend/internal/modules/orders/model"
	ordrepo "github.com/hikuga/sewerp/backend/internal/modules/orders/repositories"
	srgentities "github.com/hikuga/sewerp/backend/internal/modules/surcharges/entities"
	srgrepo "github.com/hikuga/sewerp/backend/internal/modules/surcharges/repositories"
	srguc "github.com/hikuga/sewerp/backend/internal/modules/surcharges/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

// workflowEnv holds the real DB-backed dependencies for the workflow unit
// tests. The courier usecase is intentionally nil: ShipOrder and CompleteOrder
// skip the fulfillment module when curUC == nil, keeping these tests focused
// on the order workflow itself (block chain, guards, status transitions).
type workflowEnv struct {
	db    *bun.DB
	cfg   config.Config
	cust  custuc.CustomerUsecase
	srg   srguc.SurchargeUsecase
	order OrderUsecase
}

func setupWorkflowEnv(t *testing.T) workflowEnv {
	t.Helper()
	_ = godotenv.Load("../../../../.env")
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

	db, err := database.NewBunDB(cfg.DatabaseURL, cfg.DBPool())
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, database.MigrateUp(context.Background(), db))

	envelope, err := crypto.NewEnvelopeCrypto(cfg.KEKs, cfg.ActiveKEKVer)
	require.NoError(t, err)

	custRepo := custrepo.NewCustomerRepository(db)
	custUC := custuc.NewCustomerUsecase(custRepo, envelope, cfg.BlindIndexKey)
	srgUC := srguc.NewSurchargeUsecase(srgrepo.NewSurchargeRepository(db), envelope)
	ordRepo := ordrepo.NewOrderRepository(db, envelope, cfg.BlindIndexKey)
	// notifier nil: notify() is a no-op without it; courier UC nil (see workflowEnv).
	ordUC := NewOrderUsecase(ordRepo, custUC, srgUC, couriersuc.CourierUsecase{}, notifuc.NotificationUsecase{}, OrderOptions{})

	return workflowEnv{db: db, cfg: cfg, cust: custUC, srg: srgUC, order: ordUC}
}

// newWorkflowCustomer creates a real customer row (CreateOrder resolves the
// customer) with a unique name and registers a hard-delete cleanup.
func newWorkflowCustomer(t *testing.T, env workflowEnv) custentities.Customer {
	t.Helper()
	ctx := context.Background()
	suffix := time.Now().UnixNano()
	addrID, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	cust := custentities.Customer{
		Name:     fmt.Sprintf("PT Workflow Uji %d", suffix),
		Phone:    fmt.Sprintf("08123456%04d", suffix%10000),
		Email:    fmt.Sprintf("workflow-%d@uji.test", suffix),
		Category: custentities.CategoryB2B,
		Status:   custentities.StatusActive,
		Addresses: []custentities.CustomerAddress{{
			ID:             addrID,
			Label:          "Gudang",
			RecipientName:  "Rina Uji",
			RecipientPhone: "081234567890",
			Street:         "Jl. Workflow No. 1",
			City:           "Bandung",
			Province:       "Jawa Barat",
			PostalCode:     "40111",
			IsDefault:      true,
		}},
	}
	created, err := env.cust.CreateCustomer(ctx, cust)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = env.db.NewDelete().TableExpr("crm.customer_addresses").Where("customer_id = ?", created.ID).Exec(context.Background())
		_, _ = env.db.NewDelete().TableExpr("crm.customers").Where("id = ?", created.ID).Exec(context.Background())
	})
	return created
}

// newWorkflowPerOrderSurcharge creates a real per-order surcharge row.
func newWorkflowPerOrderSurcharge(t *testing.T, env workflowEnv, amount int64) srgentities.Surcharge {
	t.Helper()
	srg := srgentities.Surcharge{
		Name:        fmt.Sprintf("Surcharge Workflow %d", time.Now().UnixNano()),
		Scope:       srgentities.ScopePerOrder,
		Amount:      amount,
		Description: "Surcharge uji workflow order",
		Status:      srgentities.StatusActive,
	}
	created, err := env.srg.CreateSurcharge(context.Background(), srg)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = env.db.NewDelete().TableExpr("crm.surcharges").Where("id = ?", created.ID).Exec(context.Background())
	})
	return created
}

// cleanupOrderData hard-deletes every row an order (and its workflow) created
// in the shared persistent test database.
func cleanupOrderData(t *testing.T, db *bun.DB, orderID uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	_, _ = db.NewDelete().TableExpr("ordering.order_blocks").Where("order_id = ?", orderID).Exec(ctx)
	_, _ = db.NewDelete().TableExpr("ordering.order_item_sizes").
		Where("order_item_id IN (SELECT id FROM ordering.order_items WHERE order_id = ?)", orderID).Exec(ctx)
	_, _ = db.NewDelete().TableExpr("ordering.order_items").Where("order_id = ?", orderID).Exec(ctx)
	_, _ = db.NewDelete().TableExpr("ordering.order_shipments").Where("order_id = ?", orderID).Exec(ctx)
	_, _ = db.NewDelete().TableExpr("billing.payments").Where("order_id = ?", orderID).Exec(ctx)
	_, _ = db.NewDelete().TableExpr("ordering.orders").Where("id = ?", orderID).Exec(ctx)
}

// newWorkflowDraftOrder creates a draft order for the given customer and
// registers cleanup of all its rows (blocks, items, sizes, payments, order).
func newWorkflowDraftOrder(t *testing.T, env workflowEnv, custID, perOrderSrgID uuid.UUID, name string) entities.Order {
	t.Helper()
	req := model.OrderFormRequest{
		CustomerID:           custID.String(),
		Name:                 name,
		Description:          "Order uji workflow",
		ShippingFee:          20000,
		PerOrderSurchargeIDs: []string{perOrderSrgID.String()},
		Items: []model.OrderDetailItemInput{{
			ProductName:         "Kaos Workflow",
			Description:         "Kaos lengan pendek uji",
			PerItemSurchargeIDs: []string{},
			Sizes: []model.OrderSizeRowInput{{
				Size:                "L",
				Qty:                 10,
				UnitPrice:           50000,
				PerSizeSurchargeIDs: []string{},
			}},
		}},
	}
	ord, err := env.order.CreateOrder(context.Background(), req)
	require.NoError(t, err)
	t.Cleanup(func() { cleanupOrderData(t, env.db, ord.ID) })
	return ord
}

// workflowFixtures bundles the reusable per-test fixtures.
type workflowFixtures struct {
	env    workflowEnv
	custID uuid.UUID
	srgID  uuid.UUID
	runTag int64
}

func newWorkflowFixtures(t *testing.T) workflowFixtures {
	t.Helper()
	env := setupWorkflowEnv(t)
	cust := newWorkflowCustomer(t, env)
	srg := newWorkflowPerOrderSurcharge(t, env, 7000)
	return workflowFixtures{env: env, custID: cust.ID, srgID: srg.ID, runTag: time.Now().UnixNano()}
}

func (f workflowFixtures) draftOrder(t *testing.T, label string) entities.Order {
	t.Helper()
	return newWorkflowDraftOrder(t, f.env, f.custID, f.srgID,
		fmt.Sprintf("Order %s %d", label, f.runTag))
}

// workflowShipRequest builds a minimal valid ship request. SizeBytes must be
// set (ShipOrder dereferences the pointer).
func workflowShipRequest(t *testing.T) model.OrderShipRequest {
	t.Helper()
	id, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	size := int64(12345)
	return model.OrderShipRequest{
		CourierID:      id.String(),
		WeightGrams:    1000,
		LengthCm:       30,
		WidthCm:        20,
		HeightCm:       10,
		TrackingNumber: fmt.Sprintf("WF%d", time.Now().UnixNano()%100000000),
		ReceiptPhotos: []model.OrderReceiptPhotoInput{{
			FileName:  "bukti-kirim.webp",
			MimeType:  "image/webp",
			URL:       "https://storage.test/bukti/bukti-kirim.webp",
			SizeBytes: &size,
		}},
	}
}

func workflowPayRequest(scheme string) model.OrderPayRequest {
	return model.OrderPayRequest{Scheme: scheme, PaymentGatewayID: "manual-uji-workflow"}
}

func TestOrderWorkflowHappyPath(t *testing.T) {
	f := newWorkflowFixtures(t)
	ctx := context.Background()
	ord := f.draftOrder(t, "HappyPath")

	// Draft: genesis block only, chain verifies.
	require.Equal(t, entities.StatusDraft, ord.Status)
	require.Equal(t, int64(527000), ord.GrandTotal) // 10x50.000 + 7.000 + 20.000 ongkir
	require.Len(t, ord.Blocks, 1)
	require.Equal(t, 0, ord.Blocks[0].BlockIndex)
	require.Equal(t, uuid.Nil, ord.Blocks[0].PrevBlockID)
	require.Equal(t, entities.GenesisPrevHash, ord.Blocks[0].PrevHash)
	require.True(t, entities.VerifyOrderBlocks(ord.Blocks))
	require.True(t, ord.ChainValid)

	// Draft -> Process (waiting-payment).
	processed, err := f.env.order.ProcessOrder(ctx, ord.ID)
	require.NoError(t, err)
	require.Equal(t, entities.StatusWaitingPayment, processed.Status)
	require.Len(t, processed.Blocks, 2)

	// Process -> pay in full (payment moves waiting-payment to process).
	paid, err := f.env.order.PayOrder(ctx, ord.ID, workflowPayRequest("cash"))
	require.NoError(t, err)
	require.Equal(t, entities.StatusProcess, paid.Status)
	require.Equal(t, ord.GrandTotal, paid.PaidAmount)
	require.Len(t, paid.Blocks, 3)

	// Process -> QC passed (stays process, qc_ready flips).
	qc, err := f.env.order.SubmitQC(ctx, ord.ID, model.OrderQcRequest{QCReady: true})
	require.NoError(t, err)
	require.Equal(t, entities.StatusProcess, qc.Status)
	require.True(t, qc.QCReady)
	require.Len(t, qc.Blocks, 4)

	// Ship: order shipment stored, status -> shipment.
	shipped, err := f.env.order.ShipOrder(ctx, ord.ID, workflowShipRequest(t))
	require.NoError(t, err)
	require.Equal(t, entities.StatusShipment, shipped.Status)
	require.NotNil(t, shipped.Shipment)
	require.NotEmpty(t, shipped.Shipment.TrackingNumber)
	require.Len(t, shipped.Blocks, 5)

	// Complete only allowed when fully paid and shipped.
	completed, err := f.env.order.CompleteOrder(ctx, ord.ID)
	require.NoError(t, err)
	require.Equal(t, entities.StatusCompleted, completed.Status)
	require.Len(t, completed.Blocks, 6)

	// Whole chain verifies after every transition.
	final, err := f.env.order.GetOrderDetail(ctx, ord.ID)
	require.NoError(t, err)
	require.Len(t, final.Blocks, 6)
	require.True(t, entities.VerifyOrderBlocks(final.Blocks))
	require.True(t, final.ChainValid)
}

func TestOrderWorkflowShipBeforeQC(t *testing.T) {
	f := newWorkflowFixtures(t)
	ord := f.draftOrder(t, "ShipBeforeQC")

	_, err := f.env.order.ProcessOrder(context.Background(), ord.ID)
	require.NoError(t, err)

	// Ship requires status Process (+ QC ready); waiting-payment must be rejected.
	_, err = f.env.order.ShipOrder(context.Background(), ord.ID, workflowShipRequest(t))
	require.ErrorIs(t, err, sharedentities.ErrValidation)
}

func TestOrderWorkflowShipWithoutQCPass(t *testing.T) {
	f := newWorkflowFixtures(t)
	ord := f.draftOrder(t, "ShipNoQC")

	ctx := context.Background()
	_, err := f.env.order.ProcessOrder(ctx, ord.ID)
	require.NoError(t, err)
	// Payment moves the order from waiting_payment to process, the only
	// state where QC can be submitted.
	_, err = f.env.order.PayOrder(ctx, ord.ID, workflowPayRequest("cash"))
	require.NoError(t, err)
	_, err = f.env.order.SubmitQC(ctx, ord.ID, model.OrderQcRequest{QCReady: false})
	require.NoError(t, err)

	_, err = f.env.order.ShipOrder(ctx, ord.ID, workflowShipRequest(t))
	require.ErrorIs(t, err, sharedentities.ErrValidation)
}

func TestOrderWorkflowProcessNonDraftOrder(t *testing.T) {
	f := newWorkflowFixtures(t)
	ord := f.draftOrder(t, "ProcessTwice")

	ctx := context.Background()
	_, err := f.env.order.ProcessOrder(ctx, ord.ID)
	require.NoError(t, err)

	_, err = f.env.order.ProcessOrder(ctx, ord.ID)
	require.ErrorIs(t, err, sharedentities.ErrValidation)
}

func TestOrderWorkflowCompleteBeforeShip(t *testing.T) {
	f := newWorkflowFixtures(t)
	ord := f.draftOrder(t, "CompleteEarly")

	ctx := context.Background()
	_, err := f.env.order.ProcessOrder(ctx, ord.ID)
	require.NoError(t, err)
	_, err = f.env.order.PayOrder(ctx, ord.ID, workflowPayRequest("cash"))
	require.NoError(t, err)

	// Fully paid but never shipped: completion must be rejected.
	_, err = f.env.order.CompleteOrder(ctx, ord.ID)
	require.ErrorIs(t, err, sharedentities.ErrValidation)
}

func TestOrderWorkflowPayGuards(t *testing.T) {
	f := newWorkflowFixtures(t)
	ord := f.draftOrder(t, "PayGuards")
	ctx := context.Background()

	// Draft orders cannot be paid.
	_, err := f.env.order.PayOrder(ctx, ord.ID, workflowPayRequest("cash"))
	require.ErrorIs(t, err, sharedentities.ErrValidation)

	_, err = f.env.order.ProcessOrder(ctx, ord.ID)
	require.NoError(t, err)

	// DP scheme: 25% of 527000.
	partial, err := f.env.order.PayOrder(ctx, ord.ID, model.OrderPayRequest{
		Scheme: "dp", DPPercent: intPtr(25), PaymentGatewayID: "manual-uji-workflow",
	})
	require.NoError(t, err)
	require.Equal(t, int64(131750), partial.PaidAmount)

	// Second DP installment caps at the remaining amount.
	rest, err := f.env.order.PayOrder(ctx, ord.ID, workflowPayRequest("cash"))
	require.NoError(t, err)
	require.Equal(t, ord.GrandTotal, rest.PaidAmount)

	// Already fully paid: further payments are rejected (zero remaining guard).
	_, err = f.env.order.PayOrder(ctx, ord.ID, workflowPayRequest("cash"))
	require.ErrorIs(t, err, sharedentities.ErrValidation)
}

func intPtr(v int) *int { return &v }

func TestOrderWorkflowUpdateNonDraftOrder(t *testing.T) {
	f := newWorkflowFixtures(t)
	ord := f.draftOrder(t, "UpdateNonDraft")

	ctx := context.Background()
	_, err := f.env.order.ProcessOrder(ctx, ord.ID)
	require.NoError(t, err)

	req := model.OrderFormRequest{
		CustomerID:           f.custID.String(),
		Name:                 fmt.Sprintf("Order Update Ditolak %d", f.runTag),
		PerOrderSurchargeIDs: []string{},
		Items: []model.OrderDetailItemInput{{
			ProductName:         "Kaos Update",
			Description:         "Kaos uji update",
			PerItemSurchargeIDs: []string{},
			Sizes: []model.OrderSizeRowInput{{
				Size: "M", Qty: 1, UnitPrice: 10000, PerSizeSurchargeIDs: []string{},
			}},
		}},
	}
	_, err = f.env.order.UpdateOrder(ctx, ord.ID, req)
	require.ErrorIs(t, err, sharedentities.ErrValidation)
}

func TestOrderWorkflowUnknownIDsReturnNotFound(t *testing.T) {
	f := newWorkflowFixtures(t)
	ctx := context.Background()
	ghost, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)

	_, err = f.env.order.GetOrderDetail(ctx, ghost)
	require.ErrorIs(t, err, sharedentities.ErrNotFound)

	_, err = f.env.order.ProcessOrder(ctx, ghost)
	require.ErrorIs(t, err, sharedentities.ErrNotFound)

	_, err = f.env.order.SubmitQC(ctx, ghost, model.OrderQcRequest{QCReady: true})
	require.ErrorIs(t, err, sharedentities.ErrNotFound)

	_, err = f.env.order.ShipOrder(ctx, ghost, workflowShipRequest(t))
	require.ErrorIs(t, err, sharedentities.ErrNotFound)

	_, err = f.env.order.CompleteOrder(ctx, ghost)
	require.ErrorIs(t, err, sharedentities.ErrNotFound)

	_, err = f.env.order.PayOrder(ctx, ghost, workflowPayRequest("cash"))
	require.ErrorIs(t, err, sharedentities.ErrNotFound)
}
