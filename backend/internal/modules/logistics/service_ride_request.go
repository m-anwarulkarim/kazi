package logistics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"log"
	"math"
	"net/http"
	"strings"
	"time"
)

func (s *logisticsService) notifyNearbyDriversForRide(ctx context.Context, r *models.RideTrip, excludeDriverID *uuid.UUID) {
	if s.producer != nil {
		go func(ride *models.RideTrip) {
			_ = s.producer.Publish(context.Background(), "ride.requested", ride.ID.String(), map[string]interface{}{
				"ride_id":      ride.ID.String(),
				"vehicle_type": ride.VehicleType,
				"pickup_lat":   ride.PickupLocation.Lat,
				"pickup_lng":   ride.PickupLocation.Lng,
				"total_fare":   ride.TotalFare,
			})
		}(r)
	}

	go func(ride *models.RideTrip) {
		if s.db == nil {
			return
		}
		var nearbyDrivers []struct {
			UserID   uuid.UUID `gorm:"column:user_id"`
			DriverID uuid.UUID `gorm:"column:id"`
		}
		excludeClause := "d.user_id <> ?"
		args := []interface{}{ride.RiderID}
		if excludeDriverID != nil && *excludeDriverID != uuid.Nil {
			excludeClause += " AND d.id <> ?"
			args = append(args, *excludeDriverID)
		}
		args = append(args, ride.PickupLocation.Lng, ride.PickupLocation.Lat)

		_ = s.db.Raw(fmt.Sprintf(`
			SELECT d.user_id, d.id
			FROM drivers d
			WHERE d.deleted_at IS NULL
			  AND d.is_verified = true
			  AND d.status IN ('online', 'busy')
			  AND %s
			ORDER BY
				CASE WHEN d.current_location IS NOT NULL
					THEN ST_Distance(d.current_location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography)
					ELSE 999999999 END ASC
			LIMIT 8
		`, excludeClause), args...).Scan(&nearbyDrivers)

		isFallback := false
		if len(nearbyDrivers) == 0 {
			isFallback = true
			var offlineArgs []interface{}
			offlineClause := "d.user_id <> ?"
			offlineArgs = append(offlineArgs, ride.RiderID)
			if excludeDriverID != nil && *excludeDriverID != uuid.Nil {
				offlineClause += " AND d.id <> ?"
				offlineArgs = append(offlineArgs, *excludeDriverID)
			}
			offlineArgs = append(offlineArgs, ride.PickupLocation.Lng, ride.PickupLocation.Lat, ride.PickupLocation.Lng, ride.PickupLocation.Lat)

			_ = s.db.Raw(fmt.Sprintf(`
				SELECT d.user_id, d.id
				FROM drivers d
				WHERE d.deleted_at IS NULL
				  AND d.is_verified = true
				  AND d.status = 'offline'
				  AND %s
				ORDER BY
					CASE 
						WHEN d.current_location IS NOT NULL 
							THEN ST_Distance(d.current_location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography)
						WHEN d.base_lat IS NOT NULL AND d.base_lng IS NOT NULL 
							THEN ST_Distance(ST_SetSRID(ST_MakePoint(d.base_lng, d.base_lat), 4326)::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography)
						ELSE 999999999 END ASC
				LIMIT 5
			`, offlineClause), offlineArgs...).Scan(&nearbyDrivers)
		}

		pAddress := "Pickup Point"
		if ride.PickupAddress != nil && *ride.PickupAddress != "" {
			pAddress = *ride.PickupAddress
		}
		dAddress := "Destination Point"
		if ride.DropoffAddress != nil && *ride.DropoffAddress != "" {
			dAddress = *ride.DropoffAddress
		}
		fareBDT := ride.TotalFare / 100
		for _, nd := range nearbyDrivers {
			if nd.UserID == uuid.Nil {
				continue
			}
			notifType := "ride_requested"
			title := "New Ride Request!"
			bodyText := fmt.Sprintf("Pickup: %s → Drop: %s · BDT %d", pAddress, dAddress, fareBDT)
			if isFallback {
				notifType = "ride_opportunity"
				title = "Passenger Ride Nearby!"
				bodyText = fmt.Sprintf("Pickup: %s (Fare: BDT %d). Go online now to view request!", pAddress, fareBDT)
			}

			dataMap := map[string]interface{}{
				"entity_type":  "ride",
				"entity_id":    ride.ID.String(),
				"vehicle_type": ride.VehicleType,
				"total_fare":   ride.TotalFare,
				"is_fallback":  isFallback,
				"click_url":    "/rider/rides",
			}
			dataJSON, _ := json.Marshal(dataMap)
			_ = s.db.Exec(`
				INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, sent_at, created_at)
				VALUES (gen_random_uuid(), ?, ?, ?, ?, ?::jsonb, 'push', false, now(), now())
			`, nd.UserID, notifType, title, bodyText, string(dataJSON))
			if s.rdb != nil {
				_ = s.rdb.Del(context.Background(), fmt.Sprintf("notif:unread:%s", nd.UserID.String()))
				notification.PublishRealtime(context.Background(), s.rdb, nd.UserID, notification.NotifWSMessage{
					Type:      "notification",
					NotifType: notifType,
					Title:     title,
					Body:      bodyText,
					Data:      json.RawMessage(dataJSON),
					Timestamp: time.Now().UTC().Unix(),
				})
			}
			if s.pusher != nil {
				pctx, pcancel := context.WithTimeout(context.Background(), 10*time.Second)
				var tokens []string
				if err := s.db.WithContext(pctx).Model(&models.PushToken{}).
					Where("user_id = ? AND is_active = true", nd.UserID).Pluck("token", &tokens).Error; err == nil && len(tokens) > 0 {
					pushData := map[string]string{
						"type":        notifType,
						"ride_id":     ride.ID.String(),
						"click_url":   "/rider/rides",
						"is_fallback": fmt.Sprintf("%t", isFallback),
					}
					_ = s.pusher.SendMulti(pctx, tokens, title, bodyText, pushData)
				}
				pcancel()
			}
		}
	}(r)
}

