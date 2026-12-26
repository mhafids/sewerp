package entities

import (
	"time"

	"github.com/google/uuid"
)

type BiteshipQuoteRecord struct {
	ID              uuid.UUID
	OrderID         *uuid.UUID
	RequestEnc      string
	ResponseEnc     string
	PricingEnc      string
	ExpiresAt       time.Time
	CreatedByUserID *uuid.UUID
	EncryptedDEK    string
	KEKVersion      int16
	CreatedAt       time.Time
}

type BiteshipOrderRecord struct {
	ID                   uuid.UUID
	OrderID              *uuid.UUID
	ShipmentID           *uuid.UUID
	ReferenceID          string
	BiteshipOrderIDEnc   string
	BiteshipOrderIDBlind string
	TrackingIDEnc        string
	TrackingIDBlind      string
	WaybillIDEnc         string
	WaybillIDBlind       string
	StatusEnc            string
	PayloadEnc           string
	TrackingPayloadEnc   string
	TrackingUpdatedAt    *time.Time
	CancelledAt          *time.Time
	EncryptedDEK         string
	KEKVersion           int16
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

type BiteshipWebhookRecord struct {
	ID              uuid.UUID
	DeliveryIDBlind string
	PayloadEnc      string
	ResultEnc       string
	EncryptedDEK    string
	KEKVersion      int16
	CreatedAt       time.Time
}
