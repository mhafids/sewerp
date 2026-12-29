package database

import (
	"context"
	"crypto/rand"
	"os"
	"testing"

	"github.com/google/uuid"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/tests/testdb"
)

func makeTestKey(t *testing.T) []byte {
	t.Helper()
	b := make([]byte, crypto.DEKSize)
	if _, err := rand.Read(b); err != nil {
		t.Fatalf("rand.Read: %v", err)
	}
	return b
}

func TestRotateDEKs_RewrapsWithActiveKEK(t *testing.T) {
	if os.Getenv("TEST_DATABASE_URL") != "" || os.Getenv("DATABASE_URL") != "" || os.Getenv("REQUIRE_DB_TESTS") == "1" {
		if err := testdb.Configure("database"); err != nil {
			t.Fatalf("testdb.Configure: %v", err)
		}
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		if os.Getenv("REQUIRE_DB_TESTS") == "1" {
			t.Fatal("DATABASE_URL not set and REQUIRE_DB_TESTS=1")
		}
		t.Skip("DATABASE_URL not set; skipping integration test")
	}

	ctx := context.Background()
	db, err := NewBunDB(dsn, config.DBPoolConfig{MaxOpenConns: 2, MaxIdleConns: 1, ConnMaxLifetimeSeconds: 60})
	if err != nil {
		t.Fatalf("NewBunDB: %v", err)
	}
	defer db.Close()

	keyV1 := makeTestKey(t)
	keyV2 := makeTestKey(t)

	envV1, err := crypto.NewEnvelopeCrypto(map[int16][]byte{1: keyV1}, 1)
	if err != nil {
		t.Fatalf("envV1: %v", err)
	}
	envBoth, err := crypto.NewEnvelopeCrypto(map[int16][]byte{1: keyV1, 2: keyV2}, 2)
	if err != nil {
		t.Fatalf("envBoth: %v", err)
	}
	envV2Only, err := crypto.NewEnvelopeCrypto(map[int16][]byte{2: keyV2}, 2)
	if err != nil {
		t.Fatalf("envV2Only: %v", err)
	}

	if _, err := db.ExecContext(ctx, `
		CREATE TEMP TABLE tmp_rotate_test (
			id UUID PRIMARY KEY,
			encrypted_dek TEXT NOT NULL,
			kek_version SMALLINT NOT NULL
		)
	`); err != nil {
		t.Fatalf("create temp table: %v", err)
	}

	id := uuid.New()
	dek, err := envV1.GenerateDEK()
	if err != nil {
		t.Fatalf("GenerateDEK: %v", err)
	}
	wrappedV1, ver, err := envV1.WrapDEK(dek, "user:"+id.String())
	if err != nil {
		t.Fatalf("WrapDEK v1: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO tmp_rotate_test (id, encrypted_dek, kek_version) VALUES (?, ?, ?)`, id, wrappedV1, ver); err != nil {
		t.Fatalf("insert: %v", err)
	}

	targets := []EncryptedTableTarget{{Table: "tmp_rotate_test", PKColumn: "id", AADPrefix: "user:"}}

	// Dry-run must not mutate kek_version.
	dryReport, err := RotateDEKs(ctx, db, envBoth, RotateOptions{DryRun: true, BatchSize: 10, Tables: targets})
	if err != nil {
		t.Fatalf("RotateDEKs dry-run: %v", err)
	}
	if dryReport.TotalPending != 1 || dryReport.TotalRotated != 0 {
		t.Fatalf("unexpected dry-run report: %+v", dryReport)
	}

	// Real rotation must re-wrap to v2.
	report, err := RotateDEKs(ctx, db, envBoth, RotateOptions{BatchSize: 10, Tables: targets})
	if err != nil {
		t.Fatalf("RotateDEKs: %v", err)
	}
	if report.TotalRotated != 1 {
		t.Fatalf("expected 1 rotated row, got %+v", report)
	}

	var storedDEK string
	var storedVer int16
	if err := db.QueryRowContext(ctx, `SELECT encrypted_dek, kek_version FROM tmp_rotate_test WHERE id = ?`, id).Scan(&storedDEK, &storedVer); err != nil {
		t.Fatalf("select after rotate: %v", err)
	}
	if storedVer != 2 {
		t.Fatalf("expected kek_version=2, got %d", storedVer)
	}
	if _, err := envV2Only.UnwrapDEK(storedDEK, storedVer, "user:"+id.String()); err != nil {
		t.Fatalf("unwrap with v2-only failed: %v", err)
	}
}