func (s *logisticsService) RequestRide(ctx context.Context, riderID uuid.UUID, req *RequestRideRequest) (*models.RideTrip, error) {
	existing, _ := s.repo.GetActiveRideByRider(ctx, riderID)
	if existing != nil {
		if existing.Status == models.RideStatusRequested && time.Since(existing.RequestedAt) > 5*time.Minute {
			now := time.Now().UTC()
			_ = s.repo.UpdateRideTrip(ctx, existing.ID, map[string]interface{}{
				"status":        models.RideStatusCancelled,
				"cancelled_at":  now,
				"cancelled_by":  "system",
				"cancel_reason": "no_driver_found",
			})
		} else {
			return nil, newRideError(http.StatusConflict, "", "You already have an active ride")
		}
	}

	pickupLat, pickupLng := req.PickupLat, req.PickupLng
	dropoffLat, dropoffLng := req.DropoffLat, req.DropoffLng
	if !isValidBangladeshCoord(pickupLat, pickupLng) {
		return nil, errors.New("pickup location is outside the Bangladesh service zone or has invalid coordinates")
	}
	if !isValidBangladeshCoord(dropoffLat, dropoffLng) {
		return nil, errors.New("destination location is outside the Bangladesh service zone or has invalid coordinates")
	}

	distKm := haversineDistance(pickupLat, pickupLng, dropoffLat, dropoffLng)
	if distKm < 0.20 {
		return nil, errors.New("pickup and destination are too close (minimum distance is 200 meters)")
	}
	if distKm > 250.0 {
		return nil, errors.New("maximum ride-hailing distance of 250 km exceeded")
	}

	// Approximate realistic road routing distance for Bangladesh cities
	roadDistKm := math.Round(distKm*1.30*100) / 100
	distMeters := int(roadDistKm * 1000)
	estMin := int(math.Max(5, math.Round(roadDistKm*3.5)))
	if eta, err := s.CalculateETA(ctx, pickupLat, pickupLng, dropoffLat, dropoffLng); err == nil && eta != nil && eta.EstimatedMinutes > 0 {
		estMin = eta.EstimatedMinutes
	}
	durSeconds := estMin * 60

	fare := s.calculateRideFare(req.VehicleType, roadDistKm)

	// Price-change protection: if surge kicked in and fare increased significantly since user checked estimate
	if req.ExpectedFare != nil && *req.ExpectedFare > 0 {
		diff := fare.TotalFare - *req.ExpectedFare
		if diff > 500 { // more than BDT 5 increase
			return nil, fmt.Errorf("fare has changed (previously BDT %d, now BDT %d). Please click again to confirm with the new fare", *req.ExpectedFare/100, fare.TotalFare/100)
		}
	}

	payMethod := strings.ToLower(strings.TrimSpace(req.PaymentMethod))
	if payMethod == "" {
		payMethod = "cash"
	}
	switch payMethod {
	case "cash", "wallet", "bkash", "nagad", "card", "stripe", "apple_pay", "google_pay":
		// valid
	default:
		return nil, errors.New("invalid payment method (select Cash, Kazi Wallet, or bKash)")
	}

	if payMethod == "wallet" {
		var w models.Wallet
		if err := s.db.WithContext(ctx).Where("user_id = ? AND is_active = true", riderID).First(&w).Error; err != nil {
			return nil, errors.New("you do not have an active wallet — please create or top up your wallet")
		}
		if w.Balance < fare.TotalFare {
			return nil, fmt.Errorf("insufficient wallet balance (required BDT %d, current balance BDT %d). Please top up your wallet or select Cash", fare.TotalFare/100, w.Balance/100)
		}
	}

	// Resolve the rider's own country/currency from the countries table
	// (by users.country_id, users.country_code, or the phone's dial code)
	// instead of a hardcoded GB/US-only switch — any newly configured market
	// is picked up automatically via its own countries row and phone_code.
	rideCountry, rideCurrency := "BD", "BDT"
	var uLoc struct {
		CountryCode  string `gorm:"column:country_code"`
		Currency     string `gorm:"column:currency"`
		CurrencyCode string `gorm:"column:currency_code"`
		Phone        string `gorm:"column:phone"`
	}
	if err := s.db.WithContext(ctx).Raw(`
		SELECT
			COALESCE(
				(SELECT c.code FROM countries c WHERE c.id = u.country_id),
				(SELECT c.code FROM countries c WHERE c.code = u.country_code),
				(SELECT c.code FROM countries c WHERE c.phone_code <> '' AND u.phone LIKE c.phone_code || '%' LIMIT 1),
				'BD'
			) AS country_code,
			COALESCE(
				(SELECT COALESCE(c.currency_code, c.currency) FROM countries c WHERE c.id = u.country_id),
				(SELECT COALESCE(c.currency_code, c.currency) FROM countries c WHERE c.code = u.country_code),
				(SELECT COALESCE(c.currency_code, c.currency) FROM countries c WHERE c.phone_code <> '' AND u.phone LIKE c.phone_code || '%' LIMIT 1),
				u.currency,
				'BDT'
			) AS currency_code
		FROM users u
		WHERE u.id = ?`, riderID).Scan(&uLoc).Error; err == nil && uLoc.CountryCode != "" {
		rideCountry = uLoc.CountryCode
		rideCurrency = uLoc.CurrencyCode
	}

	startPIN := generateRideStartPIN()
	metaBytes, _ := json.Marshal(map[string]interface{}{
		"start_pin":         startPIN,
		"estimated_minutes": estMin,
		"distance_km":       roadDistKm,
	})
	meta := models.JSON(metaBytes)

	ride := &models.RideTrip{
		RiderID:         riderID,
		VehicleType:     req.VehicleType,
		PickupLocation:  models.GeoPoint{Lat: pickupLat, Lng: pickupLng},
		PickupAddress:   strPtrIfNotEmpty(req.PickupAddress),
		DropoffLocation: models.GeoPoint{Lat: dropoffLat, Lng: dropoffLng},
		DropoffAddress:  strPtrIfNotEmpty(req.DropoffAddress),
		DistanceMeters:  &distMeters,
		DurationSeconds: &durSeconds,
		BaseFare:        fare.BaseFare,
		SurgeMultiplier: fare.SurgeMultiplier,
		TotalFare:       fare.TotalFare,
		PaymentMethod:   strPtrIfNotEmpty(payMethod),
		CountryCode:     rideCountry,
		Currency:        rideCurrency,
		Status:          models.RideStatusRequested,
		Metadata:        meta,
	}

	if err := s.repo.CreateRideTrip(ctx, ride); err != nil {
		if isUniqueViolation(err) {
			return nil, newRideError(http.StatusConflict, "", "You already have an active ride")
		}
		log.Printf("logistics: create ride failed: %v", err)
		return nil, newRideError(http.StatusInternalServerError, "", "Could not create the ride, please try again")
	}

	// Auto-assign nearest driver if enabled, otherwise just broadcast
	if s.IsAutoAssignEnabled("rides") {
		s.AutoAssignRide(ctx, ride)
	} else {
		s.notifyNearbyDriversForRide(ctx, ride, nil)
	}

	// Return freshly preloaded ride so Passenger sees full details + 4-digit start_pin
	loaded, err := s.repo.GetRideTripByID(ctx, ride.ID)
	if err == nil && loaded != nil {
		return sanitizeRideForPassenger(loaded), nil
	}
	return sanitizeRideForPassenger(ride), nil
}

