package model

import "time"

type PaymentResponse struct {
	ID                   string     `json:"id"`
	OrderID              string     `json:"order_id"`
	OrderNumber          string     `json:"order_number,omitempty"`
	CustomerName         string     `json:"customer_name,omitempty"`
	Amount               int64      `json:"amount"`
	GrossAmount          int64      `json:"gross_amount,omitempty"`
	GatewayFee           int64      `json:"gateway_fee,omitempty"`
	NetAmount            int64      `json:"net_amount,omitempty"`
	PaymentMethod        string     `json:"payment_method"`
	ReferenceNumber      string     `json:"reference_number,omitempty"`
	PaymentDate          string     `json:"payment_date"`
	ProofFilePath        string     `json:"proof_file_path,omitempty"`
	ProofAssetID         string     `json:"proof_asset_id,omitempty"`
	Status               string     `json:"status"`
	RecordedByUserID     string     `json:"recorded_by_user_id"`
	VerifiedByUserID     string     `json:"verified_by_user_id,omitempty"`
	VerifiedAt           *time.Time `json:"verified_at,omitempty"`
	VoidReason           string     `json:"void_reason,omitempty"`
	GatewayName          string     `json:"gateway_name,omitempty"`
	GatewayID            string     `json:"gateway_id,omitempty"`
	GatewayReference     string     `json:"gateway_reference,omitempty"`
	GatewayTransactionID string     `json:"gateway_transaction_id,omitempty"`
	GatewayMethodCode    string     `json:"gateway_method_code,omitempty"`
	GatewayStatus        string     `json:"gateway_status,omitempty"`
	PaymentLinkURL       string     `json:"payment_link_url,omitempty"`
	PaymentCode          string     `json:"payment_code,omitempty"`
	PaymentCodeType      string     `json:"payment_code_type,omitempty"`
	QRContent            string     `json:"qr_content,omitempty"`
	QRURL                string     `json:"qr_url,omitempty"`
	ExpiresAt            *time.Time `json:"expires_at,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
}

type PaymentGatewayResponse struct {
	ID                     string    `json:"id"`
	Name                   string    `json:"name"`
	Provider               string    `json:"provider"`
	ChannelType            string    `json:"channel_type"`
	Status                 string    `json:"status"`
	Environment            string    `json:"environment"`
	IsProdReady            bool      `json:"is_prod_ready"`
	RequiresAPIReplacement bool      `json:"requires_api_replacement,omitempty"`
	LogoURL                string    `json:"logo_url,omitempty"`
	Description            string    `json:"description,omitempty"`
	FeeType                string    `json:"fee_type"`
	FeeFlat                *int64    `json:"fee_flat,omitempty"`
	FeePercent             *float64  `json:"fee_percent,omitempty"`
	FeeBearer              string    `json:"fee_bearer,omitempty"`
	SettlementDays         *int      `json:"settlement_days,omitempty"`
	SettlementSLA          string    `json:"settlement_sla,omitempty"`
	MinAmount              *int64    `json:"min_amount,omitempty"`
	MaxAmount              *int64    `json:"max_amount,omitempty"`
	Instructions           string    `json:"instructions,omitempty"`
	MethodTypeCode         string    `json:"method_type_code,omitempty"`
	UpdatedAt              time.Time `json:"updated_at"`
}

type PaymentGatewayAccountResponse struct {
	ID            string    `json:"id"`
	GatewayID     string    `json:"gateway_id"`
	BankName      string    `json:"bank_name"`
	AccountNumber string    `json:"account_number"`
	AccountHolder string    `json:"account_holder"`
	IsPrimary     bool      `json:"is_primary"`
	IsActive      bool      `json:"is_active"`
	SortOrder     int       `json:"sort_order"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type BillingOrderSummaryResponse struct {
	ID                   string    `json:"id"`
	OrderNumber          string    `json:"order_number"`
	CustomerID           string    `json:"customer_id"`
	CustomerNameSnapshot string    `json:"customer_name_snapshot"`
	Status               string    `json:"status"`
	PaymentStatus        string    `json:"payment_status"`
	TotalAmount          int64     `json:"total_amount"`
	DPTargetAmount       int64     `json:"dp_target_amount"`
	PaidAmount           int64     `json:"paid_amount"`
	PendingAmount        int64     `json:"pending_amount"`
	Deadline             string    `json:"deadline"`
	CreatedAt            time.Time `json:"created_at"`
}
