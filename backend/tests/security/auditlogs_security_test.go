package security_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/config"
	infrahttp "github.com/hikuga/sewerp/backend/internal/infrastructure/http"
	auditctl "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/controller"
	auditrepo "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/repositories"
	audituc "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/usecases"
	custctl "github.com/hikuga/sewerp/backend/internal/modules/customers/controller"
	custmodel "github.com/hikuga/sewerp/backend/internal/modules/customers/model"
	custrepo "github.com/hikuga/sewerp/backend/internal/modules/customers/repositories"
	custuc "github.com/hikuga/sewerp/backend/internal/modules/customers/usecases"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

// setupAuditSecurityApp wires the audit log stack (repo → usecase → controller
// + RegisterBillingAndAuditRoutes) like the billing security test does.
func setupAuditSecurityApp(t *testing.T) (*fiber.App, *bun.DB, func()) {
	t.Helper()
	_, db, envelope, cleanup := setupSecurityApp(t)
	cfg, err := config.Load()
	require.NoError(t, err)

	validator := sharedmodel.NewStrictValidator()
	idempRepo := custrepo.NewIdempotencyRepository(db)

	custRepo := custrepo.NewCustomerRepository(db)
	custUC := custuc.NewCustomerUsecase(custRepo, envelope, cfg.BlindIndexKey)
	custCtl := custctl.NewCustomerController(custUC, custmodel.NewCustomerModelConnector(), validator)

	auditRepo := auditrepo.NewAuditLogRepository(db)
	auditUsecase := audituc.NewAuditLogUsecase(auditRepo, envelope)
	auditController := auditctl.NewAuditLogController(auditUsecase, validator)

	app := infrahttp.NewFiberApp(cfg)
	infrahttp.RegisterCustomerRoutes(app, custCtl, idempRepo)
	infrahttp.RegisterAuditLogRoutes(app, auditController)
	t.Cleanup(cleanup)
	return app, db, cleanup
}

// validAuditLogPayload builds a minimal CreateAuditLogRequest body with a
// unique domain/order_id so rows are easy to scope and clean up.
func validAuditLogPayload(t *testing.T, domain, event, orderID string) []byte {
	t.Helper()
	body := map[string]any{
		"audit_log": map[string]any{
			"domain":   domain,
			"event":    event,
			"order_id": orderID,
			"encrypted_payload": map[string]any{
				"v":   1,
				"alg": "AES-256-GCM",
				"iv":  "MTIzNDU2Nzg5MDEyMzQ1Njc4OTA=",
				"aad": "YXVkaXQtcGF5bG9hZA==",
				"ct":  "YWJjZGVmZ2hpamtsbW5vcA==",
			},
		},
	}
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	return raw
}

func postAuditLog(t *testing.T, app *fiber.App, payload []byte) (*http.Response, []byte) {
	t.Helper()
	return sendRaw(t, app, http.MethodPost, "/api/v1/supporting/audit-logs", "application/json", payload, nil)
}

func deleteAuditLogsByOrderID(t *testing.T, db *bun.DB, orderID string) {
	t.Helper()
	_, err := db.NewDelete().TableExpr("supporting.audit_logs").
		Where("order_id = ?", orderID).Exec(context.Background())
	require.NoError(t, err)
}

func uniqueAuditDomain(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("sec-audit-%d", time.Now().UnixNano()%1_000_000_000)
}

