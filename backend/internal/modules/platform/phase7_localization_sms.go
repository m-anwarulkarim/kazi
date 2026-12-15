package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

func (h *Handler) RegisterPhase7Routes(api chi.Router, authMw, optMw func(http.Handler) http.Handler) {
	// Multi-Currency FX & Geo Tax Rules
	api.Route("/localization", func(loc chi.Router) {
		loc.Get("/currencies", h.ListCurrencyRates)
		loc.Get("/quote", h.QuoteCurrencyAmount)

		loc.Group(func(p chi.Router) {
			p.Use(authMw)
			p.Get("/preferences", h.GetMyAccessibilityPrefs)
			p.Put("/preferences", h.SaveMyAccessibilityPrefs)
		})
	})

	// Merchant FX Rate-Drop Protection (authenticated merchant owner/staff)
	api.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Get("/restaurants/my/fx-protection", h.GetMyFXProtection)
		p.Put("/restaurants/my/fx-protection", h.UpdateMyFXProtection)
		p.Post("/restaurants/my/fx-protection/decision", h.SubmitMyFXProtectionDecision)
	})

	// AI Real-Time Translation for Menu Items & Rider/Customer Chat
	api.With(optMw).Post("/ai/translate", h.AITranslateText)

	// Feature-Phone Inbound SMS Ordering Webhook
	api.Post("/webhooks/sms/inbound", h.HandleInboundSMSOrder)
}

func (h *Handler) RegisterPhase7AdminRoutes(p chi.Router) {
	p.Get("/localization/currencies", h.AdminListCurrencyRates)
	p.Put("/localization/base-currency", h.AdminSetBaseCurrency)
	p.Put("/localization/fx-mode", h.AdminSetFXMode)
	p.Put("/localization/pair-rates", h.AdminUpsertPairRate)
	p.Get("/localization/fx-schedule", h.AdminGetFXSchedule)
	p.Put("/localization/fx-schedule", h.AdminUpdateFXSchedule)
	p.Post("/localization/currencies/sync", h.AdminSyncCurrencyRates)
	p.Put("/localization/currencies/{code}", h.AdminUpdateCurrencyRate)
	p.Get("/sms-orders", h.AdminListSMSOrders)
}

// ── 1. Multi-Currency FX Rates & Regional Tax/Commission ───────────────

