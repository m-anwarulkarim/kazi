package sourcing

import "math"

// CalculatePricing computes the full landed cost, sourcing commission (fixed / percentage / tiered),
// inbound buffer, last-mile fee, customer total, advance required, and balance on delivery.
// For Tier 1 (internal KAZI catalog), external commission & inbound buffer are 0.
func CalculatePricing(
	tier int,
	rawPriceMinor int64,
	rawShippingMinor int64,
	sourceCurrency string,
	targetCurrency string,
	settings *ResolvedSettings,
	rates FXRates,
) *PriceBreakdown {
	if settings == nil {
		settings = DefaultGlobalSettings()
	}
	if rawPriceMinor < 0 {
		rawPriceMinor = 0
	}
	if rawShippingMinor < 0 {
		rawShippingMinor = 0
	}

	convertedPrice, fx := ConvertMinor(rawPriceMinor, sourceCurrency, targetCurrency, rates)
	convertedShipping, _ := ConvertMinor(rawShippingMinor, sourceCurrency, targetCurrency, rates)
	sourceCostMinor := convertedPrice + convertedShipping

	if tier == 1 {
		return &PriceBreakdown{
			RawSourcePriceMinor:    rawPriceMinor,
			RawSourceShippingMinor: rawShippingMinor,
			SourceCurrency:         sourceCurrency,
			TargetCurrency:         targetCurrency,
			FXRateApplied:          fx,
			SourceCostMinor:        sourceCostMinor,
			CommissionMinor:        0,
			InboundShippingMinor:   0,
			LastMileFeeMinor:       0,
			TotalPriceMinor:        sourceCostMinor,
			AdvancePct:             0,
			AdvanceRequiredMinor:   0,
			BalanceOnDeliveryMinor: sourceCostMinor,
		}
	}

	settingsCurrency := settings.SettingsCurrency
	if settingsCurrency == "" {
		settingsCurrency = "BDT"
	}

	var commissionMinor int64
	switch settings.CommissionType {
	case "fixed":
		commissionMinor, _ = ConvertMinor(settings.CommissionFixed, settingsCurrency, targetCurrency, rates)
	case "tiered":
		for _, t := range settings.CommissionTiers {
			minConverted, _ := ConvertMinor(t.MinAmountMinor, settingsCurrency, targetCurrency, rates)
			minOk := sourceCostMinor >= minConverted
			maxOk := true
			if t.MaxAmountMinor != nil {
				maxConverted, _ := ConvertMinor(*t.MaxAmountMinor, settingsCurrency, targetCurrency, rates)
				maxOk = sourceCostMinor <= maxConverted
			}
			if minOk && maxOk {
				pctPart := int64(math.Round(float64(sourceCostMinor) * t.RatePct / 100.0))
				flatConverted, _ := ConvertMinor(t.FlatMinor, settingsCurrency, targetCurrency, rates)
				commissionMinor = pctPart + flatConverted
				break
			}
		}
	default: // "percentage"
		commissionMinor = int64(math.Round(float64(sourceCostMinor) * settings.CommissionPct / 100.0))
	}
	if commissionMinor < 0 {
		commissionMinor = 0
	}

	inbound, _ := ConvertMinor(settings.InboundShippingBuffer, settingsCurrency, targetCurrency, rates)
	if inbound < 0 {
		inbound = 0
	}
	lastMile, _ := ConvertMinor(settings.LastMileDeliveryFee, settingsCurrency, targetCurrency, rates)
	if lastMile < 0 {
		lastMile = 0
	}

	totalMinor := sourceCostMinor + commissionMinor + inbound + lastMile
	advPct := settings.CustomerAdvancePct
	if advPct < 0 {
		advPct = 0
	}
	if advPct > 100 {
		advPct = 100
	}
	advanceMinor := int64(math.Round(float64(totalMinor) * advPct / 100.0))
	balanceMinor := totalMinor - advanceMinor
	if balanceMinor < 0 {
		balanceMinor = 0
	}

	return &PriceBreakdown{
		RawSourcePriceMinor:    rawPriceMinor,
		RawSourceShippingMinor: rawShippingMinor,
		SourceCurrency:         sourceCurrency,
		TargetCurrency:         targetCurrency,
		FXRateApplied:          fx,
		SourceCostMinor:        sourceCostMinor,
		CommissionMinor:        commissionMinor,
		InboundShippingMinor:   inbound,
		LastMileFeeMinor:       lastMile,
		TotalPriceMinor:        totalMinor,
		AdvancePct:             advPct,
		AdvanceRequiredMinor:   advanceMinor,
		BalanceOnDeliveryMinor: balanceMinor,
	}
}
