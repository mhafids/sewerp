package model

import (
	"strings"

	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type CustomerAddressInput struct {
	ID             string `json:"id,omitempty" validate:"omitempty,uuidv7"`
	Label          string `json:"label" validate:"required,min=2,max=50,no_ctrl"`
	RecipientName  string `json:"recipient_name" validate:"required,min=2,max=100,no_ctrl"`
	RecipientPhone string `json:"recipient_phone" validate:"required,id_phone"`
	Street         string `json:"street" validate:"required,min=5,max=250,no_ctrl"`
	City           string `json:"city" validate:"required,min=2,max=80,no_ctrl"`
	Province       string `json:"province" validate:"required,min=2,max=80,no_ctrl"`
	PostalCode     string `json:"postal_code" validate:"required,postal_5"`
	IsDefault      *bool  `json:"is_default" validate:"required"`
}

type CustomerFormRequest struct {
	Name      string                 `json:"name" validate:"required,min=2,max=120,no_ctrl"`
	Phone     string                 `json:"phone" validate:"required,id_phone"`
	Email     string                 `json:"email" validate:"omitempty,email,max=120,no_ctrl"`
	Category  string                 `json:"category" validate:"required,enum=customers.category"`
	Status    string                 `json:"status" validate:"required,enum=customers.status"`
	Notes     string                 `json:"notes" validate:"omitempty,max=500,no_ctrl"`
	Addresses []CustomerAddressInput `json:"addresses" validate:"required,min=1,max=50,dive"`
}

func (r CustomerFormRequest) Trim() CustomerFormRequest {
	r.Name = strings.TrimSpace(r.Name)
	r.Phone = strings.TrimSpace(r.Phone)
	r.Email = strings.TrimSpace(r.Email)
	r.Notes = strings.TrimSpace(r.Notes)
	for i := range r.Addresses {
		r.Addresses[i].Label = strings.TrimSpace(r.Addresses[i].Label)
		r.Addresses[i].RecipientName = strings.TrimSpace(r.Addresses[i].RecipientName)
		r.Addresses[i].RecipientPhone = strings.TrimSpace(r.Addresses[i].RecipientPhone)
		r.Addresses[i].Street = strings.TrimSpace(r.Addresses[i].Street)
		r.Addresses[i].City = strings.TrimSpace(r.Addresses[i].City)
		r.Addresses[i].Province = strings.TrimSpace(r.Addresses[i].Province)
		r.Addresses[i].PostalCode = strings.TrimSpace(r.Addresses[i].PostalCode)
	}

	return r
}

type CustomerListQuery struct {
	sharedmodel.PaginationQuery
	Search      string `query:"search" validate:"omitempty,max=100,no_ctrl"`
	Status      string `query:"status" validate:"omitempty,enum=customers.status_filter"`
	Category    string `query:"category" validate:"omitempty,enum=customers.category_filter"`
	AddressType string `query:"address_type" validate:"omitempty,enum=address_type"`
	PageVal     int    `validate:"omitempty,min=1,max=100"`
	PerPageVal  int    `validate:"omitempty,min=1,max=100"`
	SortByVal   string `validate:"omitempty,enum=customers.customer_sort"`
	SortDirVal  string `validate:"omitempty,enum=sort_dir"`
}

func (q CustomerListQuery) NormalizeAndSync() CustomerListQuery {
	q.PaginationQuery = q.PaginationQuery.Normalize("created_at")
	if q.Status == "" {
		q.Status = "all"
	}
	if q.Category == "" {
		q.Category = "all"
	}
	if q.AddressType == "" {
		q.AddressType = "all"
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

type CustomerLookupQuery struct {
	Q      string `query:"q" validate:"omitempty,max=100,no_ctrl"`
	Search string `query:"search" validate:"omitempty,max=100,no_ctrl"`
}

func (q CustomerLookupQuery) EffectiveSearch() string {
	if s := strings.TrimSpace(q.Q); s != "" {
		return s
	}
	return strings.TrimSpace(q.Search)
}

type ArchiveCustomerRequest struct {
	Archived *bool `json:"archived" validate:"required"`
}
