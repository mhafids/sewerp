package repositories

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/modules/customers/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

type IdempotencyRepository struct {
	db *bun.DB
}

func NewIdempotencyRepository(db *bun.DB) IdempotencyRepository {
	return IdempotencyRepository{db: db}
}

func (r IdempotencyRepository) Acquire(ctx context.Context, key uuid.UUID, method, path string, reqHash []byte, ttl time.Duration) (entities.IdempotencyRecord, bool, error) {
	// Clean up expired key with same primary key if any
	_, _ = r.db.NewDelete().
		Model((*idempotencyBunModel)(nil)).
		Where("idempotency_key = ? AND expires_at <= NOW()", key).
		Exec(ctx)

	now := time.Now().UTC()
	row := idempotencyBunModel{
		Key:         key,
		Method:      method,
		Path:        path,
		RequestHash: reqHash,
		Status:      "processing",
		ExpiresAt:   now.Add(ttl),
		CreatedAt:   now,
	}

	res, err := r.db.NewInsert().
		Model(&row).
		On("CONFLICT (idempotency_key) DO NOTHING").
		Exec(ctx)
	if err != nil {
		return entities.IdempotencyRecord{}, false, fmt.Errorf("acquire idempotency key: %w", err)
	}

	affected, _ := res.RowsAffected()
	if affected == 1 {
		return entities.IdempotencyRecord{
			Key:         row.Key,
			Method:      row.Method,
			Path:        row.Path,
			RequestHash: row.RequestHash,
			Status:      row.Status,
			ExpiresAt:   row.ExpiresAt,
			CreatedAt:   row.CreatedAt,
		}, true, nil
	}

	var existing idempotencyBunModel
	if err := r.db.NewSelect().Model(&existing).Where("idempotency_key = ?", key).Scan(ctx); err != nil {
		return entities.IdempotencyRecord{}, false, fmt.Errorf("load existing idempotency key: %w", err)
	}

	if existing.Method != method || existing.Path != path || !bytes.Equal(existing.RequestHash, reqHash) {
		return entities.IdempotencyRecord{}, false, sharedentities.ErrIdempotencyMismatch
	}
	if existing.Status == "processing" {
		return entities.IdempotencyRecord{}, false, sharedentities.ErrIdempotencyConflict
	}

	return entities.IdempotencyRecord{
		Key:            existing.Key,
		Method:         existing.Method,
		Path:           existing.Path,
		RequestHash:    existing.RequestHash,
		Status:         existing.Status,
		ResponseStatus: existing.ResponseStatus,
		ResponseBody:   existing.ResponseBody,
		ExpiresAt:      existing.ExpiresAt,
		CreatedAt:      existing.CreatedAt,
	}, false, nil
}

func (r IdempotencyRepository) Complete(ctx context.Context, key uuid.UUID, status int, body []byte) error {
	_, err := r.db.NewUpdate().
		Model((*idempotencyBunModel)(nil)).
		Set("status = 'completed'").
		Set("response_status = ?", status).
		Set("response_body = ?::jsonb", string(body)).
		Where("idempotency_key = ?", key).
		Exec(ctx)
	return err
}

func (r IdempotencyRepository) Release(ctx context.Context, key uuid.UUID) error {
	_, err := r.db.NewDelete().
		Model((*idempotencyBunModel)(nil)).
		Where("idempotency_key = ? AND status = 'processing'", key).
		Exec(ctx)
	return err
}
