package localize

import (
	"encoding/json"
	"testing"
)

func TestContainsBengaliAndDetectLocale(t *testing.T) {
	tests := []struct {
		input      string
		wantBn     bool
		wantLocale string
	}{
		{"Biryani", false, "en"},
		{"বিরিয়ানি", true, "bn"},
		{"Kacchi বিরিয়ানি", true, "bn"},
		{"", false, "en"},
		{"12345", false, "en"},
		{"১২৩", true, "bn"},
	}

	for _, tc := range tests {
		if got := ContainsBengali(tc.input); got != tc.wantBn {
			t.Errorf("ContainsBengali(%q) = %v, want %v", tc.input, got, tc.wantBn)
		}
		if got := DetectLocale(tc.input); got != tc.wantLocale {
			t.Errorf("DetectLocale(%q) = %q, want %q", tc.input, got, tc.wantLocale)
		}
	}
}

func TestMergeTranslation(t *testing.T) {
	// Empty inputs -> "{}"
	got := MergeTranslation(nil, nil, nil)
	if string(got) != "{}" {
		t.Fatalf("expected {}, got %s", string(got))
	}

	// Merge existing + incoming + fields
	existing := []byte(`{"en":{"name":"Old Name","description":"Old desc"},"ar":{"name":"قديم"}}`)
	incoming := json.RawMessage(`{"bn":{"description":"নতুন বিবরণ"}}`)
	fields := map[string]string{
		"name":        "বিরিয়ানি",
		"description": "Fresh spicy rice",
		"empty":       "   ",
	}

	merged := MergeTranslation(existing, fields, incoming)
	var parsed map[string]map[string]string
	if err := json.Unmarshal(merged, &parsed); err != nil {
		t.Fatalf("merged result is not valid JSON: %v (%s)", err, string(merged))
	}

	if parsed["ar"]["name"] != "قديم" {
		t.Errorf("expected ar.name preserved, got %q", parsed["ar"]["name"])
	}
	if parsed["en"]["name"] != "Old Name" {
		t.Errorf("expected en.name preserved, got %q", parsed["en"]["name"])
	}
	if parsed["en"]["description"] != "Fresh spicy rice" {
		t.Errorf("expected en.description updated, got %q", parsed["en"]["description"])
	}
	if parsed["bn"]["name"] != "বিরিয়ানি" {
		t.Errorf("expected bn.name set from Bengali field, got %q", parsed["bn"]["name"])
	}
	if parsed["bn"]["description"] != "নতুন বিবরণ" {
		t.Errorf("expected bn.description merged from incoming, got %q", parsed["bn"]["description"])
	}
	if _, exists := parsed["en"]["empty"]; exists {
		t.Errorf("expected empty field to be skipped")
	}
}

func TestResolveBnField(t *testing.T) {
	// Explicit bn always wins
	if got := ResolveBnField("Pizza", "পিজ্জা", "পুরনো", true); got != "পিজ্জা" {
		t.Errorf("explicitBn should win, got %q", got)
	}
	// Bengali primaryValue populates bn when explicitBn is empty
	if got := ResolveBnField("কাচ্চি বিরিয়ানি", "", "", false); got != "কাচ্চি বিরিয়ানি" {
		t.Errorf("Bengali primaryValue should populate bn, got %q", got)
	}
	// Update with English primaryValue and no explicitBn clears stale currentBn
	if got := ResolveBnField("Burger", "", "পুরনো বার্গার", true); got != "" {
		t.Errorf("update with English primary should clear stale bn, got %q", got)
	}
	// Create with English primaryValue and no explicitBn returns ""
	if got := ResolveBnField("Burger", "", "", false); got != "" {
		t.Errorf("create with English primary should return empty, got %q", got)
	}
}
