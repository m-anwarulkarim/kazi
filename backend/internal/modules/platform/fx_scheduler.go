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
	_ "time/tzdata"

	"github.com/kazi/delivery-platform/internal/shared/response"
)

// FXScheduleSettings holds platform-wide NASDAQ + interval FX sync & volatility buffer rules.
type FXScheduleSettings struct {
	ScheduleMode                 string  `json:"schedule_mode"`
	IntervalMinutes              int     `json:"interval_minutes"`
	NasdaqWindow                 string  `json:"nasdaq_window"`
	VolatilityBufferPct          float64 `json:"volatility_buffer_pct"`
	MerchantProtectionGraceHours int     `json:"merchant_protection_grace_hours"`
	LastSyncAt                   string  `json:"last_sync_at"`
	LastNasdaqSyncDate           string  `json:"last_nasdaq_sync_date"`
	NextNasdaqSyncAt             string  `json:"next_nasdaq_sync_at"`
	NextNasdaqSyncETLabel        string  `json:"next_nasdaq_sync_et_label"`
	NextIntervalSyncAt           string  `json:"next_interval_sync_at"`
}

func loadNewYorkLocation() *time.Location {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		return time.FixedZone("EST", -5*3600)
	}
	return loc
}

func parseHHMM(raw string) (int, int) {
	parts := strings.Split(strings.TrimSpace(raw), ":")
	if len(parts) != 2 {
		return 9, 35
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 9, 35
	}
	return h, m
}

// ComputeNextNASDAQSync returns the next weekday (Mon-Fri) NASDAQ market-open sync instant
// in America/New_York (DST-aware: EST in winter, EDT in summer).
func ComputeNextNASDAQSync(now time.Time, windowHHMM string, lastNasdaqDate string) time.Time {
	ny := loadNewYorkLocation()
	nyNow := now.In(ny)
	h, m := parseHHMM(windowHHMM)

	candidate := time.Date(nyNow.Year(), nyNow.Month(), nyNow.Day(), h, m, 0, 0, ny)
	todayStr := nyNow.Format("2006-01-02")

	// Move to next day if today's window already ran or already passed
	if lastNasdaqDate == todayStr || !candidate.After(nyNow) {
		candidate = candidate.AddDate(0, 0, 1)
	}
	for candidate.Weekday() == time.Saturday || candidate.Weekday() == time.Sunday {
		candidate = candidate.AddDate(0, 0, 1)
	}
	return candidate
}

// ShouldTriggerNASDAQSync reports whether a NASDAQ market-open FX sync should run now
// and returns the NY calendar date string (YYYY-MM-DD) for idempotency tracking.
func ShouldTriggerNASDAQSync(now time.Time, windowHHMM string, lastNasdaqDate string) (bool, string) {
	ny := loadNewYorkLocation()
	nyNow := now.In(ny)
	if nyNow.Weekday() == time.Saturday || nyNow.Weekday() == time.Sunday {
		return false, ""
	}
	todayStr := nyNow.Format("2006-01-02")
	if strings.TrimSpace(lastNasdaqDate) == todayStr {
		return false, todayStr
	}
	h, m := parseHHMM(windowHHMM)
	windowStart := time.Date(nyNow.Year(), nyNow.Month(), nyNow.Day(), h, m, 0, 0, ny)
	if !nyNow.Before(windowStart) {
		return true, todayStr
	}
	return false, todayStr
}

// ApplyVolatilityBuffer applies cross-currency volatility buffer (%) ONLY when converting
// between two distinct currencies (never on same-currency pairs like GBP->GBP or BDT->BDT).
func ApplyVolatilityBuffer(rate float64, bufferPct float64, sameCurrency bool) float64 {
	if sameCurrency || rate <= 0 || bufferPct <= 0 {
		return rate
	}
	return rate * (1.0 + bufferPct/100.0)
}

