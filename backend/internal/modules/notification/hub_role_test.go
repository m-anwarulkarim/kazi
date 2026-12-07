package notification

import (
	"testing"

	"github.com/google/uuid"
)

func TestRoleReceives(t *testing.T) {
	cases := []struct {
		target, client string
		want           bool
	}{
		{"admin", "admin", true},
		{"admin", "super_admin", true},
		{"admin", "customer", false},
		{"admin", "merchant", false},
		{"admin", "driver", false},
		{"admin", "", false},
		{"", "admin", false},
		{"", "", false},
		{"merchant", "merchant", true},
		{"merchant", "admin", false},
	}
	for _, c := range cases {
		if got := roleReceives(c.target, c.client); got != c.want {
			t.Errorf("roleReceives(%q, %q) = %v, want %v", c.target, c.client, got, c.want)
		}
	}
}

func TestAdminBroadcastTargetsOnlyAdmins(t *testing.T) {
	admin, customer, rider := uuid.New(), uuid.New(), uuid.New()
	h := &NotificationHub{userRooms: map[uuid.UUID]map[*NotifClient]bool{
		admin:    {&NotifClient{UserID: admin, Role: "super_admin"}: true},
		customer: {&NotifClient{UserID: customer, Role: "customer"}: true},
		rider:    {&NotifClient{UserID: rider, Role: "driver"}: true},
	}}

	got := h.usersWithRole("admin")
	if len(got) != 1 || got[0] != admin {
		t.Fatalf("admin broadcast targets = %v, want only %v", got, admin)
	}
}
