package model

import (
	"fmt"

	"github.com/hikuga/sewerp/backend/internal/modules/assets/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type AssetModelConnector struct{}

func NewAssetModelConnector() AssetModelConnector {
	return AssetModelConnector{}
}

func (m AssetModelConnector) ToUploadKeyResponse(uk entities.UploadKey) UploadKeyResponse {
	return UploadKeyResponse{
		ID:                uk.ID.String(),
		UploadKey:         uk.RawKey,
		Purpose:           string(uk.Purpose),
		DeclaredFileName:  uk.DeclaredFileName,
		DeclaredMimeType:  uk.DeclaredMimeType,
		DeclaredSizeBytes: uk.DeclaredSizeBytes,
		ExpiresAt:         uk.ExpiresAt,
	}
}

func (m AssetModelConnector) ToAssetResponse(a entities.Asset, viewURL, downloadURL string) AssetResponse {
	return AssetResponse{
		ID:              a.ID.String(),
		Purpose:         string(a.Purpose),
		StorageProvider: a.StorageProvider,
		FileName:        a.FileName,
		OriginalName:    a.OriginalName,
		MimeType:        a.MimeType,
		SizeBytes:       a.SizeBytes,
		Width:           a.Width,
		Height:          a.Height,
		SHA256Checksum:  a.SHA256Checksum,
		ViewURL:         viewURL,
		DownloadURL:     downloadURL,
		CreatedAt:       a.CreatedAt,
		UpdatedAt:       a.UpdatedAt,
	}
}

func (m AssetModelConnector) ToListFilter(q AssetListQuery) entities.AssetListFilter {
	return entities.AssetListFilter{
		Search:          q.Search,
		Purpose:         q.Purpose,
		MimeType:        q.MimeType,
		StorageProvider: q.StorageProvider,
		Page:            q.Page,
		PerPage:         q.PerPage,
		SortBy:          q.SortBy,
		SortDir:         q.SortDir,
	}
}

func (m AssetModelConnector) ToListResponse(items []entities.Asset, meta sharedmodel.PaginationMeta) sharedmodel.PaginatedResponse[AssetResponse] {
	data := make([]AssetResponse, 0, len(items))
	for _, item := range items {
		data = append(data, m.ToAssetResponse(item, "", ""))
	}
	return sharedmodel.PaginatedResponse[AssetResponse]{Data: data, Meta: meta}
}

func (m AssetModelConnector) ToAccessLinkResponse(link entities.AssetAccessLink) AssetAccessLinkResponse {
	urlPath := fmt.Sprintf("/api/v1/supporting/assets/%s/%s?token=%s", link.AssetID.String(), string(link.Action), link.RawToken)
	return AssetAccessLinkResponse{
		ID:                  link.ID.String(),
		AssetID:             link.AssetID.String(),
		Action:              string(link.Action),
		Token:               link.RawToken,
		URL:                 urlPath,
		ExpiresAt:           link.ExpiresAt,
		AccessWindowSeconds: link.AccessWindowSeconds,
	}
}
