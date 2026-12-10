// handler_postcode.go implements GET /geo/postcode/search, an offline-first UK
// postcode lookup backed by the uk_postcodes table (see migration 000152). A local
// prefix match is tried first; only when that finds nothing AND the query already
// looks like a full postcode do we fall back to the public Postcodes.io API, caching
// whatever it returns so the next lookup for that postcode stays fully offline.
package countrycfg

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/kazi/delivery-platform/internal/shared/response"
)

var fullPostcodeShape = regexp.MustCompile(`^[A-Z]{1,2}\d[A-Z\d]?\s*\d[A-Z]{2}$`)

const postcodesIOTimeout = 2 * time.Second

type postcodeOut struct {
	Postcode string  `json:"postcode"`
	Lat      float64 `json:"lat"`
	Lng      float64 `json:"lng"`
	District string  `json:"district,omitempty"`
	Town     string  `json:"town,omitempty"`
	County   string  `json:"county,omitempty"`
}

func normalizePostcode(q string) string {
	return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(q), " ", ""))
}

// SearchPostcode handles GET /geo/postcode/search?q=... -- prefix search against the
// offline uk_postcodes table, with a Postcodes.io fallback+cache for a full postcode
// this server hasn't seen before.
func (h *Handler) SearchPostcode(w http.ResponseWriter, r *http.Request) {
	norm := normalizePostcode(r.URL.Query().Get("q"))
	if norm == "" {
		response.Success(w, http.StatusOK, "Postcodes", []postcodeOut{})
		return
	}

	rows, err := h.queryPostcodePrefix(r.Context(), norm)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "could not search postcodes")
		return
	}

	if len(rows) == 0 && fullPostcodeShape.MatchString(norm) {
		if fetched, ok := fetchAndCachePostcode(r.Context(), h.db, norm); ok {
			rows = []postcodeOut{fetched}
		}
	}

	w.Header().Set("Cache-Control", "public, max-age=300")
	response.Success(w, http.StatusOK, "Postcodes", rows)
}

func (h *Handler) queryPostcodePrefix(ctx context.Context, norm string) ([]postcodeOut, error) {
	var rows []postcodeOut
	err := h.db.WithContext(ctx).Raw(`
		SELECT postcode, lat, lng,
		       COALESCE(district, '') AS district,
		       COALESCE(town, '') AS town,
		       COALESCE(county, '') AS county
		FROM uk_postcodes WHERE postcode_norm LIKE ? || '%' LIMIT 8`, norm).Scan(&rows).Error
	return rows, err
}

// postcodesIOResponse is the relevant subset of https://api.postcodes.io/postcodes/{postcode}.
type postcodesIOResponse struct {
	Result struct {
		Postcode           string  `json:"postcode"`
		Latitude           float64 `json:"latitude"`
		Longitude          float64 `json:"longitude"`
		AdminDistrict      string  `json:"admin_district"`
		AdminWard          string  `json:"admin_ward"`
		AdminCounty        string  `json:"admin_county"`
		ParliamentaryConst string  `json:"parliamentary_constituency"`
	} `json:"result"`
}

// fetchAndCachePostcode calls the public Postcodes.io API for a postcode this server
// has no offline row for, and upserts the result into uk_postcodes so future lookups
// for the same postcode are served offline.
func fetchAndCachePostcode(ctx context.Context, db *gorm.DB, norm string) (postcodeOut, bool) {
	client := &http.Client{Timeout: postcodesIOTimeout}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.postcodes.io/postcodes/"+norm, nil)
	if err != nil {
		return postcodeOut{}, false
	}
	resp, err := client.Do(req)
	if err != nil {
		return postcodeOut{}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return postcodeOut{}, false
	}

	var parsed postcodesIOResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil || parsed.Result.Postcode == "" {
		return postcodeOut{}, false
	}

	out := postcodeOut{
		Postcode: parsed.Result.Postcode,
		Lat:      parsed.Result.Latitude,
		Lng:      parsed.Result.Longitude,
		District: parsed.Result.AdminDistrict,
		Town:     parsed.Result.AdminWard,
		County:   parsed.Result.AdminCounty,
	}

	_ = db.WithContext(ctx).Exec(`
		INSERT INTO uk_postcodes (postcode, postcode_norm, lat, lng, district, town, county)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (postcode) DO UPDATE SET
			lat = EXCLUDED.lat, lng = EXCLUDED.lng, district = EXCLUDED.district,
			town = EXCLUDED.town, county = EXCLUDED.county`,
		out.Postcode, normalizePostcode(out.Postcode), out.Lat, out.Lng, out.District, out.Town, out.County).Error

	return out, true
}
