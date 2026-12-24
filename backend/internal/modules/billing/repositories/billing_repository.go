package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/modules/billing/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
	"github.com/hikuga/sewerp/backend/internal/shared/workingdays"
)

type BillingRepository struct {
	db *bun.DB
}

func NewBillingRepository(db *bun.DB) BillingRepository {
	return BillingRepository{db: db}
}

func (r BillingRepository) CreatePaymentWithOrderLock(ctx context.Context, p *entities.Payment) error {
	return r.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		var ord orderBunModel
		err := tx.NewSelect().
			Model(&ord).
			Where("o.id = ? AND o.deleted_at IS NULL", p.OrderID).
			For("UPDATE").
			Scan(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("%w: order tidak ditemukan", sharedentities.ErrNotFound)
			}
			return fmt.Errorf("lock order: %w", err)
		}

		// Satu pembayaran gateway pending per order. Plain read: the order row
		// above already serializes payment creation for this order.
		var pendingCount int
		if err := tx.NewSelect().
			TableExpr("billing.payments").
			ColumnExpr("COUNT(*)").
			Where("order_id = ? AND is_voided = false AND status = ? AND gateway_status = ?",
				p.OrderID, string(entities.StatusRecorded), string(entities.GatewayStatusPending)).
			Scan(ctx, &pendingCount); err != nil {
			return fmt.Errorf("check pending gateway payment: %w", err)
		}
		if pendingCount > 0 {
			return fmt.Errorf("%w: masih ada pembayaran gateway pending untuk order ini. Selesaikan, batalkan, atau tunggu kedaluwarsa", sharedentities.ErrPaymentPending)
		}

		var activeSum int64
		err = tx.NewSelect().
			TableExpr("billing.payments").
			ColumnExpr("COALESCE(SUM(amount), 0)").
			Where("order_id = ? AND is_voided = false AND (gateway_status IS NULL OR gateway_status NOT IN ('expired', 'cancelled'))", p.OrderID).
			Scan(ctx, &activeSum)
		if err != nil {
			return fmt.Errorf("sum active payments: %w", err)
		}

		remaining := ord.TotalAmount - activeSum
		if p.Amount <= 0 || p.Amount > remaining {
			return fmt.Errorf("%w: nominal pembayaran (%d) melebihi sisa tagihan (%d)", sharedentities.ErrValidation, p.Amount, remaining)
		}

		payDate, err := time.Parse("2006-01-02", p.PaymentDate)
		if err != nil {
			return fmt.Errorf("%w: format payment_date tidak valid", sharedentities.ErrValidation)
		}

		row := toPaymentBunModel(*p, payDate)
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			return fmt.Errorf("insert payment: %w", err)
		}
		p.OrderNumber = ord.OrderNumber
		p.CustomerName = ord.CustomerNameSnapshot
		return nil
	})
}

// FindPendingGatewayPaymentByOrderID returns the latest pending gateway
// payment regardless of local expiry.
func (r BillingRepository) FindPendingGatewayPaymentByOrderID(ctx context.Context, orderID uuid.UUID) (entities.Payment, error) {
	var row paymentBunModel
	err := r.db.NewSelect().
		Model(&row).
		Where("p.order_id = ?", orderID).
		Where("p.gateway_status = ?", string(entities.GatewayStatusPending)).
		Where("p.is_voided = ?", false).
		Where("p.status = ?", string(entities.StatusRecorded)).
		Order("p.created_at DESC").
		Limit(1).
		For("UPDATE").
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.Payment{}, sharedentities.ErrNotFound
		}
		return entities.Payment{}, fmt.Errorf("find pending gateway payment by order: %w", err)
	}
	return toPaymentEntity(row), nil
}

// ExpireStaleGatewayPayment flips a locally expired pending payment to expired.
func (r BillingRepository) ExpireStaleGatewayPayment(ctx context.Context, id uuid.UUID) (entities.Payment, error) {
	var out entities.Payment
	err := r.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		var row paymentBunModel
		if err := tx.NewSelect().Model(&row).Where("p.id = ?", id).For("UPDATE").Scan(ctx); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock stale gateway payment: %w", err)
		}

		eligible := !row.IsVoided &&
			row.Status == string(entities.StatusRecorded) &&
			row.GatewayStatus != nil &&
			*row.GatewayStatus == string(entities.GatewayStatusPending) &&
			row.ExpiresAt != nil &&
			!row.ExpiresAt.After(time.Now().UTC())
		if eligible {
			if _, err := tx.NewUpdate().
				Model((*paymentBunModel)(nil)).
				Set("gateway_status = ?", string(entities.GatewayStatusExpired)).
				Set("updated_at = ?", time.Now().UTC()).
				Where("id = ?", row.ID).
				Exec(ctx); err != nil {
				return fmt.Errorf("expire stale gateway payment: %w", err)
			}
			row.GatewayStatus = ptrString(string(entities.GatewayStatusExpired))
		}
		out = toPaymentEntity(row)
		return nil
	})
	if err != nil {
		return entities.Payment{}, err
	}
	return out, nil
}

func ptrString(s string) *string { return &s }

func (r BillingRepository) FindPaymentByID(ctx context.Context, id uuid.UUID) (entities.Payment, error) {
	var row paymentBunModel
	err := r.db.NewSelect().
		Model(&row).
		Column("p.*").
		ColumnExpr("o.order_number AS order_number").
		ColumnExpr("o.customer_name_snapshot AS customer_name").
		Join("LEFT JOIN ordering.orders AS o ON o.id = p.order_id").
		Where("p.id = ?", id).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.Payment{}, sharedentities.ErrNotFound
		}
		return entities.Payment{}, fmt.Errorf("find payment by id: %w", err)
	}
	return toPaymentEntity(row), nil
}

func (r BillingRepository) FindPaymentByGatewayReference(ctx context.Context, reference string) (entities.Payment, error) {
	var row paymentBunModel
	err := r.db.NewSelect().
		Model(&row).
		Column("p.*").
		ColumnExpr("o.order_number AS order_number").
		ColumnExpr("o.customer_name_snapshot AS customer_name").
		Join("LEFT JOIN ordering.orders AS o ON o.id = p.order_id").
		Where("p.gateway_reference = ?", reference).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.Payment{}, sharedentities.ErrNotFound
		}
		return entities.Payment{}, fmt.Errorf("find payment by gateway reference: %w", err)
	}
	return toPaymentEntity(row), nil
}

// FindActiveGatewayPaymentByOrderID returns the latest reusable pending gateway
// payment that has not expired locally.
func (r BillingRepository) FindActiveGatewayPaymentByOrderID(ctx context.Context, orderID uuid.UUID) (entities.Payment, error) {
	var row paymentBunModel
	err := r.db.NewSelect().
		Model(&row).
		Column("p.*").
		ColumnExpr("o.order_number AS order_number").
		ColumnExpr("o.customer_name_snapshot AS customer_name").
		Join("LEFT JOIN ordering.orders AS o ON o.id = p.order_id").
		Where("p.order_id = ?", orderID).
		Where("p.gateway_status = ?", string(entities.GatewayStatusPending)).
		Where("p.is_voided = ?", false).
		Where("p.status = ?", string(entities.StatusRecorded)).
		Where("(p.expires_at IS NULL OR p.expires_at > NOW())").
		Order("p.created_at DESC").
		Limit(1).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.Payment{}, sharedentities.ErrNotFound
		}
		return entities.Payment{}, fmt.Errorf("find active gateway payment by order: %w", err)
	}
	return toPaymentEntity(row), nil
}

