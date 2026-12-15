package logistics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"github.com/kazi/delivery-platform/internal/modules/order"
	"github.com/kazi/delivery-platform/internal/money"
)

// ── Dispatch Offer (Accept / Decline / Timeout) ─────────────────────
//
// Instead of silently assigning a driver, the engine creates a
// time-limited *offer*. The driver's app shows a notification
// with a countdown; they tap Accept or Decline. If neither
// happens before the TTL expires, the offer lapses and the
// next-ranked candidate gets one.
//
// Flow:
//   order confirmed → CalculateDispatchRingTime → at ring time:
//   CreateDispatchOffer (candidate 1) → driver accepts → AcceptDeliveryJob
//                                     → driver declines / TTL expires →
//   CreateDispatchOffer (candidate 2) → … up to maxCandidates
//                                     → all exhausted → stays in available pool

const (
	DispatchOfferTTLSeconds     = 30 // driver has 30s to accept
	DispatchMaxCandidates       = 5  // try up to 5 drivers before giving up
	DispatchOfferStatusPending  = "pending"
	DispatchOfferStatusAccepted = "accepted"
	DispatchOfferStatusDeclined = "declined"
	DispatchOfferStatusExpired  = "expired"
)

// DispatchOffer represents a time-limited assignment proposal to one driver.
type DispatchOffer struct {
	ID                uuid.UUID  `json:"id"`
	OrderID           uuid.UUID  `json:"order_id"`
	DriverID          uuid.UUID  `json:"driver_id"`
	Status            string     `json:"status"` // pending, accepted, declined, expired
	Score             float64    `json:"score"`
	DistanceKm        float64    `json:"distance_km"`
	OfferedAt         time.Time  `json:"offered_at"`
	ExpiresAt         time.Time  `json:"expires_at"`
	RespondedAt       *time.Time `json:"responded_at,omitempty"`
	Attempt           int        `json:"attempt"` // 1-based: which candidate round
	OrderNumber       string     `json:"order_number,omitempty"`
	MerchantName      string     `json:"merchant_name,omitempty"`
	MerchantAddress   string     `json:"merchant_address,omitempty"`
	MerchantLandmark  string     `json:"merchant_landmark,omitempty"`
	DeliveryAddress   string     `json:"delivery_address,omitempty"`
	DeliveryLandmark  string     `json:"delivery_landmark,omitempty"`
	TotalAmount       int64      `json:"total_amount,omitempty"`
	DeliveryFee       int64      `json:"delivery_fee,omitempty"`
	PaymentMethod     string     `json:"payment_method,omitempty"`
	EstimatedPrepTime int        `json:"estimated_prep_time,omitempty"`
	DeclineReason     string     `json:"decline_reason,omitempty"`
}

// ── Computed Ring Time ───────────────────────────────────────────────
//
// Ring time = when to START looking for a driver so the rider arrives
// roughly when food is ready. Formula:
//
//   ring_delay = prep_time − rider_travel_time − handover_buffer
//   ring_time  = order_confirmed_at + max(ring_delay, 0)
//
// If ring_delay ≤ 0 the food is faster than rider travel, so dispatch
// immediately.

const handoverBufferMinutes = 3 // buffer for parking + walking into restaurant

// DispatchTiming holds the computed ring time and its components.
type DispatchTiming struct {
	PrepMinutes       int       `json:"prep_minutes"`
	RiderETAMinutes   int       `json:"rider_eta_minutes"`
	HandoverBuffer    int       `json:"handover_buffer"`
	RingDelayMinutes  int       `json:"ring_delay_minutes"`  // how long to wait before dispatching
	DispatchAt        time.Time `json:"dispatch_at"`         // absolute time to trigger dispatch
	ShouldDispatchNow bool      `json:"should_dispatch_now"` // true if ring_delay ≤ 0
}

// CalculateDispatchRingTime computes when to start the driver-finding process.
// merchantLat/Lng is the restaurant location, used to estimate rider travel time.
func (s *logisticsService) CalculateDispatchRingTime(
	ctx context.Context,
	orderConfirmedAt time.Time,
	prepMinutes int,
	merchantLat, merchantLng float64,
) (*DispatchTiming, error) {

	if prepMinutes <= 0 {
		prepMinutes = 25 // default if merchant hasn't set prep time
	}

	// Estimate how long the nearest rider would take to reach the restaurant.
	// We use a heuristic: find distance to nearest online driver, then apply
	// traffic-adjusted ETA. If no driver is nearby, assume worst-case 15 min.
	riderETAMinutes := 15 // fallback

	if s.repo != nil {
		nearby, err := s.repo.FindAvailableDriversNear(ctx, merchantLat, merchantLng, 8.0, 1)
		if err == nil && len(nearby) > 0 {
			eta, etaErr := s.CalculateETA(ctx, nearby[0].Lat, nearby[0].Lng, merchantLat, merchantLng)
			if etaErr == nil && eta != nil && eta.EstimatedMinutes > 0 {
				riderETAMinutes = eta.EstimatedMinutes
			} else {
				// Rough estimate: distance / 20 km/h
				distKm := haversineDistance(nearby[0].Lat, nearby[0].Lng, merchantLat, merchantLng)
				riderETAMinutes = int(math.Ceil(distKm / 20.0 * 60))
				if riderETAMinutes < 4 {
					riderETAMinutes = 4
				}
			}
		}
	}

	ringDelay := prepMinutes - riderETAMinutes - handoverBufferMinutes
	if ringDelay < 0 {
		ringDelay = 0
	}

	dispatchAt := orderConfirmedAt.Add(time.Duration(ringDelay) * time.Minute)
	shouldNow := ringDelay == 0 || time.Now().UTC().After(dispatchAt)

	return &DispatchTiming{
		PrepMinutes:       prepMinutes,
		RiderETAMinutes:   riderETAMinutes,
		HandoverBuffer:    handoverBufferMinutes,
		RingDelayMinutes:  ringDelay,
		DispatchAt:        dispatchAt,
		ShouldDispatchNow: shouldNow,
	}, nil
}

