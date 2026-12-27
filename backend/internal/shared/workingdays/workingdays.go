package workingdays

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

// Jakarta is the business timezone used for all working-day calculations.
var Jakarta = time.FixedZone("WIB", 7*60*60)

const dateLayout = "2006-01-02"

// Calendar holds the active weekend days and holidays. Dates are keyed by
// YYYY-MM-DD in Jakarta time.
type Calendar struct {
	Weekend  [7]bool
	Holidays map[string]bool
}

func NewCalendar() Calendar {
	return Calendar{Holidays: make(map[string]bool)}
}

// DateOnly normalizes a timestamp to the start of its Jakarta calendar day.
func DateOnly(t time.Time) time.Time {
	j := t.In(Jakarta)
	return time.Date(j.Year(), j.Month(), j.Day(), 0, 0, 0, 0, Jakarta)
}

func DateKey(t time.Time) string {
	return t.In(Jakarta).Format(dateLayout)
}

func (c Calendar) IsWorkingDay(t time.Time) bool {
	d := DateOnly(t)
	if c.Weekend[int(d.Weekday())] {
		return false
	}
	return !c.Holidays[d.Format(dateLayout)]
}

// NextWorkingDayAfter returns the first working day strictly after t's date.
func (c Calendar) NextWorkingDayAfter(t time.Time) time.Time {
	d := DateOnly(t).AddDate(0, 0, 1)
	for !c.IsWorkingDay(d) {
		d = d.AddDate(0, 0, 1)
	}
	return d
}

// FirstWorkingDayOnOrAfter returns t's date when it is a working day, or the
// next working day otherwise.
func (c Calendar) FirstWorkingDayOnOrAfter(t time.Time) time.Time {
	d := DateOnly(t)
	for !c.IsWorkingDay(d) {
		d = d.AddDate(0, 0, 1)
	}
	return d
}

// AddWorkingDays counts start as day 1 when it is a working day, then returns
// the date N working days later. N <= 0 returns start's date.
func (c Calendar) AddWorkingDays(start time.Time, days int) time.Time {
	d := DateOnly(start)
	if days <= 0 {
		return d
	}
	count := 0
	for {
		if c.IsWorkingDay(d) {
			count++
			if count == days {
				return d
			}
		}
		d = d.AddDate(0, 0, 1)
	}
}

// WorkingDaysBetween counts working days in [from, to).
func (c Calendar) WorkingDaysBetween(from, to time.Time) int {
	start := DateOnly(from)
	end := DateOnly(to)
	if !end.After(start) {
		return 0
	}
	count := 0
	for d := start; d.Before(end); d = d.AddDate(0, 0, 1) {
		if c.IsWorkingDay(d) {
			count++
		}
	}
	return count
}

type queryer interface {
	NewSelect() *bun.SelectQuery
}

// Load reads active weekend days and holidays from supporting.* tables.
func Load(ctx context.Context, db queryer) (Calendar, error) {
	cal := NewCalendar()

	var weekendRows []struct {
		DayOfWeek int  `bun:"day_of_week"`
		IsWeekend bool `bun:"is_weekend"`
	}
	if err := db.NewSelect().
		TableExpr("supporting.weekend_days").
		Column("day_of_week", "is_weekend").
		Scan(ctx, &weekendRows); err != nil {
		return cal, fmt.Errorf("load weekend days: %w", err)
	}
	for _, row := range weekendRows {
		if row.DayOfWeek >= 0 && row.DayOfWeek <= 6 {
			cal.Weekend[row.DayOfWeek] = row.IsWeekend
		}
	}

	var holidayRows []struct {
		HolidayDate time.Time `bun:"holiday_date"`
	}
	if err := db.NewSelect().
		TableExpr("supporting.holidays").
		Column("holiday_date").
		Where("is_active = TRUE").
		Scan(ctx, &holidayRows); err != nil {
		return cal, fmt.Errorf("load holidays: %w", err)
	}
	for _, row := range holidayRows {
		cal.Holidays[DateKey(row.HolidayDate)] = true
	}
	return cal, nil
}

type timelineRow struct {
	OrderID       uuid.UUID  `bun:"order_id"`
	EstimatedDays int        `bun:"estimated_days"`
	StartDate     *time.Time `bun:"start_date"`
	EndDate       *time.Time `bun:"estimated_end_date"`
	PausedAt      *time.Time `bun:"paused_at"`
}

