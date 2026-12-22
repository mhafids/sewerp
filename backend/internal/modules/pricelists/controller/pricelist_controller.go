package controller

import (
	"github.com/gofiber/fiber/v2"
	"github.com/hikuga/sewerp/backend/internal/modules/pricelists/model"
	"github.com/hikuga/sewerp/backend/internal/modules/pricelists/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

var (
	allowedListQueries = map[string]struct{}{
		"page": {}, "per_page": {}, "search": {},
		"customer_ids": {}, "status": {}, "has_upcharge": {},
		"sort_by": {}, "sort_dir": {},
	}
	allowedLookupQueries = map[string]struct{}{
		"customer_id": {}, "q": {}, "search": {},
	}
)

type PriceListController struct {
	usecase   usecases.PriceListUsecase
	connector model.PriceListModelConnector
	validator sharedmodel.StrictValidator
}

func NewPriceListController(
	usecase usecases.PriceListUsecase,
	connector model.PriceListModelConnector,
	validator sharedmodel.StrictValidator,
) PriceListController {
	return PriceListController{usecase: usecase, connector: connector, validator: validator}
}

func (ctl PriceListController) List(c *fiber.Ctx) error {
	if prob, bad := sharedmodel.ValidateAllowedQueryParams(c, allowedListQueries); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	var q model.PriceListListQuery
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
	customerIDs, err := q.ParseCustomerIDs()
	if err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Customer IDs",
			Status: fiber.StatusUnprocessableEntity, Detail: "customer_ids must be comma-separated valid UUIDv7 values.", Code: "VALIDATION_FAILED",
			InvalidParams: []sharedmodel.InvalidParam{{Name: "customer_ids", Reason: "must be valid UUIDv7 list"}},
		})
	}
	items, meta, err := ctl.usecase.ListPriceLists(c.UserContext(), ctl.connector.ToListFilter(q, customerIDs))
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ctl.connector.ToListResponse(items, meta))
}

func (ctl PriceListController) Lookup(c *fiber.Ctx) error {
	if prob, bad := sharedmodel.ValidateAllowedQueryParams(c, allowedLookupQueries); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	var q model.PriceListLookupQuery
	if err := c.QueryParser(&q); err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Query Parameters",
			Status: fiber.StatusUnprocessableEntity, Detail: "Unable to parse lookup query parameters.", Code: "INVALID_QUERY",
		})
	}
	if prob, bad := ctl.validator.ValidateStruct(&q); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	customerID, err := sharedentities.ParseUUIDv7(q.CustomerID)
	if err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Customer ID",
			Status: fiber.StatusUnprocessableEntity, Detail: "customer_id must be a valid UUIDv7.", Code: "INVALID_ID",
		})
	}
	items, err := ctl.usecase.LookupPriceListsByCustomer(c.UserContext(), customerID, q.EffectiveSearch())
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ctl.connector.ToLookupResponse(items))
}

func (ctl PriceListController) AvailableCustomers(c *fiber.Ctx) error {
	items, err := ctl.usecase.GetAvailableCustomers(c.UserContext())
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ctl.connector.ToAvailableCustomersResponse(items))
}

func (ctl PriceListController) Detail(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidIDProblem(c)
	}
	item, err := ctl.usecase.GetPriceListDetail(c.UserContext(), id)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.PriceListResponse]{
		Data: ctl.connector.ToResponse(item),
	})
}

func (ctl PriceListController) Create(c *fiber.Ctx) error {
	var req model.PriceListFormRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	entity, err := ctl.connector.ToEntity(req)
	if err != nil {
		return handleDomainError(c, err)
	}
	created, err := ctl.usecase.CreatePriceList(c.UserContext(), entity)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(sharedmodel.APIResponse[model.PriceListResponse]{
		Data: ctl.connector.ToResponse(created),
	})
}

func (ctl PriceListController) Update(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidIDProblem(c)
	}
	var req model.PriceListFormRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	entity, err := ctl.connector.ToEntity(req)
	if err != nil {
		return handleDomainError(c, err)
	}
	updated, err := ctl.usecase.UpdatePriceList(c.UserContext(), id, entity)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.PriceListResponse]{
		Data: ctl.connector.ToResponse(updated),
	})
}

func (ctl PriceListController) Archive(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidIDProblem(c)
	}
	var req model.ArchivePriceListRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	updated, err := ctl.usecase.ArchivePriceList(c.UserContext(), id, *req.Archived)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.PriceListResponse]{
		Data: ctl.connector.ToResponse(updated),
	})
}

func (ctl PriceListController) Delete(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidIDProblem(c)
	}
	if err := ctl.usecase.DeletePriceList(c.UserContext(), id); err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[map[string]string]{
		Data: map[string]string{"id": id.String()},
	})
}

func invalidIDProblem(c *fiber.Ctx) error {
	return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
		Type:   "https://sewerp.app/errors/validation_failed",
		Title:  "Invalid PriceList ID",
		Status: fiber.StatusUnprocessableEntity,
		Detail: "PriceList ID must be a valid UUIDv7.",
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
			Title:  "Daftar Harga Tidak Ditemukan",
			Status: fiber.StatusNotFound,
			Detail: "Data daftar harga tidak ditemukan.",
			Code:   "NOT_FOUND",
		},
	})
}
