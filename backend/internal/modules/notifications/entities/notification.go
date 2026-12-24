package entities

import (
	"time"

	"github.com/google/uuid"
)

// Notification is an in-app team notification. Read state is tracked per user
// in supporting.notification_reads, while legacy is_read stays for broadcast compatibility.
type Notification struct {
	ID         uuid.UUID
	Title      string
	Message    string
	Metadata   map[string]any
	IsRead     bool
	Category   string
	Event      string
	DedupeKey  string
	EntityType string
	EntityID   string
	CreatedAt  time.Time
}
