package api_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/database"
	currepo "github.com/hikuga/sewerp/backend/internal/modules/couriers/repositories"
	curuc "github.com/hikuga/sewerp/backend/internal/modules/couriers/usecases"
)

// seedCouriersForTest seeds the courier master + shipments via the same
// idempotent seeders used by cmd/migrate seed.
func seedCouriersForTest(t *testing.T, db *bun.DB, cfg config.Config) {
	t.Helper()
	envelope, err := crypto.NewEnvelopeCrypto(cfg.KEKs, cfg.ActiveKEKVer)
	require.NoError(t, err)
	repo := currepo.NewCourierRepository(db)
	uc := curuc.NewCourierUsecase(repo, envelope, cfg.BlindIndexKey)
	require.NoError(t, database.SeedCouriers(context.Background(), db, uc))
	require.NoError(t, database.SeedCourierShipments(context.Background(), db, uc))
}

// seedCourierIDByCode resolves a seeded courier ID directly from the DB.
func seedCourierIDByCode(t *testing.T, db *bun.DB, code string) string {
	t.Helper()
	var row struct {
		ID uuid.UUID `bun:"id"`
	}
	err := db.NewSelect().
		TableExpr("fulfillment.couriers").
		Column("id").
		Where("code = ?", code).
		Scan(context.Background(), &row)
	require.NoError(t, err)
	return row.ID.String()
}
