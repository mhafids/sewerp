package repositories_test

import (
	"context"
	"os"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/database"
	"github.com/hikuga/sewerp/backend/internal/modules/orders/entities"
	orderrepo "github.com/hikuga/sewerp/backend/internal/modules/orders/repositories"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	"github.com/hikuga/sewerp/backend/tests/testdb"
)

// countingHook is a tiny bun.QueryHook that counts every query executed
// through the DB handle it is attached to.
type countingHook struct {
	count atomic.Int64
}

func (h *countingHook) BeforeQuery(ctx context.Context, _ *bun.QueryEvent) context.Context {
	return ctx
}

func (h *countingHook) AfterQuery(_ context.Context, _ *bun.QueryEvent) {
	h.count.Add(1)
}

var _ bun.QueryHook = (*countingHook)(nil)

// newOrderQueryCountDB returns a migrated *bun.DB with the counting hook
// attached, plus the loaded config for crypto construction.
func newOrderQueryCountDB(t *testing.T) (*bun.DB, *countingHook, config.Config, context.Context) {
	t.Helper()
	_ = godotenv.Load("../../../../.env")
	_ = os.Setenv("APP_ENV", "test")
	require.NoError(t, testdb.Configure("order_repository"))
	_ = os.Setenv("APP_KEK_V1", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	_ = os.Setenv("APP_ACTIVE_KEK_VERSION", "1")
	_ = os.Setenv("APP_BLIND_INDEX_SECRET", "ZmVkY2JhOTg3NjU0MzIxMGZlZGNiYTk4NzY1NDMyMTA=")

	cfg, err := config.Load()
	require.NoError(t, err)

	db, err := database.NewBunDB(cfg.DatabaseURL, cfg.DBPool())
	require.NoError(t, err)
	require.NoError(t, database.MigrateUp(context.Background(), db))
	t.Cleanup(func() { _ = db.Close() })

	hook := &countingHook{}
	db.AddQueryHook(hook)
	return db, hook, cfg, context.Background()
}

// seedListCustomer inserts one minimal crm.customers row with a unique code.
func seedListCustomer(t *testing.T, db *bun.DB, ctx context.Context, tag string) uuid.UUID {
	t.Helper()
	custID, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	_, err = db.ExecContext(ctx,
		`INSERT INTO crm.customers (id, code, name, category, status, phone_enc, phone_blind_index, encrypted_dek)
		 VALUES (?, ?, ?, 'b2b', 'active', 'enc-phone', ?, 'enc-dek')`,
		custID, "QCCUST-"+tag, "QC Cust "+tag, "pbi-"+tag)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), "DELETE FROM crm.customers WHERE id = ?", custID)
	})
	return custID
}

// seedListOrder inserts one ordering.orders row with the minimum NOT NULL
// columns plus one item and one size, all with unique identifiers.
func seedListOrder(t *testing.T, db *bun.DB, ctx context.Context, tag string, customerID uuid.UUID) uuid.UUID {
	t.Helper()
	orderID, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	itemID, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	sizeID, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)

	_, err = db.ExecContext(ctx,
		`INSERT INTO ordering.orders (id, order_number, code, customer_id, customer_name_snapshot, customer_code, status, payment_status, total_amount, grand_total, subtotal_items, deadline, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, 'process', 'unpaid', 100000, 100000, 100000, CURRENT_DATE + 7, NOW(), NOW())`,
		orderID, "QCLST"+tag, "QCLST"+tag, customerID, "QC List Cust "+tag, "QC-"+tag)
	require.NoError(t, err)

	_, err = db.ExecContext(ctx,
		`INSERT INTO ordering.order_items (id, order_id, product_name_enc, description_enc, mockups_enc, total_qty, subtotal, encrypted_dek)
		 VALUES (?, ?, 'prod-enc', 'desc-enc', '[]', 10, 100000, 'enc-dek')`, itemID, orderID)
	require.NoError(t, err)

	_, err = db.ExecContext(ctx,
		`INSERT INTO ordering.order_item_sizes (id, order_item_id, size, qty, unit_price, subtotal)
		 VALUES (?, ?, 'XL', 10, 10000, 100000)`, sizeID, itemID)
	require.NoError(t, err)

	t.Cleanup(func() {
		bg := context.Background()
		_, _ = db.ExecContext(bg, "DELETE FROM ordering.order_item_sizes WHERE order_item_id = ?", itemID)
		_, _ = db.ExecContext(bg, "DELETE FROM ordering.order_items WHERE order_id = ?", orderID)
		_, _ = db.ExecContext(bg, "DELETE FROM ordering.orders WHERE id = ?", orderID)
	})
	return orderID
}

// orderTestTag returns a short unique suffix for row identifiers.
func orderTestTag() string {
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		panic("orderTestTag: " + err.Error())
	}
	return id.String()[:8]
}

func TestOrderList_BatchedHydration_QueryCountGuard(t *testing.T) {
	db, hook, cfg, ctx := newOrderQueryCountDB(t)

	envelope, err := crypto.NewEnvelopeCrypto(cfg.KEKs, cfg.ActiveKEKVer)
	require.NoError(t, err)
	repo := orderrepo.NewOrderRepository(db, envelope, cfg.BlindIndexKey)

	custID := seedListCustomer(t, db, ctx, orderTestTag())
	seedListOrder(t, db, ctx, orderTestTag()+"a", custID)
	seedListOrder(t, db, ctx, orderTestTag()+"b", custID)
	seedListOrder(t, db, ctx, orderTestTag()+"c", custID)

	hook.count.Store(0) // ignore setup queries

	orders, total, err := repo.List(ctx, entities.OrderListFilter{
		Page:        1,
		PerPage:     20,
		CustomerIDs: []uuid.UUID{custID},
		Archived:    "active",
	})
	require.NoError(t, err)

	// Pre-fix this page cost ~14+ queries (1 list + items/sizes/logs per
	// order). Batched hydration must stay a constant handful of round-trips.
	require.LessOrEqual(t, hook.count.Load(), int64(6),
		"List must not issue per-order hydration queries")

	require.Equal(t, 3, total)
	require.Len(t, orders, 3)
	for _, o := range orders {
		require.NotNil(t, o.Items, "Items must be hydrated as a non-nil slice")
		require.NotEmpty(t, o.Items, "each seeded order has one item")
		for _, it := range o.Items {
			require.NotEmpty(t, it.Sizes, "Sizes must be batch-hydrated")
		}
		require.NotNil(t, o.PaymentLogs, "PaymentLogs must be hydrated as a non-nil slice")
	}
}
