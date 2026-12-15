package upload

import (
	"testing"

	"github.com/kazi/delivery-platform/internal/shared/imageproc"
)

// Every folder the web app uploads to must be accepted by the server and have its own image preset.
// The admin cuisine page uploads to "categories"; when that folder was missing, the Upload button
// always failed with "Invalid folder" and cuisines were left without pictures.
func TestUploadFoldersUsedByTheApp(t *testing.T) {
	folders := []string{
		"avatars", "restaurants", "menu", "banners", "products", "onboarding", "deliveries",
		"kyb", "prescriptions", "reviews", "verticals", "ads", "gallery", "categories",
		"brands", "filters", "riders", "reels", "ai-copilot", "order-chat", "receipts", "shopforme", "lists",
	}
	for _, f := range folders {
		if !allowedFolders[f] {
			t.Errorf("folder %q is used by the app but not allowed for upload", f)
		}
	}
}

func TestCategoriesFolderHasItsOwnPreset(t *testing.T) {
	general := imageproc.PresetFor("general")
	cat := imageproc.PresetFor("categories")
	if cat.MaxDim == general.MaxDim {
		t.Errorf("categories should have a dedicated preset, got the general one (%d px)", cat.MaxDim)
	}
}
