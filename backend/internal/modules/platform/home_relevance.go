package platform

import (
	"context"
	"encoding/json"
	"strings"
)

// Which stores are relevant on a service page.
//
// A customer who opens Food should be recommended places that sell ready meals: restaurants and takeaways
// first, then other stores (super stores, corner shops...) that really have prepared food. The same idea
// applies to Pharmacy: pharmacies first, then stores that stock medicine. Nothing here is guessed from a store's
// name: a store of a "secondary" type only counts when the product itself carries the signal (a prep time
// for ready meals, a medicine-like category for medicine).
//
// The defaults can be changed by an admin with system_settings key home.relevance.<service>, for example
//   {"primary":["restaurant","cloud_kitchen"],"secondary":["retail","grocery_mart"]}
// Types are business-type base types (the admin's own types roll up to them).

type relevanceRule struct {
	Primary   []string `json:"primary"`
	Secondary []string `json:"secondary"`
	// signal is the SQL that says a product of a secondary store belongs to this service
	signal string
}

const (
	signalReadyMeal = `COALESCE(p.prep_time_min, 0) > 0`
	signalMedicine  = `EXISTS (SELECT 1 FROM product_categories pc WHERE pc.id = p.category_id AND pc.name ~* '(medic|pharma|tablet|capsule|syrup|ointment|ওষুধ|ঔষধ)')`
	// the SQL expression for a store's base type; stores with no type are treated as restaurants (as the rest of the app does)
	baseTypeExpr = `COALESCE(NULLIF(bt.base_type, ''), m.business_type, 'restaurant')`
)

var defaultRelevance = map[string]relevanceRule{
	"food": {
		Primary:   []string{"restaurant", "cloud_kitchen", "takeaway", "cafe"},
		Secondary: []string{"retail", "grocery_mart", "grocery", "mart", "convenience", "super_store", "pound_store", "corner_shop"},
		signal:    signalReadyMeal,
	},
	"pharmacy": {
		Primary:   []string{"pharmacy"},
		Secondary: []string{"retail", "grocery_mart", "grocery", "mart", "convenience", "super_store", "pound_store", "corner_shop"},
		signal:    signalMedicine,
	},
}

// relevanceFor returns the rule for a service, with the admin override applied. ok is false for unknown services.
func (h *Handler) relevanceFor(ctx context.Context, service string) (relevanceRule, bool) {
	service = strings.ToLower(strings.TrimSpace(service))
	rule, ok := defaultRelevance[service]
	if !ok {
		return relevanceRule{}, false
	}
	if raw := h.deliverySetting(ctx, "home.relevance."+service); raw != "" {
		var custom struct {
			Primary   []string `json:"primary"`
			Secondary []string `json:"secondary"`
		}
		if json.Unmarshal([]byte(raw), &custom) == nil && len(custom.Primary) > 0 {
			rule.Primary = lowerAll(custom.Primary)
			rule.Secondary = lowerAll(custom.Secondary)
		}
	}
	return rule, true
}

func lowerAll(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		if t := strings.ToLower(strings.TrimSpace(s)); t != "" && len(t) <= 50 {
			out = append(out, t)
		}
	}
	return out
}

// cond is the WHERE fragment (with its arguments) that keeps only products relevant to the service.
// The query must join business_types as bt.
func (r relevanceRule) cond() (string, []interface{}) {
	if len(r.Secondary) == 0 {
		return `(` + baseTypeExpr + ` IN ?)`, []interface{}{r.Primary}
	}
	return `(` + baseTypeExpr + ` IN ? OR (` + baseTypeExpr + ` IN ? AND ` + r.signal + `))`, []interface{}{r.Primary, r.Secondary}
}

func (r relevanceRule) isPrimary(baseType string) bool {
	baseType = strings.ToLower(baseType)
	for _, p := range r.Primary {
		if p == baseType {
			return true
		}
	}
	return false
}
