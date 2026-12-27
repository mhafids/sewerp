package usecases

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	couriersentities "github.com/hikuga/sewerp/backend/internal/modules/couriers/entities"
	couriersuc "github.com/hikuga/sewerp/backend/internal/modules/couriers/usecases"
	custuc "github.com/hikuga/sewerp/backend/internal/modules/customers/usecases"
	notifuc "github.com/hikuga/sewerp/backend/internal/modules/notifications/usecases"
	"github.com/hikuga/sewerp/backend/internal/modules/orders/entities"
	"github.com/hikuga/sewerp/backend/internal/modules/orders/model"
	ordrepo "github.com/hikuga/sewerp/backend/internal/modules/orders/repositories"
	srgentities "github.com/hikuga/sewerp/backend/internal/modules/surcharges/entities"
	srguc "github.com/hikuga/sewerp/backend/internal/modules/surcharges/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
	"github.com/hikuga/sewerp/backend/internal/shared/workingdays"
)

type OrderOptions struct {
	EnableCourierSync   bool
	EnableNotifications bool
	Biteship            *couriersuc.BiteshipUsecase
	Kalog               *couriersuc.KalogUsecase
}

type OrderUsecase struct {
	repo     ordrepo.OrderRepository
	custUC   custuc.CustomerUsecase
	srgUC    srguc.SurchargeUsecase
	curUC    couriersuc.CourierUsecase
	notifier notifuc.NotificationUsecase
	opts     OrderOptions
}

func NewOrderUsecase(repo ordrepo.OrderRepository, custUC custuc.CustomerUsecase, srgUC srguc.SurchargeUsecase, curUC couriersuc.CourierUsecase, notifier notifuc.NotificationUsecase, opts OrderOptions) OrderUsecase {
	return OrderUsecase{repo: repo, custUC: custUC, srgUC: srgUC, curUC: curUC, notifier: notifier, opts: opts}
}

// notify best-effort: tidak melakukan apa-apa bila notifier tidak terpasang.
func (u OrderUsecase) notify(ctx context.Context, title, message, tone, href string, metadata map[string]any) {
	if !u.opts.EnableNotifications {
		return
	}
	u.notifier.Notify(ctx, notifuc.NotifyInput{
		Title:    title,
		Message:  message,
		Tone:     tone,
		Href:     href,
		Metadata: metadata,
	})
}

func (u OrderUsecase) ListOrders(ctx context.Context, filter entities.OrderListFilter) ([]entities.Order, sharedmodel.PaginationMeta, error) {
	items, total, err := u.repo.List(ctx, filter)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, err
	}
	meta := sharedmodel.NewPaginationMeta(filter.Page, filter.PerPage, total, sharedmodel.MaxDeliverableRows)
	return items, meta, nil
}

func (u OrderUsecase) GetOrderDetail(ctx context.Context, id uuid.UUID) (entities.Order, error) {
	return u.repo.FindByID(ctx, id)
}

func (u OrderUsecase) AvailableCustomers(ctx context.Context) ([]entities.AvailableCustomer, error) {
	return u.repo.AvailableCustomers(ctx)
}

func parseOrderDeadline(raw string, fallbackBase time.Time) (time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		d := workingdays.DateOnly(fallbackBase).AddDate(0, 0, 7)
		return d, nil
	}
	parsed, err := time.ParseInLocation("2006-01-02", trimmed, workingdays.Jakarta)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: format tanggal deadline tidak valid (YYYY-MM-DD)", sharedentities.ErrValidation)
	}
	return parsed, nil
}

