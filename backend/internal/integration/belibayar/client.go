// Package belibayar implements the Belibayar Direct API client (HMAC-SHA256).
package belibayar

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/hikuga/sewerp/backend/internal/infrastructure/logging"
)

const (
	DefaultBaseURL = "https://api.belibayar.id"
	livePrefix     = "/direct/v1"
	sandboxPrefix  = "/direct/v1/sandbox"
)

var (
	ErrNotConfigured = errors.New("belibayar tidak terkonfigurasi")
	ErrSandboxOnly   = errors.New("endpoint hanya tersedia di sandbox")
	ErrLiveOnly      = errors.New("endpoint hanya tersedia di live")
)

// Error is a structured Belibayar API error.
type Error struct {
	StatusCode int
	Code       string
	Message    string
	Data       json.RawMessage
}

func (e *Error) Error() string {
	msg := strings.TrimSpace(e.Message)
	if msg == "" {
		msg = "permintaan ditolak Belibayar"
	}
	if e.Code != "" {
		return fmt.Sprintf("belibayar %s (HTTP %d): %s", e.Code, e.StatusCode, msg)
	}
	return fmt.Sprintf("belibayar HTTP %d: %s", e.StatusCode, msg)
}

// IsCode reports whether err is a Belibayar API error with the given code.
func IsCode(err error, code string) bool {
	var be *Error
	if errors.As(err, &be) {
		return strings.EqualFold(be.Code, code)
	}
	return false
}

// ErrorCode extracts the Belibayar code from err, if any.
func ErrorCode(err error) string {
	var be *Error
	if errors.As(err, &be) {
		return be.Code
	}
	return ""
}

// HTTPStatus returns the upstream HTTP status code, or 0.
func HTTPStatus(err error) int {
	var be *Error
	if errors.As(err, &be) {
		return be.StatusCode
	}
	return 0
}

type Client struct {
	baseURL       string
	apiKey        string
	secretKey     string
	webhookSecret string
	timeout       time.Duration
	httpClient    *http.Client
	now           func() time.Time
}

// NewClient builds a Belibayar Direct API client. It never panics or fails on
// missing credentials: calls return ErrNotConfigured until env is filled in.
func NewClient(baseURL, apiKey, secretKey, webhookSecret string, timeout time.Duration) (Client, error) {
	trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if trimmed == "" {
		trimmed = DefaultBaseURL
	}
	u, err := url.Parse(trimmed)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return Client{}, fmt.Errorf("invalid belibayar base url: %q", baseURL)
	}
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	c := Client{
		baseURL:       trimmed,
		apiKey:        strings.TrimSpace(apiKey),
		secretKey:     strings.TrimSpace(secretKey),
		webhookSecret: strings.TrimSpace(webhookSecret),
		timeout:       timeout,
		now:           time.Now,
	}
	c.httpClient = &http.Client{
		Timeout:   timeout,
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}
	return c, nil
}

// Sandbox reports whether the configured API key is a sandbox key.
func (c Client) Sandbox() bool {
	return strings.HasPrefix(c.apiKey, "byr_test_")
}

// Live reports whether the configured API key is a live key.
func (c Client) Live() bool {
	return strings.HasPrefix(c.apiKey, "byr_live_")
}

// Configured reports whether API key and secret are present and the key prefix
// is recognized (byr_live_ or byr_test_).
func (c Client) Configured() bool {
	return (c.Sandbox() || c.Live()) && c.secretKey != ""
}

// WebhookConfigured reports whether webhook verification can be performed.
func (c Client) WebhookConfigured() bool {
	return c.webhookSecret != ""
}

// Environment returns "sandbox", "live" or "unconfigured".
func (c Client) Environment() string {
	switch {
	case !c.Configured():
		return "unconfigured"
	case c.Sandbox():
		return "sandbox"
	default:
		return "live"
	}
}

// VerifyWebhookSignature checks the X-Belibayar-Signature header.
func (c Client) VerifyWebhookSignature(rawBody []byte, signatureHeader string) bool {
	return VerifyWebhookSignature(c.webhookSecret, rawBody, signatureHeader)
}

// VerifyWebhookSignature validates hex(HMAC-SHA256(rawBody, secret)).
func VerifyWebhookSignature(secret string, rawBody []byte, signatureHeader string) bool {
	secret = strings.TrimSpace(secret)
	sig := strings.TrimSpace(signatureHeader)
	if secret == "" || sig == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(rawBody)
	expected := hex.EncodeToString(mac.Sum(nil))
	if len(expected) != len(sig) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(strings.ToLower(sig))) == 1
}