func (r BillingRepository) ListPayments(ctx context.Context, filter entities.PaymentListFilter) ([]entities.Payment, sharedmodel.PaginationMeta, error) {
	sortColMap := map[string]string{
		"payment_date": "p.payment_date",
		"amount":       "p.amount",
		"status":       "p.status",
		"created_at":   "p.created_at",
	}
	sortCol, ok := sortColMap[filter.SortBy]
	if !ok {
		sortCol = "p.created_at"
	}
	sortDir := "DESC"
	if strings.EqualFold(filter.SortDir, "asc") {
		sortDir = "ASC"
	}

	applyFilters := func(q *bun.SelectQuery) *bun.SelectQuery {
		if filter.Status != "" && filter.Status != "all" {
			q = q.Where("p.status = ?", filter.Status)
		}
		if filter.Method != "" && filter.Method != "all" {
			q = q.Where("p.payment_method = ?", filter.Method)
		}
		if filter.OrderID != nil {
			q = q.Where("p.order_id = ?", *filter.OrderID)
		}
		if filter.DateFrom != "" {
			q = q.Where("p.payment_date >= ?", filter.DateFrom)
		}
		if filter.DateTo != "" {
			q = q.Where("p.payment_date <= ?", filter.DateTo)
		}
		if filter.Search != "" {
			like := "%" + strings.ToLower(filter.Search) + "%"
			q = q.Where("(LOWER(o.order_number) LIKE ? OR LOWER(o.customer_name_snapshot) LIKE ?)", like, like)
		}
		return q
	}

	total, err := applyFilters(
		r.db.NewSelect().
			TableExpr("billing.payments AS p").
			Join("LEFT JOIN ordering.orders AS o ON o.id = p.order_id"),
	).Count(ctx)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, fmt.Errorf("count payments: %w", err)
	}

	var rows []paymentBunModel
	offset := (filter.Page - 1) * filter.PerPage
	err = applyFilters(
		r.db.NewSelect().
			Model(&rows).
			Column("p.*").
			ColumnExpr("o.order_number AS order_number").
			ColumnExpr("o.customer_name_snapshot AS customer_name").
			Join("LEFT JOIN ordering.orders AS o ON o.id = p.order_id"),
	).
		OrderExpr(fmt.Sprintf("%s %s, p.id DESC", sortCol, sortDir)).
		Limit(int64(filter.PerPage)).
		Offset(int64(offset)).
		Scan(ctx)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, fmt.Errorf("list payments: %w", err)
	}

	items := make([]entities.Payment, 0, len(rows))
	for i := range rows {
		items = append(items, toPaymentEntity(rows[i]))
	}
	meta := sharedmodel.NewPaginationMeta(filter.Page, filter.PerPage, int(total), sharedmodel.MaxDeliverableRows)
	return items, meta, nil
}

func (r BillingRepository) VerifyPaymentTx(ctx context.Context, id uuid.UUID, verifiedBy uuid.UUID, verifiedAt time.Time) (entities.Payment, error) {
	var updated entities.Payment
	err := r.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		var row paymentBunModel
		if err := tx.NewSelect().Model(&row).Where("p.id = ?", id).For("UPDATE").Scan(ctx); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock payment for verify: %w", err)
		}
		if row.IsVoided || row.Status == string(entities.StatusVoided) {
			return fmt.Errorf("%w: pembayaran sudah dibatalkan (voided)", sharedentities.ErrConflict)
		}
		if row.Status == string(entities.StatusVerified) {
			return fmt.Errorf("%w: pembayaran sudah diverifikasi", sharedentities.ErrConflict)
		}

		if err := lockAndUpdateOrderPaid(ctx, tx, row.OrderID); err != nil {
			return err
		}

		_, err := tx.NewUpdate().
			Model((*paymentBunModel)(nil)).
			Set("status = ?", string(entities.StatusVerified)).
			Set("verified_by_user_id = ?", verifiedBy).
			Set("verified_at = ?", verifiedAt).
			Set("updated_at = ?", verifiedAt).
			Where("id = ?", id).
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("update payment verify: %w", err)
		}

		if err := recomputeOrderPaymentSummary(ctx, tx, row.OrderID); err != nil {
			return err
		}

		row.Status = string(entities.StatusVerified)
		row.VerifiedByUserID = &verifiedBy
		row.VerifiedAt = &verifiedAt
		row.UpdatedAt = verifiedAt
		updated = toPaymentEntity(row)
		return nil
	})
	if err != nil {
		return entities.Payment{}, err
	}
	return updated, nil
}

func (r BillingRepository) VoidPaymentTx(ctx context.Context, id uuid.UUID, voidedBy uuid.UUID, reason string, voidedAt time.Time) (entities.Payment, error) {
	var updated entities.Payment
	err := r.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		var row paymentBunModel
		if err := tx.NewSelect().Model(&row).Where("p.id = ?", id).For("UPDATE").Scan(ctx); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock payment for void: %w", err)
		}
		if row.IsVoided || row.Status == string(entities.StatusVoided) {
			return fmt.Errorf("%w: pembayaran sudah dibatalkan (voided)", sharedentities.ErrConflict)
		}

		if err := lockAndUpdateOrderPaid(ctx, tx, row.OrderID); err != nil {
			return err
		}

		q := tx.NewUpdate().
			Model((*paymentBunModel)(nil)).
			Set("status = ?", string(entities.StatusVoided)).
			Set("is_voided = true").
			Set("void_reason = ?", reason).
			Set("voided_by_user_id = ?", voidedBy).
			Set("voided_at = ?", voidedAt).
			Set("updated_at = ?", voidedAt).
			Where("id = ?", id)
		if row.GatewayStatus != nil && *row.GatewayStatus == string(entities.GatewayStatusPending) {
			q = q.Set("gateway_status = ?", string(entities.GatewayStatusCancelled))
		}
		if _, err := q.Exec(ctx); err != nil {
			return fmt.Errorf("update payment void: %w", err)
		}

		voidID, _ := sharedentities.NewUUIDv7()
		voidRow := paymentVoidBunModel{
			ID:             voidID,
			PaymentID:      id,
			VoidedByUserID: voidedBy,
			Reason:         reason,
			VoidedAt:       voidedAt,
		}
		if _, err := tx.NewInsert().Model(&voidRow).Exec(ctx); err != nil {
			return fmt.Errorf("insert payment void: %w", err)
		}

		if err := recomputeOrderPaymentSummary(ctx, tx, row.OrderID); err != nil {
			return err
		}

		row.Status = string(entities.StatusVoided)
		row.IsVoided = true
		row.VoidReason = &reason
		row.VoidedByUserID = &voidedBy
		row.VoidedAt = &voidedAt
		row.UpdatedAt = voidedAt
		updated = toPaymentEntity(row)
		return nil
	})
	if err != nil {
		return entities.Payment{}, err
	}
	return updated, nil
}

// ApplyGatewayStatusTx applies an upstream status transition idempotently.
// `paid` is final and upgrades the payment to verified; expired/cancelled never
// downgrade an already verified payment.
func (r BillingRepository) ApplyGatewayStatusTx(ctx context.Context, up entities.GatewayStatusUpdate, actorUserID uuid.UUID) (entities.Payment, bool, error) {
	var updated entities.Payment
	var changed bool
	err := r.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		var row paymentBunModel
		if err := tx.NewSelect().Model(&row).Where("p.gateway_reference = ?", up.Reference).For("UPDATE").Scan(ctx); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock gateway payment: %w", err)
		}

		if err := lockAndUpdateOrderPaid(ctx, tx, row.OrderID); err != nil {
			return err
		}

		now := time.Now().UTC()
		q := tx.NewUpdate().
			Model((*paymentBunModel)(nil)).
			Set("updated_at = ?", now)
		if up.TransactionID != "" {
			q = q.Set("gateway_transaction_id = ?", up.TransactionID)
		}
		if up.PaymentChannel != "" {
			q = q.Set("gateway_method_code = ?", up.PaymentChannel)
		}
		if up.PaymentURLEnc != "" {
			q = q.Set("payment_link_url_enc = ?", up.PaymentURLEnc)
			row.PaymentLinkURLEnc = up.PaymentURLEnc
		}
		if up.PaymentCodeEnc != "" {
			q = q.Set("payment_code_enc = ?", up.PaymentCodeEnc)
			row.PaymentCodeEnc = up.PaymentCodeEnc
		}
		if up.PaymentCodeType != "" {
			q = q.Set("payment_code_type = ?", up.PaymentCodeType)
			row.PaymentCodeType = &up.PaymentCodeType
		}
		if up.QRContentEnc != "" {
			q = q.Set("qr_content_enc = ?", up.QRContentEnc)
			row.QRContentEnc = up.QRContentEnc
		}
		if up.QRURL != "" {
			q = q.Set("qr_url = ?", up.QRURL)
			row.QRURL = up.QRURL
		}
		if up.ExpiresAt != nil {
			q = q.Set("expires_at = ?", *up.ExpiresAt)
			row.ExpiresAt = up.ExpiresAt
		}
		if up.WebhookPayloadEnc != "" {
			q = q.Set("webhook_raw_payload_enc = ?", up.WebhookPayloadEnc)
			row.WebhookRawPayloadEnc = up.WebhookPayloadEnc
		}

		current := ""
		if row.GatewayStatus != nil {
			current = *row.GatewayStatus
		}
		verified := row.Status == string(entities.StatusVerified)

		switch up.Status {
		case entities.GatewayStatusPaid:
			q = q.Set("gateway_status = ?", string(entities.GatewayStatusPaid))
			row.GatewayStatus = ptrString(string(entities.GatewayStatusPaid))
			if !row.IsVoided && !verified {
				q = q.Set("status = ?", string(entities.StatusVerified)).
					Set("verified_at = ?", now).
					Set("payment_date = ?", now.Format("2006-01-02"))
				if actorUserID != uuid.Nil {
					q = q.Set("verified_by_user_id = ?", actorUserID)
				}
				row.Status = string(entities.StatusVerified)
				row.VerifiedAt = &now
				row.PaymentDate = now
			}
			changed = current != string(entities.GatewayStatusPaid) || (!verified && !row.IsVoided)
		case entities.GatewayStatusExpired, entities.GatewayStatusCancelled:
			if verified {
				// Late/incorrect downgrade: keep paid as final.
				changed = false
			} else {
				q = q.Set("gateway_status = ?", string(up.Status))
				row.GatewayStatus = ptrString(string(up.Status))
				changed = current != string(up.Status)
			}
		case entities.GatewayStatusPending:
			if !verified {
				q = q.Set("gateway_status = ?", string(entities.GatewayStatusPending))
				row.GatewayStatus = ptrString(string(entities.GatewayStatusPending))
			}
		}

		if _, err := q.Where("id = ?", row.ID).Exec(ctx); err != nil {
			return fmt.Errorf("update gateway payment status: %w", err)
		}

		if up.Status == entities.GatewayStatusPaid {
			if err := recomputeOrderPaymentSummary(ctx, tx, row.OrderID); err != nil {
				return err
			}
		}
		row.UpdatedAt = now
		updated = toPaymentEntity(row)
		return nil
	})
	if err != nil {
		return entities.Payment{}, false, err
	}
	return updated, changed, nil
}