func (s *logisticsService) GetRideEstimate(ctx context.Context, req *RequestRideRequest) (*RideFareEstimate, error) {
	pickupLat, pickupLng := req.PickupLat, req.PickupLng
	dropoffLat, dropoffLng := req.DropoffLat, req.DropoffLng
	validCoord := func(lat, lng float64) bool {
		return !(lat == 0 && lng == 0) && lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180
	}
	if !validCoord(pickupLat, pickupLng) {
		return nil, errors.New("pickup location has invalid coordinates")
	}
	if !validCoord(dropoffLat, dropoffLng) {
		return nil, errors.New("destination location has invalid coordinates")
	}

	distKm := haversineDistance(pickupLat, pickupLng, dropoffLat, dropoffLng)
	if distKm < 0.20 {
		return nil, errors.New("pickup and destination are too close (minimum distance is 200 meters)")
	}
	if distKm > 600.0 {
		return nil, errors.New("maximum ride-hailing distance of 600 km exceeded")
	}

	roadDistKm := math.Round(distKm*1.30*100) / 100
	fare := s.calculateRideFare(req.VehicleType, roadDistKm)

	eta, _ := s.CalculateETA(ctx, pickupLat, pickupLng, dropoffLat, dropoffLng)
	if eta != nil && eta.EstimatedMinutes > 0 {
		fare.EstimatedMinutes = eta.EstimatedMinutes
	} else {
		fare.EstimatedMinutes = int(math.Max(5, math.Round(roadDistKm*3.5)))
	}
	fare.DistanceKm = roadDistKm

	return &fare, nil
}

