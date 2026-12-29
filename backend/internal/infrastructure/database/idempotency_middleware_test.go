package database_test

import (
	"context"
	"crypto/sha256"
	"io"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/database"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/http/middleware"
	custrepo "github.com/hikuga/sewerp/backend/internal/modules/customers/repositories"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	"github.com/hikuga/sewerp/backend/tests/testdb"
)

// newIdempotencyTestDB loads backend/.env and returns a migrated *bun.DB.
func newIdempotencyTestDB(t *testing.T) (config.Config, context.Context) {
	t.Helper()
	_ = godotenv.Load("../../../.env")
	_ = os.Setenv("APP_ENV", "test")
	require.NoError(t, testdb.Configure("database"))
	_ = os.Setenv("APP_KEK_V1", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	_ = os.Setenv("APP_ACTIVE_KEK_VERSION", "1")
	_ = os.Setenv("APP_BLIND_INDEX_SECRET", "ZmVkY2JhOTg3NjU0MzIxMGZlZGNiYTk4NzY1NDMyMTA=")

	cfg, err := config.Load()
	require.NoError(t, err)

	return cfg, context.Background()
}

// newIdempotencyApp wires a minimal fiber app with only the idempotency
// middleware and a POST handler that counts invocations and returns a JSON body.
func newIdempotencyApp(t *testing.T, handlerStatus int, responseBody string, invocations *atomic.Int64) (*fiber.App, func()) {
	t.Helper()
	cfg, ctx := newIdempotencyTestDB(t)

	db, err := database.NewBunDB(cfg.DatabaseURL, cfg.DBPool())
	require.NoError(t, err)
	require.NoError(t, database.MigrateUp(ctx, db))

	repo := custrepo.NewIdempotencyRepository(db)

	app := fiber.New()
	app.Post("/test/idempotent", middleware.RequireIdempotency(repo), func(c *fiber.Ctx) error {
		invocations.Add(1)
		return c.Status(handlerStatus).SendString(responseBody)
	})

	cleanup := func() {
		_, _ = db.ExecContext(ctx, "DELETE FROM supporting.idempotency_keys WHERE path = '/test/idempotent'")
		_ = db.Close()
	}
	return app, cleanup
}

func mustUUIDv7Key(t *testing.T) string {
	t.Helper()
	id, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	return id.String()
}

func doPost(t *testing.T, app *fiber.App, key, body string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, "/test/idempotent", strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp, string(raw)
}

func TestRequireIdempotency_MissingKey(t *testing.T) {
	var invocations atomic.Int64
	app, cleanup := newIdempotencyApp(t, fiber.StatusOK, `{"ok":true}`, &invocations)
	defer cleanup()

	resp, body := doPost(t, app, "", `{"n":1}`)
	require.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
	require.Contains(t, body, "IDEMPOTENCY_KEY_MISSING")
	require.Equal(t, int64(0), invocations.Load())
}

func TestRequireIdempotency_MalformedKey(t *testing.T) {
	var invocations atomic.Int64
	app, cleanup := newIdempotencyApp(t, fiber.StatusOK, `{"ok":true}`, &invocations)
	defer cleanup()

	// UUIDv4 (not v7) and garbage text must both be rejected with 422.
	for _, badKey := range []string{
		"8f0e2a50-1234-4abc-9def-1234567890ab",
		"not-a-uuid",
	} {
		resp, body := doPost(t, app, badKey, `{"n":1}`)
		require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode, "key: %s", badKey)
		require.Contains(t, body, "IDEMPOTENCY_KEY_INVALID", "key: %s", badKey)
	}
	require.Equal(t, int64(0), invocations.Load())
}

func TestRequireIdempotency_FirstRequestCachesAndReplays(t *testing.T) {
	var invocations atomic.Int64
	app, cleanup := newIdempotencyApp(t, fiber.StatusCreated, `{"order_id":"ord-123"}`, &invocations)
	defer cleanup()

	key := mustUUIDv7Key(t)
	payload := `{"item":"kaos","qty":10}`

	// 1st request: executed, response cached.
	resp1, body1 := doPost(t, app, key, payload)
	require.Equal(t, fiber.StatusCreated, resp1.StatusCode)
	require.JSONEq(t, `{"order_id":"ord-123"}`, body1)
	require.Equal(t, "", resp1.Header.Get("X-Idempotency-Replayed"))
	require.Equal(t, int64(1), invocations.Load())

	// 2nd request, same key + same payload: replayed from cache, handler not invoked again.
	resp2, body2 := doPost(t, app, key, payload)
	require.Equal(t, fiber.StatusCreated, resp2.StatusCode)
	require.Equal(t, "true", resp2.Header.Get("X-Idempotency-Replayed"))
	// The cached body round-trips through JSONB, which normalizes formatting,
	// so compare semantically rather than byte-wise.
	require.JSONEq(t, body1, body2)
	require.Equal(t, int64(1), invocations.Load())

	// 3rd replay, still only one execution.
	resp3, body3 := doPost(t, app, key, payload)
	require.Equal(t, fiber.StatusCreated, resp3.StatusCode)
	require.Equal(t, "true", resp3.Header.Get("X-Idempotency-Replayed"))
	require.JSONEq(t, body1, body3)
	require.Equal(t, int64(1), invocations.Load())
}