// ── Enhanced Smart Dispatch ─────────────────────────────────────────

// SmartDispatchWithOffer uses the 4-tier Smart Dispatch Cascade Engine to select
// ranked candidates (Merchant Own -> KAZI System -> 3PL -> Admin Fallback) and
// creates a DispatchOffer for the top-ranked candidate.
func (s *logisticsService) SmartDispatchWithOffer(ctx context.Context, orderID uuid.UUID, merchantLat, merchantLng float64) (*DispatchOffer, error) {
	// 1. Check if there's already a pending offer for this order
	if s.rdb != nil {
		existingKey := fmt.Sprintf("dispatch:offer:order:%s", orderID.String())
		if val, err := s.rdb.Get(ctx, existingKey).Result(); err == nil && val != "" {
			return nil, fmt.Errorf("a dispatch offer is already pending for this order")
		}
	}

	// 2. Build order dispatch context & load cascade config
	orderCtx := DispatchOrderContext{
		OrderID:       orderID,
		PickupLat:     merchantLat,
		PickupLng:     merchantLng,
		CargoWeightKg: 1.0,
	}
	if s.db != nil {
		var oRow struct {
			MerchantID    uuid.UUID  `gorm:"column:merchant_id"`
			CountryID     *uuid.UUID `gorm:"column:country_id"`
			CargoWeightKg float64    `gorm:"column:cargo_weight_kg"`
			PickupZoneID  *uuid.UUID `gorm:"column:pickup_zone_id"`
			DropoffZoneID *uuid.UUID `gorm:"column:dropoff_zone_id"`
			DropoffLat    float64    `gorm:"column:dropoff_lat"`
			DropoffLng    float64    `gorm:"column:dropoff_lng"`
		}
		if err := s.db.WithContext(ctx).Raw(`
			SELECT
				o.merchant_id,
				o.country_id,
				COALESCE(o.cargo_weight_kg, 1.0)::float8 AS cargo_weight_kg,
				o.pickup_zone_id,
				o.dropoff_zone_id,
				COALESCE(ST_Y(o.delivery_location::geometry), o.delivery_lat, 0)::float8 AS dropoff_lat,
				COALESCE(ST_X(o.delivery_location::geometry), o.delivery_lng, 0)::float8 AS dropoff_lng
			FROM orders o
			WHERE o.id = ?
		`, orderID).Scan(&oRow).Error; err == nil && oRow.MerchantID != uuid.Nil {
			orderCtx.MerchantID = oRow.MerchantID
			orderCtx.CountryID = oRow.CountryID
			if oRow.CargoWeightKg > 0 {
				orderCtx.CargoWeightKg = oRow.CargoWeightKg
			}
			orderCtx.PickupZoneID = oRow.PickupZoneID
			orderCtx.DropoffZoneID = oRow.DropoffZoneID
			orderCtx.DropoffLat = oRow.DropoffLat
			orderCtx.DropoffLng = oRow.DropoffLng
		}
	}

	cfg := LoadSmartDispatchConfig(ctx, s.db)
	pool, err := s.loadSmartDispatchCandidatePool(ctx, orderCtx.CountryID, merchantLat, merchantLng)
	if err != nil {
		return nil, err
	}

	decision := EvaluateCascade(pool, orderCtx, cfg, time.Now().UTC())
	if decision.FallbackToAdmin || len(decision.Candidates) == 0 {
		if s.db != nil {
			_ = TriggerAdminFallback(ctx, s.db, orderID, decision.FallbackReason)
			if s.notifier != nil {
				var adminIDs []uuid.UUID
				_ = s.db.WithContext(ctx).Raw(`SELECT id FROM users WHERE role IN ('admin', 'super_admin') AND deleted_at IS NULL`).Scan(&adminIDs).Error
				for _, aid := range adminIDs {
					s.notifier.Notify(ctx, aid, "DISPATCH_ADMIN_FALLBACK",
						"Manual Dispatch Required",
						fmt.Sprintf("Order %s escalated to Dispatch Center: %s", orderID.String()[:8], decision.FallbackReason),
						map[string]interface{}{"order_id": orderID.String(), "cascade_tier": CascadeTierAdminFallback})
				}
			}
		}
		if s.producer != nil {
			_ = s.producer.Publish(ctx, "dispatch.admin_fallback", orderID.String(), map[string]interface{}{
				"order_id": orderID.String(),
				"tier":     CascadeTierAdminFallback,
				"reason":   decision.FallbackReason,
			})
		}
		return nil, fmt.Errorf("no eligible drivers found within range; escalated to admin dispatch center")
	}

	// Persist selected cascade tier (and pre-assignment if the winning candidate is busy within ETA window)
	if s.db != nil {
		now := time.Now().UTC()
		if decision.Selected != nil && decision.Selected.IsPreAssignment {
			_ = s.db.WithContext(ctx).Exec(`
				UPDATE orders
				SET dispatch_cascade_tier = ?, pre_assigned_driver_id = ?, pre_assigned_at = ?, updated_at = ?
				WHERE id = ? AND driver_id IS NULL
			`, decision.Tier, decision.Selected.Candidate.DriverID, now, now, orderID).Error
		} else {
			_ = s.db.WithContext(ctx).Exec(`
				UPDATE orders SET dispatch_cascade_tier = ?, updated_at = ? WHERE id = ?
			`, decision.Tier, now, orderID).Error
		}
	}

	maxC := DispatchMaxCandidates
	if len(decision.Candidates) < maxC {
		maxC = len(decision.Candidates)
	}
	candidates := make([]ScoredDispatchCandidate, 0, maxC)
	for _, sc := range decision.Candidates[:maxC] {
		candidates = append(candidates, ScoredDispatchCandidate{
			DriverID:        sc.Candidate.DriverID,
			DistanceKm:      sc.Candidate.DistanceKm,
			RatingAvg:       sc.Candidate.RatingAvg,
			TotalDeliveries: sc.Candidate.TotalDeliveries,
			ActiveOrders:    sc.Candidate.ActiveOrders,
			AcceptanceRate:  sc.Candidate.AcceptanceRate,
			VehicleType:     sc.Candidate.VehicleType,
			IsReturning:     sc.IsReturningHome,
			Score:           sc.Score,
		})
	}

	// 3. Create offer for top candidate
	offer, err := s.createDispatchOffer(ctx, orderID, candidates[0], 1)
	if err != nil {
		return nil, err
	}

	// 4. Store candidate list in Redis for reassignment on decline/timeout
	if s.rdb != nil {
		candidateBytes, _ := json.Marshal(candidates)
		s.rdb.Set(ctx,
			fmt.Sprintf("dispatch:candidates:%s", orderID.String()),
			string(candidateBytes),
			10*time.Minute,
		)
	}

	return offer, nil
}

