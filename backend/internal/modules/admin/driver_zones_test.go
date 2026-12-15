package admin

import (
	"testing"

	"github.com/google/uuid"
)

func TestDriverZonesNormalization(t *testing.T) {
	z1 := uuid.New()
	z2 := uuid.New()
	z3 := uuid.New()

	t.Run("deduplicates preserving order and respects explicit primary", func(t *testing.T) {
		ids, primary, err := normalizeDriverZonesInput(
			[]string{z1.String(), "  " + z2.String() + " ", z1.String(), "", z3.String()},
			z2.String(),
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(ids) != 3 {
			t.Fatalf("expected 3 deduplicated zones, got %d", len(ids))
		}
		if ids[0] != z1 || ids[1] != z2 || ids[2] != z3 {
			t.Fatalf("unexpected order: %v", ids)
		}
		if primary == nil || *primary != z2 {
			t.Fatalf("expected primary %s, got %v", z2, primary)
		}
	})

	t.Run("falls back to first zone when primary is omitted or removed", func(t *testing.T) {
		ids, primary, err := normalizeDriverZonesInput(
			[]string{z2.String(), z3.String()},
			z1.String(), // removed primary
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(ids) != 2 {
			t.Fatalf("expected 2 zones, got %d", len(ids))
		}
		if primary == nil || *primary != z2 {
			t.Fatalf("expected promoted primary %s, got %v", z2, primary)
		}

		_, primaryOmitted, err := normalizeDriverZonesInput([]string{z3.String(), z2.String()}, "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if primaryOmitted == nil || *primaryOmitted != z3 {
			t.Fatalf("expected default primary %s, got %v", z3, primaryOmitted)
		}
	})

	t.Run("empty zone list clears primary", func(t *testing.T) {
		ids, primary, err := normalizeDriverZonesInput([]string{}, z1.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(ids) != 0 {
			t.Fatalf("expected 0 zones, got %d", len(ids))
		}
		if primary != nil {
			t.Fatalf("expected nil primary, got %v", primary)
		}
	})

	t.Run("rejects malformed UUIDs", func(t *testing.T) {
		if _, _, err := normalizeDriverZonesInput([]string{"not-a-uuid"}, ""); err == nil {
			t.Fatalf("expected error for invalid zone_id")
		}
		if _, _, err := normalizeDriverZonesInput([]string{z1.String()}, "bad-primary"); err == nil {
			t.Fatalf("expected error for invalid primary_zone_id")
		}
	})
}

func TestDriverZonesCapacityBounds(t *testing.T) {
	cases := []struct {
		in   int
		want int
	}{
		{-10, 1},
		{0, 1},
		{1, 1},
		{3, 3},
		{8, 8},
		{15, 15},
		{16, 15},
		{100, 15},
	}
	for _, tc := range cases {
		if got := clampDriverMaxConcurrentOrders(tc.in); got != tc.want {
			t.Errorf("clampDriverMaxConcurrentOrders(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestLiveDriverCargoAggregationAndVerticals(t *testing.T) {
	orderA := uuid.New()
	orderB := uuid.New()

	rows := []liveOrderItemRow{
		{OrderID: orderA, Name: "Chicken Biryani", Quantity: 2, VariantOrUnit: "Full"},
		{OrderID: orderA, Name: "Borhani", Quantity: 1, VariantOrUnit: "500 ml"},
		{OrderID: orderB, Name: "  ", Quantity: 0, VariantOrUnit: "  1 kg  "},
	}

	itemsByOrder, countByOrder := aggregateLiveOrderItems(rows)

	if len(itemsByOrder[orderA]) != 2 {
		t.Fatalf("expected 2 items for orderA, got %d", len(itemsByOrder[orderA]))
	}
	if countByOrder[orderA] != 3 {
		t.Fatalf("expected item_count=3 for orderA, got %d", countByOrder[orderA])
	}
	if itemsByOrder[orderA][0].Name != "Chicken Biryani" || itemsByOrder[orderA][0].VariantOrUnit != "Full" {
		t.Fatalf("unexpected first item for orderA: %+v", itemsByOrder[orderA][0])
	}

	if len(itemsByOrder[orderB]) != 1 || itemsByOrder[orderB][0].Name != "Item" || itemsByOrder[orderB][0].Quantity != 1 || itemsByOrder[orderB][0].VariantOrUnit != "1 kg" {
		t.Fatalf("unexpected fallback normalization for orderB: %+v", itemsByOrder[orderB])
	}
	if countByOrder[orderB] != 1 {
		t.Fatalf("expected item_count=1 for orderB, got %d", countByOrder[orderB])
	}

	// Vertical & job_type normalization
	verticalCases := []struct {
		kind         string
		businessType string
		wantVertical string
		wantJobType  string
	}{
		{"order", "restaurant", "food", "delivery"},
		{"order", "", "food", "delivery"},
		{"order", "grocery", "grocery_mart", "delivery"},
		{"order", "Supermarket", "grocery_mart", "delivery"},
		{"order", "pharmacy", "pharmacy", "delivery"},
		{"order", "retail", "retail", "delivery"},
		{"parcel", "", "parcel", "parcel"},
		{"ride", "", "ride", "ride"},
	}
	for _, tc := range verticalCases {
		if gotV := normalizeLiveJobVertical(tc.kind, tc.businessType); gotV != tc.wantVertical {
			t.Errorf("normalizeLiveJobVertical(%q, %q) = %q, want %q", tc.kind, tc.businessType, gotV, tc.wantVertical)
		}
		if gotT := normalizeLiveJobType(tc.kind); gotT != tc.wantJobType {
			t.Errorf("normalizeLiveJobType(%q) = %q, want %q", tc.kind, gotT, tc.wantJobType)
		}
	}

	// Synthesized parcel cargo item
	parcelItems := synthesizeParcelCargoItem("electronics", "Laptop charger", 1.5, true)
	if len(parcelItems) != 1 {
		t.Fatalf("expected 1 synthesized parcel item, got %d", len(parcelItems))
	}
	if parcelItems[0].Name != "Electronics parcel — Laptop charger" {
		t.Fatalf("unexpected parcel item name: %q", parcelItems[0].Name)
	}
	if parcelItems[0].VariantOrUnit != "1.5 kg · Fragile" {
		t.Fatalf("unexpected parcel variant/unit: %q", parcelItems[0].VariantOrUnit)
	}
}
