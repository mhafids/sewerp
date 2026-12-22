package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// Metrics records per-request OTel metrics:
//   - sewerp.http.requests        (counter, 1 per request)
//   - sewerp.http.request.duration (histogram, seconds)
//
// Labels: http.request.method, http.route, http.response.status_code.
// When telemetry is disabled the global meter provider is a no-op, so this
// middleware is effectively free.
func Metrics() fiber.Handler {
	meter := otel.Meter("github.com/hikuga/sewerp/backend/internal/infrastructure/http")

	requests, _ := meter.Int64Counter(
		"sewerp.http.requests",
		metric.WithDescription("Number of HTTP requests handled by SewERP API"),
	)
	duration, _ := meter.Float64Histogram(
		"sewerp.http.request.duration",
		metric.WithDescription("HTTP request latency in seconds"),
		metric.WithExplicitBucketBoundaries(0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10),
	)

	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()

		route := c.Route().Path
		if route == "" {
			route = "unmatched"
		}
		attrs := metric.WithAttributes(
			attribute.String("http.request.method", c.Method()),
			attribute.String("http.route", route),
			attribute.Int("http.response.status_code", c.Response().StatusCode()),
		)
		requests.Add(c.UserContext(), 1, attrs)
		duration.Record(c.UserContext(), time.Since(start).Seconds(), attrs)
		return err
	}
}
