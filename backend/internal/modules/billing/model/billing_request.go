package model

import (
	"strings"

	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type PaymentListQuery struct {
	sharedmodel.PaginationQuery
	Search     string `query:"search" validate:"omitempty,max=100,no_ctrl"`
	Status     string `query:"status" validate:"omitempty,enum=billing.payment_status_filter"`
	Method     string `query:"method" validate:"omitempty,enum=billing.payment_method_filter"`
	OrderID    string `query:"order_id" validate:"omitempty,uuidv7"`
	DateFrom   string `query:"date_from" validate:"omitempty,datetime=2006-01-02"`
	DateTo     string `query:"date_to" validate:"omitempty,datetime=2006-01-02"`
	PerPageVal int    `validate:"omitempty,enum=per_page"`
	SortByVal  string `validate:"omitempty,enum=billing.payment_sort"`
	SortDirVal string `validate:"omitempty,enum=sort_dir"`
}

func (q PaymentListQuery) NormalizeAndSync() PaymentListQuery {
	q.PaginationQuery = q.PaginationQuery.Normalize("created_at")
	if q.Status == "" {
		q.Status = "all"
	}
	if q.Method == "" {
		q.Method = "all"
	}
	q.Search = strings.TrimSpace(q.Search)
	q.SortBy = strings.ToLower(strings.TrimSpace(q.SortBy))
	q.SortDir = strings.ToLower(strings.TrimSpace(q.SortDir))
	q.PerPageVal = q.PerPage
	q.SortByVal = q.SortBy
	q.SortDirVal = q.SortDir

	return q
}

type PaymentGatewayListQuery struct {
	sharedmodel.PaginationQuery
	Search      string `query:"search" validate:"omitempty,max=100,no_ctrl"`
	ChannelType string `query:"channel_type" validate:"omitempty,enum=billing.gateway_channel_type_filter"`
	FeeType     string `query:"fee_type" validate:"omitempty,enum=billing.gateway_fee_type_filter"`
	Environment string `query:"environment" validate:"omitempty,enum=billing.gateway_environment_filter"`
	Status      string `query:"status" validate:"omitempty,enum=billing.gateway_status_filter"`
	PerPageVal  int    `validate:"omitempty,enum=per_page"`
	SortByVal   string `validate:"omitempty,enum=billing.gateway_sort"`
	SortDirVal  string `validate:"omitempty,enum=sort_dir"`
}

func (q PaymentGatewayListQuery) NormalizeAndSync() PaymentGatewayListQuery {
	if q.SortDir == "" {
		q.SortDir = "asc"
	}
	q.PaginationQuery = q.PaginationQuery.Normalize("name")
	if q.ChannelType == "" {
		q.ChannelType = "all"
	}
	if q.FeeType == "" {
		q.FeeType = "all"
	}
	if q.Environment == "" {
		q.Environment = "all"
	}
	if q.Status == "" {
		q.Status = "all"
	}
	q.Search = strings.TrimSpace(q.Search)
	q.SortBy = strings.ToLower(strings.TrimSpace(q.SortBy))
	q.SortDir = strings.ToLower(strings.TrimSpace(q.SortDir))
	q.PerPageVal = q.PerPage
	q.SortByVal = q.SortBy
	q.SortDirVal = q.SortDir

	return q
}

type CreatePaymentTransactionInput struct {
	OrderID         string `json:"order_id" validate:"required,uuidv7"`
	Amount          int64  `json:"amount" validate:"required,min=1,max=1000000000"`
	Method          string `json:"method" validate:"omitempty,enum=billing.payment_method"`
	PaymentMethod   string `json:"payment_method" validate:"omitempty,enum=billing.payment_method"`
	Reference       string `json:"reference" validate:"omitempty,max=100,no_ctrl"`
	ReferenceNumber string `json:"reference_number" validate:"omitempty,max=100,no_ctrl"`
	PaymentDate     string `json:"payment_date" validate:"required,datetime=2006-01-02"`
	ProofFilePath   string `json:"proof_file_path" validate:"omitempty,max=500,no_ctrl"`
	ProofAssetID    string `json:"proof_asset_id" validate:"omitempty,uuidv7"`
}

type CreatePaymentRequest struct {
	Transaction     *CreatePaymentTransactionInput `json:"transaction,omitempty"`
	OrderID         string                         `json:"order_id,omitempty" validate:"omitempty,uuidv7"`
	Amount          int64                          `json:"amount,omitempty" validate:"omitempty,min=1,max=1000000000"`
	Method          string                         `json:"method,omitempty" validate:"omitempty,enum=billing.payment_method"`
	PaymentMethod   string                         `json:"payment_method,omitempty" validate:"omitempty,enum=billing.payment_method"`
	Reference       string                         `json:"reference,omitempty" validate:"omitempty,max=100,no_ctrl"`
	ReferenceNumber string                         `json:"reference_number,omitempty" validate:"omitempty,max=100,no_ctrl"`
	PaymentDate     string                         `json:"payment_date,omitempty" validate:"omitempty,datetime=2006-01-02"`
	ProofFilePath   string                         `json:"proof_file_path,omitempty" validate:"omitempty,max=500,no_ctrl"`
	ProofAssetID    string                         `json:"proof_asset_id,omitempty" validate:"omitempty,uuidv7"`
}

func (r CreatePaymentRequest) EffectiveTransaction() (CreatePaymentTransactionInput, bool) {
	if r.Transaction != nil {
		return *r.Transaction, true
	}
	return CreatePaymentTransactionInput{
		OrderID:         r.OrderID,
		Amount:          r.Amount,
		Method:          r.Method,
		PaymentMethod:   r.PaymentMethod,
		Reference:       r.Reference,
		ReferenceNumber: r.ReferenceNumber,
		PaymentDate:     r.PaymentDate,
		ProofFilePath:   r.ProofFilePath,
		ProofAssetID:    r.ProofAssetID,
	}, false
}

type VoidPaymentInner struct {
	Reason string `json:"reason" validate:"required,min=5,max=300,no_ctrl"`
}

type VoidPaymentRequest struct {
	Void   *VoidPaymentInner `json:"void,omitempty"`
	Reason string            `json:"reason,omitempty" validate:"omitempty,min=5,max=300,no_ctrl"`
}

func (r VoidPaymentRequest) EffectiveReason() string {
	if r.Void != nil {
		return strings.TrimSpace(r.Void.Reason)
	}
	return strings.TrimSpace(r.Reason)
}

type UpdatePaymentGatewayStatusRequest struct {
	Status string `json:"status" validate:"required,enum=billing.gateway_status"`
}

type UpdatePaymentGatewayFeeRequest struct {
	FeeType    string   `json:"fee_type" validate:"required,enum=billing.gateway_fee_type"`
	FeeFlat    *int64   `json:"fee_flat" validate:"omitempty,min=0,max=1000000000"`
	FeePercent *float64 `json:"fee_percent" validate:"omitempty,min=0,max=100"`
	FeeBearer  string   `json:"fee_bearer" validate:"required,enum=billing.fee_bearer"`
}

type CreateBelibayarPaymentRequest struct {
	OrderID          string `json:"order_id" validate:"required,uuidv7"`
	GatewayID        string `json:"gateway_id" validate:"required,uuidv7"`
	Amount           int64  `json:"amount" validate:"required,min=1,max=1000000000"`
	ExpiresInMinutes int    `json:"expires_in_minutes" validate:"omitempty,min=15,max=43200"`
	CallbackURL      string `json:"callback_url" validate:"omitempty,url,max=500,no_ctrl"`
	SuccessReturnURL string `json:"success_return_url" validate:"omitempty,url,max=500,no_ctrl"`
	CancelReturnURL  string `json:"cancel_return_url" validate:"omitempty,url,max=500,no_ctrl"`
}

type CancelBelibayarPaymentRequest struct {
	Reason string `json:"reason" validate:"omitempty,min=3,max=300,no_ctrl"`
}

type SimulateBelibayarPaymentRequest struct {
	Action string `json:"action" validate:"required,enum=billing.belibayar_sim_action"`
}

type CreateBelibayarPaymentLinkRequest struct {
	Reference       string   `json:"reference" validate:"omitempty,min=5,max=50,no_ctrl"`
	Amount          int64    `json:"amount" validate:"required,min=1,max=1000000000"`
	ChannelsAllowed []string `json:"channels_allowed" validate:"omitempty,max=20,dive,max=40,no_ctrl"`
	Description     string   `json:"description" validate:"omitempty,max=500,no_ctrl"`
	CustomerName    string   `json:"customer_name" validate:"omitempty,max=150,no_ctrl"`
	CustomerEmail   string   `json:"customer_email" validate:"omitempty,email,max=200"`
	CustomerPhone   string   `json:"customer_phone" validate:"omitempty,max=40,no_ctrl"`
	ExpiryMinutes   int      `json:"expiry_minutes" validate:"required,enum=billing.payment_link_expiry"`
	SuccessURL      string   `json:"success_url" validate:"omitempty,url,max=500,no_ctrl"`
	FailureURL      string   `json:"failure_url" validate:"omitempty,url,max=500,no_ctrl"`
}

type PaymentLinkStatusRequest struct {
	LocalID string `json:"local_id" validate:"omitempty,uuidv7"`
	Reason  string `json:"reason" validate:"omitempty,min=3,max=300,no_ctrl"`
}

type CreateStaticQRRequest struct {
	Label     string `json:"label" validate:"required,min=2,max=100,no_ctrl"`
	Reference string `json:"reference" validate:"omitempty,max=80,no_ctrl"`
}

type SimulateStaticQRRequest struct {
	Amount int64 `json:"amount" validate:"required,min=1,max=1000000000"`
}

type WithdrawInquiryInput struct {
	DestinationType string `json:"destination_type" validate:"omitempty,enum=billing.destination_type"`
	BankCode        string `json:"bank_code" validate:"required,max=20,no_ctrl"`
	AccountNo       string `json:"account_no" validate:"required,max=40,no_ctrl"`
	Amount          int64  `json:"amount" validate:"required,min=1,max=10000000000"`
}

type WithdrawInput struct {
	Reference   string `json:"reference" validate:"omitempty,min=5,max=100,no_ctrl"`
	Amount      int64  `json:"amount" validate:"required,min=1,max=10000000000"`
	InquiryID   int64  `json:"inquiry_id" validate:"required,min=1"`
	AccountName string `json:"account_name" validate:"required,min=2,max=150,no_ctrl"`
	Type        string `json:"type" validate:"omitempty,enum=billing.destination_type"`
	Gratis      *bool  `json:"gratis,omitempty"`
	Remark      string `json:"remark" validate:"omitempty,max=300,no_ctrl"`
}

type BelibayarTransactionListQuery struct {
	sharedmodel.PaginationQuery
	Search   string `query:"search" validate:"omitempty,max=100,no_ctrl"`
	Kind     string `query:"kind" validate:"omitempty,enum=billing.belibayar_kind"`
	Status   string `query:"status" validate:"omitempty,enum=billing.belibayar_status"`
	DateFrom string `query:"date_from" validate:"omitempty,datetime=2006-01-02"`
	DateTo   string `query:"date_to" validate:"omitempty,datetime=2006-01-02"`
}

func (q BelibayarTransactionListQuery) NormalizeAndSync() BelibayarTransactionListQuery {
	q.PaginationQuery = q.PaginationQuery.Normalize("created_at")
	if q.Kind == "" {
		q.Kind = "all"
	}
	if q.Status == "" {
		q.Status = "all"
	}
	q.Search = strings.TrimSpace(q.Search)
	return q
}

type CreatePaymentGatewayAccountRequest struct {
	AccountNumber string `json:"account_number" validate:"required,min=1,max=60,no_ctrl"`
	AccountHolder string `json:"account_holder" validate:"required,min=1,max=150,no_ctrl"`
	IsPrimary     *bool  `json:"is_primary"`
	IsActive      *bool  `json:"is_active"`
}

type UpdatePaymentGatewayAccountRequest struct {
	AccountNumber string `json:"account_number" validate:"required,min=1,max=60,no_ctrl"`
	AccountHolder string `json:"account_holder" validate:"required,min=1,max=150,no_ctrl"`
	IsPrimary     *bool  `json:"is_primary"`
	IsActive      *bool  `json:"is_active"`
}
