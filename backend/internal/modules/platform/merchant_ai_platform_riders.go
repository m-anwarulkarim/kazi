package platform

import (
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// ── Phase 3: Merchant On-Demand Rider Booking & Order Rider Dispatch ──
// Rider selection, row locking, capacity rules and notifications are shared with the admin dispatch
// core (admin_dispatch_core*.go); this file only adds the merchant-facing wrappers.

const (
	merchantFixNearbyRadiusKm = 15.0 // riders further than this from the store are not "nearby"
	merchantFixNearbyMax      = 10   // riders listed in the nearby-riders response
)

func merchantFixLog(op string, err error) { log.Printf("[merchant] %s: %v", op, err) }

// merchantFixTrackingCode is a seam so tests can force tracking-code collisions. Production uses the
// shared crypto-random generator of admin booking with the merchant prefix (KZM-XXXXXXXX).
var merchantFixTrackingCode = func() string {
	return "KZM-" + strings.TrimPrefix(dispatchBookTrackingCode(), "KZA-")
}

// merchantFixRound05 rounds a distance to the nearest 0.5 km so individual riders cannot be located.
func merchantFixRound05(km float64) float64 { return math.Round(km*2) / 2 }

// ── GET /restaurants/my/nearby-riders ───────────────────────────────

func (h *Handler) MerchantNearbyRiders(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleCashier, merchantFixRoleKitchen, merchantFixRoleAdmin) {
		return
	}

	var shop struct {
		Lat *float64 `gorm:"column:lat"`
		Lng *float64 `gorm:"column:lng"`
	}
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT ST_Y(location::geometry) AS lat, ST_X(location::geometry) AS lng
		FROM merchants WHERE id = ? AND location IS NOT NULL LIMIT 1`, acc.MerchantID).Scan(&shop).Error; err != nil {
		merchantFixInternal(w, "nearby-riders shop", err)
		return
	}

	type rider struct {
		ID          uuid.UUID `gorm:"column:id"`
		Status      string    `gorm:"column:status"`
		VehicleType string    `gorm:"column:vehicle_type"`
		FullName    string    `gorm:"column:full_name"`
		DistanceKm  float64   `gorm:"column:distance_km"`
	}
	var rows []rider
	if shop.Lat != nil && shop.Lng != nil && isValidBangladeshCoord(*shop.Lat, *shop.Lng) {
		// Only verified riders with a fresh GPS fix
		if err := h.db.WithContext(r.Context()).Raw(fmt.Sprintf(`
			SELECT id, status, vehicle_type, full_name, distance_km FROM (
				SELECT d.id AS id, d.status AS status, COALESCE(NULLIF(d.vehicle_type, ''), 'bike') AS vehicle_type,
				       COALESCE(u.full_name, 'Rider') AS full_name,
				       ST_Distance(d.current_location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0 AS distance_km
				FROM drivers d
				LEFT JOIN users u ON u.id = d.user_id
				WHERE d.deleted_at IS NULL AND d.is_verified = true AND d.status IN ('online','busy')
				  AND d.current_location IS NOT NULL
				  AND d.last_location_update > now() - interval '%d minutes'
			) x
			WHERE distance_km <= ?
			ORDER BY distance_km ASC
			LIMIT 200`, dispatchCoreFreshLocation), *shop.Lng, *shop.Lat, merchantFixNearbyRadiusKm).Scan(&rows).Error; err != nil {
			merchantFixInternal(w, "nearby-riders", err)
			return
		}
	}

	online, busy := 0, 0
	var nearest *float64
	list := make([]map[string]interface{}, 0, merchantFixNearbyMax)
	for _, rd := range rows {
		switch rd.Status {
		case "online":
			online++
		case "busy":
			busy++
		}
		d := merchantFixRound05(rd.DistanceKm)
		if nearest == nil {
			nearest = &d
		}
		if len(list) < merchantFixNearbyMax {
			name := "Rider"
			if rd.FullName != "" {
				parts := strings.Fields(rd.FullName)
				if len(parts) > 0 {
					name = parts[0]
				}
			}
			list = append(list, map[string]interface{}{
				"id":           rd.ID.String(),
				"name":         name,
				"distance_km":  d,
				"vehicle_type": rd.VehicleType,
				"status":       rd.Status,
			})
		}
	}
	var etaMin interface{}
	if nearest != nil {
		// ~20 km/h average city speed plus 3 minutes to get going.
		etaMin = int(math.Ceil(*nearest*3.0)) + 3
	}
	var nearestOut interface{}
	if nearest != nil {
		nearestOut = *nearest
	}
	response.Success(w, http.StatusOK, "Nearby riders", map[string]interface{}{
		"online_count":        online,
		"busy_count":          busy,
		"total_active_count":  online + busy,
		"nearest_distance_km": nearestOut,
		"eta_minutes":         etaMin,
		"riders":              list,
	})
}

// ── GET /restaurants/my/rider-requests ──────────────────────────────

func (h *Handler) ListMerchantRiderRequests(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleCashier, merchantFixRoleAdmin) {
		return
	}
	uid := middleware.GetUserID(r)

	var rows []map[string]interface{}
	if err := h.db.WithContext(r.Context()).
		Raw(parcelSelectWithDriverSQL+` WHERE p.merchant_id = ? OR (p.user_id = ? AND p.booked_by_role = 'merchant') ORDER BY p.created_at DESC LIMIT 50`, acc.MerchantID, uid).
		Scan(&rows).Error; err != nil {
		merchantFixInternal(w, "rider-requests", err)
		return
	}
	if rows == nil {
		rows = []map[string]interface{}{}
	}
	for _, row := range rows {
		delete(row, "driver_phone") // riders' phone numbers are never shown to merchants
		delete(row, "driver_lat")   // nor their live GPS
		delete(row, "driver_lng")
	}
	response.Success(w, http.StatusOK, "Rider requests", rows)
}

// ── POST /restaurants/my/book-rider ─────────────────────────────────

var merchantFixParcelPayments = map[string]bool{"cod": true, "prepaid": true, "cash": true, "wallet": true, "bkash": true, "nagad": true, "card": true}

func (h *Handler) MerchantBookRider(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req struct {
		MerchantID        string     `json:"merchant_id"` // admins only
		SenderName        string     `json:"sender_name"`
		SenderPhone       string     `json:"sender_phone"`
		PickupAddress     string     `json:"pickup_address"`
		PickupLat         *float64   `json:"pickup_lat"`
		PickupLng         *float64   `json:"pickup_lng"`
		ReceiverName      string     `json:"receiver_name"`
		ReceiverPhone     string     `json:"receiver_phone"`
		DropoffAddress    string     `json:"dropoff_address"`
		DropoffLat        *float64   `json:"dropoff_lat"`
		DropoffLng        *float64   `json:"dropoff_lng"`
		ParcelCategory    string     `json:"parcel_category"`
		WeightKg          float64    `json:"weight_kg"`
		IsFragile         bool       `json:"is_fragile"`
		CODAmountBDT      float64    `json:"cod_amount_bdt"`
		PaymentMethod     string     `json:"payment_method"`
		Notes             string     `json:"notes"`
		PreferredDriverID string     `json:"preferred_driver_id"`
		VehicleType       string     `json:"vehicle_type"`
		ScheduledAt       *time.Time `json:"scheduled_at"`
	}
	if !dispatchCoreDecode(w, r, &req) {
		return
	}
	acc := h.merchantFixAccessFor(r, req.MerchantID)
	// Booking a paid parcel rider spends money: kitchen staff may not.
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleCashier, merchantFixRoleAdmin) {
		return
	}
	mid := acc.MerchantID
	uid := middleware.GetUserID(r)

	req.ReceiverName = strings.TrimSpace(req.ReceiverName)
	req.DropoffAddress = strings.TrimSpace(req.DropoffAddress)
	if req.ReceiverName == "" || req.DropoffAddress == "" {
		merchantFixFail(w, http.StatusBadRequest, "receiver_required",
			"Customer name and delivery address are required", "কাস্টমারের নাম ও ডেলিভারি ঠিকানা আবশ্যক")
		return
	}
	receiverPhone, _, ok := dispatchBookNormalizePhone(req.ReceiverPhone)
	if !ok {
		merchantFixFail(w, http.StatusBadRequest, "invalid_phone",
			"Enter a valid 11-digit Bangladeshi mobile number (e.g. 017XXXXXXXX)", "সঠিক ১১-ডিজিটের বাংলাদেশি ফোন নম্বর দিন (যেমন: 017XXXXXXXX)")
		return
	}
	pay := strings.ToLower(strings.TrimSpace(req.PaymentMethod))
	if pay == "" {
		pay = "cod"
	}
	if !merchantFixParcelPayments[pay] {
		merchantFixFail(w, http.StatusBadRequest, "invalid_payment_method",
			"Unsupported payment method", "পেমেন্ট মেথড সমর্থিত নয়")
		return
	}
	if math.IsNaN(req.CODAmountBDT) || math.IsInf(req.CODAmountBDT, 0) || req.CODAmountBDT > 10_000_000 {
		merchantFixFail(w, http.StatusBadRequest, "invalid_cod", "Invalid cash-on-delivery amount", "ক্যাশ অন ডেলিভারির পরিমাণ সঠিক নয়")
		return
	}

	// The store profile supplies pickup defaults.
	var shop struct {
		BusinessName string   `gorm:"column:business_name"`
		Phone        string   `gorm:"column:phone"`
		FullAddress  string   `gorm:"column:full_address"`
		Lat          *float64 `gorm:"column:lat"`
		Lng          *float64 `gorm:"column:lng"`
	}
	if err := h.db.WithContext(ctx).Raw(`
		SELECT COALESCE(business_name, '') AS business_name, COALESCE(phone, '') AS phone,
		       COALESCE(full_address, '') AS full_address,
		       ST_Y(location::geometry) AS lat, ST_X(location::geometry) AS lng
		FROM merchants WHERE id = ? LIMIT 1`, mid).Scan(&shop).Error; err != nil {
		merchantFixInternal(w, "book-rider shop", err)
		return
	}

	senderName := strings.TrimSpace(req.SenderName)
	if senderName == "" {
		senderName = strings.TrimSpace(shop.BusinessName)
	}
	if senderName == "" {
		senderName = "KAZI Merchant"
	}
	senderPhone := strings.TrimSpace(req.SenderPhone)
	if senderPhone != "" {
		canon, _, okp := dispatchBookNormalizePhone(senderPhone)
		if !okp {
			merchantFixFail(w, http.StatusBadRequest, "invalid_phone",
				"Enter a valid sender mobile number (e.g. 017XXXXXXXX)", "প্রেরকের সঠিক মোবাইল নম্বর দিন (যেমন: 017XXXXXXXX)")
			return
		}
		senderPhone = canon
	} else {
		senderPhone = strings.TrimSpace(shop.Phone)
		if canon, _, okp := dispatchBookNormalizePhone(senderPhone); okp {
			senderPhone = canon
		}
		if senderPhone == "" {
			merchantFixFail(w, http.StatusBadRequest, "invalid_phone",
				"Enter a sender mobile number", "প্রেরকের মোবাইল নম্বর দিন")
			return
		}
	}
	pickupAddr := strings.TrimSpace(req.PickupAddress)
	if pickupAddr == "" {
		pickupAddr = strings.TrimSpace(shop.FullAddress)
	}
	if pickupAddr == "" {
		merchantFixFail(w, http.StatusBadRequest, "address_required",
			"Pickup address is required (or set your store address)", "Pickup ঠিকানা আবশ্যক (অথবা স্টোরের ঠিকানা সেট করুন)")
		return
	}

	// Coordinates: never default to a hard-coded city point. Pickup may fall back to the store
	// location only when the store really has one.
	var pickupLat, pickupLng float64
	if merchantFixHasPoint(req.PickupLat, req.PickupLng) {
		pickupLat, pickupLng = *req.PickupLat, *req.PickupLng
	} else if shop.Lat != nil && shop.Lng != nil {
		pickupLat, pickupLng = *shop.Lat, *shop.Lng
	} else {
		merchantFixFail(w, http.StatusBadRequest, "invalid_coordinates",
			"Pick the pickup location on the map (your store has no saved location)", "ম্যাপে Pickup লোকেশন বাছাই করুন (আপনার স্টোরের লোকেশন সেভ করা নেই)")
		return
	}
	if !merchantFixHasPoint(req.DropoffLat, req.DropoffLng) {
		merchantFixFail(w, http.StatusBadRequest, "invalid_coordinates",
			"Pick the customer's delivery location on the map", "ম্যাপে কাস্টমারের ডেলিভারি লোকেশন বাছাই করুন")
		return
	}
	if req.WeightKg <= 0 {
		req.WeightKg = 1.0
	}
	category := strings.TrimSpace(req.ParcelCategory)
	if category == "" {
		category = "food"
	}
	if rs := []rune(category); len(rs) > 50 {
		category = string(rs[:50])
	}
	notes := strings.TrimSpace(req.Notes)
	if rs := []rune(notes); len(rs) > 500 {
		notes = string(rs[:500])
	}

	// Scheduled pickup: held back from the rider pool until shortly before the requested time.
	var scheduledAt *time.Time
	if req.ScheduledAt != nil {
		now := time.Now()
		lead, horizon := deliveryScheduleMinLead, deliveryScheduleMaxAhead
		if req.ScheduledAt.Before(now.Add(lead)) || req.ScheduledAt.After(now.Add(horizon)) {
			merchantFixFail(w, http.StatusBadRequest, "invalid_schedule",
				fmt.Sprintf("Schedule a pickup between %d minutes and %d days from now", int(lead.Minutes()), int(horizon.Hours()/24)),
				fmt.Sprintf("পিকআপ এখন থেকে %d মিনিট থেকে %d দিনের মধ্যে শিডিউল করুন", int(lead.Minutes()), int(horizon.Hours()/24)))
			return
		}
		t := req.ScheduledAt.UTC()
		scheduledAt = &t
	}

	// One fare function for admin estimate, admin booking and merchant booking.
	est, be := h.dispatchBookComputeEstimate(ctx, dispatchBookEstimateInput{
		Type: "parcel", PickupLat: pickupLat, PickupLng: pickupLng,
		DropoffLat: *req.DropoffLat, DropoffLng: *req.DropoffLng, WeightKg: req.WeightKg, IsFragile: req.IsFragile,
		VehicleType: req.VehicleType,
	})
	if be != nil {
		writeDispatchBookErr(w, be)
		return
	}
	codPaisa := int64(0)
	if req.CODAmountBDT > 0 && pay != "prepaid" {
		codPaisa = int64(math.Round(req.CODAmountBDT * 100))
	}

	id := uuid.New()
	pickupPin := generateParcel4DigitCode()
	deliveryOTP := generateParcel4DigitCode()
	code := ""
	var assigned *dispatchCoreAutoResult

	err := h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		assigned = nil
		inserted := false
		for attempt := 0; attempt < 8 && !inserted; attempt++ {
			code = merchantFixTrackingCode()
			res := tx.Exec(`
				INSERT INTO parcel_orders (
					id, tracking_code, user_id, merchant_id, driver_id, booked_by_role,
					sender_name, sender_phone, pickup_address, pickup_lat, pickup_lng,
					receiver_name, receiver_phone, dropoff_address, dropoff_lat, dropoff_lng,
					parcel_category, weight_kg, is_fragile, delivery_fee, cod_amount,
					payment_method, status, notes, pickup_pin, delivery_otp, vehicle_type, scheduled_at, created_at, updated_at
				) VALUES (
					?, ?, ?, ?, NULL, 'merchant',
					?, ?, ?, ?, ?,
					?, ?, ?, ?, ?,
					?, ?, ?, ?, ?,
					?, 'placed', ?, ?, ?, ?, ?, now(), now()
				) ON CONFLICT (tracking_code) DO NOTHING`,
				id, code, uid, mid,
				senderName, senderPhone, pickupAddr, pickupLat, pickupLng,
				req.ReceiverName, receiverPhone, req.DropoffAddress, *req.DropoffLat, *req.DropoffLng,
				category, req.WeightKg, req.IsFragile, est.FarePaisa, codPaisa,
				pay, notes, pickupPin, deliveryOTP, est.VehicleType, scheduledAt)
			if res.Error != nil {
				return res.Error
			}
			inserted = res.RowsAffected == 1
		}
		if !inserted {
			return errors.New("could not allocate a unique tracking code")
		}

		if scheduledAt != nil {
			return nil // released to the rider pool by ReleaseDueScheduledParcels
		}

		// If merchant specified a preferred rider, attempt direct assign first
		var prefID uuid.UUID
		if strings.TrimSpace(req.PreferredDriverID) != "" {
			prefID, _ = uuid.Parse(strings.TrimSpace(req.PreferredDriverID))
		}
		if prefID != uuid.Nil {
			res, asErr := dispatchCoreAssignTx(tx, "parcel", id, prefID, dispatchCoreAssignOpts{ForceOffline: false})
			if asErr == nil && res != nil {
				assigned = &dispatchCoreAutoResult{
					Entity: res.Entity,
					Driver: res.Driver,
				}
			}
		}

		// Fallback to atomic nearest-rider pick (FOR UPDATE SKIP LOCKED) on the freshly inserted parcel row.
		if assigned == nil {
			a, aerr := dispatchCoreAutoAssignTx(tx, "parcel", id)
			if aerr != nil {
				var ce *dispatchCoreError
				if errors.As(aerr, &ce) && ce.Code == "no_driver_available" {
					return nil // booked and waiting for a rider
				}
				return aerr
			}
			assigned = a
		}
		return nil
	})
	if err != nil {
		var ce *dispatchCoreError
		if errors.As(err, &ce) {
			dispatchCoreFail(w, "merchant book-rider", err)
			return
		}
		merchantFixInternal(w, "book-rider", err)
		return
	}

	status := "placed"
	var driverOut interface{}
	if assigned != nil {
		status = "rider_assigned"
		drv := assigned.Driver
		driverOut = merchantFixDriverPublic(drv.FullName, drv.VehicleType, drv.VehicleNumber)
		h.syncDriverBusyStatus(ctx, drv.ID)
		h.sendDispatchNotification(ctx, drv.UserID, "parcel_assigned",
			dispatchCoreBi("New on-demand pickup", "নতুন অন-ডিমান্ড Pickup"),
			dispatchCoreBi(
				fmt.Sprintf("Parcel from %s to %s. Tracking #%s, pickup PIN %s.", senderName, req.DropoffAddress, code, pickupPin),
				fmt.Sprintf("স্টোর %s থেকে পার্সেল ডেলিভারি (Destination: %s)। ট্র্যাকিং #%s · Pickup PIN: %s", senderName, req.DropoffAddress, code, pickupPin)),
			map[string]interface{}{
				"entity_type": "parcel", "entity_id": id.String(), "tracking_code": code, "pickup_pin": pickupPin,
				"pickup_address": pickupAddr, "dropoff_address": req.DropoffAddress,
			})
		// The merchant is told who is coming, never the rider's phone number.
		h.sendDispatchNotification(ctx, uid, "parcel_update",
			dispatchCoreBi("Rider confirmed", "রাইডার নিশ্চিত হয়েছে"),
			dispatchCoreBi(
				fmt.Sprintf("%s is on the way to pick up #%s.", drv.FullName, code),
				fmt.Sprintf("আপনার ট্র্যাকিং #%s-এর জন্য %s Pickupে আসছেন।", code, drv.FullName)),
			map[string]interface{}{"entity_type": "parcel", "entity_id": id.String(), "driver_name": drv.FullName})
	}
	h.writeAudit(r, "merchant.book_rider", "parcel", id.String(), map[string]interface{}{
		"parcel_id": id, "merchant_id": mid, "tracking_code": code, "delivery_fee": est.FarePaisa,
		"status": status, "driver_id": merchantFixDriverID(assigned),
	})

	var onlineCount int64
	_ = h.db.WithContext(ctx).Raw(fmt.Sprintf(`SELECT COUNT(*) FROM drivers WHERE status IN ('online','busy') AND deleted_at IS NULL AND is_verified = true
		AND current_location IS NOT NULL AND last_location_update > now() - interval '%d minutes'`, dispatchCoreFreshLocation)).Scan(&onlineCount)

	msg := dispatchCoreBi("Rider request sent. We are finding the nearest rider.", "রাইডার রিকোয়েস্ট পাঠানো হয়েছে। কাছের রাইডার খোঁজা হচ্ছে।")
	if scheduledAt != nil {
		msg = dispatchCoreBi("Delivery scheduled. A rider is assigned shortly before pickup.", "ডেলিভারি শিডিউল হয়েছে। পিকআপের একটু আগে রাইডার নির্ধারিত হবে।")
	}
	if assigned != nil {
		msg = dispatchCoreBi(
			fmt.Sprintf("Rider %s is confirmed for pickup!", assigned.Driver.FullName),
			fmt.Sprintf("রাইডার %s Pickupের জন্য নিশ্চিত হয়েছেন!", assigned.Driver.FullName))
	}
	response.Success(w, http.StatusCreated, msg, map[string]interface{}{
		"id":                    id,
		"tracking_code":         code,
		"merchant_id":           mid,
		"booked_by_role":        "merchant",
		"delivery_fee":          est.FarePaisa,
		"delivery_fee_bdt":      est.FareBDT,
		"cod_amount":            codPaisa,
		"distance_km":           est.DistanceKm,
		"pickup_pin":            pickupPin,
		"delivery_otp":          deliveryOTP,
		"status":                status,
		"vehicle_type":          est.VehicleType,
		"scheduled_at":          scheduledAt,
		"assigned":              assigned != nil,
		"driver":                driverOut,
		"nearby_drivers_online": onlineCount,
	})
}

func merchantFixHasPoint(lat, lng *float64) bool {
	if lat == nil || lng == nil {
		return false
	}
	return !(*lat == 0 && *lng == 0)
}

// merchantFixDriverPublic is the only rider data a merchant ever receives: no phone, no id, no GPS.
func merchantFixDriverPublic(name, vehicleType, vehicleNumber string) map[string]interface{} {
	return map[string]interface{}{"full_name": name, "vehicle_type": vehicleType, "vehicle_number": vehicleNumber}
}

func merchantFixDriverID(a *dispatchCoreAutoResult) interface{} {
	if a == nil || a.Driver == nil {
		return nil
	}
	return a.Driver.ID
}
