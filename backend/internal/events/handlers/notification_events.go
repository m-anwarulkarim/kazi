package handlers

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"go.uber.org/zap"
)

// NotifHubSender is kept for API compatibility with older wiring; realtime frames
// are now delivered through Notifier (Redis bridge to the API's WebSocket hub).
type NotifHubSender interface {
	SendToUser(userID uuid.UUID, data []byte)
}

type NotificationHandler struct {
	log      *zap.Logger
	notifier *Notifier
}

func NewNotificationHandler(log *zap.Logger, _ NotifHubSender) *NotificationHandler {
	return &NotificationHandler{log: log}
}

func (h *NotificationHandler) SetNotifier(n *Notifier) { h.notifier = n }

// HandleSendNotification delivers notifications that other services publish to the
// generic "notification.send" topic (e.g. ride accepted). Previously this handler
// only logged, so those users never received anything.
func (h *NotificationHandler) HandleSendNotification(ctx context.Context, event events.Event) error {
	var payload events.NotificationPayload
	raw, _ := json.Marshal(event.Payload)
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}

	if payload.Channel == "sms" {
		// SMS delivery is handled by the SMS provider integration, not this worker.
		h.log.Info("sms delivery requested", zap.String("user_id", payload.UserID), zap.String("title", payload.Title))
		return nil
	}

	userID, err := uuid.Parse(payload.UserID)
	if err != nil || h.notifier == nil {
		return nil
	}
	h.notifier.Notify(ctx, userID, payload.Type, payload.Title, payload.Message, map[string]interface{}{})
	return nil
}
