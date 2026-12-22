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
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/tests/testdb"
	"github.com/xuri/excelize/v2"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/database"
	infrahttp "github.com/hikuga/sewerp/backend/internal/infrastructure/http"
	repctl "github.com/hikuga/sewerp/backend/internal/modules/reporting/controller"
	reprepo "github.com/hikuga/sewerp/backend/internal/modules/reporting/repositories"
	repuc "github.com/hikuga/sewerp/backend/internal/modules/reporting/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

// setupReportingTestApp builds a self-contained reporting stack (repo → usecase
// → controller + RegisterReportingRoutes) on top of a fresh fiber app.
func setupReportingTestApp(t *testing.T) (*fiber.App, *bun.DB, func()) {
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
	require.NoError(t, database.MigrateUp(context.Background(), db))

	repRepo := reprepo.NewReportingRepository(db)
	repUsecase := repuc.NewReportingUsecase(repRepo)
	repController := repctl.NewReportingController(repUsecase)

	app := fiber.New()
	infrahttp.RegisterReportingRoutes(app, repController)
	return app, db, func() { _ = db.Close() }
}

func refreshReportingMatviews(t *testing.T, db *bun.DB) {
	t.Helper()
	for _, view := range []string{
		"reporting.daily_order_stats",
		"reporting.daily_payment_stats",
		"reporting.daily_customer_stats",
	} {
		_, err := db.ExecContext(context.Background(), "REFRESH MATERIALIZED VIEW CONCURRENTLY "+view)
		require.NoError(t, err, "refresh %s", view)
	}
}

// seedReportingOrders inserts a dedicated customer + n orders dated "now" with
// unique order numbers, then refreshes the reporting matviews so dashboard
// numbers are non-zero. Returns (customerID, orderNumbers).
func seedReportingOrders(t *testing.T, db *bun.DB, n int) (string, []string) {
	t.Helper()
	ctx := context.Background()

	custID, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	suffix := time.Now().UnixNano() % 1_000_000_000
	custRow := map[string]any{
		"id":                custID,
		"code":              fmt.Sprintf("RPTC%09d", suffix),
		"name":              fmt.Sprintf("Reporting Cust %09d", suffix),
		"category":          "b2b",
		"status":            "active",
		"phone_enc":         "enc",
		"phone_blind_index": custID.String(),
		"encrypted_dek":     "dek",
		"kek_version":       1,
	}
	_, err = db.NewInsert().Model(&custRow).TableExpr("crm.customers").Exec(ctx)
	require.NoError(t, err)

	deadline := time.Now().In(time.FixedZone("WIB", 7*3600)).AddDate(0, 0, 2).Format("2006-01-02")
	orderNumbers := make([]string, 0, n)
	ids := make([]string, 0, n)
	for i := 0; i < n; i++ {
		ordID, err := sharedentities.NewUUIDv7()
		require.NoError(t, err)
		num := fmt.Sprintf("RPT%09d", (suffix+int64(i))%1_000_000_000)
		ordRow := map[string]any{
			"id":                     ordID,
			"order_number":           num,
			"customer_id":            custID,
			"customer_name_snapshot": fmt.Sprintf("Reporting Cust %09d", suffix),
			"status":                 "process",
			"payment_status":         "unpaid",
			"total_amount":           150000 + int64(i)*100000,
			"grand_total":            150000 + int64(i)*100000,
			"subtotal_items":         150000 + int64(i)*100000,
			"paid_amount":            int64(0),
			"shipping_fee":           int64(10000),
			"deadline":               deadline,
		}
		_, err = db.NewInsert().Model(&ordRow).TableExpr("ordering.orders").Exec(ctx)
		require.NoError(t, err)
		orderNumbers = append(orderNumbers, num)
		ids = append(ids, ordID.String())
	}

	t.Cleanup(func() {
		cleanupCtx := context.Background()
		for _, id := range ids {
			_, _ = db.NewDelete().TableExpr("ordering.orders").Where("id = ?", id).Exec(cleanupCtx)
		}
		_, _ = db.NewDelete().TableExpr("crm.customers").Where("id = ?", custID).Exec(cleanupCtx)
	})

	refreshReportingMatviews(t, db)
	return custID.String(), orderNumbers
}

