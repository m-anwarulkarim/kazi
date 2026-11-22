package order

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type geoPoint struct {
	Lat float64
	Lng float64
	At  *time.Time
}

type geoRow struct {
	ID  uuid.UUID  `gorm:"column:id"`
	Lat *float64   `gorm:"column:lat"`
	Lng *float64   `gorm:"column:lng"`
	At  *time.Time `gorm:"column:at"`
}

// isRiderTrackable reports whether a rider's live position is meaningful for the order status.
func isRiderTrackable(status string) bool {
	switch status {
	case StatusConfirmed, StatusPreparing, StatusReady, StatusPickedUp, StatusOnTheWay:
		return true
	}
	return false
}

// collectGeoLookups returns the distinct merchant IDs missing coordinates and the
// distinct rider IDs whose live position is needed.
func collectGeoLookups(resps []OrderResponse) (merchantIDs, riderIDs []uuid.UUID) {
	seenM := map[uuid.UUID]struct{}{}
	seenR := map[uuid.UUID]struct{}{}
	for i := range resps {
		r := &resps[i]
		if r.MerchantLat == nil {
			if id, err := uuid.Parse(r.RestaurantID); err == nil {
				if _, ok := seenM[id]; !ok {
					seenM[id] = struct{}{}
					merchantIDs = append(merchantIDs, id)
				}
			}
		}
		if r.RiderID != nil && isRiderTrackable(r.Status) {
			if id, err := uuid.Parse(*r.RiderID); err == nil {
				if _, ok := seenR[id]; !ok {
					seenR[id] = struct{}{}
					riderIDs = append(riderIDs, id)
				}
			}
		}
	}
	return merchantIDs, riderIDs
}

// applyGeo fills coordinates in place; unknown positions stay nil (never faked).
func applyGeo(resps []OrderResponse, merchants, riders map[uuid.UUID]geoPoint) {
	for i := range resps {
		r := &resps[i]
		if r.MerchantLat == nil {
			if id, err := uuid.Parse(r.RestaurantID); err == nil {
				if p, ok := merchants[id]; ok {
					lat, lng := p.Lat, p.Lng
					r.MerchantLat, r.MerchantLng = &lat, &lng
				}
			}
		}
		if r.RiderID != nil && isRiderTrackable(r.Status) {
			if id, err := uuid.Parse(*r.RiderID); err == nil {
				if p, ok := riders[id]; ok {
					lat, lng := p.Lat, p.Lng
					r.RiderLat, r.RiderLng = &lat, &lng
					if p.At != nil {
						s := p.At.UTC().Format(time.RFC3339)
						r.RiderLocationAt = &s
					}
				}
			}
		}
	}
}

func fetchGeo(ctx context.Context, db *gorm.DB, query string, ids []uuid.UUID) map[uuid.UUID]geoPoint {
	out := make(map[uuid.UUID]geoPoint, len(ids))
	if len(ids) == 0 {
		return out
	}
	var rows []geoRow
	if err := db.WithContext(ctx).Raw(query, ids).Scan(&rows).Error; err != nil {
		return out
	}
	for _, r := range rows {
		if r.Lat == nil || r.Lng == nil || (*r.Lat == 0 && *r.Lng == 0) {
			continue
		}
		out[r.ID] = geoPoint{Lat: *r.Lat, Lng: *r.Lng, At: r.At}
	}
	return out
}

// EnrichOrderGeo adds merchant coordinates (when missing) and the assigned rider's
// last known position using at most two batched queries, regardless of list size.
func EnrichOrderGeo(ctx context.Context, db *gorm.DB, resps []OrderResponse) {
	if db == nil || len(resps) == 0 {
		return
	}
	merchantIDs, riderIDs := collectGeoLookups(resps)
	if len(merchantIDs) == 0 && len(riderIDs) == 0 {
		return
	}
	merchants := fetchGeo(ctx, db,
		`SELECT id, ST_Y(location::geometry) AS lat, ST_X(location::geometry) AS lng, NULL::timestamptz AS at
		 FROM merchants WHERE id IN ? AND location IS NOT NULL`, merchantIDs)
	riders := fetchGeo(ctx, db,
		`SELECT id, ST_Y(current_location::geometry) AS lat, ST_X(current_location::geometry) AS lng, last_location_update AS at
		 FROM drivers WHERE id IN ? AND current_location IS NOT NULL`, riderIDs)
	applyGeo(resps, merchants, riders)
}

