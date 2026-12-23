package entities

import (
	"time"

	"github.com/google/uuid"
)

type SurchargeScope string

const (
	ScopePerSize  SurchargeScope = "per_size"
	ScopePerOrder SurchargeScope = "per_order"
	ScopePerItem  SurchargeScope = "per_item"
)

type SurchargeStatus string

const (
	StatusActive   SurchargeStatus = "active"
	StatusArchived SurchargeStatus = "archived"
)

type Surcharge struct {
	ID           uuid.UUID
	Name         string
	Scope        SurchargeScope
	Amount       int64
	DurationDays *int
	Description  string
	Status       SurchargeStatus
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
