package model

type KalogOptionResponse struct {
	Code  string `json:"code"`
	Label string `json:"label"`
}

type KalogOptionsResponse struct {
	Products       []KalogOptionResponse `json:"products"`
	Origins        []KalogOptionResponse `json:"origins"`
	Destinations   []KalogOptionResponse `json:"destinations"`
	DefaultProduct string                `json:"default_product"`
	DefaultOrigin  string                `json:"default_origin"`
	Disclaimer     string                `json:"disclaimer"`
}

type KalogRateRequest struct {
	ProductCode     string `json:"product_code,omitempty" validate:"omitempty,max=40,no_ctrl"`
	OriginCode      string `json:"origin_code,omitempty" validate:"omitempty,max=40,no_ctrl"`
	DestinationCode string `json:"destination_code" validate:"required,max=40,no_ctrl"`
	WeightKG        int    `json:"weight_kg" validate:"required,min=1,max=1000"`
}

type KalogRateResponse struct {
	Price            int64  `json:"price"`
	CourierID        string `json:"courier_id,omitempty"`
	ServiceID        string `json:"service_id,omitempty"`
	CourierCode      string `json:"courier_code"`
	ServiceCode      string `json:"service_code"`
	CourierName      string `json:"courier_name"`
	ServiceName      string `json:"service_name"`
	ProductCode      string `json:"product_code"`
	ProductLabel     string `json:"product_label"`
	OriginCode       string `json:"origin_code"`
	OriginLabel      string `json:"origin_label"`
	DestinationCode  string `json:"destination_code"`
	DestinationLabel string `json:"destination_label"`
	WeightKG         int    `json:"weight_kg"`
	Disclaimer       string `json:"disclaimer"`
}
