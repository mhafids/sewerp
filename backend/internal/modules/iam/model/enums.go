package model

import (
	"github.com/hikuga/sewerp/backend/internal/modules/iam/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

const (
	EnumUserStatus       = "iam.user_status"
	EnumUserStatusFilter = "iam.user_status_filter"
	EnumUserStatusUpdate = "iam.user_status_update"
)

func init() {
	statuses := []string{
		string(entities.UserStatusPending),
		string(entities.UserStatusActive),
		string(entities.UserStatusRejected),
		string(entities.UserStatusSuspended),
	}
	sharedmodel.RegisterEnum(EnumUserStatus, statuses...)
	sharedmodel.RegisterFilterEnum(EnumUserStatusFilter, statuses...)
	sharedmodel.RegisterEnum(EnumUserStatusUpdate,
		string(entities.UserStatusActive), string(entities.UserStatusSuspended))
}