func (r BillingRepository) ListGateways(ctx context.Context, filter entities.PaymentGatewayListFilter) ([]entities.PaymentGateway, sharedmodel.PaginationMeta, error) {
	sortColMap := map[string]string{
		"name":         "pg.name",
		"channel_type": "pg.channel_type",
		"status":       "pg.status",
		"updated_at":   "pg.updated_at",
	}
	sortCol, ok := sortColMap[filter.SortBy]
	if !ok {
		sortCol = "pg.name"
	}
	sortDir := "ASC"
	if strings.EqualFold(filter.SortDir, "desc") {
		sortDir = "DESC"
	}

	applyFilters := func(q *bun.SelectQuery) *bun.SelectQuery {
		if filter.ChannelType != "" && filter.ChannelType != "all" {
			q = q.Where("pg.channel_type = ?", filter.ChannelType)
		}
		if filter.FeeType != "" && filter.FeeType != "all" {
			q = q.Where("pg.fee_type = ?", filter.FeeType)
		}
		if filter.Environment != "" && filter.Environment != "all" {
			q = q.Where("pg.environment = ?", filter.Environment)
		}
		if filter.Status != "" && filter.Status != "all" {
			q = q.Where("pg.status = ?", filter.Status)
		}
		if filter.Search != "" {
			like := "%" + strings.ToLower(filter.Search) + "%"
			q = q.Where("(LOWER(pg.name) LIKE ? OR LOWER(pg.provider) LIKE ?)", like, like)
		}
		return q
	}

	total, err := applyFilters(r.db.NewSelect().TableExpr("billing.payment_gateways AS pg")).Count(ctx)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, fmt.Errorf("count payment gateways: %w", err)
	}

	var rows []paymentGatewayBunModel
	offset := (filter.Page - 1) * filter.PerPage
	err = applyFilters(r.db.NewSelect().Model(&rows)).
		OrderExpr(fmt.Sprintf("%s %s, pg.id ASC", sortCol, sortDir)).
		Limit(int64(filter.PerPage)).
		Offset(int64(offset)).
		Scan(ctx)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, fmt.Errorf("list payment gateways: %w", err)
	}

	items := make([]entities.PaymentGateway, 0, len(rows))
	for i := range rows {
		items = append(items, toGatewayEntity(rows[i]))
	}
	meta := sharedmodel.NewPaginationMeta(filter.Page, filter.PerPage, int(total), sharedmodel.MaxDeliverableRows)
	return items, meta, nil
}

func (r BillingRepository) FindGatewayByID(ctx context.Context, id uuid.UUID) (entities.PaymentGateway, error) {
	var row paymentGatewayBunModel
	if err := r.db.NewSelect().Model(&row).Where("pg.id = ?", id).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.PaymentGateway{}, sharedentities.ErrNotFound
		}
		return entities.PaymentGateway{}, fmt.Errorf("find gateway by id: %w", err)
	}
	return toGatewayEntity(row), nil
}

func (r BillingRepository) FindGatewayByChannelOrType(ctx context.Context, value string) (entities.PaymentGateway, error) {
	var row paymentGatewayBunModel
	err := r.db.NewSelect().
		Model(&row).
		Where("LOWER(pg.provider) = LOWER(?)", "Belibayar").
		Where("pg.status = 'active'").
		Where("(LOWER(COALESCE(pg.method_type_code, '')) = LOWER(?) OR LOWER(pg.channel_type) = LOWER(?))", value, value).
		Order("pg.name ASC").
		Limit(1).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.PaymentGateway{}, sharedentities.ErrNotFound
		}
		return entities.PaymentGateway{}, fmt.Errorf("find gateway by channel: %w", err)
	}
	return toGatewayEntity(row), nil
}

func (r BillingRepository) HasActiveGatewayForChannel(ctx context.Context, channelType string) (bool, error) {
	cnt, err := r.db.NewSelect().
		TableExpr("billing.payment_gateways").
		Where("channel_type = ? AND status = 'active'", channelType).
		Count(ctx)
	if err != nil {
		return false, fmt.Errorf("check active gateway for channel %s: %w", channelType, err)
	}
	return cnt > 0, nil
}

func (r BillingRepository) UpsertBelibayarGateway(ctx context.Context, g entities.PaymentGateway) (entities.PaymentGateway, error) {
	var out entities.PaymentGateway
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var existing paymentGatewayBunModel
		err := tx.NewSelect().Model(&existing).
			Where("LOWER(provider) = LOWER(?) AND COALESCE(method_type_code, '') = ?", "Belibayar", g.MethodTypeCode).
			For("UPDATE").
			Scan(ctx)
		now := time.Now().UTC()
		if err == nil {
			_, err = tx.NewUpdate().Model((*paymentGatewayBunModel)(nil)).
				Set("name = ?", g.Name).
				Set("channel_type = ?", g.ChannelType).
				Set("environment = ?", g.Environment).
				Set("is_prod_ready = ?", g.IsProdReady).
				Set("requires_api_replacement = ?", false).
				Set("logo_url = ?", nullableString(g.LogoURL)).
				Set("description = ?", nullableString(g.Description)).
				Set("updated_at = ?", now).
				Where("id = ?", existing.ID).
				Exec(ctx)
			if err != nil {
				return fmt.Errorf("update belibayar gateway: %w", err)
			}
			g.ID = existing.ID
			g.FeeType = existing.FeeType
			g.FeeFlat = existing.FeeFlat
			g.FeePercent = existing.FeePercent
			g.FeeBearer = derefString(existing.FeeBearer)
			g.CreatedAt = existing.CreatedAt
			g.UpdatedAt = now
			out = g
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("find belibayar gateway: %w", err)
		}
		g.CreatedAt = now
		g.UpdatedAt = now
		row := toGatewayBunModel(g)
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			return fmt.Errorf("insert belibayar gateway: %w", err)
		}
		out = g
		return nil
	})
	return out, err
}

func (r BillingRepository) ListBillingOrders(ctx context.Context, filter entities.OrderListFilter) ([]entities.OrderBillingSummary, sharedmodel.PaginationMeta, error) {
	applyFilters := func(q *bun.SelectQuery) *bun.SelectQuery {
		q = q.Where("o.deleted_at IS NULL")
		if filter.Status != "" && filter.Status != "all" {
			q = q.Where("o.status = ?", filter.Status)
		}
		if filter.Search != "" {
			like := "%" + strings.ToLower(filter.Search) + "%"
			q = q.Where("(LOWER(o.order_number) LIKE ? OR LOWER(o.customer_name_snapshot) LIKE ?)", like, like)
		}
		return q
	}

	total, err := applyFilters(r.db.NewSelect().TableExpr("ordering.orders AS o")).Count(ctx)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, fmt.Errorf("count billing orders: %w", err)
	}

	var rows []orderBunModel
	offset := (filter.Page - 1) * filter.PerPage
	err = applyFilters(r.db.NewSelect().Model(&rows)).
		OrderExpr("o.created_at DESC, o.id DESC").
		Limit(int64(filter.PerPage)).
		Offset(int64(offset)).
		Scan(ctx)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, fmt.Errorf("list billing orders: %w", err)
	}

	items := make([]entities.OrderBillingSummary, 0, len(rows))
	for i := range rows {
		o := rows[i]
		items = append(items, toBillingOrderSummary(o))
	}
	meta := sharedmodel.NewPaginationMeta(filter.Page, filter.PerPage, int(total), sharedmodel.MaxDeliverableRows)
	return items, meta, nil
}