func sign(secret, canonical string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(canonical))
	return hex.EncodeToString(mac.Sum(nil))
}

func (c Client) prefix() string {
	if c.Sandbox() {
		return sandboxPrefix
	}
	return livePrefix
}

type envelope struct {
	Success  bool            `json:"success"`
	Messages json.RawMessage `json:"messages"`
	Data     json.RawMessage `json:"data"`
}

func (c Client) do(ctx context.Context, method, relPath string, body []byte, legacyStatus bool) (json.RawMessage, error) {
	if !c.Configured() {
		return nil, ErrNotConfigured
	}
	fullPath := c.prefix() + relPath
	canonical := fullPath
	headers := map[string]string{
		"X-Api-Key": c.apiKey,
		"Accept":    "application/json",
	}
	if method == http.MethodPost {
		if body == nil {
			body = []byte("{}")
		}
		canonical = string(body)
		headers["Content-Type"] = "application/json"
	}
	if legacyStatus {
		ts := fmt.Sprintf("%d", c.now().Unix())
		canonical = ":" + ts
		headers["X-Timestamp"] = ts
	}
	headers["X-Signature"] = sign(c.secretKey, canonical)

	var reader io.Reader
	if method == http.MethodPost {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+fullPath, reader)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		logging.Warn(ctx).Err(err).
			Str("event", "belibayar_upstream_failure").
			Str("http.method", method).
			Str("http.route", relPath).
			Msg("belibayar request failed")
		return nil, fmt.Errorf("belibayar request failed: %w", err)
	}
	defer resp.Body.Close()
	raw, readErr := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if readErr != nil {
		return nil, fmt.Errorf("read belibayar response: %w", readErr)
	}

	var env envelope
	_ = json.Unmarshal(raw, &env)

	msg := ""
	if len(env.Messages) > 0 {
		if err := json.Unmarshal(env.Messages, &msg); err != nil {
			msg = strings.Trim(string(env.Messages), `"`)
		}
	}

	non2xx := resp.StatusCode < 200 || resp.StatusCode >= 300
	if non2xx || (!env.Success && len(env.Data) > 0) {
		code := ""
		if len(env.Data) > 0 {
			var d struct {
				Code string `json:"code"`
			}
			_ = json.Unmarshal(env.Data, &d)
			code = d.Code
		}
		if non2xx && code == "" {
			code = fmt.Sprintf("HTTP_%d", resp.StatusCode)
		}
		if !non2xx && code == "" {
			code = "UPSTREAM_ERROR"
		}
		berr := &Error{StatusCode: resp.StatusCode, Code: code, Message: msg, Data: env.Data}
		if berr.Message == "" {
			berr.Message = strings.TrimSpace(string(raw))
			if len(berr.Message) > 300 {
				berr.Message = berr.Message[:300]
			}
		}
		logging.Warn(ctx).
			Int("http.status_code", resp.StatusCode).
			Str("event", "belibayar_upstream_rejected").
			Str("http.method", method).
			Str("http.route", relPath).
			Str("code", code).
			Msg("belibayar rejected request")
		return nil, berr
	}
	if len(env.Data) == 0 || string(env.Data) == "null" {
		return json.RawMessage("{}"), nil
	}
	return env.Data, nil
}

func (c Client) get(ctx context.Context, relPath string, out any) error {
	data, err := c.do(ctx, http.MethodGet, relPath, nil, false)
	if err != nil {
		return err
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("decode belibayar response: %w", err)
	}
	return nil
}

func (c Client) post(ctx context.Context, relPath string, payload any, out any, legacyStatus bool) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	data, err := c.do(ctx, http.MethodPost, relPath, body, legacyStatus)
	if err != nil {
		return err
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("decode belibayar response: %w", err)
	}
	return nil
}

// ---- Types -----------------------------------------------------------------

type Channel struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	Method  string `json:"method"`
	LogoURL string `json:"logo_url"`
}

type ChannelsResponse struct {
	Channels []Channel `json:"channels"`
}

type Balance struct {
	Available int64  `json:"available"`
	Pending   int64  `json:"pending"`
	Hold      int64  `json:"hold"`
	Currency  string `json:"currency"`
}

type PayMethod struct {
	Method  string `json:"method"`
	Channel string `json:"channel,omitempty"`
}

