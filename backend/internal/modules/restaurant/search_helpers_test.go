package restaurant

import (
	"context"
	"testing"
)

func TestCleanSearchQuery(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"  Burger. ", "Burger"},
		{"বিরিয়ানি।", "বিরিয়ানি"},
		{"\"Kacchi   Biryani\"!", "Kacchi Biryani"},
	}
	for _, tc := range cases {
		if got := cleanSearchQuery(tc.in); got != tc.want {
			t.Errorf("cleanSearchQuery(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestSynonymAndFallbackTerms(t *testing.T) {
	syns := synonymFallbackTerms("বিরানি")
	if len(syns) == 0 {
		t.Fatal("expected synonym fallback terms for বিরানি")
	}

	terms := searchFallbackTerms("I want kacchi biryani please")
	if len(terms) != 2 {
		t.Fatalf("expected 2 meaningful terms, got %v", terms)
	}
}

func TestTranscribeVoiceValidation(t *testing.T) {
	s := &restaurantService{}
	if _, err := s.TranscribeVoice(context.Background(), "AAAA", "audio/webm", "bn-BD", ""); err == nil {
		t.Fatal("expected error when GEMINI_API_KEY is missing")
	}
	if _, err := s.TranscribeVoice(context.Background(), "   ", "audio/webm", "en-US", "fake-key"); err == nil {
		t.Fatal("expected error when audio payload is empty")
	}
}
