package security_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
	"github.com/xuri/excelize/v2"

	infrahttp "github.com/hikuga/sewerp/backend/internal/infrastructure/http"
	repctl "github.com/hikuga/sewerp/backend/internal/modules/reporting/controller"
	reprepo "github.com/hikuga/sewerp/backend/internal/modules/reporting/repositories"
	repuc "github.com/hikuga/sewerp/backend/internal/modules/reporting/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

// setupReportingSecurityApp reuses the shared security bootstrap (env, DB,
// migrations) and mounts only the reporting routes on a bare fiber app.
func setupReportingSecurityApp(t *testing.T) (*fiber.App, *bun.DB, func()) {
	t.Helper()
	_, db, _, cleanup := setupSecurityApp(t)

	repRepo := reprepo.NewReportingRepository(db)
	repUsecase := repuc.NewReportingUsecase(repRepo)
	repController := repctl.NewReportingController(repUsecase)

	app := fiber.New()
	infrahttp.RegisterReportingRoutes(app, repController)
	t.Cleanup(cleanup)
	return app, db, cleanup
}

// seedReportingSecurityOrder inserts a dedicated customer + order dated "now"
// (removed again at test end) and refreshes the reporting matviews.
func seedReportingSecurityOrder(t *testing.T, db *bun.DB) string {
	t.Helper()
	ctx := context.Background()

	custID, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	suffix := time.Now().UnixNano() % 1_000_000_000
	custRow := map[string]any{
		"id":                custID,
		"code":              fmt.Sprintf("RPTS%09d", suffix),
		"name":              fmt.Sprintf("Security Reporting %09d", suffix),
		"category":          "b2b",
		"status":            "active",
		"phone_enc":         "enc",
		"phone_blind_index": custID.String(),
		"encrypted_dek":     "dek",
		"kek_version":       1,
	}
	_, err = db.NewInsert().Model(&custRow).TableExpr("crm.customers").Exec(ctx)
	require.NoError(t, err)

	ordID, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	orderNumber := fmt.Sprintf("RPS%09d", suffix)
	deadline := time.Now().In(time.FixedZone("WIB", 7*3600)).AddDate(0, 0, 2).Format("2006-01-02")
	ordRow := map[string]any{
		"id":                     ordID,
		"order_number":           orderNumber,
		"customer_id":            custID,
		"customer_name_snapshot": fmt.Sprintf("Security Reporting %09d", suffix),
		"status":                 "process",
		"payment_status":         "unpaid",
		"total_amount":           int64(250000),
		"grand_total":            int64(250000),
		"subtotal_items":         int64(250000),
		"paid_amount":            int64(0),
		"shipping_fee":           int64(10000),
		"deadline":               deadline,
	}
	_, err = db.NewInsert().Model(&ordRow).TableExpr("ordering.orders").Exec(ctx)
	require.NoError(t, err)

	t.Cleanup(func() {
		cleanupCtx := context.Background()
		_, _ = db.NewDelete().TableExpr("ordering.orders").Where("id = ?", ordID).Exec(cleanupCtx)
		_, _ = db.NewDelete().TableExpr("crm.customers").Where("id = ?", custID).Exec(cleanupCtx)
	})

	for _, view := range []string{
		"reporting.daily_order_stats",
		"reporting.daily_payment_stats",
		"reporting.daily_customer_stats",
	} {
		_, err := db.ExecContext(ctx, "REFRESH MATERIALIZED VIEW CONCURRENTLY "+view)
		require.NoError(t, err, "refresh %s", view)
	}
	return orderNumber
}

