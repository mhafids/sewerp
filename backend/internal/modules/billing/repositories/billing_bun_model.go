package repositories

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type orderBunModel struct {
	bun.BaseModel `bun:"table:ordering.orders,alias:o"`

	ID                   uuid.UUID  `bun:"id,pk,type:uuid"`
	OrderNumber          string     `bun:"order_number"`
	CustomerID           uuid.UUID  `bun:"customer_id,type:uuid"`
	CustomerNameSnapshot string     `bun:"customer_name_snapshot"`
	Status               string     `bun:"status"`
	PaymentStatus        string     `bun:"payment_status"`
	TotalAmount          int64      `bun:"total_amount"`
	DPTargetAmount       int64      `bun:"dp_target_amount"`
	PaidAmount           int64      `bun:"paid_amount"`
	Deadline             time.Time  `bun:"deadline"`
	CreatedAt            time.Time  `bun:"created_at"`
	UpdatedAt            time.Time  `bun:"updated_at"`
	DeletedAt            *time.Time `bun:"deleted_at"`
}

type paymentBunModel struct {
	bun.BaseModel `bun:"table:billing.payments,alias:p"`

	ID                      uuid.UUID  `bun:"id,pk,type:uuid"`
	OrderID                 uuid.UUID  `bun:"order_id,type:uuid"`
	Amount                  int64      `bun:"amount"`
	GrossAmount             int64      `bun:"gross_amount"`
	GatewayFee              int64      `bun:"gateway_fee"`
	NetAmount               int64      `bun:"net_amount"`
	PaymentMethod           string     `bun:"payment_method"`
	Status                  string     `bun:"status"`
	ReferenceNumberEnc      string     `bun:"reference_number_enc"`
	ReferenceNumberBlindIdx string     `bun:"reference_number_blind_index"`
	PaymentDate             time.Time  `bun:"payment_date,type:date"`
	ProofFilePathEnc        string     `bun:"proof_file_path_enc"`
	ProofAssetID            *uuid.UUID `bun:"proof_asset_id,type:uuid"`
	RecordedByUserID        uuid.UUID  `bun:"recorded_by_user_id,type:uuid"`
	VerifiedByUserID        *uuid.UUID `bun:"verified_by_user_id,type:uuid"`
	VerifiedAt              *time.Time `bun:"verified_at"`
	VoidReason              *string    `bun:"void_reason"`
	VoidedByUserID          *uuid.UUID `bun:"voided_by_user_id,type:uuid"`
	VoidedAt                *time.Time `bun:"voided_at"`
	IsVoided                bool       `bun:"is_voided"`
	GatewayName             *string    `bun:"gateway_name"`
	GatewayID               *uuid.UUID `bun:"gateway_id,type:uuid"`
	GatewayReference        *string    `bun:"gateway_reference"`
	GatewayTransactionID    *string    `bun:"gateway_transaction_id"`
	GatewayMethodCode       *string    `bun:"gateway_method_code"`
	GatewayStatus           *string    `bun:"gateway_status"`
	PaymentLinkURLEnc       string     `bun:"payment_link_url_enc"`
	PaymentCodeEnc          string     `bun:"payment_code_enc"`
	PaymentCodeType         *string    `bun:"payment_code_type"`
	QRContentEnc            string     `bun:"qr_content_enc"`
	QRURL                   string     `bun:"qr_url"`
	ExpiresAt               *time.Time `bun:"expires_at"`
	WebhookRawPayloadEnc    string     `bun:"webhook_raw_payload_enc"`
	EncryptedDEK            string     `bun:"encrypted_dek"`
	KEKVersion              int16      `bun:"kek_version"`
	CreatedAt               time.Time  `bun:"created_at"`
	UpdatedAt               time.Time  `bun:"updated_at"`

	OrderNumber  string `bun:"order_number,scanonly"`
	CustomerName string `bun:"customer_name,scanonly"`
}

