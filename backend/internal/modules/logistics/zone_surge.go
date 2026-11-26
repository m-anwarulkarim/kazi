package logistics

import (
	"context"
	"fmt"
	"log"
	"time"
)

// Surge-detection thresholds. Kept as named constants so an operator can find and tune them
// without reading the SQL. A zone is "surging" when it has at least surgeMinUnassigned
// unassigned bookings AND that count is more than surgeUnassignedToOnlineRatio times the
// number of online drivers currently inside the zone.
const (
	surgeMinUnassigned            = 5
	surgeUnassignedToOnlineRatio  = 2
	surgeAutoActivationDuration   = 30 * time.Minute
	surgeAdminNotifyDebounce      = 20 * time.Minute
	zoneSurgeAutomationSettingKey = "dispatch.zone_surge_automation_enabled"
)

type zoneSurgeRow struct {
	ZoneID            string
	ZoneName          string
	UnassignedCount   int
	OnlineDriverCount int
}

// RunSurgeDetection scans every active zone for an order/ride/parcel backlog that outstrips
// available online riders in that zone. If zone-surge automation is enabled (system_settings
// key dispatch.zone_surge_automation_enabled), an overloaded zone auto-activates surge-assist
// (bounded expiry, extended while it keeps surging). If automation is disabled, admins are
// notified instead so they can declare surge manually from the dispatch board.
// Meant to be called from a periodic worker ticker (every ~5 minutes).
func (s *logisticsService) RunSurgeDetection(ctx context.Context) error {
	var rows []zoneSurgeRow
	// "Unassigned" reuses the same definition as the admin dispatch overview's counters
	// (driver_id IS NULL, not yet in a terminal state) — see admin_dispatch_core_overview.go.
	// "Online drivers in zone" counts a driver as supply for a zone either because they're
	// explicitly assigned to it (driver_zones) or because their current GPS position falls
	// inside its boundary — whichever puts them in the zone counts, since both represent
	// riders who could realistically pick up a job there right now.
	err := s.db.WithContext(ctx).Raw(`
		SELECT z.id::text AS zone_id, z.name AS zone_name,
		       COALESCE(u.cnt, 0) AS unassigned_count,
		       COALESCE(o.cnt, 0) AS online_driver_count
		FROM zones z
		LEFT JOIN (
			SELECT z2.id AS zone_id, COUNT(*) AS cnt FROM zones z2
			JOIN (
				SELECT delivery_location AS loc FROM orders
				WHERE driver_id IS NULL AND COALESCE(order_type, 'delivery') IN ('delivery', 'scheduled')
				  AND status NOT IN ('pending', 'delivered', 'cancelled', 'refunded')
				UNION ALL
				SELECT pickup_location AS loc FROM ride_trips WHERE driver_id IS NULL AND status NOT IN ('completed', 'cancelled')
				UNION ALL
				SELECT ST_SetSRID(ST_MakePoint(pickup_lng, pickup_lat), 4326)::geography AS loc FROM parcel_orders
				WHERE driver_id IS NULL AND status NOT IN ('delivered', 'cancelled')
			) b ON b.loc IS NOT NULL AND ST_Contains(z2.boundary::geometry, b.loc::geometry)
			GROUP BY z2.id
		) u ON u.zone_id = z.id
		LEFT JOIN (
			SELECT z3.id AS zone_id, COUNT(DISTINCT d.id) AS cnt FROM zones z3
			JOIN drivers d ON d.status = 'online' AND d.deleted_at IS NULL AND (
				EXISTS (SELECT 1 FROM driver_zones dz WHERE dz.driver_id = d.id AND dz.zone_id = z3.id)
				OR (d.current_location IS NOT NULL AND ST_Contains(z3.boundary::geometry, d.current_location::geometry))
			)
			GROUP BY z3.id
		) o ON o.zone_id = z.id
		WHERE z.is_active`).Scan(&rows).Error
	if err != nil {
		return fmt.Errorf("zone surge scan failed: %w", err)
	}

	automationOn := s.zoneSurgeAutomationEnabled(ctx)
	for _, row := range rows {
		surging := row.UnassignedCount >= surgeMinUnassigned &&
			row.UnassignedCount > surgeUnassignedToOnlineRatio*row.OnlineDriverCount
		if !surging {
			continue
		}
		if automationOn {
			s.autoActivateZoneSurge(ctx, row)
		} else {
			s.notifyAdminsOfSurge(ctx, row)
		}
	}
	return nil
}

func (s *logisticsService) zoneSurgeAutomationEnabled(ctx context.Context) bool {
	var value string
	if err := s.db.WithContext(ctx).Raw(
		`SELECT value FROM system_settings WHERE key = ?`, zoneSurgeAutomationSettingKey,
	).Scan(&value).Error; err != nil {
		log.Printf("RunSurgeDetection: failed to read automation setting: %v", err)
		return false
	}
	return value == "true"
}

func (s *logisticsService) autoActivateZoneSurge(ctx context.Context, row zoneSurgeRow) {
	reason := fmt.Sprintf("auto-detected: %d unassigned vs %d online drivers", row.UnassignedCount, row.OnlineDriverCount)
	now := time.Now().UTC()
	err := s.db.WithContext(ctx).Exec(`
		INSERT INTO zone_surge_state (zone_id, is_active, activated_by, reason, activated_at, expires_at, updated_at)
		VALUES (?, true, 'system', ?, ?, ?, ?)
		ON CONFLICT (zone_id) DO UPDATE SET
			is_active = true,
			activated_by = 'system',
			reason = EXCLUDED.reason,
			expires_at = GREATEST(COALESCE(zone_surge_state.expires_at, EXCLUDED.expires_at), EXCLUDED.expires_at),
			updated_at = EXCLUDED.updated_at
		WHERE zone_surge_state.activated_by = 'system' OR zone_surge_state.activated_by IS NULL`,
		row.ZoneID, reason, now, now.Add(surgeAutoActivationDuration), now).Error
	if err != nil {
		log.Printf("RunSurgeDetection: failed to auto-activate surge for zone %s: %v", row.ZoneID, err)
		return
	}
	log.Printf("RunSurgeDetection: auto-activated surge-assist for zone %s (%s)", row.ZoneName, reason)
}

func (s *logisticsService) notifyAdminsOfSurge(ctx context.Context, row zoneSurgeRow) {
	if s.notifier == nil {
		return
	}
	debounceKey := "dispatch:zone_surge_notify:" + row.ZoneID
	if s.rdb != nil {
		ok, err := s.rdb.SetNX(ctx, debounceKey, 1, surgeAdminNotifyDebounce).Result()
		if err == nil && !ok {
			return // already notified recently, still surging
		}
	}
	admins := s.notifier.AdminRecipients(ctx)
	if len(admins) == 0 {
		return
	}
	title := fmt.Sprintf("Zone %s is surging", row.ZoneName)
	body := fmt.Sprintf(
		"%s has %d unassigned orders/rides/parcels but only %d online riders. Consider declaring surge-assist manually from the dispatch board.",
		row.ZoneName, row.UnassignedCount, row.OnlineDriverCount,
	)
	s.notifier.NotifyMany(ctx, admins, "ADMIN_ZONE_SURGE_ALERT", title, body,
		map[string]interface{}{
			"zone_id":          row.ZoneID,
			"zone_name":        row.ZoneName,
			"unassigned_count": row.UnassignedCount,
			"online_drivers":   row.OnlineDriverCount,
		})
}
