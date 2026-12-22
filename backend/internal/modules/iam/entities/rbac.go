package entities

import (
	"time"

	"github.com/google/uuid"
)

// MenuSection groups sidebar menus.
type MenuSection struct {
	ID        uuid.UUID
	Key       string
	Title     string
	SortOrder int
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Menu is a sidebar navigation entry, optionally gated by a permission.
type Menu struct {
	ID           uuid.UUID
	SectionID    uuid.UUID
	Key          string
	Label        string
	MobileLabel  string
	Href         string
	Icon         string
	SortOrder    int
	IsActive     bool
	PermissionID *uuid.UUID
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Actions      []MenuAction
}

// MenuAction is an action button exposed by a menu.
type MenuAction struct {
	ID           uuid.UUID
	MenuID       uuid.UUID
	Key          string
	Label        string
	SortOrder    int
	PermissionID uuid.UUID
	CreatedAt    time.Time
}

// NavigationSection is the resolved sidebar section returned to the client.
type NavigationSection struct {
	ID    string
	Title string
	Items []NavigationItem
}

// NavigationItem is a resolved menu item with its action permissions.
type NavigationItem struct {
	ID          string
	Label       string
	MobileLabel string
	Href        string
	Icon        string
	End         bool
	Actions     []NavigationAction
}

// NavigationAction is a resolved action button permission.
type NavigationAction struct {
	Key        string
	Label      string
	Permission string
}

// Navigation is the permission-filtered sidebar payload.
type Navigation struct {
	BrandTitle       string
	MobileBrandTitle string
	Sections         []NavigationSection
}