type paymentVoidBunModel struct {
	bun.BaseModel `bun:"table:billing.payment_voids,alias:pv"`

	ID             uuid.UUID `bun:"id,pk,type:uuid"`
	PaymentID      uuid.UUID `bun:"payment_id,type:uuid"`
	VoidedByUserID uuid.UUID `bun:"voided_by_user_id,type:uuid"`
	Reason         string    `bun:"reason"`
	VoidedAt       time.Time `bun:"voided_at"`
}

type paymentGatewayBunModel struct {
	bun.BaseModel `bun:"table:billing.payment_gateways,alias:pg"`

	ID                     uuid.UUID `bun:"id,pk,type:uuid"`
	Name                   string    `bun:"name"`
	Provider               string    `bun:"provider"`
	ChannelType            string    `bun:"channel_type"`
	Status                 string    `bun:"status"`
	Environment            string    `bun:"environment"`
	IsProdReady            bool      `bun:"is_prod_ready"`
	RequiresAPIReplacement bool      `bun:"requires_api_replacement"`
	LogoURL                *string   `bun:"logo_url"`
	Description            *string   `bun:"description"`
	FeeType                string    `bun:"fee_type"`
	FeeFlat                *int64    `bun:"fee_flat"`
	FeePercent             *float64  `bun:"fee_percent"`
	FeeBearer              *string   `bun:"fee_bearer"`
	SettlementDays         *int      `bun:"settlement_days"`
	SettlementSLA          *string   `bun:"settlement_sla"`
	MinAmount              *int64    `bun:"min_amount"`
	MaxAmount              *int64    `bun:"max_amount"`
	Instructions           *string   `bun:"instructions"`
	MethodTypeCode         *string   `bun:"method_type_code"`
	APIKeyEnc              string    `bun:"api_key_enc"`
	APISecretEnc           string    `bun:"api_secret_enc"`
	WebhookSecretEnc       string    `bun:"webhook_secret_enc"`
	EncryptedDEK           string    `bun:"encrypted_dek"`
	KEKVersion             int16     `bun:"kek_version"`
	CreatedAt              time.Time `bun:"created_at"`
	UpdatedAt              time.Time `bun:"updated_at"`
}

type paymentGatewayAccountBunModel struct {
	bun.BaseModel `bun:"table:billing.payment_gateway_accounts,alias:pga"`

	ID            uuid.UUID `bun:"id,pk,type:uuid"`
	GatewayID     uuid.UUID `bun:"gateway_id,type:uuid"`
	AccountNumber string    `bun:"account_number"`
	AccountHolder string    `bun:"account_holder"`
	IsPrimary     bool      `bun:"is_primary"`
	IsActive      bool      `bun:"is_active"`
	SortOrder     int       `bun:"sort_order"`
	CreatedAt     time.Time `bun:"created_at"`
	UpdatedAt     time.Time `bun:"updated_at"`

	GatewayName string `bun:"gateway_name,scanonly"`
}

type customerContactBunModel struct {
	bun.BaseModel `bun:"table:crm.customers,alias:c"`

	ID           uuid.UUID `bun:"id,pk,type:uuid"`
	Name         string    `bun:"name"`
	PhoneEnc     string    `bun:"phone_enc"`
	EmailEnc     *string   `bun:"email_enc"`
	EncryptedDEK string    `bun:"encrypted_dek"`
	KEKVersion   int16     `bun:"kek_version"`
}

