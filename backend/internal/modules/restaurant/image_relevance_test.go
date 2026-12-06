package restaurant

import "testing"

func TestImageSpecificTerms_dropsGenericWords(t *testing.T) {
	got := imageSpecificTerms([]string{"Bengali comfort food", "kacchi", "কাচ্চি", "dish"})
	has := map[string]bool{}
	for _, g := range got {
		has[g] = true
	}
	for _, bad := range []string{"food", "comfort", "bengali", "dish"} {
		if has[bad] {
			t.Errorf("generic word %q must not be a search term: %v", bad, got)
		}
	}
	if !has["kacchi"] || !has["কাচ্চি"] {
		t.Errorf("specific dish names must be kept: %v", got)
	}
}

func TestImageSpecificTerms_expandsSynonyms(t *testing.T) {
	got := imageSpecificTerms([]string{"biryani"})
	has := map[string]bool{}
	for _, g := range got {
		has[g] = true
	}
	if !has["বিরিয়ানি"] || !has["biriyani"] {
		t.Errorf("expected spelling variants of biryani, got %v", got)
	}
}

func TestImageSpecificTerms_onlyGenericGivesNothing(t *testing.T) {
	if got := imageSpecificTerms([]string{"food", "meal", "Indian cuisine"}); len(got) != 0 {
		t.Errorf("only generic words must give no terms, got %v", got)
	}
}

func TestRankProductsForImage_removesUnrelatedAndOrders(t *testing.T) {
	terms := imageSpecificTerms([]string{"kacchi", "mutton"})
	hits := []productSearchHit{
		{Name: "Royal Beef Burger", Description: "juicy"},
		{Name: "Mutton Kacchi Biryani", Description: ""},
		{Name: "Plain Mutton Curry"},
	}
	got := rankProductsForImage(hits, terms)
	if len(got) != 2 {
		t.Fatalf("expected 2 related hits, got %d: %+v", len(got), got)
	}
	if got[0].Name != "Mutton Kacchi Biryani" {
		t.Errorf("hit matching most terms must be first, got %q", got[0].Name)
	}
}

func TestRankProductsForImage_noTermsNoResults(t *testing.T) {
	if got := rankProductsForImage([]productSearchHit{{Name: "Anything"}}, nil); len(got) != 0 {
		t.Errorf("no specific terms must not return random hits, got %+v", got)
	}
}
