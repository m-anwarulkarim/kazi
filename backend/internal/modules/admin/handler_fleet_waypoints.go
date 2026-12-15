package admin

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

const defaultWaypointLabel = "Standby Waypoint"

type addDriverWaypointRequest struct {
	Lat    float64    `json:"lat"`
	Lng    float64    `json:"lng"`
	Label  string     `json:"label,omitempty"`
	Note   string     `json:"note,omitempty"`
	ZoneID *uuid.UUID `json:"zone_id,omitempty"`
}

func validateWaypointCoords(lat, lng float64) error {
	if math.IsNaN(lat) || math.IsInf(lat, 0) || math.IsNaN(lng) || math.IsInf(lng, 0) {
		return fmt.Errorf("valid lat and lng coordinates are required")
	}
	if lat < -90 || lat > 90 {
		return fmt.Errorf("lat must be between -90 and 90")
	}
	if lng < -180 || lng > 180 {
		return fmt.Errorf("lng must be between -180 and 180")
	}
	if lat == 0 && lng == 0 {
		return fmt.Errorf("coordinates cannot be (0, 0)")
	}
	return nil
}

func normalizeWaypointLabel(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return defaultWaypointLabel
	}
	if len(s) > 200 {
		return s[:200]
	}
	return s
}

func normalizeWaypointOrder(rawIDs []string) ([]uuid.UUID, error) {
	seen := make(map[uuid.UUID]struct{}, len(rawIDs))
	out := make([]uuid.UUID, 0, len(rawIDs))
	for _, raw := range rawIDs {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		id, err := uuid.Parse(trimmed)
		if err != nil {
			return nil, fmt.Errorf("invalid waypoint_id %q", trimmed)
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out, nil
}

func toDriverWaypointRef(wp liveDriverWaypointRow) DriverWaypointRef {
	return DriverWaypointRef{
		ID: wp.ID, ZoneID: wp.ZoneID, Label: wp.Label, Note: wp.Note,
		Lat: wp.Lat, Lng: wp.Lng, SequenceOrder: wp.SequenceOrder, Status: wp.Status,
	}
}

func listPendingDriverWaypoints(db *gorm.DB, driverID uuid.UUID) []DriverWaypointRef {
	var rows []liveDriverWaypointRow
	_ = db.Raw(`
		SELECT driver_id, id, zone_id, label, COALESCE(note, '') AS note, lat, lng, sequence_order, status
		FROM driver_route_waypoints
		WHERE driver_id = ? AND status = 'pending'
		ORDER BY sequence_order ASC, created_at ASC`, driverID).Scan(&rows).Error
	out := make([]DriverWaypointRef, 0, len(rows))
	for _, wp := range rows {
		out = append(out, toDriverWaypointRef(wp))
	}
	return out
}

// AddDriverWaypoint implements POST /admin/fleet/drivers/{id}/waypoints.
func (h *AdminHandler) AddDriverWaypoint(w http.ResponseWriter, r *http.Request) {
	driverID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid driver ID")
		return
	}
	var req addDriverWaypointRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if err := validateWaypointCoords(req.Lat, req.Lng); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	db := h.db().WithContext(r.Context())
	var existsStr string
	if err := db.Raw(`SELECT id::text FROM drivers WHERE id = ? AND deleted_at IS NULL`, driverID).Scan(&existsStr).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to look up driver")
		return
	}
	if strings.TrimSpace(existsStr) == "" {
		response.Error(w, http.StatusNotFound, "Rider not found")
		return
	}
	var zoneID, createdBy *uuid.UUID
	if req.ZoneID != nil && *req.ZoneID != uuid.Nil {
		zoneID = req.ZoneID
	}
	if uid := middleware.GetUserID(r); uid != uuid.Nil {
		createdBy = &uid
	}

	label, note := normalizeWaypointLabel(req.Label), strings.TrimSpace(req.Note)
	var created DriverWaypointRef
	if err := db.Transaction(func(tx *gorm.DB) error {
		var nextSeq int
		if err := tx.Raw(`SELECT COALESCE(MAX(sequence_order), 0) + 1 FROM driver_route_waypoints WHERE driver_id = ? AND status = 'pending'`, driverID).Scan(&nextSeq).Error; err != nil {
			return err
		}
		var row liveDriverWaypointRow
		if err := tx.Raw(`
			INSERT INTO driver_route_waypoints (driver_id, zone_id, label, note, lat, lng, sequence_order, status, created_by)
			VALUES (?, ?, ?, NULLIF(?, ''), ?, ?, ?, 'pending', ?)
			RETURNING driver_id, id, zone_id, label, COALESCE(note, '') AS note, lat, lng, sequence_order, status`,
			driverID, zoneID, label, note, req.Lat, req.Lng, nextSeq, createdBy).Scan(&row).Error; err != nil {
			return err
		}
		created = toDriverWaypointRef(row)
		return nil
	}); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to add waypoint", err.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Waypoint added", map[string]any{
		"waypoint": created, "planned_waypoints": listPendingDriverWaypoints(db, driverID),
	})
}

// DeleteDriverWaypoint implements DELETE /admin/fleet/drivers/{id}/waypoints/{waypointId}.
func (h *AdminHandler) DeleteDriverWaypoint(w http.ResponseWriter, r *http.Request) {
	driverID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid driver ID")
		return
	}
	waypointID, err := uuid.Parse(chi.URLParam(r, "waypointId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid waypoint ID")
		return
	}
	db := h.db().WithContext(r.Context())
	res := db.Exec(`UPDATE driver_route_waypoints SET status = 'cancelled', updated_at = NOW() WHERE id = ? AND driver_id = ? AND status = 'pending'`, waypointID, driverID)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to remove waypoint")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Waypoint not found")
		return
	}
	response.Success(w, http.StatusOK, "Waypoint removed", map[string]any{
		"planned_waypoints": listPendingDriverWaypoints(db, driverID),
	})
}

// ReorderDriverWaypoints implements PUT /admin/fleet/drivers/{id}/waypoints/reorder.
func (h *AdminHandler) ReorderDriverWaypoints(w http.ResponseWriter, r *http.Request) {
	driverID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid driver ID")
		return
	}
	var req struct {
		WaypointIDs []string `json:"waypoint_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	ids, err := normalizeWaypointOrder(req.WaypointIDs)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	db := h.db().WithContext(r.Context())
	if err := db.Transaction(func(tx *gorm.DB) error {
		for idx, wpID := range ids {
			if err := tx.Exec(`UPDATE driver_route_waypoints SET sequence_order = ?, updated_at = NOW() WHERE id = ? AND driver_id = ? AND status = 'pending'`, idx+1, wpID, driverID).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to reorder waypoints")
		return
	}
	response.Success(w, http.StatusOK, "Waypoints reordered", map[string]any{
		"planned_waypoints": listPendingDriverWaypoints(db, driverID),
	})
}
