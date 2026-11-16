package handlers

import (
	"context"
	"encoding/json"
	"log"

	"github.com/kazi/delivery-platform/internal/events"
)

type NotificationHandler struct{}

func NewNotificationHandler() *NotificationHandler {
	return &NotificationHandler{}
}

func (h *NotificationHandler) HandleSendNotification(ctx context.Context, event events.Event) error {
	var payload events.NotificationPayload
	raw, _ := json.Marshal(event.Payload)
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}

	log.Printf("sending notification: user=%s channel=%s title=%s", payload.UserID, payload.Channel, payload.Title)

	switch payload.Channel {
	case "push":
		return h.sendPush(ctx, &payload)
	case "sms":
		return h.sendSMS(ctx, &payload)
	default:
		return h.sendPush(ctx, &payload)
	}
}

func (h *NotificationHandler) sendPush(_ context.Context, p *events.NotificationPayload) error {
	log.Printf("push notification sent: user=%s title=%s", p.UserID, p.Title)
	return nil
}

func (h *NotificationHandler) sendSMS(_ context.Context, p *events.NotificationPayload) error {
	log.Printf("SMS sent: user=%s message=%s", p.UserID, p.Message)
	return nil
}
