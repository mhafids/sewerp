package model

import "time"

type UploadKeyResponse struct {
	ID                string    `json:"id"`
	UploadKey         string    `json:"upload_key"`
	Purpose           string    `json:"purpose"`
	DeclaredFileName  string    `json:"declared_file_name"`
	DeclaredMimeType  string    `json:"declared_mime_type"`
	DeclaredSizeBytes int64     `json:"declared_size_bytes"`
	ExpiresAt         time.Time `json:"expires_at"`
}

type AssetResponse struct {
	ID              string    `json:"id"`
	Purpose         string    `json:"purpose"`
	StorageProvider string    `json:"storage_provider"`
	FileName        string    `json:"file_name"`
	OriginalName    string    `json:"original_name"`
	MimeType        string    `json:"mime_type"`
	SizeBytes       int64     `json:"size_bytes"`
	Width           *int      `json:"width,omitempty"`
	Height          *int      `json:"height,omitempty"`
	SHA256Checksum  string    `json:"sha256_checksum"`
	ViewURL         string    `json:"view_url,omitempty"`
	DownloadURL     string    `json:"download_url,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type AssetAccessLinkResponse struct {
	ID                  string    `json:"id"`
	AssetID             string    `json:"asset_id"`
	Action              string    `json:"action"`
	Token               string    `json:"token"`
	URL                 string    `json:"url"`
	ExpiresAt           time.Time `json:"expires_at"`
	AccessWindowSeconds int       `json:"access_window_seconds"`
}