func (u OrderUsecase) CreateOrder(ctx context.Context, req model.OrderFormRequest) (entities.Order, error) {
	custID, err := sharedentities.ParseUUIDv7(req.CustomerID)
	if err != nil {
		return entities.Order{}, sharedentities.ErrValidation
	}
	cust, err := u.custUC.GetCustomerDetail(ctx, custID)
	if err != nil {
		return entities.Order{}, err
	}

	var plID *uuid.UUID
	if req.PriceListID != "" {
		parsedPL, err := sharedentities.ParseUUIDv7(req.PriceListID)
		if err != nil {
			return entities.Order{}, sharedentities.ErrValidation
		}
		plID = &parsedPL
	}

	now := time.Now().UTC().Truncate(time.Microsecond)
	deadline, err := parseOrderDeadline(req.Deadline, now)
	if err != nil {
		return entities.Order{}, err
	}
	orderID, err := sharedentities.NewUUIDv7()
	if err != nil {
		return entities.Order{}, err
	}

	shippingPlan, effectiveShippingFee, err := u.resolveShippingPlan(ctx, orderID, cust, req)
	if err != nil {
		return entities.Order{}, err
	}
	req.ShippingFee = effectiveShippingFee
	items, subtotalItems, totalPerOrder, grandTotal, estimatedDays, err := u.buildAndPriceItems(ctx, orderID, req)
	if err != nil {
		return entities.Order{}, err
	}

	prevOrderID, prevOrderHash, err := u.repo.GetLastOrderChainTip(ctx)
	if err != nil {
		return entities.Order{}, err
	}

	code := entities.GenerateTrOrderCode(now, 0)
	var estimatedEndDate *time.Time
	if strings.TrimSpace(req.Deadline) != "" {
		d := deadline
		estimatedEndDate = &d
	}
	order := entities.Order{
		ID:                      orderID,
		Code:                    code,
		Name:                    req.Name,
		CustomerID:              cust.ID,
		CustomerName:            cust.Name,
		CustomerCode:            cust.Code,
		PriceListID:             plID,
		Description:             req.Description,
		ShippingFee:             effectiveShippingFee,
		PerOrderSurchargeIDs:    req.PerOrderSurchargeIDs,
		Items:                   items,
		SubtotalItems:           subtotalItems,
		TotalPerOrderSurcharges: totalPerOrder,
		GrandTotal:              grandTotal,
		EstimatedDays:           estimatedDays,
		EstimatedEndDate:        estimatedEndDate,
		Deadline:                deadline,
		PaidAmount:              0,
		Status:                  entities.StatusDraft,
		IsArchived:              false,
		QCReady:                 false,
		PrevOrderID:             prevOrderID,
		OrderHash:               entities.ComputeBlockHash(orderID, orderID, 0, prevOrderID, prevOrderHash, "ORDER_CREATED", "draft", code, now),
		CreatedAt:               now,
		UpdatedAt:               now,
	}

	// Genesis block for this order always uses Nil UUID (00000000-0000-0000-0000-000000000000)
	genesisID, _ := sharedentities.NewUUIDv7()
	payloadBytes, _ := json.Marshal(map[string]any{"code": code, "grand_total": grandTotal})
	genesisBlock := entities.OrderBlock{
		ID:          genesisID,
		OrderID:     orderID,
		BlockIndex:  0,
		PrevBlockID: uuid.Nil,
		PrevHash:    entities.GenesisPrevHash,
		BlockHash:   entities.ComputeBlockHash(genesisID, orderID, 0, uuid.Nil, entities.GenesisPrevHash, "ORDER_CREATED", "draft", string(payloadBytes), now),
		EventType:   "ORDER_CREATED",
		FromStatus:  "",
		ToStatus:    string(entities.StatusDraft),
		ActionLabel: "Order Created",
		PayloadJSON: string(payloadBytes),
		ActorName:   "Admin Sales",
		CreatedAt:   now,
	}

	if err := u.repo.Create(ctx, order, genesisBlock); err != nil {
		return entities.Order{}, err
	}
	if shippingPlan != nil {
		if err := u.repo.UpsertOrderShippingPlan(ctx, orderID, *shippingPlan); err != nil {
			return entities.Order{}, err
		}
	}

	// NOTIF: order dibuat (broadcast). Order baru selalu draft & belum
	// dibayar, jadi tidak ada cabang "sudah dibayar saat pembuatan".
	u.notify(ctx,
		"Pesanan baru masuk",
		fmt.Sprintf("Pesanan %s untuk %s sudah dibuat. Total Rp %d.", order.Code, order.CustomerName, order.GrandTotal),
		"info",
		"/orders/"+order.ID.String(),
		map[string]any{"event": "order_created", "order_id": order.ID.String(), "category": "order"},
	)

	return u.repo.FindByID(ctx, orderID)
}

