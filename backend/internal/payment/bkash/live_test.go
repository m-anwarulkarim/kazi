package bkash

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestLiveBKashSandbox_GrantAndCreate(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping live network integration test")
	}

	cfg := Config{
		BaseURL:     "https://tokenized.sandbox.bka.sh/v1.2.0-beta",
		AppKey:      "4f6o0cjiki2rfm34kfdadl1eqq",
		AppSecret:   "2is7hdktrekvrbljjh44ll3d9l1dtjo4pasmjvs5vl5qr3fug4b",
		Username:    "sandboxTokenizedUser02",
		Password:    "sandboxTokenizedUser02@12345",
		CallbackURL: "http://localhost:8000/api/v1/payment/bkash/callback",
	}

	cli := NewClient(cfg, nil, zap.NewNop())
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// 1. Test GrantToken against real bKash sandbox
	token, err := cli.GrantToken(ctx)
	require.NoError(t, err)
	assert.NotEmpty(t, token)
	t.Logf("Real bKash Token acquired: length=%d", len(token))

	// 2. Test CreatePayment against real bKash sandbox
	createResp, err := cli.CreatePayment(ctx, &CreatePaymentRequest{
		Amount:                "500.00",
		MerchantInvoiceNumber: "TOPUP-GO-LIVE-TEST",
		PayerReference:        "01770618575",
	})
	require.NoError(t, err)
	assert.Equal(t, "0000", createResp.StatusCode)
	assert.NotEmpty(t, createResp.PaymentID)
	assert.NotEmpty(t, createResp.BKashURL)
	t.Logf("Real bKash PaymentID: %s", createResp.PaymentID)
	t.Logf("Real bKash URL: %s", createResp.BKashURL)
}
