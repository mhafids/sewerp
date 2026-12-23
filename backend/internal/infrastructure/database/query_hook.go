package database

import (
	"context"
	"time"

	"github.com/uptrace/bun"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/hikuga/sewerp/backend/internal/infrastructure/logging"
)

// QueryLoggingHook is a bun.QueryHook that:
//   - logs every query at debug level with its duration
//   - logs failed queries at warn level with the error
//   - logs slow queries (duration > slowThreshold) at warn level
//   - records query duration + failures into OTel metrics
//
// It coexists with bunotel's span-producing hook: bunotel handles tracing,
// this hook handles logs + metrics.
type QueryLoggingHook struct {
	slowThreshold time.Duration
	queryDuration metric.Float64Histogram
	queryErrors   metric.Int64Counter
}

func NewQueryLoggingHook(slowThreshold time.Duration) QueryLoggingHook {
	if slowThreshold <= 0 {
		slowThreshold = 500 * time.Millisecond
	}
	meter := otel.Meter("github.com/hikuga/sewerp/backend/internal/infrastructure/database")
	duration, _ := meter.Float64Histogram(
		"sewerp.db.query.duration",
		metric.WithDescription("Database query latency in seconds"),
		metric.WithExplicitBucketBoundaries(0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5),
	)
	errs, _ := meter.Int64Counter(
		"sewerp.db.query.errors",
		metric.WithDescription("Database queries that returned an error"),
	)
	return QueryLoggingHook{
		slowThreshold: slowThreshold,
		queryDuration: duration,
		queryErrors:   errs,
	}
}

// Bun's hook chain passes the returned context to the next hook and to
// database/sql. It must never be nil: the next hook (e.g. bunotel) and
// database/sql dereference it, and the noop global tracer panics with
// "cannot create context from nil parent".
func (h QueryLoggingHook) BeforeQuery(ctx context.Context, event *bun.QueryEvent) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return ctx
}

func (h QueryLoggingHook) AfterQuery(ctx context.Context, event *bun.QueryEvent) {
	dur := time.Since(event.StartTime)
	query := event.Query

	attrs := metric.WithAttributes(
		attribute.String("db.operation", event.Operation()),
	)
	h.queryDuration.Record(ctx, dur.Seconds(), attrs)

	logCtx := logging.FromContext(ctx)
	if event.Err != nil {
		h.queryErrors.Add(ctx, 1, attrs)
		logCtx.Warn().
			Ctx(ctx).
			Err(event.Err).
			Str("db.operation", event.Operation()).
			Str("db.query", query).
			Dur("duration", dur).
			Msg("database query failed")
		return
	}
	if dur > h.slowThreshold {
		logCtx.Warn().
			Ctx(ctx).
			Str("db.operation", event.Operation()).
			Str("db.query", query).
			Dur("duration", dur).
			Dur("threshold", h.slowThreshold).
			Msg("slow database query")
		return
	}
	logCtx.Debug().
		Ctx(ctx).
		Str("db.operation", event.Operation()).
		Str("db.query", query).
		Dur("duration", dur).
		Msg("database query")
}

// compile-time interface check
var _ bun.QueryHook = QueryLoggingHook{}
