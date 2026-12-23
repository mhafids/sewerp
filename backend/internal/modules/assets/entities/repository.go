package entities

import (
	"time"

	"github.com/google/uuid"
)

type AssetListFilter struct {
	Search          string
	Purpose         string
	MimeType        string
	StorageProvider string
	Page            int
	PerPage         int
	SortBy          string
	SortDir         string
}

type AssetListResult struct {
	Records       []AssetRecord
	TotalMatching int
}

type AssetRecord struct {
	ID              uuid.UUID
	Purpose         AssetPurpose
	StorageProvider string
	StorageKey      string
	FileName        string
	OriginalNameEnc string
	MimeType        string
	SizeBytes       int64
	Width           *int
	Height          *int
	SHA256Checksum  string
	EncryptedDEK    string
	KEKVersion      int16
	UploadKeyID     uuid.UUID
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       *time.Time
}
