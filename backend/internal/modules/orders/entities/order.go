package entities

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
)

type OrderWorkflowStatus string

const (
	StatusDraft          OrderWorkflowStatus = "draft"
	StatusWaitingPayment OrderWorkflowStatus = "waiting-payment"
	StatusProcess        OrderWorkflowStatus = "process"
	StatusShipment       OrderWorkflowStatus = "shipment"
	StatusCompleted      OrderWorkflowStatus = "completed"
)

// OrderPaymentStatus is the payment lifecycle attached to an order.
type OrderPaymentStatus string

const (
	PaymentStatusUnpaid  OrderPaymentStatus = "unpaid"
	PaymentStatusPartial OrderPaymentStatus = "partial"
	PaymentStatusPaid    OrderPaymentStatus = "paid"
)

// Filter tokens used by order list queries.
const (
	PaymentStatusAllUnpaid = "all_unpaid"
	ArchivedActive         = "active"
	ArchivedArchived       = "archived"
	ArchivedAll            = "all"
)

const GenesisPrevHash = "0000000000000000000000000000000000000000000000000000000000000000"

type OrderMockup struct {
	AssetID   string `json:"asset_id,omitempty"`
	FileName  string `json:"file_name"`
	MimeType  string `json:"mime_type"`
	URL       string `json:"url"`
	SizeBytes int64  `json:"size_bytes"`
}

type OrderReceiptPhoto struct {
	AssetID   string `json:"asset_id,omitempty"`
	FileName  string `json:"file_name"`
	MimeType  string `json:"mime_type"`
	URL       string `json:"url"`
	SizeBytes int64  `json:"size_bytes"`
}

type OrderItemSize struct {
	ID                  uuid.UUID `json:"id"`
	OrderItemID         uuid.UUID `json:"order_item_id"`
	Size                string    `json:"size"`
	Qty                 int       `json:"qty"`
	UnitPrice           int64     `json:"unit_price"`
	PerSizeSurchargeIDs []string  `json:"per_size_surcharge_ids"`
	Subtotal            int64     `json:"subtotal"`
}

type OrderItem struct {
	ID                  uuid.UUID       `json:"id"`
	OrderID             uuid.UUID       `json:"order_id"`
	PriceListItemID     *uuid.UUID      `json:"price_list_item_id,omitempty"`
	SKU                 string          `json:"sku,omitempty"`
	ProductName         string          `json:"product_name"`
	Description         string          `json:"description"`
	Mockups             []OrderMockup   `json:"mockups"`
	PerItemSurchargeIDs []string        `json:"per_item_surcharge_ids"`
	BaseDays            int             `json:"base_days"`
	SurchargeDays       int             `json:"surcharge_days"`
	EstimatedDays       int             `json:"estimated_days"`
	Sizes               []OrderItemSize `json:"sizes"`
	TotalQty            int             `json:"total_qty"`
	Subtotal            int64           `json:"subtotal"`
}

type OrderPause struct {
	ID              uuid.UUID  `json:"id"`
	OrderID         uuid.UUID  `json:"order_id"`
	PausedAt        time.Time  `json:"paused_at"`
	PausedByUserID  *uuid.UUID `json:"paused_by_user_id,omitempty"`
	Reason          string     `json:"reason"`
	ResumedAt       *time.Time `json:"resumed_at,omitempty"`
	ResumedByUserID *uuid.UUID `json:"resumed_by_user_id,omitempty"`
}

type CalendarOrder struct {
	ID               uuid.UUID  `json:"id"`
	Code             string     `json:"code"`
	Status           string     `json:"status"`
	EstimatedDays    int        `json:"estimated_days"`
	StartDate        time.Time  `json:"start_date"`
	EstimatedEndDate *time.Time `json:"estimated_end_date,omitempty"`
	PausedAt         *time.Time `json:"paused_at,omitempty"`
}

