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

type menuSectionBunModel struct {
	bun.BaseModel `bun:"table:iam.menu_sections,alias:ms"`

	ID        uuid.UUID `bun:"id,pk,type:uuid"`
	Key       string    `bun:"key,notnull"`
	Title     string    `bun:"title,nullzero"`
	SortOrder int       `bun:"sort_order,notnull"`
	IsActive  bool      `bun:"is_active,notnull"`
	CreatedAt time.Time `bun:"created_at,notnull"`
	UpdatedAt time.Time `bun:"updated_at,notnull"`
}

type menuBunModel struct {
	bun.BaseModel `bun:"table:iam.menus,alias:m"`

	ID           uuid.UUID  `bun:"id,pk,type:uuid"`
	SectionID    uuid.UUID  `bun:"section_id,notnull,type:uuid"`
	Key          string     `bun:"key,notnull"`
	Label        string     `bun:"label,notnull"`
	MobileLabel  string     `bun:"mobile_label,nullzero"`
	Href         string     `bun:"href,notnull"`
	Icon         string     `bun:"icon,nullzero"`
	SortOrder    int        `bun:"sort_order,notnull"`
	IsActive     bool       `bun:"is_active,notnull"`
	PermissionID *uuid.UUID `bun:"permission_id,type:uuid"`
	CreatedAt    time.Time  `bun:"created_at,notnull"`
	UpdatedAt    time.Time  `bun:"updated_at,notnull"`
}

type menuActionBunModel struct {
	bun.BaseModel `bun:"table:iam.menu_actions,alias:ma"`

	ID           uuid.UUID `bun:"id,pk,type:uuid"`
	MenuID       uuid.UUID `bun:"menu_id,notnull,type:uuid"`
	Key          string    `bun:"key,notnull"`
	Label        string    `bun:"label,notnull"`
	SortOrder    int       `bun:"sort_order,notnull"`
	PermissionID uuid.UUID `bun:"permission_id,notnull,type:uuid"`
	CreatedAt    time.Time `bun:"created_at,notnull"`
}

type MenuRepository struct {
	db *bun.DB
}

func NewMenuRepository(db *bun.DB) MenuRepository {
	return MenuRepository{db: db}
}

// Sections -------------------------------------------------------------------

func (r MenuRepository) ListSections(ctx context.Context) ([]entities.MenuSection, error) {
	var rows []menuSectionBunModel
	if err := r.db.NewSelect().Model(&rows).OrderExpr("ms.sort_order ASC, ms.key ASC").Scan(ctx); err != nil {
		return nil, fmt.Errorf("list menu sections: %w", err)
	}
	out := make([]entities.MenuSection, 0, len(rows))
	for _, row := range rows {
		out = append(out, toMenuSection(row))
	}
	return out, nil
}

func (r MenuRepository) FindSection(ctx context.Context, id uuid.UUID) (entities.MenuSection, error) {
	var row menuSectionBunModel
	if err := r.db.NewSelect().Model(&row).Where("id = ?", id).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.MenuSection{}, sharedentities.ErrNotFound
		}
		return entities.MenuSection{}, fmt.Errorf("find menu section: %w", err)
	}
	return toMenuSection(row), nil
}

func (r MenuRepository) CreateSection(ctx context.Context, s entities.MenuSection) (entities.MenuSection, error) {
	row := toMenuSectionModel(s)
	if _, err := r.db.NewInsert().Model(&row).Exec(ctx); err != nil {
		return entities.MenuSection{}, fmt.Errorf("insert menu section: %w", err)
	}
	return toMenuSection(row), nil
}

func (r MenuRepository) UpdateSection(ctx context.Context, s entities.MenuSection) (entities.MenuSection, error) {
	row := toMenuSectionModel(s)
	res, err := r.db.NewUpdate().Model(&row).
		Column("key", "title", "sort_order", "is_active", "updated_at").
		Where("id = ?", s.ID).
		Exec(ctx)
	if err != nil {
		return entities.MenuSection{}, fmt.Errorf("update menu section: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return entities.MenuSection{}, sharedentities.ErrNotFound
	}
	return toMenuSection(row), nil
}

func (r MenuRepository) DeleteSection(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.NewDelete().Model((*menuSectionBunModel)(nil)).Where("id = ?", id).Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete menu section: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return sharedentities.ErrNotFound
	}
	return nil
}

// Menus ----------------------------------------------------------------------

func (r MenuRepository) ListMenus(ctx context.Context) ([]entities.Menu, error) {
	var rows []menuBunModel
	if err := r.db.NewSelect().Model(&rows).OrderExpr("m.sort_order ASC, m.key ASC").Scan(ctx); err != nil {
		return nil, fmt.Errorf("list menus: %w", err)
	}
	out := make([]entities.Menu, 0, len(rows))
	for _, row := range rows {
		out = append(out, toMenu(row))
	}
	return out, nil
}

func (r MenuRepository) FindMenu(ctx context.Context, id uuid.UUID) (entities.Menu, error) {
	var row menuBunModel
	if err := r.db.NewSelect().Model(&row).Where("id = ?", id).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.Menu{}, sharedentities.ErrNotFound
		}
		return entities.Menu{}, fmt.Errorf("find menu: %w", err)
	}
	return toMenu(row), nil
}

