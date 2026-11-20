package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type DriverEventHandler struct {
	db       *gorm.DB
	rdb      *redis.Client
	log      *zap.Logger
	notifier *Notifier
}

func (h *DriverEventHandler) SetNotifier(n *Notifier) { h.notifier = n }

func NewDriverEventHandler(db *gorm.DB, rdb *redis.Client, log *zap.Logger) *DriverEventHandler {
	return &DriverEventHandler{db: db, rdb: rdb, log: log}
}

func (h *DriverEventHandler) HandleDriverAssigned(ctx context.Context, event events.Event) error {
	var payload events.OrderStatusPayload
	raw, _ := json.Marshal(event.Payload)
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}

	h.log.Info("driver.assigned",
		zap.String("order_id", payload.OrderID),
		zap.String("driver_id", payload.DriverID),
	)

	if h.notifier == nil {
		return nil
	}
	var order struct {
		UserID      uuid.UUID `gorm:"column:user_id"`
		MerchantID  uuid.UUID `gorm:"column:merchant_id"`
		OrderNumber string    `gorm:"column:order_number"`
		DriverName  string    `gorm:"column:driver_name"`
	}
	if err := h.db.WithContext(ctx).Raw(`
		SELECT o.user_id, o.merchant_id, o.order_number, COALESCE(u.full_name, '') AS driver_name
		FROM orders o
		LEFT JOIN drivers d ON d.id = ?
		LEFT JOIN users u ON u.id = d.user_id
		WHERE o.id = ?`, payload.DriverID, payload.OrderID).Scan(&order).Error; err != nil || order.UserID == uuid.Nil {
		return nil
	}

	data := map[string]interface{}{"entity_type": "order", "order_id": payload.OrderID, "driver_id": payload.DriverID}
	body := "আপনার অর্ডারের জন্য রাইডার নিযুক্ত হয়েছে। | A rider has been assigned to your order."
	if order.DriverName != "" {
		body = order.DriverName + " আপনার অর্ডারের জন্য রাইডার হিসেবে নিযুক্ত হয়েছেন। | " + order.DriverName + " has been assigned as your rider."
	}
	h.notifier.Notify(ctx, order.UserID, "ORDER", "রাইডার অ্যাসাইন হয়েছে | Rider Assigned", body, data)

	// The kitchen should know who is coming to collect the order.
	merchantBody := fmt.Sprintf("অর্ডার #%s পিকআপের জন্য রাইডার আসছেন। | A rider is coming to pick up order #%s.", order.OrderNumber, order.OrderNumber)
	if order.DriverName != "" {
		merchantBody = fmt.Sprintf("অর্ডার #%s পিকআপের জন্য %s আসছেন। | %s is coming to pick up order #%s.", order.OrderNumber, order.DriverName, order.DriverName, order.OrderNumber)
	}
	h.notifier.NotifyMany(ctx, h.notifier.MerchantRecipients(ctx, order.MerchantID), "ORDER", "রাইডার অ্যাসাইন হয়েছে | Rider Assigned", merchantBody, data)
	return nil
}

func (h *DriverEventHandler) HandleDriverLocationUpdated(ctx context.Context, event events.Event) error {
	var payload events.DriverLocationPayload
	raw, _ := json.Marshal(event.Payload)
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}

	if h.rdb != nil {
		key := fmt.Sprintf("driver:loc:%s", payload.DriverID)
		locData, _ := json.Marshal(map[string]interface{}{
			"lat":        payload.Lat,
			"lng":        payload.Lng,
			"updated_at": time.Now().Unix(),
		})
		h.rdb.Set(ctx, key, locData, 5*time.Minute)

		h.rdb.GeoAdd(ctx, "driver:geo", &redis.GeoLocation{
			Name:      payload.DriverID,
			Longitude: payload.Lng,
			Latitude:  payload.Lat,
		})
	}

	return nil
}
