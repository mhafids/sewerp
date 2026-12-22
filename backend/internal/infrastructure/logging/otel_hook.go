package logging

import (
	"github.com/rs/zerolog"
	"go.opentelemetry.io/otel/trace"
)

// OTelTraceHook is a zerolog hook that stamps the active OpenTelemetry span
// context (trace_id, span_id, sampled) onto every log event whose event
// context carries a span. It keeps log lines and trace data correlated with
// zero effort at call sites (use logging.Debug/Info/Warn/Error).
type OTelTraceHook struct{}

func (OTelTraceHook) Run(e *zerolog.Event, _ zerolog.Level, _ string) {
	ctx := e.GetCtx()
	if ctx == nil {
		return
	}
	sc := trace.SpanContextFromContext(ctx)
	if !sc.IsValid() {
		return
	}
	e.Str("trace_id", sc.TraceID().String())
	e.Str("span_id", sc.SpanID().String())
	if sc.IsSampled() {
		return
	}
	e.Bool("trace_sampled", false)
}
