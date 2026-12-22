package entities

import (
	"time"

	"github.com/google/uuid"
)

type AddressFilter string

const (
	AddressFilterAll    AddressFilter = "all"
	AddressFilterMulti  AddressFilter = "multi"
	AddressFilterSingle AddressFilter = "single"
)

type CustomerListFilter struct {
	Search      string
	Status      string // all | active | archived | blacklisted
	Category    string // all | b2b | community | retail
	AddressType string // all | multi | single
	Page        int
	PerPage     int
	SortBy      string
	SortDir     string
}

type CustomerListResult struct {
	Records       []CustomerRecord
	TotalMatching int
}

// CustomerRecord is the encrypted persistence representation exchanged between usecases and repositories.
type CustomerRecord struct {
	ID              uuid.UUID
	Code            string
	Name            string
	Category        CustomerCategory
	Status          CustomerStatus
	PhoneEnc        string
	EmailEnc        string
	NotesEnc        string
	PhoneBlindIndex string
	EncryptedDEK    string
	KEKVersion      int16
	AddressCount    int
	Addresses       []CustomerAddressRecord
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       *time.Time
}

type CustomerAddressRecord struct {
	ID                uuid.UUID
	CustomerID        uuid.UUID
	LabelEnc          string
	RecipientNameEnc  string
	RecipientPhoneEnc string
	StreetEnc         string
	CityEnc           string
	ProvinceEnc       string
	PostalCodeEnc     string
	IsDefault         bool
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type IdempotencyRecord struct {
	Key            uuid.UUID
	Method         string
	Path           string
	RequestHash    []byte
	Status         string // processing | completed
	ResponseStatus int
	ResponseBody   []byte
	ExpiresAt      time.Time
	CreatedAt      time.Time
}
