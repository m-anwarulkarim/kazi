package restaurant

import (
	"sort"
	"strings"
)

// genericImageTerms are words an image-recognition model puts into its keyword list that describe
// the kind of picture rather than a specific dish. Searching for them matches almost everything,
// which is how an unrelated burger ended up under a photo of a Bengali rice dish.
var genericImageTerms = map[string]bool{
	"food": true, "foods": true, "dish": true, "dishes": true, "meal": true, "meals": true,
	"cuisine": true, "item": true, "items": true, "snack": true, "snacks": true,
	"drink": true, "drinks": true, "beverage": true, "beverages": true, "platter": true,
	"plate": true, "bowl": true, "comfort": true, "traditional": true, "authentic": true,
	"fresh": true, "hot": true, "cold": true, "delicious": true, "tasty": true, "spicy": true,
	"homemade": true, "style": true, "special": true, "popular": true, "lunch": true,
	"dinner": true, "breakfast": true, "grocery": true, "product": true, "products": true,
	"bengali": true, "bangladeshi": true, "indian": true, "asian": true, "south": true,
	// Packaging / container nouns that must never match unrelated food boxes / combos on their own
	"box": true, "boxes": true, "pack": true, "packet": true, "packets": true,
	"bottle": true, "bottles": true, "jar": true, "jars": true, "can": true, "cans": true,
	"tin": true, "bag": true, "bags": true, "pouch": true, "set": true, "sets": true,
	"kit": true, "kits": true, "combo": true, "combos": true, "piece": true, "pieces": true,
	"pcs": true, "pair": true, "tube": true, "strip": true, "strips": true,
	"tablet": true, "tablets": true, "capsule": true, "capsules": true,
	"device": true, "gadget": true, "electronics": true,
	"\u0996\u09be\u09ac\u09be\u09b0": true, "\u0996\u09be\u09a6\u09cd\u09af": true, "\u09aa\u09a6": true, "\u0986\u0987\u099f\u09c7\u09ae": true,
}

// imageSpecificTerms turns the model's keywords into the terms a product must actually contain:
// generic words are dropped, multi-word keywords are split, and known spelling variants
// (biryani / biriyani and Bangla script equivalents) are added so a Bangla-named product still matches.
func imageSpecificTerms(detected []string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(w string) {
		w = strings.ToLower(strings.Trim(strings.TrimSpace(w), ".,!?;:।\"'`()[]"))
		if len([]rune(w)) < 2 || seen[w] || searchStopWords[w] || genericImageTerms[w] {
			return
		}
		seen[w] = true
		out = append(out, w)
	}
	for _, kw := range detected {
		for _, word := range strings.Fields(kw) {
			add(word)
		}
	}
	// expand with synonyms after the base words are known, without growing while iterating
	base := append([]string(nil), out...)
	for _, w := range base {
		for _, syn := range dishSynonyms[w] {
			add(syn)
		}
	}
	return out
}

// rankProductsForImage keeps only products whose name, Bangla name or description contain at
// least one specific term, ordered by how many different terms they match (then by distance).
// With no specific terms nothing is returned: an image we could not identify must not be
// answered with random dishes.
func rankProductsForImage(hits []productSearchHit, terms []string) []productSearchHit {
	if len(terms) == 0 {
		return nil
	}
	type scored struct {
		hit   productSearchHit
		score int
	}
	var kept []scored
	for _, h := range hits {
		hay := strings.ToLower(h.Name + " " + h.NameBn + " " + h.Description)
		n := 0
		for _, t := range terms {
			if strings.Contains(hay, t) {
				n++
			}
		}
		if n > 0 {
			kept = append(kept, scored{h, n})
		}
	}
	sort.SliceStable(kept, func(i, j int) bool {
		if kept[i].score != kept[j].score {
			return kept[i].score > kept[j].score
		}
		return kept[i].hit.DistanceKm < kept[j].hit.DistanceKm
	})
	out := make([]productSearchHit, len(kept))
	for i, k := range kept {
		out[i] = k.hit
	}
	return out
}

// rankMerchantsForImage does the same for stores, matching the business name and description.
func rankMerchantsForImage(merchants []NearbyMerchant, terms []string) []NearbyMerchant {
	if len(terms) == 0 {
		return nil
	}
	var out []NearbyMerchant
	for _, m := range merchants {
		hay := strings.ToLower(m.BusinessName)
		if m.Description != nil {
			hay += " " + strings.ToLower(*m.Description)
		}
		for _, t := range terms {
			if strings.Contains(hay, t) {
				out = append(out, m)
				break
			}
		}
	}
	return out
}
