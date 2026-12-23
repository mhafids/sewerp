package model

import (
	"github.com/hikuga/sewerp/backend/internal/modules/customers/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

// Enum keys used by customer request validation tags.
const (
	EnumCustomerCategory       = "customers.category"
	EnumCustomerCategoryFilter = "customers.category_filter"
	EnumCustomerStatus         = "customers.status"
	EnumCustomerStatusFilter   = "customers.status_filter"
	EnumCustomerSort           = "customers.customer_sort"
)

func init() {
	categories := []string{
		string(entities.CategoryB2B),
		string(entities.CategoryCommunity),
		string(entities.CategoryRetail),
	}
	sharedmodel.RegisterEnum(EnumCustomerCategory, categories...)
	sharedmodel.RegisterFilterEnum(EnumCustomerCategoryFilter, categories...)

	statuses := []string{
		string(entities.StatusActive),
		string(entities.StatusArchived),
		string(entities.StatusBlacklisted),
	}
	sharedmodel.RegisterEnum(EnumCustomerStatus, statuses...)
	sharedmodel.RegisterFilterEnum(EnumCustomerStatusFilter, statuses...)

	sharedmodel.RegisterEnum(EnumCustomerSort, "created_at", "updated_at", "name", "code", "category", "status")
}
