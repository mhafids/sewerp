package model

import (
	"sort"

	"github.com/google/uuid"
	"github.com/hikuga/sewerp/backend/internal/modules/pricelists/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type PriceListModelConnector struct{}

func NewPriceListModelConnector() PriceListModelConnector {
	return PriceListModelConnector{}
}

func (m PriceListModelConnector) ToEntity(req PriceListFormRequest) (entities.PriceList, error) {
	req = req.Trim()
	custID, err := sharedentities.ParseUUIDv7(req.CustomerID)
	if err != nil {
		return entities.PriceList{}, err
	}

	items := make([]entities.PriceListItem, 0, len(req.Items))
	for _, it := range req.Items {
		var itemID uuid.UUID
		if it.ID != "" {
			parsed, err := sharedentities.ParseUUIDv7(it.ID)
			if err != nil {
				return entities.PriceList{}, err
			}
			itemID = parsed
		} else {
			newID, err := sharedentities.NewUUIDv7()
			if err != nil {
				return entities.PriceList{}, err
			}
			itemID = newID
		}

		mockups := make([]entities.PriceListMockup, 0, len(it.Mockups))
		for _, mk := range it.Mockups {
			var assetID *uuid.UUID
			if mk.AssetID != "" {
				parsed, err := sharedentities.ParseUUIDv7(mk.AssetID)
				if err != nil {
					return entities.PriceList{}, err
				}
				assetID = &parsed
			}
			mockups = append(mockups, entities.PriceListMockup{
				AssetID:   assetID,
				FileName:  mk.FileName,
				MimeType:  mk.MimeType,
				URL:       mk.URL,
				SizeBytes: *mk.SizeBytes,
			})
		}

		srgIDs := make([]uuid.UUID, 0, len(it.SurchargeIDs))
		for _, sidStr := range it.SurchargeIDs {
			sid, err := sharedentities.ParseUUIDv7(sidStr)
			if err != nil {
				return entities.PriceList{}, err
			}
			srgIDs = append(srgIDs, sid)
		}

		tiers := make([]entities.PriceListItemTier, 0, len(it.Tiers))
		for _, tier := range it.Tiers {
			var tierID uuid.UUID
			if tier.ID != "" {
				parsed, err := sharedentities.ParseUUIDv7(tier.ID)
				if err != nil {
					return entities.PriceList{}, err
				}
				tierID = parsed
			} else {
				newID, err := sharedentities.NewUUIDv7()
				if err != nil {
					return entities.PriceList{}, err
				}
				tierID = newID
			}
			tiers = append(tiers, entities.PriceListItemTier{
				ID:        tierID,
				MinQty:    *tier.MinQty,
				UnitPrice: *tier.UnitPrice,
			})
		}
		sort.SliceStable(tiers, func(i, j int) bool {
			return tiers[i].MinQty < tiers[j].MinQty
		})

		items = append(items, entities.PriceListItem{
			ID:           itemID,
			SKU:          it.SKU,
			ItemName:     it.ItemName,
			DurationDays: it.DurationDays,
			Tiers:        tiers,
			Description:  it.Description,
			Mockups:      mockups,
			SurchargeIDs: srgIDs,
		})
	}

	p := entities.PriceList{
		Code:        req.Code,
		Name:        req.Name,
		CustomerID:  custID,
		Description: req.Description,
		Status:      entities.PriceListStatus(req.Status),
		Items:       items,
	}
	if err := p.ValidateInvariants(); err != nil {
		return entities.PriceList{}, err
	}
	return p, nil
}

func (m PriceListModelConnector) ToListFilter(q PriceListListQuery, customerIDs []uuid.UUID) entities.PriceListListFilter {
	return entities.PriceListListFilter{
		Search:      q.Search,
		CustomerIDs: customerIDs,
		Status:      q.Status,
		HasUpcharge: q.HasUpcharge,
		Page:        q.Page,
		PerPage:     q.PerPage,
		SortBy:      q.SortBy,
		SortDir:     q.SortDir,
	}
}

func (m PriceListModelConnector) ToResponse(p entities.PriceList) PriceListResponse {
	items := make([]PriceListDetailItemResponse, 0, len(p.Items))
	for _, it := range p.Items {
		mockups := make([]PriceListMockupResponse, 0, len(it.Mockups))
		for _, mk := range it.Mockups {
			var aid string
			if mk.AssetID != nil {
				aid = mk.AssetID.String()
			}
			mockups = append(mockups, PriceListMockupResponse{
				AssetID:   aid,
				FileName:  mk.FileName,
				MimeType:  mk.MimeType,
				URL:       mk.URL,
				SizeBytes: mk.SizeBytes,
			})
		}
		srgIDs := make([]string, 0, len(it.SurchargeIDs))
		for _, sid := range it.SurchargeIDs {
			srgIDs = append(srgIDs, sid.String())
		}
		summaries := make([]SurchargeSummaryResponse, 0, len(it.Surcharges))
		for _, s := range it.Surcharges {
			summaries = append(summaries, SurchargeSummaryResponse{
				ID:     s.ID.String(),
				Name:   s.Name,
				Scope:  s.Scope,
				Amount: s.Amount,
				Status: s.Status,
			})
		}
		tiers := make([]PriceListDetailItemTierResponse, 0, len(it.Tiers))
		for _, tier := range it.Tiers {
			tiers = append(tiers, PriceListDetailItemTierResponse{
				ID:        tier.ID.String(),
				MinQty:    tier.MinQty,
				UnitPrice: tier.UnitPrice,
			})
		}
		legacyMinQty := 0
		legacyUnitPrice := int64(0)
		if len(it.Tiers) > 0 {
			legacyMinQty = it.Tiers[0].MinQty
			legacyUnitPrice = it.Tiers[0].UnitPrice
		}
		items = append(items, PriceListDetailItemResponse{
			ID:           it.ID.String(),
			SKU:          it.SKU,
			ItemName:     it.ItemName,
			DurationDays: it.DurationDays,
			Tiers:        tiers,
			MinQty:       legacyMinQty,
			UnitPrice:    legacyUnitPrice,
			Description:  it.Description,
			Mockups:      mockups,
			SurchargeIDs: srgIDs,
			Surcharges:   summaries,
		})
	}
	return PriceListResponse{
		ID:           p.ID.String(),
		Code:         p.Code,
		Name:         p.Name,
		CustomerID:   p.CustomerID.String(),
		CustomerName: p.CustomerName,
		CustomerCode: p.CustomerCode,
		Description:  p.Description,
		Status:       string(p.Status),
		Items:        items,
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
	}
}

func (m PriceListModelConnector) ToListResponse(items []entities.PriceList, meta sharedmodel.PaginationMeta) sharedmodel.PaginatedResponse[PriceListResponse] {
	data := make([]PriceListResponse, 0, len(items))
	for _, item := range items {
		data = append(data, m.ToResponse(item))
	}
	return sharedmodel.PaginatedResponse[PriceListResponse]{Data: data, Meta: meta}
}

func (m PriceListModelConnector) ToLookupResponse(items []entities.PriceList) sharedmodel.APIResponse[[]PriceListLookupItem] {
	data := make([]PriceListLookupItem, 0, len(items))
	for _, item := range items {
		data = append(data, PriceListLookupItem{
			ID:           item.ID.String(),
			Code:         item.Code,
			Name:         item.Name,
			CustomerID:   item.CustomerID.String(),
			CustomerName: item.CustomerName,
			Status:       string(item.Status),
			ItemCount:    len(item.Items),
		})
	}
	return sharedmodel.APIResponse[[]PriceListLookupItem]{Data: data}
}

func (m PriceListModelConnector) ToAvailableCustomersResponse(items []entities.AvailableCustomer) sharedmodel.APIResponse[[]AvailableCustomerResponse] {
	data := make([]AvailableCustomerResponse, 0, len(items))
	for _, item := range items {
		data = append(data, AvailableCustomerResponse{
			ID:   item.ID.String(),
			Code: item.Code,
			Name: item.Name,
		})
	}
	return sharedmodel.APIResponse[[]AvailableCustomerResponse]{Data: data}
}
