package admin

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// ── Ride penalty settings (admin) ───────────────────────────────────

type RidePenaltySettings struct {
	// Auto-assign toggles
	AutoAssignEnabled   bool    `json:"auto_assign_enabled"`
	RidesAutoAssign     bool    `json:"rides_auto_assign"`
	FoodAutoAssign      bool    `json:"food_auto_assign"`
	OfferTimeoutSeconds int     `json:"offer_timeout_seconds"`
	MaxOfferAttempts    int     `json:"max_offer_attempts"`
	TimeoutWarningLimit int     `json:"timeout_warning_limit"`
	TimeoutFineBDT      float64 `json:"timeout_fine_bdt"`
	CancelFineBDT       float64 `json:"cancel_fine_bdt"`
	DeclineFineBDT      float64 `json:"decline_fine_bdt"`
	DailyReset          bool    `json:"daily_reset"`
}

// settingReader returns a stored value and whether a row with a non-empty value exists. A missing row is not
// an error (the documented default applies); a failed query is, and must reach the admin as an error.
type settingReader func(key string) (value string, found bool, err error)

func dbSettingReader(db *gorm.DB) settingReader {
	return func(key string) (string, bool, error) {
		var values []string
		if err := db.Raw("SELECT value FROM system_settings WHERE key = ?", key).Scan(&values).Error; err != nil {
			return "", false, err
		}
		if len(values) == 0 || values[0] == "" {
			return "", false, nil
		}
		return values[0], true, nil
	}
}

// readRidePenaltySettings assembles the settings from storage. Defaults fill only rows that do not exist;
// a query failure or a stored value that cannot be parsed is returned, never replaced by a default.
func readRidePenaltySettings(read settingReader) (RidePenaltySettings, error) {
	var firstErr error
	fail := func(key string, err error) {
		if firstErr == nil {
			firstErr = fmt.Errorf("setting %s: %w", key, err)
		}
	}
	str := func(key, fallback string) string {
		v, found, err := read(key)
		if err != nil {
			fail(key, err)
			return fallback
		}
		if !found {
			return fallback
		}
		return v
	}
	boolean := func(key string, fallback bool) bool {
		switch v := str(key, strconv.FormatBool(fallback)); v {
		case "true":
			return true
		case "false":
			return false
		default:
			fail(key, fmt.Errorf("%q is not true or false", v))
			return fallback
		}
	}
	integer := func(key string, fallback int) int {
		v := str(key, strconv.Itoa(fallback))
		n, err := strconv.Atoi(v)
		if err != nil {
			fail(key, fmt.Errorf("%q is not a whole number", v))
			return fallback
		}
		return n
	}
	amount := func(key string, fallback float64) float64 {
		v := str(key, formatSettingAmount(fallback))
		n, err := strconv.ParseFloat(v, 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			fail(key, fmt.Errorf("%q is not a number", v))
			return fallback
		}
		return n
	}

	settings := RidePenaltySettings{
		OfferTimeoutSeconds: integer("ride-penalty.offer_timeout_seconds", 60),
		MaxOfferAttempts:    integer("ride-penalty.max_offer_attempts", 5),
		TimeoutWarningLimit: integer("ride-penalty.timeout_warning_limit", 2),
		TimeoutFineBDT:      amount("ride-penalty.timeout_fine_bdt", 20),
		CancelFineBDT:       amount("ride-penalty.cancel_fine_bdt", 50),
		DeclineFineBDT:      amount("ride-penalty.decline_fine_bdt", 0),
		DailyReset:          boolean("ride-penalty.daily_reset", true),
		AutoAssignEnabled:   boolean("auto-assign.enabled", false),
		RidesAutoAssign:     boolean("auto-assign.rides_enabled", true),
		FoodAutoAssign:      boolean("auto-assign.food_enabled", true),
	}
	if firstErr != nil {
		return RidePenaltySettings{}, firstErr
	}
	return settings, nil
}

