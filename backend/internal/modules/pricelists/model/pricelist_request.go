package model

import (
	"strings"

	"github.com/google/uuid"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type PriceListMockupInput struct {
	AssetID   string `json:"asset_id,omitempty" validate:"omitempty,uuidv7"`
	FileName  string `json:"file_name" validate:"required,min=1,max=200,safe_filename"`
	MimeType  string `json:"mime_type" validate:"required,enum=mime.mockup"`
	URL       string `json:"url" validate:"required,min=1,max=200000,safe_mockup_url"`
	SizeBytes *int64 `json:"size_bytes" validate:"required,min=0,max=10485760"`
}

type PriceListTierInput struct {
	ID        string `json:"id,omitempty" validate:"omitempty,uuidv7"`
	MinQty    *int   `json:"min_qty" validate:"required,min=1,max=100000"`
	UnitPrice *int64 `json:"unit_price" validate:"required,min=0,max=1000000000"`
}

type PriceListDetailItemInput struct {
	ID           string                 `json:"id,omitempty" validate:"omitempty,uuidv7"`
	SKU          string                 `json:"sku" validate:"required,sku_code"`
	ItemName     string                 `json:"item_name" validate:"required,min=2,max=120,no_ctrl"`
	DurationDays int                    `json:"duration_days" validate:"min=0,max=3650"`
	Tiers        []PriceListTierInput   `json:"tiers" validate:"required,min=1,max=20,dive"`
	Description  string                 `json:"description" validate:"required,min=2,max=500,no_ctrl"`
	Mockups      []PriceListMockupInput `json:"mockups" validate:"required,max=20,dive"`
	SurchargeIDs []string               `json:"surcharge_ids" validate:"required,max=50,dive,uuidv7"`
}

type PriceListFormRequest struct {
	Code        string                     `json:"code" validate:"omitempty,pl_code"`
	CustomerID  string                     `json:"customer_id" validate:"required,uuidv7"`
	Name        string                     `json:"name" validate:"required,min=2,max=120,no_ctrl"`
	Description string                     `json:"description" validate:"omitempty,max=500,no_ctrl"`
	Status      string                     `json:"status" validate:"required,enum=pricelists.status"`
	Items       []PriceListDetailItemInput `json:"items" validate:"required,min=1,max=100,dive"`
}

func (r PriceListFormRequest) Trim() PriceListFormRequest {
	r.Code = strings.TrimSpace(r.Code)
	r.CustomerID = strings.TrimSpace(r.CustomerID)
	r.Name = strings.TrimSpace(r.Name)
	r.Description = strings.TrimSpace(r.Description)
	for i := range r.Items {
		r.Items[i].SKU = strings.TrimSpace(r.Items[i].SKU)
		r.Items[i].ItemName = strings.TrimSpace(r.Items[i].ItemName)
		r.Items[i].Description = strings.TrimSpace(r.Items[i].Description)
		for j := range r.Items[i].Mockups {
			r.Items[i].Mockups[j].FileName = strings.TrimSpace(r.Items[i].Mockups[j].FileName)
			r.Items[i].Mockups[j].URL = strings.TrimSpace(r.Items[i].Mockups[j].URL)
		}
	}

	return r
}

type PriceListListQuery struct {
	sharedmodel.PaginationQuery
	Search      string `query:"search" validate:"omitempty,max=100,no_ctrl"`
	CustomerIDs string `query:"customer_ids" validate:"omitempty,max=2000,no_ctrl"`
	Status      string `query:"status" validate:"omitempty,enum=pricelists.status_filter"`
	HasUpcharge string `query:"has_upcharge" validate:"omitempty,enum=yes_no_all"`
	PageVal     int    `validate:"omitempty,min=1,max=100"`
	PerPageVal  int    `validate:"omitempty,min=1,max=100"`
	SortByVal   string `validate:"omitempty,enum=pricelists.pricelist_sort"`
	SortDirVal  string `validate:"omitempty,enum=sort_dir"`
}

func (q PriceListListQuery) NormalizeAndSync() PriceListListQuery {
	q.PaginationQuery = q.PaginationQuery.Normalize("created_at")
	if q.Status == "" {
		q.Status = "all"
	}
	if q.HasUpcharge == "" {
		q.HasUpcharge = "all"
	}
	q.Search = strings.TrimSpace(q.Search)
	q.CustomerIDs = strings.TrimSpace(q.CustomerIDs)
	q.SortBy = strings.ToLower(strings.TrimSpace(q.SortBy))
	q.SortDir = strings.ToLower(strings.TrimSpace(q.SortDir))
	q.PageVal = q.Page
	q.PerPageVal = q.PerPage
	q.SortByVal = q.SortBy
	q.SortDirVal = q.SortDir

	return q
}

func (q PriceListListQuery) ParseCustomerIDs() ([]uuid.UUID, error) {
	if q.CustomerIDs == "" {
		return nil, nil
	}
	parts := strings.Split(q.CustomerIDs, ",")
	if len(parts) > 50 {
		return nil, sharedentities.ErrValidation
	}
	ids := make([]uuid.UUID, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed == "" {
			return nil, sharedentities.ErrValidation
		}
		id, err := sharedentities.ParseUUIDv7(trimmed)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

type PriceListLookupQuery struct {
	CustomerID string `query:"customer_id" validate:"required,uuidv7"`
	Q          string `query:"q" validate:"omitempty,max=100,no_ctrl"`
	Search     string `query:"search" validate:"omitempty,max=100,no_ctrl"`
}

func (q PriceListLookupQuery) EffectiveSearch() string {
	if s := strings.TrimSpace(q.Q); s != "" {
		return s
	}
	return strings.TrimSpace(q.Search)
}

type ArchivePriceListRequest struct {
	Archived *bool `json:"archived" validate:"required"`
}
