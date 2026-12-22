package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/modules/assets/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type AssetRepository struct {
	db *bun.DB
}

func NewAssetRepository(db *bun.DB) AssetRepository {
	return AssetRepository{db: db}
}

func (r AssetRepository) CreateUploadKey(ctx context.Context, uk entities.UploadKey) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		row := assetUploadKeyBunModel{
			ID:                uk.ID,
			KeyHash:           uk.KeyHash,
			Purpose:           string(uk.Purpose),
			DeclaredFileName:  uk.DeclaredFileName,
			DeclaredMimeType:  uk.DeclaredMimeType,
			DeclaredSizeBytes: uk.DeclaredSizeBytes,
			Status:            uk.Status,
			ExpiresAt:         uk.ExpiresAt,
			CreatedAt:         uk.CreatedAt,
		}
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			return fmt.Errorf("insert upload key: %w", err)
		}
		return nil
	})
}

func (r AssetRepository) ClaimUploadKey(ctx context.Context, keyHash string, purpose entities.AssetPurpose) (entities.UploadKey, error) {
	var claimed entities.UploadKey
	if err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var row assetUploadKeyBunModel
		res, err := tx.NewUpdate().
			Model(&row).
			Set("status = 'used'").
			Set("used_at = NOW()").
			Where("key_hash = ? AND purpose = ? AND status = 'pending' AND expires_at > NOW()", keyHash, string(purpose)).
			Returning("*").
			Exec(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return entities.ErrUploadKeyInvalid
			}
			return fmt.Errorf("claim upload key: %w", err)
		}
		if affected, _ := res.RowsAffected(); affected == 0 {
			return entities.ErrUploadKeyInvalid
		}
		claimed = entities.UploadKey{
			ID:                row.ID,
			KeyHash:           row.KeyHash,
			Purpose:           entities.AssetPurpose(row.Purpose),
			DeclaredFileName:  row.DeclaredFileName,
			DeclaredMimeType:  row.DeclaredMimeType,
			DeclaredSizeBytes: row.DeclaredSizeBytes,
			Status:            row.Status,
			ExpiresAt:         row.ExpiresAt,
			UsedAt:            row.UsedAt,
			CreatedAt:         row.CreatedAt,
		}
		return nil
	}); err != nil {
		return entities.UploadKey{}, err
	}
	return claimed, nil
}

func (r AssetRepository) CreateAsset(ctx context.Context, rec entities.AssetRecord) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		row := assetBunModel{
			ID:              rec.ID,
			Purpose:         string(rec.Purpose),
			StorageProvider: rec.StorageProvider,
			StorageKey:      rec.StorageKey,
			FileName:        rec.FileName,
			OriginalNameEnc: rec.OriginalNameEnc,
			MimeType:        rec.MimeType,
			SizeBytes:       rec.SizeBytes,
			Width:           rec.Width,
			Height:          rec.Height,
			SHA256Checksum:  rec.SHA256Checksum,
			EncryptedDEK:    rec.EncryptedDEK,
			KEKVersion:      rec.KEKVersion,
			UploadKeyID:     rec.UploadKeyID,
			CreatedAt:       rec.CreatedAt,
			UpdatedAt:       rec.UpdatedAt,
		}
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			return fmt.Errorf("insert asset: %w", err)
		}
		return nil
	})
}

func (r AssetRepository) FindByID(ctx context.Context, id uuid.UUID) (entities.AssetRecord, error) {
	var row assetBunModel
	err := r.db.NewSelect().Model(&row).Where("a.id = ?", id).Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.AssetRecord{}, sharedentities.ErrNotFound
		}
		return entities.AssetRecord{}, fmt.Errorf("find asset by id: %w", err)
	}
	rec := toAssetEntityRecord(row)
	return rec, nil
}

func (r AssetRepository) List(ctx context.Context, filter entities.AssetListFilter) (entities.AssetListResult, error) {
	sortColMap := map[string]string{
		"created_at": "a.created_at",
		"updated_at": "a.updated_at",
		"file_name":  "a.file_name",
		"id":         "a.id",
		"size_bytes": "a.size_bytes",
	}
	orderCol, ok := sortColMap[filter.SortBy]
	if !ok {
		orderCol = "a.created_at"
	}
	orderDir := "DESC"
	if strings.EqualFold(filter.SortDir, "asc") {
		orderDir = "ASC"
	}

	applyFilters := func(q *bun.SelectQuery) *bun.SelectQuery {
		if filter.Purpose != "" && filter.Purpose != "all" {
			q = q.Where("a.purpose = ?", filter.Purpose)
		}
		if filter.MimeType != "" && filter.MimeType != "all" {
			q = q.Where("a.mime_type = ?", filter.MimeType)
		}
		if filter.StorageProvider != "" && filter.StorageProvider != "all" {
			q = q.Where("a.storage_provider = ?", filter.StorageProvider)
		}
		if filter.Search != "" {
			pattern := "%" + strings.ToLower(filter.Search) + "%"
			q = q.Where("(to_tsvector('simple', a.file_name) @@ plainto_tsquery('simple', ?) OR LOWER(a.file_name) LIKE ? OR LOWER(CAST(a.id AS TEXT)) LIKE ?)", filter.Search, pattern, pattern)
		}
		return q
	}

	totalMatching, err := applyFilters(r.db.NewSelect().Model((*assetBunModel)(nil))).Count(ctx)
	if err != nil {
		return entities.AssetListResult{}, fmt.Errorf("count assets: %w", err)
	}

	offset := (filter.Page - 1) * filter.PerPage
	limit := filter.PerPage
	if offset+limit > sharedmodel.MaxDeliverableRows {
		limit = sharedmodel.MaxDeliverableRows - offset
		if limit < 0 {
			limit = 0
		}
	}

	var rows []assetBunModel
	if limit > 0 {
		cappedIDs := applyFilters(
			r.db.NewSelect().Model((*assetBunModel)(nil)).Column("a.id"),
		).
			OrderExpr(fmt.Sprintf("%s %s, a.id ASC", orderCol, orderDir)).
			Limit(sharedmodel.MaxDeliverableRows)

		err = r.db.NewSelect().
			With("capped", cappedIDs).
			Model(&rows).
			Join("JOIN capped ON capped.id = a.id").
			OrderExpr(fmt.Sprintf("%s %s, a.id ASC", orderCol, orderDir)).
			Limit(int64(limit)).
			Offset(int64(offset)).
			Scan(ctx)
		if err != nil {
			return entities.AssetListResult{}, fmt.Errorf("list assets: %w", err)
		}
	}

	records := make([]entities.AssetRecord, 0, len(rows))
	for i := range rows {
		records = append(records, toAssetEntityRecord(rows[i]))
	}
	return entities.AssetListResult{Records: records, TotalMatching: int(totalMatching)}, nil
}

