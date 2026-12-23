package entities

import (
	"time"

	"github.com/google/uuid"
)

// Notification adalah pesan in-app broadcast: seluruh staff melihat list yang
// sama (belum ada sistem user, lihat migration 202612100001).
type Notification struct {
	ID        uuid.UUID
	Title     string
	Message   string
	Metadata  map[string]any
	IsRead    bool
	CreatedAt time.Time
}
