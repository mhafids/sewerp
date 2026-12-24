package database

import (
	"context"
	"fmt"
	"sort"

	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
)

// EncryptedTableTarget describes one table whose rows store an envelope-encrypted DEK.
type EncryptedTableTarget struct {
	Table     string
	PKColumn  string
	AADPrefix string
}

// DefaultEncryptedTables lists all 17 tables that store encrypted_dek + kek_version.
var DefaultEncryptedTables = []EncryptedTableTarget{
	{Table: "crm.customers", PKColumn: "id", AADPrefix: ""},
	{Table: "crm.surcharges", PKColumn: "id", AADPrefix: ""},
	{Table: "crm.price_lists", PKColumn: "id", AADPrefix: ""},
	{Table: "supporting.assets", PKColumn: "id", AADPrefix: ""},
	{Table: "supporting.audit_logs", PKColumn: "id", AADPrefix: ""},
	{Table: "fulfillment.couriers", PKColumn: "id", AADPrefix: ""},
	{Table: "fulfillment.courier_shipments", PKColumn: "id", AADPrefix: ""},
	{Table: "fulfillment.biteship_settings", PKColumn: "id", AADPrefix: ""},
	{Table: "fulfillment.biteship_quotes", PKColumn: "id", AADPrefix: ""},
	{Table: "fulfillment.biteship_orders", PKColumn: "id", AADPrefix: ""},
	{Table: "fulfillment.biteship_webhook_deliveries", PKColumn: "id", AADPrefix: ""},
	{Table: "fulfillment.shipment_tracking_logs", PKColumn: "id", AADPrefix: ""},
	{Table: "ordering.order_shipping_plans", PKColumn: "order_id", AADPrefix: ""},
	{Table: "billing.payment_gateways", PKColumn: "id", AADPrefix: ""},
	{Table: "billing.payments", PKColumn: "id", AADPrefix: ""},
	{Table: "ordering.orders", PKColumn: "id", AADPrefix: ""},
	{Table: "ordering.order_items", PKColumn: "id", AADPrefix: ""},
	{Table: "ordering.order_shipments", PKColumn: "id", AADPrefix: ""},
	{Table: "ordering.order_blocks", PKColumn: "id", AADPrefix: ""},
	{Table: "iam.users", PKColumn: "id", AADPrefix: "user:"},
	{Table: "iam.sessions", PKColumn: "id", AADPrefix: "session:"},
	{Table: "iam.oauth_states", PKColumn: "state_hash", AADPrefix: "state:"},
	{Table: "iam.auth_events", PKColumn: "id", AADPrefix: ""},
}

// RotateOptions tunes RotateDEKs execution.
type RotateOptions struct {
	DryRun    bool
	BatchSize int
	Tables    []EncryptedTableTarget
}

// TableRotateStat captures per-table rotation counts.
type TableRotateStat struct {
	Table   string
	Pending int64
	Rotated int64
}

// RotateKEKReport summarizes a RotateDEKs run.
type RotateKEKReport struct {
	TargetKEKVersion int16
	DryRun           bool
	TotalPending     int64
	TotalRotated     int64
	ByTable          []TableRotateStat
}

type dekRow struct {
	PK           string `bun:"pk"`
	EncryptedDEK string `bun:"encrypted_dek"`
	KEKVersion   int16  `bun:"kek_version"`
}