func TestAuditLogStrictValidation(t *testing.T) {
	app, auditDB, _ := setupAuditSecurityApp(t)

	idObj, err := uuid.NewV7()
	require.NoError(t, err)
	orderID := idObj.String()
	domain := uniqueAuditDomain(t)
	t.Cleanup(func() { deleteAuditLogsByOrderID(t, auditDB, orderID) })

	// 1. Unknown top-level field (e.g. actor_name is not an accepted input) → 400.
	resp, body := postAuditLog(t, app, []byte(`{"audit_log":{"domain":"`+domain+`","event":"payment.created","order_id":"`+orderID+`","actor_name":"hacker","encrypted_payload":{"v":1,"alg":"AES-256-GCM","iv":"MTIzNDU2","aad":"YWFk","ct":"Y3Q="}}}`))
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, string(body))
	require.Contains(t, string(body), "UNKNOWN_FIELD")

	// 2. Unknown nested field inside encrypted_payload → 400.
	resp, body = postAuditLog(t, app, []byte(`{"audit_log":{"domain":"`+domain+`","event":"payment.created","order_id":"`+orderID+`","encrypted_payload":{"v":1,"alg":"AES-256-GCM","iv":"MTIzNDU2","aad":"YWFk","ct":"Y3Q=","is_admin":true}}}`))
	require.Equal(t, http.StatusBadRequest, resp.StatusCode, string(body))

	// 3. Missing required encrypted_payload → 422.
	resp, body = postAuditLog(t, app, []byte(`{"audit_log":{"domain":"`+domain+`","event":"payment.created","order_id":"`+orderID+`"}}`))
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, string(body))

	// 4. Field length violation (event > 80 chars) → 422.
	resp, body = postAuditLog(t, app, validAuditLogPayload(t, domain, strings.Repeat("e", 100), orderID))
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, string(body))

	// 5. Missing required domain → 422.
	payload := validAuditLogPayload(t, domain, "payment.created", orderID)
	var m map[string]any
	require.NoError(t, json.Unmarshal(payload, &m))
	auditLog := m["audit_log"].(map[string]any)
	auditLog["domain"] = ""
	emptyDomain, err := json.Marshal(m)
	require.NoError(t, err)
	resp, body = postAuditLog(t, app, emptyDomain)
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, string(body))

	// 6. Oversized payload (> 1MB JSON body limit) → 413.
	hugeCT := strings.Repeat("A", 1_500_000)
	resp, body = postAuditLog(t, app, []byte(`{"audit_log":{"domain":"`+domain+`","event":"payment.created","order_id":"`+orderID+`","encrypted_payload":{"v":1,"alg":"AES-256-GCM","iv":"MTIzNDU2","aad":"YWFk","ct":"`+hugeCT+`"}}}`))
	require.Equal(t, http.StatusRequestEntityTooLarge, resp.StatusCode, fmt.Sprintf("body len=%d", len(body)))

	// 7. Unsupported content type → 415.
	resp, body = sendRaw(t, app, http.MethodPost, "/api/v1/supporting/audit-logs", "text/plain", []byte(`hello`), nil)
	require.Equal(t, http.StatusUnsupportedMediaType, resp.StatusCode, string(body))

	// 8. Valid payload goes through (201) — sanity check the endpoint works.
	resp, body = postAuditLog(t, app, validAuditLogPayload(t, domain, "payment.created", orderID))
	require.Equal(t, http.StatusCreated, resp.StatusCode, string(body))
}

func TestAuditLogXSSNeverEchoedRaw(t *testing.T) {
	app, auditDB, _ := setupAuditSecurityApp(t)

	idObj, err := uuid.NewV7()
	require.NoError(t, err)
	orderID := idObj.String()
	domain := uniqueAuditDomain(t)
	t.Cleanup(func() { deleteAuditLogsByOrderID(t, auditDB, orderID) })

	// XSS in event/domain: the strict validator has no HTML restriction, so the
	// entry is accepted (201) — but it must never be echoed back unescaped.
	script := "<script>alert(1)</script>"
	resp, body := postAuditLog(t, app, validAuditLogPayload(t, domain, script, orderID))
	require.Equal(t, http.StatusCreated, resp.StatusCode, string(body))

	resp, body = sendRaw(t, app, http.MethodGet,
		"/api/v1/supporting/audit-logs?domain="+url.QueryEscape(domain), "", nil, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(body))
	require.NotContains(t, string(body), "<script>", "raw <script> must not be echoed back")

	var out struct {
		Data []map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(body, &out))
	require.Len(t, out.Data, 1)
	require.Equal(t, script, out.Data[0]["event"], "value is stored verbatim, JSON-escaped on the wire")
}