func (s *logisticsService) GetRideByID(ctx context.Context, rideID, requesterUserID uuid.UUID) (*models.RideTrip, error) {
	ride, err := s.repo.GetRideTripByID(ctx, rideID)
	if err != nil || ride == nil {
		return nil, errors.New("ride not found")
	}
	if ride.RiderID == requesterUserID {
		return sanitizeRideForPassenger(ride), nil
	}
	driver, _ := s.repo.FindDriverByUserID(ctx, requesterUserID)
	if driver != nil && ride.DriverID != nil && *ride.DriverID == driver.ID {
		return sanitizeRideForDriver(ride, true), nil
	}
	return nil, errors.New("not authorized to view this ride")
}

// driverMatchCoord resolves the coordinate used to match a driver against nearby ride requests.
// A driver in working_zone mode with a saved zone is matched against that zone, honoring their
// explicit choice even when live GPS is available. Every other case (live_gps mode, or empty/unset
// location_mode on pre-migration rows) keeps the original behavior: live GPS when present, else the
// saved working zone as a fallback, else no coordinate (no distance filtering).
func driverMatchCoord(driver *models.Driver) (lat, lng float64, hasCoord bool) {
	if driver == nil {
		return 0, 0, false
	}
	hasBaseZone := driver.BaseLat != nil && driver.BaseLng != nil && (*driver.BaseLat != 0 || *driver.BaseLng != 0)
	if driver.LocationMode == models.DriverLocationModeWorkingZone && hasBaseZone {
		return *driver.BaseLat, *driver.BaseLng, true
	}
	if driver.CurrentLocation != nil && (driver.CurrentLocation.Lat != 0 || driver.CurrentLocation.Lng != 0) {
		return driver.CurrentLocation.Lat, driver.CurrentLocation.Lng, true
	}
	if hasBaseZone {
		return *driver.BaseLat, *driver.BaseLng, true
	}
	return 0, 0, false
}

