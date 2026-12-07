package order

import (
	"errors"
	"testing"
)

func TestCheckSharePayable(t *testing.T) {
	cases := []struct {
		name                      string
		group, split, orderStatus string
		host, paid                bool
		amount                    int64
		want                      error
	}{
		{"member pays", "submitted", "equal", "pending", false, false, 100, nil},
		{"per item", "submitted", "per_item", "delivered", false, false, 100, nil},
		{"host", "submitted", "equal", "pending", true, false, 100, ErrShareHost},
		{"twice", "submitted", "equal", "pending", false, true, 100, ErrSharePaid},
		{"one payer", "submitted", "single", "pending", false, false, 100, ErrShareNotSplit},
		{"not placed", "locked", "equal", "pending", false, false, 100, ErrShareNotOpen},
		{"cancelled order", "submitted", "equal", "cancelled", false, false, 100, ErrShareNotOpen},
		{"nothing owed", "submitted", "per_item", "pending", false, false, 0, ErrShareNothingDue},
	}
	for _, c := range cases {
		got := checkSharePayable(c.group, c.split, c.orderStatus, c.host, c.paid, c.amount)
		if !errors.Is(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
