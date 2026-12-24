package model

import "time"

type BiteshipStatusResponse struct {
	Configured     bool   `json:"configured"`
	Mode           string `json:"mode"`
	BaseURL        string `json:"base_url,omitempty"`
	WebhookReady   bool   `json:"webhook_ready"`
	MaxActiveLocal int    `json:"max_active_couriers"`
}

type BiteshipOriginSettingsRequest struct {
	OriginContactName  string   `json:"origin_contact_name" validate:"required,min=2,max=150,no_ctrl"`
	OriginContactPhone string   `json:"origin_contact_phone" validate:"required,min=6,max=30,no_ctrl"`
	OriginContactEmail string   `json:"origin_contact_email,omitempty" validate:"omitempty,email,max=150"`
	OriginAddress      string   `json:"origin_address" validate:"required,min=5,max=500,no_ctrl"`
	OriginNote         string   `json:"origin_note,omitempty" validate:"omitempty,max=300,no_ctrl"`
	OriginPostalCode   int      `json:"origin_postal_code" validate:"required,min=10000,max=99999"`
	OriginAreaID       string   `json:"origin_area_id,omitempty" validate:"omitempty,max=80,no_ctrl"`
	OriginLatitude     *float64 `json:"origin_latitude,omitempty"`
	OriginLongitude    *float64 `json:"origin_longitude,omitempty"`
}

type BiteshipOriginSettingsResponse struct {
	OriginContactName  string     `json:"origin_contact_name"`
	OriginContactPhone string     `json:"origin_contact_phone"`
	OriginContactEmail string     `json:"origin_contact_email,omitempty"`
	OriginAddress      string     `json:"origin_address"`
	OriginNote         string     `json:"origin_note,omitempty"`
	OriginPostalCode   int        `json:"origin_postal_code"`
	OriginAreaID       string     `json:"origin_area_id,omitempty"`
	OriginLatitude     *float64   `json:"origin_latitude,omitempty"`
	OriginLongitude    *float64   `json:"origin_longitude,omitempty"`
	UpdatedAt          *time.Time `json:"updated_at,omitempty"`
}

type BiteshipAreaResponse struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	PostalCode int    `json:"postal_code"`
}

type BiteshipRateItemInput struct {
	Name     string `json:"name" validate:"required,min=1,max=150,no_ctrl"`
	Quantity int    `json:"quantity" validate:"required,min=1,max=100000"`
	Value    int64  `json:"value" validate:"min=0,max=1000000000"`
}

type BiteshipRateRequest struct {
	OrderID               string                  `json:"order_id,omitempty" validate:"omitempty,uuidv7"`
	DestinationPostalCode int                     `json:"destination_postal_code" validate:"required,min=10000,max=99999"`
	DestinationAreaID     string                  `json:"destination_area_id,omitempty" validate:"omitempty,max=80,no_ctrl"`
	DestinationLatitude   *float64                `json:"destination_latitude,omitempty"`
	DestinationLongitude  *float64                `json:"destination_longitude,omitempty"`
	WeightGrams           *int                    `json:"weight_grams,omitempty" validate:"omitempty,min=100,max=10000000"`
	LengthCm              *int                    `json:"length_cm,omitempty" validate:"omitempty,min=1,max=500"`
	WidthCm               *int                    `json:"width_cm,omitempty" validate:"omitempty,min=1,max=500"`
	HeightCm              *int                    `json:"height_cm,omitempty" validate:"omitempty,min=1,max=500"`
	Items                 []BiteshipRateItemInput `json:"items" validate:"required,min=1,max=100,dive"`
	ServiceIDs            []string                `json:"service_ids,omitempty" validate:"omitempty,max=50,dive,uuidv7"`
}

type BiteshipRateOptionResponse struct {
	QuoteID                    string   `json:"quote_id"`
	CourierID                  string   `json:"courier_id"`
	ServiceID                  string   `json:"service_id"`
	CourierCode                string   `json:"courier_code"`
	ServiceCode                string   `json:"service_code"`
	CourierName                string   `json:"courier_name"`
	ServiceName                string   `json:"service_name"`
	Description                string   `json:"description,omitempty"`
	Duration                   string   `json:"duration,omitempty"`
	Price                      int64    `json:"price"`
	ShippingFee                int64    `json:"shipping_fee,omitempty"`
	ServiceType                string   `json:"service_type,omitempty"`
	AvailableForInsurance      bool     `json:"available_for_insurance"`
	AvailableForCashOnDelivery bool     `json:"available_for_cash_on_delivery"`
	AvailableCollectionMethod  []string `json:"available_collection_method,omitempty"`
}