func (u OrderUsecase) UpdateOrder(ctx context.Context, id uuid.UUID, req model.OrderFormRequest) (entities.Order, error) {
	existing, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return entities.Order{}, err
	}
	if existing.Status != entities.StatusDraft {
		return entities.Order{}, fmt.Errorf("%w: hanya order berstatus Draft yang dapat diedit", sharedentities.ErrValidation)
	}

	cust, err := u.custUC.GetCustomerDetail(ctx, existing.CustomerID)
	if err != nil {
		return entities.Order{}, err
	}
	shippingPlan, effectiveShippingFee, err := u.resolveShippingPlan(ctx, id, cust, req)
	if err != nil {
		return entities.Order{}, err
	}
	req.ShippingFee = effectiveShippingFee
	items, subtotalItems, totalPerOrder, grandTotal, estimatedDays, err := u.buildAndPriceItems(ctx, id, req)
	if err != nil {
		return entities.Order{}, err
	}

	now := time.Now().UTC().Truncate(time.Microsecond)
	if strings.TrimSpace(req.Deadline) != "" {
		deadline, err := parseOrderDeadline(req.Deadline, existing.CreatedAt)
		if err != nil {
			return entities.Order{}, err
		}
		existing.Deadline = deadline
		d := deadline
		existing.EstimatedEndDate = &d
	}
	existing.Name = req.Name
	existing.Description = req.Description
	existing.ShippingFee = effectiveShippingFee
	existing.PerOrderSurchargeIDs = req.PerOrderSurchargeIDs
	existing.Items = items
	existing.SubtotalItems = subtotalItems
	existing.TotalPerOrderSurcharges = totalPerOrder
	existing.GrandTotal = grandTotal
	existing.EstimatedDays = estimatedDays
	existing.UpdatedAt = now

	blk := u.nextBlock(existing, "ORDER_UPDATED", string(existing.Status), "Order Updated (Draft)", map[string]any{"grand_total": grandTotal}, now)
	if err := u.repo.UpdateDraft(ctx, existing, blk); err != nil {
		return entities.Order{}, err
	}
	if shippingPlan != nil {
		if err := u.repo.UpsertOrderShippingPlan(ctx, id, *shippingPlan); err != nil {
			return entities.Order{}, err
		}
	} else {
		if err := u.repo.DeleteOrderShippingPlan(ctx, id); err != nil {
			return entities.Order{}, err
		}
	}
	return u.repo.FindByID(ctx, id)
}

func (u OrderUsecase) ArchiveOrder(ctx context.Context, id uuid.UUID, archived bool) (entities.Order, error) {
	existing, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return entities.Order{}, err
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	label := "Order Archived"
	if !archived {
		label = "Order Restored"
	}
	blk := u.nextBlock(existing, "ORDER_ARCHIVED", string(existing.Status), label, map[string]any{"is_archived": archived}, now)
	if err := u.repo.SetArchived(ctx, id, archived, blk); err != nil {
		return entities.Order{}, err
	}
	return u.repo.FindByID(ctx, id)
}

func (u OrderUsecase) DeleteOrder(ctx context.Context, id uuid.UUID) error {
	return u.repo.SoftDelete(ctx, id)
}

func (u OrderUsecase) ProcessOrder(ctx context.Context, id uuid.UUID) (entities.Order, error) {
	existing, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return entities.Order{}, err
	}
	if existing.Status != entities.StatusDraft {
		return entities.Order{}, fmt.Errorf("%w: hanya order Draft yang dapat diproses", sharedentities.ErrValidation)
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	blk := u.nextBlock(existing, "PROCESS_PAYMENT", string(entities.StatusWaitingPayment), "Processed to Payment", nil, now)
	if err := u.repo.AppendBlockAndUpdateStatus(ctx, id, entities.StatusWaitingPayment, nil, nil, nil, blk, false); err != nil {
		return entities.Order{}, err
	}
	u.notify(ctx, "Pesanan siap dibayar", fmt.Sprintf("Pesanan %s sudah masuk tahap pembayaran.", existing.Code), "info", "/orders/"+id.String(), map[string]any{"event": "order_waiting_payment", "order_id": id.String(), "category": "payment"})
	return u.repo.FindByID(ctx, id)
}

func (u OrderUsecase) SubmitQC(ctx context.Context, id uuid.UUID, req model.OrderQcRequest) (entities.Order, error) {
	existing, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return entities.Order{}, err
	}
	if existing.Status != entities.StatusProcess {
		return entities.Order{}, fmt.Errorf("%w: QC hanya dapat dilakukan pada status Process", sharedentities.ErrValidation)
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	label := "QC Not Ready"
	if req.QCReady {
		label = "QC Passed"
	}
	blk := u.nextBlock(existing, "QC_CHECK", string(entities.StatusProcess), label, map[string]any{"qc_ready": req.QCReady}, now)
	if err := u.repo.AppendBlockAndUpdateStatus(ctx, id, entities.StatusProcess, &req.QCReady, nil, nil, blk, false); err != nil {
		return entities.Order{}, err
	}
	if req.QCReady {
		u.notify(ctx, "QC selesai, siap dikirim", fmt.Sprintf("Pesanan %s sudah lolos QC dan siap dikirim.", existing.Code), "success", "/orders/"+id.String(), map[string]any{"event": "order_qc_passed", "order_id": id.String(), "category": "order"})
	} else {
		u.notify(ctx, "QC belum siap", fmt.Sprintf("Pesanan %s belum lolos QC. Segera cek hasilnya.", existing.Code), "warning", "/orders/"+id.String(), map[string]any{"event": "order_qc_not_ready", "order_id": id.String(), "category": "order"})
	}
	return u.repo.FindByID(ctx, id)
}