type OrderShippingPlan struct {
	OrderID              uuid.UUID  `json:"order_id"`
	CustomerAddressID    *uuid.UUID `json:"customer_address_id,omitempty"`
	AddressLabel         string     `json:"address_label,omitempty"`
	RecipientName        string     `json:"recipient_name,omitempty"`
	RecipientPhone       string     `json:"recipient_phone,omitempty"`
	AddressStreet        string     `json:"address_street,omitempty"`
	AddressCity          string     `json:"address_city,omitempty"`
	AddressProvince      string     `json:"address_province,omitempty"`
	AddressPostalCode    string     `json:"address_postal_code,omitempty"`
	DestinationAreaID    string     `json:"destination_area_id,omitempty"`
	DestinationLatitude  string     `json:"destination_latitude,omitempty"`
	DestinationLongitude string     `json:"destination_longitude,omitempty"`
	WeightSource         string     `json:"weight_source"`
	EstimatedWeightGrams int        `json:"estimated_weight_grams"`
	WeightGrams          int        `json:"weight_grams"`
	LengthCm             int        `json:"length_cm"`
	WidthCm              int        `json:"width_cm"`
	HeightCm             int        `json:"height_cm"`
	CourierID            *uuid.UUID `json:"courier_id,omitempty"`
	ServiceID            *uuid.UUID `json:"service_id,omitempty"`
	BiteshipQuoteID      *uuid.UUID `json:"biteship_quote_id,omitempty"`
	ExternalCourierCode  string     `json:"external_courier_code,omitempty"`
	ExternalServiceCode  string     `json:"external_service_code,omitempty"`
	CourierName          string     `json:"courier_name,omitempty"`
	ServiceName          string     `json:"service_name,omitempty"`
	ShippingFee          int64      `json:"shipping_fee"`
	UpdatedAt            time.Time  `json:"updated_at,omitempty"`
}

type OrderShipment struct {
	ID                    uuid.UUID           `json:"id"`
	OrderID               uuid.UUID           `json:"order_id"`
	FulfillmentShipmentID *uuid.UUID          `json:"fulfillment_shipment_id,omitempty"`
	CourierID             uuid.UUID           `json:"courier_id"`
	CourierName           string              `json:"courier_name"`
	ServiceID             *uuid.UUID          `json:"service_id,omitempty"`
	ServiceName           string              `json:"service_name,omitempty"`
	WeightGrams           int                 `json:"weight_grams"`
	LengthCm              int                 `json:"length_cm"`
	WidthCm               int                 `json:"width_cm"`
	HeightCm              int                 `json:"height_cm"`
	DimensionsCm          string              `json:"dimensions_cm"`
	TrackingNumber        string              `json:"tracking_number"`
	ReceiptPhotos         []OrderReceiptPhoto `json:"receipt_photos"`
	ShippedAt             time.Time           `json:"shipped_at"`
}

