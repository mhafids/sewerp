package controller

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/hikuga/sewerp/backend/internal/modules/couriers/model"
	"github.com/hikuga/sewerp/backend/internal/modules/couriers/usecases"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

// ShippingController exposes the merged Cek Ongkir and standalone Cek Resi
// endpoints used by the internal fulfillment tools.
type ShippingController struct {
	usecase   usecases.ShippingUsecase
	validator sharedmodel.StrictValidator
}

func NewShippingController(usecase usecases.ShippingUsecase, validator sharedmodel.StrictValidator) ShippingController {
	return ShippingController{usecase: usecase, validator: validator}
}

func (ctl ShippingController) GetRates(c *fiber.Ctx) error {
	var req model.ShippingRateRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	if prob, bad := ctl.validator.ValidateStruct(&req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	res, err := ctl.usecase.GetRates(c.UserContext(), req, biteshipActorID(c))
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.ShippingRatesResponse]{Data: res})
}

func (ctl ShippingController) Track(c *fiber.Ctx) error {
	var req model.ShippingTrackingRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	if prob, bad := ctl.validator.ValidateStruct(&req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	res, err := ctl.usecase.Track(c.UserContext(), req)
	if err != nil {
		if errors.Is(err, usecases.ErrTrackingCourierNotDetected) {
			return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
				Type:   "https://sewerp.app/errors/validation_failed",
				Title:  "Kurir Belum Terdeteksi",
				Status: fiber.StatusUnprocessableEntity,
				Detail: "Kurir belum terdeteksi, pilih kurir dulu",
				Code:   "VALIDATION_FAILED",
			})
		}
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.BiteshipTrackingResponse]{Data: res})
}