// loadSmartDispatchCandidatePool fetches verified online/busy drivers for Smart Dispatch cascade evaluation.
func (s *logisticsService) loadSmartDispatchCandidatePool(ctx context.Context, countryID *uuid.UUID, lat, lng float64) ([]DispatchCandidate, error) {
	if s.db == nil {
		return nil, nil
	}
	var rows []struct {
		DriverID             uuid.UUID  `gorm:"column:driver_id"`
		UserID               uuid.UUID  `gorm:"column:user_id"`
		Status               string     `gorm:"column:status"`
		IsVerified           bool       `gorm:"column:is_verified"`
		FleetType            string     `gorm:"column:fleet_type"`
		MerchantID           *uuid.UUID `gorm:"column:merchant_id"`
		VehicleType          string     `gorm:"column:vehicle_type"`
		MaxWeightKg          float64    `gorm:"column:max_weight_kg"`
		ActiveOrders         int        `gorm:"column:active_orders"`
		MaxCapacity          int        `gorm:"column:max_capacity"`
		DistanceKm           float64    `gorm:"column:distance_km"`
		RatingAvg            float64    `gorm:"column:rating_avg"`
		TotalDeliveries      int        `gorm:"column:total_deliveries"`
		AcceptanceRate       float64    `gorm:"column:acceptance_rate"`
		HomeZoneID           *uuid.UUID `gorm:"column:home_zone_id"`
		CurrentZoneID        *uuid.UUID `gorm:"column:current_zone_id"`
		CurrentDropoffZoneID *uuid.UUID `gorm:"column:current_dropoff_zone_id"`
		ETAFreeAt            *time.Time `gorm:"column:eta_free_at"`
		HasPreAssignedOrder  bool       `gorm:"column:has_pre_assigned_order"`
	}

	var countryFilter interface{}
	if countryID != nil && *countryID != uuid.Nil {
		countryFilter = *countryID
	}

	err := s.db.WithContext(ctx).Raw(`
		SELECT
			d.id AS driver_id,
			d.user_id,
			d.status,
			COALESCE(d.is_verified, false) AS is_verified,
			COALESCE(d.fleet_type, 'kazi_system') AS fleet_type,
			d.merchant_id,
			COALESCE(d.vehicle_type, 'motorcycle') AS vehicle_type,
			COALESCE(d.max_weight_kg, 10.0)::float8 AS max_weight_kg,
			(
				(SELECT COUNT(*)::int FROM orders o2 WHERE o2.driver_id = d.id AND o2.status NOT IN ('delivered','cancelled','refunded')) +
				(SELECT COUNT(*)::int FROM ride_trips rt2 WHERE rt2.driver_id = d.id AND rt2.status NOT IN ('completed','cancelled')) +
				(SELECT COUNT(*)::int FROM parcel_orders p2 WHERE p2.driver_id = d.id AND p2.status NOT IN ('delivered','cancelled'))
			) AS active_orders,
			GREATEST(COALESCE(d.max_concurrent_orders, 3), 1) AS max_capacity,
			COALESCE(ST_Distance(d.current_location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography) / 1000.0, 5.0)::float8 AS distance_km,
			COALESCE(d.rating_avg, 4.0)::float8 AS rating_avg,
			COALESCE(d.total_deliveries, 0) AS total_deliveries,
			COALESCE(
				(SELECT COUNT(*) FILTER (WHERE de.type = 'delivery')::float
				 / NULLIF(COUNT(*) FILTER (WHERE de.type IN ('delivery','offer_declined','offer_expired'))::float, 0)
				 FROM driver_earnings de WHERE de.driver_id = d.id AND de.created_at > NOW() - INTERVAL '30 days'),
				0.8
			)::float8 AS acceptance_rate,
			COALESCE(d.home_zone_id, d.zone_id) AS home_zone_id,
			d.zone_id AS current_zone_id,
			d.current_dropoff_zone_id,
			d.eta_free_at,
			EXISTS (
				SELECT 1 FROM orders po
				WHERE po.pre_assigned_driver_id = d.id
				  AND po.driver_id IS NULL
				  AND po.status NOT IN ('delivered','cancelled','refunded')
			) AS has_pre_assigned_order
		FROM drivers d
		WHERE d.status IN ('online', 'busy')
		  AND d.is_verified = true
		  AND d.deleted_at IS NULL
		  AND d.current_location IS NOT NULL
		  AND ($3::uuid IS NULL OR d.country_id = $3)
		  AND (
		      EXISTS (
		          SELECT 1 FROM driver_zones dz
		          JOIN zones z ON z.id = dz.zone_id
		          WHERE dz.driver_id = d.id
		            AND ST_Contains(z.boundary::geometry, ST_SetSRID(ST_MakePoint($1, $2), 4326))
		      )
		      OR EXISTS (
		          SELECT 1 FROM zones z_pri
		          WHERE z_pri.id = d.zone_id
		            AND ST_Contains(z_pri.boundary::geometry, ST_SetSRID(ST_MakePoint($1, $2), 4326))
		      )
		      OR (d.zone_id IS NULL AND NOT EXISTS (SELECT 1 FROM driver_zones dz2 WHERE dz2.driver_id = d.id))
		  )
		LIMIT 100
	`, lng, lat, countryFilter).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("smart dispatch candidate pool query failed: %w", err)
	}

	out := make([]DispatchCandidate, 0, len(rows))
	for _, r := range rows {
		out = append(out, DispatchCandidate{
			DriverID:             r.DriverID,
			UserID:               r.UserID,
			Status:               r.Status,
			IsVerified:           r.IsVerified,
			FleetType:            r.FleetType,
			MerchantID:           r.MerchantID,
			VehicleType:          r.VehicleType,
			MaxWeightKg:          r.MaxWeightKg,
			ActiveOrders:         r.ActiveOrders,
			MaxCapacity:          r.MaxCapacity,
			DistanceKm:           r.DistanceKm,
			RatingAvg:            r.RatingAvg,
			TotalDeliveries:      r.TotalDeliveries,
			AcceptanceRate:       r.AcceptanceRate,
			HomeZoneID:           r.HomeZoneID,
			CurrentZoneID:        r.CurrentZoneID,
			CurrentDropoffZoneID: r.CurrentDropoffZoneID,
			ETAFreeAt:            r.ETAFreeAt,
			HasPreAssignedOrder:  r.HasPreAssignedOrder,
		})
	}
	return out, nil
}

