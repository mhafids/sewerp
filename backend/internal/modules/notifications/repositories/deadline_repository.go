package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type DeadlineCandidate struct {
	OrderID      uuid.UUID `bun:"id"`
	Code         string    `bun:"code"`
	CustomerName string    `bun:"customer_name_snapshot"`
	Deadline     time.Time `bun:"deadline"`
}

func (r NotificationRepository) ListProductionDeadlineCandidates(ctx context.Context) ([]DeadlineCandidate, error) {
	var rows []DeadlineCandidate
	err := r.db.NewSelect().
		TableExpr("ordering.orders AS o").
		ColumnExpr("o.id, COALESCE(NULLIF(o.code, ''), o.order_number) AS code, o.customer_name_snapshot, ot.estimated_end_date::date AS deadline").
		Join("JOIN ordering.order_timelines AS ot ON ot.order_id = o.id").
		Where("o.deleted_at IS NULL").
		Where("o.status IN ('process', 'shipment')").
		Where("ot.paused_at IS NULL AND ot.estimated_end_date IS NOT NULL").
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("list production deadline candidates: %w", err)
	}
	return rows, nil
}

func (r NotificationRepository) ListPaymentDeadlineCandidates(ctx context.Context) ([]DeadlineCandidate, error) {
	var rows []DeadlineCandidate
	err := r.db.NewSelect().
		TableExpr("ordering.orders AS o").
		ColumnExpr("o.id, COALESCE(NULLIF(o.code, ''), o.order_number) AS code, o.customer_name_snapshot, o.deadline::date AS deadline").
		Where("o.deleted_at IS NULL").
		Where("o.status <> 'completed'").
		Where("o.payment_status <> 'paid'").
		Where("o.deadline IS NOT NULL").
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("list payment deadline candidates: %w", err)
	}
	return rows, nil
}
