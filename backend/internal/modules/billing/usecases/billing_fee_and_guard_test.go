package usecases_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/integration/sumopod"
)

func TestCalculateQRISFee(t *testing.T) {
	// QRIS: 0.7% + Rp 300
	fee, net := sumopod.CalculateQRISFee(100_000, "QRIS")
	require.Equal(t, int64(1000), fee)
	require.Equal(t, int64(99_000), net)

	// QRIS_INSTANT: 1.5% + Rp 300
	feeInst, netInst := sumopod.CalculateQRISFee(100_000, "QRIS_INSTANT")
	require.Equal(t, int64(1800), feeInst)
	require.Equal(t, int64(98_200), netInst)
}

func TestSumopodProdReadyGuard(t *testing.T) {
	cfgSandbox := &config.Config{
		SumopodEnv:       "sandbox",
		SumopodProdReady: false,
		SumopodBaseURL:   "https://api-pay-sandbox.sumopod.com",
	}
	require.NoError(t, cfgSandbox.ValidateSumopodProdGuard())

	cfgBadProdReady := &config.Config{
		SumopodEnv:       "sandbox",
		SumopodProdReady: true,
		SumopodBaseURL:   "https://api-pay-sandbox.sumopod.com",
	}
	require.ErrorIs(t, cfgBadProdReady.ValidateSumopodProdGuard(), config.ErrSumopodProdGuard)

	cfgBadProdEnv := &config.Config{
		SumopodEnv:       "production",
		SumopodProdReady: false,
		SumopodBaseURL:   "https://api-pay-sandbox.sumopod.com",
	}
	require.ErrorIs(t, cfgBadProdEnv.ValidateSumopodProdGuard(), config.ErrSumopodProdGuard)

	cfgValidProd := &config.Config{
		SumopodEnv:       "production",
		SumopodProdReady: true,
		SumopodBaseURL:   "https://api-pay.sumopod.com",
	}
	require.NoError(t, cfgValidProd.ValidateSumopodProdGuard())
}

func TestVerifyWebhookSignature(t *testing.T) {
	secret := "whsec_test_secret_123"
	body := []byte(`{"payment_id":"pay_123","status":"paid"}`)

	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	sig := hex.EncodeToString(mac.Sum(nil))

	require.True(t, sumopod.VerifyWebhookSignature(secret, body, sig))
	require.True(t, sumopod.VerifyWebhookSignature(secret, body, "sha256="+sig))
	require.False(t, sumopod.VerifyWebhookSignature(secret, body, "deadbeef"))
	require.False(t, sumopod.VerifyWebhookSignature(secret, body, ""))
}
