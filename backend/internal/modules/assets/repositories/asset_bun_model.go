package repositories

import (
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type assetUploadKeyBunModel struct {
	bun.BaseModel `bun:"table:supporting.asset_upload_keys,alias:auk"`

	ID                uuid.UUID  `bun:"id,pk,type:uuid"`
	KeyHash           string     `bun:"key_hash,notnull"`
	Purpose           string     `bun:"purpose,notnull"`
	DeclaredFileName  string     `bun:"declared_file_name,notnull"`
	DeclaredMimeType  string     `bun:"declared_mime_type,notnull"`
	DeclaredSizeBytes int64      `bun:"declared_size_bytes,notnull"`
	Status            string     `bun:"status,notnull"`
	ExpiresAt         time.Time  `bun:"expires_at,notnull"`
	UsedAt            *time.Time `bun:"used_at"`
	CreatedAt         time.Time  `bun:"created_at,notnull"`
}

type assetBunModel struct {
	bun.BaseModel `bun:"table:supporting.assets,alias:a"`

	ID              uuid.UUID  `bun:"id,pk,type:uuid"`
	Purpose         string     `bun:"purpose,notnull"`
	StorageProvider string     `bun:"storage_provider,notnull"`
	StorageKey      string     `bun:"storage_key,notnull"`
	FileName        string     `bun:"file_name,notnull"`
	OriginalNameEnc string     `bun:"original_name_enc,notnull"`
	MimeType        string     `bun:"mime_type,notnull"`
	SizeBytes       int64      `bun:"size_bytes,notnull"`
	Width           *int       `bun:"width"`
	Height          *int       `bun:"height"`
	SHA256Checksum  string     `bun:"sha256_checksum,notnull"`
	EncryptedDEK    string     `bun:"encrypted_dek,notnull"`
	KEKVersion      int16      `bun:"kek_version,notnull"`
	UploadKeyID     uuid.UUID  `bun:"upload_key_id,notnull,type:uuid"`
	CreatedAt       time.Time  `bun:"created_at,notnull"`
	UpdatedAt       time.Time  `bun:"updated_at,notnull"`
	DeletedAt       *time.Time `bun:"deleted_at,soft_delete,nullzero"`
}

type assetAccessLinkBunModel struct {
	bun.BaseModel `bun:"table:supporting.asset_access_links,alias:aal"`

	ID                  uuid.UUID  `bun:"id,pk,type:uuid"`
	AssetID             uuid.UUID  `bun:"asset_id,notnull,type:uuid"`
	TokenHash           string     `bun:"token_hash,notnull"`
	Action              string     `bun:"action,notnull"`
	ExpiresAt           time.Time  `bun:"expires_at,notnull"`
	AccessWindowSeconds int        `bun:"access_window_seconds,notnull"`
	FirstAccessedAt     *time.Time `bun:"first_accessed_at"`
	EffectiveExpiresAt  *time.Time `bun:"effective_expires_at"`
	AccessCount         int        `bun:"access_count,notnull"`
	CreatedAt           time.Time  `bun:"created_at,notnull"`
}
