package sourcing

import (
	"context"
	"math"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func applyAdvanceTerms(pb *PriceBreakdown, targetCurrency string, settings *ResolvedSettings, rates FXRates) {
	if pb == nil {
		return
	}
	if settings == nil {
		settings = DefaultGlobalSettings()
	}

	pb.DeliveryChargeMinor = pb.InboundShippingMinor + pb.LastMileFeeMinor
	itemPrice := pb.TotalPriceMinor - pb.DeliveryChargeMinor
	if itemPrice < 0 {
		itemPrice = 0
	}
	pb.ItemPriceMinor = itemPrice

	settingsCurrency := settings.SettingsCurrency
	if settingsCurrency == "" {
		settingsCurrency = "BDT"
	}

	if settings.AdvanceTiersEnabled && len(settings.AdvanceTiers) > 0 {
		for _, t := range settings.AdvanceTiers {
			minConverted, _ := ConvertMinor(t.MinAmountMinor, settingsCurrency, targetCurrency, rates)
			minOk := pb.TotalPriceMinor >= minConverted
			maxOk := true
			if t.MaxAmountMinor != nil {
				maxConverted, _ := ConvertMinor(*t.MaxAmountMinor, settingsCurrency, targetCurrency, rates)
				maxOk = pb.TotalPriceMinor <= maxConverted
			}
			if minOk && maxOk {
				mode := strings.ToLower(strings.TrimSpace(t.Mode))
				switch mode {
				case "full_payment":
					pb.AdvanceMode = "full_payment"
					pb.AdvancePct = 100
					pb.AdvanceRequiredMinor = pb.TotalPriceMinor
					pb.BalanceOnDeliveryMinor = 0
					pb.RequiresAdminQuote = false
				case "admin_quote":
					pct := t.AdvancePct
					if pct < 0 {
						pct = 0
					}
					if pct > 100 {
						pct = 100
					}
					adv := int64(math.Round(float64(pb.TotalPriceMinor) * pct / 100.0))
					bal := pb.TotalPriceMinor - adv
					if bal < 0 {
						bal = 0
					}
					pb.AdvanceMode = "admin_quote"
					pb.RequiresAdminQuote = true
					pb.AdvancePct = pct
					pb.AdvanceRequiredMinor = adv
					pb.BalanceOnDeliveryMinor = bal
				default: // "advance"
					pct := t.AdvancePct
					if pct < 0 {
						pct = 0
					}
					if pct > 100 {
						pct = 100
					}
					adv := int64(math.Round(float64(pb.TotalPriceMinor) * pct / 100.0))
					bal := pb.TotalPriceMinor - adv
					if bal < 0 {
						bal = 0
					}
					pb.AdvanceMode = "advance"
					pb.RequiresAdminQuote = false
					pb.AdvancePct = pct
					pb.AdvanceRequiredMinor = adv
					pb.BalanceOnDeliveryMinor = bal
				}
				return
			}
		}
	}

	advPct := settings.CustomerAdvancePct
	if advPct < 0 {
		advPct = 0
	}
	if advPct > 100 {
		advPct = 100
	}
	advanceMinor := int64(math.Round(float64(pb.TotalPriceMinor) * advPct / 100.0))
	balanceMinor := pb.TotalPriceMinor - advanceMinor
	if balanceMinor < 0 {
		balanceMinor = 0
	}
	pb.AdvancePct = advPct
	pb.AdvanceRequiredMinor = advanceMinor
	pb.BalanceOnDeliveryMinor = balanceMinor
	pb.RequiresAdminQuote = false
	if advPct >= 100 {
		pb.AdvanceMode = "full_payment"
	} else {
		pb.AdvanceMode = "advance"
	}
}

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
			ItemPriceMinor:         sourceCostMinor,
			DeliveryChargeMinor:    0,
			TotalPriceMinor:        sourceCostMinor,
			AdvanceMode:            "advance",
			RequiresAdminQuote:     false,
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

	pb := &PriceBreakdown{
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
	}
	applyAdvanceTerms(pb, targetCurrency, settings, rates)
	return pb
}

