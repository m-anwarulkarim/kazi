package platform

import "testing"

func TestTruncateRunes(t *testing.T) {
	cases := []struct {
		name string
		in   string
		max  int
		want string
	}{
		{"short string untouched", "abc", 5, "abc"},
		{"exact length untouched", "abcde", 5, "abcde"},
		{"ascii truncated", "abcdefg", 3, "abc"},
		{"bengali counted by rune not byte", "বাংলাদেশ", 4, "বাংল"},
		{"empty", "", 3, ""},
	}
	for _, c := range cases {
		if got := truncateRunes(c.in, c.max); got != c.want {
			t.Errorf("%s: truncateRunes(%q,%d) = %q, want %q", c.name, c.in, c.max, got, c.want)
		}
	}
}

func TestDefaultDeliveryVehiclesAreDispatchable(t *testing.T) {
	seen := map[string]bool{}
	for _, v := range defaultDeliveryVehicles {
		if v.Key != "bike" && v.Key != "car" {
			t.Errorf("vehicle %q is not a rider family the dispatcher understands", v.Key)
		}
		if v.Multiplier <= 0 {
			t.Errorf("vehicle %q has a non-positive multiplier", v.Key)
		}
		seen[v.Key] = true
	}
	if !seen["bike"] {
		t.Error("bike must stay available as the default vehicle")
	}
}

func TestDeliveryScheduleWindow(t *testing.T) {
	if deliveryScheduleMinLead <= 0 || deliveryScheduleMaxAhead <= deliveryScheduleMinLead {
		t.Errorf("schedule window is empty: min lead %v, max ahead %v", deliveryScheduleMinLead, deliveryScheduleMaxAhead)
	}
	if deliveryReleaseLead < deliveryScheduleMinLead {
		t.Errorf("release lead %v is shorter than the minimum schedule lead %v: a booking made at the minimum lead would be released late", deliveryReleaseLead, deliveryScheduleMinLead)
	}
}
