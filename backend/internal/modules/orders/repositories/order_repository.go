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

	infracrypto "github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/modules/orders/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	"github.com/hikuga/sewerp/backend/internal/shared/workingdays"
)

type OrderRepository struct {
	db            *bun.DB
	envelope      infracrypto.EnvelopeCrypto
	blindIndexKey []byte
}

func NewOrderRepository(db *bun.DB, envelope infracrypto.EnvelopeCrypto, blindIndexKey []byte) OrderRepository {
	return OrderRepository{
		db:            db,
		envelope:      envelope,
		blindIndexKey: blindIndexKey,
	}
}

func (r OrderRepository) List(ctx context.Context, filter entities.OrderListFilter) ([]entities.Order, int, error) {
	applyFilters := func(q *bun.SelectQuery) *bun.SelectQuery {
		q = q.Where("o.deleted_at IS NULL")
		if filter.Archived == entities.ArchivedActive || filter.Archived == "" {
			q = q.Where("o.is_archived = false")
		} else if filter.Archived == entities.ArchivedArchived {
			q = q.Where("o.is_archived = true")
		}
		if filter.Status != "" && filter.Status != "all" {
			q = q.Where("o.status = ?", filter.Status)
		}
		switch filter.PaymentStatus {
		case entities.PaymentStatusAllUnpaid:
			q = q.Where("o.payment_status IN (?, ?)", string(entities.PaymentStatusUnpaid), string(entities.PaymentStatusPartial))
		case string(entities.PaymentStatusUnpaid), string(entities.PaymentStatusPartial), string(entities.PaymentStatusPaid):
			q = q.Where("o.payment_status = ?", filter.PaymentStatus)
		}
		if len(filter.CustomerIDs) > 0 {
			q = q.Where("o.customer_id IN (?)", bun.In(filter.CustomerIDs))
		}
		if filter.HasPriceList == "yes" {
			q = q.Where("o.price_list_id IS NOT NULL")
		} else if filter.HasPriceList == "no" {
			q = q.Where("o.price_list_id IS NULL")
		}
		if filter.Search != "" {
			like := "%" + filter.Search + "%"
			q = q.Where("(o.code ILIKE ? OR o.order_number ILIKE ? OR o.customer_name_snapshot ILIKE ?)", like, like, like)
		}
		return q
	}
	q := applyFilters(r.db.NewSelect().Model((*OrderBunModel)(nil)))

	// COUNT(*) OVER() computes the total before LIMIT/OFFSET: one round-trip
	// instead of a separate Count query. The explicit o.* keeps the model
	// columns selected (ColumnExpr switches bun to explicit select mode).
	q = q.ColumnExpr("o.*, COUNT(*) OVER() AS total_matching")

	dir := "DESC"
	if filter.SortDir == "asc" {
		dir = "ASC"
	}
	col := "o.created_at"
	switch filter.SortBy {
	case "grand_total":
		col = "o.grand_total"
	case "status":
		col = "o.status"
	case "customer_name":
		col = "o.customer_name_snapshot"
	}

	var rows []OrderBunModel
	offset := (filter.Page - 1) * filter.PerPage
	if err := q.OrderExpr(fmt.Sprintf("%s %s", col, dir)).Limit(int64(filter.PerPage)).Offset(int64(offset)).Scan(ctx, &rows); err != nil {
		return nil, 0, err
	}

	total := 0
	if len(rows) > 0 {
		total = rows[0].TotalMatching
	} else if offset > 0 {
		// Empty page beyond the end: recover the real total via a plain count.
		total64, err := applyFilters(r.db.NewSelect().Model((*OrderBunModel)(nil))).Count(ctx)
		if err != nil {
			return nil, 0, err
		}
		out, err := r.hydrateOrders(ctx, rows)
		if err != nil {
			return nil, 0, err
		}
		return out, int(total64), nil
	}

	out, err := r.hydrateOrders(ctx, rows)
	if err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

func (r OrderRepository) FindByID(ctx context.Context, id uuid.UUID) (entities.Order, error) {
	var row OrderBunModel
	err := r.db.NewSelect().Model(&row).Where("o.id = ? AND o.deleted_at IS NULL", id).Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.Order{}, sharedentities.ErrNotFound
		}
		return entities.Order{}, err
	}
	return r.hydrateOrder(ctx, row, true)
}

func (r OrderRepository) FindByCode(ctx context.Context, code string) (entities.Order, error) {
	var row OrderBunModel
	err := r.db.NewSelect().Model(&row).Where("UPPER(o.code) = UPPER(?) AND o.deleted_at IS NULL", strings.TrimSpace(code)).Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.Order{}, sharedentities.ErrNotFound
		}
		return entities.Order{}, err
	}
	return r.hydrateOrder(ctx, row, true)
}

func (r OrderRepository) ListUnlinkedShipmentOrderIDs(ctx context.Context) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := r.db.NewSelect().
		TableExpr("ordering.order_shipments AS os").
		Column("os.order_id").
		Join("JOIN ordering.orders AS o ON o.id = os.order_id").
		Where("os.fulfillment_shipment_id IS NULL AND o.deleted_at IS NULL").
		OrderExpr("os.shipped_at ASC").
		Scan(ctx, &ids)
	return ids, err
}

