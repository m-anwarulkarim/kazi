package order

import "testing"

func TestMarketFrom(t *testing.T) {
	m := marketFrom("gb", "gbp", `{"vat_percent":20,"payment_methods":["card","Apple_Pay","wallet"]}`, "miles")
	if m.Code != "GB" || m.Currency != "GBP" || m.VATPercent == nil || *m.VATPercent != 20 {
		t.Fatalf("bad market %+v", m)
	}
	if !m.methodAllowed("apple_pay") || m.methodAllowed("cod") || m.methodAllowed("bkash") {
		t.Fatal("UK must allow apple_pay and refuse cod/bkash")
	}
}

func TestMarketFallbacks(t *testing.T) {
	if got := marketFrom("", "", "{}", "km"); got.Code != "BD" || got.Currency != "BDT" {
		t.Fatalf("empty must fall back to BD, got %+v", got)
	}
	bd := marketFrom("BD", "BDT", `not json`, "km")
	if bd.VATPercent != nil || !bd.methodAllowed("cod") {
		t.Fatal("unparseable config must not restrict BD")
	}
}

// TestMarketDistanceUnit covers the mile/km conversion used by the merchant-level
// max_delivery_radius override and free-delivery-radius pricing (Part 3 Task 1).
func TestMarketDistanceUnit(t *testing.T) {
	uk := marketFrom("GB", "GBP", `{}`, "miles")
	if uk.distanceUnitOrDefault() != "miles" {
		t.Fatalf("expected miles, got %q", uk.distanceUnitOrDefault())
	}
	bd := marketFrom("BD", "BDT", `{}`, "")
	if bd.distanceUnitOrDefault() != "km" {
		t.Fatalf("empty distance_unit must default to km, got %q", bd.distanceUnitOrDefault())
	}
	if got := milesToKm(1); got < 1.609 || got > 1.610 {
		t.Fatalf("1 mile should be ~1.60934 km, got %v", got)
	}
}

func TestFilterByMarket(t *testing.T) {
	uk := marketFrom("GB", "GBP", `{"payment_methods":["card","apple_pay","wallet"]}`, "miles")
	got := filterByMarket([]string{"cod", "bkash", "card", "wallet", "apple_pay"}, uk)
	if len(got) != 3 || got[0] != "card" || got[1] != "wallet" || got[2] != "apple_pay" {
		t.Fatalf("got %v", got)
	}
	if len(filterByMarket([]string{"cod", "bkash"}, defaultMarket)) != 2 {
		t.Fatal("BD default must keep every method")
	}
}