func (s *logisticsService) GetAvailableRides(ctx context.Context, driverID uuid.UUID) ([]models.RideTrip, error) {
	rides, err := s.repo.ListAvailableRides(ctx, 25)
	if err != nil {
		return nil, err
	}
	// Only vehicle type, GPS, working zone and owner are needed to filter: one narrow query instead of 4 preloaded ones.
	var driver *models.Driver
	if s.db != nil {
		var d models.Driver
		if err := s.db.WithContext(ctx).Select("id, user_id, vehicle_type, current_location, base_lat, base_lng, location_mode").First(&d, "id = ?", driverID).Error; err == nil {
			driver = &d
		}
	} else {
		driver, _ = s.repo.FindDriverByID(ctx, driverID)
	}

	matched := make([]models.RideTrip, 0, len(rides))
	for i := range rides {
		// Skip expired requests older than 5 minutes
		if time.Since(rides[i].RequestedAt) > 5*time.Minute {
			continue
		}
		// Do not show rides this driver previously cancelled
		if isDriverInCancelledList(rides[i].Metadata, driverID) {
			continue
		}
		// Never show a driver their own passenger ride booking in their captain queue
		if driver != nil && rides[i].RiderID == driver.UserID {
			continue
		}
		// Privacy: driver hasn't accepted yet, strip passenger phone & email
		clean := *sanitizeRideForDriver(&rides[i], false)
		if driver != nil {
			// Distance filter: If driver has GPS location or working zone base location, only show within 15 km
			if driverLat, driverLng, hasCoord := driverMatchCoord(driver); hasCoord {
				dKm := haversineDistance(driverLat, driverLng, clean.PickupLocation.Lat, clean.PickupLocation.Lng)
				if dKm > 15.0 {
					continue
				}
			}
		}
		matched = append(matched, clean)
	}
	return matched, nil
}

func (s *logisticsService) GetDriverActiveRide(ctx context.Context, driverID uuid.UUID) (*models.RideTrip, error) {
	ride, err := s.repo.GetActiveRideByDriver(ctx, driverID)
	if err != nil || ride == nil {
		return nil, err
	}
	return sanitizeRideForDriver(ride, true), nil
}

