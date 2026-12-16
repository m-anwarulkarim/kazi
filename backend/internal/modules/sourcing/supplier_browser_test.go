package sourcing

import "testing"

func TestParseShopifyProductsJSON(t *testing.T) {
	raw := []byte(`{"products":[{"title":"Ceramic Kettle","handle":"ceramic-kettle","body_html":"<p>Fast boil &amp; cordless</p>","vendor":"KaziHome","variants":[{"price":"24.99","sku":"CK-01","available":true}],"images":[{"src":"https://cdn.example.com/k.jpg"}]}]}`)
	items := ParseShopifyProductsJSON(raw, "example.co.uk", "GBP", "")
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}
	if items[0].PriceMinor != 2499 || items[0].SKU != "CK-01" || items[0].Description != "Fast boil & cordless" {
		t.Fatalf("unexpected parsed item: %+v", items[0])
	}
}

func TestParseWooCommerceStoreJSON(t *testing.T) {
	raw := []byte(`[{"name":"Hybrid Tomato Seed &#8211; 10g","permalink":"https://abseed.com.bd/product/tomato","sku":"AB-10","short_description":"<p>High yield</p>","is_in_stock":true,"prices":{"price":"350","currency_code":"BDT","currency_minor_unit":0},"images":[{"src":"https://abseed.com.bd/img.jpg"}]}]`)
	items := ParseWooCommerceStoreJSON(raw, "BDT")
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}
	if items[0].PriceMinor != 35000 || items[0].Currency != "BDT" || items[0].Title != "Hybrid Tomato Seed - 10g" {
		t.Fatalf("unexpected woo item: %+v", items[0])
	}
}

func TestParsePriceToMinor(t *testing.T) {
	if got := parsePriceToMinor("£19.50"); got != 1950 {
		t.Fatalf("got %d, want 1950", got)
	}
	if got := parsePriceToMinor("৳ 1,250"); got != 125000 {
		t.Fatalf("got %d, want 125000", got)
	}
}
