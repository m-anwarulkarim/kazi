package logistics

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/notification"
)

// ── Admin-configurable settings (from system_settings) ──────────────

func (s *logisticsService) rideOfferTimeoutSec() int {
	return int(s.ridePenaltySetting("offer_timeout_seconds", 60))
}

func (s *logisticsService) rideMaxOfferAttempts() int {
	return int(s.ridePenaltySetting("max_offer_attempts", 5))
}

// IsAutoAssignEnabled checks the global + per-type toggle from system_settings.
// type_ should be "rides" or "food".
func (s *logisticsService) IsAutoAssignEnabled(type_ string) bool {
	if s.db == nil {
		return false
	}
	// Global toggle
	var globalVal string
	s.db.Raw("SELECT value FROM system_settings WHERE key = ?", "auto-assign.enabled").Scan(&globalVal)
	if globalVal == "" || globalVal == "false" {
		return false
	}
	// Per-type toggle
	typeKey := "auto-assign." + type_ + "_enabled"
	var typeVal string
	s.db.Raw("SELECT value FROM system_settings WHERE key = ?", typeKey).Scan(&typeVal)
	if typeVal == "false" {
		return false
	}
	// default true if global is on and type key missing or "true"
	return true
}

func (s *logisticsService) ridePenaltySetting(key string, fallback int64) int64 {
	if s.db == nil {
		return fallback
	}
	var raw string
	fullKey := "ride-penalty." + key
	if err := s.db.Raw("SELECT value FROM system_settings WHERE key = ?", fullKey).Scan(&raw).Error; err != nil || raw == "" {
		return fallback
	}
	var v float64
	if err := json.Unmarshal([]byte(raw), &v); err != nil || v <= 0 {
		return fallback
	}
	return int64(v)
}

// ── Core auto-assign: called right after ride creation ──────────────

// AutoAssignRide finds the nearest available driver and offers the ride to them.
// The offer has a TTL (default 60s). If the driver doesn't accept, the offer
// expires and the worker cycles to the next driver.
func (s *logisticsService) AutoAssignRide(ctx context.Context, ride *models.RideTrip) {
	if ride == nil || s.db == nil {
		return
	}
	maxAttempts := s.rideMaxOfferAttempts()
	if ride.OfferAttempt >= maxAttempts {
		return
	}

	// Collect drivers to exclude (already offered/declined for this ride)
	var excludeIDs []string
	s.db.WithContext(ctx).Raw(
		"SELECT driver_id::text FROM ride_offer_logs WHERE ride_id = ? AND status IN ('declined','expired')",
		ride.ID,
	).Scan(&excludeIDs)

	// Also exclude rider themselves
	var riderDriverID string
	s.db.WithContext(ctx).Raw("SELECT id::text FROM drivers WHERE user_id = ? LIMIT 1", ride.RiderID).Scan(&riderDriverID)
	if riderDriverID != "" {
		excludeIDs = append(excludeIDs, riderDriverID)
	}

	driver, distKm := s.findNearestAvailableDriver(ctx, ride, excludeIDs)
	if driver == nil {
		// No driver found — notify nearby drivers as fallback (existing behavior)
		s.notifyNearbyDriversForRide(ctx, ride, nil)
		return
	}

	timeoutSec := s.rideOfferTimeoutSec()
	expiresAt := time.Now().UTC().Add(time.Duration(timeoutSec) * time.Second)
	attempt := ride.OfferAttempt + 1

	// Update ride with current offer
	s.db.WithContext(ctx).Exec(`
		UPDATE ride_trips
		SET offered_driver_id = ?, offer_expires_at = ?, offer_attempt = ?, updated_at = NOW()
		WHERE id = ?`,
		driver.ID, expiresAt, attempt, ride.ID,
	)

	// Log the offer
	s.db.WithContext(ctx).Exec(`
		INSERT INTO ride_offer_logs (ride_id, driver_id, status, distance_km, attempt, offered_at, expires_at)
		VALUES (?, ?, 'pending', ?, ?, NOW(), ?)`,
		ride.ID, driver.ID, distKm, attempt, expiresAt,
	)

	// Send high-priority ring notification to this driver
	s.sendRideRingNotification(ctx, ride, driver.UserID, distKm, timeoutSec)

	// Also send regular notification to other nearby drivers (they can see it but can't accept until offer expires)
	s.notifyNearbyDriversForRide(ctx, ride, &driver.ID)
}

