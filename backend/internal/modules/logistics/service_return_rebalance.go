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

// Return-point rebalance thresholds.
const (
	// rebalanceOrderRadius is the ST_DWithin radius (metres) used to attribute
	// recent orders to the nearest return point.
	rebalanceOrderRadius = 2000

	// rebalanceOrderWindow is how far back we look for recent orders.
	rebalanceOrderWindow = 10 * time.Minute

	// rebalanceDemandRatioThreshold triggers a rebalance when the ratio between
	// the most-demanded and least-demanded return points in a zone exceeds this.
	rebalanceDemandRatioThreshold = 2.0

	// rebalanceRedisDebounce prevents the same return point pair from being
	// rebalanced more than once in this window.
	rebalanceRedisDebounce = 10 * time.Minute
)

// returnPointDemand holds per-return-point demand and supply counts within a zone.
type returnPointDemand struct {
	ReturnPointID string
	PointName     string
	PointNameBn   string
	Lat           float64
	Lng           float64
	OrderCount    int
	IdleDrivers   int
}

// RunReturnPointRebalance detects demand imbalance across return points within
// each zone and moves idle drivers from oversupplied points to underserved ones.
// Meant to be called from a periodic worker ticker (every ~5 minutes).
func (s *logisticsService) RunReturnPointRebalance(ctx context.Context) error {
	// 1. Get all active zones that have at least one active return point.
	type zoneRow struct {
		ZoneID   string
		ZoneName string
	}
	var zones []zoneRow
	if err := s.db.WithContext(ctx).Raw(`
		SELECT DISTINCT z.id::text AS zone_id, z.name AS zone_name
		FROM zones z
		JOIN return_points rp ON rp.zone_id = z.id AND rp.is_active = true
		WHERE z.is_active
	`).Scan(&zones).Error; err != nil {
		return fmt.Errorf("return rebalance: failed to list zones with return points: %w", err)
	}

	for _, zone := range zones {
		if err := s.rebalanceZoneReturnPoints(ctx, zone.ZoneID, zone.ZoneName); err != nil {
			log.Printf("RunReturnPointRebalance: zone %s (%s) failed: %v", zone.ZoneID, zone.ZoneName, err)
		}
	}
	return nil
}

func (s *logisticsService) rebalanceZoneReturnPoints(ctx context.Context, zoneID, zoneName string) error {
	// 2. For each return point in this zone, count recent orders within radius.
	var points []returnPointDemand
	if err := s.db.WithContext(ctx).Raw(`
		SELECT
			rp.id::text AS return_point_id,
			rp.name     AS point_name,
			COALESCE(rp.name_bn, rp.name) AS point_name_bn,
			rp.lat, rp.lng,
			COALESCE(oc.cnt, 0) AS order_count,
			COALESCE(dc.cnt, 0) AS idle_drivers
		FROM return_points rp
		LEFT JOIN (
			SELECT rp2.id AS rp_id, COUNT(o.id) AS cnt
			FROM return_points rp2
			LEFT JOIN orders o
				ON ST_DWithin(rp2.location, o.delivery_location, ?)
				AND o.created_at > NOW() - INTERVAL '10 minutes'
				AND o.status IN ('pending','confirmed','preparing')
			WHERE rp2.zone_id = ? AND rp2.is_active = true
			GROUP BY rp2.id
		) oc ON oc.rp_id = rp.id
		LEFT JOIN (
			SELECT dra.return_point_id, COUNT(*) AS cnt
			FROM driver_return_assignments dra
			JOIN drivers d ON dra.driver_id = d.id
			WHERE dra.status = 'arrived'
				AND d.status = 'online'
				AND d.deleted_at IS NULL
				AND d.current_active_orders = 0
				AND dra.return_point_id IN (
					SELECT id FROM return_points WHERE zone_id = ? AND is_active = true
				)
			GROUP BY dra.return_point_id
		) dc ON dc.return_point_id = rp.id
		WHERE rp.zone_id = ? AND rp.is_active = true
	`, rebalanceOrderRadius, zoneID, zoneID, zoneID).Scan(&points).Error; err != nil {
		return fmt.Errorf("failed to query return point demand: %w", err)
	}

	if len(points) < 2 {
		return nil // need at least 2 points to rebalance
	}

	// 3. Calculate demand ratio per point: orders / (idle_drivers + 1)
	var maxRatio, minRatio float64
	var underserved, oversupplied *returnPointDemand
	for i := range points {
		p := &points[i]
		ratio := float64(p.OrderCount) / float64(p.IdleDrivers+1)
		if underserved == nil || ratio > maxRatio {
			maxRatio = ratio
			underserved = p
		}
		if oversupplied == nil || ratio < minRatio {
			minRatio = ratio
			oversupplied = p
		}
	}

	// 4. Check if rebalance is needed
	if underserved == nil || oversupplied == nil {
		return nil
	}
	if underserved.ReturnPointID == oversupplied.ReturnPointID {
		return nil
	}
	if minRatio == 0 {
		minRatio = 0.01 // avoid division by zero
	}
	if maxRatio/minRatio < rebalanceDemandRatioThreshold {
		return nil
	}

	// Debounce via Redis
	debounceKey := fmt.Sprintf("rebalance:rp:%s->%s", oversupplied.ReturnPointID, underserved.ReturnPointID)
	if s.rdb != nil {
		ok, err := s.rdb.SetNX(ctx, debounceKey, 1, rebalanceRedisDebounce).Result()
		if err == nil && !ok {
			return nil // already rebalanced recently
		}
	}

	// 5. Pick idle drivers from oversupplied point (up to half of idle excess)
	excessDrivers := oversupplied.IdleDrivers - underserved.IdleDrivers
	if excessDrivers <= 0 {
		return nil
	}
	moveCount := excessDrivers / 2
	if moveCount < 1 {
		moveCount = 1
	}

	type driverRow struct {
		DriverID     string
		AssignmentID string
	}
	var driversToMove []driverRow
	if err := s.db.WithContext(ctx).Raw(`
		SELECT dra.driver_id::text AS driver_id, dra.id::text AS assignment_id
		FROM driver_return_assignments dra
		JOIN drivers d ON dra.driver_id = d.id
		WHERE dra.return_point_id = ?
			AND dra.status = 'arrived'
			AND d.status = 'online'
			AND d.deleted_at IS NULL
			AND d.current_active_orders = 0
		ORDER BY dra.arrived_at ASC
		LIMIT ?
	`, oversupplied.ReturnPointID, moveCount).Scan(&driversToMove).Error; err != nil {
		return fmt.Errorf("failed to select drivers for rebalance: %w", err)
	}

	if len(driversToMove) == 0 {
		return nil
	}

	// 6. Update assignments and notify each driver
	for _, dr := range driversToMove {
		// Close old assignment
		if err := s.db.WithContext(ctx).Exec(`
			UPDATE driver_return_assignments
			SET status = 'departed', departed_at = NOW()
			WHERE id = ?
		`, dr.AssignmentID).Error; err != nil {
			log.Printf("RunReturnPointRebalance: failed to close old assignment %s: %v", dr.AssignmentID, err)
			continue
		}

		// Create new assignment to underserved point
		if err := s.db.WithContext(ctx).Exec(`
			INSERT INTO driver_return_assignments (id, driver_id, return_point_id, status, assigned_at)
			VALUES (gen_random_uuid(), ?, ?, 'assigned', NOW())
		`, dr.DriverID, underserved.ReturnPointID).Error; err != nil {
			log.Printf("RunReturnPointRebalance: failed to create new assignment for driver %s: %v", dr.DriverID, err)
			continue
		}

		// Send notification
		s.notifyDriverOfRebalance(ctx, dr.DriverID, underserved)
	}

	log.Printf("RunReturnPointRebalance: zone %s — moved %d driver(s) from %s to %s (demand ratio %.1f/%.1f)",
		zoneName, len(driversToMove), oversupplied.PointName, underserved.PointName, maxRatio, minRatio)
	return nil
}

