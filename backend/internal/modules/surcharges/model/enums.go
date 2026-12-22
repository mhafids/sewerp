package model

import (
	"github.com/hikuga/sewerp/backend/internal/modules/surcharges/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

// Enum keys used by surcharge request validation tags.
const (
	EnumSurchargeScope        = "surcharges.scope"
	EnumSurchargeScopeFilter  = "surcharges.scope_filter"
	EnumSurchargeStatus       = "surcharges.status"
	EnumSurchargeStatusFilter = "surcharges.status_filter"
	EnumSurchargeSort         = "surcharges.surcharge_sort"
)

func init() {
	scopes := []string{
		string(entities.ScopePerSize),
		string(entities.ScopePerOrder),
		string(entities.ScopePerItem),
	}
	sharedmodel.RegisterEnum(EnumSurchargeScope, scopes...)
	sharedmodel.RegisterFilterEnum(EnumSurchargeScopeFilter, scopes...)

	statuses := []string{
		string(entities.StatusActive),
		string(entities.StatusArchived),
	}
	sharedmodel.RegisterEnum(EnumSurchargeStatus, statuses...)
	sharedmodel.RegisterFilterEnum(EnumSurchargeStatusFilter, statuses...)

	sharedmodel.RegisterEnum(EnumSurchargeSort, "created_at", "updated_at", "name", "id", "scope", "amount", "status")
}