func getReportingJSON(t *testing.T, app *fiber.App, target string) (*http.Response, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	_ = resp.Body.Close()

	var out map[string]any
	require.NoError(t, json.Unmarshal(body, &out), "body: %s", string(body))
	return resp, out
}

func TestReportingDashboardAllPeriods(t *testing.T) {
	app, db, cleanup := setupReportingTestApp(t)
	defer cleanup()

	_, orderNumbers := seedReportingOrders(t, db, 2)
	require.Len(t, orderNumbers, 2)

	for _, period := range []string{"daily", "weekly", "monthly", "yearly"} {
		resp, out := getReportingJSON(t, app, "/api/v1/reporting/dashboard?period="+period)
		require.Equal(t, http.StatusOK, resp.StatusCode, "period=%s", period)

		data, ok := out["data"].(map[string]any)
		require.True(t, ok, "period=%s body=%v", period, out)
		require.Equal(t, period, data["period"])

		// Envelope shape: kpis, order_status_counts, time_series present.
		kpis, ok := data["kpis"].(map[string]any)
		require.True(t, ok, "period=%s missing kpis", period)
		require.Contains(t, kpis, "total_omset")
		require.Contains(t, kpis, "total_orders")
		require.Contains(t, kpis, "estimated_profit")

		statusCounts, ok := data["order_status_counts"].([]any)
		require.True(t, ok, "period=%s missing order_status_counts", period)
		require.Len(t, statusCounts, 5) // draft, waiting-payment, process, shipment, completed

		payStatusCounts, ok := data["payment_status_counts"].([]any)
		require.True(t, ok, "period=%s missing payment_status_counts", period)
		require.Len(t, payStatusCounts, 3) // unpaid, partial, paid

		timeSeries, ok := data["time_series"].([]any)
		require.True(t, ok, "period=%s missing time_series", period)
		require.NotEmpty(t, timeSeries)

		// Seeded orders are dated today → all periods include them.
		totalOrders := int(kpis["total_orders"].(float64))
		require.GreaterOrEqual(t, totalOrders, 2, "period=%s kpis=%v", period, kpis)

		totalOmset := int64(kpis["total_omset"].(float64))
		require.GreaterOrEqual(t, totalOmset, int64(400000), "period=%s kpis=%v", period, kpis)
	}

	// Default (no period param) falls back to monthly.
	resp, out := getReportingJSON(t, app, "/api/v1/reporting/dashboard")
	require.Equal(t, http.StatusOK, resp.StatusCode)
	data := out["data"].(map[string]any)
	require.Equal(t, "monthly", data["period"])
}

func TestReportingDashboardInvalidPeriodFallsBackToMonthly(t *testing.T) {
	app, _, cleanup := setupReportingTestApp(t)
	defer cleanup()

	// Actual behavior: the controller normalizes unknown periods to monthly
	// (200), it does not reject them with 422.
	resp, out := getReportingJSON(t, app, "/api/v1/reporting/dashboard?period=hourly")
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Equal(t, "monthly", out["data"].(map[string]any)["period"])
}

func TestReportingPreviewReturnsSeededRows(t *testing.T) {
	app, db, cleanup := setupReportingTestApp(t)
	defer cleanup()

	_, orderNumbers := seedReportingOrders(t, db, 2)

	resp, out := getReportingJSON(t, app, "/api/v1/reporting/preview?per_page=10&search="+orderNumbers[0])
	require.Equal(t, http.StatusOK, resp.StatusCode, "%v", out)

	data, ok := out["data"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "orders", data["type"])
	require.Equal(t, "Laporan Pesanan", data["title"])

	rows, ok := data["rows"].([]any)
	require.True(t, ok)
	require.Len(t, rows, 1, "unique search must match exactly the seeded order")
	row := rows[0].(map[string]any)
	require.Equal(t, orderNumbers[0], row["order_number"])
	require.Equal(t, "process", row["status"])
	require.Equal(t, float64(150000), row["grand_total"])
	require.Contains(t, row, "remaining")
	require.Contains(t, row, "deadline")

	meta, ok := data["meta"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, float64(sharedmodel.MaxDeliverableRows), meta["max_deliverable"])
}

