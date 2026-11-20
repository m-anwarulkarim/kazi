package platform

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// Booking: POST /admin/dispatch/book-ride and /book-parcel. Fare, phone, coordinate and driver
// rules are shared with /dispatch/estimate and /dispatch/assign (see admin_dispatch_book_*.go).

var dispatchBookRidePayments = map[string]bool{"cash": true, "wallet": true, "bkash": true, "nagad": true, "card": true}

func (h *Handler) AdminManualBookRide(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req struct {
		CustomerPhone  string  `json:"customer_phone"`
		CustomerName   string  `json:"customer_name"`
		VehicleType    string  `json:"vehicle_type"`
		PickupAddress  string  `json:"pickup_address"`
		PickupLat      float64 `json:"pickup_lat"`
		PickupLng      float64 `json:"pickup_lng"`
		DropoffAddress string  `json:"dropoff_address"`
		DropoffLat     float64 `json:"dropoff_lat"`
		DropoffLng     float64 `json:"dropoff_lng"`
		PaymentMethod  string  `json:"payment_method"`
		DriverID       string  `json:"driver_id"`
		ForceOffline   bool    `json:"force_offline"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
		writeDispatchBookErr(w, dispatchBookErr(http.StatusBadRequest, "invalid_request", "Invalid request | অবৈধ রিকোয়েস্ট"))
		return
	}
	req.PickupAddress, req.DropoffAddress = strings.TrimSpace(req.PickupAddress), strings.TrimSpace(req.DropoffAddress)
	if req.PickupAddress == "" || req.DropoffAddress == "" {
		writeDispatchBookErr(w, dispatchBookErr(http.StatusBadRequest, "address_required",
			"Pickup and drop-off addresses are required | পিকআপ ও গন্তব্যের ঠিকানা আবশ্যক"))
		return
	}
	pay := strings.ToLower(strings.TrimSpace(req.PaymentMethod))
	if pay == "" {
		pay = "cash"
	}
	if !dispatchBookRidePayments[pay] {
		writeDispatchBookErr(w, dispatchBookErr(http.StatusBadRequest, "invalid_payment_method",
			"Payment method must be cash, wallet, bkash, nagad or card | পেমেন্ট মেথড cash, wallet, bkash, nagad বা card হতে হবে"))
		return
	}
	// Phone is validated up front so a bad number is a cheap 400.
	if _, _, ok := dispatchBookNormalizePhone(req.CustomerPhone); !ok {
		writeDispatchBookErr(w, dispatchBookErr(http.StatusBadRequest, "invalid_phone",
			"Enter the passenger's valid mobile number (e.g. 01712345678) | যাত্রীর সঠিক মোবাইল নম্বর দিন (যেমন 01712345678)"))
		return
	}
	est, be := h.dispatchBookComputeEstimate(ctx, dispatchBookEstimateInput{
		Type: "ride", VehicleType: req.VehicleType,
		PickupLat: req.PickupLat, PickupLng: req.PickupLng, DropoffLat: req.DropoffLat, DropoffLng: req.DropoffLng,
	})
	if be != nil {
		writeDispatchBookErr(w, be)
		return
	}

	id := uuid.New()
	startPin := generateParcel4DigitCode()
	status := "requested"
	var drv *dispatchBookDriver
	var cust *dispatchBookCustomer

	err := h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		if cust, err = dispatchBookResolveCustomer(tx, req.CustomerPhone, req.CustomerName); err != nil {
			return err
		}
		var active struct {
			ID uuid.UUID `gorm:"column:id"`
		}
		if res := tx.Raw(`SELECT id FROM ride_trips WHERE rider_id = ? AND status IN ('requested','accepted','driver_arriving','in_progress') LIMIT 1`, cust.ID).Scan(&active); res.Error != nil {
			return res.Error
		} else if res.RowsAffected > 0 {
			return dispatchBookActiveRideErr(cust.Name, active.ID)
		}
		if pay == "wallet" {
			var bal struct{ Balance int64 }
			res := tx.Raw(`SELECT balance FROM wallets WHERE user_id = ? AND is_active = true`, cust.ID).Scan(&bal)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 || bal.Balance < est.FarePaisa {
				return dispatchBookErr(http.StatusBadRequest, "insufficient_wallet",
					fmt.Sprintf("The passenger's wallet cannot cover the fare of BDT %d. Choose another payment method | যাত্রীর ওয়ালেটে ৳%d ভাড়ার মতো ব্যালেন্স নেই। অন্য পেমেন্ট মেথড বেছে নিন", est.FarePaisa/100, est.FarePaisa/100))
			}
		}
		var drvID *uuid.UUID
		if strings.TrimSpace(req.DriverID) != "" {
			if drv, err = dispatchBookLoadDriver(tx, req.DriverID, req.ForceOffline); err != nil {
				return err
			}
			drvID = &drv.ID
			status = "accepted"
		}
		meta, _ := json.Marshal(map[string]interface{}{
			"start_pin":         startPin,
			"booked_by_admin":   true,
			"booked_by_user":    middleware.GetUserID(r).String(),
			"customer_phone":    cust.Phone,
			"customer_name":     cust.Name,
			"distance_km":       est.DistanceKm,
			"estimated_minutes": est.DurationMin,
		})
		return tx.Exec(`
			INSERT INTO ride_trips (
				id, rider_id, driver_id, vehicle_type,
				pickup_location, pickup_address, dropoff_location, dropoff_address,
				distance_meters, duration_seconds, base_fare, surge_multiplier, total_fare,
				payment_method, status, accepted_at, metadata, created_at
			) VALUES (
				?, ?, ?, ?,
				ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?,
				ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?,
				?, ?, ?, ?, ?,
				?, ?, CASE WHEN ? = 'accepted' THEN now() ELSE NULL END, ?::jsonb, now()
			)`,
			id, cust.ID, drvID, est.VehicleType,
			req.PickupLng, req.PickupLat, req.PickupAddress,
			req.DropoffLng, req.DropoffLat, req.DropoffAddress,
			int(est.DistanceKm*1000), est.DurationMin*60, est.Breakdown.BasePaisa, est.Breakdown.SurgeFactor, est.FarePaisa,
			pay, status, status, string(meta),
		).Error
	})
	if err != nil {
		if dispatchBookIsUniqueViolation(err) && strings.Contains(err.Error(), "idx_ride_trips_one_active_per_rider") && cust != nil {
			err = dispatchBookActiveRideErr(cust.Name, uuid.Nil)
		}
		writeDispatchBookErr(w, dispatchBookAsErr("book ride", err))
		return
	}

	var drvPtr *uuid.UUID
	if drv != nil {
		drvPtr = &drv.ID
		h.sendDispatchNotification(ctx, drv.UserID, "ride_assigned",
			"নতুন রাইড বুকিং অ্যাসাইন হয়েছে | New Ride Assigned",
			fmt.Sprintf("পিকআপ: %s → গন্তব্য: %s | Pickup: %s → Drop-off: %s", req.PickupAddress, req.DropoffAddress, req.PickupAddress, req.DropoffAddress),
			map[string]interface{}{"entity_type": "ride", "entity_id": id.String(), "pickup_address": req.PickupAddress, "dropoff_address": req.DropoffAddress})
		h.syncDriverBusyStatus(ctx, drv.ID)
	}
	h.writeAudit(r, "admin.dispatch.book_ride", "ride", id.String(), map[string]interface{}{
		"ride_id": id, "vehicle_type": est.VehicleType, "driver_id": drvPtr, "total_fare": est.FarePaisa,
		"customer_id": cust.ID, "customer_registered": cust.Registered, "force_offline": req.ForceOffline,
	})
	response.Success(w, http.StatusCreated, "Ride booked | রাইড বুকিং সফল হয়েছে", map[string]interface{}{
		"id":           id,
		"status":       status,
		"start_pin":    startPin,
		"total_fare":   est.FarePaisa,
		"fare_bdt":     est.FareBDT,
		"distance_km":  est.DistanceKm,
		"duration_min": est.DurationMin,
		"vehicle_type": est.VehicleType,
		"driver_id":    drvPtr,
		"customer":     map[string]interface{}{"name": cust.Name, "phone": cust.Phone, "registered": cust.Registered},
	})
}

func dispatchBookActiveRideErr(name string, existing uuid.UUID) *dispatchBookError {
	extra := map[string]interface{}{}
	if existing != uuid.Nil {
		extra["existing_ride_id"] = existing.String()
	}
	if name == "" {
		name = "This passenger"
	}
	return dispatchBookErr(http.StatusConflict, "active_ride_exists",
		fmt.Sprintf("%s already has an active ride. Complete or cancel it before booking another | %s-এর ইতিমধ্যে একটি সক্রিয় রাইড আছে। নতুন বুকিংয়ের আগে সেটি সম্পন্ন বা বাতিল করুন", name, name), extra)
}

func (h *Handler) AdminManualBookParcel(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req struct {
		SenderName     string  `json:"sender_name"`
		SenderPhone    string  `json:"sender_phone"`
		PickupAddress  string  `json:"pickup_address"`
		PickupLat      float64 `json:"pickup_lat"`
		PickupLng      float64 `json:"pickup_lng"`
		ReceiverName   string  `json:"receiver_name"`
		ReceiverPhone  string  `json:"receiver_phone"`
		DropoffAddress string  `json:"dropoff_address"`
		DropoffLat     float64 `json:"dropoff_lat"`
		DropoffLng     float64 `json:"dropoff_lng"`
		ParcelCategory string  `json:"parcel_category"`
		WeightKg       float64 `json:"weight_kg"`
		CODAmountBDT   float64 `json:"cod_amount_bdt"`
		IsFragile      bool    `json:"is_fragile"`
		DriverID       string  `json:"driver_id"`
		Notes          string  `json:"notes"`
		ForceOffline   bool    `json:"force_offline"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
		writeDispatchBookErr(w, dispatchBookErr(http.StatusBadRequest, "invalid_request", "Invalid request | অবৈধ রিকোয়েস্ট"))
		return
	}
	req.PickupAddress, req.DropoffAddress = strings.TrimSpace(req.PickupAddress), strings.TrimSpace(req.DropoffAddress)
	if req.PickupAddress == "" || req.DropoffAddress == "" {
		writeDispatchBookErr(w, dispatchBookErr(http.StatusBadRequest, "address_required",
			"Pickup and drop-off addresses are required | পিকআপ ও ড্রপ-অফ ঠিকানা আবশ্যক"))
		return
	}
	req.ReceiverName = strings.TrimSpace(req.ReceiverName)
	if req.ReceiverName == "" {
		writeDispatchBookErr(w, dispatchBookErr(http.StatusBadRequest, "receiver_required",
			"Receiver name and phone are required | প্রাপকের নাম ও ফোন নম্বর আবশ্যক"))
		return
	}
	receiverPhone, _, ok := dispatchBookNormalizePhone(req.ReceiverPhone)
	if !ok {
		writeDispatchBookErr(w, dispatchBookErr(http.StatusBadRequest, "invalid_phone",
			"Enter a valid receiver mobile number (e.g. 01712345678) | প্রাপকের সঠিক মোবাইল নম্বর দিন (যেমন 01712345678)"))
		return
	}
	if _, _, ok := dispatchBookNormalizePhone(req.SenderPhone); !ok {
		writeDispatchBookErr(w, dispatchBookErr(http.StatusBadRequest, "invalid_phone",
			"Enter the sender's valid mobile number (e.g. 01712345678) | প্রেরকের সঠিক মোবাইল নম্বর দিন (যেমন 01712345678)"))
		return
	}
	if req.WeightKg <= 0 {
		req.WeightKg = 1.0
	}
	req.ParcelCategory = strings.TrimSpace(req.ParcelCategory)
	if req.ParcelCategory == "" {
		req.ParcelCategory = "document"
	}
	est, be := h.dispatchBookComputeEstimate(ctx, dispatchBookEstimateInput{
		Type: "parcel", PickupLat: req.PickupLat, PickupLng: req.PickupLng,
		DropoffLat: req.DropoffLat, DropoffLng: req.DropoffLng, WeightKg: req.WeightKg, IsFragile: req.IsFragile,
	})
	if be != nil {
		writeDispatchBookErr(w, be)
		return
	}
	codPaisa := int64(0)
	if req.CODAmountBDT > 0 {
		codPaisa = int64(req.CODAmountBDT*100 + 0.5)
	}

	id := uuid.New()
	pickupPin := generateParcel4DigitCode()
	deliveryOTP := generateParcel4DigitCode()
	status := "placed"
	var drv *dispatchBookDriver
	var cust *dispatchBookCustomer
	code := ""

	err := h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		if cust, err = dispatchBookResolveCustomer(tx, req.SenderPhone, req.SenderName); err != nil {
			return err
		}
		var drvID *uuid.UUID
		if strings.TrimSpace(req.DriverID) != "" {
			if drv, err = dispatchBookLoadDriver(tx, req.DriverID, req.ForceOffline); err != nil {
				return err
			}
			drvID = &drv.ID
			status = "rider_assigned"
		}
		senderName := strings.TrimSpace(req.SenderName)
		if senderName == "" {
			senderName = cust.Name
		}
		// Tracking codes are random; a collision (practically impossible) is retried.
		for attempt := 0; attempt < 6; attempt++ {
			code = dispatchBookTrackingCode()
			res := tx.Exec(`
				INSERT INTO parcel_orders (
					id, tracking_code, user_id, driver_id, booked_by_role,
					sender_name, sender_phone, pickup_address, pickup_lat, pickup_lng,
					receiver_name, receiver_phone, dropoff_address, dropoff_lat, dropoff_lng,
					parcel_category, weight_kg, is_fragile, delivery_fee, cod_amount,
					payment_method, status, accepted_at, notes, pickup_pin, delivery_otp, created_at, updated_at
				) VALUES (
					?, ?, ?, ?, 'admin',
					?, ?, ?, ?, ?,
					?, ?, ?, ?, ?,
					?, ?, ?, ?, ?,
					'cod', ?, CASE WHEN ? = 'rider_assigned' THEN now() ELSE NULL END, ?, ?, ?, now(), now()
				) ON CONFLICT (tracking_code) DO NOTHING`,
				id, code, cust.ID, drvID,
				senderName, cust.Phone, req.PickupAddress, req.PickupLat, req.PickupLng,
				req.ReceiverName, receiverPhone, req.DropoffAddress, req.DropoffLat, req.DropoffLng,
				req.ParcelCategory, req.WeightKg, req.IsFragile, est.FarePaisa, codPaisa,
				status, status, req.Notes, pickupPin, deliveryOTP)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 1 {
				return nil
			}
		}
		return fmt.Errorf("could not allocate a unique tracking code")
	})
	if err != nil {
		writeDispatchBookErr(w, dispatchBookAsErr("book parcel", err))
		return
	}

	var drvPtr *uuid.UUID
	if drv != nil {
		drvPtr = &drv.ID
		h.syncDriverBusyStatus(ctx, drv.ID)
		h.sendDispatchNotification(ctx, drv.UserID, "parcel_assigned",
			"নতুন পার্সেল বুকিং অ্যাসাইন হয়েছে | New Parcel Assigned",
			fmt.Sprintf("পার্সেল %s: %s → %s | Parcel %s: %s → %s", code, req.PickupAddress, req.DropoffAddress, code, req.PickupAddress, req.DropoffAddress),
			map[string]interface{}{"entity_type": "parcel", "entity_id": id.String(), "tracking_code": code})
	}
	h.writeAudit(r, "admin.dispatch.book_parcel", "parcel", id.String(), map[string]interface{}{
		"parcel_id": id, "tracking_code": code, "driver_id": drvPtr, "delivery_fee": est.FarePaisa,
		"customer_id": cust.ID, "customer_registered": cust.Registered, "force_offline": req.ForceOffline,
	})
	response.Success(w, http.StatusCreated, "Parcel booked | পার্সেল বুকিং সফল হয়েছে", map[string]interface{}{
		"id":            id,
		"tracking_code": code,
		"status":        status,
		"delivery_fee":  est.FareBDT,
		"fare_bdt":      est.FareBDT,
		"fare_paisa":    est.FarePaisa,
		"distance_km":   est.DistanceKm,
		"pickup_pin":    pickupPin,
		"delivery_otp":  deliveryOTP,
		"driver_id":     drvPtr,
		"customer":      map[string]interface{}{"name": cust.Name, "phone": cust.Phone, "registered": cust.Registered},
	})
}
