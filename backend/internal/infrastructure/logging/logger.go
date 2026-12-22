// Package logging provides structured application logging for SewERP.
//
// It is built on zerolog and emits:
//   - human-readable console output in development
//   - JSON output in production
//
// Output always goes to stdout and, when LOG_FILE is configured, also to a
// rotating file (lumberjack). Every log entry can be correlated to a request
// via request_id (see WithRequestID / FromContext) and to a trace via
// trace_id / span_id (see otel_hook.go).
//
// The package is intentionally free of OpenTelemetry SDK dependencies except
// for reading the active span context, so it stays cheap to import anywhere.
package logging

import (
	"context"
	"io"
	"log"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog"
	"gopkg.in/natefinch/lumberjack.v2"
)

type contextKey struct{}

var (
	global     atomic.Pointer[zerolog.Logger]
	RequestKey = contextKey{}
)

func init() {
	// Default to a disabled logger so that unit tests and packages that use
	// logging before main() runs stay silent. cmd/api and cmd/migrate call
	// Init explicitly.
	nop := zerolog.Nop()
	global.Store(&nop)
}

// Config controls how the global logger is built.
type Config struct {
	// Env is the APP_ENV value: "development", "production" or "test".
	Env string
	// Level is one of debug, info, warn, error (LOG_LEVEL).
	Level string
	// FilePath is the optional log file path (LOG_FILE). Empty = stdout only.
	FilePath string
	// ServiceName is stamped on every log entry.
	ServiceName string
}

// Init builds the global logger from cfg. It returns an error only when the
// log file cannot be opened or the level is invalid.
func Init(cfg Config) error {
	// ParseLevel("") matches the empty NoLevel name and returns NoLevel, which
	// would silence every log line below it. Treat an unset level as info so
	// the default configuration still logs.
	rawLevel := strings.ToLower(strings.TrimSpace(cfg.Level))
	if rawLevel == "" {
		rawLevel = zerolog.InfoLevel.String()
	}
	level, err := zerolog.ParseLevel(rawLevel)
	if err != nil {
		return err
	}
	zerolog.SetGlobalLevel(level)

	console := zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}
	jsonStdout := os.Stdout

	writers := make([]io.Writer, 0, 2)
	if cfg.Env == "production" {
		writers = append(writers, jsonStdout)
	} else {
		writers = append(writers, console)
	}

	if strings.TrimSpace(cfg.FilePath) != "" {
		fileWriter := &lumberjack.Logger{
			Filename:   cfg.FilePath,
			MaxSize:    100, // megabytes
			MaxAge:     7,   // days
			MaxBackups: 5,
			Compress:   true,
		}
		// Files always get machine-readable JSON regardless of console format.
		writers = append(writers, fileWriter)
	}

	l := zerolog.New(io.MultiWriter(writers...)).
		With().
		Timestamp().
		Str("service", cfg.ServiceName).
		Str("env", cfg.Env).
		Logger().
		Hook(OTelTraceHook{})

	global.Store(&l)
	// Bridge Go stdlib "log" calls (third-party libs) into zerolog at info.
	log.SetFlags(0)
	log.SetOutput(stdlogBridge{logger: l})
	return nil
}

// L returns the global logger. Safe for concurrent use.
func L() *zerolog.Logger {
	return global.Load()
}

// WithRequestID stores a logger decorated with request_id into ctx, so every
// log call made while handling the request inherits the correlation id.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	if ctx == nil {
		// Guard against nil parents: context.WithValue(nil, ...) panics.
		ctx = context.Background()
	}
	if requestID == "" {
		return ctx
	}
	reqCtx := FromContext(ctx).With().Str("request_id", requestID).Logger()
	return context.WithValue(ctx, RequestKey, &reqCtx)
}

// FromContext returns the request-scoped logger previously stored with
// WithRequestID, or the global logger when none is present.
func FromContext(ctx context.Context) *zerolog.Logger {
	if ctx != nil {
		if l, ok := ctx.Value(RequestKey).(*zerolog.Logger); ok && l != nil {
			return l
		}
	}
	return L()
}

// Debug/Warn/Info/Error return a zerolog event bound to both the request
// logger and the context, so OTelTraceHook can attach trace_id/span_id.
func Debug(ctx context.Context) *zerolog.Event {
	return FromContext(ctx).Debug().Ctx(ctx)
}

func Info(ctx context.Context) *zerolog.Event {
	return FromContext(ctx).Info().Ctx(ctx)
}

func Warn(ctx context.Context) *zerolog.Event {
	return FromContext(ctx).Warn().Ctx(ctx)
}

func Error(ctx context.Context) *zerolog.Event {
	return FromContext(ctx).Error().Ctx(ctx)
}

// stdlogBridge routes stdlib log output into zerolog at info level so
// third-party libraries that use the standard logger do not print raw lines.
type stdlogBridge struct {
	logger zerolog.Logger
}

func (b stdlogBridge) Write(p []byte) (int, error) {
	msg := strings.TrimRight(string(p), "\n")
	b.logger.Info().Str("stdlib", "log").Msg(msg)
	return len(p), nil
}
