package platform

import (
	"net/http"

	"github.com/kazi/delivery-platform/internal/shared/response"
)

// ── POST /restaurants/my/book-rider/estimate ────────────────────────
// Shows the delivery fee BEFORE the merchant books. It uses the very same fare function as
// MerchantBookRider (dispatchBookComputeEstimate), the same pickup fallback (the saved store
// location) and the same input rules, so the estimate always equals the fee that gets booked.
// It is read-only: nothing is inserted and no rider is notified.
// Allowed roles are the same as for booking (kitchen staff cannot spend money).

func (h *Handler) MerchantEstimateRider(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req struct {
		MerchantID  string   `json:"merchant_id"` // admins only
		PickupLat   *float64 `json:"pickup_lat"`
		PickupLng   *float64 `json:"pickup_lng"`
		DropoffLat  *float64 `json:"dropoff_lat"`
		DropoffLng  *float64 `json:"dropoff_lng"`
		WeightKg    float64  `json:"weight_kg"`
		IsFragile   bool     `json:"is_fragile"`
		VehicleType string   `json:"vehicle_type"`
	}
	if !dispatchCoreDecode(w, r, &req) {
		return
	}
	acc := h.merchantFixAccessFor(r, req.MerchantID)
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleCashier, merchantFixRoleAdmin) {
		return
	}

	var shop struct {
		Lat *float64 `gorm:"column:lat"`
		Lng *float64 `gorm:"column:lng"`
	}
	if err := h.db.WithContext(ctx).Raw(`
		SELECT ST_Y(location::geometry) AS lat, ST_X(location::geometry) AS lng
		FROM merchants WHERE id = ? LIMIT 1`, acc.MerchantID).Scan(&shop).Error; err != nil {
		merchantFixInternal(w, "book-rider estimate shop", err)
		return
	}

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

	est, be := h.dispatchBookComputeEstimate(ctx, dispatchBookEstimateInput{
		Type: "parcel", PickupLat: pickupLat, PickupLng: pickupLng,
		DropoffLat: *req.DropoffLat, DropoffLng: *req.DropoffLng, WeightKg: req.WeightKg, IsFragile: req.IsFragile, VehicleType: req.VehicleType,
	})
	if be != nil {
		writeDispatchBookErr(w, be)
		return
	}

	response.Success(w, http.StatusOK, "Delivery fee estimate", map[string]interface{}{
		"delivery_fee":     est.FarePaisa,
		"delivery_fee_bdt": est.FareBDT,
		"distance_km":      est.DistanceKm,
		"duration_min":     est.DurationMin,
		"vehicle_type":     est.VehicleType,
	})
}
