package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	infracrypto "github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/modules/orders/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	"github.com/hikuga/sewerp/backend/internal/shared/workingdays"
)

type orderItemEstimateRow struct {
	OrderItemID   uuid.UUID `bun:"order_item_id,pk,type:uuid"`
	BaseDays      int       `bun:"base_days"`
	SurchargeDays int       `bun:"surcharge_days"`
	TotalDays     int       `bun:"total_days"`
}

type timelineBunModel struct {
	bun.BaseModel `bun:"table:ordering.order_timelines,alias:ot"`

	OrderID          uuid.UUID  `bun:"order_id,pk,type:uuid"`
	EstimatedDays    int        `bun:"estimated_days"`
	StartDate        *time.Time `bun:"start_date,type:date"`
	EstimatedEndDate *time.Time `bun:"estimated_end_date,type:date"`
	PausedAt         *time.Time `bun:"paused_at"`
	CreatedAt        time.Time  `bun:"created_at"`
	UpdatedAt        time.Time  `bun:"updated_at"`
}

type pauseBunModel struct {
	bun.BaseModel `bun:"table:ordering.order_pauses,alias:op"`

	ID              uuid.UUID  `bun:"id,pk,type:uuid"`
	OrderID         uuid.UUID  `bun:"order_id,type:uuid"`
	PausedAt        time.Time  `bun:"paused_at"`
	PausedByUserID  *uuid.UUID `bun:"paused_by_user_id,type:uuid"`
	ReasonEnc       string     `bun:"reason_enc"`
	EncryptedDEK    string     `bun:"encrypted_dek"`
	KEKVersion      int16      `bun:"kek_version"`
	ResumedAt       *time.Time `bun:"resumed_at"`
	ResumedByUserID *uuid.UUID `bun:"resumed_by_user_id,type:uuid"`
	CreatedAt       time.Time  `bun:"created_at"`
	UpdatedAt       time.Time  `bun:"updated_at"`
}

func (r OrderRepository) upsertTimeline(ctx context.Context, tx bun.Tx, orderID uuid.UUID, estimatedDays int, estimatedEndDate *time.Time) error {
	now := time.Now().UTC()
	var endDateStr any
	if estimatedEndDate != nil {
		endDateStr = estimatedEndDate.In(workingdays.Jakarta).Format("2006-01-02")
	}
	_, err := tx.ExecContext(ctx,
		`INSERT INTO ordering.order_timelines (order_id, estimated_days, estimated_end_date, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT (order_id) DO UPDATE
		 SET estimated_days = EXCLUDED.estimated_days,
		     estimated_end_date = COALESCE(EXCLUDED.estimated_end_date, ordering.order_timelines.estimated_end_date),
		     updated_at = EXCLUDED.updated_at`,
		orderID, estimatedDays, endDateStr, now, now)
	if err != nil {
		return fmt.Errorf("upsert order timeline: %w", err)
	}
	return nil
}

// PriceListItemDurations returns duration_days keyed by price list item ID.
func (r OrderRepository) PriceListItemDurations(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]int, error) {
	out := make(map[uuid.UUID]int, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	var rows []struct {
		ID           uuid.UUID `bun:"id"`
		DurationDays int       `bun:"duration_days"`
	}
	if err := r.db.NewSelect().TableExpr("crm.price_list_items").
		Column("id", "duration_days").
		Where("id IN (?)", bun.In(ids)).
		Scan(ctx, &rows); err != nil {
		return nil, fmt.Errorf("load price list item durations: %w", err)
	}
	for _, row := range rows {
		out[row.ID] = row.DurationDays
	}
	return out, nil
}

func (r OrderRepository) loadTimeline(ctx context.Context, orderID uuid.UUID) (timelineBunModel, bool, error) {
	var tl timelineBunModel
	err := r.db.NewSelect().Model(&tl).Where("ot.order_id = ?", orderID).Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return tl, false, nil
		}
		return tl, false, fmt.Errorf("load order timeline: %w", err)
	}
	return tl, true, nil
}

func (r OrderRepository) loadTimelinesByOrders(ctx context.Context, orderIDs []uuid.UUID) map[uuid.UUID]timelineBunModel {
	out := make(map[uuid.UUID]timelineBunModel, len(orderIDs))
	if len(orderIDs) == 0 {
		return out
	}
	var rows []timelineBunModel
	_ = r.db.NewSelect().Model(&rows).Where("ot.order_id IN (?)", bun.In(orderIDs)).Scan(ctx)
	for _, row := range rows {
		out[row.OrderID] = row
	}
	return out
}

