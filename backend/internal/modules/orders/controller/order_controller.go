package controller

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/http/middleware"
	"github.com/hikuga/sewerp/backend/internal/modules/orders/entities"
	"github.com/hikuga/sewerp/backend/internal/modules/orders/model"
	"github.com/hikuga/sewerp/backend/internal/modules/orders/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type OrderController struct {
	uc        usecases.OrderUsecase
	validator sharedmodel.StrictValidator
}

func NewOrderController(uc usecases.OrderUsecase, validator sharedmodel.StrictValidator) OrderController {
	return OrderController{uc: uc, validator: validator}
}

func (ctl OrderController) List(c *fiber.Ctx) error {
	var q model.OrderListQuery
	if err := c.QueryParser(&q); err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Query",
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
			Status: fiber.StatusUnprocessableEntity, Detail: "customer_ids must be valid UUIDv7 values.", Code: "VALIDATION_FAILED",
		})
	}
	items, meta, err := ctl.uc.ListOrders(c.UserContext(), entities.OrderListFilter{
		Page:          q.Page,
		PerPage:       q.PerPage,
		Search:        q.Search,
		CustomerIDs:   customerIDs,
		Status:        q.Status,
		PaymentStatus: q.PaymentStatus,
		Archived:      q.Archived,
		HasPriceList:  q.HasPriceList,
		SortBy:        q.SortBy,
		SortDir:       q.SortDir,
	})
	if err != nil {
		return handleOrderError(c, err)
	}
	resp := make([]model.OrderResponse, 0, len(items))
	for _, it := range items {
		resp = append(resp, model.ToOrderResponse(it))
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": resp,
		"meta": meta,
	})
}

func (ctl OrderController) AvailableCustomers(c *fiber.Ctx) error {
	items, err := ctl.uc.AvailableCustomers(c.UserContext())
	if err != nil {
		return handleOrderError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[[]entities.AvailableCustomer]{Data: items})
}

func (ctl OrderController) Detail(c *fiber.Ctx) error {
	rawID := strings.TrimSpace(c.Params("id"))
	var (
		item entities.Order
		err  error
	)
	if id, parseErr := sharedentities.ParseUUIDv7(rawID); parseErr == nil {
		item, err = ctl.uc.GetOrderDetail(c.UserContext(), id)
	} else if rawID != "" {
		item, err = ctl.uc.GetOrderDetailByCode(c.UserContext(), rawID)
	} else {
		return invalidOrderID(c)
	}
	if err != nil {
		return handleOrderError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.OrderResponse]{
		Data: model.ToOrderResponse(item),
	})
}

func (ctl OrderController) Create(c *fiber.Ctx) error {
	var req model.OrderFormRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	if prob, bad := ctl.validator.ValidateStruct(&req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	item, err := ctl.uc.CreateOrder(c.UserContext(), req)
	if err != nil {
		return handleOrderError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(sharedmodel.APIResponse[model.OrderResponse]{
		Data: model.ToOrderResponse(item),
	})
}

func (ctl OrderController) Update(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidOrderID(c)
	}
	var req model.OrderFormRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	if prob, bad := ctl.validator.ValidateStruct(&req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	item, err := ctl.uc.UpdateOrder(c.UserContext(), id, req)
	if err != nil {
		return handleOrderError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.OrderResponse]{
		Data: model.ToOrderResponse(item),
	})
}

func (ctl OrderController) Archive(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidOrderID(c)
	}
	var req model.OrderArchiveRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	item, err := ctl.uc.ArchiveOrder(c.UserContext(), id, req.Archived)
	if err != nil {
		return handleOrderError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.OrderResponse]{
		Data: model.ToOrderResponse(item),
	})
}

func (ctl OrderController) Delete(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidOrderID(c)
	}
	if err := ctl.uc.DeleteOrder(c.UserContext(), id); err != nil {
		return handleOrderError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[map[string]string]{
		Data: map[string]string{"id": id.String()},
	})
}

func (ctl OrderController) Process(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidOrderID(c)
	}
	item, err := ctl.uc.ProcessOrder(c.UserContext(), id)
	if err != nil {
		return handleOrderError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.OrderResponse]{
		Data: model.ToOrderResponse(item),
	})
}

