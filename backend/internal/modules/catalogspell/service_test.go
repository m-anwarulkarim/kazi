package catalogspell

import (
	"context"
	"testing"

	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
)

type countingProvider struct {
	*aicore.MockProvider
	calls int
}

func (c *countingProvider) GenerateContent(ctx context.Context, prompt, sys string) (string, error) {
	c.calls++
	return `{"canonical_name":"Chicken Korma","canonical_name_bn":"চিকেন কোরমা","suggested_short_name":"CK","is_typo":true,"confidence":0.97}`, nil
}

func TestNormalizeAndGenerateShortCode(t *testing.T) {
	if got := NormalizeInput("  Chicken   Karma  "); got != "chicken karma" {
		t.Fatalf("expected 'chicken karma', got %q", got)
	}
	cases := map[string]string{
		"Chicken Korma":               "CK",
		"Biryani":                     "BIR",
		"Lamb Tikka Masala Special":   "LTMS",
		"Apple 20W USB-C Power Block": "A2UPB",
		"":                            "",
	}
	for input, want := range cases {
		if got := GenerateShortCode(input); got != want {
			t.Errorf("GenerateShortCode(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestCacheHitShortCircuitsZeroAICalls(t *testing.T) {
	provider := &countingProvider{MockProvider: aicore.NewMockProvider()}
	svc := NewService(nil, provider)
	masterID := uuid.New()
	svc.cacheLookupFn = func(ctx context.Context, norm string) (*cacheRow, bool) {
		if norm == "chicken karma" {
			return &cacheRow{
				NormalizedInput:    norm,
				CanonicalName:      "Chicken Korma",
				CanonicalNameBn:    "চিকেন কোরমা",
				SuggestedShortName: "CK",
				IsTypo:             true,
				Confidence:         0.98,
				MasterProductID:    &masterID,
				Source:             "ai_gemini",
			}, true
		}
		return nil, false
	}

	res, err := svc.AIVerify(context.Background(), AIVerifyRequest{Name: "Chicken Karma"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Cached || res.TokensUsed != 0 || provider.calls != 0 {
		t.Fatalf("expected 0 AI calls on cache hit, got cached=%v tokens=%d calls=%d", res.Cached, res.TokensUsed, provider.calls)
	}
	if res.CanonicalName != "Chicken Korma" || res.SuggestedShortName != "CK" {
		t.Fatalf("unexpected canonical result: %+v", res)
	}
}

func TestMasterAntiPollutionGuard(t *testing.T) {
	// Store keeps custom typo "Chicken Karma", while canonical master name is "Chicken Korma"
	masterName, ok := ResolveMasterAntiPollution("Chicken Karma", "Chicken Korma", false)
	if !ok || masterName != "Chicken Korma" {
		t.Fatalf("expected canonical 'Chicken Korma' for master, got %q (ok=%v)", masterName, ok)
	}

	// Unverified custom store name without canonical match must NOT pollute master catalog
	if m, ok := ResolveMasterAntiPollution("Chicken Karma", "", false); ok || m != "" {
		t.Fatalf("unverified typo must not register into master, got %q (ok=%v)", m, ok)
	}
}
