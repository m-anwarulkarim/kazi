package restaurant

import (
	"testing"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/kyc"
)

func TestKYCResolverMergePrecedence(t *testing.T) {
	gbID := uuid.New()
	bdID := uuid.New()

	candidates := []kyc.Template{
		{Code: "owner_id_proof", Name: "Global ID", CountryID: nil, Vertical: "all", IsRequired: true, SortOrder: 10, IsActive: true},
		{Code: "owner_id_proof", Name: "GB Passport/BRP", CountryID: &gbID, Vertical: "all", IsRequired: true, SortOrder: 10, IsActive: true},
		{Code: "drug_license", Name: "Global Pharma", CountryID: nil, Vertical: "pharmacy", IsRequired: true, SortOrder: 40, IsActive: true},
		{Code: "drug_license", Name: "GPhC Premises", CountryID: &gbID, Vertical: "pharmacy", IsRequired: true, SortOrder: 40, IsActive: true},
		{Code: "trade_license", Name: "BD Trade License", CountryID: &bdID, Vertical: "all", IsRequired: true, SortOrder: 20, IsActive: true},
		{Code: "uk_food_hygiene", Name: "FSA Hygiene", CountryID: &gbID, Vertical: "food", IsRequired: true, SortOrder: 30, IsActive: true},
		{Code: "inactive_doc", Name: "Inactive", CountryID: &gbID, Vertical: "all", IsRequired: true, SortOrder: 50, IsActive: false},
	}

	vSet := kyc.ExpandVerticalSet([]string{"pharmacy"})
	merged := kyc.MergeTemplates(candidates, &gbID, vSet)

	if len(merged) != 2 {
		t.Fatalf("expected 2 merged templates for GB pharmacy, got %d: %+v", len(merged), merged)
	}
	if merged[0].Code != "owner_id_proof" || merged[0].Name != "GB Passport/BRP" {
		t.Errorf("expected GB country override for owner_id_proof, got %+v", merged[0])
	}
	if merged[1].Code != "drug_license" || merged[1].Name != "GPhC Premises" {
		t.Errorf("expected GB+pharmacy override for drug_license, got %+v", merged[1])
	}
}

func TestKYCValidDocCode(t *testing.T) {
	valid := []string{"trade_license", "uk_gphc_license", "drug_license", "owner_id_proof", "fsa_2026"}
	for _, code := range valid {
		if !kyc.IsValidDocCode(code) {
			t.Errorf("expected %q to be valid doc code", code)
		}
	}
	invalid := []string{"", "a", "bad-code", "has space", "../etc/passwd", "SELECT *"}
	for _, code := range invalid {
		if kyc.IsValidDocCode(code) {
			t.Errorf("expected %q to be rejected as invalid doc code", code)
		}
	}
}

func TestKYCComputeMissingRequiredDocs(t *testing.T) {
	templates := []kyc.Template{
		{Code: "owner_id_proof", IsRequired: true, RequiresFile: true, RequiresNumber: false},
		{Code: "uk_gphc_license", IsRequired: true, RequiresFile: true, RequiresNumber: true},
		{Code: "uk_premises_alcohol", IsRequired: false, RequiresFile: true, RequiresNumber: true},
	}

	// Satisfies owner_id_proof via legacy nid_front, but misses uk_gphc_license number
	legacy := map[string]string{"nid_front": "https://kaziai.tech/uploads/kyc/id.jpg"}
	structured := []kyc.MerchantDocument{
		{DocCode: "uk_gphc_license", FileURL: "https://kaziai.tech/uploads/kyc/gphc.pdf", DocumentNumber: ""},
	}
	missing := kyc.ComputeMissingRequiredDocs(templates, legacy, structured)
	if len(missing) != 1 || missing[0] != "uk_gphc_license" {
		t.Fatalf("expected only uk_gphc_license missing, got %v", missing)
	}

	// Once document_number is provided, zero missing docs (optional alcohol license stays optional)
	structured[0].DocumentNumber = "GPHC-901234"
	missing = kyc.ComputeMissingRequiredDocs(templates, legacy, structured)
	if len(missing) != 0 {
		t.Fatalf("expected 0 missing docs, got %v", missing)
	}
}
