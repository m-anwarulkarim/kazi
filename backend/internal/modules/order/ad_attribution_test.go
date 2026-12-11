package order

import (
	"testing"
	"time"
)

func TestIsWithinAttributionWindow24h(t *testing.T) {
	click := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)

	if !IsWithinAttributionWindow(click, click.Add(30*time.Minute)) {
		t.Fatal("order 30m after click must be attributed")
	}
	if !IsWithinAttributionWindow(click, click.Add(24*time.Hour)) {
		t.Fatal("order exactly 24h after click must be attributed")
	}
	if IsWithinAttributionWindow(click, click.Add(24*time.Hour+time.Second)) {
		t.Fatal("order after 24h window must NOT be attributed")
	}
	if IsWithinAttributionWindow(click, click.Add(-time.Minute)) {
		t.Fatal("order before click must NOT be attributed")
	}
}