type currencyRateRow struct {
	Currency         string    `json:"currency"`
	Name             string    `json:"name"`
	Symbol           string    `json:"symbol"`
	RateFromBDT      float64   `json:"rate_from_bdt"`
	RateFromUSD      float64   `json:"rate_from_usd"`
	RateFromBase     float64   `json:"rate_from_base" gorm:"-"`
	VatPct           float64   `json:"vat_pct"`
	CommissionPct    float64   `json:"commission_pct"`
	MarkupMode       string    `json:"markup_mode"`
	FixedMarkup      float64   `json:"fixed_markup"`
	AutoSync         bool      `json:"auto_sync"`
	CountryCode      string    `json:"country_code"`
	IsActive         bool      `json:"is_active"`
	IsManualOverride bool      `json:"is_manual_override"`
	Source           string    `json:"source"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type CurrencyPairRateRow struct {
	SourceCurrency   string    `json:"source_currency"`
	TargetCurrency   string    `json:"target_currency"`
	Rate             float64   `json:"rate"`
	IsManualOverride bool      `json:"is_manual_override"`
	Source           string    `json:"source"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// applyFXMarkup applies percentage, fixed, or combined spread math to a raw 1-unit exchange rate.
// Mirrors sourcing.ApplyFXMarkup and frontend I18nEngine.applyFXMarkup identically.
func applyFXMarkup(rawRate float64, markupMode string, commissionPct, fixedMarkup float64) float64 {
	if rawRate <= 0 {
		return rawRate
	}
	mode := strings.ToLower(strings.TrimSpace(markupMode))
	if mode == "" {
		mode = "percentage"
	}
	effectiveRate := rawRate
	switch mode {
	case "fixed":
		effectiveRate = rawRate + fixedMarkup
	case "both":
		effectiveRate = rawRate*(1.0+commissionPct/100.0) + fixedMarkup
	default: // "percentage"
		effectiveRate = rawRate * (1.0 + commissionPct/100.0)
	}
	if effectiveRate <= 0 {
		return rawRate
	}
	return effectiveRate
}

func (h *Handler) getBaseCurrency(ctx context.Context) string {
	if h == nil || h.db == nil {
		return "USD"
	}
	var raw string
	if err := h.db.WithContext(ctx).Raw(
		`SELECT value FROM system_settings WHERE key = 'localization.base_currency' LIMIT 1`,
	).Scan(&raw).Error; err == nil {
		clean := strings.ToUpper(strings.Trim(strings.TrimSpace(raw), `"'`))
		if len(clean) == 3 {
			return clean
		}
	}
	return "USD"
}

func (h *Handler) getFXConversionMode(ctx context.Context) string {
	if h == nil || h.db == nil {
		return "base_pivot"
	}
	var raw string
	if err := h.db.WithContext(ctx).Raw(
		`SELECT value FROM system_settings WHERE key = 'localization.fx_conversion_mode' LIMIT 1`,
	).Scan(&raw).Error; err == nil {
		clean := strings.ToLower(strings.Trim(strings.TrimSpace(raw), `"'`))
		if clean == "direct_pair" {
			return "direct_pair"
		}
	}
	return "base_pivot"
}

func (h *Handler) listCurrencyPairRates(ctx context.Context) []CurrencyPairRateRow {
	pairs := []CurrencyPairRateRow{}
	if h == nil || h.db == nil {
		return pairs
	}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT UPPER(source_currency) AS source_currency,
		       UPPER(target_currency) AS target_currency,
		       rate,
		       COALESCE(is_manual_override, false) AS is_manual_override,
		       COALESCE(NULLIF(source, ''), 'live_sync') AS source,
		       updated_at
		FROM currency_pair_rates
		ORDER BY source_currency ASC, target_currency ASC
	`).Scan(&pairs).Error
	if pairs == nil {
		pairs = []CurrencyPairRateRow{}
	}
	return pairs
}

func attachRateFromBase(rates []currencyRateRow, baseCur string) {
	baseUSD := 1.0
	for _, r := range rates {
		if strings.EqualFold(r.Currency, baseCur) && r.RateFromUSD > 0 {
			baseUSD = r.RateFromUSD
			break
		}
	}
	for i := range rates {
		if strings.EqualFold(rates[i].Currency, baseCur) {
			rates[i].RateFromBase = 1.0
		} else if rates[i].RateFromUSD > 0 && baseUSD > 0 {
			rates[i].RateFromBase = math.Round((rates[i].RateFromUSD/baseUSD)*1000000) / 1000000
		} else {
			rates[i].RateFromBase = rates[i].RateFromBDT
		}
	}
}

func (h *Handler) ListCurrencyRates(w http.ResponseWriter, r *http.Request) {
	baseCur := h.getBaseCurrency(r.Context())
	fxMode := h.getFXConversionMode(r.Context())
	var rates []currencyRateRow
	_ = h.db.Raw(`
		SELECT currency, name, symbol, rate_from_bdt,
		       COALESCE(NULLIF(rate_from_usd, 0), 1.0) AS rate_from_usd,
		       vat_pct, commission_pct,
		       COALESCE(NULLIF(markup_mode, ''), 'percentage') AS markup_mode,
		       COALESCE(fixed_markup, 0) AS fixed_markup,
		       COALESCE(auto_sync, true) AS auto_sync,
		       country_code, is_active,
		       COALESCE(is_manual_override, false) AS is_manual_override,
		       COALESCE(NULLIF(source, ''), 'seed') AS source,
		       updated_at
		FROM currency_rates
		WHERE is_active = true
		ORDER BY CASE WHEN currency = ? THEN 0 WHEN currency = 'USD' THEN 1 WHEN currency = 'GBP' THEN 2 WHEN currency = 'BDT' THEN 3 WHEN currency = 'EUR' THEN 4 WHEN currency = 'AED' THEN 5 WHEN currency = 'SAR' THEN 6 ELSE 7 END, currency ASC
	`, baseCur).Scan(&rates).Error
	attachRateFromBase(rates, baseCur)
	pairRates := h.listCurrencyPairRates(r.Context())
	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"base_currency":      baseCur,
		"fx_conversion_mode": fxMode,
		"currencies":         rates,
		"pair_rates":         pairRates,
	})
}

func (h *Handler) AdminListCurrencyRates(w http.ResponseWriter, r *http.Request) {
	baseCur := h.getBaseCurrency(r.Context())
	fxMode := h.getFXConversionMode(r.Context())
	var rates []currencyRateRow
	_ = h.db.Raw(`
		SELECT currency, name, symbol, rate_from_bdt,
		       COALESCE(NULLIF(rate_from_usd, 0), 1.0) AS rate_from_usd,
		       vat_pct, commission_pct,
		       COALESCE(NULLIF(markup_mode, ''), 'percentage') AS markup_mode,
		       COALESCE(fixed_markup, 0) AS fixed_markup,
		       COALESCE(auto_sync, true) AS auto_sync,
		       country_code, is_active,
		       COALESCE(is_manual_override, false) AS is_manual_override,
		       COALESCE(NULLIF(source, ''), 'seed') AS source,
		       updated_at
		FROM currency_rates
		ORDER BY CASE WHEN currency = ? THEN 0 WHEN currency = 'USD' THEN 1 WHEN currency = 'GBP' THEN 2 WHEN currency = 'BDT' THEN 3 WHEN currency = 'EUR' THEN 4 WHEN currency = 'AED' THEN 5 WHEN currency = 'SAR' THEN 6 ELSE 7 END, currency ASC
	`, baseCur).Scan(&rates).Error
	attachRateFromBase(rates, baseCur)
	pairRates := h.listCurrencyPairRates(r.Context())
	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"base_currency":      baseCur,
		"fx_conversion_mode": fxMode,
		"currencies":         rates,
		"pair_rates":         pairRates,
	})
}

func (h *Handler) AdminSetFXMode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FXConversionMode string `json:"fx_conversion_mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	mode := strings.ToLower(strings.TrimSpace(req.FXConversionMode))
	if mode != "base_pivot" && mode != "direct_pair" {
		response.Error(w, http.StatusBadRequest, "fx_conversion_mode must be 'base_pivot' or 'direct_pair'")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`
		UPDATE system_settings SET value = ?, updated_at = now() WHERE key = 'localization.fx_conversion_mode'
	`, mode)
	if res.RowsAffected == 0 {
		_ = h.db.WithContext(r.Context()).Exec(`
			INSERT INTO system_settings (id, key, value, description, setting_group, created_at, updated_at)
			VALUES (gen_random_uuid(), 'localization.fx_conversion_mode', ?, 'FX conversion mode: base_pivot (via base_currency) or direct_pair (source->target direct rate)', 'localization', now(), now())
		`, mode).Error
	}
	response.Success(w, http.StatusOK, fmt.Sprintf("FX conversion mode updated to %s", mode), map[string]interface{}{
		"fx_conversion_mode": mode,
	})
}

func (h *Handler) AdminUpsertPairRate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SourceCurrency   string  `json:"source_currency"`
		TargetCurrency   string  `json:"target_currency"`
		Rate             float64 `json:"rate"`
		IsManualOverride *bool   `json:"is_manual_override"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	srcCur := strings.ToUpper(strings.TrimSpace(req.SourceCurrency))
	dstCur := strings.ToUpper(strings.TrimSpace(req.TargetCurrency))
	if len(srcCur) != 3 || len(dstCur) != 3 {
		response.Error(w, http.StatusBadRequest, "source_currency and target_currency must be 3-letter ISO currency codes")
		return
	}
	if srcCur == dstCur {
		response.Error(w, http.StatusBadRequest, "source_currency and target_currency must differ")
		return
	}
	if req.Rate <= 0 || math.IsNaN(req.Rate) || math.IsInf(req.Rate, 0) {
		response.Error(w, http.StatusBadRequest, "rate must be greater than 0")
		return
	}
	pinned := true
	if req.IsManualOverride != nil {
		pinned = *req.IsManualOverride
	}
	srcLabel := "manual"
	if !pinned {
		srcLabel = "live_sync"
	}
	roundedRate := math.Round(req.Rate*1000000) / 1000000
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO currency_pair_rates (source_currency, target_currency, rate, is_manual_override, source, updated_at)
		VALUES (?, ?, ?, ?, ?, now())
		ON CONFLICT (source_currency, target_currency) DO UPDATE SET
			rate = EXCLUDED.rate,
			is_manual_override = EXCLUDED.is_manual_override,
			source = EXCLUDED.source,
			updated_at = now()
	`, srcCur, dstCur, roundedRate, pinned, srcLabel).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to save pair rate")
		return
	}
	response.Success(w, http.StatusOK, fmt.Sprintf("Pair rate %s → %s updated", srcCur, dstCur), map[string]interface{}{
		"source_currency":    srcCur,
		"target_currency":    dstCur,
		"rate":               roundedRate,
		"is_manual_override": pinned,
		"source":             srcLabel,
	})
}

