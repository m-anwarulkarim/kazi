package order

import (
	"net/url"
	"strings"
	"testing"
)

func TestParseGroupListFilter(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		f := parseGroupListFilter(url.Values{})
		if f.Page != 1 || f.Limit != 20 || f.Status != "" || f.From != nil || f.To != nil {
			t.Fatalf("unexpected defaults: %+v", f)
		}
	})

	t.Run("limit is capped so one request cannot pull everything", func(t *testing.T) {
		if f := parseGroupListFilter(url.Values{"limit": {"100000"}}); f.Limit != groupListMaxLimit {
			t.Errorf("limit=%d", f.Limit)
		}
		if f := parseGroupListFilter(url.Values{"limit": {"-5"}, "page": {"-1"}}); f.Limit != 20 || f.Page != 1 {
			t.Errorf("limit=%d page=%d", f.Limit, f.Page)
		}
	})

	t.Run("only known values are accepted", func(t *testing.T) {
		f := parseGroupListFilter(url.Values{"status": {"open'; DROP"}, "split": {"nope"}, "order_type": {"x"}})
		if f.Status != "" || f.Split != "" || f.OrderType != "" {
			t.Errorf("unknown values must be ignored: %+v", f)
		}
		f = parseGroupListFilter(url.Values{"status": {"submitted"}, "split": {"per_item"}, "order_type": {"pickup"}})
		if f.Status != "submitted" || f.Split != "per_item" || f.OrderType != "pickup" {
			t.Errorf("known values lost: %+v", f)
		}
	})

	t.Run("dates and search", func(t *testing.T) {
		f := parseGroupListFilter(url.Values{"from": {"2026-12-01T00:00:00+06:00"}, "to": {"bad"}, "search": {"  " + strings.Repeat("a", 200) + " "}})
		if f.From == nil || f.To != nil {
			t.Errorf("from/to: %v %v", f.From, f.To)
		}
		if len([]rune(f.Search)) != groupSearchMax {
			t.Errorf("search length %d", len([]rune(f.Search)))
		}
	})
}

func TestEscapeLike(t *testing.T) {
	if got := escapeLike(`50%_off\`); got != `50\%\_off\\` {
		t.Errorf("got %q", got)
	}
}