// ── Find nearest driver ─────────────────────────────────────────────

type nearestDriver struct {
	ID          uuid.UUID `gorm:"column:id"`
	UserID      uuid.UUID `gorm:"column:user_id"`
	VehicleType string    `gorm:"column:vehicle_type"`
	DistanceKm  float64   `gorm:"column:distance_km"`
}

func (s *logisticsService) findNearestAvailableDriver(ctx context.Context, ride *models.RideTrip, excludeIDs []string) (*nearestDriver, float64) {
	excludeStr := strings.Join(excludeIDs, ",")
	if excludeStr == "" {
		excludeStr = uuid.Nil.String() // dummy so SQL doesn't break
	}

	// Match vehicle type
	vehicleFilter := ""
	switch ride.VehicleType {
	case models.RideVehicleCar, "premium":
		vehicleFilter = "AND LOWER(COALESCE(d.vehicle_type,'')) IN ('car','ev_car','premium')"
	case models.RideVehicleShuttle:
		vehicleFilter = "AND LOWER(COALESCE(d.vehicle_type,'')) IN ('shuttle','van','minibus')"
	default:
		vehicleFilter = "AND LOWER(COALESCE(d.vehicle_type,'')) IN ('bicycle','motorcycle','ev_bike','bike','')"
	}

	var d nearestDriver
	err := s.db.WithContext(ctx).Raw(fmt.Sprintf(`
		SELECT d.id, d.user_id, COALESCE(d.vehicle_type,'') AS vehicle_type,
			CASE WHEN d.current_location IS NOT NULL THEN
				ST_Distance(d.current_location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0
			ELSE 999 END AS distance_km
		FROM drivers d
		WHERE d.deleted_at IS NULL AND d.is_verified = true AND d.status = 'online'
			AND d.current_location IS NOT NULL
			AND d.id::text <> ALL(string_to_array(?, ','))
			%s
			AND (
				SELECT COUNT(*) FROM ride_trips rt
				WHERE rt.driver_id = d.id AND rt.status NOT IN ('completed','cancelled')
			) = 0
		ORDER BY distance_km ASC
		LIMIT 1
		FOR UPDATE OF d SKIP LOCKED
	`, vehicleFilter),
		ride.PickupLocation.Lng, ride.PickupLocation.Lat, excludeStr,
	).Scan(&d).Error

	if err != nil || d.ID == uuid.Nil {
		return nil, 0
	}
	return &d, math.Round(d.DistanceKm*10) / 10
}

// ── Ring notification (1 minute persistent ring) ────────────────────

