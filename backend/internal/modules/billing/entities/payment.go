package entities

import (
	"time"

	"github.com/google/uuid"
)

type PaymentMethod string

const (
	MethodManualTransfer PaymentMethod = "manual_transfer"
	MethodBankTransfer   PaymentMethod = "bank_transfer"
	MethodCash           PaymentMethod = "cash"
	MethodQRIS           PaymentMethod = "qris"
	MethodVirtualAccount PaymentMethod = "virtual_account"
	MethodEWallet        PaymentMethod = "ewallet"
	MethodRetailOutlet   PaymentMethod = "retail_outlet"
	MethodCreditCard     PaymentMethod = "credit_card"
)

type PaymentStatus string

const (
	StatusRecorded PaymentStatus = "recorded"
	StatusVerified PaymentStatus = "verified"
	StatusVoided   PaymentStatus = "voided"
)

// GatewayStatus is the upstream payment lifecycle shared by gateway channels.
type GatewayStatus string

const (
	GatewayStatusPending   GatewayStatus = "pending"
	GatewayStatusPaid      GatewayStatus = "paid"
	GatewayStatusExpired   GatewayStatus = "expired"
	GatewayStatusCancelled GatewayStatus = "cancelled"
)

type PaymentGatewayStatus string

const (
	GatewayActive   PaymentGatewayStatus = "active"
	GatewayInactive PaymentGatewayStatus = "inactive"
)

type Payment struct {
	ID                      uuid.UUID
	OrderID                 uuid.UUID
	OrderNumber             string
	CustomerName            string
	Amount                  int64
	GrossAmount             int64
	GatewayFee              int64
	NetAmount               int64
	PaymentMethod           PaymentMethod
	Status                  PaymentStatus
	ReferenceNumber         string
	ReferenceNumberEnc      string
	ReferenceNumberBlindIdx string
	PaymentDate             string
	ProofFilePath           string
	ProofFilePathEnc        string
	ProofAssetID            *uuid.UUID
	RecordedByUserID        uuid.UUID
	VerifiedByUserID        *uuid.UUID
	VerifiedAt              *time.Time
	VoidReason              string
	VoidedByUserID          *uuid.UUID
	VoidedAt                *time.Time
	IsVoided                bool
	GatewayName             string
	GatewayID               *uuid.UUID
	GatewayReference        string
	GatewayTransactionID    string
	GatewayMethodCode       string
	GatewayStatus           *GatewayStatus
	PaymentLinkURL          string
	PaymentLinkURLEnc       string
	PaymentCode             string
	PaymentCodeEnc          string
	PaymentCodeType         string
	QRContent               string
	QRContentEnc            string
	QRURL                   string
	ExpiresAt               *time.Time
	WebhookRawPayloadEnc    string
	EncryptedDEK            string
	KEKVersion              int16
	CreatedAt               time.Time
	UpdatedAt               time.Time
}

// GatewayStatusUpdate carries an upstream status transition plus optional
// field refreshes. Sensitive values are already encrypted by the usecase.
type GatewayStatusUpdate struct {
	Reference         string
	Status            GatewayStatus
	TransactionID     string
	PaymentMethod     string
	PaymentChannel    string
	PaymentURLEnc     string
	PaymentCodeEnc    string
	PaymentCodeType   string
	QRContentEnc      string
	QRURL             string
	ExpiresAt         *time.Time
	PaidAt            *time.Time
	WebhookPayloadEnc string
}

