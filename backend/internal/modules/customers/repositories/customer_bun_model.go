package repositories

import (
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type customerBunModel struct {
	bun.BaseModel `bun:"table:crm.customers,alias:c"`

	ID              uuid.UUID                 `bun:"id,pk,type:uuid"`
	Code            string                    `bun:"code,notnull"`
	Name            string                    `bun:"name,notnull"`
	Category        string                    `bun:"category,notnull"`
	Status          string                    `bun:"status,notnull"`
	PhoneEnc        string                    `bun:"phone_enc,notnull"`
	EmailEnc        *string                   `bun:"email_enc"`
	NotesEnc        *string                   `bun:"notes_enc"`
	PhoneBlindIndex string                    `bun:"phone_blind_index,notnull"`
	EncryptedDEK    string                    `bun:"encrypted_dek,notnull"`
	KEKVersion      int16                     `bun:"kek_version,notnull"`
	AddressCount    int                       `bun:"address_count,notnull"`
	CreatedAt       time.Time                 `bun:"created_at,notnull"`
	UpdatedAt       time.Time                 `bun:"updated_at,notnull"`
	DeletedAt       *time.Time                `bun:"deleted_at,soft_delete,nullzero"`
	Addresses       []customerAddressBunModel `bun:"rel:has-many,join:id=customer_id"`
}

type customerAddressBunModel struct {
	bun.BaseModel `bun:"table:crm.customer_addresses,alias:ca"`

	ID                uuid.UUID `bun:"id,pk,type:uuid"`
	CustomerID        uuid.UUID `bun:"customer_id,notnull,type:uuid"`
	LabelEnc          string    `bun:"label_enc,notnull"`
	RecipientNameEnc  string    `bun:"recipient_name_enc,notnull"`
	RecipientPhoneEnc string    `bun:"recipient_phone_enc,notnull"`
	StreetEnc         string    `bun:"street_enc,notnull"`
	CityEnc           string    `bun:"city_enc,notnull"`
	ProvinceEnc       string    `bun:"province_enc,notnull"`
	PostalCodeEnc     string    `bun:"postal_code_enc,notnull"`
	IsDefault         bool      `bun:"is_default,notnull"`
	CreatedAt         time.Time `bun:"created_at,notnull"`
	UpdatedAt         time.Time `bun:"updated_at,notnull"`
}

type idempotencyBunModel struct {
	bun.BaseModel `bun:"table:supporting.idempotency_keys,alias:ik"`

	Key            uuid.UUID `bun:"idempotency_key,pk,type:uuid"`
	Method         string    `bun:"method,notnull"`
	Path           string    `bun:"path,notnull"`
	RequestHash    []byte    `bun:"request_hash,notnull"`
	Status         string    `bun:"status,notnull"`
	ResponseStatus int       `bun:"response_status"`
	ResponseBody   []byte    `bun:"response_body,type:jsonb"`
	ExpiresAt      time.Time `bun:"expires_at,notnull"`
	CreatedAt      time.Time `bun:"created_at,notnull"`
}
