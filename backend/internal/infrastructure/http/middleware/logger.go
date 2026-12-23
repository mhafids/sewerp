package middleware

import (
	"context"
	"fmt"
	"runtime/debug"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/logging"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
	"github.com/rs/zerolog"
)

// Logger emits one structured access-log entry per request and stores a
// request-scoped zerolog logger (decorated with request_id) in the user
// context so every handler log line is correlated automatically.
//
// It also recovers panics from downstream handlers: the panic is logged with
// a stack trace, a 500 ProblemDetails response is written, and the access-log
// entry still reflects the failed request. fiber's Recover middleware stays
// registered as the outermost safety net.
//
// Must be registered after middleware.RequestID. Skipped paths (e.g.
// /healthz) are matched on the exact path.
func Logger(skipPaths ...string) fiber.Handler {
	skip := make(map[string]struct{}, len(skipPaths))
	for _, p := range skipPaths {
		skip[p] = struct{}{}
	}

	return func(c *fiber.Ctx) (retErr error) {
		start := time.Now()
		requestID, _ := c.Locals("requestid").(string)

		// Give every downstream log call this request's correlation id.
		c.SetUserContext(logging.WithRequestID(c.UserContext(), requestID))
		ctx := c.UserContext()

		panicked := false
		func() {
			defer func() {
				if r := recover(); r != nil {
					panicked = true
					logging.Error(ctx).
						Str("event", "panic").
						Str("panic", fmt.Sprint(r)).
						Bytes("stack", debug.Stack()).
						Msg("panic recovered")
					_ = sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
						Type:   "https://sewerp.app/errors/internal_error",
						Title:  "Internal Server Error",
						Status: fiber.StatusInternalServerError,
						Detail: "Terjadi kesalahan internal pada server.",
						Code:   "INTERNAL_ERROR",
					})
				}
			}()
			retErr = c.Next()
		}()

		if _, ok := skip[c.Path()]; !ok {
			logAccess(c, ctx, start, retErr, panicked)
		}
		if panicked {
			// Response already written; swallow the panic from the framework.
			return nil
		}
		return retErr
	}
}

func logAccess(c *fiber.Ctx, ctx context.Context, start time.Time, err error, panicked bool) {
	status := c.Response().StatusCode()

	var ev *zerolog.Event
	switch {
	case panicked || status >= 500:
		ev = logging.Error(ctx)
	case err != nil:
		ev = logging.Warn(ctx).Err(err)
	default:
		ev = logging.Info(ctx)
	}

	ev.
		Str("event", "access").
		Str("method", c.Method()).
		Str("path", c.Path()).
		Str("route", c.Route().Path).
		Int("status", status).
		Dur("latency", time.Since(start)).
		Int("bytes_out", len(c.Response().Body())).
		Int("bytes_in", len(c.Request().Body())).
		Str("ip", c.IP()).
		Msg("request")
}
