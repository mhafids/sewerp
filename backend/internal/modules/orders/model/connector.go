package model

import (
	"time"

	"github.com/hikuga/sewerp/backend/internal/modules/orders/entities"
	"github.com/hikuga/sewerp/backend/internal/shared/workingdays"
)

func ToOrderResponse(o entities.Order) OrderResponse {
	statusLogs := make([]OrderStatusLogResponse, 0, len(o.Blocks))
	for _, blk := range o.Blocks {
		statusLogs = append(statusLogs, OrderStatusLogResponse{
			ID:          blk.ID.String(),
			FromStatus:  blk.FromStatus,
			ToStatus:    blk.ToStatus,
			ActionLabel: blk.ActionLabel,
			ActorName:   blk.ActorName,
			CreatedAt:   blk.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	var plID string
	if o.PriceListID != nil {
		plID = o.PriceListID.String()
	}
	perOrderSurcharges := o.PerOrderSurchargeIDs
	if perOrderSurcharges == nil {
		perOrderSurcharges = []string{}
	}
	items := o.Items
	if items == nil {
		items = []entities.OrderItem{}
	}
	paymentLogs := o.PaymentLogs
	if paymentLogs == nil {
		paymentLogs = []entities.OrderPaymentLog{}
	}
	blocks := o.Blocks
	if blocks == nil {
		blocks = []entities.OrderBlock{}
	}
	payStatus := "unpaid"
	if o.PaidAmount >= o.GrandTotal && o.GrandTotal > 0 {
		payStatus = "paid"
	} else if o.PaidAmount > 0 {
		payStatus = "partial"
	}
	return OrderResponse{
		ID:                      o.ID.String(),
		Code:                    o.Code,
		OrderNumber:             o.Code,
		Name:                    o.Name,
		CustomerID:              o.CustomerID.String(),
		CustomerName:            o.CustomerName,
		CustomerNameSnapshot:    o.CustomerName,
		CustomerCode:            o.CustomerCode,
		PriceListID:             plID,
		PriceListName:           o.PriceListName,
		Description:             o.Description,
		ShippingFee:             o.ShippingFee,
		PerOrderSurchargeIDs:    perOrderSurcharges,
		Items:                   items,
		SubtotalItems:           o.SubtotalItems,
		TotalPerOrderSurcharges: o.TotalPerOrderSurcharges,
		GrandTotal:              o.GrandTotal,
		EstimatedDays:           o.EstimatedDays,
		StartDate:               formatOptionalDate(o.StartDate),
		EstimatedEndDate:        formatOptionalDate(o.EstimatedEndDate),
		PausedAt:                formatOptionalTime(o.PausedAt),
		Pauses:                  o.Pauses,
		TotalAmount:             o.GrandTotal,
		DPTargetAmount:          o.GrandTotal / 2,
		PaidAmount:              o.PaidAmount,
		PaymentStatus:           payStatus,
		Deadline: func() string {
			if !o.Deadline.IsZero() {
				return o.Deadline.In(workingdays.Jakarta).Format("2006-01-02")
			}
			return o.CreatedAt.Add(7 * 24 * time.Hour).UTC().Format("2006-01-02")
		}(),
		Status:                  string(o.Status),
		IsArchived:              o.IsArchived,
		QCReady:                 o.QCReady,
		PrevOrderID:             o.PrevOrderID.String(),
		OrderHash:               o.OrderHash,
		ChainValid:              o.ChainValid,
		Shipment:                o.Shipment,
		ShippingPlan:            o.ShippingPlan,
		PaymentLogs:             paymentLogs,
		StatusLogs:              statusLogs,
		Blocks:                  blocks,
		CreatedAt:               o.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:               o.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func formatOptionalDate(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02")
}

func formatOptionalTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func ToCalendarOrderResponse(o entities.CalendarOrder) CalendarOrderResponse {
	return CalendarOrderResponse{
		ID:               o.ID.String(),
		Code:             o.Code,
		Status:           o.Status,
		EstimatedDays:    o.EstimatedDays,
		StartDate:        o.StartDate.Format("2006-01-02"),
		EstimatedEndDate: formatOptionalDate(o.EstimatedEndDate),
		PausedAt:         formatOptionalTime(o.PausedAt),
	}
}
