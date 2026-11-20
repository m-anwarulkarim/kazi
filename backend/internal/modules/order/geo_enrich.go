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