func (r BillingRepository) FindBillingOrderByID(ctx context.Context, id uuid.UUID) (entities.OrderBillingSummary, error) {
	var o orderBunModel
	if err := r.db.NewSelect().Model(&o).Where("o.id = ? AND o.deleted_at IS NULL", id).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.OrderBillingSummary{}, sharedentities.ErrNotFound
		}
		return entities.OrderBillingSummary{}, fmt.Errorf("find billing order by id: %w", err)
	}
	return toBillingOrderSummary(o), nil
}

func (r BillingRepository) UpdateGatewayStatus(ctx context.Context, id uuid.UUID, status entities.PaymentGatewayStatus) (entities.PaymentGateway, error) {
	now := time.Now().UTC()
	var out entities.PaymentGateway
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var row paymentGatewayBunModel
		if err := tx.NewSelect().
			Model(&row).
			Where("pg.id = ?", id).
			For("UPDATE").
			Scan(ctx); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock gateway: %w", err)
		}
		res, err := tx.NewUpdate().
			Model(&row).
			Set("status = ?", string(status)).
			Set("updated_at = ?", now).
			Where("pg.id = ?", id).
			Returning("*").
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("update gateway status: %w", err)
		}
		if aff, _ := res.RowsAffected(); aff == 0 {
			return sharedentities.ErrNotFound
		}
		out = toGatewayEntity(row)
		return nil
	})
	if err != nil {
		return entities.PaymentGateway{}, err
	}
	return out, nil
}

func (r BillingRepository) UpdateGatewayFee(ctx context.Context, id uuid.UUID, feeType string, feeFlat *int64, feePercent *float64, feeBearer string) (entities.PaymentGateway, error) {
	now := time.Now().UTC()
	var out entities.PaymentGateway
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var row paymentGatewayBunModel
		if err := tx.NewSelect().Model(&row).Where("pg.id = ?", id).For("UPDATE").Scan(ctx); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock gateway fee: %w", err)
		}
		if _, err := tx.NewUpdate().
			Model((*paymentGatewayBunModel)(nil)).
			Set("fee_type = ?", feeType).
			Set("fee_flat = ?", feeFlat).
			Set("fee_percent = ?", feePercent).
			Set("fee_bearer = ?", feeBearer).
			Set("updated_at = ?", now).
			Where("id = ?", id).
			Exec(ctx); err != nil {
			return fmt.Errorf("update gateway fee: %w", err)
		}
		row.FeeType = feeType
		row.FeeFlat = feeFlat
		row.FeePercent = feePercent
		row.FeeBearer = &feeBearer
		row.UpdatedAt = now
		out = toGatewayEntity(row)
		return nil
	})
	if err != nil {
		return entities.PaymentGateway{}, err
	}
	return out, nil
}

func (r BillingRepository) FindCustomerContact(ctx context.Context, id uuid.UUID) (entities.CustomerContact, error) {
	var row customerContactBunModel
	if err := r.db.NewSelect().Model(&row).Where("c.id = ? AND c.deleted_at IS NULL", id).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.CustomerContact{}, sharedentities.ErrNotFound
		}
		return entities.CustomerContact{}, fmt.Errorf("find customer contact: %w", err)
	}
	email := ""
	if row.EmailEnc != nil {
		email = *row.EmailEnc
	}
	return entities.CustomerContact{
		ID:           row.ID,
		Name:         row.Name,
		PhoneEnc:     row.PhoneEnc,
		EmailEnc:     email,
		EncryptedDEK: row.EncryptedDEK,
		KEKVersion:   row.KEKVersion,
	}, nil
}

// ---- Belibayar ledger -------------------------------------------------------

func (r BillingRepository) InsertBelibayarTransaction(ctx context.Context, t entities.BelibayarTransaction) error {
	if t.ID == uuid.Nil {
		id, err := sharedentities.NewUUIDv7()
		if err != nil {
			return err
		}
		t.ID = id
	}
	if t.Currency == "" {
		t.Currency = "IDR"
	}
	if t.CreatedAt.IsZero() {
		t.CreatedAt = time.Now().UTC()
	}
	t.UpdatedAt = t.CreatedAt
	row := toBelibayarTransactionBun(t)
	_, err := r.db.NewInsert().Model(&row).Exec(ctx)
	if err != nil {
		return fmt.Errorf("insert belibayar transaction: %w", err)
	}
	return nil
}

func (r BillingRepository) UpdateBelibayarTransaction(ctx context.Context, id uuid.UUID, status string, providerFee int64, netCredit int64, paidAt *time.Time, raw map[string]any, meta map[string]any) error {
	rawJSON := marshalJSON(raw)
	metaJSON := marshalJSON(meta)
	q := r.db.NewUpdate().
		Model((*belibayarTransactionBunModel)(nil)).
		Set("status = ?", status).
		Set("provider_fee = ?", providerFee).
		Set("net_credit = ?", netCredit).
		Set("raw = ?", rawJSON).
		Set("meta = ?", metaJSON).
		Set("updated_at = ?", time.Now().UTC()).
		Where("id = ?", id)
	if paidAt != nil {
		q = q.Set("paid_at = ?", *paidAt)
	}
	_, err := q.Exec(ctx)
	return err
}

func (r BillingRepository) UpdateBelibayarPaymentLedger(ctx context.Context, paymentID uuid.UUID, status string, providerFee int64, netCredit int64, paidAt *time.Time, raw map[string]any) error {
	now := time.Now().UTC()
	q := r.db.NewUpdate().
		Model((*belibayarTransactionBunModel)(nil)).
		Set("status = ?", status).
		Set("provider_fee = ?", providerFee).
		Set("net_credit = ?", netCredit).
		Set("raw = ?", marshalJSON(raw)).
		Set("updated_at = ?", now).
		Where("payment_id = ? AND kind = 'payment'", paymentID)
	if paidAt != nil {
		q = q.Set("paid_at = ?", *paidAt)
	}
	_, err := q.Exec(ctx)
	return err
}

func (r BillingRepository) FindBelibayarTransaction(ctx context.Context, id uuid.UUID) (entities.BelibayarTransaction, error) {
	var row belibayarTransactionBunModel
	if err := r.db.NewSelect().Model(&row).Where("bt.id = ?", id).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.BelibayarTransaction{}, sharedentities.ErrNotFound
		}
		return entities.BelibayarTransaction{}, err
	}
	return toBelibayarTransactionEntity(row), nil
}

func (r BillingRepository) UpsertWithdrawalTransaction(ctx context.Context, t entities.BelibayarTransaction) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var existing belibayarTransactionBunModel
		q := tx.NewSelect().Model(&existing).
			Where("bt.kind = 'withdrawal'").
			Where("(bt.provider_id = ? AND ? <> '') OR (bt.reference = ? AND ? <> '')",
				t.ProviderID, t.ProviderID, t.Reference, t.Reference)
		err := q.Order("bt.created_at DESC").Limit(1).Scan(ctx)
		now := time.Now().UTC()
		if err == nil {
			_, err = tx.NewUpdate().Model((*belibayarTransactionBunModel)(nil)).
				Set("status = ?", t.Status).
				Set("provider_fee = ?", t.ProviderFee).
				Set("net_credit = ?", t.NetCredit).
				Set("paid_at = ?", t.PaidAt).
				Set("raw = ?", marshalJSON(t.Raw)).
				Set("meta = ?", marshalJSON(t.Meta)).
				Set("updated_at = ?", now).
				Where("id = ?", existing.ID).
				Exec(ctx)
			if err != nil {
				return fmt.Errorf("update withdrawal transaction: %w", err)
			}
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("find withdrawal transaction: %w", err)
		}
		t.Currency = "IDR"
		t.CreatedAt = now
		t.UpdatedAt = now
		row := toBelibayarTransactionBun(t)
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			return fmt.Errorf("insert withdrawal transaction: %w", err)
		}
		return nil
	})
}

func (r BillingRepository) ListBelibayarTransactions(ctx context.Context, filter entities.BelibayarTransactionFilter) ([]entities.BelibayarTransaction, sharedmodel.PaginationMeta, error) {
	applyFilters := func(q *bun.SelectQuery) *bun.SelectQuery {
		if filter.Kind != "" && filter.Kind != "all" {
			q = q.Where("bt.kind = ?", filter.Kind)
		}
		if filter.Status != "" && filter.Status != "all" {
			q = q.Where("bt.status = ?", filter.Status)
		}
		if filter.DateFrom != "" {
			q = q.Where("bt.created_at >= ?", filter.DateFrom+" 00:00:00")
		}
		if filter.DateTo != "" {
			q = q.Where("bt.created_at <= ?", filter.DateTo+" 23:59:59")
		}
		if filter.Search != "" {
			like := "%" + strings.ToLower(filter.Search) + "%"
			q = q.Where("(LOWER(bt.reference) LIKE ? OR LOWER(bt.provider_id) LIKE ? OR LOWER(bt.customer_name) LIKE ? OR LOWER(bt.va_number) LIKE ?)", like, like, like, like)
		}
		return q
	}
	total, err := applyFilters(r.db.NewSelect().TableExpr("billing.belibayar_transactions AS bt")).Count(ctx)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, fmt.Errorf("count belibayar transactions: %w", err)
	}
	var rows []belibayarTransactionBunModel
	offset := (filter.Page - 1) * filter.PerPage
	err = applyFilters(r.db.NewSelect().Model(&rows)).
		OrderExpr("bt.created_at DESC, bt.id DESC").
		Limit(int64(filter.PerPage)).
		Offset(int64(offset)).
		Scan(ctx)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, fmt.Errorf("list belibayar transactions: %w", err)
	}
	items := make([]entities.BelibayarTransaction, 0, len(rows))
	for i := range rows {
		items = append(items, toBelibayarTransactionEntity(rows[i]))
	}
	meta := sharedmodel.NewPaginationMeta(filter.Page, filter.PerPage, int(total), sharedmodel.MaxDeliverableRows)
	return items, meta, nil
}

