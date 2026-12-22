package model

import (
	"github.com/google/uuid"
	"github.com/hikuga/sewerp/backend/internal/modules/customers/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type CustomerModelConnector struct{}

func NewCustomerModelConnector() CustomerModelConnector {
	return CustomerModelConnector{}
}

func (m CustomerModelConnector) ToEntity(req CustomerFormRequest) (entities.Customer, error) {
	req = req.Trim()
	addrs := make([]entities.CustomerAddress, 0, len(req.Addresses))
	for _, a := range req.Addresses {
		var addrID uuid.UUID
		if a.ID != "" {
			parsed, err := sharedentities.ParseUUIDv7(a.ID)
			if err != nil {
				return entities.Customer{}, err
			}
			addrID = parsed
		} else {
			newID, err := sharedentities.NewUUIDv7()
			if err != nil {
				return entities.Customer{}, err
			}
			addrID = newID
		}
		addrs = append(addrs, entities.CustomerAddress{
			ID:             addrID,
			Label:          a.Label,
			RecipientName:  a.RecipientName,
			RecipientPhone: a.RecipientPhone,
			Street:         a.Street,
			City:           a.City,
			Province:       a.Province,
			PostalCode:     a.PostalCode,
			IsDefault:      *a.IsDefault,
		})
	}

	c := entities.Customer{
		Name:      req.Name,
		Phone:     req.Phone,
		Email:     req.Email,
		Category:  entities.CustomerCategory(req.Category),
		Status:    entities.CustomerStatus(req.Status),
		Notes:     req.Notes,
		Addresses: addrs,
	}
	if err := c.ValidateInvariants(); err != nil {
		return entities.Customer{}, err
	}
	return c, nil
}

func (m CustomerModelConnector) ToListFilter(q CustomerListQuery) entities.CustomerListFilter {
	return entities.CustomerListFilter{
		Search:      q.Search,
		Status:      q.Status,
		Category:    q.Category,
		AddressType: q.AddressType,
		Page:        q.Page,
		PerPage:     q.PerPage,
		SortBy:      q.SortBy,
		SortDir:     q.SortDir,
	}
}

func (m CustomerModelConnector) ToResponse(c entities.Customer) CustomerResponse {
	addrs := make([]CustomerAddressResponse, 0, len(c.Addresses))
	for _, a := range c.Addresses {
		addrs = append(addrs, CustomerAddressResponse{
			ID:             a.ID.String(),
			Label:          a.Label,
			RecipientName:  a.RecipientName,
			RecipientPhone: a.RecipientPhone,
			Street:         a.Street,
			City:           a.City,
			Province:       a.Province,
			PostalCode:     a.PostalCode,
			IsDefault:      a.IsDefault,
		})
	}
	return CustomerResponse{
		ID:        c.ID.String(),
		Code:      c.Code,
		Name:      c.Name,
		Phone:     c.Phone,
		Email:     c.Email,
		Category:  string(c.Category),
		Status:    string(c.Status),
		Notes:     c.Notes,
		Addresses: addrs,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}

func (m CustomerModelConnector) ToListResponse(items []entities.Customer, meta sharedmodel.PaginationMeta) sharedmodel.PaginatedResponse[CustomerResponse] {
	data := make([]CustomerResponse, 0, len(items))
	for _, item := range items {
		data = append(data, m.ToResponse(item))
	}
	return sharedmodel.PaginatedResponse[CustomerResponse]{
		Data: data,
		Meta: meta,
	}
}

func (m CustomerModelConnector) ToLookupResponse(items []entities.Customer) sharedmodel.APIResponse[[]CustomerLookupItem] {
	data := make([]CustomerLookupItem, 0, len(items))
	for _, item := range items {
		data = append(data, CustomerLookupItem{
			ID:       item.ID.String(),
			Code:     item.Code,
			Name:     item.Name,
			Phone:    item.Phone,
			Category: string(item.Category),
			Status:   string(item.Status),
		})
	}
	return sharedmodel.APIResponse[[]CustomerLookupItem]{Data: data}
}
