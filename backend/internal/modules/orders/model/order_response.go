package model

import (
	"github.com/hikuga/sewerp/backend/internal/modules/orders/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type OrderStatusLogResponse struct {
	ID          string `json:"id"`
	FromStatus  string `json:"from_status"`
	ToStatus    string `json:"to_status"`
	ActionLabel string `json:"action_label"`
	Note        string `json:"note,omitempty"`
	ActorName   string `json:"actor_name"`
	CreatedAt   string `json:"created_at"`
}

type OrderResponse struct {
	ID                      string                      `json:"id"`
	Code                    string                      `json:"code"`
	OrderNumber             string                      `json:"order_number"`
	Name                    string                      `json:"name"`
	CustomerID              string                      `json:"customer_id"`
	CustomerName            string                      `json:"customer_name"`
	CustomerNameSnapshot    string                      `json:"customer_name_snapshot"`
	CustomerCode            string                      `json:"customer_code"`
	PriceListID             string                      `json:"price_list_id,omitempty"`
	PriceListName           string                      `json:"price_list_name,omitempty"`
	Description             string                      `json:"description,omitempty"`
	ShippingFee             int64                       `json:"shipping_fee"`
	PerOrderSurchargeIDs    []string                    `json:"per_order_surcharge_ids"`
	Items                   []entities.OrderItem        `json:"items"`
	SubtotalItems           int64                       `json:"subtotal_items"`
	TotalPerOrderSurcharges int64                       `json:"total_per_order_surcharges"`
	GrandTotal              int64                       `json:"grand_total"`
	EstimatedDays           int                         `json:"estimated_days"`
	StartDate               string                      `json:"start_date,omitempty"`
	EstimatedEndDate        string                      `json:"estimated_end_date,omitempty"`
	PausedAt                string                      `json:"paused_at,omitempty"`
	Pauses                  []entities.OrderPause       `json:"pauses,omitempty"`
	TotalAmount             int64                       `json:"total_amount"`
	DPTargetAmount          int64                       `json:"dp_target_amount"`
	PaidAmount              int64                       `json:"paid_amount"`
	PaymentStatus           string                      `json:"payment_status"`
	Deadline                string                      `json:"deadline"`
	Status                  string                      `json:"status"`
	IsArchived              bool                        `json:"is_archived"`
	QCReady                 bool                        `json:"qc_ready"`
	PrevOrderID             string                      `json:"prev_order_id"`
	OrderHash               string                      `json:"order_hash"`
	ChainValid              bool                        `json:"chain_valid"`
	Shipment                *entities.OrderShipment     `json:"shipment,omitempty"`
	ShippingPlan            *entities.OrderShippingPlan `json:"shipping_plan,omitempty"`
	PaymentLogs             []entities.OrderPaymentLog  `json:"payment_logs"`
	StatusLogs              []OrderStatusLogResponse    `json:"status_logs"`
	Blocks                  []entities.OrderBlock       `json:"blocks"`
	CreatedAt               string                      `json:"created_at"`
	UpdatedAt               string                      `json:"updated_at"`
}

type OrderListResponse = sharedmodel.APIResponse[[]OrderResponse]

type CalendarOrderResponse struct {
	ID               string `json:"id"`
	Code             string `json:"code"`
	Status           string `json:"status"`
	EstimatedDays    int    `json:"estimated_days"`
	StartDate        string `json:"start_date"`
	EstimatedEndDate string `json:"estimated_end_date,omitempty"`
	PausedAt         string `json:"paused_at,omitempty"`
}

type CalendarResponse struct {
	Year   int                     `json:"year"`
	Month  int                     `json:"month"`
	Orders []CalendarOrderResponse `json:"orders"`
}
