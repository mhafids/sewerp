package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"

	"github.com/hikuga/sewerp/backend/internal/config"
)

// serve runs the HTTP server until SIGINT/SIGTERM, then drains in-flight
// requests gracefully before returning (which lets main close the DB pool).
func serve(boot *zerolog.Logger, cfg *config.Config, app *fiber.App, matviewStop context.CancelFunc) {
	boot.Info().Str("port", cfg.AppPort).Msg("SewERP REST API listening")

	listenErr := make(chan error, 1)
	go func() { listenErr <- app.Listen(":" + cfg.AppPort) }()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-listenErr:
		if err != nil {
			boot.Fatal().Err(err).Msg("server error")
		}
	case s := <-sigCh:
		boot.Info().Str("signal", s.String()).Msg("shutting down; draining in-flight requests")
		matviewStop()
		if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
			boot.Warn().Err(err).Msg("graceful shutdown timed out")
		}
	}
}
