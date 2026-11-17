package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type DriverEventHandler struct {
	db  *gorm.DB
	rdb *redis.Client
	log *zap.Logger
}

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

	var order struct {
		UserID uuid.UUID `gorm:"column:user_id"`
	}
	if err := h.db.WithContext(ctx).Table("orders").Select("user_id").Where("id = ?", payload.OrderID).Scan(&order).Error; err != nil {
		return nil
	}

	now := time.Now()
	notif := &models.Notification{
		ID:        uuid.New(),
		UserID:    order.UserID,
		Type:      "ORDER",
		Title:     "রাইডার অ্যাসাইন হয়েছে",
		Body:      "আপনার অর্ডারের জন্য রাইডার নিযুক্ত হয়েছে।",
		Channel:   strPtr("push"),
		CreatedAt: now,
		SentAt:    &now,
		Data:      models.JSON(fmt.Sprintf(`{"order_id":"%s","driver_id":"%s"}`, payload.OrderID, payload.DriverID)),
	}
	_ = h.db.WithContext(ctx).Create(notif).Error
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