func (r AssetRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var row assetBunModel
		err := tx.NewSelect().
			Model(&row).
			Where("a.id = ?", id).
			For("UPDATE").
			Scan(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock asset: %w", err)
		}
		res, err := tx.NewDelete().Model((*assetBunModel)(nil)).Where("id = ?", id).Exec(ctx)
		if err != nil {
			return fmt.Errorf("soft delete asset: %w", err)
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return sharedentities.ErrNotFound
		}
		return nil
	})
}

func (r AssetRepository) CreateAccessLink(ctx context.Context, link entities.AssetAccessLink) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		row := assetAccessLinkBunModel{
			ID:                  link.ID,
			AssetID:             link.AssetID,
			TokenHash:           link.TokenHash,
			Action:              string(link.Action),
			ExpiresAt:           link.ExpiresAt,
			AccessWindowSeconds: link.AccessWindowSeconds,
			CreatedAt:           link.CreatedAt,
		}
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			return fmt.Errorf("insert asset access link: %w", err)
		}
		return nil
	})
}

func (r AssetRepository) ConsumeAccessLink(ctx context.Context, assetID uuid.UUID, tokenHash string, action entities.AccessAction) (entities.AssetAccessLink, error) {
	var consumed entities.AssetAccessLink
	if err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var existing assetAccessLinkBunModel
		err := tx.NewSelect().
			Model(&existing).
			Where("token_hash = ? AND asset_id = ?", tokenHash, assetID).
			For("UPDATE").
			Scan(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return entities.ErrAccessLinkExpired
			}
			return fmt.Errorf("load access link: %w", err)
		}
		if existing.Action != string(action) {
			return entities.ErrAccessLinkActionMismatch
		}

		var updated assetAccessLinkBunModel
		res, err := tx.NewUpdate().
			Model(&updated).
			Set("first_accessed_at = COALESCE(first_accessed_at, NOW())").
			Set("effective_expires_at = COALESCE(effective_expires_at, LEAST(expires_at, NOW() + make_interval(secs => access_window_seconds)))").
			Set("access_count = access_count + 1").
			Where("id = ? AND expires_at > NOW() AND (effective_expires_at IS NULL OR effective_expires_at > NOW())", existing.ID).
			Returning("*").
			Exec(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return entities.ErrAccessLinkExpired
			}
			return fmt.Errorf("consume access link: %w", err)
		}
		if affected, _ := res.RowsAffected(); affected == 0 {
			return entities.ErrAccessLinkExpired
		}

		consumed = entities.AssetAccessLink{
			ID:                  updated.ID,
			AssetID:             updated.AssetID,
			TokenHash:           updated.TokenHash,
			Action:              entities.AccessAction(updated.Action),
			ExpiresAt:           updated.ExpiresAt,
			AccessWindowSeconds: updated.AccessWindowSeconds,
			FirstAccessedAt:     updated.FirstAccessedAt,
			EffectiveExpiresAt:  updated.EffectiveExpiresAt,
			AccessCount:         updated.AccessCount,
			CreatedAt:           updated.CreatedAt,
		}
		return nil
	}); err != nil {
		return entities.AssetAccessLink{}, err
	}
	return consumed, nil
}

func toAssetEntityRecord(row assetBunModel) entities.AssetRecord {
	return entities.AssetRecord{
		ID:              row.ID,
		Purpose:         entities.AssetPurpose(row.Purpose),
		StorageProvider: row.StorageProvider,
		StorageKey:      row.StorageKey,
		FileName:        row.FileName,
		OriginalNameEnc: row.OriginalNameEnc,
		MimeType:        row.MimeType,
		SizeBytes:       row.SizeBytes,
		Width:           row.Width,
		Height:          row.Height,
		SHA256Checksum:  row.SHA256Checksum,
		EncryptedDEK:    row.EncryptedDEK,
		KEKVersion:      row.KEKVersion,
		UploadKeyID:     row.UploadKeyID,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
		DeletedAt:       row.DeletedAt,
	}
}
