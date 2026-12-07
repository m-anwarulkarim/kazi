package order

import "testing"

func TestCSVSafe(t *testing.T) {
	for in, want := range map[string]string{
		"Haq Plus":          "Haq Plus",
		"=HYPERLINK(\"x\")": "'=HYPERLINK(\"x\")",
		"+8801700":          "'+8801700",
		"-1":                "'-1",
		"@cmd":              "'@cmd",
		"":                  "",
	} {
		if got := csvSafe(in); got != want {
			t.Errorf("csvSafe(%q)=%q want %q", in, got, want)
		}
	}
}

func TestCanRemindPayment(t *testing.T) {
	cases := []struct {
		status, split string
		want          bool
	}{
		{"submitted", "equal", true},
		{"submitted", "per_item", true},
		{"submitted", "single", false},
		{"open", "equal", false},
		{"cancelled", "equal", false},
	}
	for _, c := range cases {
		if got := canRemindPayment(c.status, c.split); got != c.want {
			t.Errorf("canRemindPayment(%s,%s)=%v", c.status, c.split, got)
		}
	}
}
