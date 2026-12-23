package entities

import (
	"time"

	"github.com/google/uuid"
)

type SurchargeListFilter struct {
	Search  string
	Scope   string // all | per_size | per_order | per_item
	Status  string // all | active | archived
	Page    int
	PerPage int
	SortBy  string
	SortDir string
}

type SurchargeListResult struct {
	Records       []SurchargeRecord
	TotalMatching int
}

// SurchargeRecord is the encrypted persistence representation exchanged between usecases and repositories.
type SurchargeRecord struct {
	ID             uuid.UUID
	Name           string
	Scope          SurchargeScope
	Status         SurchargeStatus
	AmountEnc      string
	DurationDays   *int
	DescriptionEnc string
	EncryptedDEK   string
	KEKVersion     int16
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}
