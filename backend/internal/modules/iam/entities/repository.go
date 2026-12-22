package entities

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// UserRecord is the encrypted persistence form of a user.
type UserRecord struct {
	ID                  uuid.UUID
	GoogleSubBlindIndex string
	EmailBlindIndex     string
	EmailEnc            string
	FullNameEnc         string
	AvatarURLEnc        string
	EncryptedDEK        string
	KEKVersion          int16
	Status              UserStatus
	ApprovedBy          *uuid.UUID
	ApprovedAt          *time.Time
	RejectionReason     string
	LastLoginAt         *time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
	DeletedAt           *time.Time
}

type UserListFilter struct {
	Status  string
	Search  string
	Page    int
	PerPage int
}

type UserListResult struct {
	Records []UserRecord
	Total   int
}

// UserRepository persists users and resolves their roles/permissions.
type UserRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (UserRecord, error)
	FindByGoogleSub(ctx context.Context, blindIndex string) (UserRecord, error)
	FindByEmail(ctx context.Context, blindIndex string) (UserRecord, error)
	Create(ctx context.Context, record UserRecord) error
	Update(ctx context.Context, record UserRecord) error
	UpdateLoginAt(ctx context.Context, id uuid.UUID, at time.Time) error
	List(ctx context.Context, filter UserListFilter) (UserListResult, error)
	ReplaceRoles(ctx context.Context, userID uuid.UUID, roleIDs []uuid.UUID) error
	FindRoles(ctx context.Context, userID uuid.UUID) ([]RoleSummary, error)
	FindPermissionCodes(ctx context.Context, userID uuid.UUID) ([]string, error)
	CountOwners(ctx context.Context) (int, error)
}

// RoleRepository persists roles and their permission matrix.
type RoleRepository interface {
	List(ctx context.Context) ([]Role, error)
	FindByID(ctx context.Context, id uuid.UUID) (Role, error)
	FindBySlug(ctx context.Context, slug string) (Role, error)
	FindOwner(ctx context.Context) (Role, error)
	Create(ctx context.Context, role Role) (Role, error)
	Update(ctx context.Context, role Role) (Role, error)
	Delete(ctx context.Context, id uuid.UUID) error
	FindPermissions(ctx context.Context, roleID uuid.UUID) ([]Permission, error)
	ReplacePermissions(ctx context.Context, roleID uuid.UUID, permissionIDs []uuid.UUID) error
	ListPermissions(ctx context.Context) ([]Permission, error)
	FindPermissionByID(ctx context.Context, id uuid.UUID) (Permission, error)
	CreatePermission(ctx context.Context, p Permission) (Permission, error)
}

// MenuRepository persists sidebar sections, menus, and actions.
type MenuRepository interface {
	ListSections(ctx context.Context) ([]MenuSection, error)
	FindSection(ctx context.Context, id uuid.UUID) (MenuSection, error)
	CreateSection(ctx context.Context, s MenuSection) (MenuSection, error)
	UpdateSection(ctx context.Context, s MenuSection) (MenuSection, error)
	DeleteSection(ctx context.Context, id uuid.UUID) error

	ListMenus(ctx context.Context) ([]Menu, error)
	FindMenu(ctx context.Context, id uuid.UUID) (Menu, error)
	CreateMenu(ctx context.Context, m Menu) (Menu, error)
	UpdateMenu(ctx context.Context, m Menu) (Menu, error)
	DeleteMenu(ctx context.Context, id uuid.UUID) error

	ListActions(ctx context.Context, menuID uuid.UUID) ([]MenuAction, error)
	FindAction(ctx context.Context, id uuid.UUID) (MenuAction, error)
	CreateAction(ctx context.Context, a MenuAction) (MenuAction, error)
	UpdateAction(ctx context.Context, a MenuAction) (MenuAction, error)
	DeleteAction(ctx context.Context, id uuid.UUID) error
}

// SessionRepository persists logins and OAuth state.
type SessionRepository interface {
	Create(ctx context.Context, s Session) error
	FindByAccessHash(ctx context.Context, hash string) (Session, error)
	FindByRefreshHash(ctx context.Context, hash string) (Session, error)
	FindByPreviousRefreshHash(ctx context.Context, hash string) (Session, error)
	Rotate(ctx context.Context, s Session) error
	Touch(ctx context.Context, id uuid.UUID, at time.Time) error
	Revoke(ctx context.Context, id uuid.UUID, reason string) error
	RevokeByUser(ctx context.Context, userID uuid.UUID, reason string) error

	CreateOAuthState(ctx context.Context, s OAuthState) error
	ConsumeOAuthState(ctx context.Context, stateHash string) (OAuthState, error)
}

// AuthEventRepository appends IAM audit events.
type AuthEventRepository interface {
	Create(ctx context.Context, event AuthEvent) error
}

// EndpointPolicyRepository resolves route authorization policies.
type EndpointPolicyRepository interface {
	List(ctx context.Context) ([]EndpointPolicy, error)
}
