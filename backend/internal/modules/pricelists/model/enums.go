package model

import (
	"github.com/hikuga/sewerp/backend/internal/modules/pricelists/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

// Enum keys used by price list request validation tags.
const (
	EnumPriceListStatus       = "pricelists.status"
	EnumPriceListStatusFilter = "pricelists.status_filter"
	EnumPriceListSort         = "pricelists.pricelist_sort"
)

func init() {
	statuses := []string{
		string(entities.StatusActive),
		string(entities.StatusArchived),
	}
	sharedmodel.RegisterEnum(EnumPriceListStatus, statuses...)
	sharedmodel.RegisterFilterEnum(EnumPriceListStatusFilter, statuses...)

	sharedmodel.RegisterEnum(EnumPriceListSort, "created_at", "updated_at", "name", "code", "customer_name", "status")
}
