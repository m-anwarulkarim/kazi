package presence

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestHubScopeIsolation(t *testing.T) {
	hub := NewHub(nil, nil, "test-secret")
	defer hub.Close()

	adminID := uuid.New()
	merchAID := uuid.New()
	merchBID := uuid.New()

	hub.upsertEntry(PresenceEntry{
		UserID:   adminID,
		Name:     "Super Admin",
		Role:     "super_admin",
		Scope:    "admin",
		RouteKey: "/admin/orders",
		SubTab:   "pending",
	})
	hub.upsertEntry(PresenceEntry{
		UserID:   merchAID,
		Name:     "Store A Owner",
		Role:     "owner",
		Scope:    "merchant:store-a",
		RouteKey: "/merchant/orders",
		SubTab:   "live",
	})
	hub.upsertEntry(PresenceEntry{
		UserID:   merchBID,
		Name:     "Store B Manager",
		Role:     "manager",
		Scope:    "merchant:store-b",
		RouteKey: "/merchant/menu",
	})

	admins := hub.ActiveUsers("admin")
	if len(admins) != 1 || admins[0].UserID != adminID {
		t.Fatalf("expected only admin in admin scope, got %+v", admins)
	}
	storeA := hub.ActiveUsers("merchant:store-a")
	if len(storeA) != 1 || storeA[0].UserID != merchAID {
		t.Fatalf("expected only store A owner in merchant:store-a, got %+v", storeA)
	}
	storeB := hub.ActiveUsers("merchant:store-b")
	if len(storeB) != 1 || storeB[0].UserID != merchBID {
		t.Fatalf("expected only store B manager in merchant:store-b, got %+v", storeB)
	}

	// Non-admin role must be rejected from admin scope
	if _, _, err := hub.resolveScope(context.Background(), merchAID, "merchant", "admin", ""); err == nil {
		t.Fatalf("expected merchant role to be denied admin scope")
	}
}

func TestHubTTLEviction(t *testing.T) {
	hub := NewHub(nil, nil, "test-secret")
	defer hub.Close()

	now := time.Now().Unix()
	staleUID := uuid.New()
	freshUID := uuid.New()

	hub.upsertEntry(PresenceEntry{
		UserID:    staleUID,
		Name:      "Stale User",
		Role:      "admin",
		Scope:     "admin",
		RouteKey:  "/admin/orders",
		UpdatedAt: now - (entryTTLSeconds + 5),
	})
	hub.upsertEntry(PresenceEntry{
		UserID:    freshUID,
		Name:      "Fresh User",
		Role:      "admin",
		Scope:     "admin",
		RouteKey:  "/admin/riders",
		UpdatedAt: now,
	})

	hub.sweepStale(now)
	users := hub.ActiveUsers("admin")
	if len(users) != 1 || users[0].UserID != freshUID {
		t.Fatalf("expected stale user evicted and fresh user kept, got %+v", users)
	}
}

func TestHubMultiTabDisconnect(t *testing.T) {
	hub := NewHub(nil, nil, "test-secret")
	defer hub.Close()

	uid := uuid.New()
	tab1 := &wsClient{userID: uid, scope: "admin", name: "Alice", role: "admin"}
	tab2 := &wsClient{userID: uid, scope: "admin", name: "Alice", role: "admin"}

	hub.registerClient(tab1)
	hub.registerClient(tab2)
	hub.upsertEntry(PresenceEntry{
		UserID:   uid,
		Name:     "Alice",
		Role:     "admin",
		Scope:    "admin",
		RouteKey: "/admin/orders",
	})

	// Closing tab 1 must keep Alice active because tab 2 is still open
	if removed := hub.unregisterClient(tab1); removed {
		t.Fatalf("expected user to stay present while second tab is open")
	}
	if len(hub.ActiveUsers("admin")) != 1 {
		t.Fatalf("expected 1 active user after closing first tab")
	}

	// Closing tab 2 must remove Alice immediately
	if removed := hub.unregisterClient(tab2); !removed {
		t.Fatalf("expected user to be removed when last tab disconnects")
	}
	if len(hub.ActiveUsers("admin")) != 0 {
		t.Fatalf("expected 0 active users after last tab closes")
	}
}
