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

type userBunModel struct {
	bun.BaseModel `bun:"table:iam.users,alias:u"`

	ID                  uuid.UUID  `bun:"id,pk,type:uuid"`
	GoogleSubBlindIndex string     `bun:"google_sub_blind_index,notnull"`
	EmailBlindIndex     string     `bun:"email_blind_index,notnull"`
	EmailEnc            string     `bun:"email_enc,notnull"`
	FullNameEnc         string     `bun:"full_name_enc,notnull"`
	AvatarURLEnc        string     `bun:"avatar_url_enc,notnull"`
	EncryptedDEK        string     `bun:"encrypted_dek,notnull"`
	KEKVersion          int16      `bun:"kek_version,notnull"`
	Status              string     `bun:"status,notnull"`
	ApprovedBy          *uuid.UUID `bun:"approved_by_user_id"`
	ApprovedAt          *time.Time `bun:"approved_at"`
	RejectionReason     string     `bun:"rejection_reason,nullzero"`
	LastLoginAt         *time.Time `bun:"last_login_at"`
	CreatedAt           time.Time  `bun:"created_at,notnull"`
	UpdatedAt           time.Time  `bun:"updated_at,notnull"`
	DeletedAt           *time.Time `bun:"deleted_at,soft_delete,nullzero"`
}

type roleBunModel struct {
	bun.BaseModel `bun:"table:iam.roles,alias:r"`

	ID          uuid.UUID `bun:"id,pk,type:uuid"`
	Slug        string    `bun:"slug,notnull"`
	Name        string    `bun:"name,notnull"`
	Description string    `bun:"description,nullzero"`
	IsOwner     bool      `bun:"is_owner,notnull"`
	IsSystem    bool      `bun:"is_system,notnull"`
	CreatedAt   time.Time `bun:"created_at,notnull"`
	UpdatedAt   time.Time `bun:"updated_at,notnull"`
}

type userRoleBunModel struct {
	bun.BaseModel `bun:"table:iam.user_roles,alias:ur"`

	UserID     uuid.UUID `bun:"user_id,pk,type:uuid"`
	RoleID     uuid.UUID `bun:"role_id,pk,type:uuid"`
	AssignedAt time.Time `bun:"assigned_at,notnull"`
}

type rolePermissionBunModel struct {
	bun.BaseModel `bun:"table:iam.role_permissions,alias:rp"`

	RoleID       uuid.UUID `bun:"role_id,pk,type:uuid"`
	PermissionID uuid.UUID `bun:"permission_id,pk,type:uuid"`
}

type permissionBunModel struct {
	bun.BaseModel `bun:"table:iam.permissions,alias:p"`

	ID          uuid.UUID `bun:"id,pk,type:uuid"`
	Code        string    `bun:"code,notnull"`
	Name        string    `bun:"name,notnull"`
	Description string    `bun:"description,nullzero"`
	Kind        string    `bun:"kind,notnull"`
	CreatedAt   time.Time `bun:"created_at,notnull"`
}

type UserRepository struct {
	db *bun.DB
}

func NewUserRepository(db *bun.DB) UserRepository {
	return UserRepository{db: db}
}

func (r UserRepository) FindByID(ctx context.Context, id uuid.UUID) (entities.UserRecord, error) {
	var row userBunModel
	if err := r.db.NewSelect().Model(&row).Where("id = ?", id).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.UserRecord{}, sharedentities.ErrNotFound
		}
		return entities.UserRecord{}, fmt.Errorf("find user by id: %w", err)
	}
	return toUserRecord(row), nil
}

func (r UserRepository) FindByGoogleSub(ctx context.Context, blindIndex string) (entities.UserRecord, error) {
	return r.findOne(ctx, "google_sub_blind_index = ?", blindIndex)
}

func (r UserRepository) FindByEmail(ctx context.Context, blindIndex string) (entities.UserRecord, error) {
	return r.findOne(ctx, "email_blind_index = ?", blindIndex)
}

func (r UserRepository) findOne(ctx context.Context, condition string, arg any) (entities.UserRecord, error) {
	var row userBunModel
	if err := r.db.NewSelect().Model(&row).Where(condition, arg).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.UserRecord{}, sharedentities.ErrNotFound
		}
		return entities.UserRecord{}, fmt.Errorf("find user: %w", err)
	}
	return toUserRecord(row), nil
}

func (r UserRepository) Create(ctx context.Context, record entities.UserRecord) error {
	row := toUserModel(record)
	if _, err := r.db.NewInsert().Model(&row).Exec(ctx); err != nil {
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

func (r UserRepository) Update(ctx context.Context, record entities.UserRecord) error {
	row := toUserModel(record)
	res, err := r.db.NewUpdate().Model(&row).
		Column("email_blind_index", "email_enc", "full_name_enc", "avatar_url_enc",
			"encrypted_dek", "kek_version", "status", "approved_by_user_id", "approved_at",
			"rejection_reason", "last_login_at", "updated_at").
		Where("id = ?", record.ID).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return sharedentities.ErrNotFound
	}
	return nil
}

func (r UserRepository) UpdateLoginAt(ctx context.Context, id uuid.UUID, at time.Time) error {
	_, err := r.db.NewUpdate().Model((*userBunModel)(nil)).
		Set("last_login_at = ?", at).
		Set("updated_at = ?", at).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("update user login time: %w", err)
	}
	return nil
}

