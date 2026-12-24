package usecases

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/logging"
	"github.com/hikuga/sewerp/backend/internal/modules/notifications/entities"
	notifrepo "github.com/hikuga/sewerp/backend/internal/modules/notifications/repositories"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

const defaultListLimit = 50

type NotifyInput struct {
	Title      string
	Message    string
	Tone       string
	Href       string
	Metadata   map[string]any
	DedupeKey  string
	Category   string
	Event      string
	EntityType string
	EntityID   string
}

type NotificationUsecase struct {
	repo notifrepo.NotificationRepository
}

func NewNotificationUsecase(repo notifrepo.NotificationRepository) NotificationUsecase {
	return NotificationUsecase{repo: repo}
}

func (u NotificationUsecase) List(ctx context.Context, userID uuid.UUID) ([]entities.Notification, int64, error) {
	items, err := u.repo.List(ctx, userID, defaultListLimit)
	if err != nil {
		return nil, 0, err
	}
	unread, err := u.repo.CountUnread(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	return items, unread, nil
}

func (u NotificationUsecase) MarkRead(ctx context.Context, id, userID uuid.UUID) (int64, error) {
	return u.repo.MarkRead(ctx, id, userID)
}

func (u NotificationUsecase) MarkAllRead(ctx context.Context, userID uuid.UUID) (int64, int64, error) {
	updated, err := u.repo.MarkAllRead(ctx, userID)
	if err != nil {
		return 0, 0, err
	}
	return updated, 0, nil
}

// Notify is best-effort. When DedupeKey is set, duplicate notifications are ignored.
func (u NotificationUsecase) Notify(ctx context.Context, in NotifyInput) {
	defer func() {
		if r := recover(); r != nil {
			logging.Error(ctx).Interface("panic", r).Str("event", "notification_panic").Msg("notification create panicked (recovered)")
		}
	}()

	if in.Title == "" || in.Message == "" {
		return
	}
	if in.Tone == "" {
		in.Tone = "info"
	}
	if in.Category == "" {
		in.Category = "system"
	}

	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		logging.Error(ctx).Err(err).Str("event", "notification_create_failed").Msg("generate notification id")
		return
	}

	meta := in.Metadata
	if meta == nil {
		meta = map[string]any{}
	}
	meta["tone"] = in.Tone
	if in.Href != "" {
		meta["href"] = in.Href
	}
	if in.Event != "" {
		meta["event"] = in.Event
	}
	if in.Category != "" {
		meta["category"] = in.Category
	}

	n := entities.Notification{
		ID: id, Title: in.Title, Message: in.Message, Metadata: meta, IsRead: false,
		Category: in.Category, Event: in.Event, DedupeKey: in.DedupeKey,
		EntityType: in.EntityType, EntityID: in.EntityID, CreatedAt: time.Now().UTC(),
	}
	var createErr error
	if in.DedupeKey != "" {
		_, createErr = u.repo.CreateOnce(ctx, n)
	} else {
		createErr = u.repo.Create(ctx, n)
	}
	if createErr != nil {
		logging.Error(ctx).Err(createErr).Str("event", "notification_create_failed").Str("title", in.Title).
			Msg(fmt.Sprintf("gagal menyimpan notifikasi: %v", createErr))
	}
}

// repoCreateOnce is used by the deadline worker; it behaves exactly like Notify.
func (u NotificationUsecase) repoCreateOnce(ctx context.Context, in NotifyInput) {
	u.Notify(ctx, in)
}
