package config

import (
	"crypto/rand"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func randomKeyB64(t *testing.T) string {
	t.Helper()
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		t.Fatalf("rand.Read: %v", err)
	}
	return base64.StdEncoding.EncodeToString(b)
}

func TestLoadDotEnv_SkipsInProduction(t *testing.T) {
	tmpDir := t.TempDir()
	envPath := filepath.Join(tmpDir, ".env")
	if err := os.WriteFile(envPath, []byte("DATABASE_URL=postgres://from-dotenv/db\n"), 0o600); err != nil {
		t.Fatalf("write .env: %v", err)
	}

	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	t.Setenv("APP_ENV", "production")
	t.Setenv("DATABASE_URL", "")
	_ = os.Unsetenv("DATABASE_URL")

	if src := LoadDotEnv(); src != "process" {
		t.Fatalf("expected process source in production, got %q", src)
	}
	if got := os.Getenv("DATABASE_URL"); got != "" {
		t.Fatalf("expected DATABASE_URL to stay empty in production, got %q", got)
	}
}

func TestLoadDotEnv_LoadsInDevelopmentWithoutOverwrite(t *testing.T) {
	tmpDir := t.TempDir()
	envPath := filepath.Join(tmpDir, ".env")
	content := "DATABASE_URL=postgres://from-dotenv/db\nAPP_PORT=9999\n"
	if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
		t.Fatalf("write .env: %v", err)
	}

	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	t.Setenv("APP_ENV", "development")
	t.Setenv("APP_PORT", "7777")
	_ = os.Unsetenv("DATABASE_URL")
	t.Cleanup(func() { _ = os.Unsetenv("DATABASE_URL") })

	if src := LoadDotEnv(); src != "dotenv" {
		t.Fatalf("expected dotenv source in development, got %q", src)
	}
	if got := os.Getenv("DATABASE_URL"); got != "postgres://from-dotenv/db" {
		t.Fatalf("expected DATABASE_URL from dotenv, got %q", got)
	}
	if got := os.Getenv("APP_PORT"); got != "7777" {
		t.Fatalf("expected exported APP_PORT to win over dotenv, got %q", got)
	}
}

func TestLoadWithOptions_DatabaseOnly(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("DATABASE_URL", "  postgres://user:pass@127.0.0.1:5432/sewerp  ")
	_ = os.Unsetenv("APP_KEK_V1")
	_ = os.Unsetenv("APP_BLIND_INDEX_SECRET")

	cfg, err := LoadWithOptions(LoadOptions{RequireCrypto: false})
	if err != nil {
		t.Fatalf("expected success without crypto keys, got: %v", err)
	}
	if cfg.DatabaseURL != "postgres://user:pass@127.0.0.1:5432/sewerp" {
		t.Fatalf("expected trimmed DATABASE_URL, got %q", cfg.DatabaseURL)
	}
}

func TestLoadWithOptions_RejectsPlaceholderInProduction(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("DATABASE_URL", "postgres://user:pass@127.0.0.1:5432/sewerp")
	t.Setenv("APP_ACTIVE_KEK_VERSION", "1")
	t.Setenv("APP_KEK_V1", examplePlaceholderKEK)
	t.Setenv("APP_BLIND_INDEX_SECRET", randomKeyB64(t))

	if _, err := LoadWithOptions(LoadOptions{RequireCrypto: true}); err == nil {
		t.Fatalf("expected error for placeholder APP_KEK_V1 in production")
	}

	t.Setenv("APP_KEK_V1", randomKeyB64(t))
	t.Setenv("APP_BLIND_INDEX_SECRET", examplePlaceholderBlindIndex)
	if _, err := LoadWithOptions(LoadOptions{RequireCrypto: true}); err == nil {
		t.Fatalf("expected error for placeholder APP_BLIND_INDEX_SECRET in production")
	}
}

func TestKeyDiagnostics_NoSecretLeakAndChangesWithKey(t *testing.T) {
	key1 := randomKeyB64(t)
	key2 := randomKeyB64(t)
	blind := randomKeyB64(t)

	t.Setenv("APP_ENV", "production")
	t.Setenv("DATABASE_URL", "postgres://user:pass@127.0.0.1:5432/sewerp")
	t.Setenv("APP_ACTIVE_KEK_VERSION", "1")
	t.Setenv("APP_KEK_V1", key1)
	t.Setenv("APP_BLIND_INDEX_SECRET", blind)

	cfg1, err := Load()
	if err != nil {
		t.Fatalf("Load cfg1: %v", err)
	}
	diag1 := cfg1.KeyDiagnostics("process")

	if len(diag1.ActiveKEKFP) != 8 || len(diag1.BlindIndexFP) != 8 {
		t.Fatalf("expected 8-char fingerprints, got kek=%q blind=%q", diag1.ActiveKEKFP, diag1.BlindIndexFP)
	}
	if strings.Contains(key1, diag1.ActiveKEKFP) || strings.Contains(blind, diag1.BlindIndexFP) {
		t.Fatalf("fingerprint should be hashed, not substring of key")
	}

	t.Setenv("APP_KEK_V1", key2)
	cfg2, err := Load()
	if err != nil {
		t.Fatalf("Load cfg2: %v", err)
	}
	diag2 := cfg2.KeyDiagnostics("process")
	if diag1.ActiveKEKFP == diag2.ActiveKEKFP {
		t.Fatalf("expected fingerprint to change when KEK changes")
	}
}
