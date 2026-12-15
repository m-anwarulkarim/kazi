package logistics

import (
	"context"
	"strings"
	"testing"
)

func TestGlobalGeocode_UKPostcodeAndStreetPatternDetection(t *testing.T) {
	// Verify UK postcode regex matches standalone and embedded postcodes regardless of spacing/case
	cases := []struct {
		input string
		want  bool
	}{
		{"RM3 7NX", true},
		{"rm37nx", true},
		{"11 Harkness Close, Romford, RM3 9NX", true},
		{"SW1A 1AA", true},
		{"Dhaka 1212", false},
	}
	for _, tc := range cases {
		got := ukPostcodeRe.MatchString(tc.input)
		if got != tc.want {
			t.Errorf("ukPostcodeRe.MatchString(%q) = %v, want %v", tc.input, got, tc.want)
		}
	}

	// Verify leading property number extraction preserves "11" and "Harkness Close, Romford"
	prefix, rest, _ := extractLeadingPropertyNumber("11 Harkness Close, Romford")
	if prefix != "11" || !strings.Contains(strings.ToLower(rest), "harkness close") {
		t.Errorf("extractLeadingPropertyNumber unexpected: prefix=%q rest=%q", prefix, rest)
	}

	// Verify BD postcode resolver works offline for curated postcodes
	svc := &logisticsService{}
	bd := svc.resolveBDPostcode(context.Background(), "1212", "en")
	if len(bd) == 0 || bd[0].Postcode != "1212" || bd[0].CountryCode != "BD" {
		t.Errorf("expected curated BD postcode 1212, got %+v", bd)
	}
}