// ---- Payment links ----------------------------------------------------------

func (r BillingRepository) CreateBelibayarPaymentLink(ctx context.Context, l *entities.BelibayarPaymentLink) error {
	row := toBelibayarPaymentLinkBun(*l)
	if _, err := r.db.NewInsert().Model(&row).Exec(ctx); err != nil {
		return fmt.Errorf("insert payment link: %w", err)
	}
	return nil
}

func (r BillingRepository) FindBelibayarPaymentLinkByID(ctx context.Context, id uuid.UUID) (entities.BelibayarPaymentLink, error) {
	var row belibayarPaymentLinkBunModel
	if err := r.db.NewSelect().Model(&row).Where("bl.id = ?", id).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.BelibayarPaymentLink{}, sharedentities.ErrNotFound
		}
		return entities.BelibayarPaymentLink{}, err
	}
	return toBelibayarPaymentLinkEntity(row), nil
}

func (r BillingRepository) ListBelibayarPaymentLinks(ctx context.Context, page, perPage int, status, search string) ([]entities.BelibayarPaymentLink, sharedmodel.PaginationMeta, error) {
	apply := func(q *bun.SelectQuery) *bun.SelectQuery {
		if status != "" && status != "all" {
			q = q.Where("bl.status = ?", status)
		}
		if search != "" {
			like := "%" + strings.ToLower(search) + "%"
			q = q.Where("(LOWER(bl.reference) LIKE ? OR LOWER(bl.customer_name) LIKE ? OR LOWER(bl.description) LIKE ?)", like, like, like)
		}
		return q
	}
	total, err := apply(r.db.NewSelect().TableExpr("billing.belibayar_payment_links AS bl")).Count(ctx)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, err
	}
	var rows []belibayarPaymentLinkBunModel
	offset := (page - 1) * perPage
	if err := apply(r.db.NewSelect().Model(&rows)).
		OrderExpr("bl.created_at DESC, bl.id DESC").
		Limit(int64(perPage)).Offset(int64(offset)).
		Scan(ctx); err != nil {
		return nil, sharedmodel.PaginationMeta{}, err
	}
	items := make([]entities.BelibayarPaymentLink, 0, len(rows))
	for i := range rows {
		items = append(items, toBelibayarPaymentLinkEntity(rows[i]))
	}
	return items, sharedmodel.NewPaginationMeta(page, perPage, int(total), sharedmodel.MaxDeliverableRows), nil
}

func (r BillingRepository) UpdateBelibayarPaymentLinkStatus(ctx context.Context, id uuid.UUID, status, linkURL, txID string, expiresAt, paidAt *time.Time, payload map[string]any) (entities.BelibayarPaymentLink, error) {
	now := time.Now().UTC()
	q := r.db.NewUpdate().Model((*belibayarPaymentLinkBunModel)(nil)).
		Set("status = ?", status).
		Set("updated_at = ?", now).
		Set("transaction_payload = ?", marshalJSON(payload)).
		Where("id = ?", id)
	if linkURL != "" {
		q = q.Set("payment_link_url = ?", linkURL)
	}
	if txID != "" {
		q = q.Set("transaction_id = ?", txID)
	}
	if expiresAt != nil {
		q = q.Set("expires_at = ?", *expiresAt)
	}
	if paidAt != nil {
		q = q.Set("paid_at = ?", *paidAt)
	}
	if _, err := q.Exec(ctx); err != nil {
		return entities.BelibayarPaymentLink{}, fmt.Errorf("update payment link: %w", err)
	}
	return r.FindBelibayarPaymentLinkByID(ctx, id)
}

// ---- Static QR --------------------------------------------------------------

func (r BillingRepository) CreateBelibayarStaticQR(ctx context.Context, q *entities.BelibayarStaticQR) error {
	row := belibayarStaticQRBunModel{
		ID:              q.ID,
		Reference:       q.Reference,
		MerchantRef:     nullableString(q.MerchantRef),
		Label:           q.Label,
		QRContent:       q.QRContent,
		Status:          q.Status,
		CreatedByUserID: q.CreatedByUserID,
		CreatedAt:       q.CreatedAt,
		UpdatedAt:       q.UpdatedAt,
	}
	if _, err := r.db.NewInsert().Model(&row).Exec(ctx); err != nil {
		return fmt.Errorf("insert static qris: %w", err)
	}
	return nil
}

func (r BillingRepository) FindBelibayarStaticQRByID(ctx context.Context, id uuid.UUID) (entities.BelibayarStaticQR, error) {
	var row belibayarStaticQRBunModel
	if err := r.db.NewSelect().Model(&row).Where("bs.id = ?", id).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.BelibayarStaticQR{}, sharedentities.ErrNotFound
		}
		return entities.BelibayarStaticQR{}, err
	}
	return toBelibayarStaticQREntity(row), nil
}

func (r BillingRepository) ListBelibayarStaticQR(ctx context.Context, page, perPage int, status, search string) ([]entities.BelibayarStaticQR, sharedmodel.PaginationMeta, error) {
	apply := func(q *bun.SelectQuery) *bun.SelectQuery {
		if status != "" && status != "all" {
			q = q.Where("bs.status = ?", status)
		}
		if search != "" {
			like := "%" + strings.ToLower(search) + "%"
			q = q.Where("(LOWER(bs.label) LIKE ? OR LOWER(bs.reference) LIKE ?)", like, like)
		}
		return q
	}
	total, err := apply(r.db.NewSelect().TableExpr("billing.belibayar_static_qris AS bs")).Count(ctx)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, err
	}
	var rows []belibayarStaticQRBunModel
	offset := (page - 1) * perPage
	if err := apply(r.db.NewSelect().Model(&rows)).
		OrderExpr("bs.created_at DESC, bs.id DESC").
		Limit(int64(perPage)).Offset(int64(offset)).Scan(ctx); err != nil {
		return nil, sharedmodel.PaginationMeta{}, err
	}
	items := make([]entities.BelibayarStaticQR, 0, len(rows))
	for i := range rows {
		items = append(items, toBelibayarStaticQREntity(rows[i]))
	}
	return items, sharedmodel.NewPaginationMeta(page, perPage, int(total), sharedmodel.MaxDeliverableRows), nil
}

func (r BillingRepository) DeactivateBelibayarStaticQR(ctx context.Context, id uuid.UUID) (entities.BelibayarStaticQR, error) {
	now := time.Now().UTC()
	if _, err := r.db.NewUpdate().Model((*belibayarStaticQRBunModel)(nil)).
		Set("status = 'inactive'").
		Set("deactivated_at = ?", now).
		Set("updated_at = ?", now).
		Where("id = ?", id).
		Exec(ctx); err != nil {
		return entities.BelibayarStaticQR{}, err
	}
	return r.FindBelibayarStaticQRByID(ctx, id)
}

// ---- Webhook idempotency ----------------------------------------------------

func (r BillingRepository) InsertWebhookEvent(ctx context.Context, eventKey, eventType, reference, txID, status string, payload map[string]any) (bool, error) {
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		return false, err
	}
	row := belibayarWebhookEventBunModel{
		ID:            id,
		EventKey:      eventKey,
		EventType:     eventType,
		Reference:     reference,
		TransactionID: txID,
		Status:        status,
		Payload:       marshalJSON(payload),
		ProcessedAt:   time.Now().UTC(),
		CreatedAt:     time.Now().UTC(),
	}
	res, err := r.db.NewInsert().Model(&row).On("CONFLICT (event_key) DO NOTHING").Exec(ctx)
	if err != nil {
		return false, fmt.Errorf("insert webhook event: %w", err)
	}
	aff, _ := res.RowsAffected()
	return aff > 0, nil
}

// ---- Helpers ----------------------------------------------------------------

