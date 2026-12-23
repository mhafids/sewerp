// Package telemetry wires OpenTelemetry (traces + metrics) for SewERP.
//
// Exporters are selected by configuration:
//   - "otlp"     : OTLP/gRPC to OTEL_EXPORTER_OTLP_ENDPOINT (default)
//   - "console"  : human-readable dump to stdout (local debugging, no collector)
//   - "none"     : skip that signal
//
// When Enabled is false the global OTel providers stay no-op: all
// instrumentation in the codebase remains wired but nothing is created or
// exported, so dev/test environments need no collector.
package telemetry

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/stdout/stdoutmetric"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.34.0"
)

// Config mirrors the OTEL_* environment surface parsed in internal/config.
type Config struct {
	Enabled         bool
	ServiceName     string
	Env             string
	OTLPEndpoint    string            // e.g. http://localhost:4317
	OTLPHeaders     map[string]string // OTEL_EXPORTER_OTLP_HEADERS ("k=v,k2=v2")
	TracesExporter  string            // otlp | console | none
	MetricsExporter string            // otlp | console | none
	SamplerRatio    float64           // 0..1
}

// Shutdown flushes and releases all registered providers.
type Shutdown func(context.Context) error

// Init registers the global TracerProvider and MeterProvider.
// A nil-safe no-op Shutdown is returned when telemetry is disabled.
func Init(ctx context.Context, cfg Config) (Shutdown, error) {
	if !cfg.Enabled {
		return func(context.Context) error { return nil }, nil
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(cfg.ServiceName),
			semconv.ServiceVersion("dev"),
			semconv.DeploymentEnvironmentName(cfg.Env),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("telemetry resource: %w", err)
	}

	shutdowns := make([]func(context.Context) error, 0, 2)

	if err := initTracing(ctx, cfg, res, &shutdowns); err != nil {
		return nil, err
	}
	if err := initMetrics(ctx, cfg, res, &shutdowns); err != nil {
		return nil, err
	}

	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return func(ctx context.Context) error {
		var firstErr error
		for _, fn := range shutdowns {
			if err := fn(ctx); err != nil && firstErr == nil {
				firstErr = err
			}
		}
		return firstErr
	}, nil
}

func initTracing(ctx context.Context, cfg Config, res *resource.Resource, shutdowns *[]func(context.Context) error) error {
	switch strings.ToLower(cfg.TracesExporter) {
	case "none":
		return nil
	case "console":
		exp, err := stdouttrace.New(stdouttrace.WithWriter(os.Stdout), stdouttrace.WithPrettyPrint())
		if err != nil {
			return fmt.Errorf("stdout trace exporter: %w", err)
		}
		tp := sdktrace.NewTracerProvider(
			sdktrace.WithResource(res),
			sdktrace.WithBatcher(exp),
			sdktrace.WithSampler(sampler(cfg)),
		)
		otel.SetTracerProvider(tp)
		*shutdowns = append(*shutdowns, tp.Shutdown)
		return nil
	default: // "otlp"
		exp, err := otlpTraceExporter(ctx, cfg)
		if err != nil {
			return err
		}
		tp := sdktrace.NewTracerProvider(
			sdktrace.WithResource(res),
			sdktrace.WithBatcher(exp),
			sdktrace.WithSampler(sampler(cfg)),
		)
		otel.SetTracerProvider(tp)
		*shutdowns = append(*shutdowns, tp.Shutdown)
		return nil
	}
}

func initMetrics(ctx context.Context, cfg Config, res *resource.Resource, shutdowns *[]func(context.Context) error) error {
	switch strings.ToLower(cfg.MetricsExporter) {
	case "none":
		return nil
	case "console":
		exp, err := stdoutmetric.New(stdoutmetric.WithPrettyPrint())
		if err != nil {
			return fmt.Errorf("stdout metric exporter: %w", err)
		}
		mp := sdkmetric.NewMeterProvider(
			sdkmetric.WithResource(res),
			sdkmetric.WithReader(sdkmetric.NewPeriodicReader(exp, sdkmetric.WithInterval(15*time.Second))),
		)
		otel.SetMeterProvider(mp)
		*shutdowns = append(*shutdowns, mp.Shutdown)
		return nil
	default: // "otlp"
		exp, err := otlpMetricExporter(ctx, cfg)
		if err != nil {
			return err
		}
		mp := sdkmetric.NewMeterProvider(
			sdkmetric.WithResource(res),
			sdkmetric.WithReader(sdkmetric.NewPeriodicReader(exp, sdkmetric.WithInterval(15*time.Second))),
		)
		otel.SetMeterProvider(mp)
		*shutdowns = append(*shutdowns, mp.Shutdown)
		return nil
	}
}

func sampler(cfg Config) sdktrace.Sampler {
	ratio := cfg.SamplerRatio
	if ratio <= 0 {
		ratio = 1
	}
	if ratio > 1 {
		ratio = 1
	}
	return sdktrace.ParentBased(sdktrace.TraceIDRatioBased(ratio))
}

// splitEndpoint turns "http://localhost:4317" into ("localhost:4317", insecure=true).
func splitEndpoint(endpoint string) (hostPort string, insecure bool, err error) {
	if strings.TrimSpace(endpoint) == "" {
		return "localhost:4317", true, nil
	}
	if !strings.Contains(endpoint, "://") {
		return strings.TrimRight(endpoint, "/"), false, nil
	}
	u, perr := url.Parse(endpoint)
	if perr != nil || u.Host == "" {
		return "", false, fmt.Errorf("invalid OTEL_EXPORTER_OTLP_ENDPOINT: %q", endpoint)
	}
	return u.Host, u.Scheme == "http", nil
}

func otlpTraceExporter(ctx context.Context, cfg Config) (sdktrace.SpanExporter, error) {
	hostPort, insecure, err := splitEndpoint(cfg.OTLPEndpoint)
	if err != nil {
		return nil, err
	}
	opts := []otlptracegrpc.Option{otlptracegrpc.WithEndpoint(hostPort)}
	if insecure {
		opts = append(opts, otlptracegrpc.WithInsecure())
	}
	if len(cfg.OTLPHeaders) > 0 {
		opts = append(opts, otlptracegrpc.WithHeaders(cfg.OTLPHeaders))
	}
	exp, err := otlptracegrpc.New(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("otlp trace exporter: %w", err)
	}
	return exp, nil
}

func otlpMetricExporter(ctx context.Context, cfg Config) (sdkmetric.Exporter, error) {
	hostPort, insecure, err := splitEndpoint(cfg.OTLPEndpoint)
	if err != nil {
		return nil, err
	}
	opts := []otlpmetricgrpc.Option{otlpmetricgrpc.WithEndpoint(hostPort)}
	if insecure {
		opts = append(opts, otlpmetricgrpc.WithInsecure())
	}
	if len(cfg.OTLPHeaders) > 0 {
		opts = append(opts, otlpmetricgrpc.WithHeaders(cfg.OTLPHeaders))
	}
	exp, err := otlpmetricgrpc.New(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("otlp metric exporter: %w", err)
	}
	return exp, nil
}
