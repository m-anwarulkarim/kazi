package ai

import "testing"

func TestBuildAdPosterSpec(t *testing.T) {
	spec16 := BuildAdPosterSpec(AdPosterRequest{
		ProductName:  "Kacchi Biryani",
		MerchantName: "Royal Kitchen",
		OfferText:    "25% OFF",
		AspectRatio:  "16:9",
		Palette:      "indigo",
	})
	if spec16.Width != 1280 || spec16.Height != 720 || spec16.AspectRatio != "16:9" {
		t.Fatalf("expected 1280x720 16:9, got %dx%d %s", spec16.Width, spec16.Height, spec16.AspectRatio)
	}
	if spec16.BadgeText != "25% OFF" || spec16.Palette != "indigo" {
		t.Fatalf("unexpected badge/palette: %+v", spec16)
	}

	spec1 := BuildAdPosterSpec(AdPosterRequest{
		Headline:    "Weekend Mega Deal",
		AspectRatio: "1:1",
		Palette:     "unknown",
	})
	if spec1.Width != 1080 || spec1.Height != 1080 || spec1.Palette != "emerald" {
		t.Fatalf("expected 1080x1080 emerald fallback, got %dx%d %s", spec1.Width, spec1.Height, spec1.Palette)
	}
}