func lockAndUpdateOrderPaid(ctx context.Context, tx bun.Tx, orderID uuid.UUID) error {
	var ord orderBunModel
	if err := tx.NewSelect().Model(&ord).Where("o.id = ? AND o.deleted_at IS NULL", orderID).For("UPDATE").Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sharedentities.ErrNotFound
		}
		return fmt.Errorf("lock order: %w", err)
	}
	return nil
}

func recomputeOrderPaymentSummary(ctx context.Context, tx bun.Tx, orderID uuid.UUID) error {
	var ord orderBunModel
	if err := tx.NewSelect().Model(&ord).Where("o.id = ?", orderID).Scan(ctx); err != nil {
		return fmt.Errorf("load order for summary: %w", err)
	}

	var verifiedSum int64
	if err := tx.NewSelect().
		TableExpr("billing.payments").
		ColumnExpr("COALESCE(SUM(amount), 0)").
		Where("order_id = ? AND is_voided = false AND status = 'verified'", orderID).
		Scan(ctx, &verifiedSum); err != nil {
		return fmt.Errorf("sum verified payments: %w", err)
	}

	payStatus := "unpaid"
	if verifiedSum >= ord.TotalAmount && ord.TotalAmount > 0 {
		payStatus = "paid"
	} else if verifiedSum > 0 {
		payStatus = "partial"
	}
	if ord.PaymentStatus == "refunded" {
		payStatus = "refunded"
	}

	q := tx.NewUpdate().
		Model((*orderBunModel)(nil)).
		Set("paid_amount = ?", verifiedSum).
		Set("payment_status = ?", payStatus).
		Set("updated_at = NOW()")
	if verifiedSum > 0 && payStatus != "refunded" && (ord.Status == "waiting-payment" || ord.Status == "confirmed") {
		q = q.Set("status = ?", "process")
	}
	if _, err := q.Where("id = ?", orderID).Exec(ctx); err != nil {
		return err
	}
	if verifiedSum > 0 && payStatus != "refunded" {
		if err := workingdays.EnsureTimelineStart(ctx, tx, orderID, time.Now().UTC()); err != nil {
			return err
		}
	}
	return nil
}

func toPaymentBunModel(p entities.Payment, payDate time.Time) paymentBunModel {
	return paymentBunModel{
		ID:                      p.ID,
		OrderID:                 p.OrderID,
		Amount:                  p.Amount,
		GrossAmount:             p.GrossAmount,
		GatewayFee:              p.GatewayFee,
		NetAmount:               p.NetAmount,
		PaymentMethod:           string(p.PaymentMethod),
		Status:                  string(p.Status),
		ReferenceNumberEnc:      p.ReferenceNumberEnc,
		ReferenceNumberBlindIdx: p.ReferenceNumberBlindIdx,
		PaymentDate:             payDate,
		ProofFilePathEnc:        p.ProofFilePathEnc,
		ProofAssetID:            p.ProofAssetID,
		RecordedByUserID:        p.RecordedByUserID,
		VerifiedByUserID:        p.VerifiedByUserID,
		VerifiedAt:              p.VerifiedAt,
		VoidReason:              nullableString(p.VoidReason),
		VoidedByUserID:          p.VoidedByUserID,
		VoidedAt:                p.VoidedAt,
		IsVoided:                p.IsVoided,
		GatewayName:             nullableString(p.GatewayName),
		GatewayID:               p.GatewayID,
		GatewayReference:        nullableString(p.GatewayReference),
		GatewayTransactionID:    nullableString(p.GatewayTransactionID),
		GatewayMethodCode:       nullableString(p.GatewayMethodCode),
		GatewayStatus:           gatewayStatusPtr(p.GatewayStatus),
		PaymentLinkURLEnc:       p.PaymentLinkURLEnc,
		PaymentCodeEnc:          p.PaymentCodeEnc,
		PaymentCodeType:         nullableString(p.PaymentCodeType),
		QRContentEnc:            p.QRContentEnc,
		QRURL:                   p.QRURL,
		ExpiresAt:               p.ExpiresAt,
		WebhookRawPayloadEnc:    p.WebhookRawPayloadEnc,
		EncryptedDEK:            p.EncryptedDEK,
		KEKVersion:              p.KEKVersion,
		CreatedAt:               p.CreatedAt,
		UpdatedAt:               p.UpdatedAt,
	}
}

func toPaymentEntity(row paymentBunModel) entities.Payment {
	p := entities.Payment{
		ID:                      row.ID,
		OrderID:                 row.OrderID,
		OrderNumber:             row.OrderNumber,
		CustomerName:            row.CustomerName,
		Amount:                  row.Amount,
		GrossAmount:             row.GrossAmount,
		GatewayFee:              row.GatewayFee,
		NetAmount:               row.NetAmount,
		PaymentMethod:           entities.PaymentMethod(row.PaymentMethod),
		Status:                  entities.PaymentStatus(row.Status),
		ReferenceNumberEnc:      row.ReferenceNumberEnc,
		ReferenceNumberBlindIdx: row.ReferenceNumberBlindIdx,
		PaymentDate:             row.PaymentDate.Format("2006-01-02"),
		ProofFilePathEnc:        row.ProofFilePathEnc,
		ProofAssetID:            row.ProofAssetID,
		RecordedByUserID:        row.RecordedByUserID,
		VerifiedByUserID:        row.VerifiedByUserID,
		VerifiedAt:              row.VerifiedAt,
		VoidedByUserID:          row.VoidedByUserID,
		VoidedAt:                row.VoidedAt,
		IsVoided:                row.IsVoided,
		GatewayID:               row.GatewayID,
		PaymentLinkURLEnc:       row.PaymentLinkURLEnc,
		PaymentCodeEnc:          row.PaymentCodeEnc,
		QRContentEnc:            row.QRContentEnc,
		QRURL:                   row.QRURL,
		ExpiresAt:               row.ExpiresAt,
		WebhookRawPayloadEnc:    row.WebhookRawPayloadEnc,
		EncryptedDEK:            row.EncryptedDEK,
		KEKVersion:              row.KEKVersion,
		CreatedAt:               row.CreatedAt,
		UpdatedAt:               row.UpdatedAt,
	}
	if row.GatewayStatus != nil {
		st := entities.GatewayStatus(*row.GatewayStatus)
		p.GatewayStatus = &st
	}
	if row.VoidReason != nil {
		p.VoidReason = *row.VoidReason
	}
	if row.GatewayName != nil {
		p.GatewayName = *row.GatewayName
	}
	if row.GatewayReference != nil {
		p.GatewayReference = *row.GatewayReference
	}
	if row.GatewayTransactionID != nil {
		p.GatewayTransactionID = *row.GatewayTransactionID
	}
	if row.GatewayMethodCode != nil {
		p.GatewayMethodCode = *row.GatewayMethodCode
	}
	if row.PaymentCodeType != nil {
		p.PaymentCodeType = *row.PaymentCodeType
	}
	return p
}

func toGatewayEntity(row paymentGatewayBunModel) entities.PaymentGateway {
	gw := entities.PaymentGateway{
		ID:                    row.ID,
		Name:                  row.Name,
		Provider:              row.Provider,
		ChannelType:           row.ChannelType,
		Status:                entities.PaymentGatewayStatus(row.Status),
		Environment:           row.Environment,
		IsProdReady:           row.IsProdReady,
		RequiresAPIRepacement: row.RequiresAPIReplacement,
		FeeType:               row.FeeType,
		FeeFlat:               row.FeeFlat,
		FeePercent:            row.FeePercent,
		SettlementDays:        row.SettlementDays,
		MinAmount:             row.MinAmount,
		MaxAmount:             row.MaxAmount,
		APIKeyEnc:             row.APIKeyEnc,
		APISecretEnc:          row.APISecretEnc,
		WebhookSecretEnc:      row.WebhookSecretEnc,
		EncryptedDEK:          row.EncryptedDEK,
		KEKVersion:            row.KEKVersion,
		CreatedAt:             row.CreatedAt,
		UpdatedAt:             row.UpdatedAt,
	}
	gw.LogoURL = derefString(row.LogoURL)
	gw.Description = derefString(row.Description)
	gw.FeeBearer = derefString(row.FeeBearer)
	gw.SettlementSLA = derefString(row.SettlementSLA)
	gw.Instructions = derefString(row.Instructions)
	gw.MethodTypeCode = derefString(row.MethodTypeCode)
	return gw
}

