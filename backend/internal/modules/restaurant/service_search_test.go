package restaurant

import (
	"testing"

	"github.com/kazi/delivery-platform/internal/search"
)

func TestClassifyProductMatch_IntentVsPartialFallback(t *testing.T) {
	cases := []struct {
		name            string
		query           string
		hit             productSearchHit
		viaWordFallback bool
		wantQuality     string
	}{
		{
			name:            "iPhone 16 Pro Max vs Pepsi Max (single-word fallback)",
			query:           "iPhone 16 Pro Max",
			hit:             productSearchHit{Name: "Pepsi Max 500ml", Description: "Refreshing zero sugar cola"},
			viaWordFallback: true,
			wantQuality:     "partial",
		},
		{
			name:            "iPhone 16 Pro Max vs Protein Bowl (pro substring)",
			query:           "iPhone 16 Pro Max",
			hit:             productSearchHit{Name: "Chicken Protein Bowl"},
			viaWordFallback: true,
			wantQuality:     "partial",
		},
		{
			name:            "iPhone 16 Pro Max vs exact product",
			query:           "iPhone 16 Pro Max",
			hit:             productSearchHit{Name: "Apple iPhone 16 Pro Max 256GB"},
			viaWordFallback: false,
			wantQuality:     "exact",
		},
		{
			name:            "Napa Extra vs Extra Cheese Pizza (single-word fallback)",
			query:           "Napa Extra",
			hit:             productSearchHit{Name: "Extra Cheese Pizza", Description: "Loaded with extra mozzarella"},
			viaWordFallback: true,
			wantQuality:     "partial",
		},
		{
			name:            "Napa Extra vs Napa Extra 500mg",
			query:           "Napa Extra",
			hit:             productSearchHit{Name: "Napa Extra 500mg + 65mg Tablet"},
			viaWordFallback: false,
			wantQuality:     "exact",
		},
		{
			name:            "Beef Biryani vs Old Dhaka Beef Biryani",
			query:           "Beef Biryani",
			hit:             productSearchHit{Name: "Old Dhaka Beef Biryani"},
			viaWordFallback: false,
			wantQuality:     "exact",
		},
		{
			name:            "Beef Biriyani synonym vs Old Dhaka Beef Biryani",
			query:           "Beef Biriyani",
			hit:             productSearchHit{Name: "Old Dhaka Beef Biryani"},
			viaWordFallback: false,
			wantQuality:     "exact",
		},
		{
			name:            "Sony WH-1000XM5 vs Wireless Headphones (description only)",
			query:           "Sony WH-1000XM5",
			hit:             productSearchHit{Name: "Budget Earbuds", Description: "Alternative to Sony headphones"},
			viaWordFallback: true,
			wantQuality:     "partial",
		},
		{
			name:            "Multi-word strong partial (2 of 3 tokens)",
			query:           "Spicy Chicken Burger",
			hit:             productSearchHit{Name: "Crispy Chicken Burger"},
			viaWordFallback: false,
			wantQuality:     "strong",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, score := classifyProductMatch(tc.query, tc.hit, tc.viaWordFallback)
			if got != tc.wantQuality {
				t.Fatalf("classifyProductMatch(%q, %q, fallback=%v) = (%q, %.2f); want %q",
					tc.query, tc.hit.Name, tc.viaWordFallback, got, score, tc.wantQuality)
			}
		})
	}
}

func TestScoreAndSortProductResult_OrdersExactStrongPartial(t *testing.T) {
	res := &search.SearchResult{
		Hits: []productSearchHit{
			{Name: "Extra Cheese Pizza"},
			{Name: "Crispy Chicken Burger"},
			{Name: "Spicy Chicken Burger Deluxe"},
		},
		TotalHits: 3,
	}
	scoreAndSortProductResult("Spicy Chicken Burger", res, false)
	hits := res.Hits.([]productSearchHit)
	if hits[0].MatchQuality != "exact" || hits[0].Name != "Spicy Chicken Burger Deluxe" {
		t.Fatalf("expected exact match first, got %+v", hits[0])
	}
	if hits[1].MatchQuality != "strong" || hits[1].Name != "Crispy Chicken Burger" {
		t.Fatalf("expected strong match second, got %+v", hits[1])
	}
	if hits[2].MatchQuality != "partial" || hits[2].Name != "Extra Cheese Pizza" {
		t.Fatalf("expected partial match third, got %+v", hits[2])
	}
}
