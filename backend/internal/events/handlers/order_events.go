package handlers

import (
	"context"
	"encoding/json"
	"log"

	"github.com/kazi/delivery-platform/internal/events"
)

type OrderEventHandler struct {
	producer *events.Producer
}

func NewOrderEventHandler(producer *events.Producer) *OrderEventHandler {
	return &OrderEventHandler{producer: producer}
}

func (h *OrderEventHandler) HandleOrderPlaced(ctx context.Context, event events.Event) error {
	var payload events.OrderPlacedPayload
	raw, _ := json.Marshal(event.Payload)
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}

	log.Printf("processing order.placed: order=%s user=%s", payload.OrderID, payload.UserID)

	h.producer.Publish(ctx, events.TopicNotificationSend, payload.UserID, events.NotificationPayload{
		UserID:  payload.UserID,
		Title:   "Order Confirmed!",
		Message: "Your order is being prepared.",
		Type:    "ORDER",
		Channel: "push",
	})

	h.producer.Publish(ctx, events.TopicNotificationSend, payload.MerchantID, events.NotificationPayload{
		UserID:  payload.MerchantID,
		Title:   "New Order!",
		Message: "You have a new order to prepare.",
		Type:    "ORDER",
		Channel: "push",
	})

	return nil
}

func (h *OrderEventHandler) HandleOrderStatusChanged(ctx context.Context, event events.Event) error {
	var payload events.OrderStatusPayload
	raw, _ := json.Marshal(event.Payload)
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}

	log.Printf("processing order.status_changed: order=%s %s→%s", payload.OrderID, payload.OldStatus, payload.NewStatus)

	return nil
}