func (u OrderUsecase) ShipOrder(ctx context.Context, id uuid.UUID, req model.OrderShipRequest) (entities.Order, error) {
	existing, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return entities.Order{}, err
	}
	if existing.Status != entities.StatusProcess {
		return entities.Order{}, fmt.Errorf("%w: pengiriman hanya dapat dilakukan dari status Process", sharedentities.ErrValidation)
	}
	if !existing.QCReady {
		return entities.Order{}, fmt.Errorf("%w: selesaikan pengecekan QC sebelum mengirim", sharedentities.ErrValidation)
	}
	courierID, _ := sharedentities.ParseUUIDv7(req.CourierID)
	var serviceID *uuid.UUID
	if req.ServiceID != "" {
		sid, _ := sharedentities.ParseUUIDv7(req.ServiceID)
		serviceID = &sid
	}
	shipID, _ := sharedentities.NewUUIDv7()
	photos := make([]entities.OrderReceiptPhoto, 0, len(req.ReceiptPhotos))
	for _, p := range req.ReceiptPhotos {
		photos = append(photos, entities.OrderReceiptPhoto{
			AssetID:   p.AssetID,
			FileName:  p.FileName,
			MimeType:  p.MimeType,
			URL:       p.URL,
			SizeBytes: *p.SizeBytes,
		})
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	dimensionsCm := fmt.Sprintf("%d x %d x %d cm", req.LengthCm, req.WidthCm, req.HeightCm)

	var fulfillmentShipmentID *uuid.UUID
	courierName := "Kurir Ekspedisi"
	serviceName := ""
	if u.opts.EnableCourierSync {
		shipInput := u.buildCourierShipmentInput(ctx, existing, courierID, serviceID, req.WeightGrams, dimensionsCm, req.TrackingNumber, photos, now)
		created, err := u.curUC.CreateOrderShipments(ctx, existing.Code, []couriersentities.CourierShipment{shipInput})
		if err != nil {
			return entities.Order{}, err
		}
		if len(created) > 0 {
			fulfillmentShipmentID = &created[0].ID
			if created[0].CourierName != "" {
				courierName = created[0].CourierName
			}
			serviceName = created[0].ServiceName
		}
	}

	shipment := entities.OrderShipment{
		ID:                    shipID,
		OrderID:               id,
		FulfillmentShipmentID: fulfillmentShipmentID,
		CourierID:             courierID,
		CourierName:           courierName,
		ServiceID:             serviceID,
		ServiceName:           serviceName,
		WeightGrams:           req.WeightGrams,
		LengthCm:              req.LengthCm,
		WidthCm:               req.WidthCm,
		HeightCm:              req.HeightCm,
		DimensionsCm:          dimensionsCm,
		TrackingNumber:        req.TrackingNumber,
		ReceiptPhotos:         photos,
		ShippedAt:             now,
	}
	blk := u.nextBlock(existing, "SHIPPED", string(entities.StatusShipment), "Shipped", map[string]any{"tracking_number": req.TrackingNumber}, now)
	if err := u.repo.AppendBlockAndUpdateStatus(ctx, id, entities.StatusShipment, nil, nil, &shipment, blk, false); err != nil {
		return entities.Order{}, err
	}
	if u.opts.Biteship != nil && fulfillmentShipmentID != nil {
		_ = u.opts.Biteship.LinkOrderToShipment(ctx, id, *fulfillmentShipmentID, req.TrackingNumber)
	}
	u.notify(ctx, "Pesanan dikirim", fmt.Sprintf("Pesanan %s sudah dikirim. Nomor resi: %s.", existing.Code, req.TrackingNumber), "info", "/orders/"+id.String(), map[string]any{"event": "order_shipped", "order_id": id.String(), "category": "shipment"})
	return u.repo.FindByID(ctx, id)
}

