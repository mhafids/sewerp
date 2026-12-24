package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/modules/notifications/entities"
)

type notificationBunModel struct {
	bun.BaseModel `bun:"table:supporting.notifications,alias:n"`

	ID         uuid.UUID      `bun:"id,pk,type:uuid"`
	Title      string         `bun:"title"`
	Message    string         `bun:"message"`
	Metadata   map[string]any `bun:"metadata,type:jsonb,nullzero"`
	IsRead     bool           `bun:"is_read"`
	Category   string         `bun:"category"`
	Event      string         `bun:"event"`
	DedupeKey  string         `bun:"dedupe_key"`
	EntityType string         `bun:"entity_type"`
	EntityID   string         `bun:"entity_id"`
	CreatedAt  time.Time      `bun:"created_at"`
}

func (m notificationBunModel) toEntity() entities.Notification {
	return entities.Notification{
		ID: m.ID, Title: m.Title, Message: m.Message, Metadata: m.Metadata,
		IsRead: m.IsRead, Category: m.Category, Event: m.Event, DedupeKey: m.DedupeKey,
		EntityType: m.EntityType, EntityID: m.EntityID, CreatedAt: m.CreatedAt,
	}
}

func (m notificationBunModel) row() notificationBunModel {
	if m.Category == "" {
		m.Category = "system"
	}
	return m
}

type NotificationRepository struct {
	db *bun.DB
}

func NewNotificationRepository(db *bun.DB) NotificationRepository {
	return NotificationRepository{db: db}
}

func (r NotificationRepository) Create(ctx context.Context, n entities.Notification) error {
	row := notificationBunModel{
		ID: n.ID, Title: n.Title, Message: n.Message, Metadata: n.Metadata,
		IsRead: n.IsRead, Category: n.Category, Event: n.Event, DedupeKey: n.DedupeKey,
		EntityType: n.EntityType, EntityID: n.EntityID, CreatedAt: n.CreatedAt,
	}.row()
	if _, err := r.db.NewInsert().Model(&row).Exec(ctx); err != nil {
		return fmt.Errorf("insert notification: %w", err)
	}
	return nil
}

// CreateOnce inserts only when dedupe_key is unique. Returns true when inserted.
func (r NotificationRepository) CreateOnce(ctx context.Context, n entities.Notification) (bool, error) {
	row := notificationBunModel{
		ID: n.ID, Title: n.Title, Message: n.Message, Metadata: n.Metadata,
		IsRead: n.IsRead, Category: n.Category, Event: n.Event, DedupeKey: n.DedupeKey,
		EntityType: n.EntityType, EntityID: n.EntityID, CreatedAt: n.CreatedAt,
	}.row()
	res, err := r.db.NewInsert().Model(&row).
		On("CONFLICT (dedupe_key) WHERE dedupe_key IS NOT NULL AND dedupe_key <> '' DO NOTHING").
		Exec(ctx)
	if err != nil {
		return false, fmt.Errorf("insert notification once: %w", err)
	}
	aff, _ := res.RowsAffected()
	return aff > 0, nil
}

func (r NotificationRepository) List(ctx context.Context, userID uuid.UUID, limit int) ([]entities.Notification, error) {
	var rows []notificationBunModel
	q := r.db.NewSelect().TableExpr("supporting.notifications AS n")
	if userID != uuid.Nil {
		q = q.ColumnExpr("n.id, n.title, n.message, n.metadata, n.category, n.event, n.dedupe_key, n.entity_type, n.entity_id, n.created_at").
			ColumnExpr("(n.is_read OR EXISTS (SELECT 1 FROM supporting.notification_reads nr WHERE nr.notification_id = n.id AND nr.user_id = ?)) AS is_read", userID)
	} else {
		q = q.ColumnExpr("n.id, n.title, n.message, n.metadata, n.is_read, n.category, n.event, n.dedupe_key, n.entity_type, n.entity_id, n.created_at")
	}
	if err := q.Order("n.created_at DESC").Limit(int64(limit)).Scan(ctx, &rows); err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	items := make([]entities.Notification, 0, len(rows))
	for i := range rows {
		items = append(items, rows[i].toEntity())
	}
	return items, nil
}

func (r NotificationRepository) CountUnread(ctx context.Context, userID uuid.UUID) (int64, error) {
	q := r.db.NewSelect().TableExpr("supporting.notifications AS n")
	if userID != uuid.Nil {
		q = q.Where("NOT (n.is_read OR EXISTS (SELECT 1 FROM supporting.notification_reads nr WHERE nr.notification_id = n.id AND nr.user_id = ?))", userID)
	} else {
		q = q.Where("n.is_read = FALSE")
	}
	total, err := q.Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("count unread notifications: %w", err)
	}
	return int64(total), nil
}

func (r NotificationRepository) MarkRead(ctx context.Context, id uuid.UUID, userID uuid.UUID) (int64, error) {
	if userID != uuid.Nil {
		_, err := r.db.ExecContext(ctx,
			`INSERT INTO supporting.notification_reads (notification_id, user_id) VALUES (?, ?) ON CONFLICT DO NOTHING`,
			id, userID)
		if err != nil {
			return 0, fmt.Errorf("mark notification read: %w", err)
		}
		return r.CountUnread(ctx, userID)
	}
	if _, err := r.db.NewUpdate().TableExpr("supporting.notifications AS n").
		Set("is_read = TRUE").Where("n.id = ? AND n.is_read = FALSE", id).Exec(ctx); err != nil {
		return 0, fmt.Errorf("mark notification read: %w", err)
	}
	return r.CountUnread(ctx, uuid.Nil)
}

func (r NotificationRepository) MarkAllRead(ctx context.Context, userID uuid.UUID) (int64, error) {
	if userID != uuid.Nil {
		res, err := r.db.ExecContext(ctx,
			`INSERT INTO supporting.notification_reads (notification_id, user_id)
			 SELECT n.id, ? FROM supporting.notifications n
			 WHERE NOT EXISTS (SELECT 1 FROM supporting.notification_reads nr WHERE nr.notification_id = n.id AND nr.user_id = ?)
			 ON CONFLICT DO NOTHING`, userID, userID)
		if err != nil {
			return 0, fmt.Errorf("mark all notifications read: %w", err)
		}
		aff, _ := res.RowsAffected()
		return aff, nil
	}
	res, err := r.db.NewUpdate().TableExpr("supporting.notifications AS n").
		Set("is_read = TRUE").Where("n.is_read = FALSE").Exec(ctx)
	if err != nil {
		return 0, fmt.Errorf("mark all notifications read: %w", err)
	}
	aff, _ := res.RowsAffected()
	return aff, nil
}

var _ = sql.ErrNoRows
var _ = errors.Is
