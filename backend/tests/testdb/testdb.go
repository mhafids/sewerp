// Package testdb points integration tests at an isolated database so they never
// write to the development database and so parallel test packages (which Go may
// run simultaneously) do not collide with each other.
package testdb

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

// defaultBaseURL is the docker-compose Postgres instance. Each test package
// gets its own database on top of it.
const defaultBaseURL = "postgres://sewerp:sewerp_dev_password@127.0.0.1:5433"

// Configure loads .env, forces APP_ENV=test, and points DATABASE_URL at a
// dedicated database named sewerp_test_<name>, creating it when missing.
//
// When TEST_DATABASE_URL is set explicitly its server/credentials are used to
// create an isolated database named sewerp_test_<name> on that server. Set
// TEST_DB_ISOLATE=false to use TEST_DATABASE_URL verbatim.
func Configure(name string) error {
	loadEnv()
	_ = os.Setenv("APP_ENV", "test")

	if explicit := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL")); explicit != "" {
		if strings.EqualFold(strings.TrimSpace(os.Getenv("TEST_DB_ISOLATE")), "false") {
			return os.Setenv("DATABASE_URL", explicit)
		}
		parsed, err := url.Parse(explicit)
		if err != nil {
			return fmt.Errorf("parse TEST_DATABASE_URL: %w", err)
		}
		// The database name is built only from the package name, never from the
		// user-supplied URL, so the CREATE DATABASE statement has no injected
		// input. The admin connection still targets the configured server.
		dbName := testDatabaseName(name)
		if err := ensureDatabase(parsed, dbName); err != nil {
			return err
		}
		target := *parsed
		target.Path = "/" + dbName
		return os.Setenv("DATABASE_URL", target.String())
	}

	base, err := url.Parse(defaultBaseURL)
	if err != nil {
		return fmt.Errorf("parse default test db url: %w", err)
	}

	dbName := testDatabaseName(name)
	if err := ensureDatabase(base, dbName); err != nil {
		return err
	}

	target := *base
	target.Path = "/" + dbName
	return os.Setenv("DATABASE_URL", target.String())
}

func loadEnv() {
	if _, file, _, ok := runtime.Caller(0); ok {
		// .../backend/tests/testdb/testdb.go -> .../backend/.env
		repoRoot := filepath.Dir(filepath.Dir(filepath.Dir(file)))
		_ = godotenv.Load(filepath.Join(repoRoot, ".env"))
	}
}

func ensureDatabase(base *url.URL, dbName string) error {
	admin := *base
	admin.Path = "/postgres"

	db, err := sql.Open("pgx", admin.String())
	if err != nil {
		return fmt.Errorf("open admin connection: %w", err)
	}
	defer db.Close()

	var exists int
	err = db.QueryRow("SELECT 1 FROM pg_database WHERE datname = $1", dbName).Scan(&exists)
	switch {
	case err == nil:
		return nil
	case err == sql.ErrNoRows:
		stmt := "CREATE DATABASE " + pgx.Identifier{dbName}.Sanitize()
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("create test database %s: %w", dbName, err)
		}
		return nil
	default:
		return fmt.Errorf("check test database %s: %w", dbName, err)
	}
}

// testDatabaseName names the per-package database. sanitize keeps only
// [a-z0-9_], so the result is a plain identifier with no quoting risk.
func testDatabaseName(name string) string {
	return "sewerp_test_" + sanitize(name)
}

func sanitize(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}
