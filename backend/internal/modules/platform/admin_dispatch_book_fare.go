package platform

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/kazi/delivery-platform/internal/shared/response"
)

// dispatchBookEstimateInput is the shared input of the fare estimate and both booking endpoints.
type dispatchBookEstimateInput struct {
	Type        string  `json:"type"` // ride | parcel
	VehicleType string  `json:"vehicle_type"`
	PickupLat   float64 `json:"pickup_lat"`
	PickupLng   float64 `json:"pickup_lng"`
	DropoffLat  float64 `json:"dropoff_lat"`
	DropoffLng  float64 `json:"dropoff_lng"`
	WeightKg    float64 `json:"weight_kg"`
	IsFragile   bool    `json:"is_fragile"`
}

type dispatchBookBreakdown struct {
	BasePaisa      int64   `json:"base_paisa"`
	DistancePaisa  int64   `json:"distance_paisa"`
	TimePaisa      int64   `json:"time_paisa"`
	WeightPaisa    int64   `json:"weight_paisa"`
	FragilePaisa   int64   `json:"fragile_paisa"`
	SurgePaisa     int64   `json:"surge_paisa"`
	SurgeFactor    float64 `json:"surge_multiplier"`
	MinFareApplied bool    `json:"min_fare_applied"`
}

type dispatchBookEstimate struct {
	DistanceKm  float64               `json:"distance_km"`
	DurationMin int                   `json:"duration_min"`
	FarePaisa   int64                 `json:"fare_paisa"`
	FareBDT     float64               `json:"fare_bdt"`
	Breakdown   dispatchBookBreakdown `json:"breakdown"`

	// Booking-only details (not part of the JSON contract).
	VehicleType string `json:"-"`
}

var dispatchBookRideVehicles = map[string]bool{"bike": true, "car": true, "premium": true, "shuttle": true}

// Same last-resort defaults the customer app uses when pricing_configs has no active row.
var dispatchBookRideDefaults = map[string][3]int64{ // base, per_km, min
	"bike":    {3000, 1500, 4000},
	"car":     {7000, 2500, 10000},
	"premium": {12000, 4000, 18000},
	"shuttle": {15000, 3500, 20000},
}

func (h *Handler) dispatchBookRidePricing(ctx context.Context, vehicle string) (base, perKm, minFare int64) {
	d := dispatchBookRideDefaults[vehicle]
	base, perKm, minFare = d[0], d[1], d[2]
	var cfg struct {
		BaseFare  int64
		PerKmRate int64
		MinFare   int64
	}
	cfgType := "ride_" + vehicle
	if err := h.db.WithContext(ctx).Raw(`
		SELECT base_fare, per_km_rate, min_fare
		FROM pricing_configs
		WHERE (config_type = ? OR config_type = 'ride') AND is_active = true
		ORDER BY CASE WHEN config_type = ? THEN 0 ELSE 1 END, (zone_id IS NULL) DESC, created_at DESC
		LIMIT 1`, cfgType, cfgType).Scan(&cfg).Error; err == nil && cfg.BaseFare > 0 {
		base = cfg.BaseFare
		if cfg.PerKmRate > 0 {
			perKm = cfg.PerKmRate
		}
		if cfg.MinFare > 0 {
			minFare = cfg.MinFare
		} else {
			minFare = base
		}
	}
	return
}

// dispatchBookSurge mirrors the customer app: live surge zone first, otherwise the configured peak
// multiplier during Dhaka peak hours.
func (h *Handler) dispatchBookSurge(ctx context.Context) float64 {
	var v float64
	err := h.db.WithContext(ctx).Raw(`
		SELECT COALESCE(MAX(COALESCE(surge_multiplier, multiplier)::float8), 1.0)
		FROM surge_zones
		WHERE is_active = true
		  AND (starts_at IS NULL OR starts_at <= now())
		  AND (ends_at IS NULL OR ends_at >= now())`).Scan(&v).Error
	if err != nil || v < 1.0 {
		v = 1.0
	}
	if v > 1.0 {
		return v
	}
	var peak float64
	if err := h.db.WithContext(ctx).Raw(`
		SELECT COALESCE(MAX(peak_multiplier::float8), 1.0)
		FROM pricing_configs WHERE config_type LIKE 'ride%' AND is_active = true`).Scan(&peak).Error; err == nil && peak > 1.0 {
		hour := time.Now().UTC().Add(6 * time.Hour).Hour()
		if (hour >= 8 && hour <= 10) || (hour >= 17 && hour <= 20) {
			return peak
		}
	}
	return 1.0
}

