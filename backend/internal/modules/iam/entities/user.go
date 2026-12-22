package entities

import (
	"time"

	"github.com/google/uuid"
)

// UserStatus is the lifecycle of an SSO-provisioned user.
type UserStatus string

const (
	UserStatusPending   UserStatus = "pending"
	UserStatusActive    UserStatus = "active"
	UserStatusRejected  UserStatus = "rejected"
	UserStatusSuspended UserStatus = "suspended"
)

const (
	PermissionKindMenu   = "menu"
	PermissionKindAction = "action"
	PermissionKindAPI    = "api"

	AuthEventSSOLoginSuccess    = "sso_login_success"
	AuthEventSSOLoginPending    = "sso_login_pending"
	AuthEventLoginRejected      = "login_rejected"
	AuthEventLoginSuspended     = "login_suspended"
	AuthEventTokenRefresh       = "token_refresh"
	AuthEventLogout             = "logout"
	AuthEventRefreshReuse       = "refresh_reuse_detected"
	AuthEventUserApproved       = "user_approved"
	AuthEventUserRejected       = "user_rejected"
	AuthEventUserSuspended      = "user_suspended"
	AuthEventUserReactivated    = "user_reactivated"
	AuthEventRolesChanged       = "roles_changed"
	AuthEventRolePermissionsSet = "role_permissions_changed"
	AuthEventMenuChanged        = "menu_changed"
	AuthEventDevLogin           = "dev_login"
)

// Role is a DB-driven grouping of permissions. The owner role is identified by
// the IsOwner flag rather than a hardcoded slug.
type Role struct {
	ID          uuid.UUID
	Slug        string
	Name        string
	Description string
	IsOwner     bool
	IsSystem    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// RoleSummary is the lightweight role view embedded in user responses.
type RoleSummary struct {
	ID      uuid.UUID
	Slug    string
	Name    string
	IsOwner bool
}

// Permission is a single menu, action, or API capability.
type Permission struct {
	ID          uuid.UUID
	Code        string
	Name        string
	Description string
	Kind        string
	CreatedAt   time.Time
}

// User is the authenticated identity. PII lives encrypted at rest; the plaintext
// fields here are only populated after decryption in the usecase layer.
type User struct {
	ID          uuid.UUID
	Email       string
	FullName    string
	AvatarURL   string
	Status      UserStatus
	IsOwner     bool
	Roles       []RoleSummary
	Permissions []string

	ApprovedBy      *uuid.UUID
	ApprovedAt      *time.Time
	RejectionReason string
	LastLoginAt     *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// HasPermission resolves a permission code against the user's effective set.
// Owner bypasses the check and implicitly holds every permission.
func (u User) HasPermission(code string) bool {
	if u.IsOwner {
		return true
	}
	for _, p := range u.Permissions {
		if p == code {
			return true
		}
	}
	return false
}

// IsApproved reports whether the user may use the application.
func (u User) IsApproved() bool {
	return u.Status == UserStatusActive
}
