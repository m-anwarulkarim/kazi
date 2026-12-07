package platform

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/google/uuid"

	"github.com/kazi/delivery-platform/internal/shared/response"
)

// dispatchArea narrows the board to the jobs whose pickup lies in a zone, city or country.
type dispatchArea struct {
	column  string // zones/cities column the id is matched against; "" = no id filter
	id      uuid.UUID
	unknown bool // only jobs whose pickup is in no active zone
	// limited confines every result to the limit zones (a dispatcher's own).
	limited bool
	limit   []uuid.UUID
}

// Where each kind of job is picked up.
const (
	dispatchOrderPickupPoint  = "m.location"
	dispatchRidePickupPoint   = "rt.pickup_location"
	dispatchParcelPickupPoint = "CASE WHEN p.pickup_lat IS NOT NULL AND p.pickup_lng IS NOT NULL THEN ST_SetSRID(ST_MakePoint(p.pickup_lng, p.pickup_lat), 4326)::geography END"
)

const dispatchAreaZonesSQL = "SELECT 1 FROM zones z JOIN cities c ON c.id = z.city_id WHERE z.is_active AND ST_Covers(z.boundary, %s)"

// parseDispatchArea reads area=unknown, zone=, city= or country=; the narrowest one wins.
func parseDispatchArea(q url.Values) (dispatchArea, error) {
	if q.Get("area") == "unknown" {
		return dispatchArea{unknown: true}, nil
	}
	for _, p := range []struct{ param, column string }{
		{"zone", "z.id"}, {"city", "z.city_id"}, {"country", "c.country_id"},
	} {
		raw := strings.TrimSpace(q.Get(p.param))
		if raw == "" {
			continue
		}
		id, err := uuid.Parse(raw)
		if err != nil {
			return dispatchArea{}, fmt.Errorf("invalid %s id", p.param)
		}
		return dispatchArea{column: p.column, id: id}, nil
	}
	return dispatchArea{}, nil
}

// condition returns an " AND ..." clause for the pickup point and its bound arguments.
func (a dispatchArea) condition(point string) (string, []interface{}) {
	zones := fmt.Sprintf(dispatchAreaZonesSQL, point)
	sql, args := a.chosen(zones)
	switch {
	case !a.limited:
		return sql, args
	case len(a.limit) == 0:
		return " AND FALSE", nil
	default:
		return sql + " AND EXISTS (" + zones + " AND z.id IN ?)", append(args, a.limit)
	}
}

// chosen is the clause for the area picked on screen.
func (a dispatchArea) chosen(zones string) (string, []interface{}) {
	switch {
	case a.unknown:
		return " AND NOT EXISTS (" + zones + ")", nil
	case a.column != "":
		return " AND EXISTS (" + zones + " AND " + a.column + " = ?)", []interface{}{a.id}
	default:
		return "", nil
	}
}

type dispatchAreaRow struct {
	ZoneID    uuid.UUID `gorm:"column:zone_id" json:"zone_id"`
	Zone      string    `gorm:"column:zone" json:"zone"`
	CityID    uuid.UUID `gorm:"column:city_id" json:"city_id"`
	City      string    `gorm:"column:city" json:"city"`
	CountryID uuid.UUID `gorm:"column:country_id" json:"country_id"`
	Country   string    `gorm:"column:country" json:"country"`
}

// GetDispatchAreas lists the active zones with their city and country, for the board's area filter.
func (h *Handler) GetDispatchAreas(w http.ResponseWriter, r *http.Request) {
	rows := []dispatchAreaRow{}
	own, args := "", []interface{}{}
	if access := dispatchAccessFrom(r.Context()); !access.Admin {
		if len(access.Zones) == 0 {
			response.Success(w, http.StatusOK, "Dispatch areas", rows)
			return
		}
		own, args = " AND z.id IN ?", append(args, access.Zones)
	}
	err := h.db.WithContext(r.Context()).Raw(`
		SELECT z.id AS zone_id, z.name AS zone, c.id AS city_id, c.name AS city, co.id AS country_id, co.name AS country
		FROM zones z
		JOIN cities c ON c.id = z.city_id
		JOIN countries co ON co.id = c.country_id
		WHERE z.is_active`+own+`
		ORDER BY co.name, c.name, z.name
		LIMIT 2000`, args...).Scan(&rows).Error
	if err != nil {
		dispatchCoreFail(w, "areas", err)
		return
	}
	response.Success(w, http.StatusOK, "Dispatch areas", rows)
}