// dispatchBookComputeEstimate is THE fare function: the estimate endpoint and both booking
// endpoints call it, so the quoted fare always equals the booked fare. Ride fares follow the
// customer app: (base + per_km x km) x surge, floored at the minimum fare, all from pricing_configs.
func (h *Handler) dispatchBookComputeEstimate(ctx context.Context, in dispatchBookEstimateInput) (*dispatchBookEstimate, *dispatchBookError) {
	if !dispatchBookValidCoords(in.PickupLat, in.PickupLng) || !dispatchBookValidCoords(in.DropoffLat, in.DropoffLng) {
		return nil, dispatchBookErr(http.StatusBadRequest, "invalid_coordinates",
			"Pickup and drop-off must be valid locations inside Bangladesh")
	}
	distKm := math.Round(parcelHaversineKm(in.PickupLat, in.PickupLng, in.DropoffLat, in.DropoffLng)*100) / 100
	est := &dispatchBookEstimate{DistanceKm: distKm}
	est.DurationMin = int(math.Max(5, math.Round(distKm*3.5)))

	switch strings.ToLower(strings.TrimSpace(in.Type)) {
	case "ride":
		vehicle := strings.ToLower(strings.TrimSpace(in.VehicleType))
		if vehicle == "" {
			vehicle = "bike"
		}
		if !dispatchBookRideVehicles[vehicle] {
			return nil, dispatchBookErr(http.StatusBadRequest, "invalid_vehicle_type",
				"Vehicle type must be bike, car, premium or shuttle")
		}
		est.VehicleType = vehicle
		base, perKm, minFare := h.dispatchBookRidePricing(ctx, vehicle)
		distFare := int64(distKm * float64(perKm))
		surge := h.dispatchBookSurge(ctx)
		subtotal := base + distFare
		total := int64(float64(subtotal) * surge)
		bd := dispatchBookBreakdown{BasePaisa: base, DistancePaisa: distFare, SurgeFactor: surge, SurgePaisa: total - subtotal}
		if total < minFare {
			total = minFare
			bd.MinFareApplied = true
		}
		est.FarePaisa, est.Breakdown = total, bd

	case "parcel":
		w := in.WeightKg
		if w <= 0 {
			w = 1.0
		}
		if w > 200 {
			return nil, dispatchBookErr(http.StatusBadRequest, "invalid_weight",
				"Weight must be between 0.1 and 200 kg")
		}
		baseBDT, perKmBDT, minBDT := h.getParcelPricing(ctx)
		basePaisa := int64(math.Round(baseBDT * 100))
		distPaisa := int64(math.Round(math.Max(0, distKm-3.0) * perKmBDT * 100))
		weightPaisa := int64(math.Round(math.Max(0, w-1.0) * 20.0 * 100))
		// Whole-taka rounding and the minimum fare apply before the fragile surcharge (existing rule).
		core := int64(math.Round(float64(basePaisa+distPaisa+weightPaisa)/100.0)) * 100
		minPaisa := int64(math.Round(minBDT * 100))
		bd := dispatchBookBreakdown{BasePaisa: basePaisa, DistancePaisa: distPaisa, WeightPaisa: weightPaisa, SurgeFactor: 1}
		if core < minPaisa {
			core = minPaisa
			bd.MinFareApplied = true
		}
		if in.IsFragile {
			bd.FragilePaisa = 3000
		}
		fare := core + bd.FragilePaisa
		vehicle, mult, okV := h.deliveryVehicleFor(ctx, in.VehicleType)
		if !okV {
			return nil, dispatchBookErr(http.StatusBadRequest, "invalid_vehicle_type",
				"This vehicle type is not available for deliveries")
		}
		if mult != 1 {
			// Whole-taka rounding, same as the base fare.
			fare = int64(math.Round(float64(fare)*mult/100.0)) * 100
		}
		est.VehicleType = vehicle
		est.FarePaisa, est.Breakdown = fare, bd

	default:
		return nil, dispatchBookErr(http.StatusBadRequest, "invalid_type",
			"type must be ride or parcel")
	}
	est.FareBDT = float64(est.FarePaisa) / 100.0
	return est, nil
}

// EstimateDispatchBooking implements POST /admin/dispatch/estimate.
func (h *Handler) EstimateDispatchBooking(w http.ResponseWriter, r *http.Request) {
	var in dispatchBookEstimateInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request", map[string]interface{}{"code": "invalid_request"})
		return
	}
	est, be := h.dispatchBookComputeEstimate(r.Context(), in)
	if be != nil {
		writeDispatchBookErr(w, be)
		return
	}
	response.Success(w, http.StatusOK, "OK", est)
}
