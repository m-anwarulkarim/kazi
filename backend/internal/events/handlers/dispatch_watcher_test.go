package handlers

import (
	"os"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestEscalationLevel(t *testing.T) {
	after := 10 * time.Minute
	cases := []struct {
		age  time.Duration
		want int
	}{
		{5 * time.Minute, 0},
		{10 * time.Minute, 0},
		{11 * time.Minute, 0},
		{40 * time.Minute, 1}, // 30 min past the threshold => first escalation
		{71 * time.Minute, 2},
		{300 * time.Minute, dispatchMaxEscalations},
	}
	for _, c := range cases {
		if got := escalationLevel(c.age, after); got != c.want {
			t.Errorf("escalationLevel(%v)=%d want %d", c.age, got, c.want)
		}
	}
}

func TestDispatchAlertLink(t *testing.T) {
	if got := dispatchAlertLink("rides", "RID-AB12CD34"); got != "/admin/dispatch?tab=rides&q=RID-AB12CD34" {
		t.Errorf("got %q", got)
	}
	if got := dispatchAlertLink("orders", "ORD 1&x"); got != "/admin/dispatch?tab=orders&q=ORD+1%26x" {
		t.Errorf("got %q", got)
	}
	if got := dispatchAlertLink("parcels", ""); got != "/admin/dispatch?tab=parcels" {
		t.Errorf("got %q", got)
	}
}

func TestBilingualParts(t *testing.T) {
	if bnPart("খাবার অর্ডার | Food order") != "খাবার অর্ডার" || enPart("খাবার অর্ডার | Food order") != "Food order" {
		t.Error("bilingual split failed")
	}
	if enPart("only") != "only" {
		t.Error("single-language fallback failed")
	}
}

func TestRulesCoverOnTheWayAndSkipPickupOrders(t *testing.T) {
	w := NewDispatchWatcher(nil, nil, nil, nil)
	var delivery, unassigned string
	for _, r := range w.rules() {
		switch r.kind {
		case "order:stuck_delivery":
			delivery = r.query
		case "order:unassigned":
			unassigned = r.query
		}
	}
	if !containsAll(delivery, "'on_the_way'", "'picked_up'") {
		t.Error("stuck_delivery must include on_the_way")
	}
	if !containsAll(unassigned, "order_type", "'delivery'") {
		t.Error("unassigned rule must exclude pickup/dine-in orders")
	}
}

func containsAll(s string, subs ...string) bool {
	for _, sub := range subs {
		found := false
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// Runs every rule's SQL against a real schema (set DISPATCH_TEST_DSN) so a typo in a query is caught.
func TestRulesQueriesRunAgainstPostgres(t *testing.T) {
	dsn := os.Getenv("DISPATCH_TEST_DSN")
	if dsn == "" {
		t.Skip("DISPATCH_TEST_DSN not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	w := NewDispatchWatcher(db, nil, nil, nil)
	for _, r := range w.rules() {
		var rows []stuckRow
		if err := db.Raw(r.query, 0.0).Scan(&rows).Error; err != nil {
			t.Errorf("rule %s query failed: %v", r.kind, err)
			continue
		}
		t.Logf("rule %-22s -> %d stuck row(s)", r.kind, len(rows))
	}
}
