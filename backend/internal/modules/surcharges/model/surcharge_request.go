package model

import (
	"strings"

	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type SurchargeFormRequest struct {
	Name         string `json:"name" validate:"required,min=2,max=100,no_ctrl"`
	Scope        string `json:"scope" validate:"required,enum=surcharges.scope"`
	Amount       *int64 `json:"amount" validate:"required,min=0,max=100000000"`
	DurationDays *int   `json:"duration_days" validate:"omitempty,min=0,max=3650"`
	Description  string `json:"description" validate:"omitempty,max=300,no_ctrl"`
	Status       string `json:"status" validate:"required,enum=surcharges.status"`
}

func (r SurchargeFormRequest) Trim() SurchargeFormRequest {
	r.Name = strings.TrimSpace(r.Name)
	r.Description = strings.TrimSpace(r.Description)

	return r
}

type SurchargeListQuery struct {
	sharedmodel.PaginationQuery
	Search     string `query:"search" validate:"omitempty,max=100,no_ctrl"`
	Scope      string `query:"scope" validate:"omitempty,enum=surcharges.scope_filter"`
	Status     string `query:"status" validate:"omitempty,enum=surcharges.status_filter"`
	PageVal    int    `validate:"omitempty,min=1,max=100"`
	PerPageVal int    `validate:"omitempty,min=1,max=100"`
	SortByVal  string `validate:"omitempty,enum=surcharges.surcharge_sort"`
	SortDirVal string `validate:"omitempty,enum=sort_dir"`
}

func (q SurchargeListQuery) NormalizeAndSync() SurchargeListQuery {
	q.PaginationQuery = q.PaginationQuery.Normalize("created_at")
	if q.Scope == "" {
		q.Scope = "all"
	}
	if q.Status == "" {
		q.Status = "all"
	}
	q.Search = strings.TrimSpace(q.Search)
	q.SortBy = strings.ToLower(strings.TrimSpace(q.SortBy))
	q.SortDir = strings.ToLower(strings.TrimSpace(q.SortDir))
	q.PageVal = q.Page
	q.PerPageVal = q.PerPage
	q.SortByVal = q.SortBy
	q.SortDirVal = q.SortDir

	return q
}

type SurchargeLookupQuery struct {
	Q      string `query:"q" validate:"omitempty,max=100,no_ctrl"`
	Search string `query:"search" validate:"omitempty,max=100,no_ctrl"`
	Scope  string `query:"scope" validate:"omitempty,enum=surcharges.scope_filter"`
}

func (q SurchargeLookupQuery) EffectiveSearch() string {
	if s := strings.TrimSpace(q.Q); s != "" {
		return s
	}
	return strings.TrimSpace(q.Search)
}

type ArchiveSurchargeRequest struct {
	Archived *bool `json:"archived" validate:"required"`
}