func (r OrderRepository) loadPauses(ctx context.Context, orderID uuid.UUID) ([]entities.OrderPause, error) {
	var rows []pauseBunModel
	if err := r.db.NewSelect().Model(&rows).Where("op.order_id = ?", orderID).OrderExpr("op.paused_at DESC").Scan(ctx); err != nil {
		return nil, fmt.Errorf("load order pauses: %w", err)
	}
	out := make([]entities.OrderPause, 0, len(rows))
	for _, row := range rows {
		reason := ""
		if row.EncryptedDEK != "" {
			if dek, err := r.envelope.UnwrapDEK(row.EncryptedDEK, row.KEKVersion, row.ID.String()); err == nil {
				if v, err := r.envelope.DecryptField(dek, row.ReasonEnc, row.ID.String()+":reason"); err == nil {
					reason = v
				}
				infracrypto.ZeroBytes(dek)
			}
		}
		out = append(out, entities.OrderPause{
			ID:              row.ID,
			OrderID:         row.OrderID,
			PausedAt:        row.PausedAt,
			PausedByUserID:  row.PausedByUserID,
			Reason:          reason,
			ResumedAt:       row.ResumedAt,
			ResumedByUserID: row.ResumedByUserID,
		})
	}
	return out, nil
}

func applyTimelineToOrder(ord *entities.Order, tl timelineBunModel) {
	ord.EstimatedDays = tl.EstimatedDays
	ord.StartDate = tl.StartDate
	ord.EstimatedEndDate = tl.EstimatedEndDate
	ord.PausedAt = tl.PausedAt
}

// PauseOrder inserts an encrypted pause row, marks the timeline paused, and
// appends the audit block. Reason plaintext never enters the block payload.
func (r OrderRepository) PauseOrder(ctx context.Context, orderID, pauseID uuid.UUID, actorID *uuid.UUID, reason string, block entities.OrderBlock, now time.Time) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var locked struct {
			Status string `bun:"status"`
		}
		if err := tx.NewSelect().TableExpr("ordering.orders").Column("status").
			Where("id = ? AND deleted_at IS NULL", orderID).For("UPDATE").Scan(ctx, &locked); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return err
		}
		if locked.Status != string(entities.StatusProcess) {
			return fmt.Errorf("%w: order hanya dapat dijeda pada status Process", sharedentities.ErrValidation)
		}
		var openCount int
		if err := tx.NewSelect().TableExpr("ordering.order_pauses").ColumnExpr("COUNT(*)").
			Where("order_id = ? AND resumed_at IS NULL", orderID).Scan(ctx, &openCount); err != nil {
			return err
		}
		if openCount > 0 {
			return fmt.Errorf("%w: order sedang dalam status dijeda", sharedentities.ErrValidation)
		}

		dek, err := r.envelope.GenerateDEK()
		if err != nil {
			return err
		}
		defer infracrypto.ZeroBytes(dek)
		wrappedDEK, kekVer, err := r.envelope.WrapDEK(dek, pauseID.String())
		if err != nil {
			return err
		}
		reasonEnc, err := r.envelope.EncryptField(dek, reason, pauseID.String()+":reason")
		if err != nil {
			return err
		}

		row := pauseBunModel{
			ID:             pauseID,
			OrderID:        orderID,
			PausedAt:       now,
			PausedByUserID: actorID,
			ReasonEnc:      reasonEnc,
			EncryptedDEK:   wrappedDEK,
			KEKVersion:     kekVer,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			return fmt.Errorf("insert order pause: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE ordering.order_timelines SET paused_at = ?, updated_at = ? WHERE order_id = ?`,
			now, now, orderID); err != nil {
			return fmt.Errorf("mark timeline paused: %w", err)
		}
		if err := workingdays.RecalcTimelineEnd(ctx, tx, orderID, now); err != nil {
			return err
		}
		return r.insertBlock(ctx, tx, block)
	})
}