func (s *logisticsService) notifyDriverOfRebalance(ctx context.Context, driverIDStr string, target *returnPointDemand) {
	driverID, err := uuid.Parse(driverIDStr)
	if err != nil {
		return
	}

	// Get driver's user_id
	var driverUserID uuid.UUID
	if s.db != nil {
		s.db.WithContext(ctx).Raw(`SELECT user_id FROM drivers WHERE id = ?`, driverID).Scan(&driverUserID)
	}
	if driverUserID == uuid.Nil {
		return
	}

	pointName := target.PointNameBn
	if pointName == "" {
		pointName = target.PointName
	}

	title := "Return Point Changed"
	body := fmt.Sprintf("Head to busy point %s — higher order demand", pointName)

	dataMap := map[string]interface{}{
		"entity_type": "return_point_rebalance",
		"entity_id":   target.ReturnPointID,
		"action":      "navigate",
		"lat":         target.Lat,
		"lng":         target.Lng,
		"point_name":  pointName,
		"click_url":   "/rider/working-zone",
	}
	dataJSON, _ := json.Marshal(dataMap)

	// Save in-app notification
	if s.db != nil {
		_ = s.db.Exec(`
			INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, sent_at, created_at)
			VALUES (gen_random_uuid(), ?, 'return_point_rebalance', ?, ?, ?::jsonb, 'push', false, now(), now())
		`, driverUserID, title, body, string(dataJSON))
	}

	// Real-time WebSocket notification
	if s.rdb != nil {
		notification.PublishRealtime(ctx, s.rdb, driverUserID, notification.NotifWSMessage{
			Type:      "notification",
			NotifType: "return_point_rebalance",
			Title:     title,
			Body:      body,
			Data:      json.RawMessage(dataJSON),
			Timestamp: time.Now().UTC().Unix(),
		})
	}

	// Push notification (FCM)
	if s.pusher != nil {
		pctx, pcancel := context.WithTimeout(ctx, 10*time.Second)
		defer pcancel()
		var tokens []string
		if s.db != nil {
			_ = s.db.WithContext(pctx).Model(&models.PushToken{}).
				Where("user_id = ? AND is_active = true", driverUserID).Pluck("token", &tokens).Error
		}
		if len(tokens) > 0 {
			pushData := map[string]string{
				"type":       "return_point_rebalance",
				"action":     "navigate",
				"lat":        fmt.Sprintf("%f", target.Lat),
				"lng":        fmt.Sprintf("%f", target.Lng),
				"point_name": pointName,
				"click_url":  "/rider/working-zone",
			}
			_ = s.pusher.SendMulti(pctx, tokens, title, body, pushData)
		}
	}
}
