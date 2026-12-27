package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/modules/calendar/entities"
)

type CalendarRepository struct {
	db *bun.DB
}

func NewCalendarRepository(db *bun.DB) CalendarRepository {
	return CalendarRepository{db: db}
}

type holidayBunModel struct {
	bun.BaseModel `bun:"table:supporting.holidays,alias:h"`

	HolidayDate time.Time  `bun:"holiday_date,pk,type:date"`
	Name        string     `bun:"name,notnull"`
	Type        string     `bun:"type,notnull"`
	IsActive    bool       `bun:"is_active,notnull"`
	Source      string     `bun:"source,notnull"`
	SyncedAt    *time.Time `bun:"synced_at"`
	CreatedAt   time.Time  `bun:"created_at,notnull"`
	UpdatedAt   time.Time  `bun:"updated_at,notnull"`
}

type weekendDayBunModel struct {
	bun.BaseModel `bun:"table:supporting.weekend_days,alias:w"`

	DayOfWeek       int        `bun:"day_of_week,pk"`
	IsWeekend       bool       `bun:"is_weekend,notnull"`
	UpdatedByUserID *uuid.UUID `bun:"updated_by_user_id,type:uuid"`
	UpdatedAt       time.Time  `bun:"updated_at,notnull"`
}

type HolidaySyncLogBunModel struct {
	bun.BaseModel `bun:"table:supporting.holiday_sync_logs,alias:l"`

	ID        uuid.UUID `bun:"id,pk,type:uuid"`
	Year      int       `bun:"year,notnull"`
	Source    string    `bun:"source,notnull"`
	Status    string    `bun:"status,notnull"`
	TotalRows int       `bun:"total_rows,notnull"`
	Message   string    `bun:"message,notnull"`
	SyncedAt  time.Time `bun:"synced_at,notnull"`
}

func (r CalendarRepository) ListHolidays(ctx context.Context, year int) ([]entities.Holiday, error) {
	var rows []holidayBunModel
	q := r.db.NewSelect().Model(&rows).OrderExpr("h.holiday_date ASC")
	if year > 0 {
		q = q.Where("EXTRACT(YEAR FROM h.holiday_date) = ?", year)
	}
	if err := q.Scan(ctx); err != nil {
		return nil, fmt.Errorf("list holidays: %w", err)
	}
	out := make([]entities.Holiday, 0, len(rows))
	for _, row := range rows {
		out = append(out, entities.Holiday{
			HolidayDate: row.HolidayDate,
			Name:        row.Name,
			Type:        row.Type,
			IsActive:    row.IsActive,
			Source:      row.Source,
			SyncedAt:    row.SyncedAt,
		})
	}
	return out, nil
}

