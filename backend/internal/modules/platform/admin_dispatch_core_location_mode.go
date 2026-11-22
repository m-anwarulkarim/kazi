package platform

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// AdminSetRiderLocationMode implements PUT /admin/dispatch/riders/{id}/location-mode — an
// admin override used for support/abuse prevention (e.g. forcing a rider who appears to be
// gaming a saved working zone back onto live GPS matching).
func (h *Handler) AdminSetRiderLocationMode(w http.ResponseWriter, r *http.Request) {
	driverID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		dispatchCoreFail(w, "rider location-mode", dispatchCoreErr(http.StatusBadRequest, "invalid_request",
			"Invalid rider ID", "সঠিক রাইডার আইডি দিন"))
		return
	}
	var req struct {
		Mode string `json:"mode"`
	}
	if !dispatchCoreDecode(w, r, &req) {
		return
	}
	mode := req.Mode
	if mode != models.DriverLocationModeLiveGPS && mode != models.DriverLocationModeWorkingZone {
		dispatchCoreFail(w, "rider location-mode", dispatchCoreErr(http.StatusBadRequest, "invalid_request",
			"mode must be 'live_gps' or 'working_zone'", "mode অবশ্যই 'live_gps' অথবা 'working_zone' হতে হবে"))
		return
	}

	var row struct {
		BaseLatSet bool `gorm:"column:base_lat_set"`
	}
	if err := h.db.WithContext(r.Context()).Raw(
		`SELECT (base_lat IS NOT NULL) AS base_lat_set FROM drivers WHERE id = ? AND deleted_at IS NULL`, driverID,
	).Scan(&row).Error; err != nil {
		dispatchCoreFail(w, "rider location-mode", err)
		return
	}
	if mode == models.DriverLocationModeWorkingZone && !row.BaseLatSet {
		dispatchCoreFail(w, "rider location-mode", dispatchCoreErr(http.StatusUnprocessableEntity, "no_working_zone",
			"This rider has no saved working zone yet", "এই রাইডারের কোনো সেভ করা ওয়ার্কিং জোন নেই"))
		return
	}

	res := h.db.WithContext(r.Context()).Exec(
		`UPDATE drivers SET location_mode = ? WHERE id = ? AND deleted_at IS NULL`, mode, driverID)
	if res.Error != nil {
		dispatchCoreFail(w, "rider location-mode", res.Error)
		return
	}
	if res.RowsAffected == 0 {
		dispatchCoreFail(w, "rider location-mode", dispatchCoreErrDriverUnavailable())
		return
	}

	if err := h.writeAuditErr(r, "admin.dispatch.set_rider_location_mode", "driver", driverID.String(),
		map[string]interface{}{"driver_id": driverID, "location_mode": mode}); err != nil {
		dispatchCoreFail(w, "rider location-mode audit", err)
		return
	}

	response.Success(w, http.StatusOK, "Location mode updated", map[string]interface{}{
		"driver_id":     driverID,
		"location_mode": mode,
	})
}
