package entities

import (
	"github.com/google/uuid"
)

type OrderListFilter struct {
	Page          int
	PerPage       int
	Search        string
	CustomerIDs   []uuid.UUID
	Status        string
	PaymentStatus string
	Archived      string // active | archived | all
	HasPriceList  string // all | yes | no
	SortBy        string
	SortDir       string
}

type AvailableCustomer struct {
	ID   uuid.UUID `json:"id"`
	Code string    `json:"code"`
	Name string    `json:"name"`
}
