package platform

import (
	"strings"
	"testing"
)

func TestBuildPublicFeedFilterSQL(t *testing.T) {
	cases := []struct {
		mode       string
		wantWhere  string
		wantOrder  string
	}{
		{
			mode:      feedModeApprovedAndAds,
			wantWhere: "main_feed_approved = true OR r.is_promoted = true",
			wantOrder: "r.pin_order DESC, r.is_promoted DESC",
		},
		{
			mode:      feedModeRandomAdsFirst,
			wantWhere: "r.visibility = 'public_and_store'",
			wantOrder: "r.is_promoted DESC, r.pin_order DESC, RANDOM()",
		},
		{
			mode:      feedModeAllActive,
			wantWhere: "r.visibility = 'public_and_store'",
			wantOrder: "r.pin_order DESC, r.is_promoted DESC, r.created_at DESC",
		},
		{
			mode:      feedModePinnedOnly,
			wantWhere: "r.pin_order > 0",
			wantOrder: "r.pin_order DESC",
		},
		{
			mode:      "unknown_mode_falls_back_safely",
			wantWhere: "main_feed_approved = true OR r.is_promoted = true",
			wantOrder: "r.pin_order DESC",
		},
	}

	for _, tc := range cases {
		t.Run(tc.mode, func(t *testing.T) {
			w, o := buildPublicFeedFilterSQL(tc.mode)
			if !strings.Contains(w, tc.wantWhere) {
				t.Fatalf("where(%q) = %q, want substring %q", tc.mode, w, tc.wantWhere)
			}
			if !strings.Contains(o, tc.wantOrder) {
				t.Fatalf("order(%q) = %q, want substring %q", tc.mode, o, tc.wantOrder)
			}
		})
	}
}

func TestNormalizeVisibility(t *testing.T) {
	if got := normalizeVisibility("store_only", "public_and_store"); got != "store_only" {
		t.Fatalf("got %q, want store_only", got)
	}
	if got := normalizeVisibility("hidden", "public_and_store"); got != "hidden" {
		t.Fatalf("got %q, want hidden", got)
	}
	if got := normalizeVisibility("invalid", "store_only"); got != "store_only" {
		t.Fatalf("got %q, want fallback store_only", got)
	}
}
