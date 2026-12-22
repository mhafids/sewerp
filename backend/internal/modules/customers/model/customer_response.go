package model

import "time"

type CustomerAddressResponse struct {
	ID             string `json:"id"`
	Label          string `json:"label"`
	RecipientName  string `json:"recipient_name"`
	RecipientPhone string `json:"recipient_phone"`
	Street         string `json:"street"`
	City           string `json:"city"`
	Province       string `json:"province"`
	PostalCode     string `json:"postal_code"`
	IsDefault      bool   `json:"is_default"`
}

type CustomerResponse struct {
	ID        string                    `json:"id"`
	Code      string                    `json:"code"`
	Name      string                    `json:"name"`
	Phone     string                    `json:"phone"`
	Email     string                    `json:"email,omitempty"`
	Category  string                    `json:"category"`
	Status    string                    `json:"status"`
	Notes     string                    `json:"notes,omitempty"`
	Addresses []CustomerAddressResponse `json:"addresses"`
	CreatedAt time.Time                 `json:"created_at"`
	UpdatedAt time.Time                 `json:"updated_at"`
}

type CustomerLookupItem struct {
	ID       string `json:"id"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Phone    string `json:"phone"`
	Category string `json:"category"`
	Status   string `json:"status"`
}
