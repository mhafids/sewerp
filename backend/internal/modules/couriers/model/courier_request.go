package model

import (
	"strings"

	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type UpdateCourierStatusRequest struct {
	Status string `json:"status" validate:"required,enum=couriers.courier_status"`
}

type CourierListQuery struct {
	sharedmodel.PaginationQuery
	Search     string `query:"search" validate:"omitempty,max=100,no_ctrl"`
	Type       string `query:"type" validate:"omitempty,enum=couriers.courier_type_filter"`
	Status     string `query:"status" validate:"omitempty,enum=couriers.courier_status_filter"`
	SortByVal  string `validate:"omitempty,enum=couriers.courier_sort"`
	SortDirVal string `validate:"omitempty,enum=sort_dir"`
}

func (q CourierListQuery) NormalizeAndSync() CourierListQuery {
	q.PaginationQuery = q.PaginationQuery.Normalize("updated_at")
	if q.Type == "" {
		q.Type = "all"
	}
	if q.Status == "" {
		q.Status = "all"
	}
	q.Search = strings.TrimSpace(q.Search)
	q.SortBy = strings.ToLower(strings.TrimSpace(q.SortBy))
	q.SortDir = strings.ToLower(strings.TrimSpace(q.SortDir))
	q.SortByVal = q.SortBy
	q.SortDirVal = q.SortDir

	return q
}

type CourierSearchQuery struct {
	Q      string `query:"q" validate:"omitempty,max=100,no_ctrl"`
	Search string `query:"search" validate:"omitempty,max=100,no_ctrl"`
}

func (q CourierSearchQuery) EffectiveSearch() string {
	if s := strings.TrimSpace(q.Q); s != "" {
		return s
	}
	return strings.TrimSpace(q.Search)
}

type ShipmentReceiptPhotoInput struct {
	AssetID   string `json:"asset_id" validate:"omitempty,max=64,no_ctrl"`
	FileName  string `json:"file_name" validate:"required,min=1,max=200,no_ctrl"`
	MimeType  string `json:"mime_type" validate:"required,enum=mime.webp"`
	URL       string `json:"url" validate:"required,min=1,max=500,no_ctrl"`
	SizeBytes int64  `json:"size_bytes" validate:"min=0,max=10485760"`
}

type CreateCourierServiceRequest struct {
	Code        string `json:"code" validate:"required,min=2,max=24,no_ctrl"`
	Name        string `json:"name" validate:"required,min=2,max=120,no_ctrl"`
	ServiceType string `json:"service_type" validate:"required,enum=couriers.service_type"`
	SLAMinDays  *int16 `json:"sla_min_days" validate:"omitempty,min=0,max=365"`
	SLAMaxDays  *int16 `json:"sla_max_days" validate:"omitempty,min=0,max=365"`
	SLALabel    string `json:"sla_label" validate:"omitempty,max=60,no_ctrl"`
	Status      string `json:"status" validate:"omitempty,enum=couriers.courier_status"`
	Description string `json:"description" validate:"omitempty,max=500,no_ctrl"`
}

type UpdateCourierServiceRequest struct {
	Code        string `json:"code" validate:"required,min=2,max=24,no_ctrl"`
	Name        string `json:"name" validate:"required,min=2,max=120,no_ctrl"`
	ServiceType string `json:"service_type" validate:"required,enum=couriers.service_type"`
	SLAMinDays  *int16 `json:"sla_min_days" validate:"omitempty,min=0,max=365"`
	SLAMaxDays  *int16 `json:"sla_max_days" validate:"omitempty,min=0,max=365"`
	SLALabel    string `json:"sla_label" validate:"omitempty,max=60,no_ctrl"`
	Status      string `json:"status" validate:"omitempty,enum=couriers.courier_status"`
	Description string `json:"description" validate:"omitempty,max=500,no_ctrl"`
}

type UpdateCourierServiceStatusRequest struct {
	Status string `json:"status" validate:"required,enum=couriers.courier_status"`
}

type ShipmentListQuery struct {
	sharedmodel.PaginationQuery
	OrderNumber string `query:"order_number" validate:"omitempty,max=20,no_ctrl"`
	Search      string `query:"search" validate:"omitempty,max=100,no_ctrl"`
	DateFrom    string `query:"date_from" validate:"omitempty,datetime=2006-01-02"`
	DateTo      string `query:"date_to" validate:"omitempty,datetime=2006-01-02"`
	CourierID   string `query:"courier_id" validate:"omitempty,uuidv7"`
	ServiceType string `query:"service_type" validate:"omitempty,enum=couriers.service_type_filter"`
	OngoingOnly string `query:"ongoing_only" validate:"omitempty,enum=boolean_flag"`
}

type CreateShipmentPackageInput struct {
	PackageCode       string `json:"package_code" validate:"omitempty,max=32,no_ctrl"`
	SubTrackingNumber string `json:"sub_tracking_number" validate:"omitempty,max=40,no_ctrl"`
	ContentsSummary   string `json:"contents_summary" validate:"required,min=1,max=300,no_ctrl"`
	Quantity          int    `json:"quantity" validate:"required,min=1,max=100000"`
	WeightGrams       int    `json:"weight_grams" validate:"omitempty,min=0,max=10000000"`
	DimensionsCm      string `json:"dimensions_cm" validate:"omitempty,max=40,no_ctrl"`
}

type CreateShipmentItemInput struct {
	DeliveryMethod   string                       `json:"delivery_method" validate:"required,enum=couriers.delivery_method"`
	CourierID        string                       `json:"courier_id" validate:"omitempty,uuidv7"`
	ServiceID        string                       `json:"service_id" validate:"omitempty,uuidv7"`
	TrackingNumber   string                       `json:"tracking_number" validate:"omitempty,min=4,max=40,no_ctrl"`
	ReceiptPhotos    []ShipmentReceiptPhotoInput  `json:"receipt_photos" validate:"omitempty,max=5,dive"`
	ShippingCost     int64                        `json:"shipping_cost" validate:"omitempty,min=0"`
	RecipientName    string                       `json:"recipient_name" validate:"required,min=1,max=200,no_ctrl"`
	RecipientAddress string                       `json:"recipient_address" validate:"omitempty,max=500,no_ctrl"`
	RecipientPhone   string                       `json:"recipient_phone" validate:"omitempty,max=30,no_ctrl"`
	Destination      string                       `json:"destination" validate:"required,min=1,max=200,no_ctrl"`
	Notes            string                       `json:"notes" validate:"omitempty,max=500,no_ctrl"`
	Packages         []CreateShipmentPackageInput `json:"packages" validate:"required,min=1,dive"`
}

type CreateShipmentsBatchRequest struct {
	OrderNumber string                    `json:"order_number" validate:"required,min=10,max=16,no_ctrl"`
	Shipments   []CreateShipmentItemInput `json:"shipments" validate:"required,min=1,dive"`
}

type UpdateShipmentStatusRequest struct {
	Status string `json:"status" validate:"required,enum=couriers.shipment_status"`
}

type UpdatePackageStatusRequest struct {
	Status string `json:"status" validate:"required,enum=couriers.shipment_status"`
}

type UpdateShipmentReceiptRequest struct {
	TrackingNumber string                      `json:"tracking_number" validate:"omitempty,min=4,max=40,no_ctrl"`
	ReceiptPhotos  []ShipmentReceiptPhotoInput `json:"receipt_photos" validate:"required,max=5,dive"`
}
