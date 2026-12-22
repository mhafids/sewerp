package model

import (
	"strings"

	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type CreateUploadKeyRequest struct {
	Purpose           string `json:"purpose" validate:"required,enum=assets.purpose"`
	FileName          string `json:"file_name" validate:"required,min=1,max=200,safe_filename"`
	DeclaredMimeType  string `json:"declared_mime_type" validate:"required,enum=mime.upload"`
	DeclaredSizeBytes *int64 `json:"declared_size_bytes" validate:"required,min=1,max=10485760"`
}

func (r CreateUploadKeyRequest) Trim() CreateUploadKeyRequest {
	r.Purpose = strings.TrimSpace(r.Purpose)
	r.FileName = strings.TrimSpace(r.FileName)
	r.DeclaredMimeType = strings.TrimSpace(r.DeclaredMimeType)

	return r
}

type CreateAccessLinkRequest struct {
	Action              string `json:"action" validate:"required,enum=assets.access_action"`
	TTLSeconds          int    `json:"ttl_seconds" validate:"omitempty,min=5,max=3600"`
	AccessWindowSeconds int    `json:"access_window_seconds" validate:"omitempty,min=5,max=600"`
}

type AssetListQuery struct {
	sharedmodel.PaginationQuery
	Search          string `query:"search" validate:"omitempty,max=100,no_ctrl"`
	Purpose         string `query:"purpose" validate:"omitempty,enum=assets.purpose_filter"`
	MimeType        string `query:"mime_type" validate:"omitempty,enum=mime.filter"`
	StorageProvider string `query:"storage_provider" validate:"omitempty,enum=assets.storage_provider_filter"`
	PageVal         int    `validate:"omitempty,min=1,max=100"`
	PerPageVal      int    `validate:"omitempty,min=1,max=100"`
	SortByVal       string `validate:"omitempty,enum=assets.asset_sort"`
	SortDirVal      string `validate:"omitempty,enum=sort_dir"`
}

func (q AssetListQuery) NormalizeAndSync() AssetListQuery {
	q.PaginationQuery = q.PaginationQuery.Normalize("created_at")
	if q.Purpose == "" {
		q.Purpose = "all"
	}
	if q.MimeType == "" {
		q.MimeType = "all"
	}
	if q.StorageProvider == "" {
		q.StorageProvider = "all"
	}
	q.Search = strings.TrimSpace(q.Search)
	q.SortBy = strings.ToLower(strings.TrimSpace(q.SortBy))
	q.SortDir = strings.ToLower(strings.TrimSpace(q.SortDir))
	q.PageVal = q.Page
	q.PerPageVal = q.PerPage
	q.SortByVal = q.SortBy
	q.SortDirVal = q.SortDir

	return q
}