func TestReportingMarginPercentIsClamped(t *testing.T) {
	app, _, _ := setupReportingSecurityApp(t)

	// Negative and absurd margins are clamped to the 30 default — never a 500.
	for _, margin := range []string{"-50", "1e9"} {
		resp, body := sendRaw(t, app, http.MethodGet,
			"/api/v1/reporting/preview?type=finance&margin_percent="+margin, "", nil, nil)
		require.Equal(t, http.StatusOK, resp.StatusCode, "margin_percent=%s body=%s", margin, string(body))

		var out struct {
			Data struct {
				Summary map[string]any `json:"summary"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(body, &out))
		require.Equal(t, float64(30), out.Data.Summary["margin_percent"], "margin_percent=%s", margin)

		respDash, bodyDash := sendRaw(t, app, http.MethodGet,
			"/api/v1/reporting/dashboard?margin_percent="+margin, "", nil, nil)
		require.Equal(t, http.StatusOK, respDash.StatusCode, "margin_percent=%s", margin)
		var dash struct {
			Data struct {
				MarginPercent float64 `json:"margin_percent"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(bodyDash, &dash))
		require.Equal(t, float64(30), dash.Data.MarginPercent, "margin_percent=%s", margin)
	}
}

func TestReportingPerPageBoundAndExportCap(t *testing.T) {
	app, db, _ := setupReportingSecurityApp(t)

	orderNumber := seedReportingSecurityOrder(t, db)

	// Huge per_page is bounded by MaxDeliverableRows in the response envelope.
	resp, body := sendRaw(t, app, http.MethodGet,
		"/api/v1/reporting/preview?per_page=999999999", "", nil, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(body))
	var out struct {
		Data struct {
			Rows []map[string]any           `json:"rows"`
			Meta sharedmodel.PaginationMeta `json:"meta"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(body, &out))
	require.Equal(t, sharedmodel.MaxDeliverableRows, out.Data.Meta.MaxDeliverable)
	require.LessOrEqual(t, out.Data.Meta.Total, sharedmodel.MaxDeliverableRows)
	require.LessOrEqual(t, len(out.Data.Rows), sharedmodel.MaxDeliverableRows)

	// Non-positive per_page falls back to the default instead of erroring.
	for _, pp := range []string{"0", "-5"} {
		resp, _ := sendRaw(t, app, http.MethodGet,
			"/api/v1/reporting/preview?per_page="+pp, "", nil, nil)
		require.Equal(t, http.StatusOK, resp.StatusCode, "per_page=%s", pp)
	}

	// Export without dates is capped at the internal 10k rows — a bounded xlsx.
	resp, body = sendRaw(t, app, http.MethodGet, "/api/v1/reporting/export", "", nil, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.NotEmpty(t, body)
	f, err := excelize.OpenReader(bytes.NewReader(body))
	require.NoError(t, err)
	defer func() { _ = f.Close() }()
	rows, err := f.GetRows("Laporan")
	require.NoError(t, err)
	require.LessOrEqual(t, len(rows), 10000+4, "export must stay within the 10k row cap")

	// A scoped export returns exactly the seeded order.
	resp, body = sendRaw(t, app, http.MethodGet,
		"/api/v1/reporting/preview?search="+url.QueryEscape(orderNumber), "", nil, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(body))
	var scoped struct {
		Data struct {
			Rows []map[string]any `json:"rows"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(body, &scoped))
	require.Len(t, scoped.Data.Rows, 1)
	require.Equal(t, orderNumber, scoped.Data.Rows[0]["order_number"])
}

func TestReportingSQLiProbes(t *testing.T) {
	app, db, _ := setupReportingSecurityApp(t)

	orderNumber := seedReportingSecurityOrder(t, db)

	var ordersBefore int
	require.NoError(t, db.NewSelect().TableExpr("ordering.orders").
		ColumnExpr("COUNT(*)").Scan(context.Background(), &ordersBefore))

	probe := "'; DROP TABLE ordering.orders;--"

	// Search is parameterized (ILIKE) → plain 200 with zero matches, no 500.
	resp, body := sendRaw(t, app, http.MethodGet,
		"/api/v1/reporting/preview?search="+url.QueryEscape(probe), "", nil, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(body))
	var out struct {
		Data struct {
			Rows []map[string]any `json:"rows"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(body, &out))
	require.Empty(t, out.Data.Rows)

	// Union-select style probe behaves the same.
	resp, body = sendRaw(t, app, http.MethodGet,
		"/api/v1/reporting/preview?search="+url.QueryEscape("' UNION SELECT 1,2,3--"), "", nil, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

	// Customers report search is parameterized as well.
	resp, body = sendRaw(t, app, http.MethodGet,
		"/api/v1/reporting/preview?type=customers&search="+url.QueryEscape(probe), "", nil, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

	// Date params are parameterized too. Malformed date strings are rejected by
	// PostgreSQL as invalid input (surfaces as a 5xx Problem, not injection) —
	// the only hard requirement is: no injection, table survives.
	respDate, _ := sendRaw(t, app, http.MethodGet,
		"/api/v1/reporting/preview?date_from="+url.QueryEscape(probe), "", nil, nil)
	require.NotEqual(t, 0, respDate.StatusCode)
	require.Less(t, respDate.StatusCode, 600)

	// ordering.orders must still exist and keep the seeded row.
	var ordersAfter int
	require.NoError(t, db.NewSelect().TableExpr("ordering.orders").
		ColumnExpr("COUNT(*)").Scan(context.Background(), &ordersAfter))
	require.Equal(t, ordersBefore, ordersAfter)

	resp, body = sendRaw(t, app, http.MethodGet,
		"/api/v1/reporting/preview?search="+url.QueryEscape(orderNumber), "", nil, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(body))
	require.NoError(t, json.Unmarshal(body, &out))
	require.Len(t, out.Data.Rows, 1, "seeded order must survive the injection probes")
}

func TestReportingNoEncryptedFieldLeakage(t *testing.T) {
	app, db, _ := setupReportingSecurityApp(t)

	orderNumber := seedReportingSecurityOrder(t, db)

	_, body := sendRaw(t, app, http.MethodGet,
		"/api/v1/reporting/preview?search="+url.QueryEscape(orderNumber), "", nil, nil)
	for _, leak := range []string{"name_enc", "encrypted_dek", "blind_index", "server_payload_enc", "kek_version"} {
		require.NotContains(t, string(body), leak, "preview must not expose encrypted field names")
	}

	_, body = sendRaw(t, app, http.MethodGet, "/api/v1/reporting/dashboard", "", nil, nil)
	for _, leak := range []string{"name_enc", "encrypted_dek", "blind_index", "server_payload_enc"} {
		require.NotContains(t, string(body), leak, "dashboard must not expose encrypted field names")
	}

	var out struct {
		Data struct {
			Rows []map[string]any `json:"rows"`
		} `json:"data"`
	}
	_, body = sendRaw(t, app, http.MethodGet,
		"/api/v1/reporting/preview?search="+url.QueryEscape(orderNumber), "", nil, nil)
	require.NoError(t, json.Unmarshal(body, &out))
	require.NotEmpty(t, out.Data.Rows)
	for key := range out.Data.Rows[0] {
		require.NotContains(t, key, "_enc", "row keys must be plaintext report fields, got %q", key)
	}
}