func (h *Handler) AdminSetBaseCurrency(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BaseCurrency string `json:"base_currency"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	code := strings.ToUpper(strings.TrimSpace(req.BaseCurrency))
	if len(code) != 3 {
		response.Error(w, http.StatusBadRequest, "base_currency must be a 3-letter ISO currency code")
		return
	}
	var exists int64
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM currency_rates WHERE currency = ?`, code).Scan(&exists).Error
	if exists == 0 {
		response.Error(w, http.StatusNotFound, "currency not found in currency_rates")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`
		UPDATE system_settings SET value = ?, updated_at = now() WHERE key = 'localization.base_currency'
	`, code)
	if res.RowsAffected == 0 {
		_ = h.db.WithContext(r.Context()).Exec(`
			INSERT INTO system_settings (id, key, value, description, setting_group, created_at, updated_at)
			VALUES (gen_random_uuid(), 'localization.base_currency', ?, 'Default base/pivot currency for FX rate display and live sync', 'localization', now(), now())
		`, code).Error
	}
	// Best-effort refresh from live market FX anchored on the new base currency
	synced, _ := h.SyncLiveFXRates(r.Context())
	response.Success(w, http.StatusOK, fmt.Sprintf("Base currency updated to %s", code), map[string]interface{}{
		"base_currency": code,
		"synced":        synced,
	})
}

