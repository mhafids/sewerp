package main

import (
	"context"
	"time"

	"github.com/hikuga/sewerp/backend/internal/config"
	infrahttp "github.com/hikuga/sewerp/backend/internal/infrastructure/http"
	currepo "github.com/hikuga/sewerp/backend/internal/modules/couriers/repositories"
	curuc "github.com/hikuga/sewerp/backend/internal/modules/couriers/usecases"
	notifuc "github.com/hikuga/sewerp/backend/internal/modules/notifications/usecases"
)

// main bootstraps the process and hands control to the HTTP server.
//
// Wiring is split by concern so each step stays readable:
//   - bootstrap.go       config, logging, telemetry, database, background jobs
//   - dependencies.go    application wiring (repositories -> usecases -> controllers)
//   - routes.go          HTTP route registration
//   - lifecycle.go       serving requests and graceful shutdown
func main() {
	// Load .env only in non-production environments; production reads strictly
	// from process environment variables.
	envSource := config.LoadDotEnv()

	boot := initLogger()
	cfg := loadConfig(boot, envSource)
	telShutdown := initTelemetry(boot, &cfg)

	db := openDatabase(boot, &cfg)
	defer db.Close()

	matviewStop := startMatviewRefresher(boot, db)
	defer matviewStop()

	deps := buildDependencies(&cfg, boot, db)

	notifCtx, notifCancel := context.WithCancel(context.Background())
	defer notifCancel()
	stopNotifWorker := notifuc.StartDeadlineReminderWorker(notifCtx, db, deps.notificationUC, 15*time.Minute, *boot)
	defer stopNotifWorker()
	courierRepo := currepo.NewCourierRepository(db)
	stopCleanupWorker := curuc.StartShipmentCleanupWorker(notifCtx, db, courierRepo, time.Hour, *boot)
	defer stopCleanupWorker()

	app := infrahttp.NewFiberApp(cfg)
	registerRoutes(app, deps)

	// Fail-closed authorization means a route with no iam.endpoint_permissions
	// row is unreachable for everyone. Catch that at boot instead of shipping a
	// silent 403 to users.
	if uncovered := deps.authorizer.UncoveredRoutes(app); len(uncovered) > 0 {
		boot.Fatal().
			Strs("routes", uncovered).
			Int("count", len(uncovered)).
			Msg("routes are missing iam.endpoint_permissions policies")
	}

	serve(boot, &cfg, app, matviewStop)
	shutdownTelemetry(boot, telShutdown)
}
