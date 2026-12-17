package sourcing

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

// SupplierFxXRay holds the Admin-only 2-hop currency conversion breakdown:
// Raw Supplier (e.g. CNY / EUR / GBP / USD) -> USD Intermediate (+ FX Fee %) -> Local Target Currency.
type SupplierFxXRay struct {
	RawSourcePriceMinor      int64   `json:"raw_source_price_minor"`
	RawShippingMinor         int64   `json:"raw_shipping_minor"`
	RawTotalMinor            int64   `json:"raw_total_minor"`
	RawCurrency              string  `json:"raw_currency"`
	USDBaseMinor             int64   `json:"usd_base_minor"`
	FXFeePct                 float64 `json:"fx_fee_pct"`
	FXFeeUSDMinor            int64   `json:"fx_fee_usd_minor"`
	USDWithFeeMinor          int64   `json:"usd_with_fee_minor"`
	TargetCurrency           string  `json:"target_currency"`
	ConvertedLocalMinor      int64   `json:"converted_local_minor"`
	RawToUSDRate             float64 `json:"raw_to_usd_rate"`
	USDToTargetRate          float64 `json:"usd_to_target_rate"`
	EffectiveRawToTargetRate float64 `json:"effective_raw_to_target_rate"`
	ChainLabel               string  `json:"chain_label"`
}

// LoadDefaultFXConversionFeePct loads sourcing.fx_conversion_fee_pct from system_settings (default 2.5%).
func LoadDefaultFXConversionFeePct(ctx context.Context, db *gorm.DB) float64 {
	if db == nil {
		return 2.5
	}
	var raw string
	err := db.WithContext(ctx).Raw(
		`SELECT value FROM system_settings WHERE key = 'sourcing.fx_conversion_fee_pct' LIMIT 1`,
	).Scan(&raw).Error
	if err != nil {
		return 2.5
	}
	clean := strings.Trim(strings.TrimSpace(raw), `"'`)
	if v, parseErr := strconv.ParseFloat(clean, 64); parseErr == nil && v >= 0 && v <= 25 {
		return v
	}
	return 2.5
}

// BuildSupplierFxXRay computes the exact 2-hop currency chain:
// 1. Raw Supplier Currency -> USD Intermediate
// 2. + FX Conversion Fee %
// 3. -> Target Local Currency (BDT, GBP, USD, etc.)
func BuildSupplierFxXRay(
	cfg FXConfig,
	rawPriceMinor int64,
	rawShippingMinor int64,
	rawCurrency string,
	targetCurrency string,
	fxFeePct float64,
) SupplierFxXRay {
	if rawPriceMinor < 0 {
		rawPriceMinor = 0
	}
	if rawShippingMinor < 0 {
		rawShippingMinor = 0
	}
	if fxFeePct < 0 {
		fxFeePct = 0
	}
	rawCur := strings.ToUpper(strings.TrimSpace(rawCurrency))
	if rawCur == "" {
		rawCur = "USD"
	}
	dstCur := strings.ToUpper(strings.TrimSpace(targetCurrency))
	if dstCur == "" {
		dstCur = "BDT"
	}
	rawTotal := rawPriceMinor + rawShippingMinor

	// Step 1: Raw -> USD Intermediate
	var usdBaseMinor int64
	var rawToUSDRate float64
	if rawCur == "USD" {
		usdBaseMinor = rawTotal
		rawToUSDRate = 1.0
	} else {
		usdBaseMinor, rawToUSDRate = ConvertMinorWithConfig(rawTotal, rawCur, "USD", cfg)
	}

	// Step 2: Apply FX Conversion Fee % on USD intermediate (skip fee only if rawCur == dstCur)
	appliedFeePct := fxFeePct
	if rawCur == dstCur {
		appliedFeePct = 0
	}
	fxFeeUSDMinor := int64(math.Round(float64(usdBaseMinor) * appliedFeePct / 100.0))
	usdWithFeeMinor := usdBaseMinor + fxFeeUSDMinor

	// Step 3: USD (+FX Fee) -> Target Local Currency
	var convertedLocalMinor int64
	var usdToTargetRate float64
	if dstCur == "USD" {
		convertedLocalMinor = usdWithFeeMinor
		usdToTargetRate = 1.0
	} else if rawCur == dstCur {
		convertedLocalMinor = rawTotal
		_, usdToTargetRate = ConvertMinorWithConfig(100, "USD", dstCur, cfg)
	} else {
		convertedLocalMinor, usdToTargetRate = ConvertMinorWithConfig(usdWithFeeMinor, "USD", dstCur, cfg)
	}

	effectiveRate := 1.0
	if rawTotal > 0 {
		effectiveRate = float64(convertedLocalMinor) / float64(rawTotal)
	} else if rawToUSDRate > 0 && usdToTargetRate > 0 {
		effectiveRate = rawToUSDRate * (1.0 + appliedFeePct/100.0) * usdToTargetRate
	}

	chainLabel := formatFxChainLabel(rawTotal, rawCur, usdBaseMinor, appliedFeePct, usdWithFeeMinor, convertedLocalMinor, dstCur)

	return SupplierFxXRay{
		RawSourcePriceMinor:      rawPriceMinor,
		RawShippingMinor:         rawShippingMinor,
		RawTotalMinor:            rawTotal,
		RawCurrency:              rawCur,
		USDBaseMinor:             usdBaseMinor,
		FXFeePct:                 appliedFeePct,
		FXFeeUSDMinor:            fxFeeUSDMinor,
		USDWithFeeMinor:          usdWithFeeMinor,
		TargetCurrency:           dstCur,
		ConvertedLocalMinor:      convertedLocalMinor,
		RawToUSDRate:             rawToUSDRate,
		USDToTargetRate:          usdToTargetRate,
		EffectiveRawToTargetRate: math.Round(effectiveRate*1e6) / 1e6,
		ChainLabel:               chainLabel,
	}
}

