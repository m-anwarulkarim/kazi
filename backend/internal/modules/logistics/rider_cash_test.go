package logistics

import "testing"

func TestBuildCashStatus(t *testing.T) {
	cases := []struct {
		name        string
		held, limit int64
		level       string
		pct         int
		remaining   int64
	}{
		{"empty", 0, 300000, "ok", 0, 300000},
		{"below warn", 239999, 300000, "ok", 79, 60001},
		{"warn at 80pct", 240000, 300000, "warning", 80, 60000},
		{"just under limit", 299999, 300000, "warning", 99, 1},
		{"at limit blocks", 300000, 300000, "blocked", 100, 0},
		{"over limit blocks", 450000, 300000, "blocked", 100, 0},
		{"negative held clamps", -50, 300000, "ok", 0, 300000},
	}
	for _, c := range cases {
		got := buildCashStatus(c.held, c.limit)
		if got.CashLevel != c.level || got.CashUsedPct != c.pct || got.CashRemaining != c.remaining {
			t.Errorf("%s: got level=%s pct=%d remaining=%d, want %s/%d/%d",
				c.name, got.CashLevel, got.CashUsedPct, got.CashRemaining, c.level, c.pct, c.remaining)
		}
	}
}

func TestIsCashMethod(t *testing.T) {
	cod, cash, bk := "COD", " cash ", "bkash"
	if !isCashMethod(&cod) || !isCashMethod(&cash) || isCashMethod(&bk) || isCashMethod(nil) {
		t.Fatal("isCashMethod misclassified a payment method")
	}
}
