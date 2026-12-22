package controller

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/hikuga/sewerp/backend/internal/modules/iam/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

func handleDomainError(c *fiber.Ctx, err error) error {
	if problem, ok := iamProblem(err); ok {
		return sharedmodel.SendProblem(c, problem)
	}
	return sharedmodel.HandleDomainError(c, err, sharedmodel.DomainProblemConfig{
		NotFound: &sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/not_found", Title: "Data Tidak Ditemukan",
			Status: fiber.StatusNotFound, Detail: "Data IAM tidak ditemukan.", Code: "NOT_FOUND",
		},
	})
}

func iamProblem(err error) (sharedmodel.ProblemDetails, bool) {
	switch {
	case errors.Is(err, sharedentities.ErrUnauthorized):
		return sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/unauthorized", Title: "Unauthorized",
			Status: fiber.StatusUnauthorized, Detail: "Sesi tidak valid atau sudah kedaluwarsa.", Code: "UNAUTHORIZED",
		}, true
	case errors.Is(err, sharedentities.ErrForbidden):
		return sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/forbidden", Title: "Forbidden",
			Status: fiber.StatusForbidden, Detail: "Anda tidak memiliki izin untuk aksi ini.", Code: "FORBIDDEN",
		}, true
	case errors.Is(err, usecases.ErrUserPending):
		return sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/user_pending", Title: "Menunggu Persetujuan",
			Status: fiber.StatusForbidden, Detail: "Akun Anda menunggu persetujuan owner.", Code: "USER_PENDING",
		}, true
	case errors.Is(err, usecases.ErrUserRejected):
		return sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/user_rejected", Title: "Akun Ditolak",
			Status: fiber.StatusForbidden, Detail: "Pendaftaran akun Anda ditolak.", Code: "USER_REJECTED",
		}, true
	case errors.Is(err, usecases.ErrUserSuspended):
		return sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/user_suspended", Title: "Akun Ditangguhkan",
			Status: fiber.StatusForbidden, Detail: "Akun Anda sedang ditangguhkan.", Code: "USER_SUSPENDED",
		}, true
	case errors.Is(err, usecases.ErrEmailNotAllowed):
		return sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/email_not_allowed", Title: "Email Tidak Diizinkan",
			Status: fiber.StatusForbidden, Detail: "Akun Google ini tidak diizinkan untuk masuk.", Code: "EMAIL_NOT_ALLOWED",
		}, true
	case errors.Is(err, usecases.ErrInvalidState):
		return sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/invalid_state", Title: "Login Kedaluwarsa",
			Status: fiber.StatusBadRequest, Detail: "Sesi login sudah kedaluwarsa. Silakan ulangi.", Code: "INVALID_STATE",
		}, true
	case errors.Is(err, usecases.ErrDevLoginOff):
		return sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/not_found", Title: "Not Found",
			Status: fiber.StatusNotFound, Detail: "Endpoint tidak tersedia.", Code: "NOT_FOUND",
		}, true
	}
	return sharedmodel.ProblemDetails{}, false
}

func parseUUIDv7List(raw []string) ([]uuid.UUID, error) {
	out := make([]uuid.UUID, 0, len(raw))
	for _, s := range raw {
		id, err := uuid.Parse(strings.TrimSpace(s))
		if err != nil {
			return nil, sharedentities.ErrValidation
		}
		out = append(out, id)
	}
	return out, nil
}

func optionalUUIDv7(raw string) (*uuid.UUID, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, sharedentities.ErrValidation
	}
	return &id, nil
}