func TestReportingExportXLSX(t *testing.T) {
	app, db, cleanup := setupReportingTestApp(t)
	defer cleanup()

	_, orderNumbers := seedReportingOrders(t, db, 2)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/reporting/export?search="+orderNumbers[0], nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	_ = resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Contains(t, resp.Header.Get("Content-Type"), "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	require.Equal(t, "attachment", strings.TrimSpace(strings.SplitN(resp.Header.Get("Content-Disposition"), ";", 2)[0]))
	require.NotEmpty(t, body)

	f, err := excelize.OpenReader(bytes.NewReader(body))
	require.NoError(t, err, "body must be a valid xlsx")
	defer func() { _ = f.Close() }()

	sheets := f.GetSheetList()
	require.Contains(t, sheets, "Laporan")
	require.Contains(t, sheets, "Ringkasan")

	rows, err := f.GetRows("Laporan")
	require.NoError(t, err)
	require.NotEmpty(t, rows)
	require.Equal(t, "Laporan Pesanan", rows[0][0]) // A1 title
	found := false
	for _, r := range rows {
		if len(r) > 0 && r[0] == orderNumbers[0] {
			found = true
		}
	}
	require.True(t, found, "exported sheet must contain the seeded order")
}

func TestReportingPreviewValidationAndClamping(t *testing.T) {
	app, _, cleanup := setupReportingTestApp(t)
	defer cleanup()

	// date_from > date_to → empty result set, still 200 (actual behavior).
	resp, out := getReportingJSON(t, app, "/api/v1/reporting/preview?date_from=2026-12-31&date_to=2026-01-01")
	require.Equal(t, http.StatusOK, resp.StatusCode)
	data := out["data"].(map[string]any)
	rows, ok := data["rows"].([]any)
	require.True(t, ok)
	require.Empty(t, rows)

	// per_page=999999999 → deliverable rows bounded by MaxDeliverableRows.
	resp, out = getReportingJSON(t, app, "/api/v1/reporting/preview?per_page=999999999")
	require.Equal(t, http.StatusOK, resp.StatusCode)
	data = out["data"].(map[string]any)
	meta := data["meta"].(map[string]any)
	require.Equal(t, float64(sharedmodel.MaxDeliverableRows), meta["max_deliverable"])
	require.LessOrEqual(t, int(meta["total"].(float64)), sharedmodel.MaxDeliverableRows)
	rows, ok = data["rows"].([]any)
	require.True(t, ok)
	require.LessOrEqual(t, len(rows), sharedmodel.MaxDeliverableRows)

	// Unknown query params are currently silently ignored by the reporting
	// endpoints (they do not call sharedmodel.ValidateAllowedQueryParams like
	// customers/assets/billing do) → 200, not 422.
	resp, _ = getReportingJSON(t, app, "/api/v1/reporting/preview?per_page=10&admin=true")
	require.Equal(t, http.StatusOK, resp.StatusCode)

	// Unknown report type falls back to the orders report.
	resp, out = getReportingJSON(t, app, "/api/v1/reporting/preview?type=nonsense")
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Equal(t, "orders", out["data"].(map[string]any)["type"])

	// margin_percent out of range (-50 / 1e9) is clamped to the 30 default.
	for _, margin := range []string{"-50", "1000000000"} {
		resp, out = getReportingJSON(t, app, "/api/v1/reporting/preview?type=finance&margin_percent="+margin)
		require.Equal(t, http.StatusOK, resp.StatusCode, "margin_percent=%s", margin)
		summary := out["data"].(map[string]any)["summary"].(map[string]any)
		require.Equal(t, float64(30), summary["margin_percent"], "margin_percent=%s", margin)
	}
}

func TestReportingExportIsCappedWithoutDates(t *testing.T) {
	app, _, cleanup := setupReportingTestApp(t)
	defer cleanup()

	// Export forces PerPage=10000 internally → response is a bounded xlsx even
	// without any date filter.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/reporting/export", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	_ = resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.NotEmpty(t, body)
	require.LessOrEqual(t, len(body), 20*1024*1024, "export must never balloon unbounded")

	f, err := excelize.OpenReader(bytes.NewReader(body))
	require.NoError(t, err)
	defer func() { _ = f.Close() }()

	rows, err := f.GetRows("Laporan")
	require.NoError(t, err)
	// 10000 data rows + title/meta/header rows.
	require.LessOrEqual(t, len(rows), 10000+4)
}
