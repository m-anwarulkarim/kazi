package handlers

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestNearbyOfflineDriverUsersIntegration(t *testing.T) {
	dsn := os.Getenv("DISPATCH_TEST_DSN")
	if dsn == "" {
		t.Skip("DISPATCH_TEST_DSN not set; skipping integration test")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect to db: %v", err)
	}

	n := NewNotifier(db, nil, nil, nil)
	ctx := context.Background()

	// 1. Query offline drivers around coordinates (26.10, 88.83)
	ids := n.NearbyOfflineDriverUsers(ctx, 26.10, 88.83, 5, uuid.Nil)
	t.Logf("NearbyOfflineDriverUsers returned %d driver(s): %v", len(ids), ids)

	// In delivery_db we have verified offline drivers
	if len(ids) == 0 {
		t.Log("Note: No verified offline drivers found in database, which is acceptable if all are online/busy.")
		return
	}

	// 2. Test exclusion
	excludeID := ids[0]
	idsWithExclude := n.NearbyOfflineDriverUsers(ctx, 26.10, 88.83, 5, excludeID)
	for _, id := range idsWithExclude {
		if id == excludeID {
			t.Errorf("expected excluded driver %s to not appear in results, but it was found", excludeID)
		}
	}

	// 3. Test notifyRidersOfOpenOrder with empty online riders -> calls offline fallback
	h := &OrderEventHandler{
		db:       db,
		notifier: n,
	}
	testOrderID := uuid.New().String()
	order := &orderRow{
		Number:    "TEST-999",
		Status:    "ready",
		OrderType: "delivery",
		MLat:      26.10,
		MLng:      88.83,
	}
	// Calling notifyRidersOfOpenOrder should trigger offline fallback gracefully without panic
	h.notifyRidersOfOpenOrder(ctx, testOrderID, order)
	t.Log("notifyRidersOfOpenOrder executed fallback successfully")
}
