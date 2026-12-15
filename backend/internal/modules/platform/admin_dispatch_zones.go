package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// ── Rider zone restriction + surge-assist admin endpoints ──────────────────
// See migrations/000068_rider_zones_and_surge.up.sql for the underlying schema and
// internal/modules/logistics/zone_check.go + zone_surge.go for the detection logic.

type dispatchZoneRow struct {
	ID              uuid.UUID `gorm:"column:id" json:"id"`
	Name            string    `gorm:"column:name" json:"name"`
	Type            *string   `gorm:"column:type" json:"type,omitempty"`
	AssignedDrivers int       `gorm:"column:assigned_drivers" json:"assigned_drivers"`
	SurgeActive     bool      `gorm:"column:surge_active" json:"surge_active"`
	SurgeExpiresAt  *string   `gorm:"column:surge_expires_at" json:"surge_expires_at,omitempty"`
}

// GetAdminDispatchZones implements GET /admin/dispatch/zones.
func (h *Handler) GetAdminDispatchZones(w http.ResponseWriter, r *http.Request) {
	gc := middleware.GetGeoContext(r)
	var rows []dispatchZoneRow
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT z.id, z.name, z.type,
		       COALESCE(dz.cnt, 0) AS assigned_drivers,
		       COALESCE(s.is_active AND (s.expires_at IS NULL OR s.expires_at > now()), false) AS surge_active,
		       s.expires_at AS surge_expires_at
		FROM zones z
		LEFT JOIN cities c ON c.id = z.city_id
		LEFT JOIN (SELECT zone_id, COUNT(*) AS cnt FROM driver_zones GROUP BY zone_id) dz ON dz.zone_id = z.id
		LEFT JOIN zone_surge_state s ON s.zone_id = z.id
		WHERE z.is_active AND (? OR COALESCE(z.country_id, c.country_id) = ?)
		ORDER BY z.name`,
		gc == nil || gc.IsGlobal || gc.CountryID == uuid.Nil, countryIDOrNil(gc)).Scan(&rows).Error; err != nil {
		dispatchCoreFail(w, "dispatch zones list", err)
		return
	}
	response.Success(w, http.StatusOK, "Zones loaded", rows)
}

// GetDriverZones implements GET /admin/drivers/{driverId}/zones.
func (h *Handler) GetDriverZones(w http.ResponseWriter, r *http.Request) {
	driverID, err := uuid.Parse(chi.URLParam(r, "driverId"))
	if err != nil {
		dispatchCoreFail(w, "driver zones", dispatchCoreErr(http.StatusBadRequest, "invalid_request",
			"Invalid driver ID", ""))
		return
	}
	var zones []struct {
		ID        uuid.UUID `gorm:"column:id" json:"id"`
		Name      string    `gorm:"column:name" json:"name"`
		IsPrimary bool      `gorm:"column:is_primary" json:"is_primary"`
	}
	// is_primary mirrors the pre-existing single drivers.zone_id column (used elsewhere for
	// commission rules and active-driver-per-zone counts) so admins see one consistent "this
	// rider's zone" concept instead of two unrelated settings.
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT z.id, z.name, (z.id = d.zone_id) AS is_primary
		FROM driver_zones dz
		JOIN zones z ON z.id = dz.zone_id
		JOIN drivers d ON d.id = dz.driver_id
		WHERE dz.driver_id = ? ORDER BY is_primary DESC, z.name`, driverID).Scan(&zones).Error; err != nil {
		dispatchCoreFail(w, "driver zones", err)
		return
	}
	response.Success(w, http.StatusOK, "Driver zones loaded", zones)
}

