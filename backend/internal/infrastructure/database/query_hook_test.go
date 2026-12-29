package database

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
	"github.com/uptrace/bun/extra/bunotel"

	"github.com/hikuga/sewerp/backend/tests/testdb"
)

// TestQueryLoggingHookNeverReturnsNilContext guards against the startup panic
// "cannot create context from nil parent": bun passes the returned context to
// the next hook (bunotel) and to database/sql, so returning nil breaks the
// whole chain.
func TestQueryLoggingHookNeverReturnsNilContext(t *testing.T) {
	hook := NewQueryLoggingHook(500)
	require.NotNil(t, hook.BeforeQuery(context.Background(), &bun.QueryEvent{}))
	require.NotNil(t, hook.BeforeQuery(nil, &bun.QueryEvent{}), "nil input must still yield a usable context")
}

// TestQueryHookChainWithoutOTelRegistrated reproduces the production setup:
// both query hooks registered while NO OTel SDK is registered globally
// (OTEL_ENABLED=false), i.e. the noop global tracer. Any hook returning a nil
// context makes bunotel's tracer.Start panic. Requires a reachable Postgres.
func TestQueryHookChainWithoutOTelRegistrated(t *testing.T) {
	if os.Getenv("TEST_DATABASE_URL") != "" || os.Getenv("DATABASE_URL") != "" || os.Getenv("REQUIRE_DB_TESTS") == "1" {
		require.NoError(t, testdb.Configure("database"))
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		if os.Getenv("REQUIRE_DB_TESTS") == "1" {
			t.Fatal("DATABASE_URL not set and REQUIRE_DB_TESTS=1")
		}
		t.Skip("DATABASE_URL not set; skipping DB-backed regression test")
	}

	sqldb := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(dsn)))
	sqldb.SetMaxOpenConns(2)
	sqldb.SetConnMaxLifetime(5 * time.Minute)
	db := bun.NewDB(sqldb, pgdialect.New())
	t.Cleanup(func() { _ = db.Close() })

	db.AddQueryHook(NewQueryLoggingHook(500))
	db.AddQueryHook(bunotel.NewQueryHook())

	// Global tracer provider is still the noop/global one here (no
	// telemetry.Init in this process), exactly like a dev run with
	// OTEL_ENABLED=false. This must not panic.
	var one int
	require.NoError(t, db.NewSelect().ColumnExpr("1").Scan(context.Background(), &one))
	require.Equal(t, 1, one)
}