func (s *logisticsService) sendRideRingNotification(ctx context.Context, ride *models.RideTrip, driverUserID uuid.UUID, distKm float64, timeoutSec int) {
	pickup := "Pickup পয়েন্ট"
	if ride.PickupAddress != nil && *ride.PickupAddress != "" {
		pickup = *ride.PickupAddress
	}
	dropoff := "Destination"
	if ride.DropoffAddress != nil && *ride.DropoffAddress != "" {
		dropoff = *ride.DropoffAddress
	}
	fareBDT := ride.TotalFare / 100

	title := "নতুন রাইড! এখনই Accept করুন"
	body := fmt.Sprintf("%s → %s · ৳%d · %.1f কিমি দূরে", pickup, dropoff, fareBDT, distKm)

	dataMap := map[string]interface{}{
		"type":            "ride_ring",
		"entity_type":     "ride",
		"ride_id":         ride.ID.String(),
		"vehicle_type":    ride.VehicleType,
		"total_fare":      ride.TotalFare,
		"distance_km":     distKm,
		"timeout_sec":     timeoutSec,
		"pickup_address":  pickup,
		"dropoff_address": dropoff,
		"pickup_lat":      ride.PickupLocation.Lat,
		"pickup_lng":      ride.PickupLocation.Lng,
		"click_url":       "/rider/rides",
	}
	dataJSON, _ := json.Marshal(dataMap)

	// Save to notifications table
	_ = s.db.WithContext(ctx).Exec(`
		INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, sent_at, created_at)
		VALUES (gen_random_uuid(), ?, 'ride_ring', ?, ?, ?::jsonb, 'push', false, now(), now())
	`, driverUserID, title, body, string(dataJSON))

	// Clear notification cache
	if s.rdb != nil {
		_ = s.rdb.Del(ctx, fmt.Sprintf("notif:unread:%s", driverUserID.String()))
		// Publish via WebSocket for real-time
		notification.PublishRealtime(ctx, s.rdb, driverUserID, notification.NotifWSMessage{
			Type:      "ride_ring",
			NotifType: "ride_ring",
			Title:     title,
			Body:      body,
			Data:      json.RawMessage(dataJSON),
			Timestamp: time.Now().UTC().Unix(),
		})
	}

	// Send FCM push with high priority + ring channel
	if s.pusher != nil {
		pctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		var tokens []string
		if err := s.db.WithContext(pctx).Model(&models.PushToken{}).
			Where("user_id = ? AND is_active = true", driverUserID).
			Pluck("token", &tokens).Error; err == nil && len(tokens) > 0 {
			pushData := map[string]string{
				"type":            "ride_ring",
				"ride_id":         ride.ID.String(),
				"vehicle_type":    ride.VehicleType,
				"total_fare":      fmt.Sprintf("%d", ride.TotalFare),
				"distance_km":     fmt.Sprintf("%.1f", distKm),
				"timeout_sec":     fmt.Sprintf("%d", timeoutSec),
				"pickup_address":  pickup,
				"dropoff_address": dropoff,
				"click_url":       "/rider/rides",
				"channel_id":      "kazi_ride_ring",
				"sound":           "ride_ring.mp3",
				"priority":        "HIGH",
			}
			_ = s.pusher.SendMulti(pctx, tokens, title, body, pushData)
		}
	}

	log.Printf("[RideAutoAssign] Ring sent to driver %s for ride %s (%.1f km, attempt %d)", driverUserID, ride.ID, distKm, ride.OfferAttempt)
}

// ── Offer expiry handler (called by worker every 15s) ───────────────

func (s *logisticsService) ProcessExpiredRideOffers(ctx context.Context) {
	if s.db == nil {
		return
	}

	type expiredOffer struct {
		RideID   uuid.UUID `gorm:"column:id"`
		DriverID uuid.UUID `gorm:"column:offered_driver_id"`
		Attempt  int       `gorm:"column:offer_attempt"`
	}

	var expired []expiredOffer
	s.db.WithContext(ctx).Raw(`
		SELECT id, offered_driver_id, offer_attempt
		FROM ride_trips
		WHERE status = 'requested'
		  AND offered_driver_id IS NOT NULL
		  AND offer_expires_at IS NOT NULL
		  AND offer_expires_at < NOW()
		LIMIT 20
	`).Scan(&expired)

	for _, e := range expired {
		s.handleExpiredOffer(ctx, e.RideID, e.DriverID, e.Attempt)
	}
}