// populateOfferOrderInfo enriches a DispatchOffer with order & restaurant display fields.
func (s *logisticsService) populateOfferOrderInfo(ctx context.Context, offer *DispatchOffer) {
	if s.db == nil || offer == nil {
		return
	}
	var row struct {
		OrderNumber       string `gorm:"column:order_number"`
		MerchantName      string `gorm:"column:merchant_name"`
		MerchantAddress   string `gorm:"column:merchant_address"`
		MerchantLandmark  string `gorm:"column:merchant_landmark"`
		DeliveryAddress   string `gorm:"column:delivery_address"`
		DeliveryLandmark  string `gorm:"column:delivery_landmark"`
		TotalAmount       int64  `gorm:"column:total_amount"`
		DeliveryFee       int64  `gorm:"column:delivery_fee"`
		PaymentMethod     string `gorm:"column:payment_method"`
		EstimatedPrepTime int    `gorm:"column:estimated_prep_time"`
	}
	if err := s.db.WithContext(ctx).Raw(`
		SELECT
			COALESCE(o.order_number, '') AS order_number,
			COALESCE(m.business_name, '') AS merchant_name,
			COALESCE(m.full_address, '') AS merchant_address,
			COALESCE(m.landmark, '') AS merchant_landmark,
			COALESCE(o.delivery_address, '') AS delivery_address,
			COALESCE(ua.landmark, '') AS delivery_landmark,
			COALESCE(o.total_amount, 0) AS total_amount,
			COALESCE(o.delivery_fee, 0) AS delivery_fee,
			COALESCE(o.payment_method, '') AS payment_method,
			COALESCE(o.estimated_prep_time, 25) AS estimated_prep_time
		FROM orders o
		LEFT JOIN merchants m ON o.merchant_id = m.id
		LEFT JOIN user_addresses ua ON o.address_id = ua.id
		WHERE o.id = ?`, offer.OrderID).Scan(&row).Error; err == nil {
		offer.OrderNumber = row.OrderNumber
		offer.MerchantName = row.MerchantName
		offer.MerchantAddress = row.MerchantAddress
		offer.MerchantLandmark = row.MerchantLandmark
		offer.DeliveryAddress = row.DeliveryAddress
		offer.DeliveryLandmark = row.DeliveryLandmark
		offer.TotalAmount = row.TotalAmount
		offer.DeliveryFee = row.DeliveryFee
		offer.PaymentMethod = row.PaymentMethod
		offer.EstimatedPrepTime = row.EstimatedPrepTime
	}
}

// createDispatchOffer creates a pending offer, stores it in Redis, and
// notifies the driver via push + in-app notification.
func (s *logisticsService) createDispatchOffer(ctx context.Context, orderID uuid.UUID, candidate ScoredDispatchCandidate, attempt int) (*DispatchOffer, error) {
	now := time.Now().UTC()
	offer := &DispatchOffer{
		ID:         uuid.New(),
		OrderID:    orderID,
		DriverID:   candidate.DriverID,
		Status:     DispatchOfferStatusPending,
		Score:      candidate.Score,
		DistanceKm: candidate.DistanceKm,
		OfferedAt:  now,
		ExpiresAt:  now.Add(time.Duration(DispatchOfferTTLSeconds) * time.Second),
		Attempt:    attempt,
	}
	s.populateOfferOrderInfo(ctx, offer)

	// Store in Redis with TTL
	if s.rdb != nil {
		offerBytes, _ := json.Marshal(offer)
		offerKey := fmt.Sprintf("dispatch:offer:%s", offer.ID.String())
		orderOfferKey := fmt.Sprintf("dispatch:offer:order:%s", orderID.String())

		s.rdb.Set(ctx, offerKey, string(offerBytes), time.Duration(DispatchOfferTTLSeconds+5)*time.Second)
		s.rdb.Set(ctx, orderOfferKey, offer.ID.String(), time.Duration(DispatchOfferTTLSeconds+5)*time.Second)
	}

	// Notify driver
	s.notifyDriverOfOffer(ctx, offer)

	// Schedule expiry check
	go func(offerID, oID uuid.UUID, driverID uuid.UUID, att int) {
		time.Sleep(time.Duration(DispatchOfferTTLSeconds+2) * time.Second)
		s.handleOfferExpiry(context.Background(), offerID, oID, driverID, att)
	}(offer.ID, orderID, candidate.DriverID, attempt)

	return offer, nil
}