func (u OrderUsecase) CompleteOrder(ctx context.Context, id uuid.UUID) (entities.Order, error) {
	existing, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return entities.Order{}, err
	}
	if existing.Status != entities.StatusShipment {
		return entities.Order{}, fmt.Errorf("%w: hanya order berstatus Shipment yang dapat diselesaikan", sharedentities.ErrValidation)
	}
	if existing.PaidAmount < existing.GrandTotal {
		return entities.Order{}, fmt.Errorf("%w: order belum lunas 100%%", sharedentities.ErrValidation)
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	blk := u.nextBlock(existing, "COMPLETED", string(entities.StatusCompleted), "Completed", nil, now)
	if err := u.repo.AppendBlockAndUpdateStatus(ctx, id, entities.StatusCompleted, nil, nil, nil, blk, false); err != nil {
		return entities.Order{}, err
	}
	if u.opts.EnableCourierSync && existing.Shipment != nil && existing.Shipment.FulfillmentShipmentID != nil && *existing.Shipment.FulfillmentShipmentID != uuid.Nil {
		_, _ = u.curUC.UpdateShipmentStatus(ctx, *existing.Shipment.FulfillmentShipmentID, couriersentities.ShipmentStatusDelivered)
	}
	u.notify(ctx, "Pesanan selesai", fmt.Sprintf("Pesanan %s sudah selesai. Terima kasih!", existing.Code), "success", "/orders/"+id.String(), map[string]any{"event": "order_completed", "order_id": id.String(), "category": "order"})
	return u.repo.FindByID(ctx, id)
}

func (u OrderUsecase) PayOrder(ctx context.Context, id uuid.UUID, req model.OrderPayRequest) (entities.Order, error) {
	existing, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return entities.Order{}, err
	}
	if existing.Status == entities.StatusDraft || existing.Status == entities.StatusCompleted {
		return entities.Order{}, fmt.Errorf("%w: pembayaran tidak dapat dilakukan pada status ini", sharedentities.ErrValidation)
	}
	remaining := existing.GrandTotal - existing.PaidAmount
	if remaining <= 0 {
		return entities.Order{}, fmt.Errorf("%w: tagihan sudah lunas", sharedentities.ErrValidation)
	}

	payAmount := remaining
	// Cicilan DP: setiap pembayaran dengan scheme "dp" + dp_percent membayar
	// dp_percent% dari grand total (dibatasi maksimal sisa tagihan).
	// Scheme "cash" tetap melunasi seluruh sisa.
	if req.Scheme == "dp" && req.DPPercent != nil {
		payAmount = (existing.GrandTotal * int64(*req.DPPercent)) / 100
		if payAmount > remaining {
			payAmount = remaining
		}
	}
	nextStatus := existing.Status
	if existing.Status == entities.StatusWaitingPayment || existing.Status == "confirmed" {
		nextStatus = entities.StatusProcess
	}

	now := time.Now().UTC().Truncate(time.Microsecond).Truncate(time.Microsecond)
	blk := u.nextBlock(existing, "PAYMENT_RECORDED", string(nextStatus), "Payment Recorded", map[string]any{
		"amount":             payAmount,
		"payment_gateway_id": req.PaymentGatewayID,
		"scheme":             req.Scheme,
		"dp_percent":         req.DPPercent,
	}, now)
	// newPaid/paid_amount dihitung ulang di dalam tx dari baris order yang
	// ter-lock FOR UPDATE (AppendBlockAndUpdateStatus) — mencegah lost update.
	// blockOnPendingQRIS = true: tolak pembayaran baru saat masih ada QRIS pending.
	if err := u.repo.AppendBlockAndUpdateStatus(ctx, id, nextStatus, nil, &payAmount, nil, blk, true); err != nil {
		return entities.Order{}, err
	}
	return u.repo.FindByID(ctx, id)
}

func (u OrderUsecase) PauseOrder(ctx context.Context, id uuid.UUID, actorID *uuid.UUID, req model.OrderPauseRequest) (entities.Order, error) {
	existing, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return entities.Order{}, err
	}
	if existing.Status != entities.StatusProcess {
		return entities.Order{}, fmt.Errorf("%w: order hanya dapat dijeda pada status Process", sharedentities.ErrValidation)
	}
	if existing.PausedAt != nil {
		return entities.Order{}, fmt.Errorf("%w: order sedang dalam status dijeda", sharedentities.ErrValidation)
	}
	pauseID, _ := sharedentities.NewUUIDv7()
	now := time.Now().UTC().Truncate(time.Microsecond)
	// Payload audit hanya memuat pause_id; alasan terenkripsi di order_pauses.
	blk := u.nextBlock(existing, "ORDER_PAUSED", string(existing.Status), "Order Paused", map[string]any{"pause_id": pauseID.String()}, now)
	if err := u.repo.PauseOrder(ctx, id, pauseID, actorID, req.Reason, blk, now); err != nil {
		return entities.Order{}, err
	}
	u.notify(ctx, "Pesanan dijeda", fmt.Sprintf("Pesanan %s sedang dijeda. Deadline akan menyesuaikan setelah dilanjutkan.", existing.Code), "warning", "/orders/"+id.String(), map[string]any{"event": "order_paused", "order_id": id.String(), "category": "order"})
	return u.repo.FindByID(ctx, id)
}

