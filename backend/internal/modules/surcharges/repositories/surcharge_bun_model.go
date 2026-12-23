package repositories

import (
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type surchargeBunModel struct {
	bun.BaseModel `bun:"table:crm.surcharges,alias:s"`

	ID             uuid.UUID  `bun:"id,pk,type:uuid"`
	Name           string     `bun:"name,notnull"`
	Scope          string     `bun:"scope,notnull"`
	Status         string     `bun:"status,notnull"`
	AmountEnc      string     `bun:"amount_enc,notnull"`
	DurationDays   *int       `bun:"duration_days"`
	DescriptionEnc *string    `bun:"description_enc"`
	EncryptedDEK   string     `bun:"encrypted_dek,notnull"`
	KEKVersion     int16      `bun:"kek_version,notnull"`
	CreatedAt      time.Time  `bun:"created_at,notnull"`
	UpdatedAt      time.Time  `bun:"updated_at,notnull"`
	DeletedAt      *time.Time `bun:"deleted_at,soft_delete,nullzero"`
}
