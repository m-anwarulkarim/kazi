package restaurant

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestComputeSettingModulesUnion_Defaults(t *testing.T) {
	cases := []struct {
		name string
		rows []serviceSettingRow
		want []string
	}{
		{
			name: "restaurant default",
			rows: []serviceSettingRow{{Slug: "restaurant"}},
			want: []string{SettingModuleCuisines, SettingModuleMealSlots, SettingModuleAvgPrepTime, SettingModuleDineIn},
		},
		{
			name: "cloud kitchen default",
			rows: []serviceSettingRow{{Slug: "cloud_kitchen"}},
			want: []string{SettingModuleCuisines, SettingModuleAvgPrepTime},
		},
		{
			name: "grocery default (no cuisines or meal slots)",
			rows: []serviceSettingRow{{Slug: "grocery"}},
			want: []string{SettingModuleRetailPolicies},
		},
		{
			name: "pharmacy default",
			rows: []serviceSettingRow{{Slug: "pharmacy"}},
			want: []string{SettingModuleAvgPrepTime, SettingModulePharmacyCompliance},
		},
		{
			name: "multi-service superstore (grocery + pharmacy union)",
			rows: []serviceSettingRow{{Slug: "grocery"}, {Slug: "pharmacy"}},
			want: []string{SettingModuleAvgPrepTime, SettingModulePharmacyCompliance, SettingModuleRetailPolicies},
		},
		{
			name: "admin explicit override in country_config disables cuisines",
			rows: []serviceSettingRow{{
				Slug:          "restaurant",
				CountryConfig: json.RawMessage(`{"settings_modules":["avg_prep_time","dine_in"]}`),
			}},
			want: []string{SettingModuleAvgPrepTime, SettingModuleDineIn},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ComputeSettingModulesUnion(tc.rows)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
