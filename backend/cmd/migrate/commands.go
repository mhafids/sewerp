package main

import (
	"context"
	"flag"

	"github.com/rs/zerolog"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/database"
	currepo "github.com/hikuga/sewerp/backend/internal/modules/couriers/repositories"
	curuc "github.com/hikuga/sewerp/backend/internal/modules/couriers/usecases"
	srgrepo "github.com/hikuga/sewerp/backend/internal/modules/surcharges/repositories"
	srguc "github.com/hikuga/sewerp/backend/internal/modules/surcharges/usecases"
)

// runUp applies all pending migrations.
func runUp(boot *zerolog.Logger, db *bun.DB) {
	if err := database.MigrateUp(context.Background(), db); err != nil {
		boot.Fatal().Err(err).Msg("migrate up failed")
	}
	boot.Info().Msg("migrations applied successfully")
}

// runDown rolls back the latest migration.
func runDown(boot *zerolog.Logger, db *bun.DB) {
	if err := database.MigrateDown(context.Background(), db); err != nil {
		boot.Fatal().Err(err).Msg("migrate down failed")
	}
	boot.Info().Msg("migrations rolled back successfully")
}

// runSeed migrates first, rotates any existing DEKs wrapped by older KEK versions
// to the active KEK, then upserts the baseline reference data: surcharges,
// couriers, courier shipments and billing gateways.
func runSeed(boot *zerolog.Logger, cfg config.Config, db *bun.DB) {
	ctx := context.Background()

	if err := database.MigrateUp(ctx, db); err != nil {
		boot.Fatal().Err(err).Msg("migrate up before seed failed")
	}

	envelope, err := crypto.NewEnvelopeCrypto(cfg.KEKs, cfg.ActiveKEKVer)
	if err != nil {
		boot.Fatal().Err(err).Msg("crypto error")
	}

	report, err := database.RotateDEKs(ctx, db, envelope, database.RotateOptions{BatchSize: 200})
	if err != nil {
		boot.Fatal().Err(err).Msg("rotate KEK during seed failed")
	}
	if report.TotalRotated > 0 {
		boot.Info().
			Int("target_kek_version", int(report.TargetKEKVersion)).
			Int64("total_rotated", report.TotalRotated).
			Int("tables_affected", len(report.ByTable)).
			Msg("existing DEKs rotated to active KEK")
	} else {
		boot.Info().Int("target_kek_version", int(report.TargetKEKVersion)).Msg("no rows needed KEK rotation")
	}

	srgRepo := srgrepo.NewSurchargeRepository(db)
	srgUC := srguc.NewSurchargeUsecase(srgRepo, envelope)
	if err := database.SeedSurcharges(ctx, db, srgUC); err != nil {
		boot.Fatal().Err(err).Msg("seed surcharges failed")
	}

	curRepo := currepo.NewCourierRepository(db)
	curUC := curuc.NewCourierUsecase(curRepo, envelope, cfg.BlindIndexKey)
	if err := database.SeedCouriers(ctx, db, curUC); err != nil {
		boot.Fatal().Err(err).Msg("seed couriers failed")
	}
	if err := database.SeedCourierShipments(ctx, db, curUC); err != nil {
		boot.Fatal().Err(err).Msg("seed courier shipments failed")
	}
	if err := database.SeedBilling(ctx, db, envelope); err != nil {
		boot.Fatal().Err(err).Msg("seed billing failed")
	}

	boot.Info().Msgf("seed completed (%d surcharges, 8 couriers, 6 shipments, billing gateways; existing billing/courier rows skipped)", database.SurchargeSeedCount())
}

// runRotateKEK re-wraps encrypted_dek across all encrypted tables to the active KEK.
func runRotateKEK(boot *zerolog.Logger, cfg config.Config, db *bun.DB, args []string) {
	fs := flag.NewFlagSet("rotate-kek", flag.ExitOnError)
	dryRun := fs.Bool("dry-run", false, "report pending rows without updating")
	batchSize := fs.Int("batch", 200, "rows processed per transaction batch")
	if err := fs.Parse(args); err != nil {
		boot.Fatal().Err(err).Msg("invalid rotate-kek flags")
	}
	if *batchSize <= 0 {
		boot.Fatal().Int("batch", *batchSize).Msg("--batch must be >= 1")
	}

	envelope, err := crypto.NewEnvelopeCrypto(cfg.KEKs, cfg.ActiveKEKVer)
	if err != nil {
		boot.Fatal().Err(err).Msg("crypto error")
	}

	report, err := database.RotateDEKs(context.Background(), db, envelope, database.RotateOptions{
		DryRun:    *dryRun,
		BatchSize: *batchSize,
	})
	if err != nil {
		boot.Fatal().Err(err).Msg("rotate-kek failed")
	}

	for _, t := range report.ByTable {
		boot.Info().
			Str("table", t.Table).
			Int64("pending", t.Pending).
			Int64("rotated", t.Rotated).
			Bool("dry_run", report.DryRun).
			Msg("rotate-kek table summary")
	}
	boot.Info().
		Int("target_kek_version", int(report.TargetKEKVersion)).
		Int64("total_pending", report.TotalPending).
		Int64("total_rotated", report.TotalRotated).
		Bool("dry_run", report.DryRun).
		Msg("rotate-kek completed")
}