func (r OrderRepository) LinkFulfillmentShipment(ctx context.Context, orderShipmentID, fulfillmentShipmentID uuid.UUID, courierName, serviceName string) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		// Lock baris shipment lebih dulu agar dua sinkronisasi bersamaan
		// tidak menimpa fulfillment_shipment_id satu sama lain.
		var locked OrderShipmentBunModel
		err := tx.NewSelect().Model(&locked).
			Column("id").
			Where("id = ?", orderShipmentID).
			For("UPDATE").
			Scan(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return err
		}
		q := tx.NewUpdate().
			Model((*OrderShipmentBunModel)(nil)).
			Set("fulfillment_shipment_id = ?", fulfillmentShipmentID).
			Where("id = ?", orderShipmentID)
		if strings.TrimSpace(courierName) != "" {
			q = q.Set("courier_name = ?", strings.TrimSpace(courierName))
		}
		if strings.TrimSpace(serviceName) != "" {
			q = q.Set("service_name = ?", strings.TrimSpace(serviceName))
		}
		_, err = q.Exec(ctx)
		return err
	})
}

func (r OrderRepository) AvailableCustomers(ctx context.Context) ([]entities.AvailableCustomer, error) {
	var rows []entities.AvailableCustomer
	err := r.db.NewSelect().
		TableExpr("ordering.orders AS o").
		ColumnExpr("DISTINCT o.customer_id AS id, o.customer_code AS code, o.customer_name_snapshot AS name").
		Where("o.deleted_at IS NULL").
		OrderExpr("o.customer_name_snapshot ASC").
		Scan(ctx, &rows)
	return rows, err
}

func (r OrderRepository) GetLastOrderChainTip(ctx context.Context) (uuid.UUID, string, error) {
	var row struct {
		ID        uuid.UUID `bun:"id"`
		OrderHash string    `bun:"order_hash"`
	}
	err := r.db.NewSelect().
		TableExpr("ordering.orders").
		Column("id", "order_hash").
		OrderExpr("created_at DESC").
		Limit(1).
		Scan(ctx, &row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return uuid.Nil, entities.GenesisPrevHash, nil
		}
		return uuid.Nil, "", err
	}
	if row.OrderHash == "" {
		return row.ID, entities.GenesisPrevHash, nil
	}
	return row.ID, row.OrderHash, nil
}

func (r OrderRepository) Create(ctx context.Context, order entities.Order, genesisBlock entities.OrderBlock) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		row, err := r.encryptOrderModel(order)
		if err != nil {
			return err
		}
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			return err
		}
		if err := r.insertItems(ctx, tx, order.ID, order.Items); err != nil {
			return err
		}
		if err := r.upsertTimeline(ctx, tx, order.ID, order.EstimatedDays, order.EstimatedEndDate); err != nil {
			return err
		}
		return r.insertBlock(ctx, tx, genesisBlock)
	})
}

func (r OrderRepository) UpdateDraft(ctx context.Context, order entities.Order, block entities.OrderBlock) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		row, err := r.encryptOrderModel(order)
		if err != nil {
			return err
		}
		if _, err := tx.NewUpdate().Model(&row).
			Column("name_enc", "name_blind_index", "price_list_id", "price_list_name_enc", "description_enc",
				"shipping_fee", "per_order_surcharge_ids", "subtotal_items", "total_per_order_surcharges",
				"grand_total", "total_amount", "dp_target_amount", "deadline", "updated_at").
			Where("id = ?", order.ID).
			Exec(ctx); err != nil {
			return err
		}
		if _, err := tx.NewDelete().Model((*OrderItemBunModel)(nil)).Where("order_id = ?", order.ID).Exec(ctx); err != nil {
			return err
		}
		if err := r.insertItems(ctx, tx, order.ID, order.Items); err != nil {
			return err
		}
		if err := r.upsertTimeline(ctx, tx, order.ID, order.EstimatedDays, order.EstimatedEndDate); err != nil {
			return err
		}
		return r.insertBlock(ctx, tx, block)
	})
}

func (r OrderRepository) SetArchived(ctx context.Context, id uuid.UUID, archived bool, block entities.OrderBlock) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewUpdate().Model((*OrderBunModel)(nil)).
			Set("is_archived = ?", archived).
			Set("updated_at = ?", time.Now().UTC()).
			Where("id = ?", id).
			Exec(ctx); err != nil {
			return err
		}
		return r.insertBlock(ctx, tx, block)
	})
}

func (r OrderRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		// Lock baris order dan tolak penghapusan bila sudah terhapus
		// (deleted_at IS NULL) agar idempoten terhadap soft delete ganda.
		var locked OrderBunModel
		err := tx.NewSelect().Model(&locked).
			Column("id").
			Where("id = ? AND deleted_at IS NULL", id).
			For("UPDATE").
			Scan(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return err
		}
		_, err = tx.NewDelete().Model((*OrderBunModel)(nil)).Where("id = ?", id).Exec(ctx)
		return err
	})
}

