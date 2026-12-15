package order

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/google/uuid"
)

const (
	defaultMaxDeliveryRadiusKm = 15
	defaultDuplicateWindowSec  = 30
	defaultMaxOpenOrders       = 5
)

func distanceKm(lat1, lng1, lat2, lng2 float64) float64 {
	const earthKm = 6371.0
	rad := math.Pi / 180
	dLat := (lat2 - lat1) * rad
	dLng := (lng2 - lng1) * rad
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Sin(dLng/2)*math.Sin(dLng/2)
	return earthKm * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func validCoordinate(lat, lng float64) bool {
	return lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180 && !(lat == 0 && lng == 0)
}

// deliveryRangeInfo validates the drop-off and reports the straight-line distance to the merchant
// (nil when the merchant has no stored location) and the admin radius (0 = unlimited).
func (s *orderService) deliveryRangeInfo(ctx context.Context, merchantID uuid.UUID, lat, lng float64) (*float64, float64, error) {
	if !validCoordinate(lat, lng) {
		return nil, 0, errors.New("The delivery location is invalid")
	}
	if s.db == nil {
		return nil, 0, nil
	}
	maxKm := float64(s.getSettingInt64(ctx, "delivery-charge", "max_delivery_radius_km", defaultMaxDeliveryRadiusKm))
	if maxKm < 0 {
		maxKm = 0
	}
	var m struct {
		Lat               *float64 `gorm:"column:lat"`
		Lng               *float64 `gorm:"column:lng"`
		MaxDeliveryRadius *float64 `gorm:"column:max_delivery_radius"`
		DistanceUnit      string   `gorm:"column:distance_unit"`
	}
	if err := s.db.WithContext(ctx).Raw(
		`SELECT ST_Y(me.location::geometry) AS lat, ST_X(me.location::geometry) AS lng,
		        me.max_delivery_radius, COALESCE(c.distance_unit, 'km') AS distance_unit
		 FROM merchants me LEFT JOIN countries c ON c.id = me.country_id
		 WHERE me.id = ? AND me.location IS NOT NULL`, merchantID,
	).Scan(&m).Error; err != nil || m.Lat == nil || m.Lng == nil || (*m.Lat == 0 && *m.Lng == 0) {
		return nil, maxKm, nil
	}
	// A merchant-level override replaces the admin default radius; it is stored in the
	// merchant's own country distance unit (km or miles), so convert to km before comparing.
	if m.MaxDeliveryRadius != nil && *m.MaxDeliveryRadius > 0 {
		if strings.ToLower(strings.TrimSpace(m.DistanceUnit)) == "miles" {
			maxKm = milesToKm(*m.MaxDeliveryRadius)
		} else {
			maxKm = *m.MaxDeliveryRadius
		}
	}
	d := math.Round(distanceKm(*m.Lat, *m.Lng, lat, lng)*10) / 10
	if maxKm > 0 && d > maxKm {
		// Allow orders when the customer's drop-off falls inside any active virtual service zone
		// assigned to this store (merchant_service_zones), even if physical distance exceeds radius.
		var covered int64
		if err := s.db.WithContext(ctx).Raw(`
			SELECT COUNT(*)
			FROM merchant_service_zones msz
			JOIN zones z ON z.id = msz.zone_id AND z.is_active = true AND z.boundary IS NOT NULL
			WHERE msz.merchant_id = ?
			  AND ST_Covers(z.boundary::geometry, ST_SetSRID(ST_MakePoint(?, ?), 4326))
		`, merchantID, lng, lat).Scan(&covered).Error; err == nil && covered > 0 {
			return &d, maxKm, nil
		}
		return &d, maxKm, &DeliveryRangeError{DistanceKm: d, MaxKm: maxKm}
	}
	return &d, maxKm, nil
}

// checkDeliveryRange rejects a drop-off that is not a real coordinate or lies farther from the merchant
// than the admin-configured radius (delivery-charge.max_delivery_radius_km, default 15 km, 0 disables).
func (s *orderService) checkDeliveryRange(ctx context.Context, merchantID uuid.UUID, lat, lng float64) error {
	_, _, err := s.deliveryRangeInfo(ctx, merchantID, lat, lng)
	return err
}

// orderFingerprint identifies "the same cart from the same customer": merchant, items (with
// add-ons), payment method, drop-off point (~10 m), coupon, tip and priority flag.
func orderFingerprint(customerID uuid.UUID, req *CreateOrderRequest, payMethod string) string {
	lines := make([]string, 0, len(req.Items))
	for _, it := range req.Items {
		addons := make([]string, 0, len(it.Addons))
		for _, a := range it.Addons {
			addons = append(addons, a.AddonID.String())
		}
		sort.Strings(addons)
		lines = append(lines, fmt.Sprintf("%s*%d[%s]", it.ProductID, it.Quantity, strings.Join(addons, ",")))
	}
	sort.Strings(lines)
	raw := fmt.Sprintf("%s|%s|%s|%s|%.4f,%.4f|%s|%.2f|%t",
		customerID, req.MerchantID, strings.ToLower(payMethod), strings.Join(lines, ";"),
		req.DeliveryLat, req.DeliveryLng, strings.ToUpper(strings.TrimSpace(req.CouponCode)), req.Tip, req.IsPriority)
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:16])
}

func isTypedCheckoutError(err error) bool {
	var dup *DuplicateOrderError
	var wallet *InsufficientWalletError
	var rng *DeliveryRangeError
	return errors.As(err, &dup) || errors.As(err, &wallet) || errors.As(err, &rng) ||
		errors.Is(err, ErrNoWallet) || errors.Is(err, ErrWalletCurrency) || errors.Is(err, ErrTooManyOpenOrders)
}