type belibayarTransactionBunModel struct {
	bun.BaseModel `bun:"table:billing.belibayar_transactions,alias:bt"`

	ID                uuid.UUID       `bun:"id,pk,type:uuid"`
	Kind              string          `bun:"kind"`
	Reference         string          `bun:"reference"`
	ProviderID        string          `bun:"provider_id"`
	PaymentID         *uuid.UUID      `bun:"payment_id,type:uuid"`
	OrderID           *uuid.UUID      `bun:"order_id,type:uuid"`
	PaymentMethod     string          `bun:"payment_method"`
	PaymentChannel    string          `bun:"payment_channel"`
	Status            string          `bun:"status"`
	Amount            int64           `bun:"amount"`
	BaseAmount        int64           `bun:"base_amount"`
	CustomerFee       int64           `bun:"customer_fee"`
	ProviderFee       int64           `bun:"provider_fee"`
	FeeBearer         string          `bun:"fee_bearer"`
	NetCredit         int64           `bun:"net_credit"`
	Currency          string          `bun:"currency"`
	CustomerName      string          `bun:"customer_name"`
	CustomerEmail     string          `bun:"customer_email"`
	CustomerPhone     string          `bun:"customer_phone"`
	PaymentURL        string          `bun:"payment_url"`
	QRContent         string          `bun:"qr_content"`
	QRURL             string          `bun:"qr_url"`
	VANumber          string          `bun:"va_number"`
	StaticQRReference string          `bun:"static_qr_reference"`
	StaticQRLabel     string          `bun:"static_qr_label"`
	ExpiresAt         *time.Time      `bun:"expires_at"`
	PaidAt            *time.Time      `bun:"paid_at"`
	Raw               json.RawMessage `bun:"raw,type:jsonb"`
	Meta              json.RawMessage `bun:"meta,type:jsonb"`
	CreatedAt         time.Time       `bun:"created_at"`
	UpdatedAt         time.Time       `bun:"updated_at"`
}

type belibayarPaymentLinkBunModel struct {
	bun.BaseModel `bun:"table:billing.belibayar_payment_links,alias:bl"`

	ID                 uuid.UUID       `bun:"id,pk,type:uuid"`
	Reference          string          `bun:"reference"`
	LinkID             *uuid.UUID      `bun:"link_id,type:uuid"`
	PaymentLinkURL     string          `bun:"payment_link_url"`
	Amount             int64           `bun:"amount"`
	BaseAmount         int64           `bun:"base_amount"`
	CustomerFee        int64           `bun:"customer_fee"`
	Currency           string          `bun:"currency"`
	ChannelsAllowed    json.RawMessage `bun:"channels_allowed,type:jsonb"`
	Description        string          `bun:"description"`
	CustomerName       string          `bun:"customer_name"`
	CustomerEmail      string          `bun:"customer_email"`
	CustomerPhone      string          `bun:"customer_phone"`
	ExpiryMinutes      int             `bun:"expiry_minutes"`
	Status             string          `bun:"status"`
	ExpiresAt          *time.Time      `bun:"expires_at"`
	PaidAt             *time.Time      `bun:"paid_at"`
	TransactionID      string          `bun:"transaction_id"`
	TransactionPayload json.RawMessage `bun:"transaction_payload,type:jsonb"`
	CreatedByUserID    *uuid.UUID      `bun:"created_by_user_id,type:uuid"`
	CreatedAt          time.Time       `bun:"created_at"`
	UpdatedAt          time.Time       `bun:"updated_at"`
}

type belibayarStaticQRBunModel struct {
	bun.BaseModel `bun:"table:billing.belibayar_static_qris,alias:bs"`

	ID              uuid.UUID  `bun:"id,pk,type:uuid"`
	Reference       string     `bun:"reference"`
	MerchantRef     *string    `bun:"merchant_reference"`
	Label           string     `bun:"label"`
	QRContent       string     `bun:"qr_content"`
	Status          string     `bun:"status"`
	DeactivatedAt   *time.Time `bun:"deactivated_at"`
	CreatedByUserID *uuid.UUID `bun:"created_by_user_id,type:uuid"`
	CreatedAt       time.Time  `bun:"created_at"`
	UpdatedAt       time.Time  `bun:"updated_at"`
}

type belibayarWebhookEventBunModel struct {
	bun.BaseModel `bun:"table:billing.belibayar_webhook_events,alias:bw"`

	ID            uuid.UUID       `bun:"id,pk,type:uuid"`
	EventKey      string          `bun:"event_key"`
	EventType     string          `bun:"event_type"`
	Reference     string          `bun:"reference"`
	TransactionID string          `bun:"transaction_id"`
	Status        string          `bun:"status"`
	Payload       json.RawMessage `bun:"payload,type:jsonb"`
	ProcessedAt   time.Time       `bun:"processed_at"`
	CreatedAt     time.Time       `bun:"created_at"`
}
