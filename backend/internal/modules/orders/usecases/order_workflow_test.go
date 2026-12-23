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
	calentities "github.com/hikuga/sewerp/backend/internal/modules/calendar/entities"
	calrepo "github.com/hikuga/sewerp/backend/internal/modules/calendar/repositories"
	caluc "github.com/hikuga/sewerp/backend/internal/modules/calendar/usecases"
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
	"github.com/hikuga/sewerp/backend/internal/shared/workingdays"
)

// workflowEnv holds the real DB-backed dependencies for the workflow unit
// tests. The courier usecase is intentionally nil: ShipOrder and CompleteOrder
// skip the fulfillment module when curUC == nil, keeping these tests focused
// on the order workflow itself (block chain, guards, status transitions).
type workflowEnv struct {
	db      *bun.DB
	cfg     config.Config
	cust    custuc.CustomerUsecase
	srg     srguc.SurchargeUsecase
	order   OrderUsecase
	ordRepo ordrepo.OrderRepository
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

	return workflowEnv{db: db, cfg: cfg, cust: custUC, srg: srgUC, order: ordUC, ordRepo: ordRepo}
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

func TestOrderWorkflowEstimationPauseResumeAndCalendar(t *testing.T) {
	f := newWorkflowFixtures(t)
	ctx := context.Background()

	duration := 5
	req := model.OrderFormRequest{
		CustomerID:           f.custID.String(),
		Name:                 fmt.Sprintf("Order Estimasi %d", f.runTag),
		Description:          "Order uji estimasi dan jeda",
		ShippingFee:          0,
		PerOrderSurchargeIDs: []string{f.srgID.String()},
		Items: []model.OrderDetailItemInput{{
			ProductName:         "Kaos Estimasi",
			Description:         "Kaos lengan pendek uji estimasi",
			PerItemSurchargeIDs: []string{},
			DurationDays:        &duration,
			Sizes: []model.OrderSizeRowInput{{
				Size:                "L",
				Qty:                 3,
				UnitPrice:           50000,
				PerSizeSurchargeIDs: []string{},
			}},
		}},
	}
	ord, err := f.env.order.CreateOrder(ctx, req)
	require.NoError(t, err)
	t.Cleanup(func() { cleanupOrderData(t, f.env.db, ord.ID) })
	require.Equal(t, 5, ord.EstimatedDays)
	require.Len(t, ord.Items, 1)
	require.Equal(t, 5, ord.Items[0].EstimatedDays)
	require.Equal(t, 5, ord.Items[0].BaseDays)
	require.Equal(t, 0, ord.Items[0].SurchargeDays)
	require.Nil(t, ord.StartDate)

	_, err = f.env.order.ProcessOrder(ctx, ord.ID)
	require.NoError(t, err)
	paid, err := f.env.order.PayOrder(ctx, ord.ID, workflowPayRequest("cash"))
	require.NoError(t, err)
	require.Equal(t, entities.StatusProcess, paid.Status)
	require.NotNil(t, paid.StartDate)
	require.NotNil(t, paid.EstimatedEndDate)

	cal, err := workingdays.Load(ctx, f.env.db)
	require.NoError(t, err)
	payTime := paid.Blocks[len(paid.Blocks)-1].CreatedAt
	expectedStart := cal.NextWorkingDayAfter(payTime)
	expectedEnd := cal.AddWorkingDays(expectedStart, 5)
	require.Equal(t, workingdays.DateKey(expectedStart), workingdays.DateKey(*paid.StartDate))
	require.Equal(t, workingdays.DateKey(expectedEnd), workingdays.DateKey(*paid.EstimatedEndDate))

	// Pause: reason encrypted at rest, never in audit block payload.
	reason := "Menunggu konfirmasi bahan dari customer"
	actorID := mustUUIDv7(t)
	paused, err := f.env.order.PauseOrder(ctx, ord.ID, &actorID, model.OrderPauseRequest{Reason: reason})
	require.NoError(t, err)
	require.NotNil(t, paused.PausedAt)
	require.Len(t, paused.Pauses, 1)
	require.Equal(t, reason, paused.Pauses[0].Reason)

	var row struct {
		ID           uuid.UUID `bun:"id"`
		ReasonEnc    string    `bun:"reason_enc"`
		EncryptedDEK string    `bun:"encrypted_dek"`
		KEKVersion   int16     `bun:"kek_version"`
	}
	err = f.env.db.NewSelect().TableExpr("ordering.order_pauses").
		Column("id", "reason_enc", "encrypted_dek", "kek_version").
		Where("order_id = ?", ord.ID).Scan(ctx, &row)
	require.NoError(t, err)
	require.NotEmpty(t, row.ReasonEnc)
	require.NotEmpty(t, row.EncryptedDEK)
	require.NotContains(t, row.ReasonEnc, reason)
	require.NotEqual(t, reason, row.ReasonEnc)

	// AAD terikat pada pause ID + ":reason": AAD lain harus gagal didekripsi.
	envCrypto, err := crypto.NewEnvelopeCrypto(f.env.cfg.KEKs, f.env.cfg.ActiveKEKVer)
	require.NoError(t, err)
	dek, err := envCrypto.UnwrapDEK(row.EncryptedDEK, row.KEKVersion, row.ID.String())
	require.NoError(t, err)
	_, err = envCrypto.DecryptField(dek, row.ReasonEnc, row.ID.String()+":other")
	require.Error(t, err)
	plain, err := envCrypto.DecryptField(dek, row.ReasonEnc, row.ID.String()+":reason")
	require.NoError(t, err)
	require.Equal(t, reason, plain)

	for _, blk := range paused.Blocks {
		require.NotContains(t, blk.PayloadJSON, reason)
	}
	// Payload blok juga tersimpan terenkripsi di database.
	var encPayloads []string
	err = f.env.db.NewSelect().TableExpr("ordering.order_blocks").
		Column("payload_enc").Where("order_id = ?", ord.ID).Scan(ctx, &encPayloads)
	require.NoError(t, err)
	for _, payload := range encPayloads {
		require.NotContains(t, payload, reason)
	}

	// Pause kedua saat masih dijeda ditolak.
	_, err = f.env.order.PauseOrder(ctx, ord.ID, &actorID, model.OrderPauseRequest{Reason: "Alasan lain yang valid"})
	require.ErrorIs(t, err, sharedentities.ErrValidation)

	// Resume: sisa hari kerja dihitung dari tanggal resume, bukan dari tanggal
	// selesai lama. Set start_date ke Senin 5 Jan 2026 dan paused_at ke Rabu
	// 7 Jan 2026 (2 hari kerja sudah terpakai, sisa 3 hari).
	fixedStart := time.Date(2026, 1, 5, 0, 0, 0, 0, workingdays.Jakarta)
	fixedEnd := cal.AddWorkingDays(fixedStart, 5)
	_, err = f.env.db.ExecContext(ctx,
		`UPDATE ordering.order_timelines SET start_date = ?, estimated_end_date = ? WHERE order_id = ?`,
		fixedStart.Format("2006-01-02"), fixedEnd.Format("2006-01-02"), ord.ID)
	require.NoError(t, err)
	_, err = f.env.db.ExecContext(ctx,
		`UPDATE ordering.order_pauses SET paused_at = ? WHERE order_id = ?`,
		time.Date(2026, 1, 7, 1, 0, 0, 0, time.UTC), ord.ID)
	require.NoError(t, err)

	resumed, err := f.env.order.ResumeOrder(ctx, ord.ID, &actorID)
	require.NoError(t, err)
	require.Nil(t, resumed.PausedAt)
	require.Len(t, resumed.Pauses, 1)
	require.NotNil(t, resumed.Pauses[0].ResumedAt)
	require.NotNil(t, resumed.EstimatedEndDate)

	// Kalender memuat order process; tanggal selesai = 3 hari kerja dari resume.
	resumedAt := *resumed.Pauses[0].ResumedAt
	expectedResumedEnd := cal.AddWorkingDays(resumedAt, 3)
	require.Equal(t, workingdays.DateKey(expectedResumedEnd), workingdays.DateKey(*resumed.EstimatedEndDate))

	calendarOrders, err := f.env.order.CalendarOrders(ctx, resumedAt.Year(), int(resumedAt.Month()))
	require.NoError(t, err)
	found := false
	for _, co := range calendarOrders {
		if co.ID == ord.ID {
			found = true
			require.Equal(t, string(entities.StatusProcess), co.Status)
		}
	}
	require.True(t, found, "order process harus muncul di kalender bulan berjalan")

	// Resume saat tidak dijeda ditolak.
	_, err = f.env.order.ResumeOrder(ctx, ord.ID, &actorID)
	require.ErrorIs(t, err, sharedentities.ErrValidation)
}

type fakeHolidayFetcher struct {
	items []calentities.HolidayInput
}

func (f fakeHolidayFetcher) FetchNationalHolidays(_ context.Context, _ int) ([]calentities.HolidayInput, error) {
	return f.items, nil
}

func TestCalendarSyncUpsertAndActiveTimelineRecalc(t *testing.T) {
	f := newWorkflowFixtures(t)
	ctx := context.Background()
	calRepo := calrepo.NewCalendarRepository(f.env.db)

	// Custom holiday di tanggal yang sama harus dipertahankan saat sync.
	_, err := f.env.db.ExecContext(ctx,
		`INSERT INTO supporting.holidays (holiday_date, name, type, is_active, source, synced_at)
		 VALUES ('2024-01-01', 'Libur Custom', 'custom', TRUE, 'manual', NOW())
		 ON CONFLICT (holiday_date) DO NOTHING`)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = f.env.db.ExecContext(context.Background(),
			`DELETE FROM supporting.holidays WHERE EXTRACT(YEAR FROM holiday_date) IN (2024, 2025)`)
		_, _ = f.env.db.ExecContext(context.Background(),
			`DELETE FROM supporting.holiday_sync_logs WHERE year IN (2024, 2025)`)
	})

	calUC := caluc.NewCalendarUsecase(calRepo, fakeHolidayFetcher{items: []calentities.HolidayInput{
		{Date: "2024-08-17", Name: "Libur Nasional Uji"},
	}}, f.env.ordRepo)
	log, err := calUC.SyncHolidays(ctx, 2024)
	require.NoError(t, err)
	require.Equal(t, "success", log.Status)
	require.Equal(t, 1, log.TotalRows)

	var holidays []calentities.Holiday
	holidays, err = calRepo.ListHolidays(ctx, 2024)
	require.NoError(t, err)
	names := map[string]string{}
	for _, h := range holidays {
		names[h.HolidayDate.Format("2006-01-02")] = h.Type
	}
	require.Equal(t, "custom", names["2024-01-01"])
	require.Equal(t, "libur_nasional", names["2024-08-17"])

	// Sync ulang dengan daftar berbeda: libur nasional lama dihapus, custom tetap.
	_, err = calRepo.UpsertNationalHolidays(ctx, 2024, []calentities.HolidayInput{
		{Date: "2024-08-18", Name: "Libur Nasional Pengganti"},
	}, calentities.SourceAPI, time.Now().UTC())
	require.NoError(t, err)
	holidays, err = calRepo.ListHolidays(ctx, 2024)
	require.NoError(t, err)
	names = map[string]string{}
	for _, h := range holidays {
		names[h.HolidayDate.Format("2006-01-02")] = h.Type
	}
	require.Equal(t, "custom", names["2024-01-01"])
	require.Equal(t, "libur_nasional", names["2024-08-18"])
	_, stillOld := names["2024-08-17"]
	require.False(t, stillOld, "libur nasional lama harus dipangkas saat sync ulang")

	// Dua order dengan timeline sama: satu process (aktif), satu completed.
	makePaidOrder := func(label string) entities.Order {
		dur := 5
		req := model.OrderFormRequest{
			CustomerID:           f.custID.String(),
			Name:                 fmt.Sprintf("Order Kalender %s %d", label, f.runTag),
			Description:          "Order uji recalc kalender",
			PerOrderSurchargeIDs: []string{f.srgID.String()},
			Items: []model.OrderDetailItemInput{{
				ProductName:         "Kaos Kalender",
				Description:         "Kaos uji kalender",
				PerItemSurchargeIDs: []string{},
				DurationDays:        &dur,
				Sizes: []model.OrderSizeRowInput{{
					Size: "L", Qty: 1, UnitPrice: 50000, PerSizeSurchargeIDs: []string{},
				}},
			}},
		}
		ord, err := f.env.order.CreateOrder(ctx, req)
		require.NoError(t, err)
		t.Cleanup(func() { cleanupOrderData(t, f.env.db, ord.ID) })
		_, err = f.env.order.ProcessOrder(ctx, ord.ID)
		require.NoError(t, err)
		_, err = f.env.order.PayOrder(ctx, ord.ID, workflowPayRequest("cash"))
		require.NoError(t, err)
		return ord
	}
	active := makePaidOrder("Aktif")
	completed := makePaidOrder("Selesai")

	start := time.Date(2025, 1, 6, 0, 0, 0, 0, workingdays.Jakarta)    // Senin
	baseEnd := time.Date(2025, 1, 10, 0, 0, 0, 0, workingdays.Jakarta) // Jumat (5 hari kerja)
	_, err = f.env.db.ExecContext(ctx,
		`UPDATE ordering.order_timelines SET start_date = ?, estimated_end_date = ? WHERE order_id IN (?, ?)`,
		start.Format("2006-01-02"), baseEnd.Format("2006-01-02"), active.ID, completed.ID)
	require.NoError(t, err)
	// Completed diberi penanda khusus; recalc tidak boleh menyentuhnya.
	completedSentinel := time.Date(2025, 2, 20, 0, 0, 0, 0, workingdays.Jakarta)
	_, err = f.env.db.ExecContext(ctx,
		`UPDATE ordering.order_timelines SET estimated_end_date = ? WHERE order_id = ?`,
		completedSentinel.Format("2006-01-02"), completed.ID)
	require.NoError(t, err)
	_, err = f.env.db.ExecContext(ctx, `UPDATE ordering.orders SET status = 'completed' WHERE id = ?`, completed.ID)
	require.NoError(t, err)

	// Tambah libur nasional Rabu 8 Jan 2025 -> order aktif bergeser ke Senin 13.
	_, err = f.env.db.ExecContext(ctx,
		`INSERT INTO supporting.holidays (holiday_date, name, type, is_active, source, synced_at)
		 VALUES ('2025-01-08', 'Libur Uji Recalc', 'libur_nasional', TRUE, 'test', NOW())`)
	require.NoError(t, err)
	require.NoError(t, f.env.ordRepo.RecalcActiveTimelines(ctx))

	activeAfter, err := f.env.order.GetOrderDetail(ctx, active.ID)
	require.NoError(t, err)
	require.NotNil(t, activeAfter.EstimatedEndDate)
	require.Equal(t, "2025-01-13", activeAfter.EstimatedEndDate.Format("2006-01-02"))

	completedAfter, err := f.env.order.GetOrderDetail(ctx, completed.ID)
	require.NoError(t, err)
	require.NotNil(t, completedAfter.EstimatedEndDate)
	require.Equal(t, completedSentinel.Format("2006-01-02"), completedAfter.EstimatedEndDate.Format("2006-01-02"))
}
