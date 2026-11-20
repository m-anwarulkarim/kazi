package sslcommerz

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestClient_InitSession_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/gwprocess/v4/api.php", r.URL.Path)

		err := r.ParseForm()
		require.NoError(t, err)
		assert.Equal(t, "testbox", r.FormValue("store_id"))
		assert.Equal(t, "qwerty", r.FormValue("store_passwd"))
		assert.Equal(t, "500.00", r.FormValue("total_amount"))
		assert.Equal(t, "BDT", r.FormValue("currency"))
		assert.Equal(t, "KZ-TRX-12345", r.FormValue("tran_id"))
		assert.Equal(t, "Customer John", r.FormValue("cus_name"))

		resp := InitSessionResponse{
			Status:         "SUCCESS",
			SessionKey:     "MOCK_SESSION_KEY_123",
			GatewayPageURL: "https://sandbox.sslcommerz.com/EasyCheckOut/mock123",
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	client := NewClient(Config{
		BaseURL:   ts.URL,
		StoreID:   "testbox",
		StorePass: "qwerty",
		IsSandbox: true,
	}, zap.NewNop())

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	resp, err := client.InitSession(ctx, &InitSessionRequest{
		TotalAmount:  500.00,
		Currency:     "BDT",
		TranID:       "KZ-TRX-12345",
		CustomerName: "Customer John",
	})

	require.NoError(t, err)
	assert.Equal(t, "SUCCESS", resp.Status)
	assert.Equal(t, "MOCK_SESSION_KEY_123", resp.SessionKey)
	assert.Equal(t, "https://sandbox.sslcommerz.com/EasyCheckOut/mock123", resp.GatewayPageURL)
}

func TestClient_InitSession_FailedReason(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := InitSessionResponse{
			Status:       "FAILED",
			FailedReason: "Store Credential Error",
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	client := NewClient(Config{
		BaseURL:   ts.URL,
		StoreID:   "invalid_store",
		StorePass: "wrong_pass",
	}, zap.NewNop())

	ctx := context.Background()
	_, err := client.InitSession(ctx, &InitSessionRequest{
		TotalAmount: 100.0,
		TranID:      "KZ-FAIL-01",
	})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "Store Credential Error")
}

func TestClient_ValidatePayment_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/validator/api/validationserverAPI.php", r.URL.Path)
		assert.Equal(t, "VALIDATION_ID_999", r.URL.Query().Get("val_id"))
		assert.Equal(t, "testbox", r.URL.Query().Get("store_id"))
		assert.Equal(t, "qwerty", r.URL.Query().Get("store_passwd"))

		resp := ValidationResponse{
			Status:      "VALID",
			TranID:      "KZ-TRX-12345",
			ValID:       "VALIDATION_ID_999",
			Amount:      "500.00",
			CardType:    "VISA-City Bank",
			BankTranID:  "BANK-TXN-777",
			Currency:    "BDT",
			StoreAmount: "487.50",
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	client := NewClient(Config{
		BaseURL:   ts.URL,
		StoreID:   "testbox",
		StorePass: "qwerty",
	}, zap.NewNop())

	ctx := context.Background()
	resp, err := client.ValidatePayment(ctx, "VALIDATION_ID_999")

	require.NoError(t, err)
	assert.Equal(t, "VALID", resp.Status)
	assert.Equal(t, "500.00", resp.Amount)
	assert.Equal(t, "BANK-TXN-777", resp.BankTranID)
	assert.Equal(t, "VISA-City Bank", resp.CardType)
}

func TestClient_ValidatePayment_Invalid(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := ValidationResponse{
			Status:       "INVALID_TRANSACTION",
			ErrorMessage: "Invalid Val ID",
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	client := NewClient(Config{
		BaseURL:   ts.URL,
		StoreID:   "testbox",
		StorePass: "qwerty",
	}, zap.NewNop())

	ctx := context.Background()
	_, err := client.ValidatePayment(ctx, "BOGUS_VAL_ID")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "INVALID_TRANSACTION")
}
