package usecases

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/hikuga/sewerp/backend/internal/modules/iam/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

type MenuUsecase struct {
	menus entities.MenuRepository
	roles entities.RoleRepository
	auth  AuthUsecase
}

func NewMenuUsecase(menus entities.MenuRepository, roles entities.RoleRepository, auth AuthUsecase) MenuUsecase {
	return MenuUsecase{menus: menus, roles: roles, auth: auth}
}

func (u MenuUsecase) Sections(ctx context.Context) ([]entities.MenuSection, error) {
	return u.menus.ListSections(ctx)
}

func (u MenuUsecase) CreateSection(ctx context.Context, key, title string, sortOrder int, active bool) (entities.MenuSection, error) {
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		return entities.MenuSection{}, err
	}
	now := time.Now().UTC()
	return u.menus.CreateSection(ctx, entities.MenuSection{ID: id, Key: key, Title: title, SortOrder: sortOrder, IsActive: active, CreatedAt: now, UpdatedAt: now})
}

func (u MenuUsecase) UpdateSection(ctx context.Context, id uuid.UUID, key, title string, sortOrder int, active bool) (entities.MenuSection, error) {
	s, err := u.menus.FindSection(ctx, id)
	if err != nil {
		return entities.MenuSection{}, err
	}
	s.Key, s.Title, s.SortOrder, s.IsActive, s.UpdatedAt = key, title, sortOrder, active, time.Now().UTC()
	return u.menus.UpdateSection(ctx, s)
}

func (u MenuUsecase) DeleteSection(ctx context.Context, id uuid.UUID) error {
	return u.menus.DeleteSection(ctx, id)
}

func (u MenuUsecase) Menus(ctx context.Context) ([]entities.Menu, map[uuid.UUID]string, error) {
	menus, err := u.menus.ListMenus(ctx)
	if err != nil {
		return nil, nil, err
	}
	perms, err := u.roles.ListPermissions(ctx)
	if err != nil {
		return nil, nil, err
	}
	codes := make(map[uuid.UUID]string, len(perms))
	for _, p := range perms {
		codes[p.ID] = p.Code
	}
	for i := range menus {
		actions, err := u.menus.ListActions(ctx, menus[i].ID)
		if err != nil {
			return nil, nil, err
		}
		menus[i].Actions = actions
	}
	return menus, codes, nil
}

func (u MenuUsecase) CreateMenu(ctx context.Context, in entities.Menu) (entities.Menu, error) {
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		return entities.Menu{}, err
	}
	in.ID = id
	now := time.Now().UTC()
	in.CreatedAt, in.UpdatedAt = now, now
	return u.menus.CreateMenu(ctx, in)
}

func (u MenuUsecase) UpdateMenu(ctx context.Context, in entities.Menu) (entities.Menu, error) {
	existing, err := u.menus.FindMenu(ctx, in.ID)
	if err != nil {
		return entities.Menu{}, err
	}
	in.CreatedAt = existing.CreatedAt
	in.UpdatedAt = time.Now().UTC()
	return u.menus.UpdateMenu(ctx, in)
}

func (u MenuUsecase) DeleteMenu(ctx context.Context, id uuid.UUID) error {
	return u.menus.DeleteMenu(ctx, id)
}

func (u MenuUsecase) Actions(ctx context.Context, menuID uuid.UUID) ([]entities.MenuAction, error) {
	return u.menus.ListActions(ctx, menuID)
}

func (u MenuUsecase) PermissionCodes(ctx context.Context) (map[uuid.UUID]string, error) {
	perms, err := u.roles.ListPermissions(ctx)
	if err != nil {
		return nil, err
	}
	codes := make(map[uuid.UUID]string, len(perms))
	for _, p := range perms {
		codes[p.ID] = p.Code
	}
	return codes, nil
}

func (u MenuUsecase) CreateAction(ctx context.Context, menuID uuid.UUID, key, label string, sortOrder int, permissionID uuid.UUID) (entities.MenuAction, error) {
	if _, err := u.menus.FindMenu(ctx, menuID); err != nil {
		return entities.MenuAction{}, err
	}
	if _, err := u.roles.FindPermissionByID(ctx, permissionID); err != nil {
		return entities.MenuAction{}, err
	}
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		return entities.MenuAction{}, err
	}
	return u.menus.CreateAction(ctx, entities.MenuAction{ID: id, MenuID: menuID, Key: key, Label: label, SortOrder: sortOrder, PermissionID: permissionID, CreatedAt: time.Now().UTC()})
}

func (u MenuUsecase) UpdateAction(ctx context.Context, menuID, actionID uuid.UUID, key, label string, sortOrder int, permissionID uuid.UUID) (entities.MenuAction, error) {
	a, err := u.menus.FindAction(ctx, actionID)
	if err != nil {
		return entities.MenuAction{}, err
	}
	if a.MenuID != menuID {
		return entities.MenuAction{}, sharedentities.ErrNotFound
	}
	a.Key, a.Label, a.SortOrder, a.PermissionID = key, label, sortOrder, permissionID
	return u.menus.UpdateAction(ctx, a)
}

func (u MenuUsecase) DeleteAction(ctx context.Context, menuID, actionID uuid.UUID) error {
	a, err := u.menus.FindAction(ctx, actionID)
	if err != nil {
		return err
	}
	if a.MenuID != menuID {
		return sharedentities.ErrNotFound
	}
	return u.menus.DeleteAction(ctx, actionID)
}

// Navigation builds the permission-filtered sidebar for a user. Owners see
// every menu and action; other users see only what their roles grant.
func (u MenuUsecase) Navigation(ctx context.Context, userID uuid.UUID) (entities.Navigation, error) {
	user, err := u.auth.Me(ctx, userID)
	if err != nil {
		return entities.Navigation{}, err
	}
	sections, err := u.menus.ListSections(ctx)
	if err != nil {
		return entities.Navigation{}, err
	}
	menus, codes, err := u.Menus(ctx)
	if err != nil {
		return entities.Navigation{}, err
	}

	bySection := make(map[uuid.UUID][]entities.NavigationItem)
	for _, menu := range menus {
		if !menu.IsActive {
			continue
		}
		if menu.PermissionID != nil && !user.HasPermission(codes[*menu.PermissionID]) {
			continue
		}
		item := entities.NavigationItem{
			ID: menu.Key, Label: menu.Label, MobileLabel: menu.MobileLabel,
			Href: menu.Href, Icon: menu.Icon, End: menu.Href == "/",
		}
		for _, action := range menu.Actions {
			code := codes[action.PermissionID]
			if code == "" || !user.HasPermission(code) {
				continue
			}
			item.Actions = append(item.Actions, entities.NavigationAction{Key: action.Key, Label: action.Label, Permission: code})
		}
		bySection[menu.SectionID] = append(bySection[menu.SectionID], item)
	}

	out := entities.Navigation{BrandTitle: "SewERP", MobileBrandTitle: "SewERP Mobile"}
	for _, section := range sections {
		if !section.IsActive {
			continue
		}
		items := bySection[section.ID]
		if len(items) == 0 {
			continue
		}
		out.Sections = append(out.Sections, entities.NavigationSection{ID: section.Key, Title: section.Title, Items: items})
	}
	return out, nil
}