// OrderRider is the assigned rider as the customer sees them on the tracking page.
type OrderRider struct {
	Name          string  `json:"name"`
	Phone         string  `json:"phone,omitempty"`
	VehicleType   string  `json:"vehicle_type,omitempty"`
	VehicleNumber string  `json:"vehicle_number,omitempty"`
	RatingAvg     float64 `json:"rating_avg,omitempty"`
}

// EnrichOrderRider attaches the rider's name and vehicle (one batched query). The phone number is
// included only for signed-in viewers; guest tracking links never expose it.
func EnrichOrderRider(ctx context.Context, db *gorm.DB, resps []OrderResponse, includePhone bool) {
	if db == nil || len(resps) == 0 {
		return
	}
	ids := make([]string, 0, len(resps))
	for i := range resps {
		if resps[i].RiderID != nil && *resps[i].RiderID != "" {
			ids = append(ids, *resps[i].RiderID)
		}
	}
	if len(ids) == 0 {
		return
	}
	type row struct {
		ID            string  `gorm:"column:id"`
		Name          string  `gorm:"column:name"`
		Phone         string  `gorm:"column:phone"`
		VehicleType   string  `gorm:"column:vehicle_type"`
		VehicleNumber string  `gorm:"column:vehicle_number"`
		RatingAvg     float64 `gorm:"column:rating_avg"`
	}
	var rows []row
	if err := db.WithContext(ctx).Raw(`
		SELECT d.id::text AS id, u.full_name AS name, u.phone AS phone,
		       COALESCE(d.vehicle_type, '') AS vehicle_type, COALESCE(d.vehicle_number, '') AS vehicle_number,
		       COALESCE(d.rating_avg, 0) AS rating_avg
		FROM drivers d JOIN users u ON u.id = d.user_id
		WHERE d.id::text IN ?`, ids).Scan(&rows).Error; err != nil {
		return // best effort: the tracking page still works without the rider card
	}
	byID := make(map[string]row, len(rows))
	for _, r := range rows {
		byID[r.ID] = r
	}
	for i := range resps {
		if resps[i].RiderID == nil {
			continue
		}
		if r, ok := byID[*resps[i].RiderID]; ok {
			info := &OrderRider{Name: r.Name, VehicleType: r.VehicleType, VehicleNumber: r.VehicleNumber, RatingAvg: r.RatingAvg}
			if includePhone {
				info.Phone = r.Phone
			}
			resps[i].Rider = info
		}
	}
}

// EnrichOrderItemImages populates item image_urls from products table for a slice of OrderResponse.
func EnrichOrderItemImages(ctx context.Context, db *gorm.DB, resps []OrderResponse) {
	if db == nil || len(resps) == 0 {
		return
	}
	productIDs := make([]string, 0)
	seen := make(map[string]struct{})
	for _, resp := range resps {
		for _, item := range resp.Items {
			if item.ProductID != "" {
				if _, ok := seen[item.ProductID]; !ok {
					seen[item.ProductID] = struct{}{}
					productIDs = append(productIDs, item.ProductID)
				}
			}
		}
	}
	if len(productIDs) == 0 {
		return
	}
	type prodImgRow struct {
		ID       string `gorm:"column:id"`
		ImageURL string `gorm:"column:image_url"`
	}
	var rows []prodImgRow
	if err := db.WithContext(ctx).Raw(`
		SELECT id::text, COALESCE(image_urls[1], '') as image_url
		FROM products
		WHERE id::text IN ?
	`, productIDs).Scan(&rows).Error; err != nil {
		return
	}
	imgMap := make(map[string]string, len(rows))
	for _, r := range rows {
		imgMap[r.ID] = r.ImageURL
	}
	for i := range resps {
		for j := range resps[i].Items {
			pid := resps[i].Items[j].ProductID
			if img, ok := imgMap[pid]; ok && img != "" {
				resps[i].Items[j].ImageURL = img
			}
		}
	}
}