// AppendBlockAndUpdateStatus memperbarui status order (dan kolom pembayaran
// bila payAmount diisi) dalam satu transaksi. Baris order dikunci FOR UPDATE
// dan newPaid/paid_amount dihitung ulang di dalam tx dari baris yang ter-lock
// sehingga dua pembayaran bersamaan tidak saling menimpa (lost update).
// blockOnPendingQRIS menolak transaksi bila masih ada pembayaran QRIS
// pending — dipakai jalur PayOrder (pembayaran manual/cash dari halaman
// pembayaran order).
func (r OrderRepository) AppendBlockAndUpdateStatus(
	ctx context.Context,
	id uuid.UUID,
	nextStatus entities.OrderWorkflowStatus,
	qcReady *bool,
	payAmount *int64,
	shipment *entities.OrderShipment,
	block entities.OrderBlock,
	blockOnPendingQRIS bool,
) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		// Lock order row lebih dulu untuk menyerialisasi seluruh mutasi
		// status/paid_amount pada order ini (urutan lock: order saja — tidak
		// berlawanan dengan billing yang mengunci payment -> order).
		var locked OrderBunModel
		if err := tx.NewSelect().Model(&locked).
			Column("id").
			Where("id = ?", id).
			For("UPDATE").
			Scan(ctx); err != nil {
			return err
		}

		if blockOnPendingQRIS {
			var pendingCount int
			err := tx.NewSelect().
				TableExpr("billing.payments").
				ColumnExpr("COUNT(*)").
				Where("order_id = ? AND is_voided = false AND status = 'recorded' AND gateway_status = 'pending'", id).
				Scan(ctx, &pendingCount)
			if err != nil {
				return fmt.Errorf("check pending qris payment: %w", err)
			}
			if pendingCount > 0 {
				return fmt.Errorf("%w: masih ada pembayaran QRIS pending untuk order ini. Batalkan (void) pembayaran pending atau lanjutkan pembayaran tersebut", sharedentities.ErrPaymentPending)
			}
		}

		q := tx.NewUpdate().Model((*OrderBunModel)(nil)).
			Set("status = ?", string(nextStatus)).
			Set("updated_at = ?", time.Now().UTC()).
			Where("id = ?", id)
		if qcReady != nil {
			q = q.Set("qc_ready = ?", *qcReady)
		}
		if payAmount != nil {
			var totals struct {
				GrandTotal  int64 `bun:"grand_total"`
				TotalAmount int64 `bun:"total_amount"`
				PaidAmount  int64 `bun:"paid_amount"`
			}
			// Baris order sudah ter-lock FOR UPDATE di atas, jadi pembacaan
			// ini konsisten terhadap pembayaran bersamaan.
			if err := tx.NewSelect().TableExpr("ordering.orders").Column("grand_total", "total_amount", "paid_amount").Where("id = ?", id).Scan(ctx, &totals); err != nil {
				return err
			}
			effectiveTotal := totals.GrandTotal
			if effectiveTotal <= 0 {
				effectiveTotal = totals.TotalAmount
			}
			newPaid := totals.PaidAmount + *payAmount
			if newPaid > effectiveTotal && effectiveTotal > 0 {
				newPaid = effectiveTotal
			}
			payStatus := "unpaid"
			if newPaid >= effectiveTotal && effectiveTotal > 0 {
				payStatus = "paid"
			} else if newPaid > 0 {
				payStatus = "partial"
			}
			q = q.Set("paid_amount = ?", newPaid).Set("payment_status = ?", payStatus)
		}
		if _, err := q.Exec(ctx); err != nil {
			return err
		}
		if payAmount != nil && *payAmount > 0 {
			if err := r.insertOrderPaymentRecord(ctx, tx, id, *payAmount, block); err != nil {
				return err
			}
			if err := workingdays.EnsureTimelineStart(ctx, tx, id, block.CreatedAt); err != nil {
				return err
			}
		}
		if shipment != nil {
			sModel, err := r.encryptShipmentModel(*shipment)
			if err != nil {
				return err
			}
			if _, err := tx.NewInsert().Model(&sModel).Exec(ctx); err != nil {
				return err
			}
		}
		return r.insertBlock(ctx, tx, block)
	})
}

func (r OrderRepository) encryptOrderModel(o entities.Order) (OrderBunModel, error) {
	dek, err := r.envelope.GenerateDEK()
	if err != nil {
		return OrderBunModel{}, err
	}
	defer infracrypto.ZeroBytes(dek)

	wrappedDEK, kekVer, err := r.envelope.WrapDEK(dek, o.ID.String())
	if err != nil {
		return OrderBunModel{}, err
	}

	nameEnc, err := r.envelope.EncryptField(dek, o.Name, o.ID.String()+":name")
	if err != nil {
		return OrderBunModel{}, err
	}
	custNameEnc, err := r.envelope.EncryptField(dek, o.CustomerName, o.ID.String()+":customer_name")
	if err != nil {
		return OrderBunModel{}, err
	}
	plNameEnc, err := r.envelope.EncryptField(dek, o.PriceListName, o.ID.String()+":price_list_name")
	if err != nil {
		return OrderBunModel{}, err
	}
	descEnc, err := r.envelope.EncryptField(dek, o.Description, o.ID.String()+":description")
	if err != nil {
		return OrderBunModel{}, err
	}

	paymentStatus := "unpaid"
	if o.PaidAmount >= o.GrandTotal && o.GrandTotal > 0 {
		paymentStatus = "paid"
	} else if o.PaidAmount > 0 {
		paymentStatus = "partial"
	}

	return OrderBunModel{
		ID:                      o.ID,
		OrderNumber:             o.Code,
		Code:                    o.Code,
		CustomerID:              o.CustomerID,
		CustomerNameSnapshot:    o.CustomerName,
		CustomerNameEnc:         custNameEnc,
		CustomerCode:            o.CustomerCode,
		NameEnc:                 nameEnc,
		NameBlindIndex:          infracrypto.ComputeBlindIndex(r.blindIndexKey, o.Name),
		PriceListID:             o.PriceListID,
		PriceListNameEnc:        plNameEnc,
		DescriptionEnc:          descEnc,
		Status:                  string(o.Status),
		PaymentStatus:           paymentStatus,
		TotalAmount:             o.GrandTotal,
		DPTargetAmount:          o.GrandTotal / 2,
		PaidAmount:              o.PaidAmount,
		ShippingFee:             o.ShippingFee,
		PerOrderSurchargeIDs:    o.PerOrderSurchargeIDs,
		SubtotalItems:           o.SubtotalItems,
		TotalPerOrderSurcharges: o.TotalPerOrderSurcharges,
		GrandTotal:              o.GrandTotal,
		IsArchived:              o.IsArchived,
		QCReady:                 o.QCReady,
		PrevOrderID:             o.PrevOrderID,
		OrderHash:               o.OrderHash,
		EncryptedDEK:            wrappedDEK,
		KEKVersion:              kekVer,
		Deadline: func() time.Time {
			if !o.Deadline.IsZero() {
				return o.Deadline
			}
			return o.CreatedAt.Add(7 * 24 * time.Hour)
		}(),
		CreatedAt:               o.CreatedAt,
		UpdatedAt:               o.UpdatedAt,
	}, nil
}

