package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kazi/delivery-platform/internal/events"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type PaymentEventHandler struct {
	db       *gorm.DB
	producer *events.Producer
	log      *zap.Logger
	notifier *Notifier
}

func NewPaymentEventHandler(db *gorm.DB, producer *events.Producer, log *zap.Logger) *PaymentEventHandler {
	return &PaymentEventHandler{db: db, producer: producer, log: log}
}

func (h *PaymentEventHandler) SetNotifier(n *Notifier) { h.notifier = n }

func (h *PaymentEventHandler) HandlePaymentCompleted(ctx context.Context, event events.Event) error {
	var payload events.PaymentPayload
	raw, _ := json.Marshal(event.Payload)
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}

	h.log.Info("payment.completed",
		zap.String("order_id", payload.OrderID),
		zap.Int64("amount", payload.Amount),
		zap.String("method", payload.Method),
	)
	if h.notifier == nil {
		return nil
	}
	h.notifier.Notify(ctx, uuidParse(payload.UserID), "PAYMENT", "পেমেন্ট সফল!",
		fmt.Sprintf("৳%.2f পেমেন্ট সফলভাবে সম্পন্ন হয়েছে (%s)।", float64(payload.Amount)/100.0, payload.Method),
		map[string]interface{}{"entity_type": "order", "order_id": payload.OrderID, "amount": payload.Amount, "method": payload.Method})
	return nil
}

func (h *PaymentEventHandler) HandlePaymentFailed(ctx context.Context, event events.Event) error {
	var payload events.PaymentPayload
	raw, _ := json.Marshal(event.Payload)
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}

	h.log.Warn("payment.failed",
		zap.String("order_id", payload.OrderID),
		zap.String("user_id", payload.UserID),
	)
	if h.notifier == nil {
		return nil
	}
	h.notifier.Notify(ctx, uuidParse(payload.UserID), "PAYMENT", "পেমেন্ট ব্যর্থ",
		"আপনার পেমেন্ট প্রক্রিয়া সম্পন্ন হয়নি। পুনরায় চেষ্টা করুন।",
		map[string]interface{}{"entity_type": "order", "order_id": payload.OrderID})
	return nil
}
