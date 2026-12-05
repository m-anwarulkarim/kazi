package restaurant

import "testing"

func TestNormalizeCountryOfOrigin(t *testing.T) {
	cases := []struct {
		in      string
		want    string // "" means nil
		wantErr bool
	}{
		{"bd", "BD", false}, {" GB ", "GB", false}, {"", "", false}, {"   ", "", false},
		{"BAN", "", true}, {"B", "", true}, {"B1", "", true}, {"বা", "", true},
	}
	for _, c := range cases {
		got, err := normalizeCountryOfOrigin(c.in)
		if (err != nil) != c.wantErr {
			t.Errorf("%q: err=%v wantErr=%v", c.in, err, c.wantErr)
			continue
		}
		if c.wantErr {
			continue
		}
		if (got == nil) != (c.want == "") || (got != nil && *got != c.want) {
			t.Errorf("%q: got %v want %q", c.in, got, c.want)
		}
	}
}