// RespondToDispatchOffer handles a driver's accept or decline response.
func (s *logisticsService) RespondToDispatchOffer(ctx context.Context, offerID uuid.UUID, driverID uuid.UUID, accept bool, reason string) error {
	if s.rdb == nil {
		return errors.New("dispatch offer system requires Redis")
	}

	offerKey := fmt.Sprintf("dispatch:offer:%s", offerID.String())
	val, err := s.rdb.Get(ctx, offerKey).Result()
	if err != nil {
		return errors.New("dispatch offer not found or expired")
	}

	var offer DispatchOffer
	if err := json.Unmarshal([]byte(val), &offer); err != nil {
		return errors.New("invalid offer data")
	}

	if offer.DriverID != driverID {
		return errors.New("this offer was not sent to you")
	}
	if offer.Status != DispatchOfferStatusPending {
		return fmt.Errorf("offer already %s", offer.Status)
	}

	now := time.Now().UTC()
	if now.After(offer.ExpiresAt) {
		return errors.New("offer has expired")
	}

	if accept {
		offer.Status = DispatchOfferStatusAccepted
		offer.RespondedAt = &now

		// Update Redis
		offerBytes, _ := json.Marshal(offer)
		s.rdb.Set(ctx, offerKey, string(offerBytes), 5*time.Minute)

		// Clean up order-level key
		s.rdb.Del(ctx, fmt.Sprintf("dispatch:offer:order:%s", offer.OrderID.String()))
		s.rdb.Del(ctx, fmt.Sprintf("dispatch:candidates:%s", offer.OrderID.String()))

		// Actually assign the driver
		if err := s.AcceptDeliveryJob(ctx, driverID, offer.OrderID); err != nil {
			// Revert offer status if assignment fails
			offer.Status = DispatchOfferStatusPending
			revertBytes, _ := json.Marshal(offer)
			s.rdb.Set(ctx, offerKey, string(revertBytes), time.Duration(DispatchOfferTTLSeconds)*time.Second)
			return fmt.Errorf("could not assign order: %w", err)
		}

		// Broadcast status to customer via WebSocket
		if s.trackingHub != nil {
			s.trackingHub.BroadcastStatusChange(offer.OrderID, "driver_assigned", "")
		}

		log.Printf("dispatch: driver %s accepted offer %s for order %s (attempt %d)",
			driverID, offerID, offer.OrderID, offer.Attempt)
		return nil
	}

	// Decline
	offer.Status = DispatchOfferStatusDeclined
	offer.RespondedAt = &now
	offer.DeclineReason = strings.TrimSpace(reason)
	offerBytes, _ := json.Marshal(offer)
	s.rdb.Set(ctx, offerKey, string(offerBytes), 5*time.Minute)

	log.Printf("dispatch: driver %s declined offer %s for order %s (attempt %d, reason=%q)",
		driverID, offerID, offer.OrderID, offer.Attempt, offer.DeclineReason)

	if s.producer != nil {
		_ = s.producer.Publish(ctx, "dispatch.offer_declined", offer.OrderID.String(), map[string]interface{}{
			"offer_id":  offer.ID.String(),
			"order_id":  offer.OrderID.String(),
			"driver_id": offer.DriverID.String(),
			"attempt":   offer.Attempt,
			"reason":    offer.DeclineReason,
		})
	}

	// Try next candidate
	s.reassignToNextCandidate(ctx, offer.OrderID, driverID, offer.Attempt)

	return nil
}

// handleOfferExpiry is called when the TTL goroutine fires. If the offer
// is still pending, it marks it expired and cascades to the next candidate.
func (s *logisticsService) handleOfferExpiry(ctx context.Context, offerID, orderID, driverID uuid.UUID, attempt int) {
	if s.rdb == nil {
		return
	}

	offerKey := fmt.Sprintf("dispatch:offer:%s", offerID.String())
	val, err := s.rdb.Get(ctx, offerKey).Result()
	if err != nil {
		return // already cleaned up (accepted or manually expired)
	}

	var offer DispatchOffer
	if err := json.Unmarshal([]byte(val), &offer); err != nil {
		return
	}

	if offer.Status != DispatchOfferStatusPending {
		return // already responded
	}

	now := time.Now().UTC()
	offer.Status = DispatchOfferStatusExpired
	offer.RespondedAt = &now
	offerBytes, _ := json.Marshal(offer)
	s.rdb.Set(ctx, offerKey, string(offerBytes), 5*time.Minute)

	log.Printf("dispatch: offer %s expired for driver %s, order %s (attempt %d)",
		offerID, driverID, orderID, attempt)

	s.reassignToNextCandidate(ctx, orderID, driverID, attempt)
}

// reassignToNextCandidate pulls the stored candidate list and offers to
// the next one that hasn't been tried yet.
func (s *logisticsService) reassignToNextCandidate(ctx context.Context, orderID, declinedDriverID uuid.UUID, currentAttempt int) {
	if s.rdb == nil {
		return
	}

	// Clean up order-level offer key so next offer can be created
	s.rdb.Del(ctx, fmt.Sprintf("dispatch:offer:order:%s", orderID.String()))

	// Check if order is still unassigned
	var driverID *uuid.UUID
	if s.db != nil {
		s.db.WithContext(ctx).Raw(`SELECT driver_id FROM orders WHERE id = ? AND status NOT IN ('cancelled','delivered','refunded')`, orderID).Scan(&driverID)
		if driverID != nil {
			return // already assigned (maybe manually or by another path)
		}
	}

	nextAttempt := currentAttempt + 1
	if nextAttempt > DispatchMaxCandidates {
		log.Printf("dispatch: all %d candidates exhausted for order %s — order stays in available pool",
			DispatchMaxCandidates, orderID)

		// Notify merchant/admin that no rider accepted
		if s.producer != nil {
			_ = s.producer.Publish(ctx, "dispatch.exhausted", orderID.String(), map[string]interface{}{
				"order_id": orderID.String(),
				"attempts": currentAttempt,
			})
		}
		return
	}

	// Get candidate list
	candidateKey := fmt.Sprintf("dispatch:candidates:%s", orderID.String())
	val, err := s.rdb.Get(ctx, candidateKey).Result()
	if err != nil || val == "" {
		return
	}

	var candidates []ScoredDispatchCandidate
	if err := json.Unmarshal([]byte(val), &candidates); err != nil {
		return
	}

	// Candidates are sorted by score desc; pick the next untried candidate from nextAttempt-1 onward.
	for idx := nextAttempt - 1; idx < len(candidates); idx++ {
		nextCandidate := candidates[idx]
		if nextCandidate.DriverID == declinedDriverID {
			continue
		}

		offer, err := s.createDispatchOffer(ctx, orderID, nextCandidate, idx+1)
		if err != nil {
			log.Printf("dispatch: failed to create offer for candidate %d (driver %s): %v",
				idx+1, nextCandidate.DriverID, err)
			continue
		}
		log.Printf("dispatch: reassigned order %s to driver %s (attempt %d, offer %s)",
			orderID, nextCandidate.DriverID, idx+1, offer.ID)
		return
	}
}