func TestAuditLogSQLiFiltersNeverFiveHundred(t *testing.T) {
	app, auditDB, _ := setupAuditSecurityApp(t)

	idObj, err := uuid.NewV7()
	require.NoError(t, err)
	orderID := idObj.String()
	domain := uniqueAuditDomain(t)
	t.Cleanup(func() { deleteAuditLogsByOrderID(t, auditDB, orderID) })

	// Seed one real entry so we can prove filters are applied, not broken.
	resp, body := postAuditLog(t, app, validAuditLogPayload(t, domain, "payment.created", orderID))
	require.Equal(t, http.StatusCreated, resp.StatusCode, string(body))

	var auditCountBefore int
	require.NoError(t, auditDB.NewSelect().TableExpr("supporting.audit_logs").
		ColumnExpr("COUNT(*)").Scan(context.Background(), &auditCountBefore))

	probe := "'; DROP TABLE supporting.audit_logs;--"
	for _, target := range []string{
		"domain=" + url.QueryEscape(probe),
		"event=" + url.QueryEscape(probe),
		"order_id=" + url.QueryEscape(probe),
	} {
		resp, body := sendRaw(t, app, http.MethodGet,
			"/api/v1/supporting/audit-logs?"+target, "", nil, nil)
		require.Equal(t, http.StatusOK, resp.StatusCode, "target=%s body=%s", target, string(body))
		var out struct {
			Data []map[string]any `json:"data"`
		}
		require.NoError(t, json.Unmarshal(body, &out))
		require.Empty(t, out.Data, "injection probe must not match any rows")
	}

	// Table survives, seeded entry intact.
	var auditCountAfter int
	require.NoError(t, auditDB.NewSelect().TableExpr("supporting.audit_logs").
		ColumnExpr("COUNT(*)").Scan(context.Background(), &auditCountAfter))
	require.Equal(t, auditCountBefore, auditCountAfter)

	resp, body = sendRaw(t, app, http.MethodGet,
		"/api/v1/supporting/audit-logs?domain="+url.QueryEscape(domain), "", nil, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(body))
}

func TestAuditLogListPaginationCap(t *testing.T) {
	app, auditDB, _ := setupAuditSecurityApp(t)

	idObj, err := uuid.NewV7()
	require.NoError(t, err)
	orderID := idObj.String()
	domain := uniqueAuditDomain(t)
	t.Cleanup(func() { deleteAuditLogsByOrderID(t, auditDB, orderID) })

	// Seed two entries under the same unique domain.
	for _, event := range []string{"payment.created", "payment.verified"} {
		resp, body := postAuditLog(t, app, validAuditLogPayload(t, domain, event, orderID))
		require.Equal(t, http.StatusCreated, resp.StatusCode, string(body))
	}

	// per_page outside the allowed set (10/20/50/100) → 422.
	for _, pp := range []string{"500", "999999999", "7"} {
		resp, body := sendRaw(t, app, http.MethodGet,
			"/api/v1/supporting/audit-logs?per_page="+pp, "", nil, nil)
		require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, "per_page=%s body=%s", pp, string(body))
	}

	// Unknown query param → 422 (ValidateAllowedQueryParams allowlist).
	resp, body := sendRaw(t, app, http.MethodGet,
		"/api/v1/supporting/audit-logs?admin=true", "", nil, nil)
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, string(body))

	// Max allowed per_page returns a bounded slice with correct meta.
	resp, body = sendRaw(t, app, http.MethodGet,
		"/api/v1/supporting/audit-logs?per_page=100&domain="+url.QueryEscape(domain), "", nil, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(body))
	var out struct {
		Data []map[string]any           `json:"data"`
		Meta sharedmodel.PaginationMeta `json:"meta"`
	}
	require.NoError(t, json.Unmarshal(body, &out))
	require.LessOrEqual(t, len(out.Data), 100)
	require.Equal(t, 100, out.Meta.PerPage)
	require.Len(t, out.Data, 2, "domain filter must return exactly the two seeded entries")
}
