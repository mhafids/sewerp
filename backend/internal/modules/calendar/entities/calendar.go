package entities

import (
	"time"

	"github.com/google/uuid"
)

const (
	HolidayTypeNational = "libur_nasional"
	HolidayTypeCustom   = "custom"

	SourceSeed   = "seed"
	SourceManual = "manual"
	SourceAPI    = "rust.am"
)

type Holiday struct {
	HolidayDate time.Time
	Name        string
	Type        string
	IsActive    bool
	Source      string
	SyncedAt    *time.Time
}

type HolidayInput struct {
	Date string `json:"date"`
	Name string `json:"name"`
}

type HolidaySyncLog struct {
	ID        uuid.UUID
	Year      int
	Source    string
	Status    string
	TotalRows int
	Message   string
	SyncedAt  time.Time
}