// ── Improved Scoring ────────────────────────────────────────────────

// ScoredDispatchCandidate extends SmartDispatchCandidate with additional
// scoring factors for the offer-based dispatch flow.
type ScoredDispatchCandidate struct {
	DriverID        uuid.UUID `json:"driver_id"`
	DistanceKm      float64   `json:"distance_km"`
	RatingAvg       float64   `json:"rating_avg"`
	TotalDeliveries int       `json:"total_deliveries"`
	ActiveOrders    int       `json:"active_orders"`
	AcceptanceRate  float64   `json:"acceptance_rate"`
	VehicleType     string    `json:"vehicle_type"`
	IsReturning     bool      `json:"is_returning"`
	Score           float64   `json:"score"`
}

// FindScoredDispatchCandidates finds and scores nearby available drivers
// using a weighted formula:
//   - Distance proximity: 35% (closer = higher)
//   - Rating: 25% (higher = better)
//   - Acceptance rate: 20% (higher = more reliable)
//   - Experience (deliveries): 10% (more = better, capped at 500)
//   - Current load: 10% (fewer active orders = better)
func (s *logisticsService) FindScoredDispatchCandidates(ctx context.Context, countryID *uuid.UUID, lat, lng, radiusKm float64, limit int) ([]ScoredDispatchCandidate, error) {
	if limit <= 0 {
		limit = 5
	}
	if radiusKm <= 0 {
		radiusKm = 8.0
	}

	query := fmt.Sprintf(`
		SELECT
			d.id as driver_id,
			ST_Distance(d.current_location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography) / 1000.0 AS distance_km,
			COALESCE(d.rating_avg, 3.0) AS rating_avg,
			COALESCE(d.total_deliveries, 0) AS total_deliveries,
			(
				SELECT COUNT(*)::int FROM orders o2
				WHERE o2.driver_id = d.id AND o2.status NOT IN ('delivered','cancelled','refunded')
			) + (
				SELECT COUNT(*)::int FROM ride_trips rt2
				WHERE rt2.driver_id = d.id AND rt2.status NOT IN ('completed','cancelled')
			) AS active_orders,
			COALESCE(
				(SELECT COUNT(*) FILTER (WHERE de.type = 'delivery')::float
				 / NULLIF(COUNT(*) FILTER (WHERE de.type IN ('delivery','offer_declined','offer_expired'))::float, 0)
				 FROM driver_earnings de WHERE de.driver_id = d.id AND de.created_at > NOW() - INTERVAL '30 days'),
				0.8
			) AS acceptance_rate,
			COALESCE(d.vehicle_type, 'motorcycle') AS vehicle_type,
			EXISTS (
				SELECT 1 FROM driver_return_assignments dra
				WHERE dra.driver_id = d.id AND dra.status IN ('assigned','en_route')
			) AS is_returning,
			(
				(1.0 - LEAST(ST_Distance(d.current_location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography) / 1000.0 / %.1f, 1.0)) * 35 +
				COALESCE(d.rating_avg, 3.0) * 5 +
				COALESCE(
					(SELECT COUNT(*) FILTER (WHERE de2.type = 'delivery')::float
					 / NULLIF(COUNT(*) FILTER (WHERE de2.type IN ('delivery','offer_declined','offer_expired'))::float, 0)
					 FROM driver_earnings de2 WHERE de2.driver_id = d.id AND de2.created_at > NOW() - INTERVAL '30 days'),
					0.8
				) * 20 +
				LEAST(COALESCE(d.total_deliveries, 0)::float / 500.0, 1.0) * 10 +
				(1.0 - LEAST(
					(SELECT COUNT(*)::float FROM orders o3 WHERE o3.driver_id = d.id AND o3.status NOT IN ('delivered','cancelled','refunded'))
					/ 3.0, 1.0)) * 10 +
				CASE WHEN EXISTS (
					SELECT 1 FROM driver_return_assignments dra2
					WHERE dra2.driver_id = d.id AND dra2.status IN ('assigned','en_route')
				) THEN 8.0 ELSE 0.0 END
			) AS score
		FROM drivers d
		WHERE d.status = 'online'
		  AND d.is_verified = true
		  AND d.deleted_at IS NULL
		  AND d.current_location IS NOT NULL
		  -- Never offer a rider an order from a different country: a dispatch candidate pool is
		  -- always scoped to the order's own country first, zone matching (below) second.
		  AND ($5::uuid IS NULL OR d.country_id = $5)
		  -- radius disabled per business decision — zone-only dispatch active.
		  -- Drivers are matched by zone membership (driver_zones) instead of ST_DWithin radius.
		  -- To re-enable radius filtering, restore:
		  --   AND ST_DWithin(d.current_location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography, $3)
		  AND (
		      EXISTS (
		          SELECT 1 FROM driver_zones dz
		          JOIN zones z ON z.id = dz.zone_id
		          WHERE dz.driver_id = d.id
		            AND ST_Contains(z.boundary::geometry, ST_SetSRID(ST_MakePoint($1, $2), 4326))
		      )
		      OR EXISTS (
		          SELECT 1 FROM zones z_pri
		          WHERE z_pri.id = d.zone_id
		            AND ST_Contains(z_pri.boundary::geometry, ST_SetSRID(ST_MakePoint($1, $2), 4326))
		      )
		      -- Fallback: drivers with no zone assignment are still eligible (opt-in zone feature)
		      OR (d.zone_id IS NULL AND NOT EXISTS (SELECT 1 FROM driver_zones dz2 WHERE dz2.driver_id = d.id))
		  )
		  AND d.current_active_orders < d.max_concurrent_orders
		ORDER BY score DESC
		LIMIT $4`, radiusKm)

	var countryFilter interface{}
	if countryID != nil {
		countryFilter = *countryID
	}

	var candidates []ScoredDispatchCandidate
	err := s.db.WithContext(ctx).Raw(query, lng, lat, radiusKm*1000, limit, countryFilter).Scan(&candidates).Error
	if err != nil {
		return nil, fmt.Errorf("scored dispatch query failed: %w", err)
	}

	return candidates, nil
}

