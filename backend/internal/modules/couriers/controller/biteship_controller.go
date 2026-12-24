package controller

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/hikuga/sewerp/backend/internal/infrastructure/http/middleware"
	"github.com/hikuga/sewerp/backend/internal/modules/couriers/model"
	"github.com/hikuga/sewerp/backend/internal/modules/couriers/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type BiteshipController struct {
	usecase          usecases.BiteshipUsecase
	validator        sharedmodel.StrictValidator
	webhookHeaderKey string
}

func NewBiteshipController(usecase usecases.BiteshipUsecase, validator sharedmodel.StrictValidator, webhookHeaderKey string) BiteshipController {
	return BiteshipController{usecase: usecase, validator: validator, webhookHeaderKey: strings.TrimSpace(webhookHeaderKey)}
}

func biteshipActorID(c *fiber.Ctx) *uuid.UUID {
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

func (ctl BiteshipController) Status(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.BiteshipStatusResponse]{Data: ctl.usecase.Status()})
}

func (ctl BiteshipController) GetSettings(c *fiber.Ctx) error {
	res, err := ctl.usecase.GetSettings(c.UserContext())
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.BiteshipOriginSettingsResponse]{Data: res})
}

func (ctl BiteshipController) UpdateSettings(c *fiber.Ctx) error {
	var req model.BiteshipOriginSettingsRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	if prob, bad := ctl.validator.ValidateStruct(&req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	res, err := ctl.usecase.UpdateSettings(c.UserContext(), req, biteshipActorID(c))
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.BiteshipOriginSettingsResponse]{Data: res})
}

func (ctl BiteshipController) SearchAreas(c *fiber.Ctx) error {
	input := strings.TrimSpace(c.Query("input"))
	if input == "" {
		input = strings.TrimSpace(c.Query("q"))
	}
	areas, err := ctl.usecase.SearchAreas(c.UserContext(), input)
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[[]model.BiteshipAreaResponse]{Data: areas})
}

func (ctl BiteshipController) SyncCouriers(c *fiber.Ctx) error {
	res, err := ctl.usecase.SyncCouriers(c.UserContext())
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[map[string]any]{Data: res})
}

func (ctl BiteshipController) GetRates(c *fiber.Ctx) error {
	var req model.BiteshipRateRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	if prob, bad := ctl.validator.ValidateStruct(&req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	res, err := ctl.usecase.GetRateQuote(c.UserContext(), req, biteshipActorID(c))
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.BiteshipRateQuoteResponse]{Data: res})
}

func (ctl BiteshipController) CreateOrder(c *fiber.Ctx) error {
	var req model.BiteshipCreateOrderRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	if prob, bad := ctl.validator.ValidateStruct(&req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	res, err := ctl.usecase.CreateOrderFromQuote(c.UserContext(), req, biteshipActorID(c))
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(sharedmodel.APIResponse[model.BiteshipCreateOrderResponse]{Data: res})
}

func (ctl BiteshipController) CancelOrder(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid ID",
			Status: fiber.StatusUnprocessableEntity, Detail: "ID order Biteship tidak valid.", Code: "VALIDATION_FAILED",
		})
	}
	var req model.BiteshipCancelOrderRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	if prob, bad := ctl.validator.ValidateStruct(&req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	res, err := ctl.usecase.CancelOrder(c.UserContext(), id, req.ReasonCode, req.Reason, biteshipActorID(c))
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[map[string]any]{Data: res})
}

func (ctl BiteshipController) SetServiceExternalStatus(c *fiber.Ctx) error {
	courierID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return invalidCourierIDProblem(c)
	}
	serviceID, err := uuid.Parse(c.Params("service_id"))
	if err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Service ID",
			Status: fiber.StatusUnprocessableEntity, Detail: "ID layanan tidak valid.", Code: "VALIDATION_FAILED",
		})
	}
	var req model.BiteshipServiceStatusRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	if prob, bad := ctl.validator.ValidateStruct(&req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	res, err := ctl.usecase.SetServiceExternalStatus(c.UserContext(), courierID, serviceID, req.Status)
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.CourierServiceResponse]{Data: model.NewCourierModelConnector().ToServiceResponse(res)})
}

func (ctl BiteshipController) RefreshTracking(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid ID",
			Status: fiber.StatusUnprocessableEntity, Detail: "ID pengiriman tidak valid.", Code: "VALIDATION_FAILED",
		})
	}
	res, err := ctl.usecase.RefreshTrackingByShipment(c.UserContext(), id)
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.BiteshipTrackingResponse]{Data: res})
}

func (ctl BiteshipController) Webhook(c *fiber.Ctx) error {
	body := c.Body()
	// Biteship's URL verification sends an empty body and expects 2xx before
	// the endpoint is saved. Accept the handshake regardless of secret state.
	if len(strings.TrimSpace(string(body))) == 0 {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"success": true, "data": map[string]any{"verified": true}})
	}
	headerValue := ""
	if ctl.webhookHeaderKey != "" {
		headerValue = c.Get(ctl.webhookHeaderKey)
	}
	if !ctl.usecase.VerifyWebhookHeader(headerValue) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"success": false, "error": "invalid webhook header"})
	}
	res, err := ctl.usecase.HandleWebhook(c.UserContext(), c.Get("X-Biteship-Delivery-Id"), body)
	if err != nil {
		if strings.Contains(err.Error(), "tidak valid") {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "error": "webhook processing failed"})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"success": true, "data": res})
}

var _ = sharedentities.ErrValidation