// ResumeOrder closes the open pause and extends the timeline end date by the
// paused working days, continuing remaining days from the resume date.
func (r OrderRepository) ResumeOrder(ctx context.Context, orderID uuid.UUID, actorID *uuid.UUID, block entities.OrderBlock, now time.Time) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var locked struct {
			Status string `bun:"status"`
		}
		if err := tx.NewSelect().TableExpr("ordering.orders").Column("status").
			Where("id = ? AND deleted_at IS NULL", orderID).For("UPDATE").Scan(ctx, &locked); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return err
		}
		if locked.Status != string(entities.StatusProcess) {
			return fmt.Errorf("%w: order hanya dapat dilanjutkan pada status Process", sharedentities.ErrValidation)
		}
		var openPause struct {
			ID uuid.UUID `bun:"id"`
		}
		err := tx.NewSelect().TableExpr("ordering.order_pauses").Column("id").
			Where("order_id = ? AND resumed_at IS NULL", orderID).Scan(ctx, &openPause)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("%w: order tidak sedang dijeda", sharedentities.ErrValidation)
			}
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE ordering.order_pauses
			 SET resumed_at = ?, resumed_by_user_id = ?, updated_at = ?
			 WHERE id = ?`,
			now, actorID, now, openPause.ID); err != nil {
			return fmt.Errorf("resume order pause: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE ordering.order_timelines SET paused_at = NULL, updated_at = ? WHERE order_id = ?`,
			now, orderID); err != nil {
			return fmt.Errorf("clear timeline paused_at: %w", err)
		}
		if err := workingdays.RecalcTimelineEnd(ctx, tx, orderID, now); err != nil {
			return err
		}
		return r.insertBlock(ctx, tx, block)
	})
}

// RecalcActiveTimelines recomputes estimated_end_date for all unfinished orders
// after weekend/holiday configuration changes. Completed orders are untouched.
func (r OrderRepository) RecalcActiveTimelines(ctx context.Context) error {
	var ids []uuid.UUID
	if err := r.db.NewSelect().TableExpr("ordering.order_timelines ot").
		ColumnExpr("ot.order_id").
		Join("JOIN ordering.orders o ON o.id = ot.order_id").
		Where("ot.start_date IS NOT NULL AND o.deleted_at IS NULL AND o.status <> ?", string(entities.StatusCompleted)).
		Scan(ctx, &ids); err != nil {
		return fmt.Errorf("list active timelines: %w", err)
	}
	now := time.Now().UTC()
	for _, id := range ids {
		if err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
			return workingdays.RecalcTimelineEnd(ctx, tx, id, now)
		}); err != nil {
			return err
		}
	}
	return nil
}

// ListCalendarOrders returns process orders whose timeline overlaps [from, to].
func (r OrderRepository) ListCalendarOrders(ctx context.Context, from, to time.Time) ([]entities.CalendarOrder, error) {
	var rows []struct {
		ID               uuid.UUID  `bun:"id"`
		Code             string     `bun:"code"`
		Status           string     `bun:"status"`
		EstimatedDays    int        `bun:"estimated_days"`
		StartDate        time.Time  `bun:"start_date"`
		EstimatedEndDate *time.Time `bun:"estimated_end_date"`
		PausedAt         *time.Time `bun:"paused_at"`
	}
	if err := r.db.NewSelect().
		TableExpr("ordering.order_timelines ot").
		ColumnExpr("o.id, o.code, o.status, ot.estimated_days, ot.start_date, ot.estimated_end_date, ot.paused_at").
		Join("JOIN ordering.orders o ON o.id = ot.order_id").
		Where("o.deleted_at IS NULL AND o.status = ?", string(entities.StatusProcess)).
		Where("ot.start_date IS NOT NULL AND ot.start_date <= ?", to.Format("2006-01-02")).
		Where("(ot.estimated_end_date IS NULL OR ot.estimated_end_date >= ?)", from.Format("2006-01-02")).
		OrderExpr("ot.start_date ASC, o.code ASC").
		Scan(ctx, &rows); err != nil {
		return nil, fmt.Errorf("list calendar orders: %w", err)
	}
	out := make([]entities.CalendarOrder, 0, len(rows))
	for _, row := range rows {
		out = append(out, entities.CalendarOrder{
			ID:               row.ID,
			Code:             row.Code,
			Status:           row.Status,
			EstimatedDays:    row.EstimatedDays,
			StartDate:        row.StartDate,
			EstimatedEndDate: row.EstimatedEndDate,
			PausedAt:         row.PausedAt,
		})
	}
	return out, nil
}