type ChargeRequest struct {
	Reference     string    `json:"reference"`
	Amount        int64     `json:"amount"`
	PayMethod     PayMethod `json:"pay_method"`
	CustomerName  string    `json:"customer_name"`
	CustomerEmail string    `json:"customer_email"`
	CustomerPhone string    `json:"customer_phone,omitempty"`
	ExpiredTime   int64     `json:"expired_time,omitempty"`
	CallbackURL   string    `json:"callback_url,omitempty"`
	RedirectURL   string    `json:"redirect_url,omitempty"`
	StaticQR      *bool     `json:"static_qr,omitempty"`
}

type StaticQRRef struct {
	Reference         string  `json:"reference"`
	MerchantReference *string `json:"merchant_reference"`
	Label             *string `json:"label"`
}

// Transaction is the common payment transaction object returned by charge,
// status and cancel endpoints.
type Transaction struct {
	Reference        string       `json:"reference"`
	TransactionID    string       `json:"transaction_id"`
	OrderID          string       `json:"order_id"`
	PaymentMethod    string       `json:"payment_method"`
	PaymentChannel   string       `json:"payment_channel"`
	Amount           int64        `json:"amount"`
	Currency         string       `json:"currency"`
	CustomerName     string       `json:"customer_name"`
	CustomerEmail    string       `json:"customer_email"`
	CustomerPhone    string       `json:"customer_phone"`
	Status           string       `json:"status"`
	BaseAmount       int64        `json:"base_amount"`
	MerchantFee      int64        `json:"merchant_fee"`
	NetCredit        int64        `json:"net_credit"`
	FeeBearer        string       `json:"fee_bearer"`
	ExpiredAt        unixSeconds  `json:"expired_at"`
	PaidAt           int64        `json:"paid_at"`
	VANumber         string       `json:"va_number"`
	PaymentURL       string       `json:"payment_url"`
	QRContent        string       `json:"qr_content"`
	QRURL            string       `json:"qr_url"`
	QRCode           string       `json:"qr_code"`
	PaymentRequestID string       `json:"payment_request_id"`
	StaticQR         *StaticQRRef `json:"static_qr,omitempty"`
	Message          string       `json:"-"`
}

// unixSeconds decodes unix timestamps that the API emits either as a JSON
// number or as an RFC3339 string (cancel responses use the string form).
type unixSeconds int64

func (u *unixSeconds) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "" || s == "null" {
		*u = 0
		return nil
	}
	if s[0] == '"' {
		var v string
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		v = strings.TrimSpace(v)
		if v == "" {
			*u = 0
			return nil
		}
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			*u = unixSeconds(t.Unix())
			return nil
		}
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return fmt.Errorf("belibayar: invalid timestamp %q", v)
		}
		*u = unixSeconds(n)
		return nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return err
	}
	*u = unixSeconds(n)
	return nil
}

// DisplayQRURL returns the best available QR image source: qr_url when the
// provider supplies one, otherwise qr_code (which may be a data URI).
func (t Transaction) DisplayQRURL() string {
	if t.QRURL != "" {
		return t.QRURL
	}
	return t.QRCode
}

type CancelResponse struct {
	Transaction Transaction `json:"transaction"`
}

type PaymentLinkRequest struct {
	Reference       string   `json:"reference"`
	Amount          int64    `json:"amount,omitempty"`
	Items           []any    `json:"items,omitempty"`
	ExpiryMinutes   int      `json:"expiry_minutes"`
	ChannelsAllowed []string `json:"channels_allowed,omitempty"`
	Description     string   `json:"description,omitempty"`
	CustomerInputBy string   `json:"customer_input_by,omitempty"`
	CustomerName    string   `json:"customer_name,omitempty"`
	CustomerEmail   string   `json:"customer_email,omitempty"`
	CustomerPhone   string   `json:"customer_phone,omitempty"`
	SuccessURL      string   `json:"success_url,omitempty"`
	FailureURL      string   `json:"failure_url,omitempty"`
}

type PaymentLink struct {
	Code            string   `json:"code"`
	PaymentLinkURL  string   `json:"payment_link_url"`
	Reference       string   `json:"reference"`
	Amount          int64    `json:"amount"`
	Currency        string   `json:"currency"`
	ChannelsAllowed []string `json:"channels_allowed"`
	Status          string   `json:"status"`
	ExpiresAt       int64    `json:"expires_at"`
}

