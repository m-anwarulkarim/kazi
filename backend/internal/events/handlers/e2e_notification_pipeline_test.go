package handlers

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/push"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestEndToEndNotificationFallbackPipeline(t *testing.T) {
	dsn := os.Getenv("DISPATCH_TEST_DSN")
	if dsn == "" {
		t.Skip("DISPATCH_TEST_DSN not set; skipping end-to-end integration test")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect to db: %v", err)
	}

	logger := zap.NewNop()
	// Test auto-discovery of serviceAccountKey.json
	pusher := push.NewSenderFromConfig(context.Background(), "", "", logger)
	if pusher == nil {
		t.Fatal("expected non-nil pusher")
	}

	n := NewNotifier(db, nil, pusher, logger)
	ctx := context.Background()

	// 1. Verify offline driver search
	lat, lng := 26.1048, 88.8354 // Nilphamari / Domar coordinates
	offlineDrivers := n.NearbyOfflineDriverUsers(ctx, lat, lng, 5, uuid.Nil)
	if len(offlineDrivers) == 0 {
		t.Log("No offline verified drivers in database at this moment")
		return
	}
	t.Logf("Found %d verified offline driver(s): %v", len(offlineDrivers), offlineDrivers)

	// 2. Simulate Order Event Handler with 0 online riders -> trigger fallback
	orderHandler := &OrderEventHandler{
		db:       db,
		notifier: n,
		log:      logger,
	}

	testOrderID := uuid.New().String()
	testOrderNumber := "E2E-" + uuid.New().String()[:8]
	order := &orderRow{
		Number:    testOrderNumber,
		Status:    "ready",
		OrderType: "delivery",
		MLat:      lat,
		MLng:      lng,
	}

	// Dispatch notification
	orderHandler.notifyRidersOfOpenOrder(ctx, testOrderID, order)

	// 3. Verify notification records exist in database
	var count int64
	err = db.Table("notifications").
		Where("type = ? AND data->>'entity_id' = ?", "job_opportunity", testOrderID).
		Count(&count).Error
	if err != nil {
		t.Fatalf("failed to query notifications: %v", err)
	}

	if count == 0 {
		t.Errorf("expected at least 1 job_opportunity notification in db, got %d", count)
	} else {
		t.Logf("SUCCESS: Found %d fallback job_opportunity notification(s) stored in database for offline riders!", count)
	}

	// 4. Verify notification payload content
	var sampleNotif struct {
		ID        uuid.UUID `gorm:"column:id"`
		UserID    uuid.UUID `gorm:"column:user_id"`
		Type      string    `gorm:"column:type"`
		Title     string    `gorm:"column:title"`
		Body      string    `gorm:"column:body"`
		Data      string    `gorm:"column:data"`
		Channel   *string   `gorm:"column:channel"`
		CreatedAt time.Time `gorm:"column:created_at"`
	}
	if err := db.Table("notifications").
		Where("type = ? AND data->>'entity_id' = ?", "job_opportunity", testOrderID).
		First(&sampleNotif).Error; err == nil {
		t.Logf("Sample Notification: ID=%s, User=%s, Title=%q, Body=%q", sampleNotif.ID, sampleNotif.UserID, sampleNotif.Title, sampleNotif.Body)
	}

	// Clean up test notifications
	_ = db.Exec("DELETE FROM notifications WHERE data->>'entity_id' = ?", testOrderID)
}
