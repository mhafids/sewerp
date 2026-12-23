package repositories

import (
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type OrderBunModel struct {
	bun.BaseModel `bun:"table:ordering.orders,alias:o"`

	ID                      uuid.UUID  `bun:"id,pk,type:uuid"`
	OrderNumber             string     `bun:"order_number"`
	Code                    string     `bun:"code"`
	CustomerID              uuid.UUID  `bun:"customer_id,type:uuid"`
	CustomerNameSnapshot    string     `bun:"customer_name_snapshot"`
	CustomerNameEnc         string     `bun:"customer_name_enc"`
	CustomerCode            string     `bun:"customer_code"`
	NameEnc                 string     `bun:"name_enc"`
	NameBlindIndex          string     `bun:"name_blind_index"`
	PriceListID             *uuid.UUID `bun:"price_list_id,type:uuid"`
	PriceListNameEnc        string     `bun:"price_list_name_enc"`
	DescriptionEnc          string     `bun:"description_enc"`
	Status                  string     `bun:"status"`
	PaymentStatus           string     `bun:"payment_status"`
	TotalAmount             int64      `bun:"total_amount"`
	DPTargetAmount          int64      `bun:"dp_target_amount"`
	PaidAmount              int64      `bun:"paid_amount"`
	ShippingFee             int64      `bun:"shipping_fee"`
	PerOrderSurchargeIDs    []string   `bun:"per_order_surcharge_ids,type:jsonb"`
	SubtotalItems           int64      `bun:"subtotal_items"`
	TotalPerOrderSurcharges int64      `bun:"total_per_order_surcharges"`
	GrandTotal              int64      `bun:"grand_total"`
	IsArchived              bool       `bun:"is_archived"`
	QCReady                 bool       `bun:"qc_ready"`
	PrevOrderID             uuid.UUID  `bun:"prev_order_id,type:uuid"`
	OrderHash               string     `bun:"order_hash"`
	EncryptedDEK            string     `bun:"encrypted_dek"`
	KEKVersion              int16      `bun:"kek_version"`
	Deadline                time.Time  `bun:"deadline"`
	CreatedAt               time.Time  `bun:"created_at"`
	UpdatedAt               time.Time  `bun:"updated_at"`

	// TotalMatching carries COUNT(*) OVER() from the list query (scan-only,
	// never inserted or updated). Must be exported: bun skips unexported
	// fields, so the list scan cannot target them.
	TotalMatching int        `bun:"total_matching,scanonly"`
	DeletedAt     *time.Time `bun:"deleted_at,soft_delete"`
}

type OrderItemBunModel struct {
	bun.BaseModel `bun:"table:ordering.order_items,alias:oi"`

	ID                  uuid.UUID  `bun:"id,pk,type:uuid"`
	OrderID             uuid.UUID  `bun:"order_id,type:uuid"`
	PriceListItemID     *uuid.UUID `bun:"price_list_item_id,type:uuid"`
	SKU                 string     `bun:"sku"`
	ProductNameEnc      string     `bun:"product_name_enc"`
	DescriptionEnc      string     `bun:"description_enc"`
	MockupsEnc          string     `bun:"mockups_enc"`
	PerItemSurchargeIDs []string   `bun:"per_item_surcharge_ids,type:jsonb"`
	TotalQty            int        `bun:"total_qty"`
	Subtotal            int64      `bun:"subtotal"`
	EncryptedDEK        string     `bun:"encrypted_dek"`
	KEKVersion          int16      `bun:"kek_version"`
	CreatedAt           time.Time  `bun:"created_at"`
	UpdatedAt           time.Time  `bun:"updated_at"`
}

type OrderItemSizeBunModel struct {
	bun.BaseModel `bun:"table:ordering.order_item_sizes,alias:ois"`

	ID                  uuid.UUID `bun:"id,pk,type:uuid"`
	OrderItemID         uuid.UUID `bun:"order_item_id,type:uuid"`
	Size                string    `bun:"size"`
	Qty                 int       `bun:"qty"`
	UnitPrice           int64     `bun:"unit_price"`
	PerSizeSurchargeIDs []string  `bun:"per_size_surcharge_ids,type:jsonb"`
	Subtotal            int64     `bun:"subtotal"`
}

type OrderShipmentBunModel struct {
	bun.BaseModel `bun:"table:ordering.order_shipments,alias:os"`

	ID                     uuid.UUID  `bun:"id,pk,type:uuid"`
	OrderID                uuid.UUID  `bun:"order_id,type:uuid"`
	FulfillmentShipmentID  *uuid.UUID `bun:"fulfillment_shipment_id,type:uuid"`
	CourierID              uuid.UUID  `bun:"courier_id,type:uuid"`
	CourierName            string     `bun:"courier_name"`
	ServiceID              *uuid.UUID `bun:"service_id,type:uuid"`
	ServiceName            string     `bun:"service_name"`
	WeightGrams            int        `bun:"weight_grams"`
	LengthCm               int        `bun:"length_cm"`
	WidthCm                int        `bun:"width_cm"`
	HeightCm               int        `bun:"height_cm"`
	DimensionsCm           string     `bun:"dimensions_cm"`
	TrackingNumberEnc      string     `bun:"tracking_number_enc"`
	TrackingNumberBlindIdx string     `bun:"tracking_number_blind_index"`
	ReceiptPhotosEnc       string     `bun:"receipt_photos_enc"`
	EncryptedDEK           string     `bun:"encrypted_dek"`
	KEKVersion             int16      `bun:"kek_version"`
	ShippedAt              time.Time  `bun:"shipped_at"`
}

type OrderBlockBunModel struct {
	bun.BaseModel `bun:"table:ordering.order_blocks,alias:ob"`

	ID           uuid.UUID `bun:"id,pk,type:uuid"`
	OrderID      uuid.UUID `bun:"order_id,type:uuid"`
	BlockIndex   int       `bun:"block_index"`
	PrevBlockID  uuid.UUID `bun:"prev_block_id,type:uuid"`
	PrevHash     string    `bun:"prev_hash"`
	BlockHash    string    `bun:"block_hash"`
	EventType    string    `bun:"event_type"`
	FromStatus   string    `bun:"from_status"`
	ToStatus     string    `bun:"to_status"`
	ActionLabel  string    `bun:"action_label"`
	PayloadEnc   string    `bun:"payload_enc"`
	EncryptedDEK string    `bun:"encrypted_dek"`
	KEKVersion   int16     `bun:"kek_version"`
	ActorName    string    `bun:"actor_name"`
	CreatedAt    time.Time `bun:"created_at"`
}
