package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/extra/bunotel"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/database"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/logging"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/telemetry"
)

// initLogger installs the global structured logger. It runs before config is
// loaded so that even config failures are reported in structured form, using
// only the raw environment (APP_ENV, LOG_LEVEL, LOG_FILE, OTEL_SERVICE_NAME).
func initLogger() *zerolog.Logger {
	if err := logging.Init(logging.Config{
		Env:         os.Getenv("APP_ENV"),
		Level:       os.Getenv("LOG_LEVEL"),
		FilePath:    os.Getenv("LOG_FILE"),
		ServiceName: firstNonEmpty(os.Getenv("OTEL_SERVICE_NAME"), "sewerp-api"),
	}); err != nil {
		fmt.Fprintln(os.Stderr, "log init error:", err)
		os.Exit(1)
	}
	return logging.L()
}

// loadConfig reads and validates the application configuration.
func loadConfig(boot *zerolog.Logger, envSource string) config.Config {
	cfg, err := config.Load()
	if err != nil {
		boot.Fatal().Err(err).Msg("config error")
	}
	diag := cfg.KeyDiagnostics(envSource)
	boot.Info().
		Str("app_env", cfg.AppEnv).
		Str("env_source", diag.EnvSource).
		Int("active_kek_version", int(diag.ActiveKEKVer)).
		Ints("kek_versions", diag.KEKVersions).
		Str("active_kek_fp", diag.ActiveKEKFP).
		Str("blind_index_fp", diag.BlindIndexFP).
		Bool("biteship_configured", cfg.BiteshipAPIKey != "").
		Msg("config loaded")
	return cfg
}

// initTelemetry starts tracing and metrics (no-op unless OTEL_ENABLED=true)
// and returns the shutdown function that flushes pending spans on exit.
func initTelemetry(boot *zerolog.Logger, cfg *config.Config) telemetry.Shutdown {
	telShutdown, err := telemetry.Init(context.Background(), telemetry.Config{
		Enabled:         cfg.OTelEnabled,
		ServiceName:     cfg.OTelServiceName,
		Env:             cfg.AppEnv,
		OTLPEndpoint:    cfg.OTelEndpoint,
		OTLPHeaders:     cfg.OTelHeaders,
		TracesExporter:  cfg.OTelTracesExporter,
		MetricsExporter: cfg.OTelMetricsExporter,
		SamplerRatio:    cfg.OTelSamplerRatio,
	})
	if err != nil {
		boot.Warn().Err(err).Msg("telemetry init failed; continuing without tracing/metrics")
		return func(context.Context) error { return nil }
	}
	return telShutdown
}

// openDatabase connects the shared bun pool and installs the query hooks used
// for slow-query logging and OTel DB spans.
func openDatabase(boot *zerolog.Logger, cfg *config.Config) *bun.DB {
	db, err := database.NewBunDB(cfg.DatabaseURL, cfg.DBPool())
	if err != nil {
		boot.Fatal().Err(err).Msg("database error")
	}
	db.AddQueryHook(database.NewQueryLoggingHook(time.Duration(cfg.LogSlowQueryMs) * time.Millisecond))
	// bunotel creates a DB span per query as a child of the request span.
	db.AddQueryHook(bunotel.NewQueryHook())
	return db
}

// startMatviewRefresher keeps the reporting materialized views fresh every five
// minutes in the background (REFRESH CONCURRENTLY never blocks readers). The
// returned stop function must run before the database pool is closed.
func startMatviewRefresher(boot *zerolog.Logger, db *bun.DB) context.CancelFunc {
	matviewCtx, matviewStop := context.WithCancel(context.Background())
	database.StartMatviewRefresher(matviewCtx, db, 5*time.Minute, *boot)
	return matviewStop
}

// shutdownTelemetry flushes any pending spans/metrics on exit; failures are
// logged but never block shutdown.
func shutdownTelemetry(boot *zerolog.Logger, fn telemetry.Shutdown) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := fn(ctx); err != nil {
		boot.Warn().Err(err).Msg("telemetry shutdown error")
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
