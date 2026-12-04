package restaurant

import (
	"net/http"

	"github.com/kazi/delivery-platform/internal/shared/response"
)

type serviceAreaRow struct {
	ID       string  `json:"id" gorm:"column:id"`
	Name     string  `json:"name" gorm:"column:name"`
	CityName string  `json:"city_name" gorm:"column:city_name"`
	Type     string  `json:"type" gorm:"column:type"`
	Lat      float64 `json:"lat" gorm:"column:lat"`
	Lng      float64 `json:"lng" gorm:"column:lng"`
}

// ListServiceAreas is the public, real source of location presets: the active cities and zones the
// admin manages under Geo Zones, each with the centre of its boundary. Used wherever a UI used to
// ship a hardcoded list of places (onboarding, rider booking, dispatch, store location picker).
func (h *RestaurantHandler) ListServiceAreas(w http.ResponseWriter, r *http.Request) {
	db := h.service.GetDB()
	if db == nil {
		response.Error(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}
	var rows []serviceAreaRow
	err := db.WithContext(r.Context()).Raw(`
		SELECT z.id::text AS id, z.name, c.name AS city_name, COALESCE(z.type, 'area') AS type,
		       ST_Y(ST_Centroid(z.boundary::geometry)) AS lat,
		       ST_X(ST_Centroid(z.boundary::geometry)) AS lng
		FROM zones z
		JOIN cities c ON c.id = z.city_id
		WHERE COALESCE(z.is_active, true) = true AND COALESCE(c.is_active, false) = true
		UNION ALL
		SELECT c.id::text, c.name, c.name, 'city',
		       ST_Y(ST_Centroid(c.boundary::geometry)),
		       ST_X(ST_Centroid(c.boundary::geometry))
		FROM cities c
		WHERE COALESCE(c.is_active, false) = true AND c.boundary IS NOT NULL
		ORDER BY city_name, name
		LIMIT 500`).Scan(&rows).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load service areas")
		return
	}
	response.Success(w, http.StatusOK, "Service areas", rows)
}