func (h *Handler) QuoteCurrencyAmount(w http.ResponseWriter, r *http.Request) {
	cur := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("currency")))
	if cur == "" {
		cur = "BDT"
	}
	srcCur := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("source_currency")))
	if srcCur == "" {
		srcCur = "BDT"
	}
	amtStr := strings.TrimSpace(r.URL.Query().Get("amount"))
	if amtStr == "" {
		amtStr = strings.TrimSpace(r.URL.Query().Get("amount_bdt"))
	}
	amt, err := strconv.ParseFloat(amtStr, 64)
	if err != nil || amt < 0 {
		amt = 0
	}

	type quoteCurrencyCfg struct {
		Currency      string  `json:"currency"`
		Symbol        string  `json:"symbol"`
		RateFromBDT   float64 `json:"rate_from_bdt"`
		VatPct        float64 `json:"vat_pct"`
		CommissionPct float64 `json:"commission_pct"`
		MarkupMode    string  `json:"markup_mode"`
		FixedMarkup   float64 `json:"fixed_markup"`
	}
	var rate quoteCurrencyCfg
	if err := h.db.Raw(`
		SELECT currency, symbol, rate_from_bdt, vat_pct, commission_pct,
		       COALESCE(NULLIF(markup_mode, ''), 'percentage') AS markup_mode,
		       COALESCE(fixed_markup, 0) AS fixed_markup
		FROM currency_rates WHERE currency = ?
	`, cur).Scan(&rate).Error; err != nil || rate.Currency == "" {
		response.Error(w, http.StatusNotFound, "currency not supported")
		return
	}

	fxMode := h.getFXConversionMode(r.Context())
	rawRate := 1.0
	effectiveRate := 1.0
	activeMarkupMode := rate.MarkupMode
	activeCommissionPct := rate.CommissionPct
	activeFixedMarkup := rate.FixedMarkup

	if srcCur != cur {
		var srcRateCfg quoteCurrencyCfg
		_ = h.db.Raw(`
			SELECT currency, symbol, rate_from_bdt, vat_pct, commission_pct,
			       COALESCE(NULLIF(markup_mode, ''), 'percentage') AS markup_mode,
			       COALESCE(fixed_markup, 0) AS fixed_markup
			FROM currency_rates WHERE currency = ?
		`, srcCur).Scan(&srcRateCfg).Error

		srcBDTRate := srcRateCfg.RateFromBDT
		if srcCur == "BDT" && srcBDTRate <= 0 {
			srcBDTRate = 1.0
		}

		hasDirectRate := false
		if fxMode == "direct_pair" {
			var pairRate float64
			if err := h.db.WithContext(r.Context()).Raw(
				`SELECT rate FROM currency_pair_rates WHERE source_currency = ? AND target_currency = ? LIMIT 1`,
				srcCur, cur,
			).Scan(&pairRate).Error; err == nil && pairRate > 0 {
				rawRate = pairRate
				hasDirectRate = true
			}
		}
		if !hasDirectRate && srcBDTRate > 0 && rate.RateFromBDT > 0 {
			rawRate = rate.RateFromBDT / srcBDTRate
		}

		// Markup comes from target currency config, or source currency when target is BDT
		if cur == "BDT" && srcRateCfg.Currency != "" {
			activeMarkupMode = srcRateCfg.MarkupMode
			activeCommissionPct = srcRateCfg.CommissionPct
			activeFixedMarkup = srcRateCfg.FixedMarkup
		}
		effectiveRate = applyFXMarkup(rawRate, activeMarkupMode, activeCommissionPct, activeFixedMarkup)
		fxSchedule := h.LoadFXScheduleSettings(r.Context())
		effectiveRate = ApplyVolatilityBuffer(effectiveRate, fxSchedule.VolatilityBufferPct, false)
	}

	volBufPct := 0.0
	if srcCur != cur {
		volBufPct = h.LoadFXScheduleSettings(r.Context()).VolatilityBufferPct
	}
	baseConverted := math.Round(amt*rawRate*100) / 100
	converted := math.Round(amt*effectiveRate*100) / 100
	vatAmount := math.Round(converted*rate.VatPct) / 100
	total := math.Round((converted+vatAmount)*100) / 100

	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"source_currency":       srcCur,
		"currency":              rate.Currency,
		"symbol":                rate.Symbol,
		"rate_from_bdt":         rate.RateFromBDT,
		"raw_rate":              math.Round(rawRate*1000000) / 1000000,
		"effective_rate":        math.Round(effectiveRate*1000000) / 1000000,
		"fx_conversion_mode":    fxMode,
		"markup_mode":           activeMarkupMode,
		"fixed_markup":          activeFixedMarkup,
		"vat_pct":               rate.VatPct,
		"commission_pct":        activeCommissionPct,
		"fx_buffer_pct":         activeCommissionPct,
		"volatility_buffer_pct": volBufPct,
		"base_bdt":              amt,
		"base_converted":        baseConverted,
		"converted_amount":      converted,
		"vat_amount":            vatAmount,
		"total_with_vat":        total,
	})
}

func (h *Handler) recalculateBDTRatesFromUSD(ctx context.Context) {
	var bdtPerUSD float64
	if err := h.db.WithContext(ctx).Raw(`SELECT COALESCE(NULLIF(rate_from_usd, 0), 0) FROM currency_rates WHERE currency = 'BDT' LIMIT 1`).Scan(&bdtPerUSD).Error; err != nil || bdtPerUSD <= 0 {
		return
	}
	_ = h.db.WithContext(ctx).Exec(`
		UPDATE currency_rates
		SET rate_from_bdt = CASE
			WHEN currency = 'BDT' THEN 1.0
			ELSE ROUND((rate_from_usd / ?)::numeric, 6)::double precision
		END
		WHERE COALESCE(rate_from_usd, 0) > 0
	`, bdtPerUSD).Error
}

