package sourcing

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSanitizeTextForBuyer(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		sourceDomain string
		mustNotHave  []string
		mustHave     []string
	}{
		{
			name:         "strips URLs, Amazon, seller phrases, and GBP/USD prices while preserving specs",
			input:        "Apple MacBook Air M3 16GB RAM 512GB SSD. Visit https://www.amazon.co.uk/dp/B0CX23V2ZK or www.argos.co.uk. Sold by Amazon EU Sarl. Fulfilled by Amazon. Only £1,099.00 or USD 1299!",
			sourceDomain: "amazon.co.uk",
			mustNotHave:  []string{"https://", "amazon", "argos", "www.", "Sold by", "Fulfilled by", "£1,099", "USD 1299"},
			mustHave:     []string{"Apple MacBook Air M3", "16GB RAM", "512GB SSD"},
		},
		{
			name:         "strips Daraz, StarTech, BDT/Taka prices and custom source domain",
			input:        "Sony WH-1000XM5 Wireless ANC Headphones (30h Battery, Bluetooth 5.2). Buy at StarTech or daraz.com.bd for ৳34,500 or BDT 35,000. Also on gadgetworld.com.bd.",
			sourceDomain: "gadgetworld.com.bd",
			mustNotHave:  []string{"StarTech", "daraz", "৳34,500", "BDT 35,000", "gadgetworld"},
			mustHave:     []string{"Sony WH-1000XM5", "30h Battery", "Bluetooth 5.2"},
		},
		{
			name:         "strips eBay, Walmart, AliExpress and generic shop domains",
			input:        "USB-C 65W GaN Charger 3-Port Fast Charging. Listed on ebay.com, walmart.com, aliexpress.com, and mydealz.shop for $29.99 (GBP 24.50).",
			sourceDomain: "mydealz.shop",
			mustNotHave:  []string{"ebay", "walmart", "aliexpress", "mydealz.shop", "$29.99", "GBP 24.50"},
			mustHave:     []string{"USB-C 65W GaN Charger", "3-Port Fast Charging"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := SanitizeTextForBuyer(tc.input, tc.sourceDomain)
			lower := strings.ToLower(got)
			for _, bad := range tc.mustNotHave {
				if strings.Contains(lower, strings.ToLower(bad)) {
					t.Errorf("expected sanitized text NOT to contain %q, got: %q", bad, got)
				}
			}
			for _, good := range tc.mustHave {
				if !strings.Contains(got, good) {
					t.Errorf("expected sanitized text to preserve %q, got: %q", good, got)
				}
			}
		})
	}
}

func TestSanitizeSpecsForBuyer(t *testing.T) {
	raw := []string{
		"16GB Unified Memory",
		"512GB NVMe SSD",
		"16GB Unified Memory", // duplicate
		"£999.00",             // price only -> should be dropped
		"Sold by Amazon UK",   // seller only -> should be dropped
		"6.7-inch OLED 120Hz Display on startech.com.bd",
		"USB-C 65W Fast Charge",
		"Weight: 185g",
		"Bluetooth 5.3 & Wi-Fi 6E",
		"IP68 Water Resistant",
		"2-Year Official Warranty",
		"Extra 9th Bullet Should Be Capped",
	}

	got := SanitizeSpecsForBuyer(raw, "startech.com.bd")
	if len(got) != 8 {
		t.Fatalf("expected 8 sanitized specs (deduped & capped), got %d: %#v", len(got), got)
	}
	for _, s := range got {
		low := strings.ToLower(s)
		if strings.Contains(low, "startech") || strings.Contains(low, "amazon") || strings.Contains(low, "£999") {
			t.Errorf("spec leaked forbidden content: %q", s)
		}
	}
	if !strings.Contains(got[2], "6.7-inch OLED 120Hz Display") {
		t.Errorf("expected 3rd spec to preserve display info, got: %q", got[2])
	}
}

func TestParseImageProxyIdx(t *testing.T) {
	valid := []struct {
		raw  string
		want int
	}{
		{"", 0},
		{"0", 0},
		{"1", 1},
		{"5", 5},
		{" 3 ", 3},
	}
	for _, tc := range valid {
		got, ok := parseImageProxyIdx(tc.raw)
		if !ok || got != tc.want {
			t.Errorf("parseImageProxyIdx(%q) = (%d, %v), want (%d, true)", tc.raw, got, ok, tc.want)
		}
	}

	invalid := []string{"-1", "6", "7", "99", "abc", "1.5"}
	for _, raw := range invalid {
		if got, ok := parseImageProxyIdx(raw); ok {
			t.Errorf("parseImageProxyIdx(%q) = (%d, true), want (_, false)", raw, got)
		}
	}
}

func TestResolveCandidateImageURL(t *testing.T) {
	detail := &EnrichedCandidateDetail{
		CandidateKey: "abc123",
		RawImageURLs: []string{
			"https://cdn.example.com/1.jpg",
			"https://cdn.example.com/2.jpg",
			"https://cdn.example.com/3.jpg",
		},
	}
	cand := &SourcingCandidate{
		ImageURL:  "https://fallback.example.com/thumb.jpg",
		ImageURLs: []string{"https://fallback.example.com/thumb.jpg", "https://fallback.example.com/alt.jpg"},
	}

	// Detail takes precedence
	if u, ok := resolveCandidateImageURL(detail, cand, 2); !ok || u != "https://cdn.example.com/3.jpg" {
		t.Errorf("expected detail idx 2, got (%q, %v)", u, ok)
	}
	// Out of bounds on detail returns false
	if _, ok := resolveCandidateImageURL(detail, cand, 3); ok {
		t.Errorf("expected out-of-bounds idx 3 on detail to return false")
	}
	// Fallback to cand.ImageURLs when detail is nil
	if u, ok := resolveCandidateImageURL(nil, cand, 1); !ok || u != "https://fallback.example.com/alt.jpg" {
		t.Errorf("expected cand.ImageURLs idx 1, got (%q, %v)", u, ok)
	}
	// Fallback to cand.ImageURL when ImageURLs is empty (only idx 0)
	singleCand := &SourcingCandidate{ImageURL: "https://single.example.com/0.jpg"}
	if u, ok := resolveCandidateImageURL(nil, singleCand, 0); !ok || u != "https://single.example.com/0.jpg" {
		t.Errorf("expected single cand idx 0, got (%q, %v)", u, ok)
	}
	if _, ok := resolveCandidateImageURL(nil, singleCand, 1); ok {
		t.Errorf("expected single cand idx 1 to return false")
	}
	// Negative index rejected
	if _, ok := resolveCandidateImageURL(detail, cand, -1); ok {
		t.Errorf("expected negative idx to return false")
	}
}

func TestProxyCandidateImageRejectsInvalidIdx(t *testing.T) {
	h := NewHandler(&Engine{})
	for _, query := range []string{"?key=abc123&idx=-1", "?key=abc123&idx=6", "?key=abc123&idx=notanint", "?key="} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/sourcing/image"+query, nil)
		rec := httptest.NewRecorder()
		h.ProxyCandidateImage(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET /image%s status = %d, want 404", query, rec.Code)
		}
	}
}
