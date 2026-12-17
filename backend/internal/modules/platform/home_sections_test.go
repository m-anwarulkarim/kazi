package platform

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func store(name, typ string, rating float64, dist float64, userOrders int64) homeStore {
	d := dist
	return homeStore{ID: uuid.New(), Name: name, BusinessTyp: typ, RatingAvg: rating, RatingCount: 50, DistanceKm: &d, UserOrders: userOrders}
}

func TestHomeRecommendNewCustomerSeesEveryType(t *testing.T) {
	cands := []homeStore{
		store("r1", "restaurant", 4.8, 1, 0), store("r2", "restaurant", 4.5, 2, 0), store("r3", "restaurant", 4.0, 3, 0),
		store("p1", "pharmacy", 4.2, 1, 0),
		store("g1", "grocery_mart", 4.6, 2, 0), store("g2", "grocery_mart", 4.1, 1, 0),
	}
	out := homeRecommend(cands, 15, 12)
	seen := map[string]int{}
	for _, s := range out {
		seen[s.BusinessTyp]++
		if s.Reason != "top_nearby" {
			t.Errorf("%s: new customer reason = %q, want top_nearby", s.Name, s.Reason)
		}
	}
	for _, typ := range []string{"restaurant", "pharmacy", "grocery_mart"} {
		if seen[typ] == 0 {
			t.Errorf("type %s missing from a new customer's recommendations", typ)
		}
	}
	if seen["restaurant"] > 2 {
		t.Errorf("new customers get at most 2 per type, got %d restaurants", seen["restaurant"])
	}
}

func TestHomeRecommendKnownCustomerOrdersByAffinityAndRepeat(t *testing.T) {
	cands := []homeStore{
		store("food-fav", "restaurant", 3.9, 4, 6), store("food-top", "restaurant", 4.9, 1, 0),
		store("pharm", "pharmacy", 4.7, 1, 1),
		store("mart", "grocery_mart", 4.9, 1, 0),
	}
	out := homeRecommend(cands, 15, 12)
	if len(out) == 0 || out[0].BusinessTyp != "restaurant" {
		t.Fatalf("most-ordered type must come first, got %+v", out)
	}
	if out[0].Name != "food-fav" || out[0].Reason != "reorder" {
		t.Errorf("a repeat store should lead its type, got %s (%s)", out[0].Name, out[0].Reason)
	}
}

func TestHomeRecommendRespectsLimit(t *testing.T) {
	var cands []homeStore
	for i := 0; i < 30; i++ {
		cands = append(cands, store("s", "restaurant", 4, float64(i%10), 0))
	}
	if got := len(homeRecommend(cands, 15, 5)); got > 5 {
		t.Errorf("limit exceeded: %d", got)
	}
}

func TestValidateHomeConfig(t *testing.T) {
	cases := []struct {
		name, typ, cfg string
		ok             bool
	}{
		{"recommended default", "recommended", `{"limit":12}`, true},
		{"limit too high", "trending", `{"limit":500}`, false},
		{"limit not a whole number", "popular", `{"limit":6.5}`, false},
		{"category needs a business type", "category_stores", `{"limit":8}`, false},
		{"category ok", "category_stores", `{"business_type":"pharmacy","limit":8,"href":"/pharmacy"}`, true},
		{"ad slot bad placement", "ad_slot", `{"placement":"popup","limit":2}`, false},
		{"ad slot ok", "ad_slot", `{"placement":"banner","limit":3}`, true},
		{"external href rejected", "collection_teaser", `{"href":"https://evil.example"}`, false},
		{"protocol-relative href rejected", "collection_teaser", `{"href":"//evil.example"}`, false},
		{"scope global ok", "trending", `{"scope":"global","limit":12}`, true},
		{"scope collection ok", "recommended", `{"scope":"collection"}`, true},
		{"unknown scope rejected", "popular", `{"scope":"nearby"}`, false},
		{"not an object", "services", `[1,2]`, false},
		{"empty is fine for services", "services", ``, true},
	}
	for _, c := range cases {
		_, msg := validateHomeConfig(c.typ, json.RawMessage(c.cfg))
		if (msg == "") != c.ok {
			t.Errorf("%s: ok=%v but message=%q", c.name, c.ok, msg)
		}
	}
}

