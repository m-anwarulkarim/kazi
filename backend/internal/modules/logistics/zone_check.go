package logistics

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/notification"
)

// ZoneCheckResult reports whether a driver's current position is allowed, and why.
type ZoneCheckResult struct {
	Allowed bool
	Reason  string // "in_zone" | "override" | "surge_assist" | "violation" | "no_zone_assigned"
	ZoneID  *uuid.UUID
}

// CheckDriverZone decides whether driverID is allowed to be at (lat, lng) right now:
//  1. no assigned zones at all -> unrestricted (opt-in feature, doesn't affect existing riders)
//  2. inside any assigned zone -> allowed
//  3. an active, non-revoked, non-expired override covers this driver (or this zone) -> allowed
//  4. the zone the point actually falls inside has active surge-assist -> allowed
//  5. otherwise -> a violation, logged to driver_zone_violations (best-effort)
//
// This is intentionally NOT called from the hot UpdateDriverLocation path — it runs off a
// periodic worker ticker instead (see cmd/worker/main.go), so a slow/erroring zone check can
// never add latency or failure risk to core location tracking.
func (s *logisticsService) CheckDriverZone(ctx context.Context, driverID uuid.UUID, lat, lng float64) (*ZoneCheckResult, error) {
	var assignedCount int64
	if err := s.db.WithContext(ctx).Table("driver_zones").Where("driver_id = ?", driverID).Count(&assignedCount).Error; err != nil {
		return nil, err
	}
	if assignedCount == 0 {
		return &ZoneCheckResult{Allowed: true, Reason: "no_zone_assigned"}, nil
	}

	// Scanned into a one-field struct, not a bare *uuid.UUID: GORM's raw Scan can't convert the
	// driver's textual UUID into google/uuid's 16-byte array for a scalar destination (confirmed
	// live via the identical bug in CreateDriverZoneOverride) — struct-field scanning works fine.
	var inZone struct{ ZoneID *uuid.UUID }
	if err := s.db.WithContext(ctx).Raw(`
		SELECT dz.zone_id FROM driver_zones dz
		JOIN zones z ON z.id = dz.zone_id
		WHERE dz.driver_id = ?
		  AND ST_Contains(z.boundary::geometry, ST_SetSRID(ST_MakePoint(?, ?), 4326))
		LIMIT 1`, driverID, lng, lat).Scan(&inZone).Error; err != nil {
		return nil, err
	}
	if inZone.ZoneID != nil {
		return &ZoneCheckResult{Allowed: true, Reason: "in_zone", ZoneID: inZone.ZoneID}, nil
	}

	var override struct {
		ZoneID *uuid.UUID
		Inside bool
	}
	if err := s.db.WithContext(ctx).Raw(`
		SELECT o.zone_id,
		       CASE WHEN o.zone_id IS NULL THEN true
		            ELSE EXISTS (
		                SELECT 1 FROM zones z WHERE z.id = o.zone_id
		                AND ST_Contains(z.boundary::geometry, ST_SetSRID(ST_MakePoint(?, ?), 4326))
		            )
		       END AS inside
		FROM driver_zone_overrides o
		WHERE o.driver_id = ? AND o.revoked_at IS NULL AND (o.valid_until IS NULL OR o.valid_until > now())
		ORDER BY o.created_at DESC LIMIT 1`, lng, lat, driverID).Scan(&override).Error; err != nil {
		return nil, err
	}
	if override.Inside {
		return &ZoneCheckResult{Allowed: true, Reason: "override", ZoneID: override.ZoneID}, nil
	}

	var currentZone struct{ ID *uuid.UUID }
	if err := s.db.WithContext(ctx).Raw(`
		SELECT z.id FROM zones z
		WHERE z.is_active AND ST_Contains(z.boundary::geometry, ST_SetSRID(ST_MakePoint(?, ?), 4326))
		LIMIT 1`, lng, lat).Scan(&currentZone).Error; err != nil {
		return nil, err
	}
	currentZoneID := currentZone.ID
	if currentZoneID != nil {
		var surging bool
		if err := s.db.WithContext(ctx).Raw(`
			SELECT is_active AND (expires_at IS NULL OR expires_at > now())
			FROM zone_surge_state WHERE zone_id = ?`, currentZoneID).Scan(&surging).Error; err != nil {
			return nil, err
		}
		if surging {
			return &ZoneCheckResult{Allowed: true, Reason: "surge_assist", ZoneID: currentZoneID}, nil
		}
	}

	nearest := struct {
		ZoneID     *uuid.UUID
		DistanceKm *float64
	}{}
	_ = s.db.WithContext(ctx).Raw(`
		SELECT z.id AS zone_id, ST_Distance(z.boundary, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0 AS distance_km
		FROM driver_zones dz JOIN zones z ON z.id = dz.zone_id
		WHERE dz.driver_id = ?
		ORDER BY distance_km ASC LIMIT 1`, lng, lat, driverID).Scan(&nearest).Error
	if err := s.db.WithContext(ctx).Exec(`
		INSERT INTO driver_zone_violations (driver_id, lat, lng, nearest_zone_id, distance_km_outside, detected_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		driverID, lat, lng, nearest.ZoneID, nearest.DistanceKm, time.Now().UTC()).Error; err != nil {
		log.Printf("CheckDriverZone: failed to log violation for driver %s: %v", driverID, err)
	}

	s.notifyZoneViolation(ctx, driverID, lat, lng, nearest.ZoneID, nearest.DistanceKm)

	return &ZoneCheckResult{Allowed: false, Reason: "violation", ZoneID: nearest.ZoneID}, nil
}

// SweepDriverZoneViolations runs CheckDriverZone for every currently-online driver with a
// known location. Meant to be called from a periodic worker ticker (every few minutes).
func (s *logisticsService) SweepDriverZoneViolations(ctx context.Context) (int, error) {
	var drivers []struct {
		ID  uuid.UUID
		Lat float64
		Lng float64
	}
	if err := s.db.WithContext(ctx).Raw(`
		SELECT id, ST_Y(current_location::geometry) AS lat, ST_X(current_location::geometry) AS lng
		FROM drivers
		WHERE status = ? AND current_location IS NOT NULL AND deleted_at IS NULL`, models.DriverStatusOnline).Scan(&drivers).Error; err != nil {
		return 0, err
	}
	violations := 0
	for _, d := range drivers {
		res, err := s.CheckDriverZone(ctx, d.ID, d.Lat, d.Lng)
		if err != nil {
			log.Printf("SweepDriverZoneViolations: check failed for driver %s: %v", d.ID, err)
			continue
		}
		if !res.Allowed {
			violations++
		}
	}
	return violations, nil
}

func (s *logisticsService) notifyZoneViolation(ctx context.Context, driverID uuid.UUID, lat, lng float64, nearestZoneID *uuid.UUID, distKm *float64) {
	var driverUserID uuid.UUID
	if s.db != nil {
		s.db.WithContext(ctx).Raw(`SELECT user_id FROM drivers WHERE id = ?`, driverID).Scan(&driverUserID)
	}
	if driverUserID == uuid.Nil {
		return
	}

	distText := "unknown"
	if distKm != nil {
		distText = fmt.Sprintf("%.1f km", *distKm)
	}

	title := "Zone Violation Alert"
	body := fmt.Sprintf("আপনি আপনার নির্ধারিত জোনের বাইরে আছেন (%s দূরে)। অনুগ্রহ করে ফিরে আসুন। | You are outside your assigned zone (%s away). Please return.",
		distText, distText)

	dataMap := map[string]interface{}{
		"entity_type": "zone_violation",
		"driver_id":   driverID.String(),
		"lat":         lat,
		"lng":         lng,
		"click_url":   "/rider/zone-map",
	}
	if nearestZoneID != nil {
		dataMap["nearest_zone_id"] = nearestZoneID.String()
	}
	dataJSON, _ := json.Marshal(dataMap)

	if s.db != nil {
		_ = s.db.Exec(`
			INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, sent_at, created_at)
			VALUES (gen_random_uuid(), ?, 'zone_violation', ?, ?, ?::jsonb, 'push', false, now(), now())
		`, driverUserID, title, body, string(dataJSON))
	}

	if s.rdb != nil {
		notification.PublishRealtime(ctx, s.rdb, driverUserID, notification.NotifWSMessage{
			Type:      "notification",
			NotifType: "zone_violation",
			Title:     title,
			Body:      body,
			Data:      json.RawMessage(dataJSON),
			Timestamp: time.Now().UTC().Unix(),
		})
	}
}
