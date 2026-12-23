package controller

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/hikuga/sewerp/backend/internal/infrastructure/http/middleware"
	"github.com/hikuga/sewerp/backend/internal/modules/calendar/model"
	"github.com/hikuga/sewerp/backend/internal/modules/calendar/usecases"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type CalendarController struct {
	uc        usecases.CalendarUsecase
	validator sharedmodel.StrictValidator
}

func NewCalendarController(uc usecases.CalendarUsecase, validator sharedmodel.StrictValidator) CalendarController {
	return CalendarController{uc: uc, validator: validator}
}

func (ctl CalendarController) Holidays(c *fiber.Ctx) error {
	var q struct {
		Year int `query:"year" validate:"omitempty,min=2020,max=2100"`
	}
	if err := c.QueryParser(&q); err != nil {
		return badQuery(c)
	}
	if prob, bad := ctl.validator.ValidateStruct(&q); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	items, err := ctl.uc.ListHolidays(c.UserContext(), q.Year)
	if err != nil {
		return handleCalendarError(c, err)
	}
	resp := make([]model.HolidayResponse, 0, len(items))
	for _, h := range items {
		resp = append(resp, model.ToHolidayResponse(h))
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[[]model.HolidayResponse]{Data: resp})
}

func (ctl CalendarController) SyncHolidays(c *fiber.Ctx) error {
	var req model.SyncHolidaysRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	if prob, bad := ctl.validator.ValidateStruct(&req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	log, err := ctl.uc.SyncHolidays(c.UserContext(), req.Year)
	if err != nil {
		return handleCalendarError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.SyncLogResponse]{Data: model.ToSyncLogResponse(log)})
}

func (ctl CalendarController) GetWeekendDays(c *fiber.Ctx) error {
	days, err := ctl.uc.GetWeekendDays(c.UserContext())
	if err != nil {
		return handleCalendarError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.WeekendDaysResponse]{
		Data: model.WeekendDaysResponse{WeekendDays: model.WeekendDaysFromBool(days)},
	})
}

func (ctl CalendarController) SetWeekendDays(c *fiber.Ctx) error {
	var req model.SetWeekendDaysRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	if prob, bad := ctl.validator.ValidateStruct(&req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	var days [7]bool
	for _, d := range req.WeekendDays {
		days[d] = true
	}
	if err := ctl.uc.SetWeekendDays(c.UserContext(), days, actorID(c)); err != nil {
		return handleCalendarError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.WeekendDaysResponse]{
		Data: model.WeekendDaysResponse{WeekendDays: model.WeekendDaysFromBool(days)},
	})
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

func badQuery(c *fiber.Ctx) error {
	return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
		Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Query",
		Status: fiber.StatusUnprocessableEntity, Detail: "Parameter query tidak valid.", Code: "INVALID_QUERY",
	})
}

func handleCalendarError(c *fiber.Ctx, err error) error {
	return sharedmodel.HandleDomainError(c, err, sharedmodel.DomainProblemConfig{})
}
