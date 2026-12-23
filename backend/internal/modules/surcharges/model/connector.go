package model

import (
	"github.com/hikuga/sewerp/backend/internal/modules/surcharges/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type SurchargeModelConnector struct{}

func NewSurchargeModelConnector() SurchargeModelConnector {
	return SurchargeModelConnector{}
}

func (m SurchargeModelConnector) ToEntity(req SurchargeFormRequest) entities.Surcharge {
	req = req.Trim()
	return entities.Surcharge{
		Name:         req.Name,
		Scope:        entities.SurchargeScope(req.Scope),
		Amount:       *req.Amount,
		DurationDays: req.DurationDays,
		Description:  req.Description,
		Status:       entities.SurchargeStatus(req.Status),
	}
}

func (m SurchargeModelConnector) ToListFilter(q SurchargeListQuery) entities.SurchargeListFilter {
	return entities.SurchargeListFilter{
		Search:  q.Search,
		Scope:   q.Scope,
		Status:  q.Status,
		Page:    q.Page,
		PerPage: q.PerPage,
		SortBy:  q.SortBy,
		SortDir: q.SortDir,
	}
}

func (m SurchargeModelConnector) ToResponse(s entities.Surcharge) SurchargeResponse {
	return SurchargeResponse{
		ID:           s.ID.String(),
		Name:         s.Name,
		Scope:        string(s.Scope),
		Amount:       s.Amount,
		DurationDays: s.DurationDays,
		Description:  s.Description,
		Status:       string(s.Status),
		CreatedAt:    s.CreatedAt,
		UpdatedAt:    s.UpdatedAt,
	}
}

func (m SurchargeModelConnector) ToListResponse(items []entities.Surcharge, meta sharedmodel.PaginationMeta) sharedmodel.PaginatedResponse[SurchargeResponse] {
	data := make([]SurchargeResponse, 0, len(items))
	for _, item := range items {
		data = append(data, m.ToResponse(item))
	}
	return sharedmodel.PaginatedResponse[SurchargeResponse]{Data: data, Meta: meta}
}

func (m SurchargeModelConnector) ToLookupResponse(items []entities.Surcharge) sharedmodel.APIResponse[[]SurchargeResponse] {
	data := make([]SurchargeResponse, 0, len(items))
	for _, item := range items {
		data = append(data, m.ToResponse(item))
	}
	return sharedmodel.APIResponse[[]SurchargeResponse]{Data: data}
}