func (r OrderRepository) encryptShipmentModel(s entities.OrderShipment) (OrderShipmentBunModel, error) {
	dek, err := r.envelope.GenerateDEK()
	if err != nil {
		return OrderShipmentBunModel{}, err
	}
	defer infracrypto.ZeroBytes(dek)

	wrappedDEK, kekVer, err := r.envelope.WrapDEK(dek, s.ID.String())
	if err != nil {
		return OrderShipmentBunModel{}, err
	}

	awbEnc, err := r.envelope.EncryptField(dek, s.TrackingNumber, s.ID.String()+":tracking_number")
	if err != nil {
		return OrderShipmentBunModel{}, err
	}
	photosJSON, _ := json.Marshal(s.ReceiptPhotos)
	photosEnc, err := r.envelope.EncryptField(dek, string(photosJSON), s.ID.String()+":receipt_photos")
	if err != nil {
		return OrderShipmentBunModel{}, err
	}

	return OrderShipmentBunModel{
		ID:                     s.ID,
		OrderID:                s.OrderID,
		FulfillmentShipmentID:  s.FulfillmentShipmentID,
		CourierID:              s.CourierID,
		CourierName:            s.CourierName,
		ServiceID:              s.ServiceID,
		ServiceName:            s.ServiceName,
		WeightGrams:            s.WeightGrams,
		LengthCm:               s.LengthCm,
		WidthCm:                s.WidthCm,
		HeightCm:               s.HeightCm,
		DimensionsCm:           s.DimensionsCm,
		TrackingNumberEnc:      awbEnc,
		TrackingNumberBlindIdx: infracrypto.ComputeBlindIndex(r.blindIndexKey, s.TrackingNumber),
		ReceiptPhotosEnc:       photosEnc,
		EncryptedDEK:           wrappedDEK,
		KEKVersion:             kekVer,
		ShippedAt:              s.ShippedAt,
	}, nil
}

