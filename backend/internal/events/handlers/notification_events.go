package handlers

import (
	"context"
	"encoding/json"

	"github.com/kazi/delivery-platform/internal/events"
	"go.uber.org/zap"
)

type NotificationHandler struct {
	log *zap.Logger
}

func NewNotificationHandler(log *zap.Logger) *NotificationHandler {
	return &NotificationHandler{log: log}
}

func (h *NotificationHandler) HandleSendNotification(ctx context.Context, event events.Event) error {
	var payload events.NotificationPayload
	raw, _ := json.Marshal(event.Payload)
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}

	switch payload.Channel {
	case "sms":
		h.log.Info("sms delivery",
			zap.String("user_id", payload.UserID),
			zap.String("title", payload.Title),
		)
	default:
		h.log.Info("push delivery",
			zap.String("user_id", payload.UserID),
			zap.String("title", payload.Title),
		)
	}

	return nil
}
