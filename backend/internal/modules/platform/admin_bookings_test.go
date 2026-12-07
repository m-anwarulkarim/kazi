package platform

import (
	"strings"
	"testing"
)

func TestUnifiedBookingStatus(t *testing.T) {
	cases := []struct {
		raw       string
		hasDriver bool
		want      string
	}{
		{"pending", false, bkPlaced},   // food: new order
		{"requested", false, bkPlaced}, // ride
		{"placed", false, bkPlaced},    // parcel
		{"confirmed", false, bkConfirmed},
		{"confirmed", true, bkAssigned},
		{"driver_arriving", true, bkAssigned},
		{"accepted", true, bkAssigned},
		{"rider_assigned", true, bkAssigned},
		{"preparing", false, bkPrepare},
		{"ready", false, bkReady},
		{"picked_up", true, bkPickedUp},
		{"on_the_way", true, bkTransit},
		{"in_progress", true, bkTransit},
		{"in_transit", true, bkTransit},
		{"completed", true, bkDelivered},
		{"delivered", true, bkDelivered},
		{"canceled", false, bkCancelled},
		{"refunded", false, bkRefunded},
		{"  PENDING ", false, bkPlaced},
	}
	for _, c := range cases {
		if got := unifiedBookingStatus(c.raw, c.hasDriver); got != c.want {
			t.Errorf("unifiedBookingStatus(%q,%v)=%q want %q", c.raw, c.hasDriver, got, c.want)
		}
	}
}

func TestEveryUnifiedValueIsFilterable(t *testing.T) {
	for _, g := range bookingStatusGroups {
		if !validUnifiedStatuses[g.unified] {
			t.Errorf("unified status %q is produced but not accepted by the ?status= filter", g.unified)
		}
	}
	for alias, target := range bookingStatusAliases {
		if !validUnifiedStatuses[target] {
			t.Errorf("alias %q points at unknown status %q", alias, target)
		}
	}
}

func TestUnifiedStatusCaseSQLCoversAllRawStatuses(t *testing.T) {
	sql := bookingUnifiedStatusCase()
	for _, g := range bookingStatusGroups {
		for _, raw := range g.raw {
			if !strings.Contains(sql, "'"+raw+"'") {
				t.Errorf("generated CASE is missing raw status %q", raw)
			}
		}
	}
}

func TestBookingsFeedSQLPrunesTables(t *testing.T) {
	if s := bookingsFeedSQL("ride"); strings.Contains(s, "FROM orders") || strings.Contains(s, "FROM parcel_orders") || strings.Contains(s, "FROM service_bookings") {
		t.Error("ride feed must not touch orders/parcel_orders/service_bookings")
	}
	if s := bookingsFeedSQL("parcel"); strings.Contains(s, "FROM orders") || strings.Contains(s, "FROM ride_trips") || strings.Contains(s, "FROM service_bookings") {
		t.Error("parcel feed must not touch orders/ride_trips/service_bookings")
	}
	if s := bookingsFeedSQL("service"); strings.Contains(s, "FROM orders") || strings.Contains(s, "FROM ride_trips") || strings.Contains(s, "FROM parcel_orders") {
		t.Error("service feed must not touch orders/ride_trips/parcel_orders")
	}
	all := bookingsFeedSQL("all")
	for _, tbl := range []string{"FROM orders", "FROM ride_trips", "FROM parcel_orders", "FROM service_bookings"} {
		if !strings.Contains(all, tbl) {
			t.Errorf("all feed is missing %s", tbl)
		}
	}
}

func TestEscapeLike(t *testing.T) {
	if got := escapeLike(`a%b_c\d`); got != `a\%b\_c\\d` {
		t.Errorf("escapeLike = %q", got)
	}
}
