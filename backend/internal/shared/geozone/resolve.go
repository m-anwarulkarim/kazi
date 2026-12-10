package geozone

import (
	"context"
	"math"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// IsValidCoord returns true when (lat, lng) is a finite, non-zero WGS84 point.
func IsValidCoord(lat, lng float64) bool {
	return !math.IsNaN(lat) && !math.IsNaN(lng) &&
		!math.IsInf(lat, 0) && !math.IsInf(lng, 0) &&
		lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180 &&
		!(lat == 0 && lng == 0)
}

// ResolveZoneForPoint resolves the most specific active zone whose PostGIS boundary
// covers (lat, lng). When countryID is non-nil, the lookup is scoped to that country.
// If no polygon directly covers the point, it falls back to the nearest active zone
// within 15 km.
func ResolveZoneForPoint(ctx context.Context, db *gorm.DB, countryID *uuid.UUID, lat, lng float64) (*uuid.UUID, error) {
	if db == nil || !IsValidCoord(lat, lng) {
		return nil, nil
	}

	hasCountry := countryID != nil && *countryID != uuid.Nil
	var zoneID uuid.UUID

	if hasCountry {
		err := db.WithContext(ctx).Raw(`
			SELECT z.id
			FROM zones z
			LEFT JOIN cities c ON c.id = z.city_id
			WHERE z.is_active = true
			  AND z.boundary IS NOT NULL
			  AND COALESCE(z.country_id, c.country_id) = ?
			  AND ST_Covers(z.boundary::geometry, ST_SetSRID(ST_MakePoint(?, ?), 4326))
			ORDER BY ST_Area(z.boundary::geometry) ASC, z.id ASC
			LIMIT 1
		`, *countryID, lng, lat).Scan(&zoneID).Error
		if err != nil {
			return nil, err
		}
	} else {
		err := db.WithContext(ctx).Raw(`
			SELECT z.id
			FROM zones z
			WHERE z.is_active = true
			  AND z.boundary IS NOT NULL
			  AND ST_Covers(z.boundary::geometry, ST_SetSRID(ST_MakePoint(?, ?), 4326))
			ORDER BY ST_Area(z.boundary::geometry) ASC, z.id ASC
			LIMIT 1
		`, lng, lat).Scan(&zoneID).Error
		if err != nil {
			return nil, err
		}
	}
	if zoneID != uuid.Nil {
		return &zoneID, nil
	}

	// Fallback: nearest active zone within 15 km.
	const fallbackRadiusMeters = 15000.0
	if hasCountry {
		err := db.WithContext(ctx).Raw(`
			SELECT z.id
			FROM zones z
			LEFT JOIN cities c ON c.id = z.city_id
			WHERE z.is_active = true
			  AND z.boundary IS NOT NULL
			  AND COALESCE(z.country_id, c.country_id) = ?
			  AND ST_DWithin(z.boundary, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?)
			ORDER BY ST_Distance(z.boundary, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) ASC, z.id ASC
			LIMIT 1
		`, *countryID, lng, lat, fallbackRadiusMeters, lng, lat).Scan(&zoneID).Error
		if err != nil {
			return nil, err
		}
	} else {
		err := db.WithContext(ctx).Raw(`
			SELECT z.id
			FROM zones z
			WHERE z.is_active = true
			  AND z.boundary IS NOT NULL
			  AND ST_DWithin(z.boundary, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?)
			ORDER BY ST_Distance(z.boundary, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) ASC, z.id ASC
			LIMIT 1
		`, lng, lat, fallbackRadiusMeters, lng, lat).Scan(&zoneID).Error
		if err != nil {
			return nil, err
		}
	}
	if zoneID != uuid.Nil {
		return &zoneID, nil
	}
	return nil, nil
}