func (h *Handler) getSettingString(ctx context.Context, key, fallback string) string {
	if h == nil || h.db == nil {
		return fallback
	}
	var val string
	if err := h.db.WithContext(ctx).Raw(`SELECT value FROM system_settings WHERE key = ? LIMIT 1`, key).Scan(&val).Error; err != nil || strings.TrimSpace(val) == "" {
		return fallback
	}
	return strings.TrimSpace(val)
}

func (h *Handler) upsertSetting(ctx context.Context, key, value string) {
	if h == nil || h.db == nil {
		return
	}
	_ = h.db.WithContext(ctx).Exec(`
		INSERT INTO system_settings (key, value) VALUES (?, ?)
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value
	`, key, value).Error
}

// LoadFXScheduleSettings reads all localization.fx_* keys and computes next sync instants.
func (h *Handler) LoadFXScheduleSettings(ctx context.Context) FXScheduleSettings {
	mode := strings.ToLower(h.getSettingString(ctx, "localization.fx_schedule_mode", "nasdaq_and_interval"))
	switch mode {
	case "nasdaq_open", "interval", "nasdaq_and_interval", "manual":
	default:
		mode = "nasdaq_and_interval"
	}
	intervalMin, _ := strconv.Atoi(h.getSettingString(ctx, "localization.fx_interval_minutes", "120"))
	if intervalMin < 15 {
		intervalMin = 120
	}
	window := h.getSettingString(ctx, "localization.fx_nasdaq_window", "09:35")
	volBuf, _ := strconv.ParseFloat(h.getSettingString(ctx, "localization.fx_volatility_buffer_pct", "0.5"), 64)
	if volBuf < 0 || volBuf > 15 {
		volBuf = 0.5
	}
	graceHrs, _ := strconv.Atoi(h.getSettingString(ctx, "localization.fx_merchant_protection_grace_hours", "24"))
	if graceHrs < 1 || graceHrs > 168 {
		graceHrs = 24
	}
	lastSyncAt := h.getSettingString(ctx, "localization.fx_last_sync_at", "")
	lastNasdaqDate := h.getSettingString(ctx, "localization.fx_last_nasdaq_sync_date", "")

	now := time.Now().UTC()
	nextNasdaq := ComputeNextNASDAQSync(now, window, lastNasdaqDate)
	nextInterval := now.Add(time.Duration(intervalMin) * time.Minute)
	if lastSyncAt != "" {
		if parsed, err := time.Parse(time.RFC3339, lastSyncAt); err == nil {
			cand := parsed.Add(time.Duration(intervalMin) * time.Minute)
			if cand.After(now) {
				nextInterval = cand
			}
		}
	}

	return FXScheduleSettings{
		ScheduleMode:                 mode,
		IntervalMinutes:              intervalMin,
		NasdaqWindow:                 window,
		VolatilityBufferPct:          math.Round(volBuf*100) / 100,
		MerchantProtectionGraceHours: graceHrs,
		LastSyncAt:                   lastSyncAt,
		LastNasdaqSyncDate:           lastNasdaqDate,
		NextNasdaqSyncAt:             nextNasdaq.UTC().Format(time.RFC3339),
		NextNasdaqSyncETLabel:        nextNasdaq.Format("Mon Jan 2, 15:04 MST"),
		NextIntervalSyncAt:           nextInterval.UTC().Format(time.RFC3339),
	}
}

// AdminGetFXSchedule serves GET /api/v1/admin/localization/fx-schedule
func (h *Handler) AdminGetFXSchedule(w http.ResponseWriter, r *http.Request) {
	cfg := h.LoadFXScheduleSettings(r.Context())
	response.Success(w, http.StatusOK, "FX sync schedule", cfg)
}

