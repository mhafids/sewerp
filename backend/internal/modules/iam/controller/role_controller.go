package controller

import (
	"github.com/gofiber/fiber/v2"
	"github.com/hikuga/sewerp/backend/internal/modules/iam/model"
	"github.com/hikuga/sewerp/backend/internal/modules/iam/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type RoleController struct {
	usecase   usecases.RoleUsecase
	connector model.Connector
	validator sharedmodel.StrictValidator
}

func NewRoleController(usecase usecases.RoleUsecase, connector model.Connector, validator sharedmodel.StrictValidator) RoleController {
	return RoleController{usecase: usecase, connector: connector, validator: validator}
}

func (ctl RoleController) List(c *fiber.Ctx) error {
	roles, perms, err := ctl.usecase.List(c.UserContext())
	if err != nil {
		return handleDomainError(c, err)
	}
	items := make([]model.RoleResponse, 0, len(roles))
	for _, role := range roles {
		items = append(items, ctl.connector.ToRoleResponse(role, perms[role.ID]))
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[[]model.RoleResponse]{Data: items})
}

func (ctl RoleController) Create(c *fiber.Ctx) error {
	var req model.RoleRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	role, err := ctl.usecase.Create(c.UserContext(), req.Slug, req.Name, req.Description)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(sharedmodel.APIResponse[model.RoleResponse]{Data: ctl.connector.ToRoleResponse(role, nil)})
}

func (ctl RoleController) Update(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return handleDomainError(c, sharedentities.ErrValidation)
	}
	var req model.RoleRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	role, err := ctl.usecase.Update(c.UserContext(), id, req.Name, req.Description)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.RoleResponse]{Data: ctl.connector.ToRoleResponse(role, nil)})
}

func (ctl RoleController) Delete(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return handleDomainError(c, sharedentities.ErrValidation)
	}
	if err := ctl.usecase.Delete(c.UserContext(), id); err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[map[string]string]{Data: map[string]string{"id": id.String()}})
}

func (ctl RoleController) SetPermissions(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return handleDomainError(c, sharedentities.ErrValidation)
	}
	var req model.SetRolePermissionsRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	permissionIDs, err := parseUUIDv7List(req.PermissionIDs)
	if err != nil {
		return handleDomainError(c, err)
	}
	if err := ctl.usecase.SetPermissions(c.UserContext(), id, permissionIDs); err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[map[string]string]{Data: map[string]string{"id": id.String()}})
}

func (ctl RoleController) Permissions(c *fiber.Ctx) error {
	perms, err := ctl.usecase.Permissions(c.UserContext())
	if err != nil {
		return handleDomainError(c, err)
	}
	items := make([]model.PermissionResponse, 0, len(perms))
	for _, p := range perms {
		items = append(items, ctl.connector.ToPermissionResponse(p))
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[[]model.PermissionResponse]{Data: items})
}