func TestRequireIdempotency_SameKeyDifferentPayload(t *testing.T) {
	var invocations atomic.Int64
	app, cleanup := newIdempotencyApp(t, fiber.StatusOK, `{"ok":true}`, &invocations)
	defer cleanup()

	key := mustUUIDv7Key(t)

	resp1, _ := doPost(t, app, key, `{"item":"kaos","qty":1}`)
	require.Equal(t, fiber.StatusOK, resp1.StatusCode)
	require.Equal(t, int64(1), invocations.Load())

	resp2, body2 := doPost(t, app, key, `{"item":"kaos","qty":2}`)
	require.Equal(t, fiber.StatusUnprocessableEntity, resp2.StatusCode)
	require.Contains(t, body2, "IDEMPOTENCY_MISMATCH")
	require.Equal(t, int64(1), invocations.Load())
}

func TestRequireIdempotency_KeyReleasedOn5xx(t *testing.T) {
	var invocations atomic.Int64
	app, cleanup := newIdempotencyApp(t, fiber.StatusInternalServerError, `{"error":"boom"}`, &invocations)
	defer cleanup()

	key := mustUUIDv7Key(t)

	resp1, _ := doPost(t, app, key, `{"n":1}`)
	require.Equal(t, fiber.StatusInternalServerError, resp1.StatusCode)
	require.Equal(t, int64(1), invocations.Load())

	// The failed attempt released the key: the retry executes the handler again.
	resp2, _ := doPost(t, app, key, `{"n":1}`)
	require.Equal(t, fiber.StatusInternalServerError, resp2.StatusCode)
	require.NotEqual(t, "true", resp2.Header.Get("X-Idempotency-Replayed"))
	require.Equal(t, int64(2), invocations.Load())

	// The second failure also released its key (still no cached replay).
	resp3, _ := doPost(t, app, key, `{"n":1}`)
	require.Equal(t, fiber.StatusInternalServerError, resp3.StatusCode)
	require.Equal(t, int64(3), invocations.Load())
}

func TestRequireIdempotency_ConcurrentSameKeySecondGets409(t *testing.T) {
	var invocations atomic.Int64
	app, cleanup := newIdempotencyApp(t, fiber.StatusOK, `{"ok":true}`, &invocations)
	defer cleanup()

	// First request completes so we can observe a second in-flight key as 409.
	key := mustUUIDv7Key(t)
	resp1, _ := doPost(t, app, key, `{"n":1}`)
	require.Equal(t, fiber.StatusOK, resp1.StatusCode)

	// Simulate a stuck "processing" request held by another server instance:
	// same method/path/payload hash, status stuck on 'processing'.
	id, err := sharedentities.ParseUUIDv7(key)
	require.NoError(t, err)
	cfg, ctx := newIdempotencyTestDB(t)
	db, err := database.NewBunDB(cfg.DatabaseURL, cfg.DBPool())
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	inflightBody := `{"n":1}`
	inflightHash := sha256.Sum256([]byte(inflightBody))
	_, err = db.ExecContext(ctx,
		`INSERT INTO supporting.idempotency_keys (idempotency_key, method, path, request_hash, status, expires_at, created_at)
		 VALUES (?, 'POST', '/test/idempotent', ?, 'processing', NOW() + INTERVAL '1 hour', NOW())
		 ON CONFLICT (idempotency_key) DO UPDATE SET status = 'processing', request_hash = EXCLUDED.request_hash`,
		id, inflightHash[:])
	require.NoError(t, err)

	resp2, body2 := doPost(t, app, key, inflightBody)
	require.Equal(t, fiber.StatusConflict, resp2.StatusCode)
	require.Contains(t, body2, "IDEMPOTENCY_CONFLICT")

	t.Cleanup(func() {
		_, _ = db.ExecContext(ctx, "DELETE FROM supporting.idempotency_keys WHERE idempotency_key = ?", id)
	})
}
