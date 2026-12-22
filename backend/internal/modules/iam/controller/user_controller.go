package controller

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/hikuga/sewerp/backend/internal/modules/iam/entities"
	"github.com/hikuga/sewerp/backend/internal/modules/iam/model"
	"github.com/hikuga/sewerp/backend/internal/modules/iam/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type UserController struct {
	usecase   usecases.UserUsecase
	connector model.Connector
	validator sharedmodel.StrictValidator
}

var allowedUserListQueries = map[string]struct{}{
	"page": {}, "per_page": {}, "search": {}, "status": {},
}

func NewUserController(usecase usecases.UserUsecase, connector model.Connector, validator sharedmodel.StrictValidator) UserController {
	return UserController{usecase: usecase, connector: connector, validator: validator}
}

func (ctl UserController) List(c *fiber.Ctx) error {
	if prob, bad := sharedmodel.ValidateAllowedQueryParams(c, allowedUserListQueries); bad {
		return sharedmodel.SendProblem(c, prob)
	}

	var q model.UserListQuery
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

	users, meta, err := ctl.usecase.List(c.UserContext(), entities.UserListFilter{
		Status: q.Status, Search: q.Search, Page: q.Page, PerPage: q.PerPage,
	})
	if err != nil {
		return handleDomainError(c, err)
	}

	items := make([]model.UserResponse, 0, len(users))
	for _, user := range users {
		items = append(items, ctl.connector.ToUserResponse(user))
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.PaginatedResponse[model.UserResponse]{Data: items, Meta: meta})
}

func (ctl UserController) Approve(c *fiber.Ctx) error {
	actorID, userID, err := ids(c)
	if err != nil {
		return handleDomainError(c, err)
	}
	var req model.ApproveUserRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	roleIDs, err := parseUUIDv7List(req.RoleIDs)
	if err != nil {
		return handleDomainError(c, err)
	}
	user, err := ctl.usecase.Approve(c.UserContext(), actorID, userID, roleIDs)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.UserResponse]{Data: ctl.connector.ToUserResponse(user)})
}

func (ctl UserController) Reject(c *fiber.Ctx) error {
	actorID, userID, err := ids(c)
	if err != nil {
		return handleDomainError(c, err)
	}
	var req model.RejectUserRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	user, err := ctl.usecase.Reject(c.UserContext(), actorID, userID, req.Reason)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.UserResponse]{Data: ctl.connector.ToUserResponse(user)})
}

func (ctl UserController) AssignRoles(c *fiber.Ctx) error {
	actorID, userID, err := ids(c)
	if err != nil {
		return handleDomainError(c, err)
	}
	var req model.AssignRolesRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	roleIDs, err := parseUUIDv7List(req.RoleIDs)
	if err != nil {
		return handleDomainError(c, err)
	}
	user, err := ctl.usecase.AssignRoles(c.UserContext(), actorID, userID, roleIDs)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.UserResponse]{Data: ctl.connector.ToUserResponse(user)})
}

func (ctl UserController) UpdateStatus(c *fiber.Ctx) error {
	actorID, userID, err := ids(c)
	if err != nil {
		return handleDomainError(c, err)
	}
	var req model.UpdateUserStatusRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	user, err := ctl.usecase.UpdateStatus(c.UserContext(), actorID, userID, entities.UserStatus(req.Status))
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.UserResponse]{Data: ctl.connector.ToUserResponse(user)})
}

func ids(c *fiber.Ctx) (actorID, userID uuid.UUID, err error) {
	actorID, err = currentUserID(c)
	if err != nil {
		return uuid.Nil, uuid.Nil, sharedentities.ErrUnauthorized
	}
	userID, err = sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return uuid.Nil, uuid.Nil, sharedentities.ErrValidation
	}
	return actorID, userID, nil
}
