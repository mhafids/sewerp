package model

import (
	"strings"

	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type DevLoginRequest struct {
	Email    string   `json:"email" validate:"required,email,max=255,no_ctrl"`
	FullName string   `json:"full_name" validate:"omitempty,min=2,max=150,no_ctrl"`
	RoleIDs  []string `json:"role_ids" validate:"omitempty,max=20,dive,uuidv7"`
}

type ApproveUserRequest struct {
	RoleIDs []string `json:"role_ids" validate:"required,min=1,max=20,dive,uuidv7"`
}

type RejectUserRequest struct {
	Reason string `json:"reason" validate:"omitempty,max=300,no_ctrl"`
}

type AssignRolesRequest struct {
	RoleIDs []string `json:"role_ids" validate:"omitempty,max=20,dive,uuidv7"`
}

type UpdateUserStatusRequest struct {
	Status string `json:"status" validate:"required,enum=iam.user_status_update"`
}

type UserListQuery struct {
	sharedmodel.PaginationQuery
	Status     string `query:"status" validate:"omitempty,enum=iam.user_status_filter"`
	Search     string `query:"search" validate:"omitempty,max=255,no_ctrl"`
	PageVal    int    `validate:"omitempty,min=1,max=1000"`
	PerPageVal int    `validate:"omitempty,min=1,max=100"`
}

func (q UserListQuery) NormalizeAndSync() UserListQuery {
	q.PaginationQuery = q.PaginationQuery.Normalize("created_at")
	if q.Status == "" {
		q.Status = "all"
	}
	q.Search = strings.TrimSpace(q.Search)
	q.PageVal = q.Page
	q.PerPageVal = q.PerPage
	return q
}

type RoleRequest struct {
	Slug        string `json:"slug" validate:"required,min=2,max=60,slug"`
	Name        string `json:"name" validate:"required,min=2,max=100,no_ctrl"`
	Description string `json:"description" validate:"omitempty,max=500,no_ctrl"`
}

type SetRolePermissionsRequest struct {
	PermissionIDs []string `json:"permission_ids" validate:"omitempty,max=500,dive,uuidv7"`
}

type MenuSectionRequest struct {
	Key       string `json:"key" validate:"required,min=2,max=60,slug"`
	Title     string `json:"title" validate:"omitempty,max=100,no_ctrl"`
	SortOrder int    `json:"sort_order" validate:"omitempty,min=0,max=100000"`
	IsActive  *bool  `json:"is_active" validate:"required"`
}

type MenuRequest struct {
	SectionID    string  `json:"section_id" validate:"required,uuidv7"`
	Key          string  `json:"key" validate:"required,min=2,max=60,slug"`
	Label        string  `json:"label" validate:"required,min=1,max=100,no_ctrl"`
	MobileLabel  string  `json:"mobile_label" validate:"omitempty,max=100,no_ctrl"`
	Href         string  `json:"href" validate:"required,min=1,max=200,no_ctrl"`
	Icon         string  `json:"icon" validate:"omitempty,max=60,no_ctrl"`
	SortOrder    int     `json:"sort_order" validate:"omitempty,min=0,max=100000"`
	IsActive     *bool   `json:"is_active" validate:"required"`
	PermissionID *string `json:"permission_id" validate:"omitempty,uuidv7"`
}

type MenuActionRequest struct {
	Key          string `json:"key" validate:"required,min=2,max=80,no_ctrl"`
	Label        string `json:"label" validate:"required,min=1,max=100,no_ctrl"`
	SortOrder    int    `json:"sort_order" validate:"omitempty,min=0,max=100000"`
	PermissionID string `json:"permission_id" validate:"required,uuidv7"`
}
