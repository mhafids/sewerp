package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/migrate"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/migrations"
)

// NewBunDB opens a pgx-backed database/sql pool (binary protocol, faster
// decode than pgdriver) and pings it before returning.
func NewBunDB(dsn string, poolCfg config.DBPoolConfig) (*bun.DB, error) {
	pgxCfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	sqldb := stdlib.OpenDB(*pgxCfg)
	sqldb.SetMaxOpenConns(poolCfg.MaxOpenConns)
	sqldb.SetMaxIdleConns(poolCfg.MaxIdleConns)
	sqldb.SetConnMaxLifetime(time.Duration(poolCfg.ConnMaxLifetimeSeconds) * time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sqldb.PingContext(ctx); err != nil {
		_ = sqldb.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	db := bun.NewDB(sqldb, pgdialect.New())
	return db, nil
}

// migrationAdvisoryLockID serializes migrations across processes sharing the
// same database. Without it, parallel `go test` packages (or two app instances
// booting at once) can both run DDL and leave the schema half-applied.
const migrationAdvisoryLockID int64 = 0x534557455250 // "SEWERP"

// withMigrationLock runs fn while holding a Postgres advisory lock on a
// dedicated connection, so concurrent migrators queue instead of racing.
func withMigrationLock(ctx context.Context, db *bun.DB, fn func() error) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("acquire migration connection: %w", err)
	}
	defer conn.Close()

	if _, err := conn.ExecContext(ctx, "SELECT pg_advisory_lock(?)", migrationAdvisoryLockID); err != nil {
		return fmt.Errorf("acquire migration lock: %w", err)
	}
	defer func() {
		// Unlock on the same pinned connection even if the caller's context
		// was cancelled, otherwise the lock leaks for the life of the session.
		_, _ = conn.ExecContext(context.WithoutCancel(ctx), "SELECT pg_advisory_unlock(?)", migrationAdvisoryLockID)
	}()

	return fn()
}

func MigrateUp(ctx context.Context, db *bun.DB) error {
	return withMigrationLock(ctx, db, func() error {
		migrator := migrate.NewMigrator(db, migrations.Migrations)
		if err := migrator.Init(ctx); err != nil {
			return fmt.Errorf("migrator init: %w", err)
		}
		if _, err := migrator.Migrate(ctx); err != nil {
			return fmt.Errorf("migrator up: %w", err)
		}
		return nil
	})
}

func MigrateDown(ctx context.Context, db *bun.DB) error {
	return withMigrationLock(ctx, db, func() error {
		migrator := migrate.NewMigrator(db, migrations.Migrations)
		if err := migrator.Init(ctx); err != nil {
			return fmt.Errorf("migrator init: %w", err)
		}
		if _, err := migrator.Rollback(ctx); err != nil {
			return fmt.Errorf("migrator down: %w", err)
		}
		return nil
	})
}