type BiteshipRateQuoteResponse struct {
	QuoteID              string                       `json:"quote_id"`
	ExpiresAt            time.Time                    `json:"expires_at"`
	EstimatedWeightGrams int                          `json:"estimated_weight_grams"`
	WeightSource         string                       `json:"weight_source"`
	LengthCm             int                          `json:"length_cm"`
	WidthCm              int                          `json:"width_cm"`
	HeightCm             int                          `json:"height_cm"`
	Disclaimer           string                       `json:"disclaimer"`
	Pricing              []BiteshipRateOptionResponse `json:"pricing"`
}

type BiteshipCreateOrderRequest struct {
	QuoteID                 string   `json:"quote_id" validate:"required,uuidv7"`
	OrderID                 string   `json:"order_id,omitempty" validate:"omitempty,uuidv7"`
	CourierCode             string   `json:"courier_code" validate:"required,max=60,no_ctrl"`
	ServiceCode             string   `json:"service_code" validate:"required,max=60,no_ctrl"`
	DestinationContactName  string   `json:"destination_contact_name" validate:"required,min=2,max=150,no_ctrl"`
	DestinationContactPhone string   `json:"destination_contact_phone" validate:"required,min=6,max=30,no_ctrl"`
	DestinationContactEmail string   `json:"destination_contact_email,omitempty" validate:"omitempty,email,max=150"`
	DestinationAddress      string   `json:"destination_address" validate:"required,min=5,max=500,no_ctrl"`
	DestinationNote         string   `json:"destination_note,omitempty" validate:"omitempty,max=300,no_ctrl"`
	DestinationPostalCode   int      `json:"destination_postal_code" validate:"required,min=10000,max=99999"`
	DestinationAreaID       string   `json:"destination_area_id,omitempty" validate:"omitempty,max=80,no_ctrl"`
	DestinationLatitude     *float64 `json:"destination_latitude,omitempty"`
	DestinationLongitude    *float64 `json:"destination_longitude,omitempty"`
	CourierInsurance        int64    `json:"courier_insurance,omitempty" validate:"omitempty,min=0"`
	DeliveryType            string   `json:"delivery_type,omitempty" validate:"omitempty,enum=couriers.biteship_delivery_type"`
	DeliveryDate            string   `json:"delivery_date,omitempty" validate:"omitempty,datetime=2006-01-02"`
	DeliveryTime            string   `json:"delivery_time,omitempty" validate:"omitempty,datetime=15:04"`
	OrderNote               string   `json:"order_note,omitempty" validate:"omitempty,max=500,no_ctrl"`
}

type BiteshipCreateOrderResponse struct {
	ID              string `json:"id"`
	BiteshipOrderID string `json:"biteship_order_id"`
	TrackingID      string `json:"tracking_id"`
	WaybillID       string `json:"waybill_id"`
	Status          string `json:"status"`
	Price           int64  `json:"price"`
	CourierCode     string `json:"courier_code"`
	ServiceCode     string `json:"service_code"`
	ReferenceID     string `json:"reference_id"`
}

type BiteshipCancelOrderRequest struct {
	ReasonCode string `json:"reason_code" validate:"required,enum=couriers.biteship_cancel_reason"`
	Reason     string `json:"reason,omitempty" validate:"omitempty,max=300,no_ctrl"`
}

type BiteshipTrackingEventResponse struct {
	Status    string `json:"status"`
	Note      string `json:"note"`
	UpdatedAt string `json:"updated_at"`
}

type BiteshipTrackingResponse struct {
	WaybillID         string                          `json:"waybill_id"`
	Status            string                          `json:"status"`
	CourierCode       string                          `json:"courier_code"`
	TrackingID        string                          `json:"tracking_id,omitempty"`
	Link              string                          `json:"link,omitempty"`
	DriverName        string                          `json:"driver_name,omitempty"`
	DriverPhone       string                          `json:"driver_phone,omitempty"`
	DriverPhotoURL    string                          `json:"driver_photo_url,omitempty"`
	DriverPlateNumber string                          `json:"driver_plate_number,omitempty"`
	History           []BiteshipTrackingEventResponse `json:"history"`
	UpdatedAt         string                          `json:"updated_at,omitempty"`
	Source            string                          `json:"source,omitempty"`
}

type BiteshipServiceStatusRequest struct {
	Status string `json:"status" validate:"required,enum=couriers.biteship_service_status"`
}
