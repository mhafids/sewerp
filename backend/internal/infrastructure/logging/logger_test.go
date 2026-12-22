package logging

import (
	"testing"

	"github.com/rs/zerolog"
)

func TestInitDefaultsToInfoLevel(t *testing.T) {
	t.Cleanup(func() { zerolog.SetGlobalLevel(zerolog.TraceLevel) })

	if err := Init(Config{Env: "test"}); err != nil {
		t.Fatalf("Init() error = %v", err)
	}

	if got := zerolog.GlobalLevel(); got != zerolog.InfoLevel {
		t.Fatalf("GlobalLevel() = %v, want %v", got, zerolog.InfoLevel)
	}
}

func TestInitRejectsUnknownLevel(t *testing.T) {
	if err := Init(Config{Env: "test", Level: "verbose"}); err == nil {
		t.Fatal("Init() error = nil, want an error for an unknown level")
	}
}