func toGatewayBunModel(g entities.PaymentGateway) paymentGatewayBunModel {
	return paymentGatewayBunModel{
		ID:                     g.ID,
		Name:                   g.Name,
		Provider:               g.Provider,
		ChannelType:            g.ChannelType,
		Status:                 string(g.Status),
		Environment:            g.Environment,
		IsProdReady:            g.IsProdReady,
		RequiresAPIReplacement: g.RequiresAPIRepacement,
		LogoURL:                nullableString(g.LogoURL),
		Description:            nullableString(g.Description),
		FeeType:                g.FeeType,
		FeeFlat:                g.FeeFlat,
		FeePercent:             g.FeePercent,
		FeeBearer:              nullableString(g.FeeBearer),
		SettlementDays:         g.SettlementDays,
		SettlementSLA:          nullableString(g.SettlementSLA),
		MinAmount:              g.MinAmount,
		MaxAmount:              g.MaxAmount,
		Instructions:           nullableString(g.Instructions),
		MethodTypeCode:         nullableString(g.MethodTypeCode),
		APIKeyEnc:              g.APIKeyEnc,
		APISecretEnc:           g.APISecretEnc,
		WebhookSecretEnc:       g.WebhookSecretEnc,
		EncryptedDEK:           g.EncryptedDEK,
		KEKVersion:             g.KEKVersion,
		CreatedAt:              g.CreatedAt,
		UpdatedAt:              g.UpdatedAt,
	}
}

func toBillingOrderSummary(o orderBunModel) entities.OrderBillingSummary {
	pending := o.TotalAmount - o.PaidAmount
	if pending < 0 {
		pending = 0
	}
	return entities.OrderBillingSummary{
		ID:                   o.ID,
		OrderNumber:          o.OrderNumber,
		CustomerID:           o.CustomerID,
		CustomerNameSnapshot: o.CustomerNameSnapshot,
		Status:               o.Status,
		PaymentStatus:        o.PaymentStatus,
		TotalAmount:          o.TotalAmount,
		DPTargetAmount:       o.DPTargetAmount,
		PaidAmount:           o.PaidAmount,
		PendingAmount:        pending,
		Deadline:             o.Deadline.Format("2006-01-02"),
		CreatedAt:            o.CreatedAt,
	}
}

func toBelibayarTransactionBun(t entities.BelibayarTransaction) belibayarTransactionBunModel {
	return belibayarTransactionBunModel{
		ID:                t.ID,
		Kind:              t.Kind,
		Reference:         t.Reference,
		ProviderID:        t.ProviderID,
		PaymentID:         t.PaymentID,
		OrderID:           t.OrderID,
		PaymentMethod:     t.PaymentMethod,
		PaymentChannel:    t.PaymentChannel,
		Status:            t.Status,
		Amount:            t.Amount,
		BaseAmount:        t.BaseAmount,
		CustomerFee:       t.CustomerFee,
		ProviderFee:       t.ProviderFee,
		FeeBearer:         t.FeeBearer,
		NetCredit:         t.NetCredit,
		Currency:          t.Currency,
		CustomerName:      t.CustomerName,
		CustomerEmail:     t.CustomerEmail,
		CustomerPhone:     t.CustomerPhone,
		PaymentURL:        t.PaymentURL,
		QRContent:         t.QRContent,
		QRURL:             t.QRURL,
		VANumber:          t.VANumber,
		StaticQRReference: t.StaticQRReference,
		StaticQRLabel:     t.StaticQRLabel,
		ExpiresAt:         t.ExpiresAt,
		PaidAt:            t.PaidAt,
		Raw:               marshalJSON(t.Raw),
		Meta:              marshalJSON(t.Meta),
		CreatedAt:         t.CreatedAt,
		UpdatedAt:         t.UpdatedAt,
	}
}

func toBelibayarTransactionEntity(row belibayarTransactionBunModel) entities.BelibayarTransaction {
	return entities.BelibayarTransaction{
		ID:                row.ID,
		Kind:              row.Kind,
		Reference:         row.Reference,
		ProviderID:        row.ProviderID,
		PaymentID:         row.PaymentID,
		OrderID:           row.OrderID,
		PaymentMethod:     row.PaymentMethod,
		PaymentChannel:    row.PaymentChannel,
		Status:            row.Status,
		Amount:            row.Amount,
		BaseAmount:        row.BaseAmount,
		CustomerFee:       row.CustomerFee,
		ProviderFee:       row.ProviderFee,
		FeeBearer:         row.FeeBearer,
		NetCredit:         row.NetCredit,
		Currency:          row.Currency,
		CustomerName:      row.CustomerName,
		CustomerEmail:     row.CustomerEmail,
		CustomerPhone:     row.CustomerPhone,
		PaymentURL:        row.PaymentURL,
		QRContent:         row.QRContent,
		QRURL:             row.QRURL,
		VANumber:          row.VANumber,
		StaticQRReference: row.StaticQRReference,
		StaticQRLabel:     row.StaticQRLabel,
		ExpiresAt:         row.ExpiresAt,
		PaidAt:            row.PaidAt,
		Raw:               unmarshalJSONMap(row.Raw),
		Meta:              unmarshalJSONMap(row.Meta),
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
	}
}

func toBelibayarPaymentLinkBun(l entities.BelibayarPaymentLink) belibayarPaymentLinkBunModel {
	return belibayarPaymentLinkBunModel{
		ID:                 l.ID,
		Reference:          l.Reference,
		LinkID:             l.LinkID,
		PaymentLinkURL:     l.PaymentLinkURL,
		Amount:             l.Amount,
		BaseAmount:         l.BaseAmount,
		CustomerFee:        l.CustomerFee,
		Currency:           firstNonEmpty(l.Currency, "IDR"),
		ChannelsAllowed:    marshalJSON(l.ChannelsAllowed),
		Description:        l.Description,
		CustomerName:       l.CustomerName,
		CustomerEmail:      l.CustomerEmail,
		CustomerPhone:      l.CustomerPhone,
		ExpiryMinutes:      l.ExpiryMinutes,
		Status:             firstNonEmpty(l.Status, "active"),
		ExpiresAt:          l.ExpiresAt,
		PaidAt:             l.PaidAt,
		TransactionID:      l.TransactionID,
		TransactionPayload: marshalJSON(l.Transaction),
		CreatedByUserID:    l.CreatedByUserID,
		CreatedAt:          l.CreatedAt,
		UpdatedAt:          l.UpdatedAt,
	}
}