// ApplyPricingBrain applies the Admin-configured Gap-Sharing Rule (percentage or fixed with minimum margin floor)
// and recomputes item/delivery split and tiered advance payment slots.
func ApplyPricingBrain(pb *PriceBreakdown, priorBaselineMinor int64, targetCurrency string, settings *ResolvedSettings, rates FXRates) {
	if pb == nil {
		return
	}
	if settings == nil {
		settings = DefaultGlobalSettings()
	}

	pb.DeliveryChargeMinor = pb.InboundShippingMinor + pb.LastMileFeeMinor
	if pb.TotalPriceMinor >= pb.DeliveryChargeMinor {
		pb.ItemPriceMinor = pb.TotalPriceMinor - pb.DeliveryChargeMinor
	} else {
		pb.ItemPriceMinor = 0
	}

	if settings.GapSharingEnabled && priorBaselineMinor > pb.TotalPriceMinor && pb.SourceCostMinor > 0 {
		minMarginFloor := pb.SourceCostMinor + pb.DeliveryChargeMinor + int64(math.Round(float64(pb.SourceCostMinor)*settings.GapMinMarginPct/100.0))
		gap := priorBaselineMinor - (pb.SourceCostMinor + pb.DeliveryChargeMinor)
		if gap > 0 {
			settingsCurrency := settings.SettingsCurrency
			if settingsCurrency == "" {
				settingsCurrency = "BDT"
			}
			var targetOffer int64
			if strings.EqualFold(strings.TrimSpace(settings.GapShareMode), "fixed") {
				buyerFixedConverted, _ := ConvertMinor(settings.GapBuyerFixedMinor, settingsCurrency, targetCurrency, rates)
				targetOffer = priorBaselineMinor - buyerFixedConverted
			} else {
				targetOffer = priorBaselineMinor - int64(math.Round(float64(gap)*settings.GapBuyerSharePct/100.0))
			}
			if targetOffer < minMarginFloor {
				targetOffer = minMarginFloor
			}
			if targetOffer > priorBaselineMinor {
				targetOffer = priorBaselineMinor
			}
			if targetOffer < priorBaselineMinor && targetOffer >= minMarginFloor {
				pb.TotalPriceMinor = targetOffer
				if targetOffer >= pb.DeliveryChargeMinor {
					pb.ItemPriceMinor = targetOffer - pb.DeliveryChargeMinor
				} else {
					pb.ItemPriceMinor = 0
				}
				pb.PriorBaselineMinor = priorBaselineMinor
				pb.GapDiscountMinor = priorBaselineMinor - targetOffer
				pb.GapSharingApplied = true
			}
		}
	}

	applyAdvanceTerms(pb, targetCurrency, settings, rates)
}

// LookupPriorBaselineMinor performs a safe, non-fatal DB lookup for the buyer's prior purchase/catalog
// baseline price for a matching item, converted to targetCurrency.
func LookupPriorBaselineMinor(
	ctx context.Context,
	db *gorm.DB,
	customerID *uuid.UUID,
	merchantID *uuid.UUID,
	normalizedQuery string,
	targetCurrency string,
	fxCfg FXConfig,
) int64 {
	if db == nil {
		return 0
	}
	q := strings.ToLower(strings.TrimSpace(normalizedQuery))
	if q == "" {
		return 0
	}
	pattern := "%" + q + "%"

	if customerID != nil && *customerID != uuid.Nil {
		var row struct {
			UnitPriceMinor int64  `gorm:"column:unit_price_minor"`
			Currency       string `gorm:"column:currency"`
		}
		err := db.WithContext(ctx).Raw(`
			SELECT (total_price_minor / GREATEST(COALESCE(quantity, 1), 1)) AS unit_price_minor,
			       COALESCE(NULLIF(UPPER(currency), ''), 'BDT') AS currency
			FROM external_sourcing_orders
			WHERE customer_id = ?
			  AND LOWER(COALESCE(product_snapshot->>'title', '')) LIKE ?
			  AND status NOT IN ('cancelled', 'refunded')
			  AND total_price_minor > 0
			ORDER BY created_at DESC
			LIMIT 1
		`, *customerID, pattern).Scan(&row).Error
		if err == nil && row.UnitPriceMinor > 0 {
			converted, _ := ConvertMinorWithConfig(row.UnitPriceMinor, row.Currency, targetCurrency, fxCfg)
			return converted
		}
	} else if merchantID != nil && *merchantID != uuid.Nil {
		var row struct {
			UnitPriceMinor int64  `gorm:"column:unit_price_minor"`
			Currency       string `gorm:"column:currency"`
		}
		err := db.WithContext(ctx).Raw(`
			SELECT COALESCE(NULLIF(sourcing_source_cost_minor, 0), NULLIF(cost_price, 0), price) AS unit_price_minor,
			       COALESCE(NULLIF(UPPER(currency), ''), 'BDT') AS currency
			FROM products
			WHERE merchant_id = ?
			  AND deleted_at IS NULL
			  AND LOWER(name) LIKE ?
			  AND COALESCE(NULLIF(sourcing_source_cost_minor, 0), NULLIF(cost_price, 0), price) > 0
			ORDER BY updated_at DESC
			LIMIT 1
		`, *merchantID, pattern).Scan(&row).Error
		if err == nil && row.UnitPriceMinor > 0 {
			converted, _ := ConvertMinorWithConfig(row.UnitPriceMinor, row.Currency, targetCurrency, fxCfg)
			return converted
		}
	}

	return 0
}
