package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/modules/surcharges/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type SurchargeRepository struct {
	db *bun.DB
}

func NewSurchargeRepository(db *bun.DB) SurchargeRepository {
	return SurchargeRepository{db: db}
}

func applySurchargeFilters(q *bun.SelectQuery, filter entities.SurchargeListFilter) *bun.SelectQuery {
	if filter.Status != "" && filter.Status != "all" {
		q = q.Where("s.status = ?", filter.Status)
	}
	if filter.Scope != "" && filter.Scope != "all" {
		q = q.Where("s.scope = ?", filter.Scope)
	}
	if filter.Search != "" {
		pattern := "%" + strings.ToLower(filter.Search) + "%"
		q = q.Where("(to_tsvector('simple', s.name) @@ plainto_tsquery('simple', ?) OR LOWER(s.name) LIKE ? OR LOWER(CAST(s.id AS TEXT)) LIKE ?)", filter.Search, pattern, pattern)
	}
	return q
}

func (r SurchargeRepository) List(ctx context.Context, filter entities.SurchargeListFilter) (entities.SurchargeListResult, error) {
	sortColMap := map[string]string{
		"created_at": "s.created_at",
		"updated_at": "s.updated_at",
		"name":       "s.name",
		"id":         "s.id",
		"scope":      "s.scope",
		"status":     "s.status",
	}
	orderCol, ok := sortColMap[filter.SortBy]
	if !ok {
		orderCol = "s.created_at"
	}
	orderDir := "DESC"
	if strings.EqualFold(filter.SortDir, "asc") {
		orderDir = "ASC"
	}

	totalMatching, err := applySurchargeFilters(r.db.NewSelect().Model((*surchargeBunModel)(nil)), filter).Count(ctx)
	if err != nil {
		return entities.SurchargeListResult{}, fmt.Errorf("count surcharges: %w", err)
	}

	offset := (filter.Page - 1) * filter.PerPage
	limit := filter.PerPage
	if offset+limit > sharedmodel.MaxDeliverableRows {
		limit = sharedmodel.MaxDeliverableRows - offset
		if limit < 0 {
			limit = 0
		}
	}

	var rows []surchargeBunModel
	if limit > 0 {
		cappedIDs := applySurchargeFilters(
			r.db.NewSelect().Model((*surchargeBunModel)(nil)).Column("s.id"),
			filter,
		).
			OrderExpr(fmt.Sprintf("%s %s, s.id ASC", orderCol, orderDir)).
			Limit(sharedmodel.MaxDeliverableRows)

		err = r.db.NewSelect().
			With("capped", cappedIDs).
			Model(&rows).
			Join("JOIN capped ON capped.id = s.id").
			OrderExpr(fmt.Sprintf("%s %s, s.id ASC", orderCol, orderDir)).
			Limit(int64(limit)).
			Offset(int64(offset)).
			Scan(ctx)
		if err != nil {
			return entities.SurchargeListResult{}, fmt.Errorf("list surcharges: %w", err)
		}
	}

	records := make([]entities.SurchargeRecord, 0, len(rows))
	for i := range rows {
		records = append(records, toSurchargeEntityRecord(rows[i]))
	}
	return entities.SurchargeListResult{
		Records:       records,
		TotalMatching: int(totalMatching),
	}, nil
}

func (r SurchargeRepository) ListAllCapped(ctx context.Context, filter entities.SurchargeListFilter, maxRows int) (entities.SurchargeListResult, error) {
	totalMatching, err := applySurchargeFilters(r.db.NewSelect().Model((*surchargeBunModel)(nil)), filter).Count(ctx)
	if err != nil {
		return entities.SurchargeListResult{}, fmt.Errorf("count surcharges: %w", err)
	}

	var rows []surchargeBunModel
	if err := applySurchargeFilters(r.db.NewSelect().Model(&rows), filter).
		OrderExpr("s.created_at DESC, s.id ASC").
		Limit(int64(maxRows)).
		Scan(ctx); err != nil {
		return entities.SurchargeListResult{}, fmt.Errorf("list capped surcharges: %w", err)
	}

	records := make([]entities.SurchargeRecord, 0, len(rows))
	for i := range rows {
		records = append(records, toSurchargeEntityRecord(rows[i]))
	}
	return entities.SurchargeListResult{
		Records:       records,
		TotalMatching: int(totalMatching),
	}, nil
}

func (r SurchargeRepository) Lookup(ctx context.Context, search string, scope string, limit int) ([]entities.SurchargeRecord, error) {
	if limit <= 0 || limit > 20 {
		limit = 20
	}
	var rows []surchargeBunModel
	q := r.db.NewSelect().
		Model(&rows).
		Where("s.status = ?", string(entities.StatusActive)).
		OrderExpr("s.name ASC").
		Limit(int64(limit))

	if scope != "" && scope != "all" {
		q = q.Where("s.scope = ?", scope)
	}
	if search != "" {
		pattern := "%" + strings.ToLower(search) + "%"
		q = q.Where("(to_tsvector('simple', s.name) @@ plainto_tsquery('simple', ?) OR LOWER(s.name) LIKE ? OR LOWER(CAST(s.id AS TEXT)) LIKE ?)", search, pattern, pattern)
	}

	if err := q.Scan(ctx); err != nil {
		return nil, fmt.Errorf("lookup surcharges: %w", err)
	}

	records := make([]entities.SurchargeRecord, 0, len(rows))
	for i := range rows {
		records = append(records, toSurchargeEntityRecord(rows[i]))
	}
	return records, nil
}

