package usecases

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/hikuga/sewerp/backend/internal/modules/iam/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

type RoleUsecase struct {
	roles entities.RoleRepository
}

func NewRoleUsecase(roles entities.RoleRepository) RoleUsecase {
	return RoleUsecase{roles: roles}
}

func (u RoleUsecase) List(ctx context.Context) ([]entities.Role, map[uuid.UUID][]entities.Permission, error) {
	roles, err := u.roles.List(ctx)
	if err != nil {
		return nil, nil, err
	}
	perms := make(map[uuid.UUID][]entities.Permission, len(roles))
	for _, role := range roles {
		rolePerms, err := u.roles.FindPermissions(ctx, role.ID)
		if err != nil {
			return nil, nil, err
		}
		perms[role.ID] = rolePerms
	}
	return roles, perms, nil
}

func (u RoleUsecase) Create(ctx context.Context, slug, name, description string) (entities.Role, error) {
	slug = strings.ToLower(strings.TrimSpace(slug))
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		return entities.Role{}, err
	}
	now := time.Now().UTC()
	return u.roles.Create(ctx, entities.Role{ID: id, Slug: slug, Name: name, Description: description, CreatedAt: now, UpdatedAt: now})
}

func (u RoleUsecase) Update(ctx context.Context, id uuid.UUID, name, description string) (entities.Role, error) {
	role, err := u.roles.FindByID(ctx, id)
	if err != nil {
		return entities.Role{}, err
	}
	role.Name = name
	role.Description = description
	role.UpdatedAt = time.Now().UTC()
	return u.roles.Update(ctx, role)
}

func (u RoleUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	role, err := u.roles.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if role.IsOwner || role.IsSystem {
		return sharedentities.ErrConflict
	}
	return u.roles.Delete(ctx, id)
}

func (u RoleUsecase) SetPermissions(ctx context.Context, id uuid.UUID, permissionIDs []uuid.UUID) error {
	if _, err := u.roles.FindByID(ctx, id); err != nil {
		return err
	}
	for _, pid := range permissionIDs {
		if _, err := u.roles.FindPermissionByID(ctx, pid); err != nil {
			return err
		}
	}
	return u.roles.ReplacePermissions(ctx, id, permissionIDs)
}

func (u RoleUsecase) Permissions(ctx context.Context) ([]entities.Permission, error) {
	return u.roles.ListPermissions(ctx)
}