func (s *logisticsService) handleExpiredOffer(ctx context.Context, rideID, driverID uuid.UUID, attempt int) {
	// Mark offer as expired in log
	s.db.WithContext(ctx).Exec(`
		UPDATE ride_offer_logs SET status = 'expired', responded_at = NOW()
		WHERE ride_id = ? AND driver_id = ? AND status = 'pending'
	`, rideID, driverID)

	// Clear offer from ride
	s.db.WithContext(ctx).Exec(`
		UPDATE ride_trips SET offered_driver_id = NULL, offer_expires_at = NULL, updated_at = NOW()
		WHERE id = ?
	`, rideID)

	// Record penalty (warning or fine)
	s.recordTimeoutPenalty(ctx, driverID, rideID)

	// Notify driver that offer expired
	var driverUserID uuid.UUID
	s.db.WithContext(ctx).Raw("SELECT user_id FROM drivers WHERE id = ?", driverID).Scan(&driverUserID)
	if driverUserID != uuid.Nil {
		_ = s.db.WithContext(ctx).Exec(`
			INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, sent_at, created_at)
			VALUES (gen_random_uuid(), ?, 'ride_offer_expired',
				'রাইড অফার মিস হয়েছে',
				'সময়মত Accept না করায় রাইডটি অন্য রাইডারকে দেওয়া হচ্ছে।',
				'{"entity_type":"ride","ride_id":"`+rideID.String()+`"}'::jsonb,
				'push', false, now(), now())
		`, driverUserID)
	}

	// Try next driver
	maxAttempts := s.rideMaxOfferAttempts()
	if attempt < maxAttempts {
		var ride models.RideTrip
		if err := s.db.WithContext(ctx).Where("id = ? AND status = 'requested'", rideID).First(&ride).Error; err == nil {
			ride.OfferAttempt = attempt
			s.AutoAssignRide(ctx, &ride)
		}
	} else {
		// All attempts exhausted — mark as no driver found
		log.Printf("[RideAutoAssign] All %d attempts exhausted for ride %s", maxAttempts, rideID)
	}
}

// ── Accept offer ────────────────────────────────────────────────────

func (s *logisticsService) AcceptRideOffer(ctx context.Context, driverID, rideID uuid.UUID) (*models.RideTrip, error) {
	// Verify this driver has the pending offer
	var offerCount int64
	s.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FROM ride_offer_logs
		WHERE ride_id = ? AND driver_id = ? AND status = 'pending'
	`, rideID, driverID).Scan(&offerCount)

	if offerCount == 0 {
		// Allow any nearby online driver to accept (original behavior) even without offer
		return s.AcceptRide(ctx, driverID, rideID)
	}

	// Mark offer as accepted
	s.db.WithContext(ctx).Exec(`
		UPDATE ride_offer_logs SET status = 'accepted', responded_at = NOW()
		WHERE ride_id = ? AND driver_id = ? AND status = 'pending'
	`, rideID, driverID)

	// Clear the offer fields
	s.db.WithContext(ctx).Exec(`
		UPDATE ride_trips SET offered_driver_id = NULL, offer_expires_at = NULL, updated_at = NOW()
		WHERE id = ?
	`, rideID)

	// Use existing AcceptRide logic
	return s.AcceptRide(ctx, driverID, rideID)
}

// ── Decline offer (driver explicitly declines) ──────────────────────

func (s *logisticsService) DeclineRideOffer(ctx context.Context, driverID, rideID uuid.UUID, reason string) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return fmt.Errorf("কারণ উল্লেখ করা আবশ্যক | Decline reason is required")
	}

	// Mark offer as declined
	res := s.db.WithContext(ctx).Exec(`
		UPDATE ride_offer_logs SET status = 'declined', decline_reason = ?, responded_at = NOW()
		WHERE ride_id = ? AND driver_id = ? AND status = 'pending'
	`, reason, rideID, driverID)
	if res.RowsAffected == 0 {
		return fmt.Errorf("কোনো pending অফার পাওয়া যায়নি | No pending offer found")
	}

	// Clear offer from ride
	s.db.WithContext(ctx).Exec(`
		UPDATE ride_trips SET offered_driver_id = NULL, offer_expires_at = NULL, updated_at = NOW()
		WHERE id = ?
	`, rideID)

	// Record penalty
	s.recordDeclinePenalty(ctx, driverID, rideID, reason)

	// Offer to next driver
	var ride models.RideTrip
	if err := s.db.WithContext(ctx).Where("id = ? AND status = 'requested'", rideID).First(&ride).Error; err == nil {
		s.AutoAssignRide(ctx, &ride)
	}

	return nil
}
