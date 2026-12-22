package database

import (
	"context"
	"time"

	"github.com/rs/zerolog"
	"github.com/uptrace/bun"
)

// matviewNames lists the reporting materialized views refreshed on a
// schedule. Unique indexes on each view are required for CONCURRENTLY.
var matviewNames = []string{
	"reporting.daily_order_stats",
	"reporting.daily_payment_stats",
	"reporting.daily_customer_stats",
}

// StartMatviewRefresher refreshes the reporting materialized views every
// interval. REFRESH MATERIALIZED VIEW cannot run inside a transaction, so it
// runs on its own connection outside any tx. Failures are logged and never
// crash the process. Returns immediately; cancel ctx to stop.
func StartMatviewRefresher(ctx context.Context, db *bun.DB, interval time.Duration, log zerolog.Logger) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		refreshAll := func() {
			for _, v := range matviewNames {
				if _, err := db.NewRaw("REFRESH MATERIALIZED VIEW CONCURRENTLY " + v).Exec(ctx); err != nil {
					log.Warn().Err(err).Str("view", v).Msg("matview refresh failed")
				}
			}
		}
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				refreshAll()
			}
		}
	}()
}