func (r MenuRepository) CreateMenu(ctx context.Context, m entities.Menu) (entities.Menu, error) {
	row := toMenuModel(m)
	if _, err := r.db.NewInsert().Model(&row).Exec(ctx); err != nil {
		return entities.Menu{}, fmt.Errorf("insert menu: %w", err)
	}
	return toMenu(row), nil
}

func (r MenuRepository) UpdateMenu(ctx context.Context, m entities.Menu) (entities.Menu, error) {
	row := toMenuModel(m)
	res, err := r.db.NewUpdate().Model(&row).
		Column("section_id", "key", "label", "mobile_label", "href", "icon", "sort_order", "is_active", "permission_id", "updated_at").
		Where("id = ?", m.ID).
		Exec(ctx)
	if err != nil {
		return entities.Menu{}, fmt.Errorf("update menu: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return entities.Menu{}, sharedentities.ErrNotFound
	}
	return toMenu(row), nil
}

func (r MenuRepository) DeleteMenu(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.NewDelete().Model((*menuBunModel)(nil)).Where("id = ?", id).Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete menu: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return sharedentities.ErrNotFound
	}
	return nil
}

// Actions --------------------------------------------------------------------

func (r MenuRepository) ListActions(ctx context.Context, menuID uuid.UUID) ([]entities.MenuAction, error) {
	var rows []menuActionBunModel
	if err := r.db.NewSelect().Model(&rows).Where("menu_id = ?", menuID).OrderExpr("ma.sort_order ASC, ma.key ASC").Scan(ctx); err != nil {
		return nil, fmt.Errorf("list menu actions: %w", err)
	}
	out := make([]entities.MenuAction, 0, len(rows))
	for _, row := range rows {
		out = append(out, toMenuAction(row))
	}
	return out, nil
}

func (r MenuRepository) FindAction(ctx context.Context, id uuid.UUID) (entities.MenuAction, error) {
	var row menuActionBunModel
	if err := r.db.NewSelect().Model(&row).Where("id = ?", id).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.MenuAction{}, sharedentities.ErrNotFound
		}
		return entities.MenuAction{}, fmt.Errorf("find menu action: %w", err)
	}
	return toMenuAction(row), nil
}

func (r MenuRepository) CreateAction(ctx context.Context, a entities.MenuAction) (entities.MenuAction, error) {
	row := toMenuActionModel(a)
	if _, err := r.db.NewInsert().Model(&row).Exec(ctx); err != nil {
		return entities.MenuAction{}, fmt.Errorf("insert menu action: %w", err)
	}
	return toMenuAction(row), nil
}

func (r MenuRepository) UpdateAction(ctx context.Context, a entities.MenuAction) (entities.MenuAction, error) {
	row := toMenuActionModel(a)
	res, err := r.db.NewUpdate().Model(&row).
		Column("key", "label", "sort_order", "permission_id").
		Where("id = ?", a.ID).
		Exec(ctx)
	if err != nil {
		return entities.MenuAction{}, fmt.Errorf("update menu action: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return entities.MenuAction{}, sharedentities.ErrNotFound
	}
	return toMenuAction(row), nil
}

func (r MenuRepository) DeleteAction(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.NewDelete().Model((*menuActionBunModel)(nil)).Where("id = ?", id).Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete menu action: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return sharedentities.ErrNotFound
	}
	return nil
}

// Mappers --------------------------------------------------------------------

func toMenuSection(row menuSectionBunModel) entities.MenuSection {
	return entities.MenuSection{ID: row.ID, Key: row.Key, Title: row.Title, SortOrder: row.SortOrder, IsActive: row.IsActive, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}

func toMenuSectionModel(s entities.MenuSection) menuSectionBunModel {
	return menuSectionBunModel{ID: s.ID, Key: s.Key, Title: s.Title, SortOrder: s.SortOrder, IsActive: s.IsActive, CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt}
}

func toMenu(row menuBunModel) entities.Menu {
	return entities.Menu{ID: row.ID, SectionID: row.SectionID, Key: row.Key, Label: row.Label, MobileLabel: row.MobileLabel, Href: row.Href, Icon: row.Icon, SortOrder: row.SortOrder, IsActive: row.IsActive, PermissionID: row.PermissionID, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}

func toMenuModel(m entities.Menu) menuBunModel {
	return menuBunModel{ID: m.ID, SectionID: m.SectionID, Key: m.Key, Label: m.Label, MobileLabel: m.MobileLabel, Href: m.Href, Icon: m.Icon, SortOrder: m.SortOrder, IsActive: m.IsActive, PermissionID: m.PermissionID, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt}
}

func toMenuAction(row menuActionBunModel) entities.MenuAction {
	return entities.MenuAction{ID: row.ID, MenuID: row.MenuID, Key: row.Key, Label: row.Label, SortOrder: row.SortOrder, PermissionID: row.PermissionID, CreatedAt: row.CreatedAt}
}

func toMenuActionModel(a entities.MenuAction) menuActionBunModel {
	return menuActionBunModel{ID: a.ID, MenuID: a.MenuID, Key: a.Key, Label: a.Label, SortOrder: a.SortOrder, PermissionID: a.PermissionID, CreatedAt: a.CreatedAt}
}
