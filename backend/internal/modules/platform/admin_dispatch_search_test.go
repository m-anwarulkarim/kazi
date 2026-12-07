package platform

import (
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestDispatchCoreSearchTerm(t *testing.T) {
	cases := map[string]string{
		"  ORD-1042 ": "1042",
		"#77":         "77",
		"prc-KZ9":     "KZ9",
		"Rahim":       "Rahim",
		"   ":         "",
	}
	for in, want := range cases {
		if got := dispatchCoreSearchTerm(in); got != want {
			t.Errorf("dispatchCoreSearchTerm(%q) = %q, want %q", in, got, want)
		}
	}
	if got := len([]rune(dispatchCoreSearchTerm(strings.Repeat("ক", 200)))); got != 80 {
		t.Errorf("long term kept %d runes, want 80", got)
	}
}

// Every placeholder in a feed's SQL needs exactly one bound argument.
func TestDispatchCoreFeedArguments(t *testing.T) {
	areas := []dispatchArea{{}, {unknown: true}, {column: "z.id", id: uuid.New()}}
	for _, f := range dispatchCoreFeeds {
		for _, area := range areas {
			for _, search := range []string{"", "x"} {
				sql, args := f.query(search, area)
				if got := strings.Count(sql, "?"); got != len(args) {
					t.Errorf("%s search=%q area=%+v: %d placeholders, %d args", f.kind, search, area, got, len(args))
				}
			}
		}
	}
}

func TestDispatchStatsArguments(t *testing.T) {
	sql, args := dispatchCoreStatsQuery(dispatchArea{column: "z.city_id", id: uuid.New()})
	if got := strings.Count(sql, "?"); got != 3 || len(args) != 3 {
		t.Errorf("placeholders = %d, args = %d, want 3 and 3", got, len(args))
	}
}

func TestParseDispatchArea(t *testing.T) {
	zone, city := uuid.New(), uuid.New()
	got, err := parseDispatchArea(url.Values{"zone": {zone.String()}, "city": {city.String()}})
	if err != nil || got.column != "z.id" || got.id != zone {
		t.Errorf("narrowest area should win: %+v, %v", got, err)
	}
	if _, err := parseDispatchArea(url.Values{"city": {"1 OR 1=1"}}); err == nil {
		t.Error("a malformed id must be rejected")
	}
	if got, err := parseDispatchArea(url.Values{}); err != nil || got.column != "" || got.unknown || got.limited {
		t.Errorf("no filter expected: %+v, %v", got, err)
	}
}