type PaymentLinkStatusRequest struct {
	ReferenceID string `json:"reference_id,omitempty"`
	LinkID      string `json:"link_id,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

type PaymentLinkTransaction struct {
	TransactionID  string `json:"transaction_id"`
	PaymentMethod  string `json:"payment_method"`
	PaymentChannel string `json:"payment_channel"`
	Amount         int64  `json:"amount"`
	Status         string `json:"status"`
	PaidAt         int64  `json:"paid_at"`
}

type PaymentLinkStatus struct {
	LinkID         string                  `json:"link_id"`
	ReferenceID    string                  `json:"reference_id"`
	PaymentLinkURL string                  `json:"payment_link_url"`
	Amount         int64                   `json:"amount"`
	Status         string                  `json:"status"`
	ExpiresAt      int64                   `json:"expires_at"`
	Transaction    *PaymentLinkTransaction `json:"transaction"`
}

type StaticQR struct {
	Reference         string  `json:"reference"`
	MerchantReference *string `json:"merchant_reference"`
	Label             string  `json:"label"`
	QRContent         string  `json:"qr_content"`
	Status            string  `json:"status"`
	CreatedAt         int64   `json:"created_at"`
	DeactivatedAt     *int64  `json:"deactivated_at"`
}

type StaticQRPayment struct {
	TransactionID string `json:"transaction_id"`
	Amount        int64  `json:"amount"`
	Fee           *int64 `json:"fee"`
	NetAmount     *int64 `json:"net_amount"`
	PaidAt        *int64 `json:"paid_at"`
	Status        string `json:"status"`
}

type StaticQRDetail struct {
	StaticQR
	Payments []StaticQRPayment `json:"payments"`
}

type StaticQRSimulation struct {
	TransactionID string `json:"transaction_id"`
	Amount        int64  `json:"amount"`
	Fee           int64  `json:"fee"`
	NetAmount     int64  `json:"net_amount"`
}

type BankEntry struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type Banks struct {
	Banks    []BankEntry `json:"banks"`
	Ewallets []BankEntry `json:"ewallets"`
}

type WithdrawInquiryRequest struct {
	DestinationType string `json:"destination_type,omitempty"`
	BankCode        string `json:"bank_code"`
	AccountNo       string `json:"account_no"`
	Amount          int64  `json:"amount"`
}

type WithdrawInquiry struct {
	InquiryID       int64  `json:"inquiry_id"`
	DestinationType string `json:"destination_type"`
	BankCode        string `json:"bank_code"`
	AccountNo       string `json:"account_no"`
	AccountName     string `json:"account_name"`
	Amount          int64  `json:"amount"`
	ExpiresAt       int64  `json:"expires_at"`
}

type WithdrawRequest struct {
	Reference   string `json:"reference"`
	Amount      int64  `json:"amount"`
	InquiryID   int64  `json:"inquiry_id,omitempty"`
	AccountName string `json:"account_name,omitempty"`
	Type        string `json:"type,omitempty"`
	Gratis      *bool  `json:"gratis,omitempty"`
	Remark      string `json:"remark,omitempty"`
}

type Withdraw struct {
	Reference         string `json:"reference"`
	InternalReference string `json:"internal_reference"`
	Amount            int64  `json:"amount"`
	Fee               int64  `json:"fee"`
	NetReceived       int64  `json:"net_received"`
	Type              string `json:"type"`
	BankCode          string `json:"bank_code"`
	BankAccount       string `json:"bank_account"`
	AccountHolder     string `json:"account_holder"`
	Status            string `json:"status"`
	EstimatedAt       int64  `json:"estimated_at"`
	RequestedAt       int64  `json:"requested_at"`
	Gratis            bool   `json:"gratis"`
	AlasanTidakGratis string `json:"alasan_tidak_gratis"`
	Remark            string `json:"remark"`
	FailureReason     string `json:"failure_reason"`
}

// ---- Direct API methods ----------------------------------------------------

func (c Client) Channels(ctx context.Context) ([]Channel, error) {
	var out ChannelsResponse
	if err := c.get(ctx, "/channels", &out); err != nil {
		return nil, err
	}
	return out.Channels, nil
}

func (c Client) Balance(ctx context.Context) (Balance, error) {
	var out Balance
	err := c.get(ctx, "/balance", &out)
	return out, err
}

func (c Client) Charge(ctx context.Context, req ChargeRequest) (Transaction, error) {
	var out Transaction
	err := c.post(ctx, "/payment/charge", req, &out, false)
	return out, err
}

func (c Client) PaymentStatus(ctx context.Context, reference string) (Transaction, error) {
	if strings.TrimSpace(reference) == "" {
		return Transaction{}, fmt.Errorf("reference wajib diisi")
	}
	data, err := c.do(ctx, http.MethodGet, "/payment/status/"+url.PathEscape(reference), nil, true)
	if err != nil {
		return Transaction{}, err
	}
	var out Transaction
	if err := json.Unmarshal(data, &out); err != nil {
		return Transaction{}, fmt.Errorf("decode belibayar status: %w", err)
	}
	return out, nil
}

func (c Client) CancelPayment(ctx context.Context, reference, reason string) (Transaction, error) {
	var out CancelResponse
	err := c.post(ctx, "/payment/cancel", map[string]any{
		"reference": reference,
		"reason":    reason,
	}, &out, false)
	if err == nil && out.Transaction.TransactionID == "" {
		out.Transaction.TransactionID = out.Transaction.PaymentRequestID
	}
	return out.Transaction, err
}

// SimulatePayment triggers a sandbox status change. The API's "reference"
// field expects the transaction_id returned by Charge, not the merchant
// reference (merchant references answer 404 NOT_FOUND).
func (c Client) SimulatePayment(ctx context.Context, transactionID, action string) error {
	if !c.Sandbox() {
		return ErrSandboxOnly
	}
	if strings.TrimSpace(transactionID) == "" {
		return fmt.Errorf("transaction_id wajib diisi")
	}
	return c.post(ctx, "/payment/simulate", map[string]any{
		"reference": transactionID,
		"action":    action,
	}, nil, false)
}

func (c Client) CreatePaymentLink(ctx context.Context, req PaymentLinkRequest) (PaymentLink, error) {
	var out PaymentLink
	err := c.post(ctx, "/payment-link", req, &out, false)
	return out, err
}

func (c Client) PaymentLinkStatus(ctx context.Context, req PaymentLinkStatusRequest) (PaymentLinkStatus, error) {
	var out PaymentLinkStatus
	err := c.post(ctx, "/payment-link/status", req, &out, false)
	return out, err
}

func (c Client) CancelPaymentLink(ctx context.Context, req PaymentLinkStatusRequest) (PaymentLinkStatus, error) {
	var out PaymentLinkStatus
	err := c.post(ctx, "/payment-link/cancel", req, &out, false)
	return out, err
}

func (c Client) CreateStaticQR(ctx context.Context, label, reference string) (StaticQR, error) {
	payload := map[string]any{"label": label}
	if strings.TrimSpace(reference) != "" {
		payload["reference"] = strings.TrimSpace(reference)
	}
	var out StaticQR
	err := c.post(ctx, "/qris/static", payload, &out, false)
	return out, err
}

func (c Client) StaticQRDetail(ctx context.Context, reference string) (StaticQRDetail, error) {
	var out StaticQRDetail
	err := c.get(ctx, "/qris/static/"+url.PathEscape(reference), &out)
	return out, err
}

func (c Client) DeactivateStaticQR(ctx context.Context, reference string) (StaticQR, error) {
	var out StaticQR
	err := c.post(ctx, "/qris/static/"+url.PathEscape(reference)+"/deactivate", map[string]any{}, &out, false)
	return out, err
}

func (c Client) SimulateStaticQR(ctx context.Context, reference string, amount int64) (StaticQRSimulation, error) {
	if !c.Sandbox() {
		return StaticQRSimulation{}, ErrSandboxOnly
	}
	var out StaticQRSimulation
	err := c.post(ctx, "/qris/static/"+url.PathEscape(reference)+"/simulate", map[string]any{"amount": amount}, &out, false)
	return out, err
}

func (c Client) Banks(ctx context.Context) (Banks, error) {
	var out Banks
	err := c.get(ctx, "/withdraw/banks", &out)
	return out, err
}

func (c Client) WithdrawInquiry(ctx context.Context, req WithdrawInquiryRequest) (WithdrawInquiry, error) {
	if !c.Live() {
		return WithdrawInquiry{}, ErrLiveOnly
	}
	var out WithdrawInquiry
	err := c.post(ctx, "/withdraw/inquiry", req, &out, false)
	return out, err
}

func (c Client) Withdraw(ctx context.Context, req WithdrawRequest) (Withdraw, error) {
	if !c.Live() {
		return Withdraw{}, ErrLiveOnly
	}
	var out Withdraw
	err := c.post(ctx, "/withdraw", req, &out, false)
	return out, err
}

func (c Client) WithdrawStatus(ctx context.Context, reference string) (Withdraw, error) {
	if !c.Live() {
		return Withdraw{}, ErrLiveOnly
	}
	var out Withdraw
	err := c.get(ctx, "/withdraw/"+url.PathEscape(reference), &out)
	return out, err
}
