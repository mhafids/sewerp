package controller

import (
	"github.com/gofiber/fiber/v2"
	"github.com/hikuga/sewerp/backend/internal/modules/surcharges/model"
	"github.com/hikuga/sewerp/backend/internal/modules/surcharges/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

var (
	allowedListQueries = map[string]struct{}{
		"page": {}, "per_page": {}, "search": {},
		"scope": {}, "status": {}, "sort_by": {}, "sort_dir": {},
	}
	allowedLookupQueries = map[string]struct{}{
		"q": {}, "search": {}, "scope": {},
	}
)

type SurchargeController struct {
	usecase   usecases.SurchargeUsecase
	connector model.SurchargeModelConnector
	validator sharedmodel.StrictValidator
}

func NewSurchargeController(
	usecase usecases.SurchargeUsecase,
	connector model.SurchargeModelConnector,
	validator sharedmodel.StrictValidator,
) SurchargeController {
	return SurchargeController{usecase: usecase, connector: connector, validator: validator}
}

func (ctl SurchargeController) List(c *fiber.Ctx) error {
	if prob, bad := sharedmodel.ValidateAllowedQueryParams(c, allowedListQueries); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	var q model.SurchargeListQuery
	if err := c.QueryParser(&q); err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Query Parameters",
			Status: fiber.StatusUnprocessableEntity, Detail: "Unable to parse query parameters.", Code: "INVALID_QUERY",
		})
	}
	q = q.NormalizeAndSync()
	if prob, bad := ctl.validator.ValidateStruct(&q); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	items, meta, err := ctl.usecase.ListSurcharges(c.UserContext(), ctl.connector.ToListFilter(q))
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ctl.connector.ToListResponse(items, meta))
}

func (ctl SurchargeController) Lookup(c *fiber.Ctx) error {
	if prob, bad := sharedmodel.ValidateAllowedQueryParams(c, allowedLookupQueries); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	var q model.SurchargeLookupQuery
	if err := c.QueryParser(&q); err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Query Parameters",
			Status: fiber.StatusUnprocessableEntity, Detail: "Unable to parse lookup query parameters.", Code: "INVALID_QUERY",
		})
	}
	if prob, bad := ctl.validator.ValidateStruct(&q); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	items, err := ctl.usecase.LookupSurcharges(c.UserContext(), q.EffectiveSearch(), q.Scope)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ctl.connector.ToLookupResponse(items))
}

func (ctl SurchargeController) Detail(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidIDProblem(c)
	}
	item, err := ctl.usecase.GetSurchargeDetail(c.UserContext(), id)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.SurchargeResponse]{
		Data: ctl.connector.ToResponse(item),
	})
}

func (ctl SurchargeController) Create(c *fiber.Ctx) error {
	var req model.SurchargeFormRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	created, err := ctl.usecase.CreateSurcharge(c.UserContext(), ctl.connector.ToEntity(req))
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(sharedmodel.APIResponse[model.SurchargeResponse]{
		Data: ctl.connector.ToResponse(created),
	})
}

func (ctl SurchargeController) Update(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidIDProblem(c)
	}
	var req model.SurchargeFormRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	updated, err := ctl.usecase.UpdateSurcharge(c.UserContext(), id, ctl.connector.ToEntity(req))
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.SurchargeResponse]{
		Data: ctl.connector.ToResponse(updated),
	})
}

func (ctl SurchargeController) Archive(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidIDProblem(c)
	}
	var req model.ArchiveSurchargeRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	updated, err := ctl.usecase.ArchiveSurcharge(c.UserContext(), id, *req.Archived)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.SurchargeResponse]{
		Data: ctl.connector.ToResponse(updated),
	})
}

func (ctl SurchargeController) Delete(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidIDProblem(c)
	}
	if err := ctl.usecase.DeleteSurcharge(c.UserContext(), id); err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[map[string]string]{
		Data: map[string]string{"id": id.String()},
	})
}

func invalidIDProblem(c *fiber.Ctx) error {
	return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
		Type:   "https://sewerp.app/errors/validation_failed",
		Title:  "Invalid Surcharge ID",
		Status: fiber.StatusUnprocessableEntity,
		Detail: "Surcharge ID must be a valid UUIDv7.",
		Code:   "INVALID_ID",
		InvalidParams: []sharedmodel.InvalidParam{{
			Name:   "id",
			Reason: "must be a valid UUIDv7",
		}},
	})
}

func handleDomainError(c *fiber.Ctx, err error) error {
	return sharedmodel.HandleDomainError(c, err, sharedmodel.DomainProblemConfig{
		NotFound: &sharedmodel.ProblemDetails{
			Type:   "https://sewerp.app/errors/not_found",
			Title:  "Biaya Tambahan Tidak Ditemukan",
			Status: fiber.StatusNotFound,
			Detail: "Data biaya tambahan tidak ditemukan.",
			Code:   "NOT_FOUND",
		},
	})
}
