package order

import "testing"

func TestCheckClaimStatusChange(t *testing.T) {
	cases := []struct {
		current, next string
		ok            bool
	}{
		{"pending", "rejected", true},
		{"pending", "approved", false}, // would mark approved without crediting
		{"approved", "rejected", false},
		{"rejected", "rejected", false},
		{"pending", "anything", false},
	}
	for _, c := range cases {
		if err := checkClaimStatusChange(c.current, c.next); (err == nil) != c.ok {
			t.Errorf("%s -> %s: err = %v, want ok = %v", c.current, c.next, err, c.ok)
		}
	}
}
