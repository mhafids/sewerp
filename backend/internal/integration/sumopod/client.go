package sumopod

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/hikuga/sewerp/backend/internal/infrastructure/logging"
)

type CreatePaymentRequest struct {
	OrderID               string `json:"order_id"`
	Amount                int64  `json:"amount"`
	Currency              string `json:"currency"`
	ExpiresInHours        int    `json:"expires_in_hours,omitempty"`
	SuccessReturnURL      string `json:"success_return_url,omitempty"`
	CancelReturnURL       string `json:"cancel_return_url,omitempty"`
	PaymentMethodTypeCode string `json:"payment_method_type_code"`
}

type PaymentResponse struct {
	PaymentID      string `json:"payment_id"`
	OrderID        string `json:"order_id"`
	Amount         int64  `json:"amount"`
	Fee            int64  `json:"fee,omitempty"`
	NetAmount      int64  `json:"net_amount,omitempty"`
	PaymentLinkURL string `json:"payment_link_url"`
	Status         string `json:"status"`
	ExpiresAt      string `json:"expires_at"`
	// PaymentCode / PaymentCodeType carry the raw QRIS string / display hint
	// when Sumopod returns them (docs mention payment_code; the current
	// sandbox response omits it). Parsed optionally so the app is ready when
	// the gateway starts returning them.
	PaymentCode     string `json:"payment_code,omitempty"`
	PaymentCodeType string `json:"payment_code_type,omitempty"`
}

// UpstreamError describes a non-2xx response from the Sumopod API,
// including the error message returned by the gateway when available.
type UpstreamError struct {
	StatusCode int
	Message    string
}

func (e UpstreamError) Error() string {
	msg := strings.TrimSpace(e.Message)
	if msg == "" {
		return fmt.Sprintf("sumopod returned status %d", e.StatusCode)
	}
	if len(msg) > 300 {
		msg = msg[:300]
	}
	return fmt.Sprintf("sumopod returned status %d: %s", e.StatusCode, msg)
}

// newUpstreamError builds an UpstreamError from a non-2xx response body,
// extracting the human-readable reason when available. Sumopod uses several
// error envelopes: {"message": "..."} on some endpoints and
// {"error": "...", "code": "...", "details": "..."} on request-validation
// failures (e.g. HTTP 400 INVALID_REQUEST, HTTP 409 ALREADY_EXISTS).
func newUpstreamError(statusCode int, rawBody []byte) error {
	msg := ""
	var errBody struct {
		Message string `json:"message"`
		Error   string `json:"error"`
		Details string `json:"details"`
		Code    string `json:"code"`
	}
	if json.Unmarshal(rawBody, &errBody) == nil {
		for _, cand := range []string{errBody.Message, errBody.Error, errBody.Details, errBody.Code} {
			if trimmed := strings.TrimSpace(cand); trimmed != "" {
				msg = trimmed
				break
			}
		}
	}
	return &UpstreamError{StatusCode: statusCode, Message: msg}
}

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// logSumopodFailure / logSumopodStatus keep upstream gateway problems visible
// in the logs even though they are mapped to clean 502 responses. They never
// log the API key, headers, or body payloads.
func logSumopodFailure(ctx context.Context, method, endpoint string, err error) {
	logging.Warn(ctx).
		Err(err).
		Str("event", "sumopod_upstream_failure").
		Str("http.method", method).
		Str("http.route", endpoint).
		Msg("sumopod upstream request failed")
}

func logSumopodStatus(ctx context.Context, method, endpoint string, statusCode int) {
	logging.Warn(ctx).
		Int("http.status_code", statusCode).
		Str("event", "sumopod_upstream_error").
		Str("http.method", method).
		Str("http.route", endpoint).
		Msg("sumopod upstream returned non-2xx status")
}

// logSumopodRejection logs a non-2xx upstream response including the error
// body (truncated, no secrets in it) so gateway rejections such as
// INVALID_REQUEST or ALREADY_EXISTS are diagnosable from the logs alone.
func logSumopodRejection(ctx context.Context, method, endpoint string, statusCode int, rawBody []byte) {
	snippet := string(rawBody)
	if len(snippet) > 500 {
		snippet = snippet[:500]
	}
	logging.Warn(ctx).
		Int("http.status_code", statusCode).
		Str("event", "sumopod_upstream_rejected").
		Str("http.method", method).
		Str("http.route", endpoint).
		Str("body", snippet).
		Msg("sumopod upstream rejected the request")
}

