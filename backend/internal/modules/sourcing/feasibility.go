package sourcing

import (
	"fmt"
	"strings"
)

// InferOriginCountry infers an ISO2 country code from a supplier's domain/URL TLD
// or currency, falling back to targetCountry.
func InferOriginCountry(domainOrURL, currency, targetCountry string) string {
	host := NormalizeDomain(domainOrURL)
	if host != "" {
		tldRules := []struct {
			suffix  string
			country string
		}{
			{".co.uk", "GB"},
			{".uk", "GB"},
			{".com.bd", "BD"},
			{".bd", "BD"},
			{".com.au", "AU"},
			{".au", "AU"},
			{".de", "DE"},
			{".fr", "FR"},
			{".ae", "AE"},
			{".sa", "SA"},
			{".in", "IN"},
			{".ca", "CA"},
			{".jp", "JP"},
			{".cn", "CN"},
		}
		for _, rule := range tldRules {
			if strings.HasSuffix(host, rule.suffix) {
				return rule.country
			}
		}
	}

	switch strings.ToUpper(strings.TrimSpace(currency)) {
	case "GBP":
		return "GB"
	case "BDT":
		return "BD"
	case "USD":
		return "US"
	case "EUR":
		return "DE"
	case "AED":
		return "AE"
	case "SAR":
		return "SA"
	case "INR":
		return "IN"
	}

	tc := strings.ToUpper(strings.TrimSpace(targetCountry))
	if tc != "" {
		return tc
	}
	return "BD"
}

// EvaluateDeliveryFeasibility checks whether a candidate from originCountry can be delivered
// to targetCountry under Admin's delivery policy, and returns (deliverable, deliveryMethod, etaLabel, reason).
func EvaluateDeliveryFeasibility(originCountry, targetCountry string, settings *ResolvedSettings) (deliverable bool, deliveryMethod string, etaLabel string, reason string) {
	if settings == nil {
		settings = DefaultGlobalSettings()
	}
	origin := strings.ToUpper(strings.TrimSpace(originCountry))
	target := strings.ToUpper(strings.TrimSpace(targetCountry))

	deliveryMethod = strings.ToLower(strings.TrimSpace(settings.DefaultDeliveryMethod))
	switch deliveryMethod {
	case "seller_direct", "own_fleet", "courier_api":
	default:
		deliveryMethod = "own_fleet"
	}

	minD := settings.DefaultETADaysMin
	if minD <= 0 {
		minD = 2
	}
	maxD := settings.DefaultETADaysMax
	if maxD <= 0 {
		maxD = 5
	}
	if maxD < minD {
		maxD = minD
	}

	if origin == "" || target == "" || origin == target {
		etaLabel = fmt.Sprintf("%d-%d days (Local)", minD, maxD)
	} else {
		etaLabel = fmt.Sprintf("%d-%d days (Cross-Border from %s)", minD+3, maxD+5, origin)
	}

	if origin != "" {
		for _, b := range settings.BlockedOriginCountries {
			if strings.EqualFold(strings.TrimSpace(b), origin) {
				return false, deliveryMethod, etaLabel, fmt.Sprintf("Origin country %s is blocked by Admin delivery policy", origin)
			}
		}
		if len(settings.DeliverableOriginCountries) > 0 {
			allowed := false
			for _, a := range settings.DeliverableOriginCountries {
				if strings.EqualFold(strings.TrimSpace(a), origin) {
					allowed = true
					break
				}
			}
			if !allowed {
				return false, deliveryMethod, etaLabel, fmt.Sprintf("Origin country %s is not in Admin deliverable origins", origin)
			}
		}
	}

	return true, deliveryMethod, etaLabel, ""
}

// EvaluateMerchantAutoApprove determines whether a merchant product import can be auto-approved
// based on Admin's merchant_import_approval_mode and auto_approve_limit_minor (FX-converted to targetCurrency).
func EvaluateMerchantAutoApprove(sellingPriceMinor int64, targetCurrency string, settings *ResolvedSettings, fxCfg FXConfig) (autoApprove bool, limitConvertedMinor *int64, reason string) {
	if settings == nil {
		settings = DefaultGlobalSettings()
	}
	if settings.MerchantImportApprovalMode != "auto_approve" {
		return false, nil, "Admin review required by store policy"
	}
	if settings.AutoApproveLimitMinor == nil {
		return true, nil, ""
	}
	if *settings.AutoApproveLimitMinor <= 0 {
		zero := int64(0)
		return false, &zero, "Auto-approve limit is 0 — all imports require Admin review"
	}

	settingsCur := settings.SettingsCurrency
	if strings.TrimSpace(settingsCur) == "" {
		settingsCur = "BDT"
	}
	convertedLimit, _ := ConvertMinorWithConfig(*settings.AutoApproveLimitMinor, settingsCur, targetCurrency, fxCfg)
	if sellingPriceMinor <= convertedLimit {
		return true, &convertedLimit, ""
	}
	return false, &convertedLimit, "Exceeds store auto-approve limit — submitted for Admin review & quotation"
}