func currencySymbol(code string) string {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "CNY", "JPY":
		return "¥"
	case "USD":
		return "$"
	case "GBP":
		return "£"
	case "EUR":
		return "€"
	case "BDT":
		return "৳"
	case "INR":
		return "₹"
	case "AED":
		return "AED "
	case "SAR":
		return "SAR "
	default:
		return strings.ToUpper(code) + " "
	}
}

func formatMajorAmount(minor int64, cur string) string {
	sym := currencySymbol(cur)
	major := float64(minor) / 100.0
	if strings.EqualFold(cur, "BDT") {
		return fmt.Sprintf("%s%.0f", sym, math.Round(major))
	}
	return fmt.Sprintf("%s%.2f", sym, major)
}

func formatFxChainLabel(
	rawTotal int64, rawCur string,
	usdBase int64, fxFeePct float64, usdWithFee int64,
	localMinor int64, dstCur string,
) string {
	rawPart := fmt.Sprintf("%s %s", formatMajorAmount(rawTotal, rawCur), rawCur)
	usdBasePart := fmt.Sprintf("%s USD", formatMajorAmount(usdBase, "USD"))
	localPart := fmt.Sprintf("%s %s", formatMajorAmount(localMinor, dstCur), dstCur)

	if fxFeePct > 0 {
		feeStr := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", fxFeePct), "0"), ".")
		return fmt.Sprintf("%s → %s (+%s%% FX = %s) → %s",
			rawPart, usdBasePart, feeStr, formatMajorAmount(usdWithFee, "USD"), localPart)
	}
	return fmt.Sprintf("%s → %s → %s", rawPart, usdBasePart, localPart)
}

// persistOrderFxXRay populates the 2-hop FX X-Ray columns on a newly inserted external_sourcing_orders row.
func (h *Handler) persistOrderFxXRay(
	ctx context.Context,
	orderID any,
	cand *SourcingCandidate,
	pricing *PriceBreakdown,
	vendorName string,
	vendorPhone string,
) {
	if h == nil || h.engine == nil || h.engine.db == nil || pricing == nil {
		return
	}
	fxCfg := LoadFXConfig(ctx, h.engine.db)
	fxFeePct := LoadDefaultFXConversionFeePct(ctx, h.engine.db)
	rawCur := pricing.SourceCurrency
	if rawCur == "" {
		rawCur = pricing.TargetCurrency
	}
	unconfirmed := false
	if cand != nil {
		unconfirmed = cand.DeliveryPriceUnconfirmed
	}
	xray := BuildSupplierFxXRay(
		fxCfg,
		pricing.RawSourcePriceMinor,
		pricing.RawSourceShippingMinor,
		rawCur,
		pricing.TargetCurrency,
		fxFeePct,
	)
	_ = h.engine.db.WithContext(ctx).Exec(`
		UPDATE external_sourcing_orders
		SET raw_source_price_minor = ?,
		    raw_source_currency = ?,
		    raw_shipping_minor = ?,
		    usd_intermediate_minor = ?,
		    fx_fee_pct = ?,
		    fx_rate_applied = ?,
		    delivery_price_unconfirmed = ?,
		    vendor_name = COALESCE(NULLIF(?, ''), vendor_name),
		    vendor_phone = COALESCE(NULLIF(?, ''), vendor_phone),
		    updated_at = NOW()
		WHERE id = ?
	`,
		xray.RawSourcePriceMinor,
		xray.RawCurrency,
		xray.RawShippingMinor,
		xray.USDWithFeeMinor,
		xray.FXFeePct,
		xray.EffectiveRawToTargetRate,
		unconfirmed,
		strings.TrimSpace(vendorName),
		strings.TrimSpace(vendorPhone),
		orderID,
	).Error
}
