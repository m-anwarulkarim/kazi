package handlers

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"go.uber.org/zap"
)

type NotifHubSender interface {
	SendToUser(userID uuid.UUID, data []byte)
}

type NotificationHandler struct {
	log *zap.Logger
	hub NotifHubSender
}

func NewNotificationHandler(log *zap.Logger, hub NotifHubSender) *NotificationHandler {
	return &NotificationHandler{log: log, hub: hub}
}

type realtimeNotifMessage struct {
	Type      string `json:"type"`
	NotifType string `json:"notif_type"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	Timestamp int64  `json:"timestamp"`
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

	if h.hub != nil {
		userID, err := uuid.Parse(payload.UserID)
		if err == nil {
			msg := realtimeNotifMessage{
				Type:      "notification",
				NotifType: payload.Type,
				Title:     payload.Title,
				Body:      payload.Message,
				Timestamp: time.Now().UTC().Unix(),
			}
			if data, err := json.Marshal(msg); err == nil {
				h.hub.SendToUser(userID, data)
			}
		}
	}

	return nil
}
