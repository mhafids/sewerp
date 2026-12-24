package model

import (
	"github.com/hikuga/sewerp/backend/internal/modules/couriers/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type CourierModelConnector struct{}

func NewCourierModelConnector() CourierModelConnector {
	return CourierModelConnector{}
}

func (m CourierModelConnector) ToListFilter(q CourierListQuery) entities.CourierListFilter {
	return entities.CourierListFilter{
		Search:  q.Search,
		Type:    q.Type,
		Status:  q.Status,
		Page:    q.Page,
		PerPage: q.PerPage,
		SortBy:  q.SortBy,
		SortDir: q.SortDir,
	}
}

func (m CourierModelConnector) ToStatusEntity(status string) entities.CourierStatus {
	return entities.CourierStatus(status)
}

func (m CourierModelConnector) ToResponse(c entities.Courier) CourierResponse {
	return CourierResponse{
		ID:                  c.ID.String(),
		Code:                c.Code,
		Name:                c.Name,
		LogoURL:             c.LogoURL,
		Type:                string(c.Type),
		Status:              string(c.Status),
		Provider:            c.Provider,
		ExternalCourierCode: c.ExternalCourierCode,
		Services:            m.mapServices(c.Services),
		UpdatedAt:           c.UpdatedAt,
	}
}

func (m CourierModelConnector) ToDetailResponse(c entities.Courier) CourierDetailResponse {
	resp := CourierDetailResponse{
		ID:                  c.ID.String(),
		Code:                c.Code,
		Name:                c.Name,
		LogoURL:             c.LogoURL,
		Type:                string(c.Type),
		Status:              string(c.Status),
		Provider:            c.Provider,
		ExternalCourierCode: c.ExternalCourierCode,
		Services:            m.mapServices(c.Services),
		CreatedAt:           c.CreatedAt,
		UpdatedAt:           c.UpdatedAt,
	}
	if c.PICName != "" || c.ContactEmail != "" || c.ContactPhone != "" {
		resp.Contact = &CourierContactResponse{
			PICName: c.PICName,
			Email:   c.ContactEmail,
			Phone:   c.ContactPhone,
		}
	}
	if c.APIBaseURL != "" || c.APIKey != "" || c.APISecret != "" {
		resp.Integration = &CourierIntegrationResponse{
			APIBaseURL:   c.APIBaseURL,
			HasAPIKey:    c.APIKey != "",
			HasAPISecret: c.APISecret != "",
		}
	}
	return resp
}

func (m CourierModelConnector) ToListResponse(items []entities.Courier, meta sharedmodel.PaginationMeta) sharedmodel.PaginatedResponse[CourierResponse] {
	data := make([]CourierResponse, 0, len(items))
	for _, item := range items {
		data = append(data, m.ToResponse(item))
	}
	return sharedmodel.PaginatedResponse[CourierResponse]{Data: data, Meta: meta}
}

func (m CourierModelConnector) ToLookupResponse(items []entities.Courier) sharedmodel.APIResponse[[]CourierLookupItem] {
	data := make([]CourierLookupItem, 0, len(items))
	for _, item := range items {
		data = append(data, CourierLookupItem{
			ID:                  item.ID.String(),
			Code:                item.Code,
			Name:                item.Name,
			LogoURL:             item.LogoURL,
			Type:                string(item.Type),
			Status:              string(item.Status),
			Provider:            item.Provider,
			ExternalCourierCode: item.ExternalCourierCode,
			Services:            m.mapServices(item.Services),
			UpdatedAt:           item.UpdatedAt,
		})
	}
	return sharedmodel.APIResponse[[]CourierLookupItem]{Data: data}
}

func (m CourierModelConnector) ToShipmentResponse(s entities.CourierShipment) CourierShipmentResponse {
	courierID := ""
	if s.CourierID != nil {
		courierID = s.CourierID.String()
	}
	serviceID := ""
	if s.ServiceID != nil {
		serviceID = s.ServiceID.String()
	}
	pkgs := make([]CourierShipmentPackageResponse, 0, len(s.Packages))
	for _, p := range s.Packages {
		pkgs = append(pkgs, CourierShipmentPackageResponse{
			ID:                p.ID.String(),
			ShipmentID:        p.ShipmentID.String(),
			PackageNumber:     p.PackageNumber,
			PackageCode:       p.PackageCode,
			SubTrackingNumber: p.SubTrackingNumber,
			ContentsSummary:   p.ContentsSummary,
			Quantity:          p.Quantity,
			WeightGrams:       p.WeightGrams,
			DimensionsCm:      p.DimensionsCm,
			CurrentStatus:     string(p.CurrentStatus),
			CreatedAt:         p.CreatedAt,
			UpdatedAt:         p.UpdatedAt,
		})
	}
	photos := make([]ShipmentReceiptPhotoResponse, 0, len(s.ReceiptPhotos))
	for _, rp := range s.ReceiptPhotos {
		photos = append(photos, ShipmentReceiptPhotoResponse{
			AssetID:   rp.AssetID,
			FileName:  rp.FileName,
			MimeType:  rp.MimeType,
			URL:       rp.URL,
			SizeBytes: rp.SizeBytes,
		})
	}
	return CourierShipmentResponse{
		ID:                s.ID.String(),
		CourierID:         courierID,
		CourierCode:       s.CourierCode,
		CourierName:       s.CourierName,
		ServiceID:         serviceID,
		ServiceCode:       s.ServiceCode,
		ServiceName:       s.ServiceName,
		ServiceType:       string(s.ServiceType),
		DeliveryMethod:    string(s.DeliveryMethod),
		ShippingCost:      s.ShippingCost,
		OrderNumber:       s.OrderNumber,
		RecipientName:     s.RecipientName,
		RecipientAddress:  s.RecipientAddress,
		RecipientPhone:    s.RecipientPhone,
		Destination:       s.Destination,
		TrackingNumber:    s.TrackingNumber,
		TrackingAvailable: s.TrackingAvailable,
		ReceiptPhotos:     photos,
		Notes:             s.Notes,
		CurrentStatus:     string(s.CurrentStatus),
		CurrentStatusAt:   s.CurrentStatusAt,
		ShippedAt:         s.ShippedAt,
		Packages:          pkgs,
	}
}

func (m CourierModelConnector) ToShipmentsPaginatedResponse(items []entities.CourierShipment, meta sharedmodel.PaginationMeta) sharedmodel.PaginatedResponse[CourierShipmentResponse] {
	data := make([]CourierShipmentResponse, 0, len(items))
	for _, item := range items {
		data = append(data, m.ToShipmentResponse(item))
	}
	return sharedmodel.PaginatedResponse[CourierShipmentResponse]{Data: data, Meta: meta}
}

func (m CourierModelConnector) ToServiceResponse(s entities.CourierService) CourierServiceResponse {
	return CourierServiceResponse{
		ID:                  s.ID.String(),
		CourierID:           s.CourierID.String(),
		Code:                s.Code,
		Name:                s.Name,
		ServiceType:         string(s.ServiceType),
		SLAMinDays:          s.SLAMinDays,
		SLAMaxDays:          s.SLAMaxDays,
		SLALabel:            s.SLALabel,
		Status:              string(s.Status),
		Description:         s.Description,
		IntegrationProvider: s.IntegrationProvider,
		ExternalCourierCode: s.ExternalCourierCode,
		ExternalServiceCode: s.ExternalServiceCode,
		ExternalStatus:      s.ExternalStatus,
		ExternalVerifiedAt:  s.ExternalVerifiedAt,
		CreatedAt:           s.CreatedAt,
		UpdatedAt:           s.UpdatedAt,
	}
}

func (m CourierModelConnector) ToServicesResponse(items []entities.CourierService) sharedmodel.APIResponse[[]CourierServiceResponse] {
	return sharedmodel.APIResponse[[]CourierServiceResponse]{Data: m.mapServices(items)}
}

func (m CourierModelConnector) mapServices(items []entities.CourierService) []CourierServiceResponse {
	out := make([]CourierServiceResponse, 0, len(items))
	for _, item := range items {
		out = append(out, m.ToServiceResponse(item))
	}
	return out
}

func (m CourierModelConnector) ToShipmentsResponse(items []entities.CourierShipment) sharedmodel.PaginatedResponse[CourierShipmentResponse] {
	data := make([]CourierShipmentResponse, 0, len(items))
	for _, item := range items {
		data = append(data, m.ToShipmentResponse(item))
	}
	total := len(data)
	meta := sharedmodel.NewPaginationMeta(1, total, total, sharedmodel.MaxDeliverableRows)
	return sharedmodel.PaginatedResponse[CourierShipmentResponse]{Data: data, Meta: meta}
}

func (m CourierModelConnector) ToOngoingCountsResponse(counts map[string]int) sharedmodel.APIResponse[map[string]int] {
	if counts == nil {
		counts = map[string]int{}
	}
	return sharedmodel.APIResponse[map[string]int]{Data: counts}
}
