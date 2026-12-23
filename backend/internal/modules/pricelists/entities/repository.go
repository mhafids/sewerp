package entities

import (
	"time"

	"github.com/google/uuid"
)

type PriceListListFilter struct {
	Search      string
	CustomerIDs []uuid.UUID
	Status      string // all | active | archived
	HasUpcharge string // all | yes | no
	Page        int
	PerPage     int
	SortBy      string
	SortDir     string
}

type PriceListListResult struct {
	Records       []PriceListRecord
	TotalMatching int
}

type PriceListItemTierRecord struct {
	ID              uuid.UUID
	PriceListItemID uuid.UUID
	SortOrder       int
	MinQtyEnc       string
	UnitPriceEnc    string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type PriceListItemRecord struct {
	ID             uuid.UUID
	PriceListID    uuid.UUID
	SortOrder      int
	SKUEnc         string
	SKUBlindIndex  string
	ItemNameEnc    string
	DurationDays   int
	MinQtyEnc      string
	UnitPriceEnc   string
	DescriptionEnc string
	MockupsEnc     string
	Tiers          []PriceListItemTierRecord
	SurchargeIDs   []uuid.UUID
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type PriceListRecord struct {
	ID             uuid.UUID
	Code           string
	Name           string
	CustomerID     uuid.UUID
	CustomerName   string
	CustomerCode   string
	Status         PriceListStatus
	HasUpcharge    bool
	ItemCount      int
	DescriptionEnc string
	EncryptedDEK   string
	KEKVersion     int16
	Items          []PriceListItemRecord
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}
