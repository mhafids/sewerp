package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/modules/iam/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

type RoleRepository struct {
	db *bun.DB
}

func NewRoleRepository(db *bun.DB) RoleRepository {
	return RoleRepository{db: db}
}

func (r RoleRepository) List(ctx context.Context) ([]entities.Role, error) {
	var rows []roleBunModel
	if err := r.db.NewSelect().Model(&rows).OrderExpr("r.is_owner DESC, r.name ASC").Scan(ctx); err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}
	out := make([]entities.Role, 0, len(rows))
	for _, row := range rows {
		out = append(out, toRole(row))
	}
	return out, nil
}

func (r RoleRepository) FindByID(ctx context.Context, id uuid.UUID) (entities.Role, error) {
	var row roleBunModel
	if err := r.db.NewSelect().Model(&row).Where("id = ?", id).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.Role{}, sharedentities.ErrNotFound
		}
		return entities.Role{}, fmt.Errorf("find role: %w", err)
	}
	return toRole(row), nil
}

func (r RoleRepository) FindBySlug(ctx context.Context, slug string) (entities.Role, error) {
	var row roleBunModel
	if err := r.db.NewSelect().Model(&row).Where("slug = ?", slug).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.Role{}, sharedentities.ErrNotFound
		}
		return entities.Role{}, fmt.Errorf("find role by slug: %w", err)
	}
	return toRole(row), nil
}

func (r RoleRepository) FindOwner(ctx context.Context) (entities.Role, error) {
	var row roleBunModel
	if err := r.db.NewSelect().Model(&row).Where("is_owner = true").Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.Role{}, sharedentities.ErrNotFound
		}
		return entities.Role{}, fmt.Errorf("find owner role: %w", err)
	}
	return toRole(row), nil
}

func (r RoleRepository) Create(ctx context.Context, role entities.Role) (entities.Role, error) {
	row := toRoleModel(role)
	if _, err := r.db.NewInsert().Model(&row).Exec(ctx); err != nil {
		return entities.Role{}, fmt.Errorf("insert role: %w", err)
	}
	return toRole(row), nil
}

func (r RoleRepository) Update(ctx context.Context, role entities.Role) (entities.Role, error) {
	row := toRoleModel(role)
	res, err := r.db.NewUpdate().Model(&row).
		Column("name", "description", "updated_at").
		Where("id = ?", role.ID).
		Exec(ctx)
	if err != nil {
		return entities.Role{}, fmt.Errorf("update role: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return entities.Role{}, sharedentities.ErrNotFound
	}
	return toRole(row), nil
}

func (r RoleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	var role roleBunModel
	if err := r.db.NewSelect().Model(&role).Where("id = ?", id).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sharedentities.ErrNotFound
		}
		return fmt.Errorf("load role: %w", err)
	}
	if role.IsSystem {
		return fmt.Errorf("%w: role sistem tidak dapat dihapus", sharedentities.ErrConflict)
	}
	res, err := r.db.NewDelete().Model((*roleBunModel)(nil)).Where("id = ?", id).Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete role: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return sharedentities.ErrNotFound
	}
	return nil
}

func (r RoleRepository) FindPermissions(ctx context.Context, roleID uuid.UUID) ([]entities.Permission, error) {
	var rows []permissionBunModel
	if err := r.db.NewSelect().Model(&rows).
		Join("JOIN iam.role_permissions rp ON rp.permission_id = p.id").
		Where("rp.role_id = ?", roleID).
		OrderExpr("p.code ASC").
		Scan(ctx); err != nil {
		return nil, fmt.Errorf("find role permissions: %w", err)
	}
	out := make([]entities.Permission, 0, len(rows))
	for _, row := range rows {
		out = append(out, toPermission(row))
	}
	return out, nil
}

func (r RoleRepository) ReplacePermissions(ctx context.Context, roleID uuid.UUID, permissionIDs []uuid.UUID) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewDelete().Model((*rolePermissionBunModel)(nil)).Where("role_id = ?", roleID).Exec(ctx); err != nil {
			return fmt.Errorf("clear role permissions: %w", err)
		}
		if len(permissionIDs) == 0 {
			return nil
		}
		rows := make([]rolePermissionBunModel, 0, len(permissionIDs))
		for _, id := range permissionIDs {
			rows = append(rows, rolePermissionBunModel{RoleID: roleID, PermissionID: id})
		}
		if _, err := tx.NewInsert().Model(&rows).Exec(ctx); err != nil {
			return fmt.Errorf("insert role permissions: %w", err)
		}
		return nil
	})
}

func (r RoleRepository) ListPermissions(ctx context.Context) ([]entities.Permission, error) {
	var rows []permissionBunModel
	if err := r.db.NewSelect().Model(&rows).OrderExpr("p.kind ASC, p.code ASC").Scan(ctx); err != nil {
		return nil, fmt.Errorf("list permissions: %w", err)
	}
	out := make([]entities.Permission, 0, len(rows))
	for _, row := range rows {
		out = append(out, toPermission(row))
	}
	return out, nil
}

func (r RoleRepository) FindPermissionByID(ctx context.Context, id uuid.UUID) (entities.Permission, error) {
	var row permissionBunModel
	if err := r.db.NewSelect().Model(&row).Where("id = ?", id).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.Permission{}, sharedentities.ErrNotFound
		}
		return entities.Permission{}, fmt.Errorf("find permission: %w", err)
	}
	return toPermission(row), nil
}

func (r RoleRepository) CreatePermission(ctx context.Context, p entities.Permission) (entities.Permission, error) {
	row := toPermissionModel(p)
	if _, err := r.db.NewInsert().Model(&row).Exec(ctx); err != nil {
		return entities.Permission{}, fmt.Errorf("insert permission: %w", err)
	}
	return toPermission(row), nil
}

func toRole(row roleBunModel) entities.Role {
	return entities.Role{
		ID:          row.ID,
		Slug:        row.Slug,
		Name:        row.Name,
		Description: row.Description,
		IsOwner:     row.IsOwner,
		IsSystem:    row.IsSystem,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}

func toRoleModel(role entities.Role) roleBunModel {
	return roleBunModel{
		ID:          role.ID,
		Slug:        role.Slug,
		Name:        role.Name,
		Description: role.Description,
		IsOwner:     role.IsOwner,
		IsSystem:    role.IsSystem,
		CreatedAt:   role.CreatedAt,
		UpdatedAt:   role.UpdatedAt,
	}
}

func toPermission(row permissionBunModel) entities.Permission {
	return entities.Permission{
		ID:          row.ID,
		Code:        row.Code,
		Name:        row.Name,
		Description: row.Description,
		Kind:        row.Kind,
		CreatedAt:   row.CreatedAt,
	}
}

func toPermissionModel(p entities.Permission) permissionBunModel {
	return permissionBunModel{
		ID:          p.ID,
		Code:        p.Code,
		Name:        p.Name,
		Description: p.Description,
		Kind:        p.Kind,
		CreatedAt:   p.CreatedAt,
	}
}

var _ = time.Now