func NewClient(baseURL, apiKey string, timeout time.Duration) (Client, error) {
	trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if trimmed != "" {
		u, err := url.Parse(trimmed)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return Client{}, fmt.Errorf("invalid sumopod base url: %q", baseURL)
		}
	}
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	return Client{
		baseURL: trimmed,
		apiKey:  strings.TrimSpace(apiKey),
		httpClient: &http.Client{
			Timeout: timeout,
			// otelhttp adds a client span per upstream call and propagates
			// the incoming trace context to the Sumopod gateway.
			Transport: otelhttp.NewTransport(http.DefaultTransport),
		},
	}, nil
}

func (c Client) CreatePayment(ctx context.Context, req CreatePaymentRequest, idempotencyKey string) (PaymentResponse, error) {
	if c.baseURL == "" {
		return PaymentResponse{}, errors.New("sumopod base URL is not configured")
	}
	bodyBytes, err := json.Marshal(req)
	if err != nil {
		return PaymentResponse{}, fmt.Errorf("marshal sumopod request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v1/payments", bytes.NewReader(bodyBytes))
	if err != nil {
		return PaymentResponse{}, fmt.Errorf("build sumopod request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	if c.apiKey != "" {
		httpReq.Header.Set("X-Api-Key", c.apiKey)
	}
	if strings.TrimSpace(idempotencyKey) != "" {
		httpReq.Header.Set("Idempotency-Key", strings.TrimSpace(idempotencyKey))
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		logSumopodFailure(ctx, http.MethodPost, "/api/v1/payments", err)
		return PaymentResponse{}, fmt.Errorf("sumopod request failed: %w", err)
	}
	defer resp.Body.Close()

	rawResp, err := io.ReadAll(io.LimitReader(resp.Body, 1*1024*1024))
	if err != nil {
		return PaymentResponse{}, fmt.Errorf("read sumopod response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		logSumopodRejection(ctx, http.MethodPost, "/api/v1/payments", resp.StatusCode, rawResp)
		return PaymentResponse{}, newUpstreamError(resp.StatusCode, rawResp)
	}

	var parsed PaymentResponse
	if err := json.Unmarshal(rawResp, &parsed); err != nil {
		return PaymentResponse{}, fmt.Errorf("decode sumopod response: %w", err)
	}
	return parsed, nil
}

var (
	qrPathRe     = regexp.MustCompile(`"d":"(M\s*0\s*0[^"]+)"`)
	qrViewBoxRe  = regexp.MustCompile(`"viewBox":"(\d+\s+\d+\s+\d+\s+\d+)"`)
	pageStatusRe = regexp.MustCompile(`\\"page_status\\":\\"([a-zA-Z_]+)\\"|"page_status":"([a-zA-Z_]+)"`)
)

// FetchQRSVGFromPaymentLink fetches Sumopod's hosted checkout page and extracts
// the server-rendered QR code module path into a clean, self-contained SVG.
// Returns "" on any error so callers can fall back to payment_link_url.
func FetchQRSVGFromPaymentLink(ctx context.Context, paymentLinkURL string) string {
	trimmed := strings.TrimSpace(paymentLinkURL)
	if trimmed == "" || (!strings.HasPrefix(trimmed, "https://") && !strings.HasPrefix(trimmed, "http://")) {
		return ""
	}
	reqCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, trimmed, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	client := &http.Client{Timeout: 6 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ""
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		return ""
	}
	htmlStr := string(body)

	// Sumopod's Next.js RSC payload embeds the QR <svg id="qrcode"> with a
	// black module path ("M 0 0 l 1 0 ..."). Extract only safe numeric/path
	// attributes to build a clean SVG without any untrusted HTML/scripts.
	pathMatches := qrPathRe.FindAllStringSubmatch(htmlStr, -1)
	if len(pathMatches) == 0 {
		return ""
	}
	blackPath := ""
	for _, m := range pathMatches {
		if len(m) > 1 && strings.Contains(m[1], " l 1 0 ") {
			blackPath = m[1]
			break
		}
	}
	if blackPath == "" {
		return ""
	}

	viewBox := "0 0 33 33"
	if vb := qrViewBoxRe.FindStringSubmatch(htmlStr); len(vb) > 1 {
		viewBox = vb[1]
	}

	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s" width="220" height="220" shape-rendering="crispEdges"><rect width="100%%" height="100%%" fill="#ffffff"/><path d="%s" fill="#131b14"/></svg>`, viewBox, blackPath)
}

// FetchStatusFromPaymentLink fetches Sumopod's hosted checkout page and reads
// the embedded page_status ("pending", "paid", "completed", "expired", etc.).
// Returns "" if unavailable.
func FetchStatusFromPaymentLink(ctx context.Context, paymentLinkURL string) string {
	trimmed := strings.TrimSpace(paymentLinkURL)
	if trimmed == "" || (!strings.HasPrefix(trimmed, "https://") && !strings.HasPrefix(trimmed, "http://")) {
		return ""
	}
	reqCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, trimmed, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	client := &http.Client{Timeout: 6 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ""
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		return ""
	}
	m := pageStatusRe.FindStringSubmatch(string(body))
	if len(m) == 0 {
		return ""
	}
	raw := m[1]
	if raw == "" && len(m) > 2 {
		raw = m[2]
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "paid", "completed", "settled", "success":
		return "paid"
	case "expired":
		return "expired"
	case "cancelled", "canceled", "failed":
		return "cancelled"
	case "pending":
		return "pending"
	default:
		return ""
	}
}

func (c Client) GetPaymentStatus(ctx context.Context, paymentID string) (PaymentResponse, error) {
	if c.baseURL == "" {
		return PaymentResponse{}, errors.New("sumopod base URL is not configured")
	}
	endpoint := c.baseURL + "/api/v1/payments/" + url.PathEscape(paymentID)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return PaymentResponse{}, fmt.Errorf("build sumopod status request: %w", err)
	}
	httpReq.Header.Set("Accept", "application/json")
	if c.apiKey != "" {
		httpReq.Header.Set("X-Api-Key", c.apiKey)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		logSumopodFailure(ctx, http.MethodGet, "/api/v1/payments/:id", err)
		return PaymentResponse{}, fmt.Errorf("sumopod status request failed: %w", err)
	}
	defer resp.Body.Close()

	rawResp, err := io.ReadAll(io.LimitReader(resp.Body, 1*1024*1024))
	if err != nil {
		return PaymentResponse{}, fmt.Errorf("read sumopod status response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		logSumopodRejection(ctx, http.MethodGet, "/api/v1/payments/:id", resp.StatusCode, rawResp)
		return PaymentResponse{}, newUpstreamError(resp.StatusCode, rawResp)
	}

	var parsed PaymentResponse
	if err := json.Unmarshal(rawResp, &parsed); err != nil {
		return PaymentResponse{}, fmt.Errorf("decode sumopod status response: %w", err)
	}
	return parsed, nil
}

// CalculateQRISFee computes Sumopod QRIS gateway fee and net amount in Rupiah.
// QRIS: 0.7% + Rp 300 (settle 2 days); QRIS_INSTANT: 1.5% + Rp 300 (settle 0 days).
func CalculateQRISFee(amount int64, methodCode string) (fee int64, netAmount int64) {
	if amount <= 0 {
		return 0, 0
	}
	var percent float64
	const flat int64 = 300
	switch strings.ToUpper(strings.TrimSpace(methodCode)) {
	case "QRIS_INSTANT":
		percent = 1.5
	default:
		percent = 0.7
	}
	fee = int64(math.Round(float64(amount)*percent/100.0)) + flat
	netAmount = amount - fee
	if netAmount < 0 {
		netAmount = 0
	}
	return fee, netAmount
}

// VerifyWebhookSignature validates HMAC-SHA256 signature over rawBody using constant-time comparison.
func VerifyWebhookSignature(secret string, rawBody []byte, signatureHeader string) bool {
	if strings.TrimSpace(secret) == "" || strings.TrimSpace(signatureHeader) == "" {
		return false
	}
	sigHex := strings.TrimSpace(signatureHeader)
	if strings.HasPrefix(strings.ToLower(sigHex), "sha256=") {
		sigHex = sigHex[7:]
	}
	actualSig, err := hex.DecodeString(sigHex)
	if err != nil || len(actualSig) == 0 {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(rawBody)
	expectedSig := mac.Sum(nil)
	return hmac.Equal(expectedSig, actualSig)
}