func (s *logisticsService) AcceptRide(ctx context.Context, driverID, rideID uuid.UUID) (*models.RideTrip, error) {
	driver, err := s.repo.FindDriverByID(ctx, driverID)
	if err != nil || driver == nil {
		return nil, newRideError(http.StatusNotFound, "", "Driver profile not found")
	}
	if err := checkDriverEligibility(driver); err != nil {
		return nil, err
	}

	// A driver can only hold one trip at a time (ride or in-progress delivery)
	if s.driverHasActiveRide(ctx, driverID) {
		return nil, newRideError(http.StatusConflict, "", "You already have an active ride — finish it before accepting a new one")
	}
	if s.driverIsCarryingDelivery(ctx, driverID) {
		return nil, newRideError(http.StatusConflict, "", "You are on a delivery — finish it before accepting a ride")
	}

	ride, err := s.repo.GetRideTripByID(ctx, rideID)
	if err != nil || ride == nil {
		return nil, newRideError(http.StatusNotFound, "", "Ride not found")
	}

	// Check if this driver previously cancelled this ride
	if isDriverInCancelledList(ride.Metadata, driverID) {
		return nil, newRideError(http.StatusConflict, "", "You cancelled this ride earlier and cannot accept it again")
	}
	if ride.RiderID == driver.UserID {
		return nil, newRideError(http.StatusConflict, "", "You cannot accept your own ride booking")
	}
	// A ride with no explicit payment method is treated as cash (matches finance settlement).
	if ride.PaymentMethod == nil || strings.TrimSpace(*ride.PaymentMethod) == "" || isCashMethod(ride.PaymentMethod) {
		if err := s.ensureCashCapacity(ctx, driverID); err != nil {
			return nil, err
		}
	}

	// Verify vehicle type compatibility
	if driver.VehicleType != nil && !rideMatchesDriverVehicle(*driver.VehicleType, ride.VehicleType) {
		return nil, fmt.Errorf("your registered vehicle type (%s) cannot accept this %s ride", *driver.VehicleType, ride.VehicleType)
	}

	// Atomic compare-and-swap accept (race-condition safe)
	accepted, err := s.repo.AcceptRideAtomic(ctx, rideID, driverID)
	if err != nil {
		return nil, err
	}
	if !accepted {
		return nil, errors.New("sorry, this ride has already been accepted by another driver or cancelled")
	}

	// Mark driver busy
	_ = s.repo.UpdateDriverAvailability(ctx, driverID, false)

	// Notify passenger
	if s.producer != nil {
		driverName := "Your driver"
		if driver.User != nil && driver.User.FullName != "" {
			driverName = driver.User.FullName
		}
		go func(passengerID uuid.UUID, dName string) {
			_ = s.producer.Publish(context.Background(), events.TopicNotificationSend, passengerID.String(), events.NotificationPayload{
				UserID:  passengerID.String(),
				Title:   "Ride Confirmed!",
				Message: dName + " has accepted your ride and is on the way.",
				Type:    "RIDE_ACCEPTED",
				Channel: "push",
			})
		}(ride.RiderID, driverName)
	}

	updated, err := s.repo.GetRideTripByID(ctx, rideID)
	if err != nil || updated == nil {
		return nil, errors.New("failed to load ride")
	}
	return sanitizeRideForDriver(updated, true), nil
}

func (s *logisticsService) GetDriverRideHistory(ctx context.Context, driverID uuid.UUID, limit, offset int) ([]models.RideTrip, error) {
	trips, err := s.repo.GetDriverTrips(ctx, driverID, limit, offset)
	if err != nil {
		return nil, err
	}
	out := make([]models.RideTrip, 0, len(trips))
	for i := range trips {
		out = append(out, *sanitizeRideForDriver(&trips[i], true))
	}
	return out, nil
}

// ── Fare Calculation ────────────────────────────────────────────────

func (s *logisticsService) calculateRideFare(vehicleType string, distKm float64) RideFareEstimate {
	var baseFare, perKmFare int64
	var minFare int64
	switch vehicleType {
	case models.RideVehicleBike:
		baseFare, perKmFare, minFare = 3000, 1500, 4000
	case models.RideVehicleCar:
		baseFare, perKmFare, minFare = 7000, 2500, 10000
	case models.RideVehiclePremium:
		baseFare, perKmFare, minFare = 12000, 4000, 18000
	case models.RideVehicleShuttle:
		baseFare, perKmFare, minFare = 15000, 3500, 20000
	default:
		baseFare, perKmFare, minFare = 3000, 1500, 4000
	}

	if cfg, ok := s.ridePricing(vehicleType); ok {
		baseFare = cfg.BaseFare
		if cfg.PerKmRate > 0 {
			perKmFare = cfg.PerKmRate
		}
		if cfg.MinFare > 0 {
			minFare = cfg.MinFare
		} else {
			minFare = baseFare
		}
	}

	distanceFare := int64(distKm * float64(perKmFare))
	surgeMultiplier := s.liveSurgeMultiplier()

	// Dynamic peak surge is only applied if configured in pricing_configs (peak_multiplier > 1.0)
	if surgeMultiplier <= 1.0 {
		if peakCfg := s.peakMultiplier(); peakCfg > 1.0 {
			hour := time.Now().UTC().Add(6 * time.Hour).Hour()
			if (hour >= 8 && hour <= 10) || (hour >= 17 && hour <= 20) {
				surgeMultiplier = peakCfg
			}
		}
	}

	totalFare := int64(float64(baseFare+distanceFare) * surgeMultiplier)
	if totalFare < minFare {
		totalFare = minFare
	}

	return RideFareEstimate{
		BaseFare:        baseFare,
		DistanceFare:    distanceFare,
		SurgeMultiplier: surgeMultiplier,
		TotalFare:       totalFare,
	}
}
