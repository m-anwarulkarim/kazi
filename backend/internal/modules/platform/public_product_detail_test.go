package platform

import (
	"testing"

	"github.com/google/uuid"
)

func TestMinorToMajor(t *testing.T) {
	if got := MinorToMajor(995); got != 9.95 {
		t.Fatalf("expected 9.95, got %v", got)
	}
	if got := MinorToMajor(25000); got != 250 {
		t.Fatalf("expected 250, got %v", got)
	}
	if got := MinorToMajor(0); got != 0 {
		t.Fatalf("expected 0, got %v", got)
	}
}

func TestComputeDiscountPct(t *testing.T) {
	if got := ComputeDiscountPct(8000, 10000); got != 20 {
		t.Fatalf("expected 20%%, got %d", got)
	}
	if got := ComputeDiscountPct(10000, 10000); got != 0 {
		t.Fatalf("expected 0%% when equal, got %d", got)
	}
	if got := ComputeDiscountPct(12000, 10000); got != 0 {
		t.Fatalf("expected 0%% when price > compare, got %d", got)
	}
}

func TestIsFoodRestaurantVertical(t *testing.T) {
	foodCases := []string{"food", "food_delivery", "restaurant", "restaurants", "dine-in", "bakery-cafe", "cloud_kitchen", "RESTAURANT"}
	for _, tc := range foodCases {
		if !IsFoodRestaurantVertical(tc, "") {
			t.Fatalf("expected %q to be classified as food restaurant vertical", tc)
		}
	}
	nonFoodCases := []string{"pharmacy", "grocery", "retail", "electronics", "turbo_mart", ""}
	for _, tc := range nonFoodCases {
		if IsFoodRestaurantVertical(tc, "") {
			t.Fatalf("expected %q to be non-food vertical", tc)
		}
	}
}

func TestHasBlockedFoodMultiCheckout(t *testing.T) {
	restA := MerchantVerticalTuple{ID: uuid.New(), BusinessType: "restaurant", VerticalSlug: "food_delivery"}
	restB := MerchantVerticalTuple{ID: uuid.New(), BusinessType: "cloud_kitchen"}
	pharm := MerchantVerticalTuple{ID: uuid.New(), BusinessType: "pharmacy", VerticalSlug: "pharmacy_health"}
	groc := MerchantVerticalTuple{ID: uuid.New(), BusinessType: "grocery_mart", ServiceSlug: "grocery"}

	if !HasBlockedFoodMultiCheckout([]MerchantVerticalTuple{restA, restB}) {
		t.Fatal("expected Restaurant+Restaurant multi-checkout to be blocked")
	}
	if !HasBlockedFoodMultiCheckout([]MerchantVerticalTuple{restA, pharm}) {
		t.Fatal("expected Restaurant+Pharmacy multi-checkout to be blocked")
	}
	if HasBlockedFoodMultiCheckout([]MerchantVerticalTuple{pharm, groc}) {
		t.Fatal("expected Pharmacy+Grocery multi-checkout to be allowed")
	}
	if HasBlockedFoodMultiCheckout([]MerchantVerticalTuple{restA}) {
		t.Fatal("expected single restaurant checkout to be allowed")
	}
}

func TestRelatedRailsLimits(t *testing.T) {
	moreFood, simFood := RelatedRailsLimits(true)
	if moreFood != 12 || simFood != 0 {
		t.Fatalf("expected food limits (12, 0), got (%d, %d)", moreFood, simFood)
	}
	moreShop, simShop := RelatedRailsLimits(false)
	if moreShop != 8 || simShop != 8 {
		t.Fatalf("expected non-food limits (8, 8), got (%d, %d)", moreShop, simShop)
	}
}

func TestApplyPinnedAndFeaturedPriority(t *testing.T) {
	idRegular := uuid.New()
	idFeat2 := uuid.New()
	idFeat1 := uuid.New()
	idPin2 := uuid.New()
	idPin1 := uuid.New()

	input := []homeProduct{
		{ID: idRegular, Name: "Regular"},
		{ID: idFeat2, Name: "Featured 2"},
		{ID: idPin2, Name: "Pinned 2"},
		{ID: idFeat1, Name: "Featured 1"},
		{ID: idPin1, Name: "Pinned 1"},
	}

	pinned := []uuid.UUID{idPin1, idPin2}
	featured := map[uuid.UUID]int{idFeat1: 1, idFeat2: 5}

	got := ApplyPinnedAndFeaturedPriority(input, pinned, featured)
	want := []uuid.UUID{idPin1, idPin2, idFeat1, idFeat2, idRegular}
	for i := range want {
		if got[i].ID != want[i] {
			t.Fatalf("pos %d: expected %s, got %s (%s)", i, want[i], got[i].ID, got[i].Name)
		}
	}
}
