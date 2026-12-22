package controller

import (
	"github.com/gofiber/fiber/v2"
	"github.com/hikuga/sewerp/backend/internal/modules/customers/model"
	"github.com/hikuga/sewerp/backend/internal/modules/customers/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

var (
	allowedListQueries = map[string]struct{}{
		"page": {}, "per_page": {}, "search": {},
		"status": {}, "category": {}, "address_type": {},
		"sort_by": {}, "sort_dir": {},
	}
	allowedLookupQueries = map[string]struct{}{
		"q": {}, "search": {},
	}
)

type CustomerController struct {
	usecase   usecases.CustomerUsecase
	connector model.CustomerModelConnector
	validator sharedmodel.StrictValidator
}

func NewCustomerController(
	usecase usecases.CustomerUsecase,
	connector model.CustomerModelConnector,
	validator sharedmodel.StrictValidator,
) CustomerController {
	return CustomerController{
		usecase:   usecase,
		connector: connector,
		validator: validator,
	}
}

func (ctl CustomerController) List(c *fiber.Ctx) error {
	if prob, bad := sharedmodel.ValidateAllowedQueryParams(c, allowedListQueries); bad {
		return sharedmodel.SendProblem(c, prob)
	}

	var q model.CustomerListQuery
	if err := c.QueryParser(&q); err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type:   "https://sewerp.app/errors/validation_failed",
			Title:  "Invalid Query Parameters",
			Status: fiber.StatusUnprocessableEntity,
			Detail: "Unable to parse query parameters.",
			Code:   "INVALID_QUERY",
		})
	}
	q = q.NormalizeAndSync()
	if prob, bad := ctl.validator.ValidateStruct(&q); bad {
		return sharedmodel.SendProblem(c, prob)
	}

	filter := ctl.connector.ToListFilter(q)
	items, meta, err := ctl.usecase.ListCustomers(c.UserContext(), filter)
	if err != nil {
		return handleDomainError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(ctl.connector.ToListResponse(items, meta))
}

func (ctl CustomerController) Lookup(c *fiber.Ctx) error {
	if prob, bad := sharedmodel.ValidateAllowedQueryParams(c, allowedLookupQueries); bad {
		return sharedmodel.SendProblem(c, prob)
	}

	var q model.CustomerLookupQuery
	if err := c.QueryParser(&q); err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type:   "https://sewerp.app/errors/validation_failed",
			Title:  "Invalid Query Parameters",
			Status: fiber.StatusUnprocessableEntity,
			Detail: "Unable to parse lookup query parameters.",
			Code:   "INVALID_QUERY",
		})
	}
	if prob, bad := ctl.validator.ValidateStruct(&q); bad {
		return sharedmodel.SendProblem(c, prob)
	}

	items, err := ctl.usecase.LookupCustomers(c.UserContext(), q.EffectiveSearch())
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ctl.connector.ToLookupResponse(items))
}

func (ctl CustomerController) Detail(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type:   "https://sewerp.app/errors/validation_failed",
			Title:  "Invalid Customer ID",
			Status: fiber.StatusUnprocessableEntity,
			Detail: "Customer ID must be a valid UUIDv7.",
			Code:   "INVALID_ID",
			InvalidParams: []sharedmodel.InvalidParam{{
				Name:   "id",
				Reason: "must be a valid UUIDv7",
			}},
		})
	}

	customer, err := ctl.usecase.GetCustomerDetail(c.UserContext(), id)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.CustomerResponse]{
		Data: ctl.connector.ToResponse(customer),
	})
}

func (ctl CustomerController) Create(c *fiber.Ctx) error {
	var req model.CustomerFormRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}

	entity, err := ctl.connector.ToEntity(req)
	if err != nil {
		return handleDomainError(c, err)
	}

	created, err := ctl.usecase.CreateCustomer(c.UserContext(), entity)
	if err != nil {
		return handleDomainError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(sharedmodel.APIResponse[model.CustomerResponse]{
		Data: ctl.connector.ToResponse(created),
	})
}

func (ctl CustomerController) Update(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type:   "https://sewerp.app/errors/validation_failed",
			Title:  "Invalid Customer ID",
			Status: fiber.StatusUnprocessableEntity,
			Detail: "Customer ID must be a valid UUIDv7.",
			Code:   "INVALID_ID",
			InvalidParams: []sharedmodel.InvalidParam{{
				Name:   "id",
				Reason: "must be a valid UUIDv7",
			}},
		})
	}

	var req model.CustomerFormRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}

	entity, err := ctl.connector.ToEntity(req)
	if err != nil {
		return handleDomainError(c, err)
	}

	updated, err := ctl.usecase.UpdateCustomer(c.UserContext(), id, entity)
	if err != nil {
		return handleDomainError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.CustomerResponse]{
		Data: ctl.connector.ToResponse(updated),
	})
}

func (ctl CustomerController) Archive(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type:   "https://sewerp.app/errors/validation_failed",
			Title:  "Invalid Customer ID",
			Status: fiber.StatusUnprocessableEntity,
			Detail: "Customer ID must be a valid UUIDv7.",
			Code:   "INVALID_ID",
		})
	}

	var req model.ArchiveCustomerRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}

	updated, err := ctl.usecase.ArchiveCustomer(c.UserContext(), id, *req.Archived)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.CustomerResponse]{
		Data: ctl.connector.ToResponse(updated),
	})
}

func (ctl CustomerController) Delete(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type:   "https://sewerp.app/errors/validation_failed",
			Title:  "Invalid Customer ID",
			Status: fiber.StatusUnprocessableEntity,
			Detail: "Customer ID must be a valid UUIDv7.",
			Code:   "INVALID_ID",
		})
	}

	if err := ctl.usecase.DeleteCustomer(c.UserContext(), id); err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[map[string]string]{
		Data: map[string]string{"id": id.String()},
	})
}

func handleDomainError(c *fiber.Ctx, err error) error {
	return sharedmodel.HandleDomainError(c, err, sharedmodel.DomainProblemConfig{
		NotFound: &sharedmodel.ProblemDetails{
			Type:   "https://sewerp.app/errors/not_found",
			Title:  "Pelanggan Tidak Ditemukan",
			Status: fiber.StatusNotFound,
			Detail: "Data pelanggan tidak ditemukan.",
			Code:   "NOT_FOUND",
		},
		Extras: []sharedmodel.ProblemMapper{
			// Customer-specific validation failures surface the invalid
			// "addresses" parameter.
			sharedmodel.OnError(sharedentities.ErrValidation, sharedmodel.ProblemDetails{
				Type:   "https://sewerp.app/errors/validation_failed",
				Title:  "Validation Failed",
				Status: fiber.StatusUnprocessableEntity,
				Detail: err.Error(),
				Code:   "VALIDATION_FAILED",
				InvalidParams: []sharedmodel.InvalidParam{{
					Name:   "addresses",
					Reason: err.Error(),
				}},
			}),
		},
	})
}
