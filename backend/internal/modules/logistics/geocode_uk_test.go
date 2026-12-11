package logistics

import "testing"

func TestUKPostcodeExtractionAndFallback(t *testing.T) {
	tests := []struct {
		query      string
		wantPC     string
		wantStreet string
	}{
		{"RM1 2DX", "RM1 2DX", ""},
		{"rm12dx", "rm12dx", ""},
		{"14 Richmond Road, Romford, RM1 2DX", "RM1 2DX", "14 Richmond Road, Romford"},
		{"14 Richmond Road, Romford", "", ""},
	}
	for _, tc := range tests {
		m := ukPostcodeRe.FindStringSubmatch(tc.query)
		gotPC := ""
		if len(m) > 1 {
			gotPC = m[1]
		}
		if gotPC != tc.wantPC {
			t.Errorf("query %q: got postcode %q, want %q", tc.query, gotPC, tc.wantPC)
		}
	}

	pcLoc := &GeocodeLocation{
		DisplayName: "RM1 2DX, St Alban's, Havering, London",
		City:        "Romford",
		Postcode:    "RM1 2DX",
		CountryCode: "GB",
		Lat:         51.57267,
		Lng:         0.187692,
	}
	fb := synthesizeUKPostcodeFallback("14 Richmond Road, Romford", pcLoc)
	if fb.DisplayName != "14 Richmond Road, Romford, RM1 2DX" {
		t.Errorf("unexpected fallback DisplayName: %q", fb.DisplayName)
	}
	if fb.Lat != 51.57267 || fb.Lng != 0.187692 {
		t.Errorf("unexpected fallback coords: (%v, %v)", fb.Lat, fb.Lng)
	}
}
