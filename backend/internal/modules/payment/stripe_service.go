package payment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/payment/stripe"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const GatewayStripe = "stripe"

// StripeService is the optional card gateway for UK (non-BDT) orders.
type StripeService interface {
	InitiateStripeCheckout(ctx context.Context, userID, orderID uuid.UUID) (map[string]interface{}, error)
	HandleStripeWebhook(ctx context.Context, payload []byte, sigHeader string) error
}

type stripeConfig struct {
	client         *stripe.Client
	webhookSecret  string
	publishableKey string
}

// ConfigureStripe enables Stripe. Without keys, Stripe endpoints answer "not configured" and nothing else changes.
func (s *paymentService) ConfigureStripe(secretKey, webhookSecret, publishableKey string) {
	if strings.TrimSpace(secretKey) == "" {
		s.stripeCfg = nil
		return
	}
	s.stripeCfg = &stripeConfig{client: stripe.New(secretKey), webhookSecret: webhookSecret, publishableKey: publishableKey}
}

var ErrStripeNotConfigured = errors.New("card payments are not configured")

// InitiateStripeCheckout creates a PaymentIntent for the caller's own unpaid order. Amount and currency come
// from the stored order, never from the request.
func (s *paymentService) InitiateStripeCheckout(ctx context.Context, userID, orderID uuid.UUID) (map[string]interface{}, error) {
	if s.stripeCfg == nil {
		return nil, ErrStripeNotConfigured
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
	currency := strings.ToUpper(strings.TrimSpace(o.Currency))
	if currency == "" {
		return nil, errors.New("Stripe card payment is not available for this order's currency")
	}

	var email string
	var u models.User
	if err := s.db.WithContext(ctx).Select("email").First(&u, "id = ?", userID).Error; err == nil && u.Email != nil {
		email = *u.Email
	}

	// Same order + same amount => same key => Stripe returns the same intent on retry: no double charge.
	pi, err := s.stripeCfg.client.CreatePaymentIntent(ctx, stripe.PaymentIntentInput{
		AmountMinor:    o.TotalAmount,
		Currency:       currency,
		OrderID:        o.ID.String(),
		Description:    "KAZI order " + o.OrderNumber,
		ReceiptEmail:   email,
		IdempotencyKey: fmt.Sprintf("kazi-order-%s-%d", o.ID, o.TotalAmount),
	})
	if err != nil {
		return nil, fmt.Errorf("card payment could not be started: %w", err)
	}

	var existing int64
	_ = s.db.WithContext(ctx).Model(&PaymentGatewayLog{}).Where("payment_id = ? AND gateway = ?", pi.ID, GatewayStripe).Count(&existing).Error
	if existing == 0 {
		if err := s.repo.CreatePaymentGatewayLog(ctx, &PaymentGatewayLog{
			OrderID: o.ID, Gateway: GatewayStripe, PaymentID: pi.ID, Amount: o.TotalAmount, Status: "initiated", CreatedAt: time.Now().UTC(),
		}); err != nil {
			return nil, fmt.Errorf("failed to record payment session: %w", err)
		}
	}
	return map[string]interface{}{
		"order_id":        o.ID,
		"client_secret":   pi.ClientSecret,
		"publishable_key": s.stripeCfg.publishableKey,
		"amount_minor":    o.TotalAmount,
		"currency":        currency,
	}, nil
}

// HandleStripeWebhook verifies the signature and applies the event. It is idempotent: Stripe retries events.
func (s *paymentService) HandleStripeWebhook(ctx context.Context, payload []byte, sigHeader string) error {
	if s.stripeCfg == nil {
		return ErrStripeNotConfigured
	}
	if err := stripe.VerifyWebhook(payload, sigHeader, s.stripeCfg.webhookSecret, 5*time.Minute, time.Now()); err != nil {
		return err
	}
	ev, err := parseStripeEvent(payload)
	if err != nil {
		return err
	}
	piID := ev.Data.Object.ID
	switch ev.Type {
	case "payment_intent.payment_failed", "payment_intent.canceled":
		_ = s.repo.UpdatePaymentGatewayLog(ctx, piID, "", "failed")
		return nil
	case "payment_intent.succeeded":
		// handled below
	default:
		return nil // other event types are acknowledged and ignored
	}

	var gl PaymentGatewayLog
	alreadyProcessed := false
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("payment_id = ? AND gateway = ?", piID, GatewayStripe).First(&gl).Error; err != nil {
			return errors.New("unknown payment session")
		}
		if gl.Status == "success" {
			alreadyProcessed = true
			return nil
		}
		var o models.Order
		if err := tx.First(&o, "id = ?", gl.OrderID).Error; err != nil {
			return ErrPayableNotFound
		}
		if err := validateStripeSuccess(ev, gl.Amount, o.Currency); err != nil {
			return err
		}
		if err := tx.Model(&PaymentGatewayLog{}).Where("id = ?", gl.ID).Updates(map[string]interface{}{
			"trx_id": piID,
			"status": "success",
		}).Error; err != nil {
			return err
		}
		return tx.Model(&models.Order{}).
			Where("id = ? AND total_amount <= ?", gl.OrderID, gl.Amount).
			Updates(map[string]interface{}{"payment_status": "paid"}).Error
	}); err != nil {
		return err
	}
	if alreadyProcessed {
		return nil
	}
	s.autoAcceptPaidOrder(ctx, gl.OrderID)
	if s.producer != nil {
		_ = s.producer.Publish(ctx, events.TopicPaymentCompleted, gl.OrderID.String(), events.PaymentPayload{
			OrderID: gl.OrderID.String(), Amount: gl.Amount, Method: GatewayStripe, TransactionID: piID,
		})
	}
	return nil
}

// ── HTTP ────────────────────────────────────────────────────────────

// SetStripe attaches the Stripe service to the handler (nil keeps the routes answering "not configured").
func (h *PaymentHandler) SetStripe(s StripeService) { h.stripe = s }

func (h *PaymentHandler) InitiateStripeCheckout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OrderID uuid.UUID `json:"order_id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil || req.OrderID == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "order_id is required")
		return
	}
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	if h.stripe == nil {
		response.Error(w, http.StatusServiceUnavailable, ErrStripeNotConfigured.Error())
		return
	}
	out, err := h.stripe.InitiateStripeCheckout(r.Context(), userID, req.OrderID)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrStripeNotConfigured) {
			status = http.StatusServiceUnavailable
		}
		response.Error(w, status, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Card payment session created", out)
}

// StripeWebhook is public (Stripe calls it); authenticity comes from the signature, not a login.
func (h *PaymentHandler) StripeWebhook(w http.ResponseWriter, r *http.Request) {
	if h.stripe == nil {
		response.Error(w, http.StatusServiceUnavailable, ErrStripeNotConfigured.Error())
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		response.Error(w, http.StatusRequestEntityTooLarge, "payload too large")
		return
	}
	if err := h.stripe.HandleStripeWebhook(r.Context(), body, r.Header.Get("Stripe-Signature")); err != nil {
		log.Printf("[stripe] webhook rejected: %v", err)
		response.Error(w, http.StatusBadRequest, "webhook rejected")
		return
	}
	w.WriteHeader(http.StatusOK)
}
