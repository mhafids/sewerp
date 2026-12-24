package entities

import (
	"time"

	"github.com/google/uuid"
)

// CourierListFilter is the filter/sort/pagination input for the courier list endpoint.
type CourierListFilter struct {
	Search  string
	Type    string // all | regular | economy | next_day | same_day | instant | cargo | rail
	Status  string // all | active | inactive
	Page    int
	PerPage int
	SortBy  string
	SortDir string
}

// ShipmentListFilter is the filter/pagination input for the global shipments list endpoint.
type ShipmentListFilter struct {
	OrderNumber string
	Search      string
	DateFrom    *time.Time
	DateTo      *time.Time
	CourierID   *uuid.UUID
	ServiceType string
	OngoingOnly bool
	Page        int
	PerPage     int
}

type ShipmentListResult struct {
	Records       []CourierShipmentRecord
	TotalMatching int
}

type CourierListResult struct {
	Records       []CourierRecord
	TotalMatching int
}

// CourierRecord is the raw (encrypted-at-rest) courier row.
type CourierRecord struct {
	ID                     uuid.UUID
	Code                   string
	Name                   string
	Type                   CourierType
	Status                 CourierStatus
	Provider               string
	ExternalCourierCode    string
	LogoURL                *string
	APIBaseURL             *string
	APIKeyEnc              string
	APISecretEnc           string
	PICNameEnc             string
	ContactEmailEnc        string
	ContactPhoneEnc        string
	ContactPhoneBlindIndex string
	EncryptedDEK           string
	KEKVersion             int16
	Services               []CourierServiceRecord
	CreatedAt              time.Time
	UpdatedAt              time.Time
	DeletedAt              *time.Time
}

// CourierServiceRecord is the courier service tier row.
type CourierServiceRecord struct {
	ID                  uuid.UUID
	CourierID           uuid.UUID
	Code                string
	Name                string
	ServiceType         CourierServiceType
	SLAMinDays          *int16
	SLAMaxDays          *int16
	SLALabel            string
	Status              CourierStatus
	Description         string
	IntegrationProvider string
	ExternalCourierCode string
	ExternalServiceCode string
	ExternalStatus      string
	ExternalVerifiedAt  *time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
	DeletedAt           *time.Time
}

// CourierShipmentRecord is the raw (encrypted-at-rest) shipment row with its parent courier & service info.
type CourierShipmentRecord struct {
	ID                     uuid.UUID
	CourierID              *uuid.UUID
	CourierCode            string
	CourierName            string
	ServiceID              *uuid.UUID
	ServiceCode            string
	ServiceName            string
	ServiceType            CourierServiceType
	DeliveryMethod         DeliveryMethod
	ShippingCost           int64
	OrderNumber            string
	RecipientNameEnc       string
	RecipientAddressEnc    string
	RecipientPhoneEnc      string
	DestinationEnc         string
	TrackingNumberEnc      string
	TrackingNumberBlindIdx string
	CourierProvider        string
	CourierExternalCode    string
	ServiceProvider        string
	ServiceExternalCode    string
	ReceiptPhotosEnc       string
	NotesEnc               string
	CurrentStatus          ShipmentStatus
	CurrentStatusAt        time.Time
	ShippedAt              time.Time
	EncryptedDEK           string
	KEKVersion             int16
	Packages               []CourierShipmentPackageRecord
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

// CourierShipmentPackageRecord is the raw (encrypted-at-rest) package/koli row.
type CourierShipmentPackageRecord struct {
	ID                   uuid.UUID
	ShipmentID           uuid.UUID
	PackageNumber        int
	PackageCode          string
	SubTrackingNumberEnc string
	ContentsSummaryEnc   string
	Quantity             int
	WeightGrams          int
	DimensionsCm         string
	CurrentStatus        ShipmentStatus
	CreatedAt            time.Time
	UpdatedAt            time.Time
}