func (h *Handler) AdminUpdateCurrencyRate(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(strings.TrimSpace(chi.URLParam(r, "code")))
	var req struct {
		RateFromBase     *float64 `json:"rate_from_base"`
		RateFromUSD      *float64 `json:"rate_from_usd"`
		RateFromBDT      *float64 `json:"rate_from_bdt"`
		VatPct           *float64 `json:"vat_pct"`
		CommissionPct    *float64 `json:"commission_pct"`
		MarkupMode       *string  `json:"markup_mode"`
		FixedMarkup      *float64 `json:"fixed_markup"`
		AutoSync         *bool    `json:"auto_sync"`
		IsActive         *bool    `json:"is_active"`
		IsManualOverride *bool    `json:"is_manual_override"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}

	if req.MarkupMode != nil {
		mm := strings.ToLower(strings.TrimSpace(*req.MarkupMode))
		if mm != "percentage" && mm != "fixed" && mm != "both" {
			response.Error(w, http.StatusBadRequest, "markup_mode must be 'percentage', 'fixed', or 'both'")
			return
		}
		*req.MarkupMode = mm
	}

	pinned := true
	if req.IsManualOverride != nil {
		pinned = *req.IsManualOverride
	}
	src := "manual"
	if !pinned {
		src = "open.er-api"
	}

	if req.RateFromBase != nil && *req.RateFromBase > 0 {
		baseCur := h.getBaseCurrency(r.Context())
		var baseUSD float64 = 1.0
		if baseCur != "USD" {
			_ = h.db.WithContext(r.Context()).Raw(`SELECT COALESCE(NULLIF(rate_from_usd, 0), 1.0) FROM currency_rates WHERE currency = ? LIMIT 1`, baseCur).Scan(&baseUSD).Error
		}
		newUSD := math.Round((*req.RateFromBase*baseUSD)*1000000) / 1000000
		_ = h.db.WithContext(r.Context()).Exec(`UPDATE currency_rates SET rate_from_usd = ?, is_manual_override = ?, source = ?, updated_at = now() WHERE currency = ?`, newUSD, pinned, src, code).Error
		h.recalculateBDTRatesFromUSD(r.Context())
	} else if req.RateFromUSD != nil && *req.RateFromUSD > 0 {
		_ = h.db.WithContext(r.Context()).Exec(`UPDATE currency_rates SET rate_from_usd = ?, is_manual_override = ?, source = ?, updated_at = now() WHERE currency = ?`, *req.RateFromUSD, pinned, src, code).Error
		h.recalculateBDTRatesFromUSD(r.Context())
	} else if req.RateFromBDT != nil && *req.RateFromBDT > 0 {
		_ = h.db.WithContext(r.Context()).Exec(`UPDATE currency_rates SET rate_from_bdt = ?, is_manual_override = ?, source = ?, updated_at = now() WHERE currency = ?`, *req.RateFromBDT, pinned, src, code).Error
		var bdtPerUSD float64
		if err := h.db.WithContext(r.Context()).Raw(`SELECT COALESCE(NULLIF(rate_from_usd, 0), 0) FROM currency_rates WHERE currency = 'BDT' LIMIT 1`).Scan(&bdtPerUSD).Error; err == nil && bdtPerUSD > 0 {
			_ = h.db.WithContext(r.Context()).Exec(`UPDATE currency_rates SET rate_from_usd = ROUND((? * ?)::numeric, 6)::double precision WHERE currency = ?`, *req.RateFromBDT, bdtPerUSD, code).Error
		}
	} else if req.IsManualOverride != nil {
		_ = h.db.WithContext(r.Context()).Exec(`UPDATE currency_rates SET is_manual_override = ?, updated_at = now() WHERE currency = ?`, *req.IsManualOverride, code).Error
	}
	if req.VatPct != nil {
		_ = h.db.WithContext(r.Context()).Exec(`UPDATE currency_rates SET vat_pct = ?, updated_at = now() WHERE currency = ?`, *req.VatPct, code).Error
	}
	if req.CommissionPct != nil {
		_ = h.db.WithContext(r.Context()).Exec(`UPDATE currency_rates SET commission_pct = ?, updated_at = now() WHERE currency = ?`, *req.CommissionPct, code).Error
	}
	if req.MarkupMode != nil {
		_ = h.db.WithContext(r.Context()).Exec(`UPDATE currency_rates SET markup_mode = ?, updated_at = now() WHERE currency = ?`, *req.MarkupMode, code).Error
	}
	if req.FixedMarkup != nil {
		_ = h.db.WithContext(r.Context()).Exec(`UPDATE currency_rates SET fixed_markup = ?, updated_at = now() WHERE currency = ?`, *req.FixedMarkup, code).Error
	}
	if req.AutoSync != nil {
		_ = h.db.WithContext(r.Context()).Exec(`UPDATE currency_rates SET auto_sync = ?, updated_at = now() WHERE currency = ?`, *req.AutoSync, code).Error
	}
	if req.IsActive != nil {
		_ = h.db.WithContext(r.Context()).Exec(`UPDATE currency_rates SET is_active = ?, updated_at = now() WHERE currency = ?`, *req.IsActive, code).Error
	}
	response.Success(w, http.StatusOK, "", map[string]interface{}{"currency": code, "updated": true})
}

// SyncLiveFXRates fetches market rates from open.er-api.com (anchored on USD, with ±25% anomaly guard)
// and updates all unpinned currencies in currency_rates (maintaining both rate_from_usd and rate_from_bdt).
func (h *Handler) SyncLiveFXRates(ctx context.Context) (int, error) {
	if h == nil || h.db == nil {
		return 0, fmt.Errorf("db not initialized")
	}
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, "https://open.er-api.com/v6/latest/USD", nil)
	if err != nil {
		return 0, err
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("fx provider returned HTTP %d", resp.StatusCode)
	}

	var payload struct {
		Result string             `json:"result"`
		Rates  map[string]float64 `json:"rates"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return 0, err
	}
	if payload.Result != "success" || len(payload.Rates) == 0 {
		return 0, fmt.Errorf("fx provider returned invalid payload")
	}

	var rows []struct {
		Currency         string  `gorm:"column:currency"`
		RateFromUSD      float64 `gorm:"column:rate_from_usd"`
		IsManualOverride bool    `gorm:"column:is_manual_override"`
		AutoSync         bool    `gorm:"column:auto_sync"`
	}
	if err := h.db.WithContext(ctx).Raw(`
		SELECT currency,
		       COALESCE(rate_from_usd, 0) AS rate_from_usd,
		       COALESCE(is_manual_override, false) AS is_manual_override,
		       COALESCE(auto_sync, true) AS auto_sync
		FROM currency_rates
	`).Scan(&rows).Error; err != nil {
		return 0, err
	}

	updated := 0
	for _, row := range rows {
		if row.IsManualOverride || !row.AutoSync {
			continue
		}
		code := strings.ToUpper(strings.TrimSpace(row.Currency))
		marketRate, ok := payload.Rates[code]
		if !ok || marketRate <= 0 {
			continue
		}
		// ±25% anomaly guard against malformed upstream FX responses
		if row.RateFromUSD > 0 && code != "USD" {
			delta := math.Abs(marketRate-row.RateFromUSD) / row.RateFromUSD
			if delta > 0.25 {
				log.Printf("[fx-sync] anomaly guard skipped %s: existing=%.6f upstream=%.6f (delta=%.1f%%)", code, row.RateFromUSD, marketRate, delta*100)
				continue
			}
		}
		res := h.db.WithContext(ctx).Exec(`
			UPDATE currency_rates
			SET rate_from_usd = ?, source = 'open.er-api', updated_at = now()
			WHERE currency = ? AND COALESCE(is_manual_override, false) = false AND COALESCE(auto_sync, true) = true
		`, math.Round(marketRate*1000000)/1000000, code)
		if res.Error == nil && res.RowsAffected > 0 {
			updated++
		}
	}
	h.recalculateBDTRatesFromUSD(ctx)

	// Upsert direct pair rates for all active currency pairs (preserving manual overrides)
	_ = h.db.WithContext(ctx).Exec(`
		INSERT INTO currency_pair_rates (source_currency, target_currency, rate, is_manual_override, source, updated_at)
		SELECT
			UPPER(src.currency),
			UPPER(dst.currency),
			ROUND((dst.rate_from_usd / src.rate_from_usd)::numeric, 6)::double precision,
			false,
			'open.er-api',
			now()
		FROM currency_rates src
		CROSS JOIN currency_rates dst
		WHERE src.is_active = true
		  AND dst.is_active = true
		  AND src.currency <> dst.currency
		  AND COALESCE(src.rate_from_usd, 0) > 0
		  AND COALESCE(dst.rate_from_usd, 0) > 0
		ON CONFLICT (source_currency, target_currency) DO UPDATE SET
			rate = EXCLUDED.rate,
			source = EXCLUDED.source,
			updated_at = now()
		WHERE COALESCE(currency_pair_rates.is_manual_override, false) = false
	`).Error
	h.upsertSetting(ctx, "localization.fx_last_sync_at", time.Now().UTC().Format(time.RFC3339))
	h.EvaluateMerchantFXProtections(ctx)
	return updated, nil
}