// EnsureTimelineStart sets start_date and estimated_end_date once, on the
// first successful payment. No-op when the timeline already has a start date.
func EnsureTimelineStart(ctx context.Context, tx bun.Tx, orderID uuid.UUID, now time.Time) error {
	var tl timelineRow
	err := tx.NewSelect().
		TableExpr("ordering.order_timelines").
		Column("order_id", "estimated_days", "start_date", "estimated_end_date", "paused_at").
		Where("order_id = ?", orderID).
		Scan(ctx, &tl)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("load order timeline: %w", err)
	}
	if tl.StartDate != nil {
		return nil
	}
	cal, err := Load(ctx, tx)
	if err != nil {
		return err
	}
	start := cal.NextWorkingDayAfter(now)
	estimatedDays := tl.EstimatedDays
	var end *time.Time
	if estimatedDays > 0 {
		e := cal.AddWorkingDays(start, estimatedDays)
		end = &e
	} else if tl.EndDate != nil {
		e := DateOnly(*tl.EndDate)
		end = &e
		if !e.Before(start) {
			w := cal.WorkingDaysBetween(start, e.AddDate(0, 0, 1))
			if w < 1 {
				w = 1
			}
			estimatedDays = w
		}
	}
	_, err = tx.NewUpdate().
		TableExpr("ordering.order_timelines").
		Set("start_date = ?", start.Format(dateLayout)).
		Set("estimated_days = ?", estimatedDays).
		Set("estimated_end_date = ?", nullableDate(end)).
		Set("updated_at = ?", now).
		Where("order_id = ?", orderID).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("update order timeline start: %w", err)
	}
	return nil
}

// RecalcTimelineEnd recomputes estimated_end_date from start_date, holidays,
// weekends, and pause history. Each completed pause consumes the working days
// elapsed before it and resumes the remaining estimate from resumed_at. For an
// open pause the remaining days are projected from now.
func RecalcTimelineEnd(ctx context.Context, tx bun.Tx, orderID uuid.UUID, now time.Time) error {
	var tl timelineRow
	err := tx.NewSelect().
		TableExpr("ordering.order_timelines").
		Column("order_id", "estimated_days", "start_date", "estimated_end_date", "paused_at").
		Where("order_id = ?", orderID).
		Scan(ctx, &tl)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("load order timeline: %w", err)
	}
	if tl.StartDate == nil {
		return nil
	}
	cal, err := Load(ctx, tx)
	if err != nil {
		return err
	}

	var pauses []struct {
		PausedAt  time.Time  `bun:"paused_at"`
		ResumedAt *time.Time `bun:"resumed_at"`
	}
	if err := tx.NewSelect().
		TableExpr("ordering.order_pauses").
		Column("paused_at", "resumed_at").
		Where("order_id = ?", orderID).
		OrderExpr("paused_at ASC").
		Scan(ctx, &pauses); err != nil {
		return fmt.Errorf("load order pauses: %w", err)
	}

	remaining := tl.EstimatedDays
	cursor := DateOnly(*tl.StartDate)
	var end *time.Time
	for _, p := range pauses {
		if remaining <= 0 {
			break
		}
		worked := cal.WorkingDaysBetween(cursor, p.PausedAt)
		if worked >= remaining {
			e := cal.AddWorkingDays(cursor, remaining)
			end = &e
			remaining = 0
			break
		}
		remaining -= worked
		next := DateOnly(now)
		if p.ResumedAt != nil {
			next = DateOnly(*p.ResumedAt)
		}
		if next.After(cursor) {
			cursor = next
		}
	}
	if remaining > 0 {
		e := cal.AddWorkingDays(cursor, remaining)
		end = &e
	}

	_, err = tx.NewUpdate().
		TableExpr("ordering.order_timelines").
		Set("estimated_end_date = ?", nullableDate(end)).
		Set("updated_at = ?", now).
		Where("order_id = ?", orderID).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("update timeline end: %w", err)
	}
	if end != nil {
		if _, err := tx.NewUpdate().
			TableExpr("ordering.orders").
			Set("deadline = ?", end.Format(dateLayout)).
			Set("updated_at = ?", now).
			Where("id = ?", orderID).
			Exec(ctx); err != nil {
			return fmt.Errorf("sync order deadline: %w", err)
		}
	}
	return nil
}

// advanceWorkingDays returns the date strictly `days` working days after start.
func advanceWorkingDays(cal Calendar, start time.Time, days int) time.Time {
	d := DateOnly(start)
	for days > 0 {
		d = d.AddDate(0, 0, 1)
		if cal.IsWorkingDay(d) {
			days--
		}
	}
	return d
}

func nullableDate(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.Format(dateLayout)
}