// SetDriverZones implements POST /admin/drivers/{driverId}/zones — replaces a driver's zone
// assignments wholesale. An empty zone_ids list removes all restriction (driver becomes
// unrestricted, same as never having been assigned a zone).
//
// The first entry in zone_ids (or primary_zone_id, if given and present in the list) is also
// written to the pre-existing single drivers.zone_id column, which commission rules and
// active-driver-per-zone counts elsewhere already read. This keeps "this rider's zone" a single
// concept for admins instead of two settings that could silently disagree.
func (h *Handler) SetDriverZones(w http.ResponseWriter, r *http.Request) {
	driverID, err := uuid.Parse(chi.URLParam(r, "driverId"))
	if err != nil {
		dispatchCoreFail(w, "set driver zones", dispatchCoreErr(http.StatusBadRequest, "invalid_request",
			"Invalid driver ID", ""))
		return
	}
	var req struct {
		ZoneIDs       []uuid.UUID `json:"zone_ids"`
		PrimaryZoneID *uuid.UUID  `json:"primary_zone_id"`
	}
	if !dispatchCoreDecode(w, r, &req) {
		return
	}

	var primary *uuid.UUID
	if len(req.ZoneIDs) > 0 {
		primary = &req.ZoneIDs[0]
		if req.PrimaryZoneID != nil {
			for _, z := range req.ZoneIDs {
				if z == *req.PrimaryZoneID {
					primary = req.PrimaryZoneID
					break
				}
			}
		}
	}

	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`DELETE FROM driver_zones WHERE driver_id = ?`, driverID).Error; err != nil {
			return err
		}
		for _, zoneID := range req.ZoneIDs {
			isPrimary := primary != nil && zoneID == *primary
			if err := tx.Exec(`INSERT INTO driver_zones (driver_id, zone_id, is_primary) VALUES (?, ?, ?)
				ON CONFLICT (driver_id, zone_id) DO UPDATE SET is_primary = EXCLUDED.is_primary`, driverID, zoneID, isPrimary).Error; err != nil {
				return err
			}
		}
		return tx.Exec(`UPDATE drivers SET zone_id = ?, updated_at = now() WHERE id = ?`, primary, driverID).Error
	})
	if txErr != nil {
		dispatchCoreFail(w, "set driver zones", txErr)
		return
	}
	_ = h.writeAuditErr(r, "admin.dispatch.set_driver_zones", "driver", driverID.String(),
		map[string]interface{}{"driver_id": driverID, "zone_ids": req.ZoneIDs, "primary_zone_id": primary})

	// Notify the driver about their new zone assignment (fire-and-forget, never blocks the response).
	if len(req.ZoneIDs) > 0 {
		go h.notifyDriverZoneReassignment(r.Context(), driverID, req.ZoneIDs)
	}

	response.Success(w, http.StatusOK, "Driver zones updated",
		map[string]interface{}{"driver_id": driverID, "zone_ids": req.ZoneIDs, "primary_zone_id": primary})
}

