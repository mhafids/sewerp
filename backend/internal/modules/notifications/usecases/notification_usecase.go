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

// NotifyInput adalah payload notifikasi broadcast.
//
// Tone mengikuti konvensi frontend: "info" | "success" | "warning" | "danger".
// Href adalah path frontend relatif (mis. "/orders/{id}") untuk deep-link.
// Metadata bebas (JSONB) — dipakai untuk event code dan data tambahan.
type NotifyInput struct {
	Title    string
	Message  string
	Tone     string
	Href     string
	Metadata map[string]any
}

type NotificationUsecase struct {
	repo notifrepo.NotificationRepository
}

func NewNotificationUsecase(repo notifrepo.NotificationRepository) NotificationUsecase {
	return NotificationUsecase{repo: repo}
}

func (u NotificationUsecase) List(ctx context.Context) ([]entities.Notification, int64, error) {
	items, err := u.repo.List(ctx, defaultListLimit)
	if err != nil {
		return nil, 0, err
	}
	unread, err := u.repo.CountUnread(ctx)
	if err != nil {
		return nil, 0, err
	}
	return items, unread, nil
}

func (u NotificationUsecase) MarkRead(ctx context.Context, id uuid.UUID) (int64, error) {
	if _, err := u.repo.MarkRead(ctx, id); err != nil {
		return 0, err
	}
	return u.repo.CountUnread(ctx)
}

func (u NotificationUsecase) MarkAllRead(ctx context.Context) (int64, int64, error) {
	updated, err := u.repo.MarkAllRead(ctx)
	if err != nil {
		return 0, 0, err
	}
	return updated, 0, nil
}

// Notify memenuhi Notifier: selalu best-effort. Kegagalan DB hanya dilog —
// dipanggil setelah commit transaksi bisnis, crash di sini berarti notif
// hilang (trade-off MVP yang disepakati, tanpa outbox pattern).
func (u NotificationUsecase) Notify(ctx context.Context, in NotifyInput) {
	defer func() {
		if r := recover(); r != nil {
			logging.Error(ctx).
				Interface("panic", r).
				Str("event", "notification_panic").
				Msg("notification create panicked (recovered)")
		}
	}()

	if in.Title == "" || in.Message == "" {
		return
	}
	if in.Tone == "" {
		in.Tone = "info"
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
	if in.Tone != "" {
		meta["tone"] = in.Tone
	}
	if in.Href != "" {
		meta["href"] = in.Href
	}

	n := entities.Notification{
		ID:        id,
		Title:     in.Title,
		Message:   in.Message,
		Metadata:  meta,
		IsRead:    false,
		CreatedAt: time.Now().UTC(),
	}
	if err := u.repo.Create(ctx, n); err != nil {
		logging.Error(ctx).
			Err(err).
			Str("event", "notification_create_failed").
			Str("title", in.Title).
			Msg(fmt.Sprintf("gagal menyimpan notifikasi: %v", err))
	}
}
