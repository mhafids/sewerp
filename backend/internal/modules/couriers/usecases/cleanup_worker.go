package usecases

import (
	"context"
	"time"

	"github.com/rs/zerolog"
	"github.com/uptrace/bun"

	currepo "github.com/hikuga/sewerp/backend/internal/modules/couriers/repositories"
)

const DeliveredShipmentRetention = 72 * time.Hour

func StartShipmentCleanupWorker(ctx context.Context, db *bun.DB, repo currepo.CourierRepository, interval time.Duration, log zerolog.Logger) context.CancelFunc {
	workerCtx, cancel := context.WithCancel(ctx)
	go func() {
		if interval <= 0 {
			interval = time.Hour
		}
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		run := func() {
			var locked bool
			if err := db.NewRaw("SELECT pg_try_advisory_lock(?)", int64(2026122502)).Scan(workerCtx, &locked); err != nil {
				log.Warn().Err(err).Msg("shipment cleanup worker lock failed")
				return
			}
			if !locked {
				return
			}
			defer func() { _, _ = db.NewRaw("SELECT pg_advisory_unlock(?)", int64(2026122502)).Exec(workerCtx) }()
			cutoff := time.Now().UTC().Add(-DeliveredShipmentRetention)
			n, err := repo.CleanupDeliveredShipments(workerCtx, cutoff)
			if err != nil {
				log.Warn().Err(err).Msg("shipment cleanup worker failed")
			} else if n > 0 {
				log.Info().Int64("deleted", n).Msg("delivered shipments older than 3 days hard deleted")
			}
		}
		run()
		for {
			select {
			case <-workerCtx.Done():
				return
			case <-ticker.C:
				run()
			}
		}
	}()
	return cancel
}