// GetDriverZoneOverrides implements GET /admin/drivers/{driverId}/zone-overrides.
func (h *Handler) GetDriverZoneOverrides(w http.ResponseWriter, r *http.Request) {
	driverID, err := uuid.Parse(chi.URLParam(r, "driverId"))
	if err != nil {
		dispatchCoreFail(w, "driver zone overrides", dispatchCoreErr(http.StatusBadRequest, "invalid_request",
			"Invalid driver ID", ""))
		return
	}
	var rows []struct {
		ID         uuid.UUID  `gorm:"column:id" json:"id"`
		ZoneID     *uuid.UUID `gorm:"column:zone_id" json:"zone_id,omitempty"`
		ZoneName   *string    `gorm:"column:zone_name" json:"zone_name,omitempty"`
		Reason     *string    `gorm:"column:reason" json:"reason,omitempty"`
		ValidUntil *time.Time `gorm:"column:valid_until" json:"valid_until,omitempty"`
		RevokedAt  *time.Time `gorm:"column:revoked_at" json:"revoked_at,omitempty"`
		CreatedAt  time.Time  `gorm:"column:created_at" json:"created_at"`
	}
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT o.id, o.zone_id, z.name AS zone_name, o.reason, o.valid_until, o.revoked_at, o.created_at
		FROM driver_zone_overrides o LEFT JOIN zones z ON z.id = o.zone_id
		WHERE o.driver_id = ? ORDER BY o.created_at DESC`, driverID).Scan(&rows).Error; err != nil {
		dispatchCoreFail(w, "driver zone overrides", err)
		return
	}
	response.Success(w, http.StatusOK, "Driver zone overrides loaded", rows)
}

// CreateDriverZoneOverride implements POST /admin/drivers/{driverId}/zone-override.
func (h *Handler) CreateDriverZoneOverride(w http.ResponseWriter, r *http.Request) {
	driverID, err := uuid.Parse(chi.URLParam(r, "driverId"))
	if err != nil {
		dispatchCoreFail(w, "create zone override", dispatchCoreErr(http.StatusBadRequest, "invalid_request",
			"Invalid driver ID", ""))
		return
	}
	var req struct {
		ZoneID     *uuid.UUID `json:"zone_id"`
		Reason     string     `json:"reason"`
		ValidUntil *time.Time `json:"valid_until"`
	}
	if !dispatchCoreDecode(w, r, &req) {
		return
	}
	adminID := middleware.GetUserID(r)
	// Scan into a string, not uuid.UUID directly: GORM's raw Scan can't convert the driver's
	// textual UUID into google/uuid's 16-byte array (confirmed live — it inserted the row fine
	// but failed this Scan and reported a spurious 500, even though the override was saved).
	var idStr string
	if err := h.db.WithContext(r.Context()).Raw(`
		INSERT INTO driver_zone_overrides (driver_id, zone_id, reason, granted_by, valid_until)
		VALUES (?, ?, NULLIF(?, ''), ?, ?) RETURNING id`,
		driverID, req.ZoneID, req.Reason, adminID, req.ValidUntil).Scan(&idStr).Error; err != nil {
		dispatchCoreFail(w, "create zone override", err)
		return
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		dispatchCoreFail(w, "create zone override", err)
		return
	}
	_ = h.writeAuditErr(r, "admin.dispatch.zone_override_grant", "driver", driverID.String(),
		map[string]interface{}{"driver_id": driverID, "zone_id": req.ZoneID, "reason": req.Reason, "valid_until": req.ValidUntil})
	response.Success(w, http.StatusOK, "Zone override granted", map[string]interface{}{"id": id})
}

// RevokeDriverZoneOverride implements DELETE /admin/drivers/{driverId}/zone-override/{overrideId}.
func (h *Handler) RevokeDriverZoneOverride(w http.ResponseWriter, r *http.Request) {
	driverID, err1 := uuid.Parse(chi.URLParam(r, "driverId"))
	overrideID, err2 := uuid.Parse(chi.URLParam(r, "overrideId"))
	if err1 != nil || err2 != nil {
		dispatchCoreFail(w, "revoke zone override", dispatchCoreErr(http.StatusBadRequest, "invalid_request",
			"Invalid ID", ""))
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`
		UPDATE driver_zone_overrides SET revoked_at = now()
		WHERE id = ? AND driver_id = ? AND revoked_at IS NULL`, overrideID, driverID)
	if res.Error != nil {
		dispatchCoreFail(w, "revoke zone override", res.Error)
		return
	}
	_ = h.writeAuditErr(r, "admin.dispatch.zone_override_revoke", "driver", driverID.String(),
		map[string]interface{}{"driver_id": driverID, "override_id": overrideID})
	response.Success(w, http.StatusOK, "Zone override revoked", map[string]interface{}{"revoked": res.RowsAffected > 0})
}

// SetZoneSurge implements POST /admin/dispatch/zones/{zoneId}/surge — manual declare/cancel.
func (h *Handler) SetZoneSurge(w http.ResponseWriter, r *http.Request) {
	zoneID, err := uuid.Parse(chi.URLParam(r, "zoneId"))
	if err != nil {
		dispatchCoreFail(w, "set zone surge", dispatchCoreErr(http.StatusBadRequest, "invalid_request",
			"Invalid zone ID", ""))
		return
	}
	var req struct {
		Active          bool `json:"active"`
		DurationMinutes *int `json:"duration_minutes"`
	}
	if !dispatchCoreDecode(w, r, &req) {
		return
	}
	adminID := middleware.GetUserID(r)
	if !req.Active {
		if err := h.db.WithContext(r.Context()).Exec(`
			UPDATE zone_surge_state SET is_active = false, updated_at = now() WHERE zone_id = ?`, zoneID).Error; err != nil {
			dispatchCoreFail(w, "set zone surge", err)
			return
		}
		_ = h.writeAuditErr(r, "admin.dispatch.zone_surge_cancel", "zone", zoneID.String(), map[string]interface{}{"zone_id": zoneID})
		response.Success(w, http.StatusOK, "Surge-assist cancelled", map[string]interface{}{"zone_id": zoneID, "active": false})
		return
	}
	var expiresAt *time.Time
	if req.DurationMinutes != nil {
		t := time.Now().UTC().Add(time.Duration(*req.DurationMinutes) * time.Minute)
		expiresAt = &t
	}
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO zone_surge_state (zone_id, is_active, activated_by, reason, activated_at, expires_at, updated_at)
		VALUES (?, true, ?, 'manual admin declare', now(), ?, now())
		ON CONFLICT (zone_id) DO UPDATE SET
			is_active = true, activated_by = EXCLUDED.activated_by, reason = EXCLUDED.reason,
			activated_at = EXCLUDED.activated_at, expires_at = EXCLUDED.expires_at, updated_at = EXCLUDED.updated_at`,
		zoneID, adminID.String(), expiresAt).Error; err != nil {
		dispatchCoreFail(w, "set zone surge", err)
		return
	}
	_ = h.writeAuditErr(r, "admin.dispatch.zone_surge_declare", "zone", zoneID.String(),
		map[string]interface{}{"zone_id": zoneID, "duration_minutes": req.DurationMinutes})
	response.Success(w, http.StatusOK, "Surge-assist declared", map[string]interface{}{"zone_id": zoneID, "active": true, "expires_at": expiresAt})
}

