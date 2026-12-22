package entities

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrUploadKeyInvalid         = errors.New("upload key is missing, expired, or already used")
	ErrMetadataSpoofed          = errors.New("uploaded file bytes do not match declared metadata")
	ErrChecksumMismatch         = errors.New("asset SHA-256 checksum verification failed")
	ErrAccessLinkExpired        = errors.New("asset access link is invalid or expired")
	ErrAccessLinkActionMismatch = errors.New("asset access link action does not match requested operation")
)

type AssetPurpose string

const (
	PurposePriceListMockup AssetPurpose = "price_list_mockup"
	PurposeDesign          AssetPurpose = "design"
	PurposePaymentProof    AssetPurpose = "payment_proof"
	PurposeQCDefect        AssetPurpose = "qc_defect"
	PurposeShipmentReceipt AssetPurpose = "shipment_receipt"
)

type AccessAction string

const (
	ActionView     AccessAction = "view"
	ActionDownload AccessAction = "download"
)

type UploadKey struct {
	ID                uuid.UUID
	KeyHash           string
	RawKey            string // returned only at creation time
	Purpose           AssetPurpose
	DeclaredFileName  string
	DeclaredMimeType  string
	DeclaredSizeBytes int64
	Status            string
	ExpiresAt         time.Time
	UsedAt            *time.Time
	CreatedAt         time.Time
}

type Asset struct {
	ID              uuid.UUID
	Purpose         AssetPurpose
	StorageProvider string
	StorageKey      string
	FileName        string
	OriginalName    string
	MimeType        string
	SizeBytes       int64
	Width           *int
	Height          *int
	SHA256Checksum  string
	UploadKeyID     uuid.UUID
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type AssetAccessLink struct {
	ID                  uuid.UUID
	AssetID             uuid.UUID
	TokenHash           string
	RawToken            string // returned only at issuance time
	Action              AccessAction
	ExpiresAt           time.Time
	AccessWindowSeconds int
	FirstAccessedAt     *time.Time
	EffectiveExpiresAt  *time.Time
	AccessCount         int
	CreatedAt           time.Time
}