func TestHomeSectionKeyPattern(t *testing.T) {
	for key, want := range map[string]bool{"food-near-you": true, "ad_home_3": true, "A": false, "bad key": false, "-lead": false, "": false} {
		if got := homeSectionKeyRe.MatchString(key); got != want {
			t.Errorf("key %q valid=%v, want %v", key, got, want)
		}
	}
}

func TestHomeLimitPerMerchantKeepsStoresBalanced(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	var list []homeProduct
	for i := 0; i < 10; i++ {
		list = append(list, homeProduct{ID: uuid.New(), MerchantID: a})
	}
	list = append(list, homeProduct{ID: uuid.New(), MerchantID: b})
	out := homeLimitPerMerchant(list, 4, 12)
	perStore := map[uuid.UUID]int{}
	for _, p := range out {
		perStore[p.MerchantID]++
	}
	if perStore[a] != 4 || perStore[b] != 1 {
		t.Errorf("want 4 from the busy store and 1 from the other, got %d and %d", perStore[a], perStore[b])
	}
	if got := len(homeLimitPerMerchant(list, 4, 3)); got != 3 {
		t.Errorf("limit not honoured: %d", got)
	}
}

func TestHomeDefaultLayoutOrderAndScopes(t *testing.T) {
	last := 0
	seen := map[string]bool{}
	scopeOf := func(cfg string) string {
		var c struct {
			Scope string `json:"scope"`
		}
		_ = json.Unmarshal([]byte(cfg), &c)
		if c.Scope == "" {
			return "local"
		}
		return c.Scope
	}
	rank := map[string]int{"local": 0, "global": 1, "collection": 2}
	part := 0
	for _, r := range homeDefaultLayout {
		if seen[r.key] {
			t.Errorf("duplicate key %s", r.key)
		}
		seen[r.key] = true
		if r.order <= last {
			t.Errorf("%s: order %d must increase (previous %d)", r.key, r.order, last)
		}
		last = r.order
		if !homeSectionTypes[r.typ] {
			t.Errorf("%s: unknown type %s", r.key, r.typ)
		}
		if _, msg := validateHomeConfig(r.typ, json.RawMessage(r.cfg)); msg != "" {
			t.Errorf("%s: default config invalid: %s", r.key, msg)
		}
		switch r.typ {
		case "recommended", "trending", "popular", "category_stores":
			if rk := rank[scopeOf(r.cfg)]; rk < part {
				t.Errorf("%s: a %s rail appears after a later part started", r.key, scopeOf(r.cfg))
			} else {
				part = rk
			}
		}
	}
	if !seen["global-popular"] {
		t.Error("the global-popular marker row must exist: seedHomeLayout relies on it")
	}
}

func TestHomeBusinessTypeCondBindsOnePlaceholderPerArg(t *testing.T) {
	cond, args := homeBusinessTypeCond("m.business_type", "retail")
	if got := strings.Count(cond, "?"); got != len(args) {
		t.Fatalf("%d placeholders but %d args", got, len(args))
	}
	for _, a := range args {
		if a != "retail" {
			t.Errorf("unexpected arg %v", a)
		}
	}
	if !strings.Contains(cond, "base_type") || !strings.Contains(cond, "parent_id") {
		t.Error("a service page must also match its base type and child types")
	}
}

func TestHomeConfigCardsAndReorder(t *testing.T) {
	cases := []struct {
		name, typ, cfg string
		wantErr        bool
	}{
		{"products as cards", "recommended", `{"scope":"local","cards":"products","limit":12}`, false},
		{"stores as cards", "trending", `{"cards":"stores"}`, false},
		{"unknown card kind", "popular", `{"cards":"banners"}`, true},
		{"card kind is not a string", "category_stores", `{"business_type":"restaurant","cards":3}`, true},
		{"reorder with a limit", "reorder", `{"limit":12}`, false},
		{"reorder with defaults", "reorder", `{}`, false},
		{"reorder limit too low", "reorder", `{"limit":1}`, true},
		{"reorder limit too high", "reorder", `{"limit":99}`, true},
	}
	for _, c := range cases {
		_, msg := validateHomeConfig(c.typ, json.RawMessage(c.cfg))
		if (msg != "") != c.wantErr {
			t.Errorf("%s: error = %q, wantErr %v", c.name, msg, c.wantErr)
		}
	}
}

func TestHomeSectionTypesIncludeReorder(t *testing.T) {
	if !homeSectionTypes["reorder"] {
		t.Fatal("the admin must be able to create an Order again section")
	}
}
