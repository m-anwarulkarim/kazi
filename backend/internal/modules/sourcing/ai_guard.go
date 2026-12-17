package sourcing

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	aicore "github.com/kazi/delivery-platform/internal/ai"
)

type normalizedQueryResult struct {
	NormalizedQuery string   `json:"normalized_query"`
	CoreProduct     string   `json:"core_product"`
	ExcludedTerms   []string `json:"excluded_terms"`
}

type aiMatchGuardResult struct {
	IsExactMatch      bool    `json:"is_exact_match"`
	RejectionReason   string  `json:"rejection_reason"`
	Title             string  `json:"title"`
	Brand             string  `json:"brand"`
	PriceMajor        float64 `json:"price_major"`
	Currency          string  `json:"currency"`
	ShippingCostMajor    float64 `json:"shipping_cost_major"`
	ShippingExplicitFree bool    `json:"shipping_explicit_free"`
	ImageURL          string  `json:"image_url"`
	InStock           bool    `json:"in_stock"`
	ConfidenceScore   int     `json:"confidence_score"`
}

func extractJSONBlock(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	s = strings.TrimSpace(s)
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start >= 0 && end > start {
		return s[start : end+1]
	}
	return s
}

// NormalizeSearchQuery translates Bangla/Banglish/typos into a clean product query and identifies accessory exclusion terms.
func NormalizeSearchQuery(ctx context.Context, provider aicore.AIProvider, rawQuery, targetCountry string) normalizedQueryResult {
	clean := strings.TrimSpace(rawQuery)
	fallback := normalizedQueryResult{
		NormalizedQuery: clean,
		CoreProduct:     clean,
		ExcludedTerms:   []string{"case", "cover", "screen protector", "tempered glass", "charger", "cable", "adapter", "stand"},
	}
	if provider == nil || clean == "" {
		return fallback
	}

	callCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	sys := `You are a product search query normalizer for an e-commerce sourcing engine.
Return ONLY valid JSON with keys:
- "normalized_query": clean English product search query (translate Bangla/Banglish, fix typos, keep model/storage/size)
- "core_product": main product entity requested
- "excluded_terms": array of 3-8 accessory/part keywords that would indicate a false match (e.g. case, cover, charger, refill, spare part)`
	prompt := fmt.Sprintf("Market country: %s\nUser query: %q\nReturn JSON only.", targetCountry, clean)

	raw, err := provider.GenerateContent(callCtx, prompt, sys)
	if err != nil || strings.TrimSpace(raw) == "" {
		return fallback
	}
	var parsed normalizedQueryResult
	if err := json.Unmarshal([]byte(extractJSONBlock(raw)), &parsed); err != nil || strings.TrimSpace(parsed.NormalizedQuery) == "" {
		return fallback
	}
	if parsed.CoreProduct == "" {
		parsed.CoreProduct = parsed.NormalizedQuery
	}
	if len(parsed.ExcludedTerms) == 0 {
		parsed.ExcludedTerms = fallback.ExcludedTerms
	}
	return parsed
}

var (
	rePriceGBP = regexp.MustCompile(`£\s*([0-9][0-9,]*(?:\.[0-9]{1,2})?)`)
	rePriceUSD = regexp.MustCompile(`\$\s*([0-9][0-9,]*(?:\.[0-9]{1,2})?)`)
	rePriceBDT = regexp.MustCompile(`(?:৳|BDT|Tk\.?)\s*([0-9][0-9,]*(?:\.[0-9]{1,2})?)`)
)

func heuristicExtractPrice(text, defaultCurrency string) (float64, string) {
	if m := rePriceBDT.FindStringSubmatch(text); len(m) == 2 {
		if v, err := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", ""), 64); err == nil && v > 0 {
			return v, "BDT"
		}
	}
	if m := rePriceGBP.FindStringSubmatch(text); len(m) == 2 {
		if v, err := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", ""), 64); err == nil && v > 0 {
			return v, "GBP"
		}
	}
	if m := rePriceUSD.FindStringSubmatch(text); len(m) == 2 {
		if v, err := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", ""), 64); err == nil && v > 0 {
			return v, "USD"
		}
	}
	return 0, defaultCurrency
}

