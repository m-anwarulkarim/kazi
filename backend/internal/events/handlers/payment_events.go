package handlers

import (
	"context"
	"encoding/json"
	"log"

	"github.com/kazi/delivery-platform/internal/events"
)

type PaymentEventHandler struct {
	producer *events.Producer
}

func NewPaymentEventHandler(producer *events.Producer) *PaymentEventHandler {
	return &PaymentEventHandler{producer: producer}
}

func (h *PaymentEventHandler) HandlePaymentCompleted(ctx context.Context, event events.Event) error {
	var payload events.PaymentPayload
	raw, _ := json.Marshal(event.Payload)
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}

	log.Printf("processing payment.completed: order=%s amount=%d method=%s", payload.OrderID, payload.Amount, payload.Method)

	h.producer.Publish(ctx, events.TopicNotificationSend, payload.UserID, events.NotificationPayload{
		UserID:  payload.UserID,
		Title:   "Payment Successful",
		Message: "Your payment has been processed.",
		Type:    "PAYMENT",
		Channel: "push",
	})

	return nil
}
