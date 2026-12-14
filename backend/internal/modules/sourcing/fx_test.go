package sourcing

import (
	"math"
	"testing"
)

func almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestApplyFXMarkup(t *testing.T) {
	// Percentage mode: 100 * (1 + 2.5/100) = 102.5
	if got := ApplyFXMarkup(100.0, "percentage", 2.5, 99.0); !almostEqual(got, 102.5, 1e-9) {
		t.Fatalf("percentage markup mismatch: expected 102.5, got %.6f", got)
	}

	// Fixed mode: 161.30 + 0.50 = 161.80
	if got := ApplyFXMarkup(161.30, "fixed", 10.0, 0.50); !almostEqual(got, 161.80, 1e-9) {
		t.Fatalf("fixed markup mismatch: expected 161.80, got %.6f", got)
	}

	// Both mode: 161.30 * (1 + 1.0/100) + 0.50 = 162.913 + 0.50 = 163.413
	if got := ApplyFXMarkup(161.30, "both", 1.0, 0.50); !almostEqual(got, 163.413, 1e-9) {
		t.Fatalf("both markup mismatch: expected 163.413, got %.6f", got)
	}

	// Guard: effectiveRate <= 0 falls back to rawRate
	if got := ApplyFXMarkup(1.25, "fixed", 0, -5.0); !almostEqual(got, 1.25, 1e-9) {
		t.Fatalf("negative effectiveRate guard failed: expected 1.25, got %.6f", got)
	}
}

func TestResolveEffectiveFXRate_DualMode(t *testing.T) {
	baseCfg := FXConfig{
		Mode: "base_pivot",
		Currencies: map[string]FXCurrencyConfig{
			"BDT": {RateFromBDT: 1.0, MarkupMode: "percentage", CommissionPct: 0, FixedMarkup: 0},
			"GBP": {RateFromBDT: 1.0 / 161.30, MarkupMode: "fixed", CommissionPct: 0, FixedMarkup: 0.50},
			"USD": {RateFromBDT: 1.0 / 120.0, MarkupMode: "percentage", CommissionPct: 2.0, FixedMarkup: 0},
			"EUR": {RateFromBDT: 1.0 / 130.0, MarkupMode: "both", CommissionPct: 1.5, FixedMarkup: 0.25},
		},
		PairRates: map[string]float64{
			"GBP->BDT": 161.30,
			"USD->EUR": 0.92,
		},
	}

	// 1. base_pivot: GBP -> BDT uses (1.0 / (1/161.30)) = 161.30, target is BDT so GBP's fixed markup (+0.50) applies => 161.80
	ratePivot := ResolveEffectiveFXRate("GBP", "BDT", baseCfg)
	if !almostEqual(ratePivot, 161.80, 1e-6) {
		t.Fatalf("base_pivot GBP->BDT fixed markup mismatch: expected 161.80, got %.6f", ratePivot)
	}

	// 2. base_pivot: USD -> EUR uses (1/130) / (1/120) = 120/130 = 0.92307692...
	// EUR markup is "both": 0.92307692 * 1.015 + 0.25
	expectedPivotUSDEUR := (120.0/130.0)*1.015 + 0.25
	ratePivotUSDEUR := ResolveEffectiveFXRate("USD", "EUR", baseCfg)
	if !almostEqual(ratePivotUSDEUR, expectedPivotUSDEUR, 1e-6) {
		t.Fatalf("base_pivot USD->EUR both markup mismatch: expected %.6f, got %.6f", expectedPivotUSDEUR, ratePivotUSDEUR)
	}

	// 3. direct_pair: USD -> EUR uses direct pair 0.92 + EUR's "both" markup (0.92 * 1.015 + 0.25 = 1.1838)
	directCfg := baseCfg
	directCfg.Mode = "direct_pair"
	expectedDirectUSDEUR := 0.92*1.015 + 0.25
	rateDirectUSDEUR := ResolveEffectiveFXRate("USD", "EUR", directCfg)
	if !almostEqual(rateDirectUSDEUR, expectedDirectUSDEUR, 1e-6) {
		t.Fatalf("direct_pair USD->EUR both markup mismatch: expected %.6f, got %.6f", expectedDirectUSDEUR, rateDirectUSDEUR)
	}

	// 4. direct_pair fallback to base_pivot when pair is missing (EUR -> USD is not in PairRates)
	// base_pivot raw = (1/120) / (1/130) = 130/120 = 1.083333..., target USD has percentage 2.0%
	expectedFallbackEURUSD := (130.0 / 120.0) * 1.02
	rateFallbackEURUSD := ResolveEffectiveFXRate("EUR", "USD", directCfg)
	if !almostEqual(rateFallbackEURUSD, expectedFallbackEURUSD, 1e-6) {
		t.Fatalf("direct_pair missing fallback mismatch: expected %.6f, got %.6f", expectedFallbackEURUSD, rateFallbackEURUSD)
	}

	// 5. ConvertMinorWithConfig: 1000 pence (£10.00) -> BDT at 161.80 = 161800 paisa (৳1618.00)
	minor, effFX := ConvertMinorWithConfig(1000, "GBP", "BDT", directCfg)
	if minor != 161800 || !almostEqual(effFX, 161.80, 1e-6) {
		t.Fatalf("ConvertMinorWithConfig GBP->BDT mismatch: got minor=%d fx=%.6f, expected 161800 / 161.80", minor, effFX)
	}
}
