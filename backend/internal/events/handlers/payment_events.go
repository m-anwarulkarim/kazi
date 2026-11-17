package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/models"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type PaymentEventHandler struct {
	db       *gorm.DB
	producer *events.Producer
	log      *zap.Logger
}

func NewPaymentEventHandler(db *gorm.DB, producer *events.Producer, log *zap.Logger) *PaymentEventHandler {
	return &PaymentEventHandler{db: db, producer: producer, log: log}
}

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

	now := time.Now()
	amountTk := float64(payload.Amount) / 100.0
	notif := &models.Notification{
		ID:        uuid.New(),
		UserID:    uuidParse(payload.UserID),
		Type:      "PAYMENT",
		Title:     "পেমেন্ট সফল!",
		Body:      fmt.Sprintf("৳%.2f পেমেন্ট সফলভাবে সম্পন্ন হয়েছে (%s)।", amountTk, payload.Method),
		Channel:   strPtr("push"),
		CreatedAt: now,
		SentAt:    &now,
		Data:      models.JSON(fmt.Sprintf(`{"order_id":"%s","amount":%d,"method":"%s"}`, payload.OrderID, payload.Amount, payload.Method)),
	}
	if err := h.db.WithContext(ctx).Create(notif).Error; err != nil {
		h.log.Error("failed to create payment notification", zap.Error(err))
	}

	_ = h.producer.Publish(ctx, events.TopicNotificationSend, payload.UserID, events.NotificationPayload{
		UserID:  payload.UserID,
		Title:   notif.Title,
		Message: notif.Body,
		Type:    "PAYMENT",
		Channel: "push",
	})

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

	now := time.Now()
	notif := &models.Notification{
		ID:        uuid.New(),
		UserID:    uuidParse(payload.UserID),
		Type:      "PAYMENT",
		Title:     "পেমেন্ট ব্যর্থ",
		Body:      "আপনার পেমেন্ট প্রক্রিয়া সম্পন্ন হয়নি। পুনরায় চেষ্টা করুন।",
		Channel:   strPtr("push"),
		CreatedAt: now,
		SentAt:    &now,
		Data:      models.JSON(fmt.Sprintf(`{"order_id":"%s"}`, payload.OrderID)),
	}
	_ = h.db.WithContext(ctx).Create(notif).Error
	return nil
}