func (u OrderUsecase) ResumeOrder(ctx context.Context, id uuid.UUID, actorID *uuid.UUID) (entities.Order, error) {
	existing, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return entities.Order{}, err
	}
	if existing.Status != entities.StatusProcess {
		return entities.Order{}, fmt.Errorf("%w: order hanya dapat dilanjutkan pada status Process", sharedentities.ErrValidation)
	}
	if existing.PausedAt == nil {
		return entities.Order{}, fmt.Errorf("%w: order tidak sedang dijeda", sharedentities.ErrValidation)
	}
	openPauseID := ""
	for _, p := range existing.Pauses {
		if p.ResumedAt == nil {
			openPauseID = p.ID.String()
			break
		}
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	blk := u.nextBlock(existing, "ORDER_RESUMED", string(existing.Status), "Order Resumed", map[string]any{"pause_id": openPauseID}, now)
	if err := u.repo.ResumeOrder(ctx, id, actorID, blk, now); err != nil {
		return entities.Order{}, err
	}
	u.notify(ctx, "Pesanan dilanjutkan", fmt.Sprintf("Pesanan %s sudah dilanjutkan. Cek deadline barunya di detail pesanan.", existing.Code), "info", "/orders/"+id.String(), map[string]any{"event": "order_resumed", "order_id": id.String(), "category": "order"})
	return u.repo.FindByID(ctx, id)
}

func (u OrderUsecase) CalendarOrders(ctx context.Context, year, month int) ([]entities.CalendarOrder, error) {
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0).AddDate(0, 0, -1)
	return u.repo.ListCalendarOrders(ctx, start, end)
}

func (u OrderUsecase) nextBlock(existing entities.Order, eventType, toStatus, actionLabel string, payload any, now time.Time) entities.OrderBlock {
	blkID, _ := sharedentities.NewUUIDv7()
	idx := len(existing.Blocks)
	prevID := uuid.Nil
	prevHash := entities.GenesisPrevHash
	if idx > 0 {
		last := existing.Blocks[idx-1]
		prevID = last.ID
		prevHash = last.BlockHash
	}
	payloadBytes, _ := json.Marshal(payload)
	return entities.OrderBlock{
		ID:          blkID,
		OrderID:     existing.ID,
		BlockIndex:  idx,
		PrevBlockID: prevID,
		PrevHash:    prevHash,
		BlockHash:   entities.ComputeBlockHash(blkID, existing.ID, idx, prevID, prevHash, eventType, toStatus, string(payloadBytes), now),
		EventType:   eventType,
		FromStatus:  string(existing.Status),
		ToStatus:    toStatus,
		ActionLabel: actionLabel,
		PayloadJSON: string(payloadBytes),
		ActorName:   "Admin",
		CreatedAt:   now,
	}
}

func (u OrderUsecase) buildAndPriceItems(ctx context.Context, orderID uuid.UUID, req model.OrderFormRequest) ([]entities.OrderItem, int64, int64, int64, int, error) {
	srgMap, err := u.loadSurchargeMap(ctx, req)
	if err != nil {
		return nil, 0, 0, 0, 0, err
	}
	seen := make(map[uuid.UUID]struct{})
	ids := make([]uuid.UUID, 0)
	for _, it := range req.Items {
		if it.PriceListItemID == "" {
			continue
		}
		pid, err := sharedentities.ParseUUIDv7(it.PriceListItemID)
		if err != nil {
			continue
		}
		if _, ok := seen[pid]; ok {
			continue
		}
		seen[pid] = struct{}{}
		ids = append(ids, pid)
	}
	durations, err := u.repo.PriceListItemDurations(ctx, ids)
	if err != nil {
		return nil, 0, 0, 0, 0, err
	}
	return priceOrderForm(orderID, req, srgMap, durations)
}

