package handlers

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/models"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type OrderEventHandler struct {
	db       *gorm.DB
	producer *events.Producer
	log      *zap.Logger
	hub      NotifHubSender
}

func NewOrderEventHandler(db *gorm.DB, producer *events.Producer, log *zap.Logger, hub NotifHubSender) *OrderEventHandler {
	return &OrderEventHandler{db: db, producer: producer, log: log, hub: hub}
}

func (h *OrderEventHandler) pushRealtime(userID uuid.UUID, notif *models.Notification) {
	if h.hub == nil {
		return
	}
	msg := realtimeNotifMessage{
		Type:      "notification",
		NotifType: notif.Type,
		Title:     notif.Title,
		Body:      notif.Body,
		Timestamp: time.Now().UTC().Unix(),
	}
	if data, err := json.Marshal(msg); err == nil {
		h.hub.SendToUser(userID, data)
	}
}

func (h *OrderEventHandler) HandleOrderPlaced(ctx context.Context, event events.Event) error {
	var payload events.OrderPlacedPayload
	raw, _ := json.Marshal(event.Payload)
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}

	h.log.Info("order.placed",
		zap.String("order_id", payload.OrderID),
		zap.String("user_id", payload.UserID),
		zap.String("merchant_id", payload.MerchantID),
		zap.Int64("total", payload.Total),
	)

	now := time.Now()
	customerNotif := &models.Notification{
		ID:        uuid.New(),
		UserID:    uuidParse(payload.UserID),
		Type:      "ORDER",
		Title:     "অর্ডার কনফার্মড!",
		Body:      "আপনার অর্ডার গৃহীত হয়েছে। রেস্তোরাঁ প্রস্তুত করছে।",
		Channel:   strPtr("push"),
		CreatedAt: now,
		SentAt:    &now,
		Data:      models.JSON(`{"order_id":"` + payload.OrderID + `"}`),
	}
	if err := h.db.WithContext(ctx).Create(customerNotif).Error; err != nil {
		h.log.Error("failed to create customer notification", zap.Error(err))
	} else {
		h.pushRealtime(customerNotif.UserID, customerNotif)
	}

	merchantNotif := &models.Notification{
		ID:        uuid.New(),
		UserID:    uuidParse(payload.MerchantID),
		Type:      "ORDER",
		Title:     "নতুন অর্ডার এসেছে!",
		Body:      "একটি নতুন অর্ডার এসেছে, দ্রুত প্রস্তুত করুন।",
		Channel:   strPtr("push"),
		CreatedAt: now,
		SentAt:    &now,
		Data:      models.JSON(`{"order_id":"` + payload.OrderID + `"}`),
	}
	if err := h.db.WithContext(ctx).Create(merchantNotif).Error; err != nil {
		h.log.Error("failed to create merchant notification", zap.Error(err))
	} else {
		h.pushRealtime(merchantNotif.UserID, merchantNotif)
	}

	_ = h.producer.Publish(ctx, events.TopicNotificationSend, payload.UserID, events.NotificationPayload{
		UserID:  payload.UserID,
		Title:   customerNotif.Title,
		Message: customerNotif.Body,
		Type:    "ORDER",
		Channel: "push",
	})

	_ = h.producer.Publish(ctx, events.TopicNotificationSend, payload.MerchantID, events.NotificationPayload{
		UserID:  payload.MerchantID,
		Title:   merchantNotif.Title,
		Message: merchantNotif.Body,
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

	h.log.Info("order.status_changed",
		zap.String("order_id", payload.OrderID),
		zap.String("old", payload.OldStatus),
		zap.String("new", payload.NewStatus),
	)

	title, body := statusNotificationText(payload.NewStatus)
	if title == "" {
		return nil
	}

	var order struct {
		UserID     uuid.UUID `gorm:"column:user_id"`
		MerchantID uuid.UUID `gorm:"column:merchant_id"`
	}
	if err := h.db.WithContext(ctx).Table("orders").Select("user_id, merchant_id").Where("id = ?", payload.OrderID).Scan(&order).Error; err != nil {
		h.log.Warn("could not look up order for notification", zap.String("order_id", payload.OrderID), zap.Error(err))
		return nil
	}

	now := time.Now()
	notif := &models.Notification{
		ID:        uuid.New(),
		UserID:    order.UserID,
		Type:      "ORDER",
		Title:     title,
		Body:      body,
		Channel:   strPtr("push"),
		CreatedAt: now,
		SentAt:    &now,
		Data:      models.JSON(`{"order_id":"` + payload.OrderID + `","status":"` + payload.NewStatus + `"}`),
	}
	if err := h.db.WithContext(ctx).Create(notif).Error; err != nil {
		h.log.Error("failed to create status notification", zap.Error(err))
	} else {
		h.pushRealtime(notif.UserID, notif)
	}

	return nil
}

func (h *OrderEventHandler) HandleOrderCancelled(ctx context.Context, event events.Event) error {
	var payload events.OrderStatusPayload
	raw, _ := json.Marshal(event.Payload)
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}

	h.log.Info("order.cancelled", zap.String("order_id", payload.OrderID))

	var order struct {
		UserID     uuid.UUID `gorm:"column:user_id"`
		MerchantID uuid.UUID `gorm:"column:merchant_id"`
	}
	if err := h.db.WithContext(ctx).Table("orders").Select("user_id, merchant_id").Where("id = ?", payload.OrderID).Scan(&order).Error; err != nil {
		return nil
	}

	now := time.Now()
	notif := &models.Notification{
		ID:        uuid.New(),
		UserID:    order.UserID,
		Type:      "ORDER",
		Title:     "অর্ডার বাতিল হয়েছে",
		Body:      "আপনার অর্ডারটি বাতিল করা হয়েছে। রিফান্ড শীঘ্রই প্রক্রিয়া করা হবে।",
		Channel:   strPtr("push"),
		CreatedAt: now,
		SentAt:    &now,
		Data:      models.JSON(`{"order_id":"` + payload.OrderID + `","status":"cancelled"}`),
	}
	if err := h.db.WithContext(ctx).Create(notif).Error; err == nil {
		h.pushRealtime(notif.UserID, notif)
	}
	return nil
}

func statusNotificationText(status string) (string, string) {
	switch status {
	case "confirmed":
		return "অর্ডার কনফার্মড", "রেস্তোরাঁ আপনার অর্ডার গ্রহণ করেছে।"
	case "preparing":
		return "রান্না শুরু হয়েছে", "আপনার অর্ডার প্রস্তুত হচ্ছে।"
	case "ready":
		return "অর্ডার রেডি!", "আপনার খাবার তৈরি, রাইডার পিকআপ করতে আসছে।"
	case "picked_up":
		return "রাইডার পিকআপ করেছে", "আপনার অর্ডার রাইডারের কাছে, আপনার দিকে আসছে।"
	case "on_the_way":
		return "খাবার আসছে!", "রাইডার আপনার ঠিকানায় যাচ্ছে।"
	case "delivered":
		return "ডেলিভারি সম্পন্ন!", "আপনার অর্ডার সফলভাবে ডেলিভার হয়েছে। শুভ ভোজন!"
	default:
		return "", ""
	}
}

func uuidParse(s string) uuid.UUID {
	id, _ := uuid.Parse(s)
	return id
}

func strPtr(s string) *string {
	return &s
}
