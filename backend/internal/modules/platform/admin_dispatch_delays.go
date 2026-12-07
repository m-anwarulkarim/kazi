package platform

import (
	"encoding/json"
	"net/http"

	"github.com/kazi/delivery-platform/internal/shared/response"
)

const dispatchDelayThresholdsKey = "dispatch_delay_thresholds"

// DispatchDelayThresholds stores the shared SLA delay limits (in minutes) across all admins & dispatchers.
type DispatchDelayThresholds struct {
	Merchant   int `json:"merchant"`
	Unassigned int `json:"unassigned"`
	Pickup     int `json:"pickup"`
	Delivery   int `json:"delivery"`
	GPS        int `json:"gps"`
}

func defaultDispatchDelayThresholds() DispatchDelayThresholds {
	return DispatchDelayThresholds{
		Merchant:   5,
		Unassigned: 15,
		Pickup:     30,
		Delivery:   60,
		GPS:        10,
	}
}

func clampDelayMinutes(v, fallback int) int {
	if v < 1 {
		return fallback
	}
	if v > 1440 {
		return 1440
	}
	return v
}

// GetDispatchDelayThresholds returns the platform-wide dispatch delay thresholds stored in system_settings.
func (h *Handler) GetDispatchDelayThresholds(w http.ResponseWriter, r *http.Request) {
	cfg := defaultDispatchDelayThresholds()
	var raw string
	err := h.db.WithContext(r.Context()).Raw(
		`SELECT value FROM system_settings WHERE key = ? LIMIT 1`,
		dispatchDelayThresholdsKey,
	).Scan(&raw).Error
	if err == nil && raw != "" {
		var saved DispatchDelayThresholds
		if json.Unmarshal([]byte(raw), &saved) == nil {
			cfg = DispatchDelayThresholds{
				Merchant:   clampDelayMinutes(saved.Merchant, cfg.Merchant),
				Unassigned: clampDelayMinutes(saved.Unassigned, cfg.Unassigned),
				Pickup:     clampDelayMinutes(saved.Pickup, cfg.Pickup),
				Delivery:   clampDelayMinutes(saved.Delivery, cfg.Delivery),
				GPS:        clampDelayMinutes(saved.GPS, cfg.GPS),
			}
		}
	}
	response.Success(w, http.StatusOK, "Dispatch delay thresholds", cfg)
}

// SaveDispatchDelayThresholds updates the shared dispatch delay thresholds for all admins & dispatchers.
func (h *Handler) SaveDispatchDelayThresholds(w http.ResponseWriter, r *http.Request) {
	access := dispatchAccessFrom(r.Context())
	if !access.Admin {
		response.Error(w, http.StatusForbidden, "Only admins can update shared delay thresholds")
		return
	}

	var req DispatchDelayThresholds
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	for _, v := range []int{req.Merchant, req.Unassigned, req.Pickup, req.Delivery, req.GPS} {
		if v < 1 || v > 1440 {
			response.Error(w, http.StatusBadRequest, "Each delay threshold must be between 1 and 1440 minutes")
			return
		}
	}

	encoded, err := json.Marshal(req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to serialize thresholds")
		return
	}

	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO system_settings (id, key, value, description, setting_group, created_at, updated_at)
		VALUES (gen_random_uuid(), ?, ?, 'Shared dispatch delay alert thresholds in minutes', 'dispatch', now(), now())
		ON CONFLICT (key) DO UPDATE
		SET value = EXCLUDED.value, updated_at = now()`,
		dispatchDelayThresholdsKey, string(encoded),
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save delay thresholds")
		return
	}

	h.writeAudit(r, "admin.dispatch.delay_thresholds.update", "system_setting", dispatchDelayThresholdsKey, req)
	response.Success(w, http.StatusOK, "Shared delay thresholds saved", req)
}
