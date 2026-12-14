package sourcing

import (
	"context"
	"testing"
)

func TestCategoryListingFilters(t *testing.T) {
	// 1. Category / listing URLs must be rejected
	badURLs := []string{
		"https://www.startech.com.bd/category/tv-box",
		"https://shop.example.com/product-category/electronics/",
		"https://shop.example.com/collections/tv-boxes",
		"https://www.amazon.co.uk/s?k=android+tv+box",
	}
	for _, u := range badURLs {
		if skip, _ := isNonProductURL(u); !skip {
			t.Errorf("expected isNonProductURL(%q) = true, got false", u)
		}
	}

	// Real product URLs must pass
	goodURLs := []string{
		"https://www.startech.com.bd/xiaomi-tv-box-s-3rd-gen-4k",
		"https://shop.example.com/collections/tv-boxes/products/xiaomi-tv-box",
	}
	for _, u := range goodURLs {
		if skip, reason := isNonProductURL(u); skip {
			t.Errorf("expected isNonProductURL(%q) = false, got true (%s)", u, reason)
		}
	}

	// 2. Category SEO titles from live screenshots must be rejected
	badTitles := []string{
		"Android TV Box Price in Bangladesh 2026 | Star Tech",
		"Buy TV Box Online at Best Price in Bangladesh 2026 - PCB Store",
		"Shop Android TV Boxes Online in UK",
	}
	for _, title := range badTitles {
		if isCat, _ := isCategoryListingTitle(title); !isCat {
			t.Errorf("expected isCategoryListingTitle(%q) = true, got false", title)
		}
	}

	// Real single-product titles must NOT be rejected
	goodTitles := []string{
		"Xiaomi TV Box S 3rd Gen 4K Price in Bangladesh | Star Tech",
		"TRANSPEED X88 MINI Android TV Box",
		"Apple TV 4K 4th Generation (128GB)",
	}
	for _, title := range goodTitles {
		if isCat, reason := isCategoryListingTitle(title); isCat {
			t.Errorf("expected isCategoryListingTitle(%q) = false, got true (%s)", title, reason)
		}
	}

	// 3. Category page content ("starts from BDT 3,000" or repeated Buy Now / Add to Compare) must be rejected
	starTechCategoryMD := `Android TV Box Price in Bangladesh starts from BDT 3,000 and depending on brand and configuration, the price may go up to BDT 25,000.
TRANSPEED X88 MINI Android TV Box 3,450৳ Buy Now Add to Compare
Xiaomi TV Box S 3rd Gen 4K 8,699৳ Buy Now Add to Compare
Apple TV 4K Up Coming Add to Compare`

	if isCat, _ := isCategoryListingContent(starTechCategoryMD); !isCat {
		t.Errorf("expected isCategoryListingContent to reject Star Tech category page markdown")
	}

	// 4. End-to-end RunAIMatchGuard (nil provider fallback) must reject category listing pages
	res := RunAIMatchGuard(
		context.Background(),
		nil,
		normalizedQueryResult{NormalizedQuery: "Android TV Box", CoreProduct: "Android TV Box"},
		"https://www.startech.com.bd/gadget/tv-box",
		"Android TV Box Price in Bangladesh 2026 | Star Tech",
		starTechCategoryMD,
		"BDT",
	)
	if res.IsExactMatch {
		t.Errorf("expected RunAIMatchGuard to reject Star Tech category listing page, got match with price %.2f", res.PriceMajor)
	}

	// 5. JSON-LD AggregateOffer wide range (3,000 – 25,000) must NOT be extracted as single product price
	aggObj := map[string]any{
		"@type": "Product",
		"name":  "Android TV Box",
		"offers": map[string]any{
			"@type":         "AggregateOffer",
			"lowPrice":      "3000",
			"highPrice":     "25000",
			"priceCurrency": "BDT",
		},
	}
	if extracted := extractProductFromJSONLDObject(aggObj); extracted != nil {
		t.Errorf("expected wide AggregateOffer range to be rejected, got price %.2f", extracted.Price)
	}
}
