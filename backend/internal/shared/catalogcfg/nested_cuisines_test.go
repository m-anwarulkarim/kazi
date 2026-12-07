package catalogcfg

import "testing"

func TestParseBoolSetting(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"true", true},
		{`"true"`, true},
		{"TRUE", true},
		{"1", true},
		{"on", true},
		{"yes", true},
		{"false", false},
		{`"false"`, false},
		{"0", false},
		{"", false},
		{"off", false},
	}
	for _, c := range cases {
		if got := parseBoolSetting(c.in); got != c.want {
			t.Errorf("parseBoolSetting(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
