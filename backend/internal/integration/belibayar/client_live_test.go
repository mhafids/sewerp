package belibayar

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestLiveBelibayarSandboxAllAPIs exercises every Direct API endpoint against
// the real Belibayar API using credentials from the environment. It is opt-in
// so normal `go test ./...` never creates sandbox transactions:
//
//	BELIBAYAR_LIVE_TEST=1 go test -run TestLiveBelibayarSandboxAllAPIs -v ./internal/integration/belibayar
//
// With a byr_test_ key the client automatically targets /direct/v1/sandbox.
func TestLiveBelibayarSandboxAllAPIs(t *testing.T) {
	if os.Getenv("BELIBAYAR_LIVE_TEST") != "1" {
		t.Skip("set BELIBAYAR_LIVE_TEST=1 to run live sandbox API tests")
	}

	timeout := 20 * time.Second
	if raw := strings.TrimSpace(os.Getenv("BELIBAYAR_TIMEOUT_SECONDS")); raw != "" {
		if secs, err := strconv.Atoi(raw); err == nil && secs > 0 {
			timeout = time.Duration(secs) * time.Second
		}
	}
	c, err := NewClient(
		os.Getenv("BELIBAYAR_BASE_URL"),
		os.Getenv("BELIBAYAR_API_KEY"),
		os.Getenv("BELIBAYAR_SECRET_KEY"),
		os.Getenv("BELIBAYAR_WEBHOOK_SECRET"),
		timeout,
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if !c.Configured() {
		t.Fatalf("Belibayar not configured: environment=%s", c.Environment())
	}
	t.Logf("environment=%s base_url=%s webhook_configured=%v timeout=%s",
		c.Environment(), c.baseURL, c.WebhookConfigured(), timeout)

	ctx := context.Background()

	t.Run("Channels", func(t *testing.T) {
		channels, err := c.Channels(ctx)
		if err != nil {
			t.Fatalf("Channels: %v", err)
		}
		t.Logf("PASS Channels: %d channels", len(channels))
		codes := make([]string, 0, len(channels))
		for _, ch := range channels {
			codes = append(codes, ch.Code)
		}
		t.Logf("  codes: %s", strings.Join(codes, ", "))
		if len(channels) == 0 {
			t.Fatal("expected at least one channel")
		}
	})

	t.Run("Balance", func(t *testing.T) {
		bal, err := c.Balance(ctx)
		if err != nil {
			t.Fatalf("Balance: %v", err)
		}
		t.Logf("PASS Balance: available=%d pending=%d hold=%d currency=%s",
			bal.Available, bal.Pending, bal.Hold, bal.Currency)
	})

	t.Run("Banks", func(t *testing.T) {
		banks, err := c.Banks(ctx)
		if err != nil {
			t.Fatalf("Banks: %v", err)
		}
		t.Logf("PASS Banks: %d banks, %d ewallets", len(banks.Banks), len(banks.Ewallets))
		if len(banks.Banks) == 0 {
			t.Fatal("expected at least one bank")
		}
	})

	t.Run("UnknownStatusErrorShape", func(t *testing.T) {
		ref := uniqueRef("UNKNOWN")
		_, err := c.PaymentStatus(ctx, ref)
		if err == nil {
			t.Fatalf("expected error for unknown reference %s", ref)
		}
		t.Logf("PASS UnknownStatusErrorShape: status=%d code=%q err=%v",
			HTTPStatus(err), ErrorCode(err), err)
	})

	t.Run("QRISChargeStatusSimulatePaid", func(t *testing.T) {
		ref := uniqueRef("QRIS")
		tx, err := c.Charge(ctx, ChargeRequest{
			Reference:     ref,
			Amount:        50000,
			PayMethod:     PayMethod{Method: "qris"},
			CustomerName:  "SewERP Test",
			CustomerEmail: "test@sewerp.local",
			ExpiredTime:   time.Now().Add(time.Hour).Unix(),
		})
		if err != nil {
			t.Fatalf("Charge QRIS: %v", err)
		}
		qrImage := tx.DisplayQRURL()
		if len(qrImage) > 32 {
			qrImage = qrImage[:32] + "..."
		}
		t.Logf("PASS Charge QRIS: ref=%s tx=%s status=%s qr_content=%d qr_url=%q qr_code=%d",
			tx.Reference, tx.TransactionID, tx.Status, len(tx.QRContent), qrImage, len(tx.QRCode))
		if tx.DisplayQRURL() == "" && tx.QRContent == "" {
			t.Fatal("expected QR content or QR image URL from charge")
		}
		if tx.Status != "pending" {
			t.Fatalf("expected pending, got %q", tx.Status)
		}

		st, err := c.PaymentStatus(ctx, ref)
		if err != nil {
			t.Fatalf("PaymentStatus pending: %v", err)
		}
		t.Logf("PASS PaymentStatus pending: status=%s amount=%d fee=%d", st.Status, st.Amount, st.MerchantFee)
		if st.Status != "pending" {
			t.Fatalf("expected pending, got %q", st.Status)
		}

		if err := c.SimulatePayment(ctx, tx.TransactionID, "success"); err != nil {
			t.Fatalf("SimulatePayment success: %v", err)
		}
		paid := waitStatus(t, ctx, c, ref, "paid")
		t.Logf("PASS SimulatePayment success -> status=%s net_credit=%d", paid.Status, paid.NetCredit)
	})

	t.Run("VAChargeCancel", func(t *testing.T) {
		ref := uniqueRef("VA")
		tx, err := c.Charge(ctx, ChargeRequest{
			Reference:     ref,
			Amount:        100000,
			PayMethod:     PayMethod{Method: "virtual_account", Channel: "BNI"},
			CustomerName:  "SewERP Test",
			CustomerEmail: "test@sewerp.local",
			ExpiredTime:   time.Now().Add(time.Hour).Unix(),
		})
		if err != nil {
			t.Fatalf("Charge VA BCA: %v", err)
		}
		t.Logf("PASS Charge VA BNI: ref=%s tx=%s va=%s status=%s",
			tx.Reference, tx.TransactionID, tx.VANumber, tx.Status)

		cancelled, err := c.CancelPayment(ctx, ref, "test cancel dari SewERP")
		if err != nil {
			t.Fatalf("CancelPayment: %v", err)
		}
		t.Logf("PASS CancelPayment: status=%s", cancelled.Status)
		if cancelled.Status != "cancelled" {
			t.Fatalf("expected cancelled, got %q", cancelled.Status)
		}

		st, err := c.PaymentStatus(ctx, ref)
		if err != nil {
			t.Fatalf("PaymentStatus cancelled: %v", err)
		}
		t.Logf("PASS PaymentStatus cancelled: status=%s", st.Status)
		if st.Status != "cancelled" {
			t.Fatalf("expected cancelled, got %q", st.Status)
		}
	})

	t.Run("QRISChargeSimulateExpire", func(t *testing.T) {
		ref := uniqueRef("EXP")
		pending, err := c.Charge(ctx, ChargeRequest{
			Reference:     ref,
			Amount:        50000,
			PayMethod:     PayMethod{Method: "qris"},
			CustomerName:  "SewERP Test",
			CustomerEmail: "test@sewerp.local",
			ExpiredTime:   time.Now().Add(time.Hour).Unix(),
		})
		if err != nil {
			t.Fatalf("Charge QRIS for expire: %v", err)
		}
		if err := c.SimulatePayment(ctx, pending.TransactionID, "expire"); err != nil {
			t.Fatalf("SimulatePayment expire: %v", err)
		}
		expired := waitStatus(t, ctx, c, ref, "expired")
		t.Logf("PASS SimulatePayment expire -> status=%s", expired.Status)
	})

	t.Run("PaymentLinkLifecycle", func(t *testing.T) {
		ref := uniqueRef("LINK")
		link, err := c.CreatePaymentLink(ctx, PaymentLinkRequest{
			Reference:       ref,
			Amount:          50000,
			ExpiryMinutes:   60,
			ChannelsAllowed: []string{"qris"},
			Description:     "SewERP sandbox test link",
		})
		if err != nil {
			t.Fatalf("CreatePaymentLink: %v", err)
		}
		t.Logf("PASS CreatePaymentLink: code=%s ref=%s status=%s url=%s",
			link.Code, link.Reference, link.Status, link.PaymentLinkURL)
		if link.Status != "active" {
			t.Fatalf("expected active, got %q", link.Status)
		}

		status, err := c.PaymentLinkStatus(ctx, PaymentLinkStatusRequest{LinkID: link.Code})
		if err != nil {
			t.Fatalf("PaymentLinkStatus: %v", err)
		}
		t.Logf("PASS PaymentLinkStatus: status=%s ref=%s", status.Status, status.ReferenceID)
		if status.Status != "active" {
			t.Fatalf("expected active, got %q", status.Status)
		}

		cancelled, err := c.CancelPaymentLink(ctx, PaymentLinkStatusRequest{
			LinkID: link.Code,
			Reason: "test cancel dari SewERP",
		})
		if err != nil {
			t.Fatalf("CancelPaymentLink: %v", err)
		}
		t.Logf("PASS CancelPaymentLink: status=%s", cancelled.Status)
		if cancelled.Status != "cancelled" {
			t.Fatalf("expected cancelled, got %q", cancelled.Status)
		}
	})

	t.Run("StaticQRLifecycle", func(t *testing.T) {
		ref := uniqueRef("QRSTATIC")
		label := fmt.Sprintf("SewERP Test %d", time.Now().Unix())
		qr, err := c.CreateStaticQR(ctx, label, ref)
		if err != nil {
			t.Fatalf("CreateStaticQR: %v", err)
		}
		t.Logf("PASS CreateStaticQR: reference=%s merchant_ref=%v status=%s qr_len=%d",
			qr.Reference, qr.MerchantReference, qr.Status, len(qr.QRContent))

		detail, err := c.StaticQRDetail(ctx, qr.Reference)
		if err != nil {
			t.Fatalf("StaticQRDetail: %v", err)
		}
		t.Logf("PASS StaticQRDetail: label=%s status=%s payments=%d",
			detail.Label, detail.Status, len(detail.Payments))

		sim, err := c.SimulateStaticQR(ctx, qr.Reference, 10000)
		if err != nil {
			t.Fatalf("SimulateStaticQR: %v", err)
		}
		t.Logf("PASS SimulateStaticQR: tx=%s amount=%d fee=%d net=%d",
			sim.TransactionID, sim.Amount, sim.Fee, sim.NetAmount)

		deadline := time.Now().Add(10 * time.Second)
		for {
			detail, err = c.StaticQRDetail(ctx, qr.Reference)
			if err != nil {
				t.Fatalf("StaticQRDetail after simulate: %v", err)
			}
			if len(detail.Payments) > 0 || time.Now().After(deadline) {
				break
			}
			time.Sleep(500 * time.Millisecond)
		}
		if len(detail.Payments) == 0 {
			t.Fatalf("expected simulated payment to appear in StaticQRDetail")
		}
		t.Logf("PASS StaticQRDetail payment recorded: tx=%s status=%s",
			detail.Payments[0].TransactionID, detail.Payments[0].Status)

		deactivated, err := c.DeactivateStaticQR(ctx, qr.Reference)
		if err != nil {
			t.Fatalf("DeactivateStaticQR: %v", err)
		}
		t.Logf("PASS DeactivateStaticQR: status=%s deactivated_at=%v", deactivated.Status, deactivated.DeactivatedAt)
		if deactivated.Status != "inactive" {
			t.Fatalf("expected inactive, got %q", deactivated.Status)
		}
	})

	t.Run("WithdrawLiveOnlyGuards", func(t *testing.T) {
		if !c.Sandbox() {
			t.Skip("guard test only applies to sandbox key")
		}
		if _, err := c.WithdrawInquiry(ctx, WithdrawInquiryRequest{
			BankCode: "014", AccountNo: "1234567890", Amount: 50000,
		}); !errors.Is(err, ErrLiveOnly) {
			t.Fatalf("WithdrawInquiry err = %v, want ErrLiveOnly", err)
		}
		if _, err := c.Withdraw(ctx, WithdrawRequest{
			Reference: "SEWTESTWD1", Amount: 50000, InquiryID: 1, AccountName: "Test",
		}); !errors.Is(err, ErrLiveOnly) {
			t.Fatalf("Withdraw err = %v, want ErrLiveOnly", err)
		}
		if _, err := c.WithdrawStatus(ctx, "SEWTESTWD1"); !errors.Is(err, ErrLiveOnly) {
			t.Fatalf("WithdrawStatus err = %v, want ErrLiveOnly", err)
		}
		t.Logf("PASS WithdrawLiveOnlyGuards: inquiry/withdraw/status rejected locally with ErrLiveOnly")
	})
}

func uniqueRef(kind string) string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return fmt.Sprintf("SEW%s-%d-%s", kind, time.Now().Unix(), hex.EncodeToString(b))
}

func waitStatus(t *testing.T, ctx context.Context, c Client, ref, want string) Transaction {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	var last Transaction
	var lastErr error
	for {
		last, lastErr = c.PaymentStatus(ctx, ref)
		if lastErr == nil && strings.EqualFold(last.Status, want) {
			return last
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for status %q (last status=%q err=%v)", want, last.Status, lastErr)
		}
		time.Sleep(700 * time.Millisecond)
	}
}
