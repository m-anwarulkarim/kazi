package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

func TestValidateAdminCreateDriverInput(t *testing.T) {
	validMerchantID := uuid.New().String()
	validWeight := 12.5
	zeroWeight := 0.0

	cases := []struct {
		name    string
		in      *AdminCreateDriverInput
		wantErr string
	}{
		{
			name:    "nil input",
			in:      nil,
			wantErr: "request body is required",
		},
		{
			name:    "missing full_name",
			in:      &AdminCreateDriverInput{Phone: "+8801700000001"},
			wantErr: "full_name is required",
		},
		{
			name:    "missing phone",
			in:      &AdminCreateDriverInput{FullName: "Test Rider"},
			wantErr: "phone is required",
		},
		{
			name: "merchant_own requires merchant_id",
			in: &AdminCreateDriverInput{
				FullName:  "Merchant Rider",
				Phone:     "+8801700000001",
				FleetType: "merchant_own",
			},
			wantErr: "merchant_id is required",
		},
		{
			name: "merchant_own with valid merchant_id passes",
			in: &AdminCreateDriverInput{
				FullName:    "Merchant Rider",
				Phone:       "+8801700000001",
				FleetType:   "merchant_own",
				MerchantID:  validMerchantID,
				MaxWeightKg: &validWeight,
			},
			wantErr: "",
		},
		{
			name: "invalid fleet_type rejected",
			in: &AdminCreateDriverInput{
				FullName:  "Bad Fleet Rider",
				Phone:     "+8801700000001",
				FleetType: "unknown_fleet",
			},
			wantErr: "invalid fleet_type",
		},
		{
			name: "non-positive max_weight_kg rejected",
			in: &AdminCreateDriverInput{
				FullName:    "Zero Weight",
				Phone:       "+8801700000001",
				MaxWeightKg: &zeroWeight,
			},
			wantErr: "max_weight_kg must be greater than 0",
		},
		{
			name: "invalid license_expiry format rejected",
			in: &AdminCreateDriverInput{
				FullName:      "Bad Date",
				Phone:         "+8801700000001",
				LicenseExpiry: "31-12-2029",
			},
			wantErr: "invalid license_expiry format",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateAdminCreateDriverInput(tc.in)
			if tc.wantErr == "" && err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
				}
			}
		})
	}
}

func TestMergeDriverDocumentsAndAppSync(t *testing.T) {
	existing := models.JSON(`{"nid_front_url":"https://cdn/old-nid.jpg","license_url":"https://cdn/lic.jpg"}`)
	patch := map[string]interface{}{
		"nid_back_url":     "https://cdn/nid-back.jpg",
		"license_back_url": "https://cdn/lic-back.jpg",
		"license_url":      "", // delete key when empty
	}

	merged := mergeDriverDocuments(existing, patch)
	if merged["nid_front_url"] != "https://cdn/old-nid.jpg" {
		t.Fatalf("expected existing nid_front_url preserved, got %v", merged["nid_front_url"])
	}
	if merged["nid_back_url"] != "https://cdn/nid-back.jpg" {
		t.Fatalf("expected nid_back_url merged, got %v", merged["nid_back_url"])
	}
	if _, exists := merged["license_url"]; exists {
		t.Fatalf("expected empty license_url to be removed from merged documents")
	}

	appUpdates := map[string]interface{}{}
	syncDocsToAppUpdates(patch, appUpdates)
	if appUpdates["nid_back_url"] != "https://cdn/nid-back.jpg" {
		t.Fatalf("expected nid_back_url synced to appUpdates, got %v", appUpdates["nid_back_url"])
	}
	if appUpdates["license_back_url"] != "https://cdn/lic-back.jpg" {
		t.Fatalf("expected license_back_url synced to appUpdates, got %v", appUpdates["license_back_url"])
	}
	if val, ok := appUpdates["license_url"]; !ok || val != nil {
		t.Fatalf("expected empty license_url synced as nil, got %v (present=%v)", val, ok)
	}
}

func TestDefaultMaxWeightForVehicle(t *testing.T) {
	if got := defaultMaxWeightForVehicle("bicycle"); got != 5.0 {
		t.Fatalf("bicycle weight = %v, want 5.0", got)
	}
	if got := defaultMaxWeightForVehicle("motorcycle"); got != 15.0 {
		t.Fatalf("motorcycle weight = %v, want 15.0", got)
	}
	if got := defaultMaxWeightForVehicle("car"); got != 50.0 {
		t.Fatalf("car weight = %v, want 50.0", got)
	}
}

func TestDuplicateDriverErrorsAreDistinct(t *testing.T) {
	sentinels := []error{
		ErrDuplicatePhone,
		ErrDuplicateEmail,
		ErrDuplicateNID,
		ErrDuplicateLicense,
		ErrDuplicateVehicle,
	}
	seen := map[string]bool{}
	for _, err := range sentinels {
		if err == nil || err.Error() == "" {
			t.Fatal("sentinel error must be non-nil and non-empty")
		}
		if seen[err.Error()] {
			t.Fatalf("duplicate sentinel message: %s", err.Error())
		}
		seen[err.Error()] = true
	}
	// Quick JSON sanity on AdminCreateDriverResult
	res := AdminCreateDriverResult{TemporaryPassword: "TempPass123!"}
	b, err := json.Marshal(res)
	if err != nil || !strings.Contains(string(b), "temporary_password") {
		t.Fatalf("expected temporary_password in JSON, got %s (err=%v)", string(b), err)
	}
	// Ensure httptest status constant for 409 Conflict is used cleanly
	if http.StatusConflict != 409 {
		t.Fatal("unexpected status code")
	}
	_ = httptest.NewRecorder()
}
