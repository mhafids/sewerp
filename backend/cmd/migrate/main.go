package main

import (
	"os"

	"github.com/hikuga/sewerp/backend/internal/config"
)

// main bootstraps logging and configuration, then dispatches to one of the
// migration commands. Command implementations live in commands.go; the
// bootstrap helpers live in bootstrap.go.
func main() {
	// Load .env only in non-production environments; production reads strictly
	// from process environment variables.
	envSource := config.LoadDotEnv()

	boot := initLogger()

	if len(os.Args) < 2 {
		boot.Fatal().Msg("usage: migrate [up|down|seed|rotate-kek [--dry-run] [--batch=200]]")
	}
	cmd := os.Args[1]

	requireCrypto := cmd == "seed" || cmd == "rotate-kek"
	cfg := loadConfig(boot, envSource, config.LoadOptions{RequireCrypto: requireCrypto})
	db := openDatabase(boot, cfg)
	defer db.Close()

	switch cmd {
	case "up":
		runUp(boot, db)
	case "down":
		runDown(boot, db)
	case "seed":
		runSeed(boot, cfg, db)
	case "rotate-kek":
		runRotateKEK(boot, cfg, db, os.Args[2:])
	default:
		boot.Fatal().Str("cmd", cmd).Msg("unknown command (expected up|down|seed|rotate-kek)")
	}
}