// loadSurchargeMap memuat seluruh surcharge yang dirujuk form order (per order,
// per item, dan per size) ke dalam map ID -> Surcharge dalam satu kali query.
func (u OrderUsecase) loadSurchargeMap(ctx context.Context, req model.OrderFormRequest) (map[uuid.UUID]srgentities.Surcharge, error) {
	idSet := make(map[uuid.UUID]struct{})
	seenRaw := make(map[string]struct{})
	collect := func(rawIDs []string) error {
		for _, raw := range rawIDs {
			if _, dup := seenRaw[raw]; dup {
				continue
			}
			id, err := sharedentities.ParseUUIDv7(raw)
			if err != nil {
				return fmt.Errorf("%w: ID biaya tambahan %q tidak valid", sharedentities.ErrValidation, raw)
			}
			seenRaw[raw] = struct{}{}
			idSet[id] = struct{}{}
		}
		return nil
	}
	if err := collect(req.PerOrderSurchargeIDs); err != nil {
		return nil, err
	}
	for _, it := range req.Items {
		if err := collect(it.PerItemSurchargeIDs); err != nil {
			return nil, err
		}
		for _, sz := range it.Sizes {
			if err := collect(sz.PerSizeSurchargeIDs); err != nil {
				return nil, err
			}
		}
	}
	if len(idSet) == 0 {
		return map[uuid.UUID]srgentities.Surcharge{}, nil
	}
	ids := make([]uuid.UUID, 0, len(idSet))
	for id := range idSet {
		ids = append(ids, id)
	}
	surcharges, err := u.srgUC.GetSurchargesByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	srgMap := make(map[uuid.UUID]srgentities.Surcharge, len(surcharges))
	for _, s := range surcharges {
		srgMap[s.ID] = s
	}
	return srgMap, nil
}

func (u OrderUsecase) GetOrderDetailByCode(ctx context.Context, code string) (entities.Order, error) {
	return u.repo.FindByCode(ctx, code)
}

func (u OrderUsecase) buildCourierShipmentInput(
	ctx context.Context,
	ord entities.Order,
	courierID uuid.UUID,
	serviceID *uuid.UUID,
	weightGrams int,
	dimensionsCm string,
	trackingNumber string,
	photos []entities.OrderReceiptPhoto,
	shippedAt time.Time,
) couriersentities.CourierShipment {
	recipientName := strings.TrimSpace(ord.CustomerName)
	if recipientName == "" {
		recipientName = "Pelanggan"
	}
	recipientPhone := ""
	recipientAddress := ""
	destination := "Alamat pelanggan"

	if ord.CustomerID != uuid.Nil {
		if cust, err := u.custUC.GetCustomerDetail(ctx, ord.CustomerID); err == nil {
			if strings.TrimSpace(cust.Name) != "" {
				recipientName = strings.TrimSpace(cust.Name)
			}
			recipientPhone = strings.TrimSpace(cust.Phone)
			for _, addr := range cust.Addresses {
				if addr.IsDefault || recipientAddress == "" {
					if strings.TrimSpace(addr.RecipientName) != "" {
						recipientName = strings.TrimSpace(addr.RecipientName)
					}
					if strings.TrimSpace(addr.RecipientPhone) != "" {
						recipientPhone = strings.TrimSpace(addr.RecipientPhone)
					}
					parts := make([]string, 0, 4)
					for _, p := range []string{addr.Street, addr.City, addr.Province, addr.PostalCode} {
						if s := strings.TrimSpace(p); s != "" {
							parts = append(parts, s)
						}
					}
					if len(parts) > 0 {
						recipientAddress = strings.Join(parts, ", ")
					}
					destParts := make([]string, 0, 2)
					for _, p := range []string{addr.City, addr.Province} {
						if s := strings.TrimSpace(p); s != "" {
							destParts = append(destParts, s)
						}
					}
					if len(destParts) > 0 {
						destination = strings.Join(destParts, ", ")
					} else if recipientAddress != "" {
						destination = recipientAddress
					}
					if addr.IsDefault {
						break
					}
				}
			}
		}
	}
	if plan := ord.ShippingPlan; plan != nil {
		if strings.TrimSpace(plan.RecipientName) != "" {
			recipientName = strings.TrimSpace(plan.RecipientName)
		}
		if strings.TrimSpace(plan.RecipientPhone) != "" {
			recipientPhone = strings.TrimSpace(plan.RecipientPhone)
		}
		var parts []string
		for _, p := range []string{plan.AddressStreet, plan.AddressCity, plan.AddressProvince, plan.AddressPostalCode} {
			if s := strings.TrimSpace(p); s != "" {
				parts = append(parts, s)
			}
		}
		if len(parts) > 0 {
			recipientAddress = strings.Join(parts, ", ")
		}
		var destParts []string
		for _, p := range []string{plan.AddressCity, plan.AddressProvince} {
			if s := strings.TrimSpace(p); s != "" {
				destParts = append(destParts, s)
			}
		}
		if len(destParts) > 0 {
			destination = strings.Join(destParts, ", ")
		}
	}
	if len(destination) > 200 {
		destination = destination[:200]
	}

	totalQty := 0
	summaryParts := make([]string, 0, len(ord.Items))
	for _, it := range ord.Items {
		totalQty += it.TotalQty
		if len(summaryParts) < 3 && strings.TrimSpace(it.ProductName) != "" {
			summaryParts = append(summaryParts, fmt.Sprintf("%s x%d", strings.TrimSpace(it.ProductName), it.TotalQty))
		}
	}
	if totalQty < 1 {
		totalQty = 1
	}
	contentsSummary := strings.Join(summaryParts, ", ")
	if len(ord.Items) > 3 {
		contentsSummary = fmt.Sprintf("%s (+%d item)", contentsSummary, len(ord.Items)-3)
	}
	if strings.TrimSpace(contentsSummary) == "" {
		contentsSummary = strings.TrimSpace(ord.Name)
	}
	if strings.TrimSpace(contentsSummary) == "" {
		contentsSummary = fmt.Sprintf("Order %s", ord.Code)
	}
	if len(contentsSummary) > 300 {
		contentsSummary = contentsSummary[:300]
	}

	receiptPhotos := make([]couriersentities.ShipmentReceiptPhoto, 0, len(photos))
	for _, p := range photos {
		receiptPhotos = append(receiptPhotos, couriersentities.ShipmentReceiptPhoto{
			AssetID:   p.AssetID,
			FileName:  p.FileName,
			MimeType:  p.MimeType,
			URL:       p.URL,
			SizeBytes: p.SizeBytes,
		})
	}

	cid := courierID
	return couriersentities.CourierShipment{
		CourierID:        &cid,
		ServiceID:        serviceID,
		DeliveryMethod:   couriersentities.DeliveryThirdPartyCourier,
		ShippingCost:     ord.ShippingFee,
		OrderNumber:      ord.Code,
		RecipientName:    recipientName,
		RecipientAddress: recipientAddress,
		RecipientPhone:   recipientPhone,
		Destination:      destination,
		TrackingNumber:   trackingNumber,
		ReceiptPhotos:    receiptPhotos,
		CurrentStatus:    couriersentities.ShipmentStatusShipped,
		CurrentStatusAt:  shippedAt,
		ShippedAt:        shippedAt,
		Packages: []couriersentities.CourierShipmentPackage{
			{
				PackageNumber:   1,
				PackageCode:     "KOLI-1",
				ContentsSummary: contentsSummary,
				Quantity:        totalQty,
				WeightGrams:     weightGrams,
				DimensionsCm:    dimensionsCm,
				CurrentStatus:   couriersentities.ShipmentStatusShipped,
			},
		},
	}
}

