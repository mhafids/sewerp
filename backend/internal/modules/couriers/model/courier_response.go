package model

import "time"

// CourierServiceResponse represents a delivery service package offered by a courier.
type CourierServiceResponse struct {
	ID                  string     `json:"id"`
	CourierID           string     `json:"courier_id"`
	Code                string     `json:"code"`
	Name                string     `json:"name"`
	ServiceType         string     `json:"service_type"`
	SLAMinDays          *int16     `json:"sla_min_days,omitempty"`
	SLAMaxDays          *int16     `json:"sla_max_days,omitempty"`
	SLALabel            string     `json:"sla_label,omitempty"`
	Status              string     `json:"status"`
	Description         string     `json:"description,omitempty"`
	IntegrationProvider string     `json:"integration_provider,omitempty"`
	ExternalCourierCode string     `json:"external_courier_code,omitempty"`
	ExternalServiceCode string     `json:"external_service_code,omitempty"`
	ExternalStatus      string     `json:"external_status,omitempty"`
	ExternalVerifiedAt  *time.Time `json:"external_verified_at,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

// CourierResponse is the list-row shape expected by the frontend Courier interface.
type CourierResponse struct {
	ID                  string                   `json:"id"`
	Code                string                   `json:"code"`
	Name                string                   `json:"name"`
	LogoURL             string                   `json:"logo_url,omitempty"`
	Type                string                   `json:"type"`
	Status              string                   `json:"status"`
	Provider            string                   `json:"provider,omitempty"`
	ExternalCourierCode string                   `json:"external_courier_code,omitempty"`
	Services            []CourierServiceResponse `json:"services,omitempty"`
	UpdatedAt           time.Time                `json:"updated_at"`
}

// CourierDetailResponse is the view-only detail shape (never exposes credentials).
type CourierDetailResponse struct {
	ID                  string                      `json:"id"`
	Code                string                      `json:"code"`
	Name                string                      `json:"name"`
	LogoURL             string                      `json:"logo_url,omitempty"`
	Type                string                      `json:"type"`
	Status              string                      `json:"status"`
	Provider            string                      `json:"provider,omitempty"`
	ExternalCourierCode string                      `json:"external_courier_code,omitempty"`
	Services            []CourierServiceResponse    `json:"services,omitempty"`
	Contact             *CourierContactResponse     `json:"contact,omitempty"`
	Integration         *CourierIntegrationResponse `json:"integration,omitempty"`
	CreatedAt           time.Time                   `json:"created_at"`
	UpdatedAt           time.Time                   `json:"updated_at"`
}

type CourierContactResponse struct {
	PICName string `json:"pic_name,omitempty"`
	Email   string `json:"email,omitempty"`
	Phone   string `json:"phone,omitempty"`
}

// CourierIntegrationResponse exposes only non-secret integration metadata.
type CourierIntegrationResponse struct {
	APIBaseURL   string `json:"api_base_url,omitempty"`
	HasAPIKey    bool   `json:"has_api_key"`
	HasAPISecret bool   `json:"has_api_secret"`
}

type CourierLookupItem struct {
	ID                  string                   `json:"id"`
	Code                string                   `json:"code"`
	Name                string                   `json:"name"`
	LogoURL             string                   `json:"logo_url,omitempty"`
	Type                string                   `json:"type"`
	Status              string                   `json:"status"`
	Provider            string                   `json:"provider,omitempty"`
	ExternalCourierCode string                   `json:"external_courier_code,omitempty"`
	Services            []CourierServiceResponse `json:"services,omitempty"`
	UpdatedAt           time.Time                `json:"updated_at"`
}

type CourierShipmentPackageResponse struct {
	ID                string    `json:"id"`
	ShipmentID        string    `json:"shipment_id"`
	PackageNumber     int       `json:"package_number"`
	PackageCode       string    `json:"package_code,omitempty"`
	SubTrackingNumber string    `json:"sub_tracking_number,omitempty"`
	ContentsSummary   string    `json:"contents_summary"`
	Quantity          int       `json:"quantity"`
	WeightGrams       int       `json:"weight_grams"`
	DimensionsCm      string    `json:"dimensions_cm,omitempty"`
	CurrentStatus     string    `json:"current_status"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type ShipmentReceiptPhotoResponse struct {
	AssetID   string `json:"asset_id,omitempty"`
	FileName  string `json:"file_name"`
	MimeType  string `json:"mime_type"`
	URL       string `json:"url"`
	SizeBytes int64  `json:"size_bytes"`
}

type CourierShipmentResponse struct {
	ID                string                           `json:"id"`
	CourierID         string                           `json:"courier_id,omitempty"`
	CourierCode       string                           `json:"courier_code,omitempty"`
	CourierName       string                           `json:"courier_name,omitempty"`
	ServiceID         string                           `json:"service_id,omitempty"`
	ServiceCode       string                           `json:"service_code,omitempty"`
	ServiceName       string                           `json:"service_name,omitempty"`
	ServiceType       string                           `json:"service_type,omitempty"`
	DeliveryMethod    string                           `json:"delivery_method"`
	ShippingCost      int64                            `json:"shipping_cost"`
	OrderNumber       string                           `json:"order_number"`
	RecipientName     string                           `json:"recipient_name"`
	RecipientAddress  string                           `json:"recipient_address,omitempty"`
	RecipientPhone    string                           `json:"recipient_phone,omitempty"`
	Destination       string                           `json:"destination"`
	TrackingNumber    string                           `json:"tracking_number,omitempty"`
	TrackingAvailable bool                             `json:"tracking_available"`
	ReceiptPhotos     []ShipmentReceiptPhotoResponse   `json:"receipt_photos"`
	Notes             string                           `json:"notes,omitempty"`
	CurrentStatus     string                           `json:"current_status"`
	CurrentStatusAt   time.Time                        `json:"current_status_at"`
	ShippedAt         time.Time                        `json:"shipped_at"`
	Packages          []CourierShipmentPackageResponse `json:"packages,omitempty"`
}