func (h *Handler) AdminSyncCurrencyRates(w http.ResponseWriter, r *http.Request) {
	updated, err := h.SyncLiveFXRates(r.Context())
	if err != nil {
		response.Error(w, http.StatusBadGateway, "Live FX sync failed — existing rates preserved")
		return
	}
	response.Success(w, http.StatusOK, fmt.Sprintf("Synced %d currency rate(s) from live market FX", updated), map[string]interface{}{
		"updated": updated,
		"source":  "open.er-api",
	})
}

func (h *Handler) StartFXSyncWorker(ctx context.Context) {
	go func() {
		// Brief delay on startup so Postgres pool & migrations are ready
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second):
		}
		h.runSmartFXSyncTick(ctx)

		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				h.runSmartFXSyncTick(ctx)
			}
		}
	}()
}

// ── 2. AI Real-Time Translation (Menu Items & Customer-Rider Chat) ──────

var offlinePhraseMap = map[string]map[string]string{
	"ar": {
		"i am arriving in 5 minutes": "سأصل خلال 5 دقائق",
		"please leave at the door":   "يرجى ترك الطلب عند الباب",
		"where are you?":             "أين أنت الآن؟",
		"on my way with your order":  "في طريقي إليك مع طلبك",
		"thank you":                  "شكراً لك",
		"special kacchi biryani":     "برياني كاتشي خاص",
		"crispy chicken burger":      "برجر دجاج مقرمش",
		"spicy mutton curry":         "كاري لحم ضأن حار",
	},
	"bn": {},
	"en": {
		"سأصل خلال 5 دقائق":             "I am arriving in 5 minutes",
		"أين أنت الآن؟":                 "Where are you?",
	},
}

func (h *Handler) AITranslateText(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Text       string `json:"text"`
		SourceLang string `json:"source_lang"`
		TargetLang string `json:"target_lang"` // en | bn | ar
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Text) == "" {
		response.Error(w, http.StatusBadRequest, "text is required")
		return
	}
	target := strings.ToLower(strings.TrimSpace(req.TargetLang))
	if target == "" {
		target = "bn"
	}
	source := strings.ToLower(strings.TrimSpace(req.SourceLang))
	if source == "" {
		source = "auto"
	}

	raw := strings.TrimSpace(req.Text)
	translated := ""
	engine := "glossary_fallback"

	if h.ai != nil && h.ai.Provider() != nil && h.ai.Provider().IsAvailable() {
		if out, err := h.ai.Provider().Translate(r.Context(), raw, source, target); err == nil && strings.TrimSpace(out) != "" {
			translated = strings.TrimSpace(out)
			engine = h.ai.Provider().ModelName()
		}
	}

	if translated == "" {
		lower := strings.ToLower(raw)
		if dict, ok := offlinePhraseMap[target]; ok {
			if match, found := dict[lower]; found {
				translated = match
			} else if match2, found2 := dict[raw]; found2 {
				translated = match2
			}
		}
	}
	if translated == "" {
		// Deterministic bilingual/RTL fallback tag so UI always receives usable output
		switch target {
		case "ar":
			translated = fmt.Sprintf("[AR] %s", raw)
		case "bn":
			translated = fmt.Sprintf("[BN] %s", raw)
		default:
			translated = fmt.Sprintf("[EN] %s", raw)
		}
	}

	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"source_text":     raw,
		"translated_text": translated,
		"source_lang":     source,
		"target_lang":     target,
		"rtl":             target == "ar",
		"engine":          engine,
	})
}

