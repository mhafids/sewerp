package model

// ShippingRateRequest is the merged Cek Ongkir request accepted by the
// shipping aggregator. Biteship uses the destination postal code/area and
// KALOG uses the destination city/product codes.
type ShippingRateRequest struct {
	WeightGrams           int      `json:"weight_grams" validate:"required,min=100,max=10000000"`
	LengthCm              *int     `json:"length_cm,omitempty" validate:"omitempty,min=1,max=500"`
	WidthCm               *int     `json:"width_cm,omitempty" validate:"omitempty,min=1,max=500"`
	HeightCm              *int     `json:"height_cm,omitempty" validate:"omitempty,min=1,max=500"`
	ItemValue             int64    `json:"item_value,omitempty" validate:"omitempty,min=0,max=1000000000"`
	DestinationPostalCode *int     `json:"destination_postal_code,omitempty" validate:"omitempty,min=10000,max=99999"`
	DestinationAreaID     string   `json:"destination_area_id,omitempty" validate:"omitempty,max=80,no_ctrl"`
	DestinationLatitude   *float64 `json:"destination_latitude,omitempty"`
	DestinationLongitude  *float64 `json:"destination_longitude,omitempty"`
	KalogDestinationCode  string   `json:"kalog_destination_code,omitempty" validate:"omitempty,max=40,no_ctrl"`
	KalogProductCode      string   `json:"kalog_product_code,omitempty" validate:"omitempty,max=40,no_ctrl"`
	KalogOriginCode       string   `json:"kalog_origin_code,omitempty" validate:"omitempty,max=40,no_ctrl"`
	ServiceIDs            []string `json:"service_ids,omitempty" validate:"omitempty,max=50,dive,uuidv7"`
}

type ShippingRateItemResponse struct {
	Provider      string `json:"provider"`
	ProviderLabel string `json:"provider_label"`
	QuoteID       string `json:"quote_id,omitempty"`
	CourierID     string `json:"courier_id,omitempty"`
	ServiceID     string `json:"service_id,omitempty"`
	CourierCode   string `json:"courier_code"`
	ServiceCode   string `json:"service_code"`
	CourierName   string `json:"courier_name"`
	ServiceName   string `json:"service_name"`
	Description   string `json:"description,omitempty"`
	Duration      string `json:"duration,omitempty"`
	Price         int64  `json:"price"`
	ServiceType   string `json:"service_type,omitempty"`
	ProductCode   string `json:"product_code,omitempty"`
	ProductLabel  string `json:"product_label,omitempty"`
	WeightKG      int    `json:"weight_kg,omitempty"`
	Disclaimer    string `json:"disclaimer,omitempty"`
}

type ShippingRateProviderError struct {
	Provider      string `json:"provider"`
	ProviderLabel string `json:"provider_label"`
	Message       string `json:"message"`
}

type ShippingRatesResponse struct {
	Items          []ShippingRateItemResponse  `json:"items"`
	ProviderErrors []ShippingRateProviderError `json:"provider_errors"`
}

type ShippingTrackingRequest struct {
	TrackingNumber string `json:"tracking_number" validate:"required,min=1,max=100,no_ctrl"`
	CourierID      string `json:"courier_id,omitempty" validate:"omitempty,uuidv7"`
}
