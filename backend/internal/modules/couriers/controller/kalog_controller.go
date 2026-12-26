package controller

import (
	"github.com/gofiber/fiber/v2"

	"github.com/hikuga/sewerp/backend/internal/modules/couriers/model"
	"github.com/hikuga/sewerp/backend/internal/modules/couriers/usecases"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type KalogController struct {
	usecase   usecases.KalogUsecase
	validator sharedmodel.StrictValidator
}

func NewKalogController(usecase usecases.KalogUsecase, validator sharedmodel.StrictValidator) KalogController {
	return KalogController{usecase: usecase, validator: validator}
}

func (ctl KalogController) Options(c *fiber.Ctx) error {
	res, err := ctl.usecase.Options(c.UserContext())
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.KalogOptionsResponse]{Data: res})
}

func (ctl KalogController) GetRates(c *fiber.Ctx) error {
	var req model.KalogRateRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	if prob, bad := ctl.validator.ValidateStruct(&req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	res, err := ctl.usecase.GetRate(c.UserContext(), req)
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.KalogRateResponse]{Data: res})
}