type PaymentGateway struct {
	ID                    uuid.UUID
	Name                  string
	Provider              string
	ChannelType           string
	Status                PaymentGatewayStatus
	Environment           string
	IsProdReady           bool
	RequiresAPIRepacement bool
	LogoURL               string
	Description           string
	FeeType               string
	FeeFlat               *int64
	FeePercent            *float64
	FeeBearer             string
	SettlementDays        *int
	SettlementSLA         string
	MinAmount             *int64
	MaxAmount             *int64
	Instructions          string
	MethodTypeCode        string
	APIKeyEnc             string
	APISecretEnc          string
	WebhookSecretEnc      string
	EncryptedDEK          string
	KEKVersion            int16
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

type OrderBillingSummary struct {
	ID                   uuid.UUID
	OrderNumber          string
	CustomerID           uuid.UUID
	CustomerNameSnapshot string
	Status               string
	PaymentStatus        string
	TotalAmount          int64
	DPTargetAmount       int64
	PaidAmount           int64
	PendingAmount        int64
	Deadline             string
	CreatedAt            time.Time
}

type OrderListFilter struct {
	Page    int
	PerPage int
	Search  string
	Status  string
}

type PaymentListFilter struct {
	Page     int
	PerPage  int
	Search   string
	Status   string
	Method   string
	OrderID  *uuid.UUID
	DateFrom string
	DateTo   string
	SortBy   string
	SortDir  string
}

type PaymentGatewayListFilter struct {
	Page        int
	PerPage     int
	Search      string
	ChannelType string
	FeeType     string
	Environment string
	Status      string
	SortBy      string
	SortDir     string
}

// CustomerContact is the decrypted-at-usecase contact snapshot needed by the
// payment gateway. Ciphertext never leaves the backend.
type CustomerContact struct {
	ID           uuid.UUID
	Name         string
	PhoneEnc     string
	EmailEnc     string
	EncryptedDEK string
	KEKVersion   int16
}

type BelibayarTransaction struct {
	ID                uuid.UUID      `json:"id"`
	Kind              string         `json:"kind"`
	Reference         string         `json:"reference"`
	ProviderID        string         `json:"provider_id"`
	PaymentID         *uuid.UUID     `json:"payment_id"`
	OrderID           *uuid.UUID     `json:"order_id"`
	PaymentMethod     string         `json:"payment_method"`
	PaymentChannel    string         `json:"payment_channel"`
	Status            string         `json:"status"`
	Amount            int64          `json:"amount"`
	BaseAmount        int64          `json:"base_amount"`
	CustomerFee       int64          `json:"customer_fee"`
	ProviderFee       int64          `json:"provider_fee"`
	FeeBearer         string         `json:"fee_bearer"`
	NetCredit         int64          `json:"net_credit"`
	Currency          string         `json:"currency"`
	CustomerName      string         `json:"customer_name"`
	CustomerEmail     string         `json:"customer_email"`
	CustomerPhone     string         `json:"customer_phone"`
	PaymentURL        string         `json:"payment_url"`
	QRContent         string         `json:"qr_content"`
	QRURL             string         `json:"qr_url"`
	VANumber          string         `json:"va_number"`
	StaticQRReference string         `json:"static_qr_reference"`
	StaticQRLabel     string         `json:"static_qr_label"`
	ExpiresAt         *time.Time     `json:"expires_at"`
	PaidAt            *time.Time     `json:"paid_at"`
	Raw               map[string]any `json:"raw"`
	Meta              map[string]any `json:"meta"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
}

type BelibayarTransactionFilter struct {
	Page     int
	PerPage  int
	Search   string
	Kind     string `json:"kind"`
	Status   string `json:"status"`
	DateFrom string
	DateTo   string
}

type BelibayarPaymentLink struct {
	ID              uuid.UUID      `json:"id"`
	Reference       string         `json:"reference"`
	LinkID          *uuid.UUID     `json:"link_id"`
	PaymentLinkURL  string         `json:"payment_link_url"`
	Amount          int64          `json:"amount"`
	BaseAmount      int64          `json:"base_amount"`
	CustomerFee     int64          `json:"customer_fee"`
	Currency        string         `json:"currency"`
	ChannelsAllowed []string       `json:"channels_allowed"`
	Description     string         `json:"description"`
	CustomerName    string         `json:"customer_name"`
	CustomerEmail   string         `json:"customer_email"`
	CustomerPhone   string         `json:"customer_phone"`
	ExpiryMinutes   int            `json:"expiry_minutes"`
	Status          string         `json:"status"`
	ExpiresAt       *time.Time     `json:"expires_at"`
	PaidAt          *time.Time     `json:"paid_at"`
	TransactionID   string         `json:"transaction_id"`
	Transaction     map[string]any `json:"transaction"`
	CreatedByUserID *uuid.UUID     `json:"created_by_user_id"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

type BelibayarStaticQR struct {
	ID              uuid.UUID  `json:"id"`
	Reference       string     `json:"reference"`
	MerchantRef     string     `json:"merchant_reference"`
	Label           string     `json:"label"`
	QRContent       string     `json:"qr_content"`
	Status          string     `json:"status"`
	DeactivatedAt   *time.Time `json:"deactivated_at"`
	CreatedByUserID *uuid.UUID `json:"created_by_user_id"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// PaymentGatewayAccount is a bank account attached to a manual-transfer bank gateway.
type PaymentGatewayAccount struct {
	ID            uuid.UUID
	GatewayID     uuid.UUID
	GatewayName   string
	AccountNumber string
	AccountHolder string
	IsPrimary     bool
	IsActive      bool
	SortOrder     int
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