// FindScoredDispatchCandidatesForVehicle is like FindScoredDispatchCandidates but
// filters to a specific vehicle type. Falls back to all types if none match.
func (s *logisticsService) FindScoredDispatchCandidatesForVehicle(ctx context.Context, countryID *uuid.UUID, lat, lng, radiusKm float64, limit int, vehicleType string) ([]ScoredDispatchCandidate, error) {
	if vehicleType == "" {
		return s.FindScoredDispatchCandidates(ctx, countryID, lat, lng, radiusKm, limit)
	}

	all, err := s.FindScoredDispatchCandidates(ctx, countryID, lat, lng, radiusKm, limit*2)
	if err != nil {
		return nil, err
	}

	var matched []ScoredDispatchCandidate
	var others []ScoredDispatchCandidate
	for _, c := range all {
		if strings.EqualFold(c.VehicleType, vehicleType) {
			matched = append(matched, c)
		} else {
			others = append(others, c)
		}
	}

	if len(matched) >= limit {
		return matched[:limit], nil
	}
	// Fill remaining slots with other vehicle types
	result := matched
	for _, c := range others {
		if len(result) >= limit {
			break
		}
		result = append(result, c)
	}
	return result, nil
}

// ── Driver Notifications ────────────────────────────────────────────

func (s *logisticsService) notifyDriverOfOffer(ctx context.Context, offer *DispatchOffer) {
	if offer.MerchantName == "" || offer.TotalAmount == 0 {
		s.populateOfferOrderInfo(ctx, offer)
	}

	// Currency and distance unit come from the order's own country -- not a hardcoded "BDT"/"km"
	// -- so a GB or US rider's push notification reads in pounds/miles like the rest of their app.
	currencyCode, currencySymbol, distanceUnit := "BDT", "", "km"
	if s.db != nil {
		var row struct {
			CurrencyCode   string `gorm:"column:currency_code"`
			CurrencySymbol string `gorm:"column:currency_symbol"`
			DistanceUnit   string `gorm:"column:distance_unit"`
		}
		if err := s.db.WithContext(ctx).Raw(`
			SELECT c.currency_code, c.currency_symbol, c.distance_unit
			FROM orders o
			JOIN countries c ON c.id = o.country_id
			WHERE o.id = ?`, offer.OrderID).Scan(&row).Error; err == nil && row.CurrencyCode != "" {
			currencyCode, currencySymbol, distanceUnit = row.CurrencyCode, row.CurrencySymbol, row.DistanceUnit
		}
	}

	distText := fmt.Sprintf("%.1f km", offer.DistanceKm)
	if distanceUnit == "miles" {
		distText = fmt.Sprintf("%.1f mi", offer.DistanceKm*0.621371)
	}
	merchantName := offer.MerchantName
	if merchantName == "" {
		merchantName = "Restaurant"
	}

	title := "New Delivery Offer!"
	body := fmt.Sprintf("Delivery from %s (%s) | Distance: %s | Accept within %ds!",
		merchantName, money.FormatWithCountry(offer.TotalAmount, currencyCode, currencySymbol), distText, DispatchOfferTTLSeconds)

	// Get driver's user_id
	var driverUserID uuid.UUID
	if s.db != nil {
		s.db.WithContext(ctx).Raw(`SELECT user_id FROM drivers WHERE id = ?`, offer.DriverID).Scan(&driverUserID)
	}
	if driverUserID == uuid.Nil {
		return
	}

	// Save in-app notification
	dataMap := map[string]interface{}{
		"entity_type": "dispatch_offer",
		"entity_id":   offer.ID.String(),
		"order_id":    offer.OrderID.String(),
		"expires_at":  offer.ExpiresAt.Unix(),
		"ttl_seconds": DispatchOfferTTLSeconds,
		"distance_km": offer.DistanceKm,
		"click_url":   "/rider/deliveries",
	}
	dataJSON, _ := json.Marshal(dataMap)

	if s.db != nil {
		_ = s.db.Exec(`
			INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, sent_at, created_at)
			VALUES (gen_random_uuid(), ?, 'dispatch_offer', ?, ?, ?::jsonb, 'push', false, now(), now())
		`, driverUserID, title, body, string(dataJSON))
	}

	// Real-time WebSocket notification
	if s.rdb != nil {
		notification.PublishRealtime(ctx, s.rdb, driverUserID, notification.NotifWSMessage{
			Type:      "notification",
			NotifType: "dispatch_offer",
			Title:     title,
			Body:      body,
			Data:      json.RawMessage(dataJSON),
			Timestamp: time.Now().UTC().Unix(),
		})
	}

	// Push notification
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
				"type":       "dispatch_offer",
				"offer_id":   offer.ID.String(),
				"order_id":   offer.OrderID.String(),
				"expires_at": fmt.Sprintf("%d", offer.ExpiresAt.Unix()),
				"click_url":  "/rider/deliveries",
			}
			_ = s.pusher.SendMulti(pctx, tokens, title, body, pushData)
		}
	}

	// Publish event for real-time systems
	if s.producer != nil {
		_ = s.producer.Publish(ctx, "dispatch.offer_sent", offer.OrderID.String(), map[string]interface{}{
			"offer_id":    offer.ID.String(),
			"order_id":    offer.OrderID.String(),
			"driver_id":   offer.DriverID.String(),
			"attempt":     offer.Attempt,
			"distance_km": offer.DistanceKm,
			"score":       offer.Score,
			"expires_at":  offer.ExpiresAt.Unix(),
		})
	}
}