// RotateDEKs re-wraps encrypted_dek rows whose kek_version differs from envelope.ActiveKEKVersion().
// Field ciphertexts are never touched; only encrypted_dek and kek_version are updated.
func RotateDEKs(ctx context.Context, db *bun.DB, envelope crypto.EnvelopeCrypto, opts RotateOptions) (RotateKEKReport, error) {
	activeVer := envelope.ActiveKEKVersion()
	batchSize := opts.BatchSize
	if batchSize <= 0 {
		batchSize = 200
	}
	tables := opts.Tables
	if len(tables) == 0 {
		tables = DefaultEncryptedTables
	}

	report := RotateKEKReport{
		TargetKEKVersion: activeVer,
		DryRun:           opts.DryRun,
		ByTable:          make([]TableRotateStat, 0, len(tables)),
	}

	for _, t := range tables {
		stat, err := rotateTable(ctx, db, envelope, t, activeVer, batchSize, opts.DryRun)
		if err != nil {
			return report, err
		}
		report.TotalPending += stat.Pending
		report.TotalRotated += stat.Rotated
		if stat.Pending > 0 || stat.Rotated > 0 {
			report.ByTable = append(report.ByTable, stat)
		}
	}

	sort.Slice(report.ByTable, func(i, j int) bool {
		return report.ByTable[i].Table < report.ByTable[j].Table
	})
	return report, nil
}

func rotateTable(
	ctx context.Context,
	db *bun.DB,
	envelope crypto.EnvelopeCrypto,
	target EncryptedTableTarget,
	activeVer int16,
	batchSize int,
	dryRun bool,
) (TableRotateStat, error) {
	stat := TableRotateStat{Table: target.Table}

	countQuery := fmt.Sprintf(
		"SELECT COUNT(*) FROM %s WHERE encrypted_dek IS NOT NULL AND encrypted_dek <> '' AND kek_version IS NOT NULL AND kek_version <> ?",
		target.Table,
	)
	if err := db.QueryRowContext(ctx, countQuery, activeVer).Scan(&stat.Pending); err != nil {
		return stat, fmt.Errorf("count pending DEKs in %s: %w", target.Table, err)
	}
	if stat.Pending == 0 || dryRun {
		return stat, nil
	}

	selectQuery := fmt.Sprintf(
		"SELECT %s::text AS pk, encrypted_dek, kek_version FROM %s WHERE encrypted_dek IS NOT NULL AND encrypted_dek <> '' AND kek_version IS NOT NULL AND kek_version <> ? ORDER BY %s ASC LIMIT ?",
		target.PKColumn, target.Table, target.PKColumn,
	)
	updateQuery := fmt.Sprintf(
		"UPDATE %s SET encrypted_dek = ?, kek_version = ? WHERE %s::text = ? AND kek_version = ?",
		target.Table, target.PKColumn,
	)

	for {
		var rows []dekRow
		if err := db.NewRaw(selectQuery, activeVer, batchSize).Scan(ctx, &rows); err != nil {
			return stat, fmt.Errorf("select pending DEKs in %s: %w", target.Table, err)
		}
		if len(rows) == 0 {
			break
		}

		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return stat, fmt.Errorf("begin rotate tx for %s: %w", target.Table, err)
		}

		for _, r := range rows {
			entityID := target.AADPrefix + r.PK
			dek, err := envelope.UnwrapDEK(r.EncryptedDEK, r.KEKVersion, entityID)
			if err != nil {
				_ = tx.Rollback()
				return stat, fmt.Errorf("unwrap DEK in %s (pk=%s, kek_version=%d — ensure APP_KEK_V%d is set): %w",
					target.Table, r.PK, r.KEKVersion, r.KEKVersion, err)
			}
			wrapped, newVer, err := envelope.WrapDEK(dek, entityID)
			crypto.ZeroBytes(dek)
			if err != nil {
				_ = tx.Rollback()
				return stat, fmt.Errorf("wrap DEK in %s (pk=%s): %w", target.Table, r.PK, err)
			}

			res, err := tx.ExecContext(ctx, updateQuery, wrapped, newVer, r.PK, r.KEKVersion)
			if err != nil {
				_ = tx.Rollback()
				return stat, fmt.Errorf("update DEK in %s (pk=%s): %w", target.Table, r.PK, err)
			}
			affected, _ := res.RowsAffected()
			stat.Rotated += affected
		}

		if err := tx.Commit(); err != nil {
			return stat, fmt.Errorf("commit rotate tx for %s: %w", target.Table, err)
		}
	}

	return stat, nil
}