// formatSettingAmount keeps every fractional digit (7.5 stays "7.5", 20 stays "20").
func formatSettingAmount(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

type settingRow struct{ key, value, description string }

// ridePenaltySettingRows is what Save stores, in one place so it can be tested without a database.
func ridePenaltySettingRows(req RidePenaltySettings) []settingRow {
	return []settingRow{
		{"ride-penalty.offer_timeout_seconds", strconv.Itoa(req.OfferTimeoutSeconds), "Driver gets this many seconds to accept a ride offer"},
		{"ride-penalty.max_offer_attempts", strconv.Itoa(req.MaxOfferAttempts), "Max number of drivers to try before giving up"},
		{"ride-penalty.timeout_warning_limit", strconv.Itoa(req.TimeoutWarningLimit), "Number of warnings before timeout fines start"},
		{"ride-penalty.timeout_fine_bdt", formatSettingAmount(req.TimeoutFineBDT), "Fine in BDT for timeout after warning limit"},
		{"ride-penalty.cancel_fine_bdt", formatSettingAmount(req.CancelFineBDT), "Fine in BDT for cancelling after accepting ride"},
		{"ride-penalty.decline_fine_bdt", formatSettingAmount(req.DeclineFineBDT), "Fine in BDT for declining ride (0 = no fine)"},
		{"ride-penalty.daily_reset", strconv.FormatBool(req.DailyReset), "Reset warning counters daily"},
		{"auto-assign.enabled", strconv.FormatBool(req.AutoAssignEnabled), "Master switch for auto-assign"},
		{"auto-assign.rides_enabled", strconv.FormatBool(req.RidesAutoAssign), "Auto-assign for ride bookings"},
		{"auto-assign.food_enabled", strconv.FormatBool(req.FoodAutoAssign), "Auto-assign for food orders"},
	}
}

func (h *AdminHandler) GetRidePenaltySettings(w http.ResponseWriter, r *http.Request) {
	settings, err := readRidePenaltySettings(dbSettingReader(h.service.GetDB().WithContext(r.Context())))
	if err != nil {
		log.Printf("[admin] ride penalty settings: %v", err)
		response.Error(w, http.StatusInternalServerError, "Could not load ride penalty settings")
		return
	}
	response.Success(w, http.StatusOK, "Ride penalty settings", settings)
}

func (h *AdminHandler) SaveRidePenaltySettings(w http.ResponseWriter, r *http.Request) {
	var req RidePenaltySettings
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if math.IsNaN(req.TimeoutFineBDT+req.CancelFineBDT+req.DeclineFineBDT) || math.IsInf(req.TimeoutFineBDT+req.CancelFineBDT+req.DeclineFineBDT, 0) {
		response.Error(w, http.StatusBadRequest, "Fines must be finite numbers")
		return
	}

	// All ten rows or none: a half-saved set could leave Auto-Assign on with the wrong timeouts.
	err := h.service.GetDB().WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		for _, row := range ridePenaltySettingRows(req) {
			if err := tx.Exec(`
				INSERT INTO system_settings (key, value, description, created_at, updated_at)
				VALUES (?, ?, ?, NOW(), NOW())
				ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()
			`, row.key, row.value, row.description).Error; err != nil {
				return fmt.Errorf("save %s: %w", row.key, err)
			}
		}
		return nil
	})
	if err != nil {
		log.Printf("[admin] save ride penalty settings: %v", err)
		response.Error(w, http.StatusInternalServerError, "Could not save ride penalty settings")
		return
	}
	response.Success(w, http.StatusOK, "Settings saved", req)
}

// ── Penalty records list (admin view all drivers) ───────────────────

func (h *AdminHandler) ListDriverPenalties(w http.ResponseWriter, r *http.Request) {
	db := h.service.GetDB()
	limit := 50
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, _ := strconv.Atoi(l); parsed > 0 && parsed <= 200 {
			limit = parsed
		}
	}

	var results []map[string]interface{}
	db.Raw(`
		SELECT dp.id, dp.driver_id, dp.ride_id, dp.penalty_type, dp.amount, dp.reason,
			dp.is_warning, dp.deducted, dp.created_at,
			u.name AS driver_name, u.phone AS driver_phone
		FROM driver_penalties dp
		LEFT JOIN drivers d ON d.id = dp.driver_id
		LEFT JOIN users u ON u.id = d.user_id
		ORDER BY dp.created_at DESC
		LIMIT ?
	`, limit).Scan(&results)

	response.Success(w, http.StatusOK, "Driver penalties", results)
}

// ── Offer logs (admin view) ─────────────────────────────────────────

func (h *AdminHandler) ListRideOfferLogs(w http.ResponseWriter, r *http.Request) {
	db := h.service.GetDB()
	rideIDStr := r.URL.Query().Get("ride_id")
	limit := 100

	var results []map[string]interface{}

	if rideIDStr != "" {
		if rideID, err := uuid.Parse(rideIDStr); err == nil {
			db.Raw(`
				SELECT rol.id, rol.ride_id, rol.driver_id, rol.status, rol.distance_km,
					rol.attempt, rol.decline_reason, rol.offered_at, rol.responded_at, rol.expires_at,
					u.name AS driver_name
				FROM ride_offer_logs rol
				LEFT JOIN drivers d ON d.id = rol.driver_id
				LEFT JOIN users u ON u.id = d.user_id
				WHERE rol.ride_id = ?
				ORDER BY rol.offered_at DESC LIMIT ?
			`, rideID, limit).Scan(&results)
		}
	} else {
		db.Raw(`
			SELECT rol.id, rol.ride_id, rol.driver_id, rol.status, rol.distance_km,
				rol.attempt, rol.decline_reason, rol.offered_at, rol.responded_at, rol.expires_at,
				u.name AS driver_name
			FROM ride_offer_logs rol
			LEFT JOIN drivers d ON d.id = rol.driver_id
			LEFT JOIN users u ON u.id = d.user_id
			ORDER BY rol.offered_at DESC LIMIT ?
		`, limit).Scan(&results)
	}

	response.Success(w, http.StatusOK, "Ride offer logs", results)
}
