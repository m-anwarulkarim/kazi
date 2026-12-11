package restaurant

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kazi/delivery-platform/internal/models"
)

func TestMerchantCategoryHasTaxonomyTypeField(t *testing.T) {
	mc := models.MerchantCategory{
		Name:         "Bangladeshi",
		Slug:         "bangladeshi",
		Vertical:     "food",
		TaxonomyType: "cuisine",
	}
	if mc.TaxonomyType != "cuisine" {
		t.Fatalf("expected TaxonomyType cuisine, got %q", mc.TaxonomyType)
	}
}

func TestTaxonomySeparationQueriesEnforceDiscriminator(t *testing.T) {
	checks := []struct {
		file    string
		mustHit []string
	}{
		{
			file: "master_category_sync.go",
			mustHit: []string{
				"COALESCE(mc.taxonomy_type, 'category') = 'category'",
			},
		},
		{
			file: "cuisine_features.go",
			mustHit: []string{
				"COALESCE(mc.taxonomy_type, 'category') = 'cuisine'",
				"COALESCE(taxonomy_type, 'category') = 'cuisine'",
				"One or more selected IDs are not valid cuisines",
			},
		},
		{
			file: "repository.go",
			mustHit: []string{
				"COALESCE(taxonomy_type, 'category') = 'category'",
				"JOIN merchant_category_map mcm ON mcm.merchant_id = merchants.id",
			},
		},
	}

	for _, c := range checks {
		raw, err := os.ReadFile(c.file)
		if err != nil {
			t.Fatalf("read %s: %v", c.file, err)
		}
		src := string(raw)
		for _, needle := range c.mustHit {
			if !strings.Contains(src, needle) {
				t.Fatalf("%s missing expected taxonomy guard %q", c.file, needle)
			}
		}
	}

	// Verify migration 000169 exists and enforces taxonomy_type separation + safe duplicate merge
	migPath := filepath.Join("..", "..", "..", "migrations", "000169_separate_categories_and_cuisines.up.sql")
	migBytes, err := os.ReadFile(migPath)
	if err != nil {
		t.Fatalf("read migration 000169: %v", err)
	}
	mig := string(migBytes)
	for _, needle := range []string{
		"ADD COLUMN IF NOT EXISTS taxonomy_type VARCHAR(20) NOT NULL DEFAULT 'category'",
		"CHECK (taxonomy_type IN ('category', 'cuisine'))",
		"'bangladeshi'",
		"ON CONFLICT DO NOTHING",
	} {
		if !strings.Contains(mig, needle) {
			t.Fatalf("migration 000169 missing expected clause %q", needle)
		}
	}
}