// ── Composite ETA for Customer ──────────────────────────────────────
//
// The customer-facing ETA is a composite of multiple legs:
//   total_eta = prep_time + rider_to_restaurant + restaurant_to_customer + handover_buffer
//
// This replaces the old single-number prep_time_minutes approach.

type CompositeETA struct {
	PrepMinutes          int    `json:"prep_minutes"`
	RiderToRestaurant    int    `json:"rider_to_restaurant_minutes"`
	RestaurantToCustomer int    `json:"restaurant_to_customer_minutes"`
	HandoverBuffer       int    `json:"handover_buffer_minutes"`
	TotalMinutes         int    `json:"total_minutes"`
	ETARange             string `json:"eta_range"`    // e.g. "25-35 min"
	ETARangeBn           string `json:"eta_range_bn"` // localized ETA range
}

// CalculateCompositeETA computes the full delivery ETA from all legs.
func (s *logisticsService) CalculateCompositeETA(
	ctx context.Context,
	prepMinutes int,
	merchantLat, merchantLng float64,
	customerLat, customerLng float64,
	driverLat, driverLng *float64, // nil if no driver assigned yet
) (*CompositeETA, error) {

	if prepMinutes <= 0 {
		prepMinutes = 25
	}

	// Leg 1: Rider → Restaurant
	riderToRestaurant := 15 // default if no driver location
	if driverLat != nil && driverLng != nil {
		eta, err := s.CalculateETA(ctx, *driverLat, *driverLng, merchantLat, merchantLng)
		if err == nil && eta != nil && eta.EstimatedMinutes > 0 {
			riderToRestaurant = eta.EstimatedMinutes
		}
	} else if s.repo != nil {
		// Estimate from nearest online driver
		nearby, err := s.repo.FindAvailableDriversNear(ctx, merchantLat, merchantLng, 8.0, 1)
		if err == nil && len(nearby) > 0 {
			eta, err := s.CalculateETA(ctx, nearby[0].Lat, nearby[0].Lng, merchantLat, merchantLng)
			if err == nil && eta != nil && eta.EstimatedMinutes > 0 {
				riderToRestaurant = eta.EstimatedMinutes
			}
		}
	}

	// Leg 2: Restaurant → Customer
	restaurantToCustomer := 10 // default
	eta, err := s.CalculateETA(ctx, merchantLat, merchantLng, customerLat, customerLng)
	if err == nil && eta != nil && eta.EstimatedMinutes > 0 {
		restaurantToCustomer = eta.EstimatedMinutes
	}

	// The prep and rider-to-restaurant legs overlap: the rider starts
	// heading to the restaurant while food is being prepared. So the
	// customer waits for whichever is longer, not the sum.
	waitForPickup := prepMinutes
	if riderToRestaurant > prepMinutes {
		waitForPickup = riderToRestaurant
	}

	totalMinutes := waitForPickup + handoverBufferMinutes + restaurantToCustomer

	// Generate range (±5 minutes)
	lower := totalMinutes - 5
	if lower < 5 {
		lower = 5
	}
	upper := totalMinutes + 5

	etaRange := fmt.Sprintf("%d-%d min", lower, upper)
	etaRangeBn := ""

	return &CompositeETA{
		PrepMinutes:          prepMinutes,
		RiderToRestaurant:    riderToRestaurant,
		RestaurantToCustomer: restaurantToCustomer,
		HandoverBuffer:       handoverBufferMinutes,
		TotalMinutes:         totalMinutes,
		ETARange:             etaRange,
		ETARangeBn:           etaRangeBn,
	}, nil
}

// ── GetPendingDispatchOffer returns any active offer for a driver ────

func (s *logisticsService) GetPendingDispatchOffer(ctx context.Context, driverID uuid.UUID) (*DispatchOffer, error) {
	if s.rdb == nil {
		return nil, nil
	}

	// Scan for pending offers for this driver
	// In production this would use a Redis set per driver; for now, we
	// check the driver's orders that are unassigned
	var unassignedOrderIDs []uuid.UUID
	if s.db != nil {
		s.db.WithContext(ctx).Raw(`
			SELECT id FROM orders
			WHERE driver_id IS NULL AND status IN (?, ?, ?)
			ORDER BY created_at DESC LIMIT 10`,
			order.StatusConfirmed, order.StatusPreparing, order.StatusReady,
		).Scan(&unassignedOrderIDs)
	}

	for _, oid := range unassignedOrderIDs {
		offerKey := fmt.Sprintf("dispatch:offer:order:%s", oid.String())
		offerID, err := s.rdb.Get(ctx, offerKey).Result()
		if err != nil || offerID == "" {
			continue
		}

		val, err := s.rdb.Get(ctx, fmt.Sprintf("dispatch:offer:%s", offerID)).Result()
		if err != nil || val == "" {
			continue
		}

		var offer DispatchOffer
		if err := json.Unmarshal([]byte(val), &offer); err != nil {
			continue
		}
		if offer.DriverID == driverID && offer.Status == DispatchOfferStatusPending && offer.ExpiresAt.After(time.Now().UTC()) {
			if offer.MerchantName == "" {
				s.populateOfferOrderInfo(ctx, &offer)
			}
			return &offer, nil
		}
	}

	return nil, nil
}

// Suppress unused import warnings — these are used conditionally
var (
	_ = order.StatusConfirmed
	_ = events.TopicDriverAssigned
	_ = notification.PublishRealtime
	_ = models.PushToken{}
)