// RunAIMatchGuard verifies whether a crawled page/snippet is an exact match for the user's requested product
// (rejecting accessories, cases, wrong models, or missing-price pages) and extracts structured pricing fields.
func RunAIMatchGuard(
	ctx context.Context,
	provider aicore.AIProvider,
	normQuery normalizedQueryResult,
	sourceURL, pageTitle, pageMarkdown, fallbackCurrency string,
) aiMatchGuardResult {
	// Fast deterministic category/listing-page rejection (never quote a multi-product catalog page as a single item)
	if isCat, reason := isCategoryListingTitle(pageTitle); isCat {
		return aiMatchGuardResult{
			IsExactMatch:    false,
			RejectionReason: reason,
			Title:           pageTitle,
			ConfidenceScore: 10,
		}
	}
	if isCat, reason := isCategoryListingContent(pageMarkdown); isCat {
		return aiMatchGuardResult{
			IsExactMatch:    false,
			RejectionReason: reason,
			Title:           pageTitle,
			ConfidenceScore: 10,
		}
	}

	// Fast deterministic accessory rejection if title clearly matches an excluded accessory term
	// while the user did NOT ask for that accessory.
	qLower := strings.ToLower(normQuery.NormalizedQuery)
	titleLower := strings.ToLower(pageTitle)
	for _, ex := range normQuery.ExcludedTerms {
		exL := strings.ToLower(strings.TrimSpace(ex))
		if exL == "" || strings.Contains(qLower, exL) {
			continue
		}
		if strings.Contains(titleLower, exL) {
			return aiMatchGuardResult{
				IsExactMatch:    false,
				RejectionReason: fmt.Sprintf("Rejected accessory/part (%q) — does not match core product %q", ex, normQuery.CoreProduct),
				Title:           pageTitle,
				ConfidenceScore: 15,
			}
		}
	}

	if provider == nil {
		p, cur := heuristicExtractPrice(pageTitle+" "+pageMarkdown, fallbackCurrency)
		if p <= 0 {
			return aiMatchGuardResult{
				IsExactMatch:    false,
				RejectionReason: "No valid product price detected on page",
				Title:           pageTitle,
			}
		}
		return aiMatchGuardResult{
			IsExactMatch:    true,
			Title:           pageTitle,
			PriceMajor:      p,
			Currency:        cur,
			InStock:         true,
			ConfidenceScore: 70,
		}
	}

	// Truncate markdown to keep LLM calls fast while retaining product body past nav/headers
	snippet := strings.TrimSpace(pageMarkdown)
	if len(snippet) > 8000 {
		snippet = snippet[:8000]
	}

	callCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	sys := `You are the KAZI AI Match Guard & Product Extractor.
Your job is to inspect a candidate web page and determine if it is an EXACT SINGLE PRODUCT DETAIL PAGE (PDP) matching the requested product.
STRICT RULES:
1. Reject accessories, phone cases, covers, chargers, cables, replacement parts, empty boxes, or wrong models/editions (set is_exact_match=false with a clear rejection_reason).
2. REJECT category pages, search-result pages, product comparison lists, or multi-product catalog/grid pages (e.g. pages showing multiple different models, "Price in Bangladesh 2026", "Buy ... Online at Best Price", "starts from X up to Y", or multiple Buy Now buttons). ONLY accept a single specific purchasable product with one clear model name and price.
3. Extract the real selling price as a positive number (price_major) and 3-letter ISO currency (BDT, GBP, USD, EUR, AED, SAR, CNY, INR, MYR, THB, TRY). If no valid price is found, set is_exact_match=false.
4. Return ONLY valid JSON with keys:
{
  "is_exact_match": boolean,
  "rejection_reason": string,
  "title": string,
  "brand": string,
  "price_major": number,
  "currency": string,
  "shipping_cost_major": number,
  "shipping_explicit_free": boolean,
  "image_url": string,
  "in_stock": boolean,
  "confidence_score": integer (0-100)
}`

	prompt := fmt.Sprintf(
		"Requested product: %s (Core: %s)\nURL: %s\nPage Title: %s\nDefault Currency: %s\n\nPage Content:\n%s",
		normQuery.NormalizedQuery, normQuery.CoreProduct, sourceURL, pageTitle, fallbackCurrency, snippet,
	)

	raw, err := provider.GenerateContent(callCtx, prompt, sys)
	if err != nil || strings.TrimSpace(raw) == "" {
		// Graceful fallback to heuristic extraction
		p, cur := heuristicExtractPrice(pageTitle+" "+snippet, fallbackCurrency)
		if p <= 0 {
			return aiMatchGuardResult{
				IsExactMatch:    false,
				RejectionReason: "AI extractor unavailable and no price detected on page",
				Title:           pageTitle,
			}
		}
		return aiMatchGuardResult{
			IsExactMatch:    true,
			Title:           pageTitle,
			PriceMajor:      p,
			Currency:        cur,
			InStock:         true,
			ConfidenceScore: 65,
		}
	}

	var parsed aiMatchGuardResult
	if err := json.Unmarshal([]byte(extractJSONBlock(raw)), &parsed); err != nil {
		p, cur := heuristicExtractPrice(pageTitle+" "+snippet, fallbackCurrency)
		if p <= 0 {
			return aiMatchGuardResult{
				IsExactMatch:    false,
				RejectionReason: "Unstructured AI output and no price detected",
				Title:           pageTitle,
			}
		}
		return aiMatchGuardResult{
			IsExactMatch:    true,
			Title:           pageTitle,
			PriceMajor:      p,
			Currency:        cur,
			InStock:         true,
			ConfidenceScore: 60,
		}
	}

	if parsed.Title == "" {
		parsed.Title = pageTitle
	}
	if isCat, reason := isCategoryListingTitle(parsed.Title); isCat {
		parsed.IsExactMatch = false
		parsed.RejectionReason = reason
	}
	if parsed.Currency == "" {
		parsed.Currency = fallbackCurrency
	}
	parsed.Currency = strings.ToUpper(strings.TrimSpace(parsed.Currency))
	if parsed.PriceMajor <= 0 || math.IsNaN(parsed.PriceMajor) {
		parsed.IsExactMatch = false
		if parsed.RejectionReason == "" {
			parsed.RejectionReason = "No valid positive price extracted"
		}
	}
	return parsed
}