type OrderPaymentLog struct {
	ID                 uuid.UUID `json:"id"`
	Scheme             string    `json:"scheme"`
	DPPercent          *int      `json:"dp_percent,omitempty"`
	Amount             int64     `json:"amount"`
	GatewayFee         int64     `json:"gateway_fee"`
	TotalPaid          int64     `json:"total_paid"`
	PaymentGatewayID   string    `json:"payment_gateway_id"`
	PaymentGatewayName string    `json:"payment_gateway_name"`
	PaymentChannelType string    `json:"payment_channel_type"`
	ReferenceNo        string    `json:"reference_no,omitempty"`
	GatewayReference   string    `json:"gateway_reference,omitempty"`
	// GatewayStatus + ExpiresAt memungkinkan frontend membedakan pembayaran
	// gateway pending yang masih aktif vs kedaluwarsa (banner pending).
	GatewayStatus string     `json:"gateway_status,omitempty"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	Status        string     `json:"status"`
	PaidAt        time.Time  `json:"paid_at"`
}

type OrderBlock struct {
	ID          uuid.UUID `json:"id"`
	OrderID     uuid.UUID `json:"order_id"`
	BlockIndex  int       `json:"block_index"`
	PrevBlockID uuid.UUID `json:"prev_block_id"`
	PrevHash    string    `json:"prev_hash"`
	BlockHash   string    `json:"block_hash"`
	EventType   string    `json:"event_type"`
	FromStatus  string    `json:"from_status,omitempty"`
	ToStatus    string    `json:"to_status"`
	ActionLabel string    `json:"action_label"`
	PayloadJSON string    `json:"payload_json,omitempty"`
	ActorName   string    `json:"actor_name"`
	CreatedAt   time.Time `json:"created_at"`
}

type Order struct {
	ID                      uuid.UUID           `json:"id"`
	Code                    string              `json:"code"`
	Name                    string              `json:"name"`
	CustomerID              uuid.UUID           `json:"customer_id"`
	CustomerName            string              `json:"customer_name"`
	CustomerCode            string              `json:"customer_code"`
	PriceListID             *uuid.UUID          `json:"price_list_id,omitempty"`
	PriceListName           string              `json:"price_list_name,omitempty"`
	Description             string              `json:"description,omitempty"`
	ShippingFee             int64               `json:"shipping_fee"`
	PerOrderSurchargeIDs    []string            `json:"per_order_surcharge_ids"`
	Items                   []OrderItem         `json:"items"`
	SubtotalItems           int64               `json:"subtotal_items"`
	TotalPerOrderSurcharges int64               `json:"total_per_order_surcharges"`
	GrandTotal              int64               `json:"grand_total"`
	EstimatedDays           int                 `json:"estimated_days"`
	StartDate               *time.Time          `json:"start_date,omitempty"`
	EstimatedEndDate        *time.Time          `json:"estimated_end_date,omitempty"`
	Deadline                time.Time           `json:"deadline"`
	PausedAt                *time.Time          `json:"paused_at,omitempty"`
	Pauses                  []OrderPause        `json:"pauses,omitempty"`
	PaidAmount              int64               `json:"paid_amount"`
	Status                  OrderWorkflowStatus `json:"status"`
	IsArchived              bool                `json:"is_archived"`
	QCReady                 bool                `json:"qc_ready"`
	PrevOrderID             uuid.UUID           `json:"prev_order_id"`
	OrderHash               string              `json:"order_hash"`
	ChainValid              bool                `json:"chain_valid"`
	Shipment                *OrderShipment      `json:"shipment,omitempty"`
	ShippingPlan            *OrderShippingPlan  `json:"shipping_plan,omitempty"`
	PaymentLogs             []OrderPaymentLog   `json:"payment_logs"`
	Blocks                  []OrderBlock        `json:"blocks"`
	CreatedAt               time.Time           `json:"created_at"`
	UpdatedAt               time.Time           `json:"updated_at"`
}

const base32Digits = "0123456789ABCDEFGHIJKLMNOPQRSTUV"

// GenerateTrOrderCode creates `TR` + Base32(YYYYMMDD + 1digit seq + 5digit random).
func GenerateTrOrderCode(t time.Time, seq int) string {
	utc := t.UTC()
	var nBig *big.Int
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	rnd := int(binaryUint32(b) % 100000)
	payload := fmt.Sprintf("%04d%02d%02d%d%05d", utc.Year(), int(utc.Month()), utc.Day(), seq%10, rnd)
	nBig, _ = new(big.Int).SetString(payload, 10)
	if nBig == nil || nBig.Sign() <= 0 {
		return "TR0"
	}
	thirtyTwo := big.NewInt(32)
	mod := new(big.Int)
	var out strings.Builder
	digits := make([]byte, 0, 12)
	for nBig.Sign() > 0 {
		nBig.DivMod(nBig, thirtyTwo, mod)
		digits = append(digits, base32Digits[mod.Int64()])
	}
	out.WriteString("TR")
	for i := len(digits) - 1; i >= 0; i-- {
		out.WriteByte(digits[i])
	}
	return out.String()
}

func binaryUint32(b []byte) uint32 {
	return uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
}

// ComputeBlockHash computes deterministic SHA-256 hex digest for an order block.
func ComputeBlockHash(
	blockID uuid.UUID,
	orderID uuid.UUID,
	blockIndex int,
	prevBlockID uuid.UUID,
	prevHash string,
	eventType string,
	toStatus string,
	payloadJSON string,
	createdAt time.Time,
) string {
	raw := fmt.Sprintf(
		"%s|%s|%d|%s|%s|%s|%s|%s|%s",
		blockID.String(),
		orderID.String(),
		blockIndex,
		prevBlockID.String(),
		prevHash,
		eventType,
		toStatus,
		payloadJSON,
		createdAt.UTC().Format(time.RFC3339Nano),
	)
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// VerifyOrderBlocks verifies genesis nil UUID (00000000-0000-0000-0000-000000000000) and hash chaining.
func VerifyOrderBlocks(blocks []OrderBlock) bool {
	if len(blocks) == 0 {
		return false
	}
	for i, blk := range blocks {
		if blk.BlockIndex != i {
			return false
		}
		if i == 0 {
			if blk.PrevBlockID != uuid.Nil || blk.PrevHash != GenesisPrevHash {
				return false
			}
		} else {
			prev := blocks[i-1]
			if blk.PrevBlockID != prev.ID || blk.PrevHash != prev.BlockHash {
				return false
			}
		}
		expected := ComputeBlockHash(
			blk.ID,
			blk.OrderID,
			blk.BlockIndex,
			blk.PrevBlockID,
			blk.PrevHash,
			blk.EventType,
			blk.ToStatus,
			blk.PayloadJSON,
			blk.CreatedAt,
		)
		if blk.BlockHash != expected {
			return false
		}
	}
	return true
}
