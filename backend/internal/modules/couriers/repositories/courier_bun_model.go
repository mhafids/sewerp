package repositories

import (
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type courierBunModel struct {
	bun.BaseModel `bun:"table:fulfillment.couriers,alias:cr"`

	ID                     uuid.UUID                `bun:"id,pk,type:uuid"`
	Code                   string                   `bun:"code,notnull"`
	Name                   string                   `bun:"name,notnull"`
	Type                   string                   `bun:"type,notnull"`
	Status                 string                   `bun:"status,notnull"`
	Provider               string                   `bun:"provider,notnull"`
	ExternalCourierCode    string                   `bun:"external_courier_code,notnull"`
	LogoURL                *string                  `bun:"logo_url"`
	APIBaseURL             *string                  `bun:"api_base_url"`
	APIKeyEnc              string                   `bun:"api_key_enc,notnull"`
	APISecretEnc           string                   `bun:"api_secret_enc,notnull"`
	PICNameEnc             string                   `bun:"pic_name_enc,notnull"`
	ContactEmailEnc        string                   `bun:"contact_email_enc,notnull"`
	ContactPhoneEnc        string                   `bun:"contact_phone_enc,notnull"`
	ContactPhoneBlindIndex string                   `bun:"contact_phone_blind_index,notnull"`
	EncryptedDEK           string                   `bun:"encrypted_dek,notnull"`
	KEKVersion             int16                    `bun:"kek_version,notnull"`
	CreatedAt              time.Time                `bun:"created_at,notnull"`
	UpdatedAt              time.Time                `bun:"updated_at,notnull"`
	DeletedAt              *time.Time               `bun:"deleted_at,soft_delete,nullzero"`
	Services               []courierServiceBunModel `bun:"rel:has-many,join:id=courier_id"`
}

type courierServiceBunModel struct {
	bun.BaseModel `bun:"table:fulfillment.courier_services,alias:csrv"`

	ID                  uuid.UUID  `bun:"id,pk,type:uuid"`
	CourierID           uuid.UUID  `bun:"courier_id,notnull,type:uuid"`
	Code                string     `bun:"code,notnull"`
	Name                string     `bun:"name,notnull"`
	ServiceType         string     `bun:"service_type,notnull"`
	SLAMinDays          *int16     `bun:"sla_min_days"`
	SLAMaxDays          *int16     `bun:"sla_max_days"`
	SLALabel            string     `bun:"sla_label,notnull"`
	Status              string     `bun:"status,notnull"`
	Description         string     `bun:"description,notnull"`
	IntegrationProvider string     `bun:"integration_provider,notnull"`
	ExternalCourierCode string     `bun:"external_courier_code,notnull"`
	ExternalServiceCode string     `bun:"external_service_code,notnull"`
	ExternalStatus      string     `bun:"external_status,notnull"`
	ExternalVerifiedAt  *time.Time `bun:"external_verified_at"`
	CreatedAt           time.Time  `bun:"created_at,notnull"`
	UpdatedAt           time.Time  `bun:"updated_at,notnull"`
	DeletedAt           *time.Time `bun:"deleted_at,soft_delete,nullzero"`
}

type courierShipmentBunModel struct {
	bun.BaseModel `bun:"table:fulfillment.courier_shipments,alias:cs"`

	ID                     uuid.UUID                        `bun:"id,pk,type:uuid"`
	CourierID              *uuid.UUID                       `bun:"courier_id,type:uuid"`
	CourierCode            string                           `bun:"courier_code,scanonly"`
	CourierName            string                           `bun:"courier_name,scanonly"`
	ServiceID              *uuid.UUID                       `bun:"service_id,type:uuid"`
	ServiceCode            string                           `bun:"service_code,scanonly"`
	ServiceName            string                           `bun:"service_name,scanonly"`
	ServiceType            string                           `bun:"service_type,scanonly"`
	DeliveryMethod         string                           `bun:"delivery_method,notnull"`
	ShippingCost           int64                            `bun:"shipping_cost,notnull"`
	OrderNumber            string                           `bun:"order_number,notnull"`
	RecipientNameEnc       string                           `bun:"recipient_name_enc,notnull"`
	RecipientAddressEnc    string                           `bun:"recipient_address_enc,notnull"`
	RecipientPhoneEnc      string                           `bun:"recipient_phone_enc,notnull"`
	DestinationEnc         string                           `bun:"destination_enc,notnull"`
	TrackingNumberEnc      string                           `bun:"tracking_number_enc,notnull"`
	TrackingNumberBlindIdx string                           `bun:"tracking_number_blind_index,notnull"`
	CourierProvider        string                           `bun:"courier_provider,scanonly"`
	CourierExternalCode    string                           `bun:"courier_external_code,scanonly"`
	ServiceProvider        string                           `bun:"service_provider,scanonly"`
	ServiceExternalCode    string                           `bun:"service_external_code,scanonly"`
	ReceiptPhotosEnc       string                           `bun:"receipt_photos_enc,notnull"`
	NotesEnc               string                           `bun:"notes_enc,notnull"`
	CurrentStatus          string                           `bun:"current_status,notnull"`
	CurrentStatusAt        time.Time                        `bun:"current_status_at,notnull"`
	ShippedAt              time.Time                        `bun:"shipped_at,notnull"`
	DeliveredAt            *time.Time                       `bun:"delivered_at"`
	EncryptedDEK           string                           `bun:"encrypted_dek,notnull"`
	KEKVersion             int16                            `bun:"kek_version,notnull"`
	CreatedAt              time.Time                        `bun:"created_at,notnull"`
	UpdatedAt              time.Time                        `bun:"updated_at,notnull"`
	Packages               []courierShipmentPackageBunModel `bun:"rel:has-many,join:id=shipment_id"`
}

type courierShipmentPackageBunModel struct {
	bun.BaseModel `bun:"table:fulfillment.courier_shipment_packages,alias:csp"`

	ID                   uuid.UUID `bun:"id,pk,type:uuid"`
	ShipmentID           uuid.UUID `bun:"shipment_id,notnull,type:uuid"`
	PackageNumber        int       `bun:"package_number,notnull"`
	PackageCode          string    `bun:"package_code,notnull"`
	SubTrackingNumberEnc string    `bun:"sub_tracking_number_enc,notnull"`
	ContentsSummaryEnc   string    `bun:"contents_summary_enc,notnull"`
	Quantity             int       `bun:"quantity,notnull"`
	WeightGrams          int       `bun:"weight_grams,notnull"`
	DimensionsCm         string    `bun:"dimensions_cm,notnull"`
	CurrentStatus        string    `bun:"current_status,notnull"`
	CreatedAt            time.Time `bun:"created_at,notnull"`
	UpdatedAt            time.Time `bun:"updated_at,notnull"`
}