func (r UserRepository) List(ctx context.Context, filter entities.UserListFilter) (entities.UserListResult, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PerPage < 1 || filter.PerPage > 100 {
		filter.PerPage = 20
	}

	q := r.db.NewSelect().Model((*userBunModel)(nil))
	if filter.Status != "" && filter.Status != "all" {
		q = q.Where("status = ?", filter.Status)
	}
	if filter.Search != "" {
		// Search is by blind index only for exact email/sub lookup; partial
		// search would require decrypting every row, so use equality.
		q = q.Where("(email_blind_index = ? OR google_sub_blind_index = ?)", filter.Search, filter.Search)
	}

	total, err := q.Count(ctx)
	if err != nil {
		return entities.UserListResult{}, fmt.Errorf("count users: %w", err)
	}

	var rows []userBunModel
	if err := q.OrderExpr("created_at DESC").
		Limit(int64(filter.PerPage)).
		Offset(int64((filter.Page-1)*filter.PerPage)).
		Scan(ctx, &rows); err != nil {
		return entities.UserListResult{}, fmt.Errorf("list users: %w", err)
	}

	records := make([]entities.UserRecord, 0, len(rows))
	for _, row := range rows {
		records = append(records, toUserRecord(row))
	}
	return entities.UserListResult{Records: records, Total: int(total)}, nil
}

func (r UserRepository) ReplaceRoles(ctx context.Context, userID uuid.UUID, roleIDs []uuid.UUID) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewDelete().Model((*userRoleBunModel)(nil)).Where("user_id = ?", userID).Exec(ctx); err != nil {
			return fmt.Errorf("clear user roles: %w", err)
		}
		if len(roleIDs) == 0 {
			return nil
		}
		rows := make([]userRoleBunModel, 0, len(roleIDs))
		for _, roleID := range roleIDs {
			rows = append(rows, userRoleBunModel{UserID: userID, RoleID: roleID, AssignedAt: time.Now().UTC()})
		}
		if _, err := tx.NewInsert().Model(&rows).Exec(ctx); err != nil {
			return fmt.Errorf("insert user roles: %w", err)
		}
		return nil
	})
}

func (r UserRepository) FindRoles(ctx context.Context, userID uuid.UUID) ([]entities.RoleSummary, error) {
	var roles []roleBunModel
	if err := r.db.NewSelect().Model(&roles).
		Join("JOIN iam.user_roles ur ON ur.role_id = r.id").
		Where("ur.user_id = ?", userID).
		OrderExpr("r.name ASC").
		Scan(ctx); err != nil {
		return nil, fmt.Errorf("find user roles: %w", err)
	}
	out := make([]entities.RoleSummary, 0, len(roles))
	for _, role := range roles {
		out = append(out, entities.RoleSummary{ID: role.ID, Slug: role.Slug, Name: role.Name, IsOwner: role.IsOwner})
	}
	return out, nil
}

func (r UserRepository) FindPermissionCodes(ctx context.Context, userID uuid.UUID) ([]string, error) {
	var codes []string
	err := r.db.NewSelect().Model((*permissionBunModel)(nil)).
		ColumnExpr("DISTINCT p.code").
		Join("JOIN iam.role_permissions rp ON rp.permission_id = p.id").
		Join("JOIN iam.user_roles ur ON ur.role_id = rp.role_id").
		Where("ur.user_id = ?", userID).
		Scan(ctx, &codes)
	if err != nil {
		return nil, fmt.Errorf("find user permissions: %w", err)
	}
	return codes, nil
}

func (r UserRepository) CountOwners(ctx context.Context) (int, error) {
	count, err := r.db.NewSelect().Model((*userRoleBunModel)(nil)).
		Join("JOIN iam.roles r ON r.id = ur.role_id AND r.is_owner = true").
		Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("count owners: %w", err)
	}
	return int(count), nil
}

func toUserModel(rec entities.UserRecord) userBunModel {
	return userBunModel{
		ID:                  rec.ID,
		GoogleSubBlindIndex: rec.GoogleSubBlindIndex,
		EmailBlindIndex:     rec.EmailBlindIndex,
		EmailEnc:            rec.EmailEnc,
		FullNameEnc:         rec.FullNameEnc,
		AvatarURLEnc:        rec.AvatarURLEnc,
		EncryptedDEK:        rec.EncryptedDEK,
		KEKVersion:          rec.KEKVersion,
		Status:              string(rec.Status),
		ApprovedBy:          rec.ApprovedBy,
		ApprovedAt:          rec.ApprovedAt,
		RejectionReason:     rec.RejectionReason,
		LastLoginAt:         rec.LastLoginAt,
		CreatedAt:           rec.CreatedAt,
		UpdatedAt:           rec.UpdatedAt,
		DeletedAt:           rec.DeletedAt,
	}
}

func toUserRecord(row userBunModel) entities.UserRecord {
	return entities.UserRecord{
		ID:                  row.ID,
		GoogleSubBlindIndex: row.GoogleSubBlindIndex,
		EmailBlindIndex:     row.EmailBlindIndex,
		EmailEnc:            row.EmailEnc,
		FullNameEnc:         row.FullNameEnc,
		AvatarURLEnc:        row.AvatarURLEnc,
		EncryptedDEK:        row.EncryptedDEK,
		KEKVersion:          row.KEKVersion,
		Status:              entities.UserStatus(row.Status),
		ApprovedBy:          row.ApprovedBy,
		ApprovedAt:          row.ApprovedAt,
		RejectionReason:     row.RejectionReason,
		LastLoginAt:         row.LastLoginAt,
		CreatedAt:           row.CreatedAt,
		UpdatedAt:           row.UpdatedAt,
		DeletedAt:           row.DeletedAt,
	}
}
