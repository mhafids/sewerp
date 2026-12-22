package entities

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Encryption envelope identifiers accepted by the audit log API.
const (
	EnvelopeAlgAES256GCM    = "AES-256-GCM"
	EnvelopeKDFPBKDF2SHA256 = "PBKDF2-SHA256"
	EnvelopeKDFSessionKey   = "SESSION-KEY"
)

// Payment method type codes recorded alongside audit logs.
const (
	PaymentMethodCodeQRIS        = "QRIS"
	PaymentMethodCodeQRISInstant = "QRIS_INSTANT"
)

type AuditLog struct {
	ID                      uuid.UUID
	Domain                  string
	Event                   string
	OrderID                 string
	PaymentMethodTypeCode   string
	Amount                  *int64
	Fee                     *int64
	NetAmount               *int64
	Status                  string
	MaskedPaymentID         string
	MaskedLinkURL           string
	ActorUserID             string
	RedactedPreview         json.RawMessage
	ClientEncryptedEnvelope json.RawMessage
	ServerPayloadEnc        string
	EncryptedDEK            string
	KEKVersion              int16
	IPAddress               string
	CreatedAt               time.Time
}

type AuditLogListFilter struct {
	Page    int
	PerPage int
	Domain  string
	Event   string
	OrderID string
}
