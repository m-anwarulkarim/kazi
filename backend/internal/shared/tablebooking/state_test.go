package tablebooking

import "testing"

func boolPtr(v bool) *bool { return &v }

func TestEvaluateMerchantDineInState_VerticalDefaults(t *testing.T) {
	cases := []struct {
		name     string
		bt       string
		slugs    []string
		expected bool
	}{
		{"restaurant defaults true", "restaurant", []string{"restaurant"}, true},
		{"fast_food defaults false", "fast_food", []string{"fast_food"}, false},
		{"takeaway defaults false", "takeaway", []string{"takeaway"}, false},
		{"cafe defaults false", "cafe", []string{"cafe"}, false},
		{"bakery defaults false", "bakery", []string{"bakery"}, false},
		{"superstore defaults false", "superstore", []string{"grocery", "pharmacy"}, false},
		{"cloud_kitchen defaults false even with restaurant slug", "cloud_kitchen", []string{"cloud_kitchen", "restaurant"}, false},
		{"grocery_mart defaults false", "grocery_mart", []string{"grocery"}, false},
		{"pharmacy defaults false", "pharmacy", []string{"pharmacy"}, false},
		{"retail defaults false", "retail", []string{"pound_store"}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := EvaluateMerchantDineInState(DineInStateInput{
				BusinessType: tc.bt,
				ServiceSlugs: tc.slugs,
			})
			if got.Enabled != tc.expected {
				t.Fatalf("business_type=%q: expected Enabled=%v, got %v (source=%s)", tc.bt, tc.expected, got.Enabled, got.Source)
			}
			if got.Source != "vertical_default" {
				t.Fatalf("expected source=vertical_default, got %q", got.Source)
			}
		})
	}
}

func TestEvaluateMerchantDineInState_OverridesAndPrecedence(t *testing.T) {
	// 1. Restaurant explicitly turned off via merchant config
	resOff := EvaluateMerchantDineInState(DineInStateInput{
		BusinessType:        "restaurant",
		ConfigDineInEnabled: boolPtr(false),
	})
	if resOff.Enabled || resOff.Source != "merchant_config" {
		t.Fatalf("expected restaurant with config=false to be disabled via merchant_config, got %+v", resOff)
	}

	// 2. Fast food explicitly opted-in via merchant config
	ffOn := EvaluateMerchantDineInState(DineInStateInput{
		BusinessType:        "fast_food",
		ConfigDineInEnabled: boolPtr(true),
	})
	if !ffOn.Enabled || ffOn.Source != "merchant_config" {
		t.Fatalf("expected fast_food with config=true to be enabled via merchant_config, got %+v", ffOn)
	}

	// 3. Grocery/Hypermarket with explicit Admin feature_override=true wins over business_type_flag=false
	hyperOn := EvaluateMerchantDineInState(DineInStateInput{
		BusinessType:            "grocery_mart",
		BusinessTypeFlagEnabled: boolPtr(false),
		FeatureOverrideEnabled:  boolPtr(true),
	})
	if !hyperOn.Enabled || hyperOn.Source != "feature_override" {
		t.Fatalf("expected admin feature_override=true to win, got %+v", hyperOn)
	}

	// 4. Existing booking_settings row is honored when config is null
	existingMbs := EvaluateMerchantDineInState(DineInStateInput{
		BusinessType:           "cafe",
		BookingSettingsEnabled: boolPtr(true),
	})
	if !existingMbs.Enabled || existingMbs.Source != "booking_settings" {
		t.Fatalf("expected booking_settings=true to enable cafe, got %+v", existingMbs)
	}

	// 5. Business type flag=false disables when no explicit override/config/booking_settings exists
	btFlagOff := EvaluateMerchantDineInState(DineInStateInput{
		BusinessType:            "restaurant",
		BusinessTypeFlagEnabled: boolPtr(false),
	})
	if btFlagOff.Enabled || btFlagOff.Source != "business_type_flag" {
		t.Fatalf("expected business_type_flag=false to disable, got %+v", btFlagOff)
	}
}
