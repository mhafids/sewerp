package belibayar

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testClient(t *testing.T, baseURL, apiKey, secret, webhook string) Client {
	t.Helper()
	c, err := NewClient(baseURL, apiKey, secret, webhook, 5*time.Second)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	c.httpClient = &http.Client{Timeout: 5 * time.Second}
	return c
}

func expectedSign(secret, canonical string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(canonical))
	return hex.EncodeToString(mac.Sum(nil))
}

func TestNewClientEnvironmentGuards(t *testing.T) {
	c, err := NewClient("", "", "", "", 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.Configured() {
		t.Fatal("empty credentials must not be configured")
	}
	if c.Environment() != "unconfigured" {
		t.Fatalf("environment = %q", c.Environment())
	}
	if _, err := c.Balance(context.Background()); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("Balance error = %v, want ErrNotConfigured", err)
	}
	if c.Sandbox() || c.Live() {
		t.Fatal("empty key must not be sandbox or live")
	}

	// Unknown key prefix stays unconfigured even with a secret.
	c2 := testClient(t, "", "byr_other_x", "secret", "")
	if c2.Configured() {
		t.Fatal("unknown key prefix must not be configured")
	}
	// Key without secret stays unconfigured.
	c3 := testClient(t, "", "byr_test_x", "", "")
	if c3.Configured() {
		t.Fatal("missing secret must not be configured")
	}

	if _, err := NewClient("ftp://example.com", "k", "s", "", 0); err == nil {
		t.Fatal("expected invalid base url error")
	}
}

func TestSandboxAndLiveDetection(t *testing.T) {
	sb := testClient(t, "", "byr_test_abc", "secret", "whsec")
	if !sb.Sandbox() || sb.Live() || !sb.Configured() || sb.Environment() != "sandbox" {
		t.Fatalf("sandbox detection failed: %+v", sb)
	}
	lv := testClient(t, "", "byr_live_abc", "secret", "")
	if !lv.Live() || lv.Sandbox() || !lv.Configured() || lv.Environment() != "live" {
		t.Fatalf("live detection failed: %+v", lv)
	}
	if sb.WebhookConfigured() != true || lv.WebhookConfigured() != false {
		t.Fatal("webhook configured detection failed")
	}
}

func TestVerifyWebhookSignature(t *testing.T) {
	secret := "whsec_test_123"
	body := []byte(`{"reference":"P1","status":"paid"}`)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	sig := hex.EncodeToString(mac.Sum(nil))

	if !VerifyWebhookSignature(secret, body, sig) {
		t.Fatal("valid signature rejected")
	}
	if !VerifyWebhookSignature(secret, body, strings.ToUpper(sig)) {
		t.Fatal("uppercase hex signature should be accepted")
	}
	if VerifyWebhookSignature(secret, body, sig[:len(sig)-2]) {
		t.Fatal("truncated signature accepted")
	}
	if VerifyWebhookSignature(secret, []byte(`{"reference":"P1","status":"expired"}`), sig) {
		t.Fatal("tampered body accepted")
	}
	if VerifyWebhookSignature("wrong", body, sig) {
		t.Fatal("wrong secret accepted")
	}
	if VerifyWebhookSignature("", body, sig) || VerifyWebhookSignature(secret, body, "") {
		t.Fatal("empty secret/signature accepted")
	}
}

func TestSigningGETUsesFullPathIncludingSandboxPrefix(t *testing.T) {
	const apiKey = "byr_test_key"
	const secret = "secret-key"
	var gotPath, gotAPIKey, gotSig string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAPIKey = r.Header.Get("X-Api-Key")
		gotSig = r.Header.Get("X-Signature")
		_, _ = w.Write([]byte(`{"success":true,"messages":"ok","data":{"available":1000,"pending":0,"hold":0,"currency":"IDR"}}`))
	}))
	defer srv.Close()

	c := testClient(t, srv.URL, apiKey, secret, "")
	bal, err := c.Balance(context.Background())
	if err != nil {
		t.Fatalf("Balance: %v", err)
	}
	if bal.Available != 1000 || bal.Currency != "IDR" {
		t.Fatalf("unexpected balance: %+v", bal)
	}
	if gotPath != "/direct/v1/sandbox/balance" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotAPIKey != apiKey {
		t.Fatalf("api key = %q", gotAPIKey)
	}
	if want := expectedSign(secret, "/direct/v1/sandbox/balance"); gotSig != want {
		t.Fatalf("signature = %q, want %q", gotSig, want)
	}
}

func TestSigningLivePrefixAndPOSTRawBody(t *testing.T) {
	const apiKey = "byr_live_key"
	const secret = "secret-key"
	var gotPath, gotSig, gotBody, gotContentType string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotSig = r.Header.Get("X-Signature")
		gotContentType = r.Header.Get("Content-Type")
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		_, _ = w.Write([]byte(`{"success":true,"messages":"ok","data":{"transaction_id":"tx1","reference":"R1","status":"pending","amount":50000}}`))
	}))
	defer srv.Close()

	c := testClient(t, srv.URL, apiKey, secret, "")
	tx, err := c.Charge(context.Background(), ChargeRequest{
		Reference: "R1", Amount: 50000, PayMethod: PayMethod{Method: "qris"},
	})
	if err != nil {
		t.Fatalf("Charge: %v", err)
	}
	if tx.TransactionID != "tx1" || tx.Status != "pending" {
		t.Fatalf("unexpected tx: %+v", tx)
	}
	if gotPath != "/direct/v1/payment/charge" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotContentType != "application/json" {
		t.Fatalf("content-type = %q", gotContentType)
	}
	if want := expectedSign(secret, gotBody); gotSig != want {
		t.Fatalf("POST signature must sign raw body: got %q want %q (body %s)", gotSig, want, gotBody)
	}
}