// ── 3. Accessibility & Low-Bandwidth User Preferences ──────────────────

func (h *Handler) GetMyAccessibilityPrefs(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var prefs struct {
		LowBandwidth      bool   `json:"low_bandwidth"`
		SeniorMode        bool   `json:"senior_mode"`
		HighContrast      bool   `json:"high_contrast"`
		PreferredCurrency string `json:"preferred_currency"`
		PreferredLocale   string `json:"preferred_locale"`
	}
	prefs.PreferredCurrency = "BDT"
	prefs.PreferredLocale = "en"
	_ = h.db.Raw(`
		SELECT low_bandwidth, senior_mode, high_contrast, preferred_currency, preferred_locale
		FROM user_accessibility_prefs WHERE user_id = ?
	`, uid).Scan(&prefs).Error
	response.Success(w, http.StatusOK, "", prefs)
}

func (h *Handler) SaveMyAccessibilityPrefs(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		LowBandwidth      bool   `json:"low_bandwidth"`
		SeniorMode        bool   `json:"senior_mode"`
		HighContrast      bool   `json:"high_contrast"`
		PreferredCurrency string `json:"preferred_currency"`
		PreferredLocale   string `json:"preferred_locale"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	if strings.TrimSpace(req.PreferredCurrency) == "" {
		req.PreferredCurrency = "BDT"
	}
	if strings.TrimSpace(req.PreferredLocale) == "" {
		req.PreferredLocale = "en"
	}
	_ = h.db.Exec(`
		INSERT INTO user_accessibility_prefs (user_id, low_bandwidth, senior_mode, high_contrast, preferred_currency, preferred_locale, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, now())
		ON CONFLICT (user_id) DO UPDATE SET
		  low_bandwidth = EXCLUDED.low_bandwidth,
		  senior_mode = EXCLUDED.senior_mode,
		  high_contrast = EXCLUDED.high_contrast,
		  preferred_currency = EXCLUDED.preferred_currency,
		  preferred_locale = EXCLUDED.preferred_locale,
		  updated_at = now()
	`, uid, req.LowBandwidth, req.SeniorMode, req.HighContrast, strings.ToUpper(req.PreferredCurrency), strings.ToLower(req.PreferredLocale)).Error
	response.Success(w, http.StatusOK, "", req)
}

// ── 4. Feature-Phone Inbound SMS Ordering Webhook ──────────────────────

func (h *Handler) HandleInboundSMSOrder(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Phone   string `json:"phone"`
		From    string `json:"from"` // Twilio/SSLWireless alias
		Message string `json:"message"`
		Body    string `json:"body"` // Twilio/SSLWireless alias
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	phone := strings.TrimSpace(req.Phone)
	if phone == "" {
		phone = strings.TrimSpace(req.From)
	}
	rawMsg := strings.TrimSpace(req.Message)
	if rawMsg == "" {
		rawMsg = strings.TrimSpace(req.Body)
	}
	if phone == "" || rawMsg == "" {
		response.Error(w, http.StatusBadRequest, "phone and message are required")
		return
	}

	tokens := strings.Fields(rawMsg)
	cmd := strings.ToUpper(tokens[0])
	logID := uuid.New()

	if cmd == "HELP" {
		reply := "KAZI SMS: Send 'ORDER <ITEM> <QTY> <AREA>' (e.g. ORDER BURGER 1 DHAKA) or 'STATUS' for latest order."
		_ = h.db.Exec(`
			INSERT INTO sms_inbound_orders (id, phone, raw_message, parsed_command, status, reply_message)
			VALUES (?, ?, ?, 'HELP', 'status_reply', ?)
		`, logID, phone, rawMsg, reply).Error
		response.Success(w, http.StatusOK, "", map[string]interface{}{"id": logID, "command": "HELP", "reply": reply})
		return
	}

	if cmd == "STATUS" {
		var ord struct {
			OrderNumber string
			Status      string
		}
		_ = h.db.Raw(`
			SELECT o.order_number, o.status
			FROM orders o
			JOIN users u ON u.id = o.user_id
			WHERE u.phone = ?
			ORDER BY o.created_at DESC LIMIT 1
		`, phone).Scan(&ord).Error
		reply := "KAZI: No recent orders found for this number."
		if ord.OrderNumber != "" {
			reply = fmt.Sprintf("KAZI: Order #%s status is %s.", ord.OrderNumber, strings.ToUpper(ord.Status))
		}
		_ = h.db.Exec(`
			INSERT INTO sms_inbound_orders (id, phone, raw_message, parsed_command, status, reply_message)
			VALUES (?, ?, ?, 'STATUS', 'status_reply', ?)
		`, logID, phone, rawMsg, reply).Error
		response.Success(w, http.StatusOK, "", map[string]interface{}{"id": logID, "command": "STATUS", "reply": reply})
		return
	}

	if cmd != "ORDER" || len(tokens) < 2 {
		reply := "KAZI: Invalid format. Use: ORDER <ITEM> <QTY> <AREA>"
		_ = h.db.Exec(`
			INSERT INTO sms_inbound_orders (id, phone, raw_message, parsed_command, status, reply_message)
			VALUES (?, ?, ?, ?, 'failed', ?)
		`, logID, phone, rawMsg, cmd, reply).Error
		response.Success(w, http.StatusOK, "", map[string]interface{}{"id": logID, "status": "failed", "reply": reply})
		return
	}

	itemKeyword := tokens[1]
	qty := 1
	area := "Dhaka"
	if len(tokens) >= 3 {
		if n, err := strconv.Atoi(tokens[2]); err == nil && n > 0 && n <= 20 {
			qty = n
			if len(tokens) >= 4 {
				area = strings.Join(tokens[3:], " ")
			}
		} else {
			area = strings.Join(tokens[2:], " ")
		}
	}

	// Ensure customer user row exists for feature-phone number
	var userIDStr string
	_ = h.db.Raw(`SELECT id::text FROM users WHERE phone = ? LIMIT 1`, phone).Scan(&userIDStr).Error
	var userID uuid.UUID
	if userIDStr != "" {
		userID, _ = uuid.Parse(userIDStr)
	} else {
		userID = uuid.New()
		safeEmail := fmt.Sprintf("sms_%s@featurephone.kazi.local", userID.String()[:8])
		if err := h.db.Exec(`
			INSERT INTO users (id, phone, email, password_hash, full_name, role, status)
			VALUES (?, ?, ?, 'sms_only', ?, 'customer', 'active')
		`, userID, phone, safeEmail, "SMS User "+phone).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "failed to provision SMS user")
			return
		}
	}

	// Find matching product in DB
	var prod struct {
		ID         uuid.UUID
		MerchantID uuid.UUID
		Name       string
		Price      int64
	}
	_ = h.db.Raw(`
		SELECT id, merchant_id, name, price
		FROM products
		WHERE deleted_at IS NULL AND COALESCE(is_available, true) = true
		  AND (name ILIKE ? OR COALESCE(name_bn,'') ILIKE ?)
		ORDER BY created_at DESC LIMIT 1
	`, "%"+itemKeyword+"%", "%"+itemKeyword+"%").Scan(&prod).Error

	if prod.ID == uuid.Nil {
		reply := fmt.Sprintf("KAZI: No active item matching '%s'. Reply HELP for options.", itemKeyword)
		_ = h.db.Exec(`
			INSERT INTO sms_inbound_orders (id, phone, raw_message, parsed_command, item_keyword, quantity, area, status, reply_message)
			VALUES (?, ?, ?, 'ORDER', ?, ?, ?, 'failed', ?)
		`, logID, phone, rawMsg, itemKeyword, qty, area, reply).Error
		response.Success(w, http.StatusOK, "", map[string]interface{}{"id": logID, "status": "failed", "reply": reply})
		return
	}

	subtotal := prod.Price * int64(qty)
	deliveryFee := int64(3000) // 30 BDT
	total := subtotal + deliveryFee
	ordID := uuid.New()
	ordNum := fmt.Sprintf("SMS-%s", strings.ToUpper(ordID.String()[:6]))

	if err := h.db.Exec(`
		INSERT INTO orders (id, order_number, user_id, merchant_id, status, order_type, payment_status, payment_method,
			delivery_address, delivery_note, subtotal, delivery_fee, total_amount, created_at, updated_at)
		VALUES (?, ?, ?, ?, 'pending', 'delivery', 'pending', 'cod', ?, 'Feature-Phone SMS Order', ?, ?, ?, now(), now())
	`, ordID, ordNum, userID, prod.MerchantID, area, subtotal, deliveryFee, total).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to create SMS order: "+err.Error())
		return
	}

	_ = h.db.Exec(`
		INSERT INTO order_items (id, order_id, product_id, product_name, quantity, unit_price, total_price)
		VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?)
	`, ordID, prod.ID, prod.Name, qty, prod.Price, subtotal).Error

	reply := fmt.Sprintf("KAZI: Order #%s confirmed for %dx %s to %s. Total BDT %d (COD).", ordNum, qty, prod.Name, area, total/100)
	_ = h.db.Exec(`
		INSERT INTO sms_inbound_orders (id, phone, raw_message, parsed_command, item_keyword, quantity, area, order_id, status, reply_message)
		VALUES (?, ?, ?, 'ORDER', ?, ?, ?, ?, 'ordered', ?)
	`, logID, phone, rawMsg, itemKeyword, qty, area, ordID, reply).Error

	response.Success(w, http.StatusCreated, "", map[string]interface{}{
		"id":           logID,
		"order_id":     ordID,
		"order_number": ordNum,
		"status":       "ordered",
		"reply":        reply,
		"total_paisa":  total,
	})
}

func (h *Handler) AdminListSMSOrders(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		ID            uuid.UUID  `json:"id"`
		Phone         string     `json:"phone"`
		RawMessage    string     `json:"raw_message"`
		ParsedCommand string     `json:"parsed_command"`
		ItemKeyword   string     `json:"item_keyword"`
		Quantity      int        `json:"quantity"`
		Area          string     `json:"area"`
		OrderID       *uuid.UUID `json:"order_id"`
		Status        string     `json:"status"`
		ReplyMessage  string     `json:"reply_message"`
		CreatedAt     time.Time  `json:"created_at"`
	}
	_ = h.db.Raw(`
		SELECT id, phone, raw_message, parsed_command, item_keyword, quantity, area, order_id, status, reply_message, created_at
		FROM sms_inbound_orders ORDER BY created_at DESC LIMIT 50
	`).Scan(&rows).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"sms_orders": rows})
}
