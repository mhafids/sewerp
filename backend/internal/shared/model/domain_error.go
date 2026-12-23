package model

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"

	"github.com/hikuga/sewerp/backend/internal/infrastructure/logging"
)

// ProblemMapper maps a domain error to a ProblemDetails response. Returning
// false means "not mine", letting the next mapper (or the shared defaults)
// handle the error.
type ProblemMapper func(err error) (ProblemDetails, bool)

// OnError builds a ProblemMapper from a sentinel error, the common case for
// module-specific domain errors.
func OnError(target error, problem ProblemDetails) ProblemMapper {
	return func(err error) (ProblemDetails, bool) {
		if errors.Is(err, target) {
			return problem, true
		}
		return ProblemDetails{}, false
	}
}

// DomainProblemConfig customizes the central domain-error handler per module.
//
//   - Extras run first and win, so module-specific mappings (e.g. asset
//     integrity errors, billing auth errors) take precedence.
//   - NotFound / Internal override the shared fallback wording so existing
//     client-facing responses stay byte-identical after the refactor.
type DomainProblemConfig struct {
	NotFound *ProblemDetails
	Internal *ProblemDetails
	Extras   []ProblemMapper
}

// HandleDomainError converts a usecase error into an RFC 7807 ProblemDetails
// response. Mappings shared across every module (not found, conflict,
// validation, pagination cap) live here once; internal errors (the default
// case) are additionally logged with the request's request_id / trace_id so
// 500s stop being invisible.
func HandleDomainError(c *fiber.Ctx, err error, cfg DomainProblemConfig) error {
	for _, mapper := range cfg.Extras {
		if problem, ok := mapper(err); ok {
			return SendProblem(c, problem)
		}
	}

	ctx := c.UserContext()

	switch {
	case errors.Is(err, sharedentities.ErrNotFound):
		if cfg.NotFound != nil {
			return SendProblem(c, *cfg.NotFound)
		}
		return SendProblem(c, ProblemDetails{
			Type:   "https://sewerp.app/errors/not_found",
			Title:  "Not Found",
			Status: fiber.StatusNotFound,
			Detail: "Data tidak ditemukan.",
			Code:   "NOT_FOUND",
		})
	case errors.Is(err, sharedentities.ErrConflict):
		return SendProblem(c, ProblemDetails{
			Type:   "https://sewerp.app/errors/conflict",
			Title:  "Konflik Data",
			Status: fiber.StatusConflict,
			Detail: err.Error(),
			Code:   "CONFLICT",
		})
	case errors.Is(err, sharedentities.ErrPaginationCapExceeded):
		return SendProblem(c, ProblemDetails{
			Type:   "https://sewerp.app/errors/pagination_limit_exceeded",
			Title:  "Batas Maksimal Data Terlampaui",
			Status: fiber.StatusUnprocessableEntity,
			Detail: "Maksimal data yang dapat ditampilkan adalah 1000 data. Silakan gunakan filter atau pencarian.",
			Code:   "PAGINATION_CAP_EXCEEDED",
		})
	case errors.Is(err, sharedentities.ErrValidation):
		return SendProblem(c, ProblemDetails{
			Type:   "https://sewerp.app/errors/validation_failed",
			Title:  "Validation Failed",
			Status: fiber.StatusUnprocessableEntity,
			Detail: err.Error(),
			Code:   "VALIDATION_FAILED",
		})
	default:
		// Unknown / internal error: log the cause (previously swallowed),
		// then answer with a generic 500 ProblemDetails.
		logging.Error(ctx).
			Err(err).
			Str("event", "internal_error").
			Str("method", c.Method()).
			Str("path", c.Path()).
			Msg("unhandled domain error returned as 500")

		if cfg.Internal != nil {
			return SendProblem(c, *cfg.Internal)
		}
		return SendProblem(c, ProblemDetails{
			Type:   "https://sewerp.app/errors/internal_error",
			Title:  "Internal Server Error",
			Status: fiber.StatusInternalServerError,
			Detail: "Terjadi kesalahan internal pada server.",
			Code:   "INTERNAL_ERROR",
		})
	}
}