// SyncUnlinkedShipments backfills fulfillment.courier_shipments for orders that were
// shipped before ordering->fulfillment synchronization was wired.
func (u OrderUsecase) SyncUnlinkedShipments(ctx context.Context) (int, error) {
	if !u.opts.EnableCourierSync {
		return 0, nil
	}
	orderIDs, err := u.repo.ListUnlinkedShipmentOrderIDs(ctx)
	if err != nil {
		return 0, err
	}
	synced := 0
	for _, oid := range orderIDs {
		ord, err := u.repo.FindByID(ctx, oid)
		if err != nil || ord.Shipment == nil {
			continue
		}
		existingList, _, err := u.curUC.ListAllShipments(ctx, couriersentities.ShipmentListFilter{
			Page:        1,
			PerPage:     1,
			OrderNumber: ord.Code,
		})
		if err == nil && len(existingList) > 0 {
			if err := u.repo.LinkFulfillmentShipment(ctx, ord.Shipment.ID, existingList[0].ID, existingList[0].CourierName, existingList[0].ServiceName); err == nil {
				synced++
			}
			continue
		}

		shipInput := u.buildCourierShipmentInput(
			ctx,
			ord,
			ord.Shipment.CourierID,
			ord.Shipment.ServiceID,
			ord.Shipment.WeightGrams,
			ord.Shipment.DimensionsCm,
			ord.Shipment.TrackingNumber,
			ord.Shipment.ReceiptPhotos,
			ord.Shipment.ShippedAt,
		)
		created, err := u.curUC.CreateOrderShipments(ctx, ord.Code, []couriersentities.CourierShipment{shipInput})
		if err != nil || len(created) == 0 {
			continue
		}
		if err := u.repo.LinkFulfillmentShipment(ctx, ord.Shipment.ID, created[0].ID, created[0].CourierName, created[0].ServiceName); err == nil {
			synced++
		}
	}
	return synced, nil
}
