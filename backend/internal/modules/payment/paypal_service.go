package payment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/payment/paypal"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type PayPalService interface {
	ConfigurePayPal(clientID, clientSecret string, isSandbox bool, returnURL, cancelURL string)
	InitiatePayPalCheckout(ctx context.Context, userID, orderID uuid.UUID) (map[string]interface{}, error)
	CapturePayPalOrder(ctx context.Context, userID, orderID uuid.UUID, paypalOrderID string) (map[string]interface{}, error)
}

func (s *paymentService) ConfigurePayPal(clientID, clientSecret string, isSandbox bool, returnURL, cancelURL string) {
	if strings.TrimSpace(clientID) == "" {
		s.paypalClient = nil
		return
	}
	s.paypalClient = paypal.NewClient(paypal.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		IsSandbox:    isSandbox,
		ReturnURL:    returnURL,
		CancelURL:    cancelURL,
	})
}

var ErrPayPalNotConfigured = errors.New("PayPal is not configured")

func (s *paymentService) InitiatePayPalCheckout(ctx context.Context, userID, orderID uuid.UUID) (map[string]interface{}, error) {
	if s.paypalClient == nil {
		return nil, ErrPayPalNotConfigured
	}
	var o models.Order
	if err := s.db.WithContext(ctx).First(&o, "id = ?", orderID).Error; err != nil || o.UserID != userID {
		return nil, ErrPayableNotFound
	}
	if o.PaymentStatus == "paid" {
		return nil, ErrAlreadyPaid
	}
	if o.TotalAmount <= 0 {
		return nil, ErrPayableNotFound
	}

	curr := strings.ToUpper(strings.TrimSpace(o.Currency))
	if curr == "" {
		curr = "USD"
	}
	// PayPal does not support direct BDT settlement; if currency is BDT, convert to USD using standard base rate (or 1 USD = 120 BDT)
	amountValue := float64(o.TotalAmount) / 100.0
	if curr == "BDT" {
		curr = "USD"
		amountValue = float64(o.TotalAmount) / (100.0 * 120.0)
		if amountValue < 1.0 {
			amountValue = 1.0
		}
	}

	in := paypal.CreateOrderInput{
		OrderID:     o.ID.String(),
		OrderNumber: o.OrderNumber,
		AmountValue: amountValue,
		Currency:    curr,
		Description: fmt.Sprintf("KAZI order %s", o.OrderNumber),
	}

	orderResp, err := s.paypalClient.CreateOrder(ctx, in)
	if err != nil {
		return nil, fmt.Errorf("failed to initiate PayPal order: %w", err)
	}

	_ = s.repo.CreatePaymentGatewayLog(ctx, &PaymentGatewayLog{
		OrderID:   o.ID,
		Gateway:   GatewayPayPal,
		PaymentID: orderResp.ID,
		Amount:    o.TotalAmount,
		Status:    "initiated",
		CreatedAt: time.Now().UTC(),
	})

	return map[string]interface{}{
		"order_id":        o.ID,
		"paypal_order_id": orderResp.ID,
		"status":          orderResp.Status,
		"approval_url":    orderResp.ApprovalLink,
	}, nil
}

func (s *paymentService) CapturePayPalOrder(ctx context.Context, userID, orderID uuid.UUID, paypalOrderID string) (map[string]interface{}, error) {
	if s.paypalClient == nil {
		return nil, ErrPayPalNotConfigured
	}
	var o models.Order
	if err := s.db.WithContext(ctx).First(&o, "id = ?", orderID).Error; err != nil || o.UserID != userID {
		return nil, ErrPayableNotFound
	}
	if o.PaymentStatus == "paid" {
		return map[string]interface{}{"order_id": o.ID, "status": "already_paid"}, nil
	}

	capResp, err := s.paypalClient.CaptureOrder(ctx, paypalOrderID)
	if err != nil {
		return nil, fmt.Errorf("failed to capture PayPal payment: %w", err)
	}

	if capResp.Status == "COMPLETED" {
		now := time.Now().UTC()
		payMethod := "paypal"
		_ = s.db.WithContext(ctx).Model(&models.Order{}).Where("id = ?", o.ID).Updates(map[string]interface{}{
			"payment_status": "paid",
			"payment_method": payMethod,
			"updated_at":     now,
		})

		_ = s.db.WithContext(ctx).Model(&PaymentGatewayLog{}).Where("payment_id = ? AND gateway = ?", paypalOrderID, GatewayPayPal).Updates(map[string]interface{}{
			"status": "success",
			"trx_id": paypalOrderID,
		})

		if s.producer != nil {
			_ = s.producer.Publish(ctx, events.TopicPaymentCompleted, o.ID.String(), events.PaymentPayload{
				OrderID:       o.ID.String(),
				Amount:        o.TotalAmount,
				Method:        GatewayPayPal,
				TransactionID: paypalOrderID,
			})
		}
	}

	return map[string]interface{}{
		"order_id":        o.ID,
		"paypal_order_id": paypalOrderID,
		"status":          capResp.Status,
	}, nil
}

// HTTP handler for PayPal
func (h *PaymentHandler) InitiatePayPal(w http.ResponseWriter, r *http.Request) {
	ps := h.paypal
	if ps == nil {
		if s, ok := h.service.(PayPalService); ok {
			ps = s
		}
	}
	if ps == nil {
		response.Error(w, http.StatusNotImplemented, "PayPal not supported")
		return
	}
	var req struct {
		OrderID uuid.UUID `json:"order_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.OrderID == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "order_id is required")
		return
	}
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	res, err := ps.InitiatePayPalCheckout(r.Context(), userID, req.OrderID)
	if err != nil {
		if errors.Is(err, ErrPayPalNotConfigured) {
			response.Error(w, http.StatusServiceUnavailable, err.Error())
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "PayPal checkout initiated", res)
}

func (h *PaymentHandler) CapturePayPal(w http.ResponseWriter, r *http.Request) {
	ps := h.paypal
	if ps == nil {
		if s, ok := h.service.(PayPalService); ok {
			ps = s
		}
	}
	if ps == nil {
		response.Error(w, http.StatusNotImplemented, "PayPal not supported")
		return
	}
	var req struct {
		OrderID       uuid.UUID `json:"order_id"`
		PayPalOrderID string    `json:"paypal_order_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.OrderID == uuid.Nil || req.PayPalOrderID == "" {
		response.Error(w, http.StatusBadRequest, "order_id and paypal_order_id are required")
		return
	}
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	res, err := ps.CapturePayPalOrder(r.Context(), userID, req.OrderID, req.PayPalOrderID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "PayPal payment captured", res)
}
