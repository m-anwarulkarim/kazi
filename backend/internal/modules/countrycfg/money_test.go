package countrycfg

import "testing"

func TestFormatMinor(t *testing.T) {
	cases := []struct {
		minor int64
		cur   string
		want  string
	}{
		{1250, "GBP", "£12.50"}, {12000, "BDT", "৳120.00"}, {5, "GBP", "£0.05"}, {0, "gbp", "£0.00"},
		{-1999, "BDT", "-৳19.99"}, {100, "JPY", "JPY1.00"},
	}
	for _, c := range cases {
		if got := FormatMinor(c.minor, c.cur); got != c.want {
			t.Errorf("FormatMinor(%d,%s)=%q want %q", c.minor, c.cur, got, c.want)
		}
	}
}

func TestAddMinorRefusesMixedCurrency(t *testing.T) {
	if _, err := AddMinor(100, "GBP", 100, "BDT"); err == nil {
		t.Fatal("must refuse GBP+BDT")
	}
	if v, err := AddMinor(100, "gbp", 250, " GBP "); err != nil || v != 350 {
		t.Fatalf("got %d %v", v, err)
	}
}
