package payment

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockPaymentServiceForSSL struct {
	PaymentService
	executeSSLFunc func(ctx context.Context, tranID, valID, bankTranID string) (*ExecuteSSLResult, error)
}

func (m *mockPaymentServiceForSSL) ExecuteSSLPayment(ctx context.Context, tranID, valID, bankTranID string) (*ExecuteSSLResult, error) {
	if m.executeSSLFunc != nil {
		return m.executeSSLFunc(ctx, tranID, valID, bankTranID)
	}
	return &ExecuteSSLResult{
		TranID:  tranID,
		ValID:   valID,
		Amount:  150.00,
		IsTopup: true,
	}, nil
}

func TestSSLCallback_RedirectFlows(t *testing.T) {
	mockSvc := &mockPaymentServiceForSSL{}
	handler := NewPaymentHandler(mockSvc)
	handler.ConfigureSecurity(nil, "secret", "http://localhost:3000")

	t.Run("cancelled redirect", func(t *testing.T) {
		form := url.Values{}
		form.Set("status", "CANCELLED")
		form.Set("tran_id", "KZ-TOP-123456-abc123")

		req := httptest.NewRequest(http.MethodPost, "/ssl/callback", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		handler.SSLCallback(rec, req)

		assert.Equal(t, http.StatusSeeOther, rec.Code)
		assert.Equal(t, "http://localhost:3000/wallet?status=cancelled", rec.Header().Get("Location"))
	})

	t.Run("failed redirect", func(t *testing.T) {
		form := url.Values{}
		form.Set("status", "FAILED")
		form.Set("tran_id", "KZ-TOP-123456-abc123")
		form.Set("error", "Insufficient Balance")

		req := httptest.NewRequest(http.MethodPost, "/ssl/callback", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		handler.SSLCallback(rec, req)

		assert.Equal(t, http.StatusSeeOther, rec.Code)
		assert.Contains(t, rec.Header().Get("Location"), "/wallet?status=failed&error=")
	})

	t.Run("successful top-up redirect", func(t *testing.T) {
		form := url.Values{}
		form.Set("status", "VALID")
		form.Set("tran_id", "KZ-TOP-123456-abc123")
		form.Set("val_id", "VAL-TEST-999")
		form.Set("bank_tran_id", "BANK-TXN-111")
		form.Set("amount", "250.00")

		mockSvc.executeSSLFunc = func(ctx context.Context, tranID, valID, bankTranID string) (*ExecuteSSLResult, error) {
			assert.Equal(t, "KZ-TOP-123456-abc123", tranID)
			assert.Equal(t, "VAL-TEST-999", valID)
			return &ExecuteSSLResult{
				TranID:  tranID,
				ValID:   valID,
				Amount:  250.00,
				IsTopup: true,
			}, nil
		}

		req := httptest.NewRequest(http.MethodPost, "/ssl/callback", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		handler.SSLCallback(rec, req)

		assert.Equal(t, http.StatusSeeOther, rec.Code)
		assert.Equal(t, "http://localhost:3000/wallet?status=success&gateway=sslcommerz&trxID=VAL-TEST-999&amount=250.00", rec.Header().Get("Location"))
	})

	t.Run("successful order payment redirect", func(t *testing.T) {
		orderID := uuid.New()
		form := url.Values{}
		form.Set("status", "VALID")
		form.Set("tran_id", "KZ-ORD-123456-abc123")
		form.Set("val_id", "VAL-TEST-888")

		mockSvc.executeSSLFunc = func(ctx context.Context, tranID, valID, bankTranID string) (*ExecuteSSLResult, error) {
			return &ExecuteSSLResult{
				TranID:  tranID,
				ValID:   valID,
				Amount:  600.00,
				IsTopup: false,
				OrderID: orderID,
			}, nil
		}

		req := httptest.NewRequest(http.MethodPost, "/ssl/callback", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		handler.SSLCallback(rec, req)

		assert.Equal(t, http.StatusSeeOther, rec.Code)
		assert.Equal(t, "http://localhost:3000/orders/track/"+orderID.String()+"?status=success&gateway=sslcommerz&trxID=VAL-TEST-888", rec.Header().Get("Location"))
	})

	t.Run("successful IPN response", func(t *testing.T) {
		form := url.Values{}
		form.Set("status", "VALID")
		form.Set("tran_id", "KZ-TOP-123456-abc123")
		form.Set("val_id", "VAL-TEST-999")

		mockSvc.executeSSLFunc = func(ctx context.Context, tranID, valID, bankTranID string) (*ExecuteSSLResult, error) {
			return &ExecuteSSLResult{
				TranID:  tranID,
				ValID:   valID,
				Amount:  250.00,
				IsTopup: true,
			}, nil
		}

		req := httptest.NewRequest(http.MethodPost, "/ssl/ipn", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		handler.SSLCallback(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		require.Contains(t, rec.Body.String(), "Payment executed successfully")
	})
}