func TestLegacyStatusSigningUsesTimestampCanonical(t *testing.T) {
	const secret = "secret-key"
	var gotPath, gotSig, gotTS string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		gotSig = r.Header.Get("X-Signature")
		gotTS = r.Header.Get("X-Timestamp")
		_, _ = w.Write([]byte(`{"success":true,"messages":"ok","data":{"reference":"R 1","status":"paid"}}`))
	}))
	defer srv.Close()

	c := testClient(t, srv.URL, "byr_live_key", secret, "")
	fixed := time.Unix(1700000000, 0)
	c.now = func() time.Time { return fixed }
	tx, err := c.PaymentStatus(context.Background(), "R 1")
	if err != nil {
		t.Fatalf("PaymentStatus: %v", err)
	}
	if tx.Status != "paid" {
		t.Fatalf("status = %q", tx.Status)
	}
	if gotPath != "/direct/v1/payment/status/R%201" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotTS != "1700000000" {
		t.Fatalf("timestamp = %q", gotTS)
	}
	if want := expectedSign(secret, ":1700000000"); gotSig != want {
		t.Fatalf("signature = %q, want %q", gotSig, want)
	}
}

func TestErrorEnvelopeAndHelpers(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"success":false,"messages":"reference sudah dipakai","data":{"code":"DUPLICATE_REFERENCE"}}`))
	}))
	defer srv.Close()

	c := testClient(t, srv.URL, "byr_test_key", "secret", "")
	_, err := c.Charge(context.Background(), ChargeRequest{Reference: "R1", Amount: 1000})
	if err == nil {
		t.Fatal("expected error")
	}
	if !IsCode(err, "duplicate_reference") {
		t.Fatalf("IsCode failed for %v", err)
	}
	if ErrorCode(err) != "DUPLICATE_REFERENCE" {
		t.Fatalf("ErrorCode = %q", ErrorCode(err))
	}
	if HTTPStatus(err) != http.StatusUnprocessableEntity {
		t.Fatalf("HTTPStatus = %d", HTTPStatus(err))
	}
	if !strings.Contains(err.Error(), "reference sudah dipakai") {
		t.Fatalf("message missing: %v", err)
	}
}

func TestSandboxAndLiveOnlyGuards(t *testing.T) {
	live := testClient(t, "http://127.0.0.1:1", "byr_live_key", "secret", "")
	if err := live.SimulatePayment(context.Background(), "R1", "success"); !errors.Is(err, ErrSandboxOnly) {
		t.Fatalf("SimulatePayment live err = %v", err)
	}
	if _, err := live.SimulateStaticQR(context.Background(), "QR1", 10000); !errors.Is(err, ErrSandboxOnly) {
		t.Fatalf("SimulateStaticQR live err = %v", err)
	}

	sb := testClient(t, "http://127.0.0.1:1", "byr_test_key", "secret", "")
	if _, err := sb.WithdrawInquiry(context.Background(), WithdrawInquiryRequest{}); !errors.Is(err, ErrLiveOnly) {
		t.Fatalf("WithdrawInquiry sandbox err = %v", err)
	}
	if _, err := sb.Withdraw(context.Background(), WithdrawRequest{}); !errors.Is(err, ErrLiveOnly) {
		t.Fatalf("Withdraw sandbox err = %v", err)
	}
	if _, err := sb.WithdrawStatus(context.Background(), "WD1"); !errors.Is(err, ErrLiveOnly) {
		t.Fatalf("WithdrawStatus sandbox err = %v", err)
	}
}

func TestChannelsAndBanksDecode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/direct/v1/sandbox/channels":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true, "messages": "ok",
				"data": map[string]any{"channels": []map[string]any{{"code": "BCA", "name": "Bank BCA", "method": "va"}}},
			})
		case "/direct/v1/sandbox/withdraw/banks":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true, "messages": "ok",
				"data": map[string]any{
					"banks":    []map[string]any{{"code": "BCA", "name": "Bank BCA"}},
					"ewallets": []map[string]any{{"code": "DANA", "name": "DANA"}},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := testClient(t, srv.URL, "byr_test_key", "secret", "")
	channels, err := c.Channels(context.Background())
	if err != nil || len(channels) != 1 || channels[0].Code != "BCA" {
		t.Fatalf("channels = %+v, err = %v", channels, err)
	}
	banks, err := c.Banks(context.Background())
	if err != nil || len(banks.Banks) != 1 || len(banks.Ewallets) != 1 {
		t.Fatalf("banks = %+v, err = %v", banks, err)
	}
}
