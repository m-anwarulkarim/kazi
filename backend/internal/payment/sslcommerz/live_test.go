package sslcommerz

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestLiveSandbox_InitSession(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping live network test in short mode")
	}

	cfg := Config{
		BaseURL:    "https://sandbox.sslcommerz.com",
		StoreID:    "testbox",
		StorePass:  "qwerty",
		IsSandbox:  true,
		SuccessURL: "http://localhost:3000/api/v1/payments/ssl/callback",
		FailURL:    "http://localhost:3000/api/v1/payments/ssl/callback",
		CancelURL:  "http://localhost:3000/api/v1/payments/ssl/callback",
	}

	client := NewClient(cfg, zap.NewNop())
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	tranID := fmt.Sprintf("LIVE-TEST-%d", time.Now().Unix())
	resp, err := client.InitSession(ctx, &InitSessionRequest{
		TotalAmount:  100.00,
		Currency:     "BDT",
		TranID:       tranID,
		CustomerName: "Live Test Customer",
	})

	require.NoError(t, err)
	assert.Equal(t, "SUCCESS", resp.Status)
	assert.NotEmpty(t, resp.SessionKey)
	assert.NotEmpty(t, resp.GatewayPageURL)
	assert.Contains(t, resp.GatewayPageURL, "sandbox.sslcommerz.com")
}
