package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

func SecurityHeaders() fiber.Handler {
	h := helmet.New(helmet.Config{
		XSSProtection:             "1; mode=block",
		ContentTypeNosniff:        "nosniff",
		XFrameOptions:             "DENY",
		ReferrerPolicy:            "no-referrer",
		CrossOriginResourcePolicy: "same-origin",
	})
	return func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-store, no-cache, must-revalidate, private")
		c.Set("Pragma", "no-cache")
		return h(c)
	}
}

func RequestID() fiber.Handler {
	return requestid.New(requestid.Config{
		Header: "X-Request-Id",
		Generator: func() string {
			id, err := sharedentities.NewUUIDv7()
			if err != nil {
				return ""
			}
			return id.String()
		},
	})
}

func CORS(allowOrigins string) fiber.Handler {
	return cors.New(cors.Config{
		AllowOrigins:     allowOrigins,
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,Idempotency-Key,X-Request-Id",
		AllowCredentials: true,
		MaxAge:           3600,
	})
}

func RateLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        300,
		Expiration: 1 * time.Minute,
		LimitReached: func(c *fiber.Ctx) error {
			return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
				Type:   "https://sewerp.app/errors/rate_limited",
				Title:  "Too Many Requests",
				Status: fiber.StatusTooManyRequests,
				Detail: "Rate limit exceeded. Please try again shortly.",
				Code:   "RATE_LIMITED",
			})
		},
	})
}

func Recover() fiber.Handler {
	return recover.New()
}