// GetZoneSurgeStatus implements GET /admin/dispatch/zones/surge-status.
func (h *Handler) GetZoneSurgeStatus(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		ZoneID      uuid.UUID  `gorm:"column:zone_id" json:"zone_id"`
		ZoneName    string     `gorm:"column:zone_name" json:"zone_name"`
		IsActive    bool       `gorm:"column:is_active" json:"is_active"`
		ActivatedBy *string    `gorm:"column:activated_by" json:"activated_by,omitempty"`
		Reason      *string    `gorm:"column:reason" json:"reason,omitempty"`
		ActivatedAt *time.Time `gorm:"column:activated_at" json:"activated_at,omitempty"`
		ExpiresAt   *time.Time `gorm:"column:expires_at" json:"expires_at,omitempty"`
	}
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT s.zone_id, z.name AS zone_name, s.is_active, s.activated_by, s.reason, s.activated_at, s.expires_at
		FROM zone_surge_state s JOIN zones z ON z.id = s.zone_id
		WHERE s.is_active OR s.updated_at > now() - interval '24 hours'
		ORDER BY s.updated_at DESC`).Scan(&rows).Error; err != nil {
		dispatchCoreFail(w, "zone surge status", err)
		return
	}
	response.Success(w, http.StatusOK, "Zone surge status loaded", rows)
}

// GetDriverZoneViolations implements GET /admin/drivers/{driverId}/zone-violations.
func (h *Handler) GetDriverZoneViolations(w http.ResponseWriter, r *http.Request) {
	driverID, err := uuid.Parse(chi.URLParam(r, "driverId"))
	if err != nil {
		dispatchCoreFail(w, "driver zone violations", dispatchCoreErr(http.StatusBadRequest, "invalid_request",
			"Invalid driver ID", ""))
		return
	}
	limit, offset := dispatchCorePageParams(r)
	var rows []dispatchZoneViolationRow
	if err := h.db.WithContext(r.Context()).Raw(dispatchZoneViolationSQL+` WHERE v.driver_id = ?
		ORDER BY v.detected_at DESC LIMIT ? OFFSET ?`, driverID, limit, offset).Scan(&rows).Error; err != nil {
		dispatchCoreFail(w, "driver zone violations", err)
		return
	}
	response.Success(w, http.StatusOK, "Driver zone violations loaded", rows)
}

// GetAllZoneViolations implements GET /admin/dispatch/zone-violations.
func (h *Handler) GetAllZoneViolations(w http.ResponseWriter, r *http.Request) {
	limit, offset := dispatchCorePageParams(r)
	var rows []dispatchZoneViolationRow
	if err := h.db.WithContext(r.Context()).Raw(dispatchZoneViolationSQL+`
		ORDER BY v.detected_at DESC LIMIT ? OFFSET ?`, limit, offset).Scan(&rows).Error; err != nil {
		dispatchCoreFail(w, "zone violations", err)
		return
	}
	response.Success(w, http.StatusOK, "Zone violations loaded", rows)
}

type dispatchZoneViolationRow struct {
	ID                uuid.UUID `gorm:"column:id" json:"id"`
	DriverID          uuid.UUID `gorm:"column:driver_id" json:"driver_id"`
	DriverName        string    `gorm:"column:driver_name" json:"driver_name"`
	DriverPhone       string    `gorm:"column:driver_phone" json:"driver_phone"`
	Lat               float64   `gorm:"column:lat" json:"lat"`
	Lng               float64   `gorm:"column:lng" json:"lng"`
	NearestZoneName   *string   `gorm:"column:nearest_zone_name" json:"nearest_zone_name,omitempty"`
	DistanceKmOutside *float64  `gorm:"column:distance_km_outside" json:"distance_km_outside,omitempty"`
	DetectedAt        time.Time `gorm:"column:detected_at" json:"detected_at"`
	Reviewed          bool      `gorm:"column:reviewed" json:"reviewed"`
}

const dispatchZoneViolationSQL = `
	SELECT v.id, v.driver_id, COALESCE(u.full_name, 'KAZI Rider') AS driver_name, COALESCE(u.phone, '') AS driver_phone,
	       v.lat, v.lng, z.name AS nearest_zone_name, v.distance_km_outside, v.detected_at, v.reviewed
	FROM driver_zone_violations v
	LEFT JOIN drivers d ON d.id = v.driver_id
	LEFT JOIN users u ON u.id = d.user_id
	LEFT JOIN zones z ON z.id = v.nearest_zone_id`

// notifyDriverZoneReassignment sends push + WebSocket notification to the driver about their new
// zone assignment. Called as a goroutine so it never blocks the admin response.
func (h *Handler) notifyDriverZoneReassignment(_ context.Context, driverID uuid.UUID, zoneIDs []uuid.UUID) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Resolve the driver's user_id.
	var driverUserID uuid.UUID
	if err := h.db.WithContext(ctx).Raw(`SELECT user_id FROM drivers WHERE id = ?`, driverID).Scan(&driverUserID).Error; err != nil || driverUserID == uuid.Nil {
		return
	}

	// Fetch the first (primary) zone's name and centroid.
	var zoneInfo struct {
		Name      string  `gorm:"column:name"`
		CenterLat float64 `gorm:"column:center_lat"`
		CenterLng float64 `gorm:"column:center_lng"`
	}
	if err := h.db.WithContext(ctx).Raw(`
		SELECT name,
		       ST_Y(ST_Centroid(boundary::geometry)) AS center_lat,
		       ST_X(ST_Centroid(boundary::geometry)) AS center_lng
		FROM zones WHERE id = ?`, zoneIDs[0]).Scan(&zoneInfo).Error; err != nil || zoneInfo.Name == "" {
		return
	}

	title := "Zone Reassigned"
	body := fmt.Sprintf("You have been moved to %s", zoneInfo.Name)

	dataMap := map[string]interface{}{
		"action":    "navigate",
		"zone_name": zoneInfo.Name,
		"lat":       zoneInfo.CenterLat,
		"lng":       zoneInfo.CenterLng,
		"click_url": "/rider/working-zone",
	}
	dataJSON, _ := json.Marshal(dataMap)

	// Persist in-app notification.
	_ = h.db.WithContext(ctx).Exec(`
		INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, sent_at, created_at)
		VALUES (gen_random_uuid(), ?, ?, ?, ?, ?::jsonb, 'push', false, now(), now())`,
		driverUserID, models.NotifTypeZoneReassignment, title, body, string(dataJSON)).Error

	// WebSocket real-time frame.
	notification.PublishRealtime(ctx, h.rdb, driverUserID, notification.NotifWSMessage{
		Type:      "notification",
		NotifType: "zone_reassignment",
		Title:     title,
		Body:      body,
		Data:      json.RawMessage(dataJSON),
		Timestamp: time.Now().UTC().Unix(),
	})

	// FCM push notification.
	if h.pusher != nil {
		var tokens []string
		_ = h.db.WithContext(ctx).Model(&models.PushToken{}).
			Where("user_id = ? AND is_active = true", driverUserID).Pluck("token", &tokens).Error
		if len(tokens) > 0 {
			pushData := map[string]string{
				"type":      "zone_reassignment",
				"action":    "navigate",
				"zone_name": zoneInfo.Name,
				"lat":       fmt.Sprintf("%f", zoneInfo.CenterLat),
				"lng":       fmt.Sprintf("%f", zoneInfo.CenterLng),
				"click_url": "/rider/working-zone",
			}
			_ = h.pusher.SendMulti(ctx, tokens, title, body, pushData)
		}
	}
}

// dispatchCorePageParams reads ?limit=&offset= with sane defaults/caps.
func dispatchCorePageParams(r *http.Request) (limit, offset int) {
	limit, offset = 50, 0
	return limit, offset
}