// AdminUpdateFXSchedule serves PUT /api/v1/admin/localization/fx-schedule
func (h *Handler) AdminUpdateFXSchedule(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ScheduleMode                 string   `json:"schedule_mode"`
		IntervalMinutes              *int     `json:"interval_minutes"`
		NasdaqWindow                 string   `json:"nasdaq_window"`
		VolatilityBufferPct          *float64 `json:"volatility_buffer_pct"`
		MerchantProtectionGraceHours *int     `json:"merchant_protection_grace_hours"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if m := strings.ToLower(strings.TrimSpace(body.ScheduleMode)); m != "" {
		switch m {
		case "nasdaq_open", "interval", "nasdaq_and_interval", "manual":
			h.upsertSetting(r.Context(), "localization.fx_schedule_mode", m)
		default:
			response.Error(w, http.StatusBadRequest, "Invalid schedule_mode (nasdaq_open, interval, nasdaq_and_interval, manual)")
			return
		}
	}
	if body.IntervalMinutes != nil {
		if *body.IntervalMinutes < 15 || *body.IntervalMinutes > 1440 {
			response.Error(w, http.StatusBadRequest, "interval_minutes must be between 15 and 1440")
			return
		}
		h.upsertSetting(r.Context(), "localization.fx_interval_minutes", strconv.Itoa(*body.IntervalMinutes))
	}
	if wStr := strings.TrimSpace(body.NasdaqWindow); wStr != "" {
		hh, mm := parseHHMM(wStr)
		h.upsertSetting(r.Context(), "localization.fx_nasdaq_window", fmt.Sprintf("%02d:%02d", hh, mm))
	}
	if body.VolatilityBufferPct != nil {
		if *body.VolatilityBufferPct < 0 || *body.VolatilityBufferPct > 15 {
			response.Error(w, http.StatusBadRequest, "volatility_buffer_pct must be between 0 and 15")
			return
		}
		h.upsertSetting(r.Context(), "localization.fx_volatility_buffer_pct", strconv.FormatFloat(*body.VolatilityBufferPct, 'f', 2, 64))
	}
	if body.MerchantProtectionGraceHours != nil {
		if *body.MerchantProtectionGraceHours < 1 || *body.MerchantProtectionGraceHours > 168 {
			response.Error(w, http.StatusBadRequest, "merchant_protection_grace_hours must be between 1 and 168")
			return
		}
		h.upsertSetting(r.Context(), "localization.fx_merchant_protection_grace_hours", strconv.Itoa(*body.MerchantProtectionGraceHours))
	}
	cfg := h.LoadFXScheduleSettings(r.Context())
	response.Success(w, http.StatusOK, "FX schedule settings saved", cfg)
}

// runSmartFXSyncTick checks whether NASDAQ open or interval sync is due and runs SyncLiveFXRates.
func (h *Handler) runSmartFXSyncTick(ctx context.Context) {
	cfg := h.LoadFXScheduleSettings(ctx)
	if cfg.ScheduleMode == "manual" {
		return
	}
	now := time.Now().UTC()

	// 1. NASDAQ market-open alignment (America/New_York, Mon-Fri, DST-aware)
	if cfg.ScheduleMode == "nasdaq_open" || cfg.ScheduleMode == "nasdaq_and_interval" {
		if due, nyDate := ShouldTriggerNASDAQSync(now, cfg.NasdaqWindow, cfg.LastNasdaqSyncDate); due {
			if n, err := h.SyncLiveFXRates(ctx); err != nil {
				log.Printf("[fx-sync][nasdaq_open] sync failed: %v", err)
			} else {
				h.upsertSetting(ctx, "localization.fx_last_nasdaq_sync_date", nyDate)
				log.Printf("[fx-sync][nasdaq_open] synced %d currencies for NY date %s", n, nyDate)
			}
			return
		}
	}

	// 2. Periodic interval sync
	if cfg.ScheduleMode == "interval" || cfg.ScheduleMode == "nasdaq_and_interval" {
		intervalDue := cfg.LastSyncAt == ""
		if !intervalDue {
			if parsed, err := time.Parse(time.RFC3339, cfg.LastSyncAt); err == nil {
				intervalDue = time.Since(parsed) >= time.Duration(cfg.IntervalMinutes)*time.Minute
			} else {
				intervalDue = true
			}
		}
		if intervalDue {
			if n, err := h.SyncLiveFXRates(ctx); err != nil {
				log.Printf("[fx-sync][interval] sync failed: %v", err)
			} else {
				log.Printf("[fx-sync][interval] synced %d currencies", n)
			}
		}
	}
}
