package controller

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/hikuga/sewerp/backend/internal/infrastructure/http/middleware"
	"github.com/hikuga/sewerp/backend/internal/modules/notifications/entities"
	"github.com/hikuga/sewerp/backend/internal/modules/notifications/usecases"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type NotificationItem struct {
	ID         string         `json:"id"`
	Title      string         `json:"title"`
	Message    string         `json:"message"`
	CreatedAt  string         `json:"created_at"`
	Read       bool           `json:"read"`
	Tone       string         `json:"tone,omitempty"`
	Href       string         `json:"href,omitempty"`
	Category   string         `json:"category,omitempty"`
	Event      string         `json:"event,omitempty"`
	EntityType string         `json:"entity_type,omitempty"`
	EntityID   string         `json:"entity_id,omitempty"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

type NotificationsListPayload struct {
	Items       []NotificationItem `json:"items"`
	UnreadCount int64              `json:"unread_count"`
}

type NotificationReadPayload struct {
	UnreadCount int64 `json:"unread_count"`
}

type MarkAllNotificationsReadPayload struct {
	UpdatedCount int64 `json:"updated_count"`
	UnreadCount  int64 `json:"unread_count"`
}

type NotificationController struct {
	usecase   usecases.NotificationUsecase
	validator sharedmodel.StrictValidator
}

func NewNotificationController(usecase usecases.NotificationUsecase, validator sharedmodel.StrictValidator) NotificationController {
	return NotificationController{usecase: usecase, validator: validator}
}

func notificationUserID(c *fiber.Ctx) uuid.UUID {
	if id, ok := c.Locals(middleware.AuthUserIDKey).(uuid.UUID); ok {
		return id
	}
	if raw, ok := c.Locals(middleware.AuthUserIDKey).(string); ok {
		if id, err := uuid.Parse(strings.TrimSpace(raw)); err == nil {
			return id
		}
	}
	return uuid.Nil
}

func (ctl NotificationController) List(c *fiber.Ctx) error {
	items, unread, err := ctl.usecase.List(c.UserContext(), notificationUserID(c))
	if err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/internal_error", Title: "Internal Error",
			Status: fiber.StatusInternalServerError, Detail: "Gagal memuat notifikasi.", Code: "INTERNAL_ERROR",
		})
	}
	return c.JSON(NotificationsListPayload{Items: toNotificationItems(items), UnreadCount: unread})
}

func (ctl NotificationController) MarkRead(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Identifier",
			Status: fiber.StatusUnprocessableEntity, Detail: "id harus berupa UUID yang valid.", Code: "VALIDATION_FAILED",
		})
	}
	unread, err := ctl.usecase.MarkRead(c.UserContext(), id, notificationUserID(c))
	if err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/internal_error", Title: "Internal Error",
			Status: fiber.StatusInternalServerError, Detail: "Gagal menandai notifikasi dibaca.", Code: "INTERNAL_ERROR",
		})
	}
	return c.JSON(NotificationReadPayload{UnreadCount: unread})
}

func (ctl NotificationController) MarkAllRead(c *fiber.Ctx) error {
	updated, unread, err := ctl.usecase.MarkAllRead(c.UserContext(), notificationUserID(c))
	if err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/internal_error", Title: "Internal Error",
			Status: fiber.StatusInternalServerError, Detail: "Gagal menandai semua notifikasi dibaca.", Code: "INTERNAL_ERROR",
		})
	}
	return c.JSON(MarkAllNotificationsReadPayload{UpdatedCount: updated, UnreadCount: unread})
}

func toNotificationItems(items []entities.Notification) []NotificationItem {
	out := make([]NotificationItem, 0, len(items))
	for _, n := range items {
		item := NotificationItem{
			ID: n.ID.String(), Title: n.Title, Message: n.Message,
			CreatedAt: n.CreatedAt.Format("2006-01-02T15:04:05Z07:00"), Read: n.IsRead,
			Category: n.Category, Event: n.Event, EntityType: n.EntityType, EntityID: n.EntityID,
			Metadata: n.Metadata,
		}
		if n.Metadata != nil {
			if tone, ok := n.Metadata["tone"].(string); ok {
				item.Tone = tone
			}
			if href, ok := n.Metadata["href"].(string); ok {
				item.Href = href
			}
		}
		out = append(out, item)
	}
	return out
}
