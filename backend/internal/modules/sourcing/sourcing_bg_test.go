package sourcing

import "testing"

func TestComputeMerchantVisibleSourcePriceMinor(t *testing.T) {
	pb := &PriceBreakdown{
		SourceCostMinor: 1496,
		CommissionMinor: 224,
		ItemPriceMinor:  1720,
	}

	// 3rd-party merchant MUST see commission-included Source Price (1496 + 224 = 1720), never raw 1496
	gotThirdParty := ComputeMerchantVisibleSourcePriceMinor(pb, false)
	if gotThirdParty != 1720 {
		t.Fatalf("expected 3rd-party visible Source Price 1720, got %d", gotThirdParty)
	}

	// Platform-owned Master Affiliate store sees raw SourceCostMinor (1496)
	gotAffiliate := ComputeMerchantVisibleSourcePriceMinor(pb, true)
	if gotAffiliate != 1496 {
		t.Fatalf("expected platform affiliate raw cost 1496, got %d", gotAffiliate)
	}
}

func TestIsDeliveryPriceUnconfirmed(t *testing.T) {
	// Missing/unscraped shipping -> unconfirmed (true)
	if !IsDeliveryPriceUnconfirmed(0, false) {
		t.Fatalf("expected unconfirmed=true when raw shipping is 0 and not explicitly free")
	}
	// Explicit "Free shipping" -> confirmed (false)
	if IsDeliveryPriceUnconfirmed(0, true) {
		t.Fatalf("expected unconfirmed=false when page explicitly says free shipping")
	}
	// Positive scraped shipping -> confirmed (false)
	if IsDeliveryPriceUnconfirmed(499, false) {
		t.Fatalf("expected unconfirmed=false when positive shipping cost was scraped")
	}
}
