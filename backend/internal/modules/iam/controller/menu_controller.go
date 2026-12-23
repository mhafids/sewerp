package controller

import (
	"github.com/gofiber/fiber/v2"
	"github.com/hikuga/sewerp/backend/internal/modules/iam/entities"
	"github.com/hikuga/sewerp/backend/internal/modules/iam/model"
	"github.com/hikuga/sewerp/backend/internal/modules/iam/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type MenuController struct {
	usecase   usecases.MenuUsecase
	connector model.Connector
	validator sharedmodel.StrictValidator
}

func NewMenuController(usecase usecases.MenuUsecase, connector model.Connector, validator sharedmodel.StrictValidator) MenuController {
	return MenuController{usecase: usecase, connector: connector, validator: validator}
}

func (ctl MenuController) ListSections(c *fiber.Ctx) error {
	sections, err := ctl.usecase.Sections(c.UserContext())
	if err != nil {
		return handleDomainError(c, err)
	}
	items := make([]model.MenuSectionResponse, 0, len(sections))
	for _, s := range sections {
		items = append(items, ctl.connector.ToMenuSectionResponse(s))
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[[]model.MenuSectionResponse]{Data: items})
}

func (ctl MenuController) CreateSection(c *fiber.Ctx) error {
	var req model.MenuSectionRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	section, err := ctl.usecase.CreateSection(c.UserContext(), req.Key, req.Title, req.SortOrder, req.IsActive != nil && *req.IsActive)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(sharedmodel.APIResponse[model.MenuSectionResponse]{Data: ctl.connector.ToMenuSectionResponse(section)})
}

func (ctl MenuController) UpdateSection(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return handleDomainError(c, sharedentities.ErrValidation)
	}
	var req model.MenuSectionRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	section, err := ctl.usecase.UpdateSection(c.UserContext(), id, req.Key, req.Title, req.SortOrder, req.IsActive != nil && *req.IsActive)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.MenuSectionResponse]{Data: ctl.connector.ToMenuSectionResponse(section)})
}

func (ctl MenuController) DeleteSection(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return handleDomainError(c, sharedentities.ErrValidation)
	}
	if err := ctl.usecase.DeleteSection(c.UserContext(), id); err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[map[string]string]{Data: map[string]string{"id": id.String()}})
}

func (ctl MenuController) List(c *fiber.Ctx) error {
	menus, codes, err := ctl.usecase.Menus(c.UserContext())
	if err != nil {
		return handleDomainError(c, err)
	}
	items := make([]model.MenuResponse, 0, len(menus))
	for _, m := range menus {
		items = append(items, ctl.connector.ToMenuResponse(m, codes))
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[[]model.MenuResponse]{Data: items})
}

func (ctl MenuController) Create(c *fiber.Ctx) error {
	var req model.MenuRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	in, err := ctl.toMenuEntity(req)
	if err != nil {
		return handleDomainError(c, err)
	}
	menu, err := ctl.usecase.CreateMenu(c.UserContext(), in)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(sharedmodel.APIResponse[model.MenuResponse]{Data: ctl.connector.ToMenuResponse(menu, nil)})
}

func (ctl MenuController) Update(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return handleDomainError(c, sharedentities.ErrValidation)
	}
	var req model.MenuRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	in, err := ctl.toMenuEntity(req)
	if err != nil {
		return handleDomainError(c, err)
	}
	in.ID = id
	menu, err := ctl.usecase.UpdateMenu(c.UserContext(), in)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.MenuResponse]{Data: ctl.connector.ToMenuResponse(menu, nil)})
}

func (ctl MenuController) Delete(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return handleDomainError(c, sharedentities.ErrValidation)
	}
	if err := ctl.usecase.DeleteMenu(c.UserContext(), id); err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[map[string]string]{Data: map[string]string{"id": id.String()}})
}

func (ctl MenuController) ListActions(c *fiber.Ctx) error {
	menuID, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return handleDomainError(c, sharedentities.ErrValidation)
	}
	actions, err := ctl.usecase.Actions(c.UserContext(), menuID)
	if err != nil {
		return handleDomainError(c, err)
	}
	codes, err := ctl.usecase.PermissionCodes(c.UserContext())
	if err != nil {
		return handleDomainError(c, err)
	}
	items := make([]model.MenuActionResponse, 0, len(actions))
	for _, a := range actions {
		items = append(items, model.MenuActionResponse{ID: a.ID.String(), Key: a.Key, Label: a.Label, SortOrder: a.SortOrder, Permission: codes[a.PermissionID]})
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[[]model.MenuActionResponse]{Data: items})
}

func (ctl MenuController) CreateAction(c *fiber.Ctx) error {
	menuID, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return handleDomainError(c, sharedentities.ErrValidation)
	}
	var req model.MenuActionRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	permissionID, err := sharedentities.ParseUUIDv7(req.PermissionID)
	if err != nil {
		return handleDomainError(c, sharedentities.ErrValidation)
	}
	action, err := ctl.usecase.CreateAction(c.UserContext(), menuID, req.Key, req.Label, req.SortOrder, permissionID)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(sharedmodel.APIResponse[model.MenuActionResponse]{Data: model.MenuActionResponse{ID: action.ID.String(), Key: action.Key, Label: action.Label, SortOrder: action.SortOrder}})
}

func (ctl MenuController) UpdateAction(c *fiber.Ctx) error {
	menuID, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return handleDomainError(c, sharedentities.ErrValidation)
	}
	actionID, err := sharedentities.ParseUUIDv7(c.Params("action_id"))
	if err != nil {
		return handleDomainError(c, sharedentities.ErrValidation)
	}
	var req model.MenuActionRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	permissionID, err := sharedentities.ParseUUIDv7(req.PermissionID)
	if err != nil {
		return handleDomainError(c, sharedentities.ErrValidation)
	}
	action, err := ctl.usecase.UpdateAction(c.UserContext(), menuID, actionID, req.Key, req.Label, req.SortOrder, permissionID)
	if err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.MenuActionResponse]{Data: model.MenuActionResponse{ID: action.ID.String(), Key: action.Key, Label: action.Label, SortOrder: action.SortOrder}})
}

func (ctl MenuController) DeleteAction(c *fiber.Ctx) error {
	menuID, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return handleDomainError(c, sharedentities.ErrValidation)
	}
	actionID, err := sharedentities.ParseUUIDv7(c.Params("action_id"))
	if err != nil {
		return handleDomainError(c, sharedentities.ErrValidation)
	}
	if err := ctl.usecase.DeleteAction(c.UserContext(), menuID, actionID); err != nil {
		return handleDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[map[string]string]{Data: map[string]string{"id": actionID.String()}})
}

func (ctl MenuController) toMenuEntity(req model.MenuRequest) (entities.Menu, error) {
	sectionID, err := sharedentities.ParseUUIDv7(req.SectionID)
	if err != nil {
		return entities.Menu{}, sharedentities.ErrValidation
	}
	permissionID, err := optionalUUIDv7(deref(req.PermissionID))
	if err != nil {
		return entities.Menu{}, err
	}
	return entities.Menu{
		SectionID: sectionID, Key: req.Key, Label: req.Label, MobileLabel: req.MobileLabel,
		Href: req.Href, Icon: req.Icon, SortOrder: req.SortOrder,
		IsActive: req.IsActive != nil && *req.IsActive, PermissionID: permissionID,
	}, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
