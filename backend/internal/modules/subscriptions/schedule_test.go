package subscriptions

import (
	"testing"
	"time"
)

func TestNextDelivery(t *testing.T) {
	base := time.Date(2026, 1, 31, 10, 0, 0, 0, time.UTC)
	cases := map[string]time.Time{
		"daily":    base.AddDate(0, 0, 1),
		"weekly":   base.AddDate(0, 0, 7),
		"biweekly": base.AddDate(0, 0, 14),
		"monthly":  base.AddDate(0, 1, 0),
		"":         base.AddDate(0, 0, 1),
		" WEEKLY ": base.AddDate(0, 0, 7),
	}
	for freq, want := range cases {
		if got := NextDelivery(base, freq); !got.Equal(want) {
			t.Errorf("freq %q: got %v want %v", freq, got, want)
		}
	}
}

func TestBackoff(t *testing.T) {
	if Backoff(1) >= Backoff(2) || Backoff(2) >= Backoff(3) || Backoff(9) != Backoff(3) {
		t.Fatal("backoff must grow and then cap")
	}
}

func TestIsSkipped(t *testing.T) {
	dhaka := time.FixedZone("BST", 6*3600)
	// 20:00 UTC on 4 Jan is 02:00 on 5 Jan in Dhaka.
	at := time.Date(2026, 1, 4, 20, 0, 0, 0, time.UTC)
	if !IsSkipped([]byte(`["2026-01-05"]`), at, dhaka) {
		t.Error("should be skipped in local date")
	}
	if IsSkipped([]byte(`["2026-01-04"]`), at, dhaka) {
		t.Error("UTC date must not be used")
	}
	if IsSkipped(nil, at, dhaka) || IsSkipped([]byte(`not json`), at, dhaka) {
		t.Error("bad or empty input is not skipped")
	}
}

func TestConflicts(t *testing.T) {
	got := Conflicts([]string{"Peanut", " milk ", "peanut"}, []string{"PEANUT", "egg"})
	if len(got) != 1 || got[0] != "peanut" {
		t.Fatalf("got %v", got)
	}
	if len(Conflicts(nil, []string{"x"})) != 0 || len(Conflicts([]string{"x"}, nil)) != 0 {
		t.Fatal("empty side means no conflict")
	}
}
