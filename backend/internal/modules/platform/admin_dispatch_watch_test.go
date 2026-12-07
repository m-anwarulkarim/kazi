package platform

import "testing"

func TestDispatchWatchSignalsOnlyOnChange(t *testing.T) {
	var w dispatchWatch
	steps := []struct {
		fingerprint string
		want        bool
	}{
		{"1:10|0:0|0:0", false}, // baseline
		{"1:10|0:0|0:0", false},
		{"1:99|0:0|0:0", true},
		{"1:99|0:0|0:0", false},
	}
	for i, s := range steps {
		if got := w.changed(s.fingerprint); got != s.want {
			t.Errorf("step %d: changed(%q) = %v, want %v", i, s.fingerprint, got, s.want)
		}
	}
}
