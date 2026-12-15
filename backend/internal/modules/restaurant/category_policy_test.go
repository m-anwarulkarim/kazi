package restaurant

import (
	"testing"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

func TestCategoryRootProtection_EditVsDelete(t *testing.T) {
	adminRoot := &models.ProductCategory{
		ID:              uuid.New(),
		ParentID:        nil,
		CreatedByRole:   "admin",
		IsLockedByAdmin: true,
	}
	subID := uuid.New()
	merchantSub := &models.ProductCategory{
		ID:            uuid.New(),
		ParentID:      &subID,
		CreatedByRole: "merchant",
	}

	// 1. lock_both blocks both edit and delete on admin roots, but allows merchant subcategories
	polLockBoth := EffectiveMerchantCategoryPolicy{
		EffectiveMode:       "subcategories_only",
		Source:              "country",
		AdminRootProtection: "lock_both",
	}
	computeCategoryCapabilities(&polLockBoth)
	if canMerchantEditCategory(adminRoot, polLockBoth) {
		t.Fatalf("expected lock_both to block editing admin root")
	}
	if canMerchantDeleteCategory(adminRoot, polLockBoth) {
		t.Fatalf("expected lock_both to block deleting admin root")
	}
	if !canMerchantEditCategory(merchantSub, polLockBoth) || !canMerchantDeleteCategory(merchantSub, polLockBoth) {
		t.Fatalf("expected merchant subcategory to remain editable and deletable under lock_both")
	}
	if polLockBoth.CanEditAdminRoots || polLockBoth.CanDeleteAdminRoots {
		t.Fatalf("expected CanEditAdminRoots=false and CanDeleteAdminRoots=false under lock_both")
	}

	// 2. lock_delete_only allows editing admin roots while still blocking delete
	polDeleteOnly := EffectiveMerchantCategoryPolicy{
		EffectiveMode:       "subcategories_only",
		Source:              "country",
		AdminRootProtection: "lock_delete_only",
	}
	computeCategoryCapabilities(&polDeleteOnly)
	if !canMerchantEditCategory(adminRoot, polDeleteOnly) {
		t.Fatalf("expected lock_delete_only to ALLOW editing admin root")
	}
	if canMerchantDeleteCategory(adminRoot, polDeleteOnly) {
		t.Fatalf("expected lock_delete_only to BLOCK deleting admin root")
	}
	if !polDeleteOnly.CanEditAdminRoots || polDeleteOnly.CanDeleteAdminRoots {
		t.Fatalf("expected CanEditAdminRoots=true and CanDeleteAdminRoots=false under lock_delete_only")
	}

	// 3. unlocked allows both edit and delete (unless mode is read_only)
	polUnlocked := EffectiveMerchantCategoryPolicy{
		EffectiveMode:       "full_access",
		Source:              "country",
		AdminRootProtection: "unlocked",
	}
	computeCategoryCapabilities(&polUnlocked)
	if !canMerchantEditCategory(adminRoot, polUnlocked) || !canMerchantDeleteCategory(adminRoot, polUnlocked) {
		t.Fatalf("expected unlocked to allow both edit and delete on admin root")
	}
	if !polUnlocked.CanEditAdminRoots || !polUnlocked.CanDeleteAdminRoots {
		t.Fatalf("expected CanEditAdminRoots=true and CanDeleteAdminRoots=true under unlocked")
	}

	// 4. read_only always blocks both even if unlocked
	polReadOnly := EffectiveMerchantCategoryPolicy{
		EffectiveMode:       "read_only",
		Source:              "merchant_override",
		AdminRootProtection: "unlocked",
	}
	computeCategoryCapabilities(&polReadOnly)
	if canMerchantEditCategory(adminRoot, polReadOnly) || canMerchantDeleteCategory(merchantSub, polReadOnly) {
		t.Fatalf("expected read_only to block all edits and deletes")
	}
}