func (r OrderRepository) insertItems(ctx context.Context, tx bun.Tx, orderID uuid.UUID, items []entities.OrderItem) error {
	for _, it := range items {
		dek, err := r.envelope.GenerateDEK()
		if err != nil {
			return err
		}
		wrappedDEK, kekVer, err := r.envelope.WrapDEK(dek, it.ID.String())
		if err != nil {
			infracrypto.ZeroBytes(dek)
			return err
		}
		prodEnc, _ := r.envelope.EncryptField(dek, it.ProductName, it.ID.String()+":product_name")
		descEnc, _ := r.envelope.EncryptField(dek, it.Description, it.ID.String()+":description")
		mockJSON, _ := json.Marshal(it.Mockups)
		mockEnc, _ := r.envelope.EncryptField(dek, string(mockJSON), it.ID.String()+":mockups")
		infracrypto.ZeroBytes(dek)

		itemModel := OrderItemBunModel{
			ID:                  it.ID,
			OrderID:             orderID,
			PriceListItemID:     it.PriceListItemID,
			SKU:                 it.SKU,
			ProductNameEnc:      prodEnc,
			DescriptionEnc:      descEnc,
			MockupsEnc:          mockEnc,
			PerItemSurchargeIDs: it.PerItemSurchargeIDs,
			TotalQty:            it.TotalQty,
			Subtotal:            it.Subtotal,
			EncryptedDEK:        wrappedDEK,
			KEKVersion:          kekVer,
			CreatedAt:           time.Now().UTC(),
			UpdatedAt:           time.Now().UTC(),
		}
		if _, err := tx.NewInsert().Model(&itemModel).Exec(ctx); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO ordering.order_item_estimates (order_item_id, base_days, surcharge_days, total_days, updated_at)
			 VALUES (?, ?, ?, ?, NOW())`,
			it.ID, it.BaseDays, it.SurchargeDays, it.EstimatedDays); err != nil {
			return err
		}
		for _, sz := range it.Sizes {
			szModel := OrderItemSizeBunModel{
				ID:                  sz.ID,
				OrderItemID:         it.ID,
				Size:                sz.Size,
				Qty:                 sz.Qty,
				UnitPrice:           sz.UnitPrice,
				PerSizeSurchargeIDs: sz.PerSizeSurchargeIDs,
				Subtotal:            sz.Subtotal,
			}
			if _, err := tx.NewInsert().Model(&szModel).Exec(ctx); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r OrderRepository) insertBlock(ctx context.Context, tx bun.Tx, blk entities.OrderBlock) error {
	dek, err := r.envelope.GenerateDEK()
	if err != nil {
		return err
	}
	defer infracrypto.ZeroBytes(dek)

	wrappedDEK, kekVer, err := r.envelope.WrapDEK(dek, blk.ID.String())
	if err != nil {
		return err
	}
	payloadEnc, err := r.envelope.EncryptField(dek, blk.PayloadJSON, blk.ID.String()+":payload")
	if err != nil {
		return err
	}

	bModel := OrderBlockBunModel{
		ID:           blk.ID,
		OrderID:      blk.OrderID,
		BlockIndex:   blk.BlockIndex,
		PrevBlockID:  blk.PrevBlockID,
		PrevHash:     blk.PrevHash,
		BlockHash:    blk.BlockHash,
		EventType:    blk.EventType,
		FromStatus:   blk.FromStatus,
		ToStatus:     blk.ToStatus,
		ActionLabel:  blk.ActionLabel,
		PayloadEnc:   payloadEnc,
		EncryptedDEK: wrappedDEK,
		KEKVersion:   kekVer,
		ActorName:    blk.ActorName,
		CreatedAt:    blk.CreatedAt,
	}
	_, err = tx.NewInsert().Model(&bModel).Exec(ctx)
	return err
}

// decryptOrderHeader unwraps the order DEK and decrypts header fields,
// falling back to snapshot/plaintext columns when decryption fails.
func (r OrderRepository) decryptOrderHeader(row OrderBunModel) (name, custName, plName, desc string) {
	name = row.OrderNumber
	custName = row.CustomerNameSnapshot
	if row.EncryptedDEK != "" {
		dek, err := r.envelope.UnwrapDEK(row.EncryptedDEK, row.KEKVersion, row.ID.String())
		if err == nil {
			defer infracrypto.ZeroBytes(dek)
			if v, err := r.envelope.DecryptField(dek, row.NameEnc, row.ID.String()+":name"); err == nil {
				name = v
			}
			if v, err := r.envelope.DecryptField(dek, row.CustomerNameEnc, row.ID.String()+":customer_name"); err == nil {
				custName = v
			}
			if v, err := r.envelope.DecryptField(dek, row.PriceListNameEnc, row.ID.String()+":price_list_name"); err == nil {
				plName = v
			}
			if v, err := r.envelope.DecryptField(dek, row.DescriptionEnc, row.ID.String()+":description"); err == nil {
				desc = v
			}
		}
	}
	return name, custName, plName, desc
}

// assembleItems decrypts item rows and groups them by order ID, preserving
// the caller's item ordering. Sizes are fetched in ONE batched query.
func (r OrderRepository) assembleItems(ctx context.Context, itemRows []OrderItemBunModel) map[uuid.UUID][]entities.OrderItem {
	itemIDs := make([]uuid.UUID, 0, len(itemRows))
	for i := range itemRows {
		itemIDs = append(itemIDs, itemRows[i].ID)
	}

	sizeByItem := make(map[uuid.UUID][]entities.OrderItemSize, len(itemIDs))
	estimateByItem := make(map[uuid.UUID]orderItemEstimateRow, len(itemIDs))
	if len(itemIDs) > 0 {
		var szRows []OrderItemSizeBunModel
		_ = r.db.NewSelect().Model(&szRows).Where("ois.order_item_id IN (?)", bun.In(itemIDs)).Scan(ctx)
		for _, sr := range szRows {
			sizeByItem[sr.OrderItemID] = append(sizeByItem[sr.OrderItemID], entities.OrderItemSize{
				ID:                  sr.ID,
				OrderItemID:         sr.OrderItemID,
				Size:                sr.Size,
				Qty:                 sr.Qty,
				UnitPrice:           sr.UnitPrice,
				PerSizeSurchargeIDs: sr.PerSizeSurchargeIDs,
				Subtotal:            sr.Subtotal,
			})
		}
		var estRows []orderItemEstimateRow
		_ = r.db.NewSelect().TableExpr("ordering.order_item_estimates").
			Column("order_item_id", "base_days", "surcharge_days", "total_days").
			Where("order_item_id IN (?)", bun.In(itemIDs)).Scan(ctx, &estRows)
		for _, er := range estRows {
			estimateByItem[er.OrderItemID] = er
		}
	}

	itemsByOrder := make(map[uuid.UUID][]entities.OrderItem, len(itemIDs))
	for _, ir := range itemRows {
		pName, pDesc := "", ""
		var mockups []entities.OrderMockup
		if ir.EncryptedDEK != "" {
			if dek, err := r.envelope.UnwrapDEK(ir.EncryptedDEK, ir.KEKVersion, ir.ID.String()); err == nil {
				if v, err := r.envelope.DecryptField(dek, ir.ProductNameEnc, ir.ID.String()+":product_name"); err == nil {
					pName = v
				}
				if v, err := r.envelope.DecryptField(dek, ir.DescriptionEnc, ir.ID.String()+":description"); err == nil {
					pDesc = v
				}
				if v, err := r.envelope.DecryptField(dek, ir.MockupsEnc, ir.ID.String()+":mockups"); err == nil {
					_ = json.Unmarshal([]byte(v), &mockups)
				}
				infracrypto.ZeroBytes(dek)
			}
		}
		est := estimateByItem[ir.ID]
		itemsByOrder[ir.OrderID] = append(itemsByOrder[ir.OrderID], entities.OrderItem{
			ID:                  ir.ID,
			OrderID:             ir.OrderID,
			PriceListItemID:     ir.PriceListItemID,
			SKU:                 ir.SKU,
			ProductName:         pName,
			Description:         pDesc,
			Mockups:             mockups,
			PerItemSurchargeIDs: ir.PerItemSurchargeIDs,
			BaseDays:            est.BaseDays,
			SurchargeDays:       est.SurchargeDays,
			EstimatedDays:       est.TotalDays,
			Sizes:               sizeByItem[ir.ID],
			TotalQty:            ir.TotalQty,
			Subtotal:            ir.Subtotal,
		})
	}
	return itemsByOrder
}

// hydrateOrders assembles a page of orders with a constant 3 queries (items,
// sizes, payment logs) instead of ~2N+2 per-row queries. Blocks are not
// loaded — list mode, identical to hydrateOrder(includeBlocks=false).
func (r OrderRepository) hydrateOrders(ctx context.Context, rows []OrderBunModel) ([]entities.Order, error) {
	out := make([]entities.Order, 0, len(rows))
	if len(rows) == 0 {
		return out, nil
	}
	orderIDs := make([]uuid.UUID, 0, len(rows))
	for i := range rows {
		orderIDs = append(orderIDs, rows[i].ID)
	}

	var itemRows []OrderItemBunModel
	if err := r.db.NewSelect().Model(&itemRows).Where("oi.order_id IN (?)", bun.In(orderIDs)).OrderExpr("oi.created_at ASC").Scan(ctx); err != nil {
		return nil, fmt.Errorf("hydrate order items: %w", err)
	}
	itemsByOrder := r.assembleItems(ctx, itemRows)
	logsByOrder := r.loadPaymentLogsByOrders(ctx, orderIDs)
	timelines := r.loadTimelinesByOrders(ctx, orderIDs)

	for i := range rows {
		row := &rows[i]
		name, custName, plName, desc := r.decryptOrderHeader(*row)

		code := row.Code
		if code == "" {
			code = row.OrderNumber
		}
		grandTotal := row.GrandTotal
		if grandTotal == 0 {
			grandTotal = row.TotalAmount
		}
		subtotalItems := row.SubtotalItems
		if subtotalItems == 0 {
			subtotalItems = grandTotal
		}
		items := itemsByOrder[row.ID]
		if items == nil {
			items = make([]entities.OrderItem, 0)
		}
		paymentLogs := logsByOrder[row.ID]
		if paymentLogs == nil {
			paymentLogs = make([]entities.OrderPaymentLog, 0)
		}

		ord := entities.Order{
			ID:                      row.ID,
			Code:                    code,
			Name:                    name,
			CustomerID:              row.CustomerID,
			CustomerName:            custName,
			CustomerCode:            row.CustomerCode,
			PriceListID:             row.PriceListID,
			PriceListName:           plName,
			Description:             desc,
			ShippingFee:             row.ShippingFee,
			PerOrderSurchargeIDs:    row.PerOrderSurchargeIDs,
			Items:                   items,
			SubtotalItems:           subtotalItems,
			TotalPerOrderSurcharges: row.TotalPerOrderSurcharges,
			GrandTotal:              grandTotal,
			PaidAmount:              row.PaidAmount,
			Status:                  entities.OrderWorkflowStatus(row.Status),
			IsArchived:              row.IsArchived,
			QCReady:                 row.QCReady,
			PrevOrderID:             row.PrevOrderID,
			OrderHash:               row.OrderHash,
			ChainValid:              true,
			Deadline:                row.Deadline,
			PaymentLogs:             paymentLogs,
			Blocks:                  nil,
			CreatedAt:               row.CreatedAt,
			UpdatedAt:               row.UpdatedAt,
		}
		if tl, ok := timelines[row.ID]; ok {
			applyTimelineToOrder(&ord, tl)
		}
		out = append(out, ord)
	}
	return out, nil
}

func (r OrderRepository) loadShipment(ctx context.Context, orderID uuid.UUID) (entities.OrderShipment, bool, error) {
	var row OrderShipmentBunModel
	err := r.db.NewSelect().Model(&row).Where("os.order_id = ?", orderID).Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.OrderShipment{}, false, nil
		}
		return entities.OrderShipment{}, false, err
	}
	tracking := ""
	photos := make([]entities.OrderReceiptPhoto, 0)
	if row.EncryptedDEK != "" {
		if dek, err := r.envelope.UnwrapDEK(row.EncryptedDEK, row.KEKVersion, row.ID.String()); err == nil {
			if v, err := r.envelope.DecryptField(dek, row.TrackingNumberEnc, row.ID.String()+":tracking_number"); err == nil {
				tracking = v
			}
			if v, err := r.envelope.DecryptField(dek, row.ReceiptPhotosEnc, row.ID.String()+":receipt_photos"); err == nil && v != "" {
				_ = json.Unmarshal([]byte(v), &photos)
			}
			infracrypto.ZeroBytes(dek)
		}
	}
	return entities.OrderShipment{
		ID:                    row.ID,
		OrderID:               row.OrderID,
		FulfillmentShipmentID: row.FulfillmentShipmentID,
		CourierID:             row.CourierID,
		CourierName:           row.CourierName,
		ServiceID:             row.ServiceID,
		ServiceName:           row.ServiceName,
		WeightGrams:           row.WeightGrams,
		LengthCm:              row.LengthCm,
		WidthCm:               row.WidthCm,
		HeightCm:              row.HeightCm,
		DimensionsCm:          row.DimensionsCm,
		TrackingNumber:        tracking,
		ReceiptPhotos:         photos,
		ShippedAt:             row.ShippedAt,
	}, true, nil
}

func (r OrderRepository) hydrateOrder(ctx context.Context, row OrderBunModel, includeBlocks bool) (entities.Order, error) {
	name, custName, plName, desc := r.decryptOrderHeader(row)

	var itemRows []OrderItemBunModel
	_ = r.db.NewSelect().Model(&itemRows).Where("oi.order_id = ?", row.ID).OrderExpr("oi.created_at ASC").Scan(ctx)
	itemsByOrder := r.assembleItems(ctx, itemRows)
	items := itemsByOrder[row.ID]
	if items == nil {
		items = make([]entities.OrderItem, 0)
	}

	var blocks []entities.OrderBlock
	chainValid := true
	if includeBlocks {
		var blkRows []OrderBlockBunModel
		_ = r.db.NewSelect().Model(&blkRows).Where("ob.order_id = ?", row.ID).OrderExpr("ob.block_index ASC").Scan(ctx)
		blocks = make([]entities.OrderBlock, 0, len(blkRows))
		for _, br := range blkRows {
			payload := ""
			if br.EncryptedDEK != "" {
				if dek, err := r.envelope.UnwrapDEK(br.EncryptedDEK, br.KEKVersion, br.ID.String()); err == nil {
					if v, err := r.envelope.DecryptField(dek, br.PayloadEnc, br.ID.String()+":payload"); err == nil {
						payload = v
					}
					infracrypto.ZeroBytes(dek)
				}
			}
			blocks = append(blocks, entities.OrderBlock{
				ID:          br.ID,
				OrderID:     br.OrderID,
				BlockIndex:  br.BlockIndex,
				PrevBlockID: br.PrevBlockID,
				PrevHash:    br.PrevHash,
				BlockHash:   br.BlockHash,
				EventType:   br.EventType,
				FromStatus:  br.FromStatus,
				ToStatus:    br.ToStatus,
				ActionLabel: br.ActionLabel,
				PayloadJSON: payload,
				ActorName:   br.ActorName,
				CreatedAt:   br.CreatedAt,
			})
		}
		chainValid = entities.VerifyOrderBlocks(blocks)
	}

	code := row.Code
	if code == "" {
		code = row.OrderNumber
	}
	grandTotal := row.GrandTotal
	if grandTotal == 0 {
		grandTotal = row.TotalAmount
	}
	subtotalItems := row.SubtotalItems
	if subtotalItems == 0 {
		subtotalItems = grandTotal
	}
	paymentLogs := r.loadPaymentLogs(ctx, row.ID, blocks)
	shipment, hasShipment, err := r.loadShipment(ctx, row.ID)
	if err != nil {
		return entities.Order{}, err
	}
	ord := entities.Order{
		ID:                      row.ID,
		Code:                    code,
		Name:                    name,
		CustomerID:              row.CustomerID,
		CustomerName:            custName,
		CustomerCode:            row.CustomerCode,
		PriceListID:             row.PriceListID,
		PriceListName:           plName,
		Description:             desc,
		ShippingFee:             row.ShippingFee,
		PerOrderSurchargeIDs:    row.PerOrderSurchargeIDs,
		Items:                   items,
		SubtotalItems:           subtotalItems,
		TotalPerOrderSurcharges: row.TotalPerOrderSurcharges,
		GrandTotal:              grandTotal,
		PaidAmount:              row.PaidAmount,
		Status:                  entities.OrderWorkflowStatus(row.Status),
		IsArchived:              row.IsArchived,
		QCReady:                 row.QCReady,
		PrevOrderID:             row.PrevOrderID,
		OrderHash:               row.OrderHash,
		ChainValid:              chainValid,
		Deadline:                row.Deadline,
		PaymentLogs:             paymentLogs,
		Blocks:                  blocks,
		CreatedAt:               row.CreatedAt,
		UpdatedAt:               row.UpdatedAt,
	}
	if tl, ok, err := r.loadTimeline(ctx, row.ID); err != nil {
		return entities.Order{}, err
	} else if ok {
		applyTimelineToOrder(&ord, tl)
	}
	if pauses, err := r.loadPauses(ctx, row.ID); err != nil {
		return entities.Order{}, err
	} else {
		ord.Pauses = pauses
	}
	if hasShipment {
		ord.Shipment = &shipment
	}
	if plan, ok, err := r.loadShippingPlan(ctx, row.ID); err != nil {
		return entities.Order{}, err
	} else if ok {
		ord.ShippingPlan = &plan
	}
	return ord, nil
}

type billingPayRow struct {
	ID               uuid.UUID  `bun:"id"`
	OrderID          uuid.UUID  `bun:"order_id"`
	Amount           int64      `bun:"amount"`
	GatewayFee       int64      `bun:"gateway_fee"`
	NetAmount        int64      `bun:"net_amount"`
	PaymentMethod    string     `bun:"payment_method"`
	Status           string     `bun:"status"`
	GatewayName      *string    `bun:"gateway_name"`
	GatewayReference *string    `bun:"gateway_reference"`
	GatewayStatus    *string    `bun:"gateway_status"`
	ExpiresAt        *time.Time `bun:"expires_at"`
	CreatedAt        time.Time  `bun:"created_at"`
}

func toPaymentLog(row billingPayRow) entities.OrderPaymentLog {
	st := "pending"
	switch row.Status {
	case "verified":
		st = "paid"
	case "voided":
		st = "failed"
	}
	gwName := row.PaymentMethod
	if row.GatewayName != nil && *row.GatewayName != "" {
		gwName = *row.GatewayName
	}
	gwRef := ""
	if row.GatewayReference != nil {
		gwRef = *row.GatewayReference
	}
	var gwStatus string
	if row.GatewayStatus != nil {
		gwStatus = *row.GatewayStatus
	}
	return entities.OrderPaymentLog{
		ID:                 row.ID,
		Scheme:             "cash",
		Amount:             row.Amount,
		GatewayFee:         row.GatewayFee,
		TotalPaid:          row.Amount,
		PaymentGatewayName: gwName,
		PaymentChannelType: row.PaymentMethod,
		GatewayReference:   gwRef,
		GatewayStatus:      gwStatus,
		ExpiresAt:          row.ExpiresAt,
		Status:             st,
		PaidAt:             row.CreatedAt,
	}
}

// loadPaymentLogsByOrders fetches billing.payments for many orders in ONE
// query and groups them by order ID (insertion order preserved per order).
func (r OrderRepository) loadPaymentLogsByOrders(ctx context.Context, orderIDs []uuid.UUID) map[uuid.UUID][]entities.OrderPaymentLog {
	logsByOrder := make(map[uuid.UUID][]entities.OrderPaymentLog, len(orderIDs))
	if len(orderIDs) == 0 {
		return logsByOrder
	}
	var rows []billingPayRow
	_ = r.db.NewSelect().
		TableExpr("billing.payments").
		Column("id", "order_id", "amount", "gateway_fee", "net_amount", "payment_method", "status", "gateway_name", "gateway_reference", "gateway_status", "expires_at", "created_at").
		Where("order_id IN (?) AND is_voided = false", bun.In(orderIDs)).
		OrderExpr("created_at ASC").
		Scan(ctx, &rows)
	for _, row := range rows {
		logsByOrder[row.OrderID] = append(logsByOrder[row.OrderID], toPaymentLog(row))
	}
	return logsByOrder
}

func (r OrderRepository) loadPaymentLogs(ctx context.Context, orderID uuid.UUID, blocks []entities.OrderBlock) []entities.OrderPaymentLog {
	logsByOrder := r.loadPaymentLogsByOrders(ctx, []uuid.UUID{orderID})
	if logs := logsByOrder[orderID]; len(logs) > 0 {
		return logs
	}
	// Fallback for orders paid via PayOrder without billing.payments rows
	logs := make([]entities.OrderPaymentLog, 0)
	for _, blk := range blocks {
		if blk.EventType != "PAYMENT_RECORDED" {
			continue
		}
		var payload struct {
			Amount           int64  `json:"amount"`
			PaymentGatewayID string `json:"payment_gateway_id"`
			Scheme           string `json:"scheme"`
			DPPercent        *int   `json:"dp_percent"`
		}
		_ = json.Unmarshal([]byte(blk.PayloadJSON), &payload)
		scheme := payload.Scheme
		if scheme == "" {
			scheme = "cash"
		}
		logs = append(logs, entities.OrderPaymentLog{
			ID:                 blk.ID,
			Scheme:             scheme,
			DPPercent:          payload.DPPercent,
			Amount:             payload.Amount,
			TotalPaid:          payload.Amount,
			PaymentGatewayID:   payload.PaymentGatewayID,
			PaymentGatewayName: "Order Payment",
			Status:             "paid",
			PaidAt:             blk.CreatedAt,
		})
	}
	return logs
}

func (r OrderRepository) insertOrderPaymentRecord(ctx context.Context, tx bun.Tx, orderID uuid.UUID, payAmount int64, block entities.OrderBlock) error {
	paymentID, err := sharedentities.NewUUIDv7()
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	paymentMethod := "cash"
	var gatewayName *string

	if block.PayloadJSON != "" {
		var payload struct {
			PaymentGatewayID string `json:"payment_gateway_id"`
		}
		if err := json.Unmarshal([]byte(block.PayloadJSON), &payload); err == nil && payload.PaymentGatewayID != "" {
			if gwID, err := sharedentities.ParseUUIDv7(payload.PaymentGatewayID); err == nil {
				var gw struct {
					Name        string `bun:"name"`
					ChannelType string `bun:"channel_type"`
				}
				if err := tx.NewSelect().
					TableExpr("billing.payment_gateways").
					Column("name", "channel_type").
					Where("id = ?", gwID).
					Scan(ctx, &gw); err == nil {
					if gw.Name != "" {
						gatewayName = &gw.Name
					}
					switch gw.ChannelType {
					case "bank_transfer", "virtual_account":
						paymentMethod = "bank_transfer"
					case "qris":
						paymentMethod = "qris"
					case "cash":
						paymentMethod = "cash"
					default:
						paymentMethod = "manual_transfer"
					}
				}
			}
		}
	}

	row := map[string]any{
		"id":                  paymentID,
		"order_id":            orderID,
		"amount":              payAmount,
		"gross_amount":        payAmount,
		"gateway_fee":         int64(0),
		"net_amount":          payAmount,
		"payment_method":      paymentMethod,
		"status":              "verified",
		"payment_date":        now.Format("2006-01-02"),
		"recorded_by_user_id": uuid.Nil,
		"verified_by_user_id": uuid.Nil,
		"verified_at":         now,
		"gateway_name":        gatewayName,
		"encrypted_dek":       "",
		"kek_version":         int16(1),
		"created_at":          now,
		"updated_at":          now,
	}
	_, err = tx.NewInsert().Model(&row).TableExpr("billing.payments").Exec(ctx)
	return err
}
