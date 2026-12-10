package ai

import (
	"context"
	"net"
	"strings"
	"testing"
)

func TestCatalogAssist(t *testing.T) {
	svc := NewAIService(nil)

	t.Run("rejects empty input", func(t *testing.T) {
		_, err := svc.GenerateCatalogAssist(context.Background(), CatalogAssistRequest{})
		if err == nil {
			t.Fatalf("expected validation error on empty request")
		}
	})

	t.Run("text mode English product", func(t *testing.T) {
		res, err := svc.GenerateCatalogAssist(context.Background(), CatalogAssistRequest{
			EntityType:  "product",
			RawText:     "chicken tikka biryani",
			ServiceSlug: "restaurant",
			CountryCode: "GB",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Mode != "text" || res.Title == "" || res.Description == "" {
			t.Fatalf("unexpected result: %+v", res)
		}
	})

	t.Run("Bengali Unicode auto-detection", func(t *testing.T) {
		if !containsBengaliRune("কাচ্চি বিরিয়ানি") {
			t.Fatalf("expected Bengali rune detection to return true")
		}
		if containsBengaliRune("Mutton Biryani") {
			t.Fatalf("expected English text to return false")
		}
	})

	t.Run("pharmacy guardrail prompt and empty allergens", func(t *testing.T) {
		prompt := buildCatalogAssistSystemPrompt("product", "pharmacy", "GB", "", false)
		if !strings.Contains(prompt, "STRICT PHARMACY SAFETY GUARDRAIL") {
			t.Fatalf("expected pharmacy safety guardrail in system prompt")
		}
		res, err := svc.GenerateCatalogAssist(context.Background(), CatalogAssistRequest{
			EntityType:  "product",
			RawText:     "Napa Extend 665mg",
			ServiceSlug: "pharmacy",
			CountryCode: "BD",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(res.SuggestedAllergens) != 0 {
			t.Fatalf("expected empty allergens for pharmacy, got %v", res.SuggestedAllergens)
		}
	})

	t.Run("SSRF IP blocker rejects loopback and private IPs", func(t *testing.T) {
		for _, raw := range []string{"127.0.0.1", "10.0.0.1", "169.254.169.254", "192.168.1.10", "::1"} {
			if !isBlockedIP(net.ParseIP(raw)) {
				t.Fatalf("expected %s to be blocked", raw)
			}
		}
		if isBlockedIP(net.ParseIP("8.8.8.8")) {
			t.Fatalf("expected public IP 8.8.8.8 to be allowed")
		}
	})
}
