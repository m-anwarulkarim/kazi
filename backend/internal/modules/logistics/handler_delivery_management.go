package logistics

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// ── Driver Preferred Areas ─────────────────────────────────────────

func (h *LogisticsHandler) ListPreferredAreas(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	svc := h.service.(*logisticsService)

	driver, err := svc.GetDriverByUserID(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Driver not found")
		return
	}

	var areas []struct {
		ID        uuid.UUID  `json:"id"`
		ZoneID    *uuid.UUID `json:"zone_id"`
		Label     *string    `json:"label"`
		CenterLat float64    `json:"center_lat"`
		CenterLng float64    `json:"center_lng"`
		RadiusKm  float64    `json:"radius_km"`
		Priority  int        `json:"priority"`
		IsActive  bool       `json:"is_active"`
		CreatedAt time.Time  `json:"created_at"`
	}
	if err := svc.db.WithContext(r.Context()).Raw(`
		SELECT id, zone_id, label, center_lat, center_lng, radius_km, priority, is_active, created_at
		FROM driver_preferred_areas WHERE driver_id = ? ORDER BY priority ASC, created_at DESC`,
		driver.ID).Scan(&areas).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Preferred areas", areas)
}

func (h *LogisticsHandler) CreatePreferredArea(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	svc := h.service.(*logisticsService)

	driver, err := svc.GetDriverByUserID(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Driver not found")
		return
	}

	var req struct {
		ZoneID    *string  `json:"zone_id"`
		Label     string   `json:"label"`
		CenterLat float64  `json:"center_lat"`
		CenterLng float64  `json:"center_lng"`
		RadiusKm  *float64 `json:"radius_km"`
		Priority  *int     `json:"priority"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if req.CenterLat == 0 || req.CenterLng == 0 {
		response.Error(w, http.StatusBadRequest, "center_lat and center_lng are required")
		return
	}

	// radius disabled per business decision — zone-only dispatch active.
	// The API still accepts radius_km for backward compatibility but stores 0.
	// Re-enable by restoring: radius = *req.RadiusKm when more drivers are onboarded.
	radius := 0.0
	priority := 1
	if req.Priority != nil && *req.Priority > 0 {
		priority = *req.Priority
	}

	var zoneID *uuid.UUID
	if req.ZoneID != nil {
		if parsed, err := uuid.Parse(*req.ZoneID); err == nil {
			zoneID = &parsed
		}
	}

	newID := uuid.New()
	if err := svc.db.WithContext(r.Context()).Exec(`
		INSERT INTO driver_preferred_areas (id, driver_id, zone_id, label, center_lat, center_lng, radius_km, priority, is_active)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, true)`,
		newID, driver.ID, zoneID, strings.TrimSpace(req.Label), req.CenterLat, req.CenterLng, radius, priority,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Preferred area created", map[string]interface{}{
		"id": newID,
	})
}

func (h *LogisticsHandler) DeletePreferredArea(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	svc := h.service.(*logisticsService)

	driver, err := svc.GetDriverByUserID(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Driver not found")
		return
	}

	areaID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid area ID")
		return
	}

	res := svc.db.WithContext(r.Context()).Exec(
		`DELETE FROM driver_preferred_areas WHERE id = ? AND driver_id = ?`, areaID, driver.ID)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Preferred area not found")
		return
	}
	response.Success(w, http.StatusOK, "Preferred area deleted", nil)
}

// ── Return Points (Admin) ──────────────────────────────────────────

func (h *LogisticsHandler) ListReturnPoints(w http.ResponseWriter, r *http.Request) {
	svc := h.service.(*logisticsService)

	var points []struct {
		ID             uuid.UUID `json:"id"`
		ZoneID         uuid.UUID `json:"zone_id"`
		ZoneName       string    `json:"zone_name"`
		Name           string    `json:"name"`
		NameBn         *string   `json:"name_bn"`
		Lat            float64   `json:"lat"`
		Lng            float64   `json:"lng"`
		Capacity       int       `json:"capacity"`
		IsActive       bool      `json:"is_active"`
		CurrentDrivers int       `json:"current_drivers"`
	}
	if err := svc.db.WithContext(r.Context()).Raw(`
		SELECT rp.id, rp.zone_id, z.name AS zone_name, rp.name, rp.name_bn, rp.lat, rp.lng, rp.capacity, rp.is_active,
			(SELECT COUNT(*)::int FROM driver_return_assignments dra
			 WHERE dra.return_point_id = rp.id AND dra.status IN ('assigned','en_route','arrived')) AS current_drivers
		FROM return_points rp
		JOIN zones z ON z.id = rp.zone_id
		WHERE rp.is_active = true
		ORDER BY z.name ASC, rp.name ASC`).Scan(&points).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Return points", points)
}

func (h *LogisticsHandler) CreateReturnPoint(w http.ResponseWriter, r *http.Request) {
	svc := h.service.(*logisticsService)

	var req struct {
		ZoneID   string  `json:"zone_id"`
		Name     string  `json:"name"`
		NameBn   *string `json:"name_bn"`
		Lat      float64 `json:"lat"`
		Lng      float64 `json:"lng"`
		Capacity *int    `json:"capacity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "Name is required")
		return
	}

	zoneID, err := uuid.Parse(strings.TrimSpace(req.ZoneID))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Valid zone_id is required")
		return
	}

	capacity := 5
	if req.Capacity != nil && *req.Capacity > 0 {
		capacity = *req.Capacity
	}

	newID := uuid.New()
	if err := svc.db.WithContext(r.Context()).Exec(`
		INSERT INTO return_points (id, zone_id, name, name_bn, lat, lng, location, capacity, is_active)
		VALUES (?, ?, ?, ?, ?, ?, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?, true)`,
		newID, zoneID, strings.TrimSpace(req.Name), req.NameBn, req.Lat, req.Lng, req.Lng, req.Lat, capacity,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Return point created", map[string]interface{}{"id": newID})
}

