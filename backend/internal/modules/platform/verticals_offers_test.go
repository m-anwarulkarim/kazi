package platform

import (
	"testing"
)

func TestExtractVIPRowPrice(t *testing.T) {
	meta := map[string]interface{}{
		"vip_rows":      []interface{}{"A", "B"},
		"vip_price_bdt": float64(1200),
	}
	base := int64(50000) // 500 BDT

	// 1 regular + 2 VIP seats => 500 + 1200 + 1200 = 2900 BDT (290000 paisa)
	got := extractVIPRowPrice(meta, []string{"C1", "A1", "b3"}, base)
	want := int64(290000)
	if got != want {
		t.Fatalf("extractVIPRowPrice() = %d, want %d", got, want)
	}

	// No VIP metadata => standard per-seat price
	gotPlain := extractVIPRowPrice(map[string]interface{}{}, []string{"A1", "A2"}, base)
	if gotPlain != 100000 {
		t.Fatalf("extractVIPRowPrice(plain) = %d, want 100000", gotPlain)
	}
}

func TestVerticalDomainMappers(t *testing.T) {
	if got := mapHomeServiceType("laundry", "wash"); got != "laundry" {
		t.Fatalf("expected laundry, got %s", got)
	}
	if got := mapHomeServiceType("beauty", "spa_massage"); got != "massage" {
		t.Fatalf("expected massage, got %s", got)
	}
	if got := mapHomeServiceType("home", "electrician"); got != "electrical" {
		t.Fatalf("expected electrical, got %s", got)
	}
	if got := mapEventType("movie"); got != "movie" {
		t.Fatalf("expected movie, got %s", got)
	}
	if got := mapEventType("unknown"); got != "concert" {
		t.Fatalf("expected concert fallback, got %s", got)
	}
	if got := mapTransportType("metro"); got != "metro" {
		t.Fatalf("expected metro, got %s", got)
	}
	if got := mapTravelType("flight"); got != "flight" {
		t.Fatalf("expected flight, got %s", got)
	}
	if got := mapTelehealthMode("audio"); got != "audio" {
		t.Fatalf("expected audio, got %s", got)
	}
	if got := mapDomainStatus("telehealth_sessions", "confirmed"); got != "scheduled" {
		t.Fatalf("expected scheduled, got %s", got)
	}
	if got := mapDomainStatus("event_tickets", "completed"); got != "used" {
		t.Fatalf("expected used, got %s", got)
	}
}

func TestGenerateShortVerticalCodeUniqueness(t *testing.T) {
	c1 := generateShortVerticalCode("KAZI-EVT")
	c2 := generateShortVerticalCode("KAZI-EVT")
	if c1 == "" || c2 == "" || c1 == c2 {
		t.Fatalf("expected unique non-empty codes, got %q and %q", c1, c2)
	}
}
