package model

import (
	"time"

	calentities "github.com/hikuga/sewerp/backend/internal/modules/calendar/entities"
)

type SyncHolidaysRequest struct {
	Year int `json:"year" validate:"required,min=2020,max=2100"`
}

type SetWeekendDaysRequest struct {
	WeekendDays []int `json:"weekend_days" validate:"required,max=7,dive,min=0,max=6"`
}

type HolidayResponse struct {
	Date     string  `json:"date"`
	Name     string  `json:"name"`
	Type     string  `json:"type"`
	Source   string  `json:"source"`
	IsActive bool    `json:"is_active"`
	SyncedAt *string `json:"synced_at,omitempty"`
}

type WeekendDaysResponse struct {
	WeekendDays []int `json:"weekend_days"`
}

type SyncLogResponse struct {
	ID        string `json:"id"`
	Year      int    `json:"year"`
	Source    string `json:"source"`
	Status    string `json:"status"`
	TotalRows int    `json:"total_rows"`
	Message   string `json:"message"`
	SyncedAt  string `json:"synced_at"`
}

func ToHolidayResponse(h calentities.Holiday) HolidayResponse {
	var synced *string
	if h.SyncedAt != nil {
		s := h.SyncedAt.UTC().Format(time.RFC3339)
		synced = &s
	}
	return HolidayResponse{
		Date:     h.HolidayDate.Format("2006-01-02"),
		Name:     h.Name,
		Type:     h.Type,
		Source:   h.Source,
		IsActive: h.IsActive,
		SyncedAt: synced,
	}
}

func ToSyncLogResponse(l calentities.HolidaySyncLog) SyncLogResponse {
	return SyncLogResponse{
		ID:        l.ID.String(),
		Year:      l.Year,
		Source:    l.Source,
		Status:    l.Status,
		TotalRows: l.TotalRows,
		Message:   l.Message,
		SyncedAt:  l.SyncedAt.UTC().Format(time.RFC3339),
	}
}

func WeekendDaysFromBool(days [7]bool) []int {
	out := make([]int, 0, 7)
	for d := 0; d <= 6; d++ {
		if days[d] {
			out = append(out, d)
		}
	}
	return out
}
