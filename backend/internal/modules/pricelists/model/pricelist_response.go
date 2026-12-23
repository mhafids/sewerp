package model

import "time"

type PriceListMockupResponse struct {
	AssetID   string `json:"asset_id,omitempty"`
	FileName  string `json:"file_name"`
	MimeType  string `json:"mime_type"`
	URL       string `json:"url"`
	SizeBytes int64  `json:"size_bytes"`
}

type SurchargeSummaryResponse struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Scope  string `json:"scope"`
	Amount int64  `json:"amount"`
	Status string `json:"status"`
}

type PriceListDetailItemTierResponse struct {
	ID        string `json:"id"`
	MinQty    int    `json:"min_qty"`
	UnitPrice int64  `json:"unit_price"`
}

type PriceListDetailItemResponse struct {
	ID           string                            `json:"id"`
	SKU          string                            `json:"sku"`
	ItemName     string                            `json:"item_name"`
	DurationDays int                               `json:"duration_days"`
	Tiers        []PriceListDetailItemTierResponse `json:"tiers"`
	MinQty       int                               `json:"min_qty"`
	UnitPrice    int64                             `json:"unit_price"`
	Description  string                            `json:"description"`
	Mockups      []PriceListMockupResponse         `json:"mockups"`
	SurchargeIDs []string                          `json:"surcharge_ids"`
	Surcharges   []SurchargeSummaryResponse        `json:"surcharges,omitempty"`
}

type PriceListResponse struct {
	ID           string                        `json:"id"`
	Code         string                        `json:"code"`
	Name         string                        `json:"name"`
	CustomerID   string                        `json:"customer_id"`
	CustomerName string                        `json:"customer_name"`
	CustomerCode string                        `json:"customer_code"`
	Description  string                        `json:"description,omitempty"`
	Status       string                        `json:"status"`
	Items        []PriceListDetailItemResponse `json:"items"`
	CreatedAt    time.Time                     `json:"created_at"`
	UpdatedAt    time.Time                     `json:"updated_at"`
}

type PriceListLookupItem struct {
	ID           string `json:"id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	CustomerID   string `json:"customer_id"`
	CustomerName string `json:"customer_name"`
	Status       string `json:"status"`
	ItemCount    int    `json:"item_count"`
}

type AvailableCustomerResponse struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}
