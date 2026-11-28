package admin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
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

func (h *AdminHandler) GetRidePenaltySettings(w http.ResponseWriter, r *http.Request) {
	db := h.service.GetDB()
	read := func(key string, fallback string) string {
		var val string
		if err := db.Raw("SELECT value FROM system_settings WHERE key = ?", key).Scan(&val).Error; err != nil || val == "" {
			return fallback
		}
		return val
	}
	readInt := func(key string, fb int) int {
		v, err := strconv.Atoi(read(key, fmt.Sprintf("%d", fb)))
		if err != nil {
			return fb
		}
		return v
	}
	readFloat := func(key string, fb float64) float64 {
		v, err := strconv.ParseFloat(read(key, fmt.Sprintf("%.0f", fb)), 64)
		if err != nil {
			return fb
		}
		return v
	}

	settings := RidePenaltySettings{
		OfferTimeoutSeconds: readInt("ride-penalty.offer_timeout_seconds", 60),
		MaxOfferAttempts:    readInt("ride-penalty.max_offer_attempts", 5),
		TimeoutWarningLimit: readInt("ride-penalty.timeout_warning_limit", 2),
		TimeoutFineBDT:      readFloat("ride-penalty.timeout_fine_bdt", 20),
		CancelFineBDT:       readFloat("ride-penalty.cancel_fine_bdt", 50),
		DeclineFineBDT:      readFloat("ride-penalty.decline_fine_bdt", 0),
		DailyReset:          read("ride-penalty.daily_reset", "true") == "true",
		AutoAssignEnabled:   read("auto-assign.enabled", "false") == "true",
		RidesAutoAssign:     read("auto-assign.rides_enabled", "true") == "true",
		FoodAutoAssign:      read("auto-assign.food_enabled", "true") == "true",
	}
	response.Success(w, http.StatusOK, "Ride penalty settings", settings)
}

func (h *AdminHandler) SaveRidePenaltySettings(w http.ResponseWriter, r *http.Request) {
	var req RidePenaltySettings
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	db := h.service.GetDB()
	save := func(key, val, desc string) {
		db.Exec(`
			INSERT INTO system_settings (key, value, description, created_at, updated_at)
			VALUES (?, ?, ?, NOW(), NOW())
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()
		`, key, val, desc)
	}

	save("ride-penalty.offer_timeout_seconds", fmt.Sprintf("%d", req.OfferTimeoutSeconds), "Driver gets this many seconds to accept a ride offer")
	save("ride-penalty.max_offer_attempts", fmt.Sprintf("%d", req.MaxOfferAttempts), "Max number of drivers to try before giving up")
	save("ride-penalty.timeout_warning_limit", fmt.Sprintf("%d", req.TimeoutWarningLimit), "Number of warnings before timeout fines start")
	save("ride-penalty.timeout_fine_bdt", fmt.Sprintf("%.0f", req.TimeoutFineBDT), "Fine in BDT for timeout after warning limit")
	save("ride-penalty.cancel_fine_bdt", fmt.Sprintf("%.0f", req.CancelFineBDT), "Fine in BDT for cancelling after accepting ride")
	save("ride-penalty.decline_fine_bdt", fmt.Sprintf("%.0f", req.DeclineFineBDT), "Fine in BDT for declining ride (0 = no fine)")
	dailyReset := "false"
	if req.DailyReset {
		dailyReset = "true"
	}
	save("ride-penalty.daily_reset", dailyReset, "Reset warning counters daily")

	autoAssignEnabled := "false"
	if req.AutoAssignEnabled {
		autoAssignEnabled = "true"
	}
	save("auto-assign.enabled", autoAssignEnabled, "Master switch for auto-assign")
	ridesAA := "false"
	if req.RidesAutoAssign {
		ridesAA = "true"
	}
	save("auto-assign.rides_enabled", ridesAA, "Auto-assign for ride bookings")
	foodAA := "false"
	if req.FoodAutoAssign {
		foodAA = "true"
	}
	save("auto-assign.food_enabled", foodAA, "Auto-assign for food orders")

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
