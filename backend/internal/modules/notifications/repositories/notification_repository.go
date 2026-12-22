package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/modules/notifications/entities"
)

type notificationBunModel struct {
	bun.BaseModel `bun:"table:supporting.notifications,alias:n"`

	ID        uuid.UUID      `bun:"id,pk,type:uuid"`
	Title     string         `bun:"title"`
	Message   string         `bun:"message"`
	Metadata  map[string]any `bun:"metadata,type:jsonb,nullzero"`
	IsRead    bool           `bun:"is_read"`
	CreatedAt time.Time      `bun:"created_at"`

	UnreadCount int64 `bun:"unread_count,scanonly"`
}

func (m notificationBunModel) toEntity() entities.Notification {
	return entities.Notification{
		ID:        m.ID,
		Title:     m.Title,
		Message:   m.Message,
		Metadata:  m.Metadata,
		IsRead:    m.IsRead,
		CreatedAt: m.CreatedAt,
	}
}

type NotificationRepository struct {
	db *bun.DB
}

func NewNotificationRepository(db *bun.DB) NotificationRepository {
	return NotificationRepository{db: db}
}

func (r NotificationRepository) Create(ctx context.Context, n entities.Notification) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		row := notificationBunModel{
			ID:        n.ID,
			Title:     n.Title,
			Message:   n.Message,
			Metadata:  n.Metadata,
			IsRead:    n.IsRead,
			CreatedAt: n.CreatedAt,
		}
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			return fmt.Errorf("insert notification: %w", err)
		}
		return nil
	})
}

func (r NotificationRepository) List(ctx context.Context, limit int) ([]entities.Notification, error) {
	var rows []notificationBunModel
	if err := r.db.NewSelect().
		Model(&rows).
		Order("n.created_at DESC").
		Limit(int64(limit)).
		Scan(ctx); err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	items := make([]entities.Notification, 0, len(rows))
	for i := range rows {
		items = append(items, rows[i].toEntity())
	}
	return items, nil
}

func (r NotificationRepository) CountUnread(ctx context.Context) (int64, error) {
	total, err := r.db.NewSelect().
		TableExpr("supporting.notifications AS n").
		Where("n.is_read = false").
		Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("count unread notifications: %w", err)
	}
	return int64(total), nil
}

func (r NotificationRepository) MarkRead(ctx context.Context, id uuid.UUID) (int64, error) {
	var affected int64
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		res, err := tx.NewUpdate().
			TableExpr("supporting.notifications AS n").
			Set("is_read = true").
			Where("n.id = ? AND n.is_read = false", id).
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("mark notification read: %w", err)
		}
		affected, _ = res.RowsAffected()
		return nil
	})
	if err != nil {
		return 0, err
	}
	return affected, nil
}

func (r NotificationRepository) MarkAllRead(ctx context.Context) (int64, error) {
	var affected int64
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		res, err := tx.NewUpdate().
			TableExpr("supporting.notifications AS n").
			Set("is_read = true").
			Where("n.is_read = false").
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("mark all notifications read: %w", err)
		}
		affected, _ = res.RowsAffected()
		return nil
	})
	if err != nil {
		return 0, err
	}
	return affected, nil
}
