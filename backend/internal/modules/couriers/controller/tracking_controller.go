package controller

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/hikuga/sewerp/backend/internal/modules/couriers/model"
	"github.com/hikuga/sewerp/backend/internal/modules/couriers/usecases"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

// TrackingController dispatches shipment tracking to the integration that owns
// the shipment's courier (Biteship or KALOG).
type TrackingController struct {
	biteship usecases.BiteshipUsecase
	kalog    usecases.KalogUsecase
}

func NewTrackingController(biteship usecases.BiteshipUsecase, kalog usecases.KalogUsecase) TrackingController {
	return TrackingController{biteship: biteship, kalog: kalog}
}

func (ctl TrackingController) RefreshTracking(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid ID",
			Status: fiber.StatusUnprocessableEntity, Detail: "ID pengiriman tidak valid.", Code: "VALIDATION_FAILED",
		})
	}
	isKalog, err := ctl.kalog.IsKalogShipment(c.UserContext(), id)
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	if isKalog {
		res, err := ctl.kalog.RefreshTrackingByShipment(c.UserContext(), id)
		if err != nil {
			return handleCourierDomainError(c, err)
		}
		return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.BiteshipTrackingResponse]{Data: res})
	}
	res, err := ctl.biteship.RefreshTrackingByShipment(c.UserContext(), id)
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.BiteshipTrackingResponse]{Data: res})
}
