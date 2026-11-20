package bkash

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestBKashClient_GrantToken(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/tokenized/checkout/token/grant", r.URL.Path)
		assert.Equal(t, "test_user", r.Header.Get("username"))
		assert.Equal(t, "test_pass", r.Header.Get("password"))

		var req GrantTokenRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		assert.NoError(t, err)
		assert.Equal(t, "test_app_key", req.AppKey)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(GrantTokenResponse{
			StatusCode:    "0000",
			StatusMessage: "Successful",
			IDToken:       "mock_id_token_12345",
			TokenType:     "Bearer",
			ExpiresIn:     3600,
		})
	}))
	defer ts.Close()

	cfg := Config{
		BaseURL:   ts.URL,
		AppKey:    "test_app_key",
		AppSecret: "test_app_secret",
		Username:  "test_user",
		Password:  "test_pass",
	}

	cli := NewClient(cfg, nil, zap.NewNop())
	token, err := cli.GrantToken(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "mock_id_token_12345", token)
}

func TestBKashClient_CreatePayment(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/tokenized/checkout/token/grant" {
			_ = json.NewEncoder(w).Encode(GrantTokenResponse{
				StatusCode: "0000",
				IDToken:    "mock_token",
				ExpiresIn:  3600,
			})
			return
		}

		if r.URL.Path == "/tokenized/checkout/create" {
			assert.Equal(t, "mock_token", r.Header.Get("authorization"))
			assert.Equal(t, "test_app_key", r.Header.Get("x-app-key"))

			var req CreatePaymentRequest
			err := json.NewDecoder(r.Body).Decode(&req)
			assert.NoError(t, err)
			assert.Equal(t, "500.00", req.Amount)
			assert.Equal(t, "INV-1001", req.MerchantInvoiceNumber)

			_ = json.NewEncoder(w).Encode(CreatePaymentResponse{
				StatusCode:            "0000",
				StatusMessage:         "Successful",
				PaymentID:             "TR0011_MOCK_PAYMENT",
				BKashURL:              "https://sandbox.payment.bka.sh/redirect/tokenized/?paymentID=TR0011_MOCK_PAYMENT",
				Amount:                "500.00",
				TransactionStatus:     "Initiated",
				MerchantInvoiceNumber: "INV-1001",
			})
			return
		}

		http.NotFound(w, r)
	}))
	defer ts.Close()

	cfg := Config{
		BaseURL:   ts.URL,
		AppKey:    "test_app_key",
		AppSecret: "test_app_secret",
		Username:  "test_user",
		Password:  "test_pass",
	}

	cli := NewClient(cfg, nil, zap.NewNop())
	resp, err := cli.CreatePayment(context.Background(), &CreatePaymentRequest{
		Amount:                "500.00",
		MerchantInvoiceNumber: "INV-1001",
	})
	require.NoError(t, err)
	assert.Equal(t, "TR0011_MOCK_PAYMENT", resp.PaymentID)
	assert.Contains(t, resp.BKashURL, "TR0011_MOCK_PAYMENT")
}

func TestBKashClient_ExecutePayment(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/tokenized/checkout/token/grant" {
			_ = json.NewEncoder(w).Encode(GrantTokenResponse{
				StatusCode: "0000",
				IDToken:    "mock_token",
				ExpiresIn:  3600,
			})
			return
		}

		if r.URL.Path == "/tokenized/checkout/execute" {
			var req ExecutePaymentRequest
			err := json.NewDecoder(r.Body).Decode(&req)
			assert.NoError(t, err)
			assert.Equal(t, "TR0011_MOCK_PAYMENT", req.PaymentID)

			_ = json.NewEncoder(w).Encode(ExecutePaymentResponse{
				StatusCode:        "0000",
				StatusMessage:     "Successful",
				PaymentID:         "TR0011_MOCK_PAYMENT",
				TrxID:             "BKA982312",
				Amount:            "500.00",
				TransactionStatus: "Completed",
			})
			return
		}

		http.NotFound(w, r)
	}))
	defer ts.Close()

	cfg := Config{
		BaseURL:   ts.URL,
		AppKey:    "test_app_key",
		AppSecret: "test_app_secret",
		Username:  "test_user",
		Password:  "test_pass",
	}

	cli := NewClient(cfg, nil, zap.NewNop())
	resp, err := cli.ExecutePayment(context.Background(), "TR0011_MOCK_PAYMENT")
	require.NoError(t, err)
	assert.Equal(t, "BKA982312", resp.TrxID)
	assert.Equal(t, "Completed", resp.TransactionStatus)
}