func toBelibayarPaymentLinkEntity(row belibayarPaymentLinkBunModel) entities.BelibayarPaymentLink {
	var channels []string
	_ = json.Unmarshal(row.ChannelsAllowed, &channels)
	return entities.BelibayarPaymentLink{
		ID:              row.ID,
		Reference:       row.Reference,
		LinkID:          row.LinkID,
		PaymentLinkURL:  row.PaymentLinkURL,
		Amount:          row.Amount,
		BaseAmount:      row.BaseAmount,
		CustomerFee:     row.CustomerFee,
		Currency:        row.Currency,
		ChannelsAllowed: channels,
		Description:     row.Description,
		CustomerName:    row.CustomerName,
		CustomerEmail:   row.CustomerEmail,
		CustomerPhone:   row.CustomerPhone,
		ExpiryMinutes:   row.ExpiryMinutes,
		Status:          row.Status,
		ExpiresAt:       row.ExpiresAt,
		PaidAt:          row.PaidAt,
		TransactionID:   row.TransactionID,
		Transaction:     unmarshalJSONMap(row.TransactionPayload),
		CreatedByUserID: row.CreatedByUserID,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
}

func toBelibayarStaticQREntity(row belibayarStaticQRBunModel) entities.BelibayarStaticQR {
	return entities.BelibayarStaticQR{
		ID:              row.ID,
		Reference:       row.Reference,
		MerchantRef:     derefString(row.MerchantRef),
		Label:           row.Label,
		QRContent:       row.QRContent,
		Status:          row.Status,
		DeactivatedAt:   row.DeactivatedAt,
		CreatedByUserID: row.CreatedByUserID,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
}

func nullableString(v string) *string {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	return &v
}

func derefString(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func gatewayStatusPtr(v *entities.GatewayStatus) *string {
	if v == nil {
		return nil
	}
	s := string(*v)
	return &s
}

func marshalJSON(v any) json.RawMessage {
	if v == nil {
		return json.RawMessage("{}")
	}
	if raw, ok := v.(json.RawMessage); ok {
		if len(raw) == 0 {
			return json.RawMessage("{}")
		}
		return raw
	}
	b, err := json.Marshal(v)
	if err != nil || len(b) == 0 {
		return json.RawMessage("{}")
	}
	return b
}

func unmarshalJSONMap(raw json.RawMessage) map[string]any {
	if len(raw) == 0 {
		return map[string]any{}
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return map[string]any{}
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// ---- Manual transfer bank accounts ----------------------------------------

func (r BillingRepository) ListGatewayAccounts(ctx context.Context, gatewayID uuid.UUID) ([]entities.PaymentGatewayAccount, error) {
	var rows []paymentGatewayAccountBunModel
	q := r.db.NewSelect().
		TableExpr("billing.payment_gateway_accounts AS pga").
		ColumnExpr("pga.*, pg.name AS gateway_name").
		Join("JOIN billing.payment_gateways AS pg ON pg.id = pga.gateway_id")
	if gatewayID != uuid.Nil {
		q = q.Where("pga.gateway_id = ?", gatewayID)
	}
	if err := q.OrderExpr("pga.is_primary DESC, pga.sort_order ASC, pga.created_at ASC, pga.id ASC").Scan(ctx, &rows); err != nil {
		return nil, fmt.Errorf("list gateway accounts: %w", err)
	}
	out := make([]entities.PaymentGatewayAccount, 0, len(rows))
	for _, row := range rows {
		out = append(out, toGatewayAccountEntity(row))
	}
	return out, nil
}

func (r BillingRepository) ListActiveManualTransferAccounts(ctx context.Context) ([]entities.PaymentGatewayAccount, error) {
	var rows []paymentGatewayAccountBunModel
	if err := r.db.NewSelect().
		TableExpr("billing.payment_gateway_accounts AS pga").
		ColumnExpr("pga.*, pg.name AS gateway_name").
		Join("JOIN billing.payment_gateways AS pg ON pg.id = pga.gateway_id").
		Where("pga.is_active = TRUE").
		Where("pg.status = 'active'").
		Where("LOWER(pg.provider) = 'manual transfer'").
		Where("pg.channel_type = 'bank_transfer'").
		OrderExpr("pga.is_primary DESC, pga.sort_order ASC, pga.created_at ASC, pga.id ASC").
		Scan(ctx, &rows); err != nil {
		return nil, fmt.Errorf("list active manual transfer accounts: %w", err)
	}
	out := make([]entities.PaymentGatewayAccount, 0, len(rows))
	for _, row := range rows {
		out = append(out, toGatewayAccountEntity(row))
	}
	return out, nil
}

func (r BillingRepository) FindGatewayAccountByID(ctx context.Context, gatewayID, accountID uuid.UUID) (entities.PaymentGatewayAccount, error) {
	var row paymentGatewayAccountBunModel
	err := r.db.NewSelect().
		TableExpr("billing.payment_gateway_accounts AS pga").
		ColumnExpr("pga.*, pg.name AS gateway_name").
		Join("JOIN billing.payment_gateways AS pg ON pg.id = pga.gateway_id").
		Where("pga.id = ? AND pga.gateway_id = ?", accountID, gatewayID).
		Scan(ctx, &row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.PaymentGatewayAccount{}, sharedentities.ErrNotFound
		}
		return entities.PaymentGatewayAccount{}, fmt.Errorf("find gateway account: %w", err)
	}
	return toGatewayAccountEntity(row), nil
}

func (r BillingRepository) CreateGatewayAccount(ctx context.Context, a entities.PaymentGatewayAccount) (entities.PaymentGatewayAccount, error) {
	now := time.Now().UTC()
	var out entities.PaymentGatewayAccount
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if a.IsPrimary {
			if _, err := tx.NewUpdate().Model((*paymentGatewayAccountBunModel)(nil)).
				Set("is_primary = FALSE").Where("is_primary = TRUE").Exec(ctx); err != nil {
				return fmt.Errorf("clear primary gateway account: %w", err)
			}
		} else if a.IsActive {
			count, err := tx.NewSelect().Model((*paymentGatewayAccountBunModel)(nil)).
				Where("is_primary = TRUE").Count(ctx)
			if err != nil {
				return fmt.Errorf("count primary gateway accounts: %w", err)
			}
			if count == 0 {
				a.IsPrimary = true
			}
		}
		var maxSort sql.NullInt64
		if err := tx.NewSelect().TableExpr("billing.payment_gateway_accounts").
			ColumnExpr("MAX(sort_order)").
			Where("gateway_id = ?", a.GatewayID).Scan(ctx, &maxSort); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("max account sort order: %w", err)
		}
		a.SortOrder = 0
		if maxSort.Valid {
			a.SortOrder = int(maxSort.Int64) + 1
		}
		a.CreatedAt = now
		a.UpdatedAt = now
		row := toGatewayAccountRow(a)
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			return fmt.Errorf("insert gateway account: %w", err)
		}
		out = a
		return nil
	})
	return out, err
}

func (r BillingRepository) UpdateGatewayAccount(ctx context.Context, a entities.PaymentGatewayAccount) (entities.PaymentGatewayAccount, error) {
	now := time.Now().UTC()
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var row paymentGatewayAccountBunModel
		if err := tx.NewSelect().Model(&row).Where("pga.id = ? AND pga.gateway_id = ?", a.ID, a.GatewayID).For("UPDATE").Scan(ctx); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock gateway account: %w", err)
		}
		if a.IsPrimary {
			if _, err := tx.NewUpdate().Model((*paymentGatewayAccountBunModel)(nil)).
				Set("is_primary = FALSE").Where("is_primary = TRUE AND id <> ?", a.ID).Exec(ctx); err != nil {
				return fmt.Errorf("clear primary gateway account: %w", err)
			}
		}
		if _, err := tx.NewUpdate().Model((*paymentGatewayAccountBunModel)(nil)).
			Set("account_number = ?", a.AccountNumber).
			Set("account_holder = ?", a.AccountHolder).
			Set("is_primary = ?", a.IsPrimary).
			Set("is_active = ?", a.IsActive).
			Set("updated_at = ?", now).
			Where("id = ?", a.ID).Exec(ctx); err != nil {
			return fmt.Errorf("update gateway account: %w", err)
		}
		if err := ensurePrimaryGatewayAccount(ctx, tx, a.GatewayID, a.ID); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return entities.PaymentGatewayAccount{}, err
	}
	return r.FindGatewayAccountByID(ctx, a.GatewayID, a.ID)
}

func (r BillingRepository) DeleteGatewayAccount(ctx context.Context, gatewayID, accountID uuid.UUID) error {
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var row paymentGatewayAccountBunModel
		if err := tx.NewSelect().Model(&row).Where("pga.id = ? AND pga.gateway_id = ?", accountID, gatewayID).For("UPDATE").Scan(ctx); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock gateway account: %w", err)
		}
		if _, err := tx.NewDelete().Model((*paymentGatewayAccountBunModel)(nil)).Where("id = ?", accountID).Exec(ctx); err != nil {
			return fmt.Errorf("delete gateway account: %w", err)
		}
		return ensurePrimaryGatewayAccount(ctx, tx, gatewayID, uuid.Nil)
	})
	return err
}

// ensurePrimaryGatewayAccount promotes an active account when no primary exists.
func ensurePrimaryGatewayAccount(ctx context.Context, tx bun.Tx, preferredGatewayID, excludeID uuid.UUID) error {
	count, err := tx.NewSelect().Model((*paymentGatewayAccountBunModel)(nil)).
		Where("is_primary = TRUE").Count(ctx)
	if err != nil {
		return fmt.Errorf("count primary gateway accounts: %w", err)
	}
	if count > 0 {
		return nil
	}
	var candidate struct {
		ID uuid.UUID `bun:"id"`
	}
	q := tx.NewSelect().
		TableExpr("billing.payment_gateway_accounts AS pga").
		Column("pga.id").
		Join("JOIN billing.payment_gateways AS pg ON pg.id = pga.gateway_id").
		Where("pga.is_active = TRUE").
		Where("LOWER(pg.provider) = 'manual transfer' AND pg.channel_type = 'bank_transfer' AND pg.status = 'active'")
	if excludeID != uuid.Nil {
		q = q.Where("pga.id <> ?", excludeID)
	}
	err = q.OrderExpr("CASE WHEN pga.gateway_id = ? THEN 0 ELSE 1 END, pga.sort_order ASC, pga.created_at ASC", preferredGatewayID).
		Limit(1).Scan(ctx, &candidate)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("find next primary gateway account: %w", err)
	}
	if _, err := tx.NewUpdate().Model((*paymentGatewayAccountBunModel)(nil)).
		Set("is_primary = TRUE").Set("updated_at = ?", time.Now().UTC()).
		Where("id = ?", candidate.ID).Exec(ctx); err != nil {
		return fmt.Errorf("promote primary gateway account: %w", err)
	}
	return nil
}

func toGatewayAccountEntity(row paymentGatewayAccountBunModel) entities.PaymentGatewayAccount {
	return entities.PaymentGatewayAccount{
		ID: row.ID, GatewayID: row.GatewayID, GatewayName: row.GatewayName,
		AccountNumber: row.AccountNumber, AccountHolder: row.AccountHolder,
		IsPrimary: row.IsPrimary, IsActive: row.IsActive, SortOrder: row.SortOrder,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func toGatewayAccountRow(a entities.PaymentGatewayAccount) paymentGatewayAccountBunModel {
	return paymentGatewayAccountBunModel{
		ID: a.ID, GatewayID: a.GatewayID, AccountNumber: a.AccountNumber,
		AccountHolder: a.AccountHolder, IsPrimary: a.IsPrimary, IsActive: a.IsActive,
		SortOrder: a.SortOrder, CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt,
	}
}
