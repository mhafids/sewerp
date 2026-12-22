package logging

import (
	"fmt"
	"os"
	"testing"

	"github.com/rs/zerolog"
)

func TestTmpCheckOutput(t *testing.T) {
	fmt.Println("plain-stdout")

	direct := zerolog.New(os.Stdout).With().Timestamp().Logger()
	direct.Info().Msg("direct-zerolog")

	cw := zerolog.ConsoleWriter{Out: os.Stdout}
	viaCW := zerolog.New(cw).With().Timestamp().Logger()
	viaCW.Info().Msg("consolewriter-zerolog")

	if err := Init(Config{Env: "development", ServiceName: "x"}); err != nil {
		t.Fatal(err)
	}
	L().Info().Msg("hello-from-logger")
	fmt.Printf("global level=%v\n", zerolog.GlobalLevel())
}