// ── Delivery Incidents ─────────────────────────────────────────────

func (h *LogisticsHandler) ReportIncident(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	svc := h.service.(*logisticsService)

	driver, err := svc.GetDriverByUserID(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Driver not found")
		return
	}

	var req struct {
		OrderID     *string  `json:"order_id"`
		Type        string   `json:"type"`
		Severity    string   `json:"severity"`
		Description string   `json:"description"`
		Lat         *float64 `json:"lat"`
		Lng         *float64 `json:"lng"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	validTypes := map[string]bool{
		"safety_issue": true, "vehicle_breakdown": true, "accident": true,
		"package_damage": true, "customer_dispute": true, "route_blocked": true,
		"breakdown": true, "theft": true, "weather": true, "health": true, "other": true,
	}
	if !validTypes[req.Type] {
		response.Error(w, http.StatusBadRequest, "Invalid incident type")
		return
	}

	severity := "medium"
	validSeverities := map[string]bool{"low": true, "medium": true, "high": true, "critical": true}
	if validSeverities[req.Severity] {
		severity = req.Severity
	}

	var orderID *uuid.UUID
	if req.OrderID != nil {
		if parsed, err := uuid.Parse(*req.OrderID); err == nil {
			orderID = &parsed
		}
	}

	newID := uuid.New()
	if err := svc.db.WithContext(r.Context()).Exec(`
		INSERT INTO delivery_incidents (id, order_id, driver_id, type, severity, description, lat, lng, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'reported')`,
		newID, orderID, driver.ID, req.Type, severity, strings.TrimSpace(req.Description), req.Lat, req.Lng,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Incident reported", map[string]interface{}{"id": newID})
}

func (h *LogisticsHandler) AdminListIncidents(w http.ResponseWriter, r *http.Request) {
	svc := h.service.(*logisticsService)

	statusFilter := r.URL.Query().Get("status")
	var incidents []struct {
		ID          uuid.UUID  `json:"id"`
		OrderID     *uuid.UUID `json:"order_id"`
		DriverID    uuid.UUID  `json:"driver_id"`
		DriverName  string     `json:"driver_name"`
		Type        string     `json:"type"`
		Severity    string     `json:"severity"`
		Description *string    `json:"description"`
		Status      string     `json:"status"`
		Resolution  *string    `json:"resolution"`
		CreatedAt   time.Time  `json:"created_at"`
	}

	query := `
		SELECT di.id, di.order_id, di.driver_id,
			COALESCE(u.full_name, u.phone, '') AS driver_name,
			di.type, di.severity, di.description, di.status, di.resolution, di.created_at
		FROM delivery_incidents di
		JOIN drivers d ON d.id = di.driver_id
		JOIN users u ON u.id = d.user_id`
	var args []interface{}
	if statusFilter != "" {
		query += ` WHERE di.status = ?`
		args = append(args, statusFilter)
	}
	query += ` ORDER BY di.created_at DESC LIMIT 100`

	if err := svc.db.WithContext(r.Context()).Raw(query, args...).Scan(&incidents).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Incidents", incidents)
}

func (h *LogisticsHandler) AdminResolveIncident(w http.ResponseWriter, r *http.Request) {
	svc := h.service.(*logisticsService)
	adminUserID := middleware.GetUserID(r)

	incidentID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid incident ID")
		return
	}

	var req struct {
		Resolution   string  `json:"resolution"`
		Status       string  `json:"status"`
		ReassignedTo *string `json:"reassigned_to"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	status := "resolved"
	validStatuses := map[string]bool{"resolved": true, "investigating": true, "escalated": true}
	if validStatuses[req.Status] {
		status = req.Status
	}

	updates := map[string]interface{}{
		"status":     status,
		"resolution": strings.TrimSpace(req.Resolution),
		"updated_at": time.Now().UTC(),
	}
	if status == "resolved" {
		updates["resolved_by"] = adminUserID
		updates["resolved_at"] = time.Now().UTC()
	}
	if req.ReassignedTo != nil {
		if parsed, parseErr := uuid.Parse(*req.ReassignedTo); parseErr == nil {
			updates["reassigned_to"] = parsed
		}
	}

	res := svc.db.WithContext(r.Context()).Table("delivery_incidents").Where("id = ?", incidentID).Updates(updates)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Incident not found")
		return
	}
	response.Success(w, http.StatusOK, "Incident updated", nil)
}

func (h *LogisticsHandler) ListDriverIncidents(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	svc := h.service.(*logisticsService)

	driver, err := svc.GetDriverByUserID(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Driver not found")
		return
	}

	var incidents []struct {
		ID          uuid.UUID  `json:"id"`
		OrderID     *uuid.UUID `json:"order_id"`
		Type        string     `json:"type"`
		Severity    string     `json:"severity"`
		Description *string    `json:"description"`
		Status      string     `json:"status"`
		Resolution  *string    `json:"resolution"`
		CreatedAt   time.Time  `json:"created_at"`
	}
	if err := svc.db.WithContext(r.Context()).Raw(`
		SELECT id, order_id, type, severity, description, status, resolution, created_at
		FROM delivery_incidents WHERE driver_id = ? ORDER BY created_at DESC LIMIT 50`,
		driver.ID).Scan(&incidents).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Driver incidents", incidents)
}
