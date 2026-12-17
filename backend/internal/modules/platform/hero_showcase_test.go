package platform

import "testing"

func TestSanitizeHeroShowcaseConfig(t *testing.T) {
	in := HeroShowcaseConfig{
		Enabled:                     true,
		InitialDelaySeconds:         -5,
		IntervalSeconds:             2,
		DurationSeconds:             99,
		AIPromptEnabled:             true,
		AIPromptInitialDelaySeconds: 0,
		AIPromptIntervalSeconds:     3,
		AIPromptDisplaySeconds:      1,
		Items: []HeroShowcaseItem{
			{Title: "", ImageURL: "/img.jpg", Href: "/food", Active: true}, // skipped
			{Title: "Biryani", ImageURL: "/biryani.jpg", Href: "food?q=biryani", Kind: "category", CountryCode: "gb", Active: true},
		},
		AIPrompts: []HeroAIPrompt{
			{Text: "Hungry?", TextBn: "ক্ষুধা লেগেছে?", Active: true},
		},
	}

	got := sanitizeHeroShowcaseConfig(in)
	if got.InitialDelaySeconds != 0 {
		t.Fatalf("expected InitialDelaySeconds clamped to 0, got %d", got.InitialDelaySeconds)
	}
	if got.IntervalSeconds != 5 {
		t.Fatalf("expected IntervalSeconds clamped to 5, got %d", got.IntervalSeconds)
	}
	if got.DurationSeconds != 30 {
		t.Fatalf("expected DurationSeconds clamped to 30, got %d", got.DurationSeconds)
	}
	if got.AIPromptInitialDelaySeconds != 4 {
		t.Fatalf("expected AIPromptInitialDelaySeconds fallback 4, got %d", got.AIPromptInitialDelaySeconds)
	}
	if got.AIPromptIntervalSeconds != 8 {
		t.Fatalf("expected AIPromptIntervalSeconds clamped to 8, got %d", got.AIPromptIntervalSeconds)
	}
	if got.AIPromptDisplaySeconds != 3 {
		t.Fatalf("expected AIPromptDisplaySeconds clamped to 3, got %d", got.AIPromptDisplaySeconds)
	}
	if len(got.Items) != 1 {
		t.Fatalf("expected 1 valid item, got %d", len(got.Items))
	}
	if got.Items[0].Href != "/food?q=biryani" {
		t.Fatalf("expected normalized leading slash href, got %q", got.Items[0].Href)
	}
	if got.Items[0].CountryCode != "GB" {
		t.Fatalf("expected uppercased country code GB, got %q", got.Items[0].CountryCode)
	}
	if len(got.AIPrompts) != 1 || got.AIPrompts[0].SendPrompt != "Hungry?" {
		t.Fatalf("expected prompt SendPrompt defaulted to Text, got %+v", got.AIPrompts)
	}
}