// UpsertNationalHolidays inserts/replaces national holidays for the given
// year. Custom holidays on the same date are preserved. Holidays that no
// longer exist in the source (for the synced year, non-custom) are removed.
func (r CalendarRepository) UpsertNationalHolidays(ctx context.Context, year int, items []entities.HolidayInput, source string, now time.Time) (int, error) {
	count := 0
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		dates := make([]string, 0, len(items))
		for _, item := range items {
			d, err := time.Parse("2006-01-02", item.Date)
			if err != nil {
				return fmt.Errorf("invalid holiday date %q: %w", item.Date, err)
			}
			holidayType := entities.HolidayTypeNational
			if item.Type == entities.HolidayTypeCutiBersama {
				holidayType = entities.HolidayTypeCutiBersama
			}
			dateStr := d.Format("2006-01-02")
			dates = append(dates, dateStr)
			_, err = tx.ExecContext(ctx,
				`INSERT INTO supporting.holidays (holiday_date, name, type, is_active, source, synced_at, created_at, updated_at)
				 VALUES (?, ?, ?, TRUE, ?, ?, ?, ?)
				 ON CONFLICT (holiday_date) DO UPDATE
				 SET name = EXCLUDED.name,
				     type = EXCLUDED.type,
				     is_active = TRUE,
				     source = EXCLUDED.source,
				     synced_at = EXCLUDED.synced_at,
				     updated_at = EXCLUDED.updated_at
				 WHERE supporting.holidays.type <> 'custom'`,
				dateStr, item.Name, holidayType, source, now, now, now)
			if err != nil {
				return fmt.Errorf("upsert holiday %s: %w", dateStr, err)
			}
			count++
		}
		// Hapus libur hasil sync lama di tahun yang sama yang sudah tidak ada di sumber.
		if len(dates) == 0 {
			_, err := tx.ExecContext(ctx,
				`DELETE FROM supporting.holidays
				 WHERE type IN ('libur_nasional', 'cuti_bersama')
				   AND EXTRACT(YEAR FROM holiday_date) = ?`, year)
			if err != nil {
				return fmt.Errorf("prune stale holidays: %w", err)
			}
		} else {
			_, err := tx.ExecContext(ctx,
				`DELETE FROM supporting.holidays
				 WHERE type IN ('libur_nasional', 'cuti_bersama')
				   AND EXTRACT(YEAR FROM holiday_date) = ?
				   AND holiday_date::text NOT IN (?)`,
				year, bun.In(dates))
			if err != nil {
				return fmt.Errorf("prune stale holidays: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r CalendarRepository) GetWeekendDays(ctx context.Context) ([7]bool, error) {
	var out [7]bool
	var rows []weekendDayBunModel
	if err := r.db.NewSelect().Model(&rows).Scan(ctx); err != nil {
		return out, fmt.Errorf("get weekend days: %w", err)
	}
	for _, row := range rows {
		if row.DayOfWeek >= 0 && row.DayOfWeek <= 6 {
			out[row.DayOfWeek] = row.IsWeekend
		}
	}
	return out, nil
}

func (r CalendarRepository) SetWeekendDays(ctx context.Context, days [7]bool, actor *uuid.UUID) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		now := time.Now().UTC()
		for d := 0; d <= 6; d++ {
			_, err := tx.ExecContext(ctx,
				`INSERT INTO supporting.weekend_days (day_of_week, is_weekend, updated_by_user_id, updated_at)
				 VALUES (?, ?, ?, ?)
				 ON CONFLICT (day_of_week) DO UPDATE
				 SET is_weekend = EXCLUDED.is_weekend,
				     updated_by_user_id = EXCLUDED.updated_by_user_id,
				     updated_at = EXCLUDED.updated_at`,
				d, days[d], actor, now)
			if err != nil {
				return fmt.Errorf("set weekend day %d: %w", d, err)
			}
		}
		return nil
	})
}

func (r CalendarRepository) InsertSyncLog(ctx context.Context, log entities.HolidaySyncLog) error {
	row := HolidaySyncLogBunModel{
		ID:        log.ID,
		Year:      log.Year,
		Source:    log.Source,
		Status:    log.Status,
		TotalRows: log.TotalRows,
		Message:   log.Message,
		SyncedAt:  log.SyncedAt,
	}
	if _, err := r.db.NewInsert().Model(&row).Exec(ctx); err != nil {
		return fmt.Errorf("insert holiday sync log: %w", err)
	}
	return nil
}

func (r CalendarRepository) ListSyncLogs(ctx context.Context, limit int) ([]entities.HolidaySyncLog, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	var rows []HolidaySyncLogBunModel
	if err := r.db.NewSelect().Model(&rows).OrderExpr("synced_at DESC").Limit(int64(limit)).Scan(ctx); err != nil {
		return nil, fmt.Errorf("list holiday sync logs: %w", err)
	}
	out := make([]entities.HolidaySyncLog, 0, len(rows))
	for _, row := range rows {
		out = append(out, entities.HolidaySyncLog{
			ID:        row.ID,
			Year:      row.Year,
			Source:    row.Source,
			Status:    row.Status,
			TotalRows: row.TotalRows,
			Message:   row.Message,
			SyncedAt:  row.SyncedAt,
		})
	}
	return out, nil
}
