package logistics

import (
	"testing"

	"github.com/kazi/delivery-platform/internal/models"
)

func strPtr(s string) *string { return &s }

func TestBuildDriverDocumentsFromAppParity(t *testing.T) {
	app := &models.DriverOnboardingApplication{
		NIDFrontURL:     strPtr("https://cdn/nid-front.jpg"),
		NIDBackURL:      strPtr("https://cdn/nid-back.jpg"),
		LicenseURL:      strPtr("https://cdn/lic-front.jpg"),
		LicenseBackURL:  strPtr("https://cdn/lic-back.jpg"),
		VehiclePhotoURL: strPtr("https://cdn/vehicle.jpg"),
		SelfieURL:       strPtr("https://cdn/selfie.jpg"),
		AvatarURL:       strPtr("https://cdn/avatar.jpg"),
	}

	docs := buildDriverDocumentsFromApp(app)

	expected := map[string]string{
		"nid_front":         "https://cdn/nid-front.jpg",
		"nid_front_url":     "https://cdn/nid-front.jpg",
		"nid_back":          "https://cdn/nid-back.jpg",
		"nid_back_url":      "https://cdn/nid-back.jpg",
		"license":           "https://cdn/lic-front.jpg",
		"license_url":       "https://cdn/lic-front.jpg",
		"license_back":      "https://cdn/lic-back.jpg",
		"license_back_url":  "https://cdn/lic-back.jpg",
		"vehicle_photo":     "https://cdn/vehicle.jpg",
		"vehicle_photo_url": "https://cdn/vehicle.jpg",
		"selfie":            "https://cdn/selfie.jpg",
		"selfie_url":        "https://cdn/selfie.jpg",
		"avatar_url":        "https://cdn/avatar.jpg",
	}

	for k, want := range expected {
		if got := docs[k]; got != want {
			t.Errorf("docs[%q] = %q, want %q", k, got, want)
		}
	}
}

func TestBuildDriverDocumentsFromNilApp(t *testing.T) {
	docs := buildDriverDocumentsFromApp(nil)
	if len(docs) != 0 {
		t.Fatalf("expected empty map for nil app, got %v", docs)
	}
}