func (ctl OrderController) SubmitQC(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidOrderID(c)
	}
	var req model.OrderQcRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	item, err := ctl.uc.SubmitQC(c.UserContext(), id, req)
	if err != nil {
		return handleOrderError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.OrderResponse]{
		Data: model.ToOrderResponse(item),
	})
}

func (ctl OrderController) Ship(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidOrderID(c)
	}
	var req model.OrderShipRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	if prob, bad := ctl.validator.ValidateStruct(&req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	item, err := ctl.uc.ShipOrder(c.UserContext(), id, req)
	if err != nil {
		return handleOrderError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.OrderResponse]{
		Data: model.ToOrderResponse(item),
	})
}

func (ctl OrderController) Complete(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidOrderID(c)
	}
	item, err := ctl.uc.CompleteOrder(c.UserContext(), id)
	if err != nil {
		return handleOrderError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.OrderResponse]{
		Data: model.ToOrderResponse(item),
	})
}

func (ctl OrderController) Pay(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidOrderID(c)
	}
	var req model.OrderPayRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	if prob, bad := ctl.validator.ValidateStruct(&req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	item, err := ctl.uc.PayOrder(c.UserContext(), id, req)
	if err != nil {
		return handleOrderError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.OrderResponse]{
		Data: model.ToOrderResponse(item),
	})
}

func (ctl OrderController) Pause(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidOrderID(c)
	}
	var req model.OrderPauseRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	if prob, bad := ctl.validator.ValidateStruct(&req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	item, err := ctl.uc.PauseOrder(c.UserContext(), id, orderActorID(c), req)
	if err != nil {
		return handleOrderError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.OrderResponse]{
		Data: model.ToOrderResponse(item),
	})
}

func (ctl OrderController) Resume(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidOrderID(c)
	}
	item, err := ctl.uc.ResumeOrder(c.UserContext(), id, orderActorID(c))
	if err != nil {
		return handleOrderError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.OrderResponse]{
		Data: model.ToOrderResponse(item),
	})
}

func (ctl OrderController) Calendar(c *fiber.Ctx) error {
	var q struct {
		Year  int `query:"year" validate:"required,min=2020,max=2100"`
		Month int `query:"month" validate:"required,min=1,max=12"`
	}
	if err := c.QueryParser(&q); err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Query",
			Status: fiber.StatusUnprocessableEntity, Detail: "Parameter query tidak valid.", Code: "INVALID_QUERY",
		})
	}
	if prob, bad := ctl.validator.ValidateStruct(&q); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	items, err := ctl.uc.CalendarOrders(c.UserContext(), q.Year, q.Month)
	if err != nil {
		return handleOrderError(c, err)
	}
	resp := make([]model.CalendarOrderResponse, 0, len(items))
	for _, it := range items {
		resp = append(resp, model.ToCalendarOrderResponse(it))
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.CalendarResponse]{
		Data: model.CalendarResponse{Year: q.Year, Month: q.Month, Orders: resp},
	})
}

func orderActorID(c *fiber.Ctx) *uuid.UUID {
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

func invalidOrderID(c *fiber.Ctx) error {
	return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
		Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Order ID",
		Status: fiber.StatusUnprocessableEntity, Detail: "id harus berupa UUIDv7 yang valid.", Code: "INVALID_ID",
	})
}

func handleOrderError(c *fiber.Ctx, err error) error {
	return sharedmodel.HandleDomainError(c, err, sharedmodel.DomainProblemConfig{
		NotFound: &sharedmodel.ProblemDetails{
			Type:   "https://sewerp.app/errors/not_found",
			Title:  "Not Found",
			Status: fiber.StatusNotFound,
			Detail: "Data order tidak ditemukan.",
			Code:   "NOT_FOUND",
		},
		Internal: &sharedmodel.ProblemDetails{
			Type:   "https://sewerp.app/errors/internal_error",
			Title:  "Internal Server Error",
			Status: fiber.StatusInternalServerError,
			Detail: "Terjadi kesalahan internal pada modul order.",
			Code:   "INTERNAL_ERROR",
		},
	})
}
