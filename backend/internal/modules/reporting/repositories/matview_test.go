package repositories_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/database"
	"github.com/hikuga/sewerp/backend/internal/modules/reporting/entities"
	"github.com/hikuga/sewerp/backend/internal/modules/reporting/repositories"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	"github.com/hikuga/sewerp/backend/tests/testdb"
)

// newMatviewTestDB loads backend/.env and returns a migrated *bun.DB.
func newMatviewTestDB(t *testing.T) (*bun.DB, config.Config, context.Context) {
	t.Helper()
	_ = godotenv.Load("../../../../.env")
	_ = os.Setenv("APP_ENV", "test")
	require.NoError(t, testdb.Configure("reporting_repository"))

	cfg, err := config.Load()
	require.NoError(t, err)

	db, err := database.NewBunDB(cfg.DatabaseURL, cfg.DBPool())
	require.NoError(t, err)
	require.NoError(t, database.MigrateUp(context.Background(), db))
	t.Cleanup(func() { _ = db.Close() })
	return db, cfg, context.Background()
}

// seedMatviewCustomer inserts one minimal crm.customers row. A fresh UUIDv7
// customer id makes the matview rows identifiable in the shared database.
func seedMatviewCustomer(t *testing.T, db *bun.DB, ctx context.Context, tag string) (id string, cleanup func()) {
	t.Helper()
	custID, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	_, err = db.ExecContext(ctx,
		`INSERT INTO crm.customers (id, code, name, category, status, phone_enc, phone_blind_index, encrypted_dek)
		 VALUES (?, ?, ?, 'b2b', 'active', 'enc-phone', ?, 'enc-dek')`,
		custID, "MVCUST-"+tag, "MV Cust "+tag, "pbi-"+tag)
	require.NoError(t, err)
	return custID.String(), func() {
		_, _ = db.ExecContext(context.Background(), "DELETE FROM crm.customers WHERE id = ?", custID)
	}
}

// seedMatviewOrder inserts one minimal ordering.orders row (ON CONFLICT DO
// NOTHING, unique code) with an explicit created_at date.
func seedMatviewOrder(t *testing.T, db *bun.DB, ctx context.Context, code string, customerID string, status string, createdAt time.Time) {
	t.Helper()
	orderID, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	_, err = db.ExecContext(ctx,
		`INSERT INTO ordering.orders (id, order_number, code, customer_id, customer_name_snapshot, status, payment_status, total_amount, deadline, created_at, updated_at)
		 VALUES (?, ?, ?, ?::uuid, ?, ?, 'unpaid', 250000, ?::date, ?, ?)
		 ON CONFLICT DO NOTHING`,
		orderID, code, code, customerID, "MV Test Order "+code, status, createdAt.Format("2006-01-02"), createdAt, createdAt)
	require.NoError(t, err)
}

func TestDailyOrderStats_MatviewReflectsSeededOrders(t *testing.T) {
	db, _, ctx := newMatviewTestDB(t)

	tag := matviewTestTag()
	custID, custCleanup := seedMatviewCustomer(t, db, ctx, tag)
	t.Cleanup(custCleanup)

	// Three orders on distinct dates (Asia/Jakarta grain), non-draft statuses,
	// all under the unique customer id.
	now := time.Now().UTC()
	d1 := now.AddDate(0, 0, -3)
	d2 := now.AddDate(0, 0, -2)
	d3 := now.AddDate(0, 0, -1)
	seedMatviewOrder(t, db, ctx, "MVT"+tag+"A", custID, "process", d1)
	seedMatviewOrder(t, db, ctx, "MVT"+tag+"B", custID, "waiting-payment", d2)
	seedMatviewOrder(t, db, ctx, "MVT"+tag+"C", custID, "completed", d3)

	var orderIDs []string
	err := db.NewSelect().
		TableExpr("ordering.orders").
		ColumnExpr("id::text").
		Where("customer_id::text = ?", custID).
		Scan(ctx, &orderIDs)
	require.NoError(t, err)
	require.Len(t, orderIDs, 3)
	t.Cleanup(func() {
		bg := context.Background()
		for _, oid := range orderIDs {
			_, _ = db.ExecContext(bg, "DELETE FROM ordering.orders WHERE id::text = ?", oid)
		}
		// Drop our rows from the shared matview so the next app refresh is clean.
		_, _ = db.ExecContext(bg, "REFRESH MATERIALIZED VIEW reporting.daily_order_stats")
	})

	// The app refreshes this matview every 5 minutes; calling it directly here
	// is safe and makes the test deterministic.
	_, err = db.ExecContext(ctx, "REFRESH MATERIALIZED VIEW reporting.daily_order_stats")
	require.NoError(t, err)

	// 1. Matview contains rows for our dates/statuses under the unique customer.
	var matRows []struct {
		StatDate   string `bun:"stat_date"`
		Status     string `bun:"status"`
		OrderCount int    `bun:"order_count"`
		TotalOmset int64  `bun:"omset"`
	}
	err = db.NewSelect().
		TableExpr("reporting.daily_order_stats").
		ColumnExpr("stat_date::text AS stat_date, status, order_count, omset").
		Where("customer_id::text = ?", custID).
		OrderExpr("stat_date ASC").
		Scan(ctx, &matRows)
	require.NoError(t, err)
	require.Len(t, matRows, 3, "matview must hold exactly one row per date/status pair")

	wantDates := map[string]bool{
		matviewJakartaDate(d1): true,
		matviewJakartaDate(d2): true,
		matviewJakartaDate(d3): true,
	}
	wantStatuses := map[string]int{"process": 1, "waiting-payment": 1, "completed": 1}
	gotStatuses := make(map[string]int, 3)
	for _, r := range matRows {
		require.True(t, wantDates[r.StatDate], "unexpected stat_date %s", r.StatDate)
		require.Equal(t, 1, r.OrderCount)
		require.EqualValues(t, 250000, r.TotalOmset)
		gotStatuses[r.Status]++
	}
	require.Equal(t, wantStatuses, gotStatuses)

	// 2. GetDashboardReport over a range covering the dates reports non-zero
	// TotalOrders (matview-backed KPI).
	repo := repositories.NewReportingRepository(db)
	jkt := time.FixedZone("WIB", 7*3600)
	start := now.In(jkt).AddDate(0, 0, -5)
	start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, jkt)
	end := now.In(jkt).AddDate(0, 0, 1)
	end = time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, jkt)
	prevStart := start.AddDate(0, 0, -7)

	report, err := repo.GetDashboardReport(ctx, start, end, prevStart, start, entities.PeriodMonthly, 30)
	require.NoError(t, err)
	require.Greater(t, report.KPIs.TotalOrders, 0, "dashboard TotalOrders must be non-zero")

	var seededStatus entities.StatusCount
	for _, sc := range report.OrderStatusCounts {
		if sc.Status == "process" {
			seededStatus = sc
		}
	}
	require.GreaterOrEqual(t, seededStatus.Count, 1, "our seeded 'process' order must surface in status counts")
}

// matviewJakartaDate renders the Asia/Jakarta calendar date the matview
// computes for the given instant.
func matviewJakartaDate(t time.Time) string {
	return t.In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02")
}

func matviewTestTag() string {
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		panic("matviewTestTag: " + err.Error())
	}
	return id.String()[28:36]
}
