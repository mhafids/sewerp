package controller

import (
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/hikuga/sewerp/backend/internal/infrastructure/http/middleware"
	"github.com/hikuga/sewerp/backend/internal/modules/sitesettings/model"
	"github.com/hikuga/sewerp/backend/internal/modules/sitesettings/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type SiteSettingsController struct {
	usecase   usecases.SiteSettingsUsecase
	connector model.SiteSettingsModelConnector
	validator sharedmodel.StrictValidator
}

func NewSiteSettingsController(
	usecase usecases.SiteSettingsUsecase,
	connector model.SiteSettingsModelConnector,
	validator sharedmodel.StrictValidator,
) SiteSettingsController {
	return SiteSettingsController{usecase: usecase, connector: connector, validator: validator}
}

func (ctl SiteSettingsController) GetAdmin(c *fiber.Ctx) error {
	settings, err := ctl.usecase.GetSettings(c.UserContext())
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.SiteSettingsResponse]{
		Data: ctl.connector.ToResponse(settings, false),
	})
}

func (ctl SiteSettingsController) Update(c *fiber.Ctx) error {
	var req model.UpdateSettingsRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	input, err := ctl.connector.ToEntity(req)
	if err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "Validation Failed",
			Status: fiber.StatusUnprocessableEntity, Detail: "ID rekening tidak valid.", Code: "VALIDATION_FAILED",
			InvalidParams: []sharedmodel.InvalidParam{{Name: "bank_accounts.id", Reason: "invalid uuid"}},
		})
	}
	updated, err := ctl.usecase.UpdateSettings(c.UserContext(), input, actorID(c), c.IP())
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.SiteSettingsResponse]{
		Data: ctl.connector.ToResponse(updated, false),
	})
}

func (ctl SiteSettingsController) UploadLogo(c *fiber.Ctx) error {
	variant := strings.TrimSpace(c.Params("variant"))
	ct := strings.ToLower(c.Get(fiber.HeaderContentType))
	if !strings.HasPrefix(ct, "multipart/form-data") {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/unsupported_media_type", Title: "Unsupported Media Type",
			Status: fiber.StatusUnsupportedMediaType, Detail: "Content-Type harus multipart/form-data.", Code: "UNSUPPORTED_MEDIA_TYPE",
		})
	}
	fh, err := c.FormFile("file")
	if err != nil || fh == nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "File Required",
			Status: fiber.StatusUnprocessableEntity, Detail: "Field multipart 'file' wajib disertakan.", Code: "VALIDATION_FAILED",
		})
	}
	if fh.Size <= 0 || fh.Size > usecases.MaxLogoUploadBytes {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/file_upload_rejected", Title: "File Size Invalid",
			Status: fiber.StatusUnprocessableEntity, Detail: "Ukuran logo harus antara 1 byte hingga 2 MB.", Code: "FILE_TOO_LARGE",
		})
	}
	f, err := fh.Open()
	if err != nil {
		return handleDomainError(c, err)
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, usecases.MaxLogoUploadBytes+1))
	if err != nil {
		return handleDomainError(c, err)
	}
	updated, err := ctl.usecase.UploadLogo(c.UserContext(), variant, fh.Filename, raw, actorID(c), c.IP())
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.SiteSettingsResponse]{
		Data: ctl.connector.ToResponse(updated, false),
	})
}

func (ctl SiteSettingsController) DeleteLogo(c *fiber.Ctx) error {
	updated, err := ctl.usecase.DeleteLogo(c.UserContext(), strings.TrimSpace(c.Params("variant")), actorID(c), c.IP())
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.SiteSettingsResponse]{
		Data: ctl.connector.ToResponse(updated, false),
	})
}

func (ctl SiteSettingsController) PublicSettings(c *fiber.Ctx) error {
	settings, err := ctl.usecase.GetSettings(c.UserContext())
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.PublicSiteSettingsResponse]{
		Data: ctl.connector.ToPublicResponse(settings),
	})
}

func (ctl SiteSettingsController) PublicLogo(c *fiber.Ctx) error {
	logo, data, err := ctl.usecase.OpenLogo(c.UserContext(), strings.TrimSpace(c.Params("variant")))
	if err != nil {
		return handleDomainError(c, err)
	}
	etag := `"` + logo.SHA256Checksum + `"`
	c.Set(fiber.HeaderETag, etag)
	c.Set(fiber.HeaderCacheControl, "public, max-age=300, must-revalidate")
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("Cross-Origin-Resource-Policy", "same-site")
	if logo.MimeType == "image/svg+xml" {
		c.Set(fiber.HeaderContentSecurityPolicy, "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	}
	if strings.TrimSpace(c.Get(fiber.HeaderIfNoneMatch)) == etag {
		return c.SendStatus(fiber.StatusNotModified)
	}
	c.Set(fiber.HeaderContentType, logo.MimeType)
	c.Set(fiber.HeaderContentDisposition, "inline; filename=\""+sanitizeHeaderValue(logo.FileName)+"\"")
	c.Set("Last-Modified", logo.UpdatedAt.UTC().Format(time.RFC1123))
	return c.Status(fiber.StatusOK).Send(data)
}

func actorID(c *fiber.Ctx) *uuid.UUID {
	if id, ok := c.Locals(middleware.AuthUserIDKey).(uuid.UUID); ok {
		return &id
	}
	if raw, ok := c.Locals(middleware.AuthUserIDKey).(string); ok {
		if id, err := uuid.Parse(raw); err == nil {
			return &id
		}
	}
	return nil
}

func sanitizeHeaderValue(v string) string {
	return strings.Map(func(r rune) rune {
		if r < 32 || r == '"' || r == '\\' || r > 126 {
			return -1
		}
		return r
	}, v)
}

func handleDomainError(c *fiber.Ctx, err error) error {
	return sharedmodel.HandleDomainError(c, err, sharedmodel.DomainProblemConfig{
		NotFound: &sharedmodel.ProblemDetails{
			Type:   "https://sewerp.app/errors/not_found",
			Title:  "Logo Tidak Ditemukan",
			Status: fiber.StatusNotFound,
			Detail: "Logo belum diunggah.",
			Code:   "NOT_FOUND",
		},
	})
}

var _ = sharedentities.ErrNotFound
var _ = strconv.Itoa
