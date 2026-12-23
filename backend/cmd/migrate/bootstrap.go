package main

import (
	"fmt"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/extra/bunotel"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/database"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/logging"
)

// initLogger installs the global structured logger using only the raw
// environment, so failures before config.Load() are still reported.
func initLogger() *zerolog.Logger {
	if err := logging.Init(logging.Config{
		Env:         os.Getenv("APP_ENV"),
		Level:       os.Getenv("LOG_LEVEL"),
		FilePath:    os.Getenv("LOG_FILE"),
		ServiceName: firstNonEmpty(os.Getenv("OTEL_SERVICE_NAME"), "sewerp-migrate"),
	}); err != nil {
		fmt.Fprintln(os.Stderr, "log init error:", err)
		os.Exit(1)
	}
	return logging.L()
}

// loadConfig reads and validates the application configuration.
func loadConfig(boot *zerolog.Logger, envSource string, opts config.LoadOptions) config.Config {
	cfg, err := config.LoadWithOptions(opts)
	if err != nil {
		boot.Fatal().Err(err).Msg("config error")
	}
	ev := boot.Info().
		Str("app_env", cfg.AppEnv).
		Str("env_source", envSource).
		Bool("require_crypto", opts.RequireCrypto)
	if opts.RequireCrypto {
		diag := cfg.KeyDiagnostics(envSource)
		ev = ev.
			Int("active_kek_version", int(diag.ActiveKEKVer)).
			Ints("kek_versions", diag.KEKVersions).
			Str("active_kek_fp", diag.ActiveKEKFP).
			Str("blind_index_fp", diag.BlindIndexFP)
	}
	ev.Msg("config loaded")
	return cfg
}

// openDatabase connects the shared bun pool with the same query hooks used by
// the API, so migration/seed queries are logged and traced consistently.
func openDatabase(boot *zerolog.Logger, cfg config.Config) *bun.DB {
	db, err := database.NewBunDB(cfg.DatabaseURL, cfg.DBPool())
	if err != nil {
		boot.Fatal().Err(err).Msg("database error")
	}
	db.AddQueryHook(database.NewQueryLoggingHook(time.Duration(cfg.LogSlowQueryMs) * time.Millisecond))
	db.AddQueryHook(bunotel.NewQueryHook())
	return db
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