func (r SurchargeRepository) FindByID(ctx context.Context, id uuid.UUID) (entities.SurchargeRecord, error) {
	var row surchargeBunModel
	err := r.db.NewSelect().
		Model(&row).
		Where("s.id = ?", id).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.SurchargeRecord{}, sharedentities.ErrNotFound
		}
		return entities.SurchargeRecord{}, fmt.Errorf("find surcharge by id: %w", err)
	}
	rec := toSurchargeEntityRecord(row)
	return rec, nil
}

func (r SurchargeRepository) FindByIDs(ctx context.Context, ids []uuid.UUID) ([]entities.SurchargeRecord, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []surchargeBunModel
	if err := r.db.NewSelect().
		Model(&rows).
		Where("s.id IN (?)", bun.In(ids)).
		Scan(ctx); err != nil {
		return nil, fmt.Errorf("find surcharges by ids: %w", err)
	}
	records := make([]entities.SurchargeRecord, 0, len(rows))
	for i := range rows {
		records = append(records, toSurchargeEntityRecord(rows[i]))
	}
	return records, nil
}

func (r SurchargeRepository) Create(ctx context.Context, record entities.SurchargeRecord) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		row := toSurchargeBunModel(record)
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			return fmt.Errorf("insert surcharge: %w", err)
		}
		return nil
	})
}

func (r SurchargeRepository) Update(ctx context.Context, record entities.SurchargeRecord) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var lockRow surchargeBunModel
		if err := tx.NewSelect().
			Model(&lockRow).
			Where("id = ?", record.ID).
			For("UPDATE").
			Scan(ctx); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock surcharge: %w", err)
		}

		row := toSurchargeBunModel(record)
		res, err := tx.NewUpdate().
			Model(&row).
			Column("name", "scope", "status", "amount_enc", "duration_days", "description_enc", "encrypted_dek", "kek_version", "updated_at").
			WherePK().
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("update surcharge: %w", err)
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return sharedentities.ErrNotFound
		}
		return nil
	})
}

func (r SurchargeRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status entities.SurchargeStatus) (entities.SurchargeRecord, error) {
	var updated surchargeBunModel
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var row surchargeBunModel
		if err := tx.NewSelect().
			Model(&row).
			Where("id = ?", id).
			For("UPDATE").
			Scan(ctx); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock surcharge: %w", err)
		}

		if _, err := tx.NewUpdate().
			Model((*surchargeBunModel)(nil)).
			Set("status = ?", string(status)).
			Set("updated_at = NOW()").
			Where("id = ?", id).
			Exec(ctx); err != nil {
			return fmt.Errorf("update surcharge status: %w", err)
		}

		if err := tx.NewSelect().
			Model(&updated).
			Where("s.id = ?", id).
			Scan(ctx); err != nil {
			return fmt.Errorf("reload surcharge status: %w", err)
		}
		return nil
	})
	if err != nil {
		return entities.SurchargeRecord{}, err
	}
	rec := toSurchargeEntityRecord(updated)
	return rec, nil
}

func (r SurchargeRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var row surchargeBunModel
		if err := tx.NewSelect().
			Model(&row).
			Where("s.id = ?", id).
			For("UPDATE").
			Scan(ctx); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock surcharge: %w", err)
		}

		var refCount int
		err := tx.NewSelect().
			TableExpr("crm.price_list_item_surcharges AS plis").
			Join("JOIN crm.price_list_items AS pli ON pli.id = plis.price_list_item_id").
			Join("JOIN crm.price_lists AS pl ON pl.id = pli.price_list_id").
			ColumnExpr("COUNT(*)").
			Where("plis.surcharge_id = ? AND pl.deleted_at IS NULL", id).
			Scan(ctx, &refCount)
		if err != nil {
			return fmt.Errorf("check surcharge references: %w", err)
		}
		if refCount > 0 {
			return fmt.Errorf("%w: biaya tambahan masih digunakan oleh daftar harga aktif", sharedentities.ErrConflict)
		}

		if _, err := tx.NewDelete().
			Model((*surchargeBunModel)(nil)).
			Where("id = ?", id).
			Exec(ctx); err != nil {
			return fmt.Errorf("soft delete surcharge: %w", err)
		}
		return nil
	})
}

func toSurchargeBunModel(rec entities.SurchargeRecord) surchargeBunModel {
	var descPtr *string
	if rec.DescriptionEnc != "" {
		descPtr = &rec.DescriptionEnc
	}
	return surchargeBunModel{
		ID:             rec.ID,
		Name:           rec.Name,
		Scope:          string(rec.Scope),
		Status:         string(rec.Status),
		AmountEnc:      rec.AmountEnc,
		DurationDays:   rec.DurationDays,
		DescriptionEnc: descPtr,
		EncryptedDEK:   rec.EncryptedDEK,
		KEKVersion:     rec.KEKVersion,
		CreatedAt:      rec.CreatedAt,
		UpdatedAt:      rec.UpdatedAt,
	}
}

func toSurchargeEntityRecord(row surchargeBunModel) entities.SurchargeRecord {
	var descEnc string
	if row.DescriptionEnc != nil {
		descEnc = *row.DescriptionEnc
	}
	return entities.SurchargeRecord{
		ID:             row.ID,
		Name:           row.Name,
		Scope:          entities.SurchargeScope(row.Scope),
		Status:         entities.SurchargeStatus(row.Status),
		AmountEnc:      row.AmountEnc,
		DurationDays:   row.DurationDays,
		DescriptionEnc: descEnc,
		EncryptedDEK:   row.EncryptedDEK,
		KEKVersion:     row.KEKVersion,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
		DeletedAt:      row.DeletedAt,
	}
}
