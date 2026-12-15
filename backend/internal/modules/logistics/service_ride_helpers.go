package logistics

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"io"
	"math"
	"math/big"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// ── Ride-hailing (Industry Best-Practice Two-Sided Handshake) ───────

func generateRideStartPIN() string {
	n, err := rand.Int(rand.Reader, big.NewInt(9000))
	if err != nil {
		return "4829"
	}
	return fmt.Sprintf("%04d", 1000+n.Int64())
}

// sanitizeRideForDriver hides the passenger's 4-digit start_pin from the driver
// and hides passenger phone & email until the ride has been accepted.
func sanitizeRideForDriver(ride *models.RideTrip, isAccepted bool) *models.RideTrip {
	if ride == nil {
		return nil
	}
	copied := *ride
	if len(ride.Metadata) > 0 {
		var metaMap map[string]interface{}
		if err := json.Unmarshal(ride.Metadata, &metaMap); err == nil && metaMap != nil {
			delete(metaMap, "start_pin")
			metaMap["pin_required"] = true
			if b, err := json.Marshal(metaMap); err == nil {
				copied.Metadata = models.JSON(b)
			}
		}
	}
	if copied.Rider != nil {
		rCopied := *copied.Rider
		if !isAccepted {
			rCopied.Phone = ""
			rCopied.Email = nil
		}
		copied.Rider = &rCopied
	}
	return &copied
}

// sanitizeRideForPassenger removes the driver's confidential documents, NID, license number,
// bank details, total earnings, and personal email from passenger-facing responses.
func sanitizeRideForPassenger(ride *models.RideTrip) *models.RideTrip {
	if ride == nil {
		return nil
	}
	copied := *ride
	if ride.Driver != nil {
		dCopied := *ride.Driver
		dCopied.NIDNumber = nil
		dCopied.LicenseNumber = nil
		dCopied.LicenseExpiry = nil
		dCopied.TotalEarnings = 0
		dCopied.BankAccount = nil
		dCopied.SOSContactName = nil
		dCopied.SOSContactPhone = nil
		dCopied.Documents = nil

		if ride.Driver.User != nil {
			uCopied := *ride.Driver.User
			uCopied.Email = nil
			dCopied.User = &uCopied
		}
		copied.Driver = &dCopied
	}
	return &copied
}

func extractRideStartPIN(raw models.JSON) string {
	if len(raw) == 0 {
		return ""
	}
	var metaMap map[string]interface{}
	if err := json.Unmarshal(raw, &metaMap); err != nil || metaMap == nil {
		return ""
	}
	if v, ok := metaMap["start_pin"].(string); ok {
		return v
	}
	return ""
}

func isValidBangladeshCoord(lat, lng float64) bool {
	return lat >= -90.0 && lat <= 90.0 && lng >= -180.0 && lng <= 180.0
}

func isDriverInCancelledList(metadata models.JSON, driverID uuid.UUID) bool {
	if len(metadata) == 0 {
		return false
	}
	var metaMap map[string]interface{}
	if err := json.Unmarshal(metadata, &metaMap); err != nil {
		return false
	}
	raw, ok := metaMap["cancelled_driver_ids"].([]interface{})
	if !ok {
		return false
	}
	dStr := driverID.String()
	for _, item := range raw {
		if s, ok := item.(string); ok && s == dStr {
			return true
		}
	}
	return false
}

// canonicalizePlaceWord normalizes the common English-transliteration suffix
// variants of Bengali place-name endings (e.g. "-gonj"/"-gunj" for ganj,
// "-pore"/"-poor" for pur) to the single spelling Nominatim actually indexes.
// Without this, every new spelling anyone types (debigonj, debigunj,
// debiganj, ...) needs its own one-off fix in the list below — this covers
// the whole family of spellings at once instead of patching one word at a time.
func canonicalizePlaceWord(w string) string {
	switch {
	case strings.HasSuffix(w, "gonj"):
		return strings.TrimSuffix(w, "gonj") + "ganj"
	case strings.HasSuffix(w, "gunj"):
		return strings.TrimSuffix(w, "gunj") + "ganj"
	case strings.HasSuffix(w, "pore") && len(w) > 4:
		return strings.TrimSuffix(w, "pore") + "pur"
	case strings.HasSuffix(w, "poor") && len(w) > 4:
		return strings.TrimSuffix(w, "poor") + "pur"
	default:
		return w
	}
}

func normalizeGeocodeQuery(q string) string {
	s := strings.ToLower(strings.TrimSpace(q))
	// Replace common Bengali phonetics & transliterations for specific
	// well-known names that don't fit the generic suffix rule above.
	s = strings.ReplaceAll(s, "nilfamari", "nilphamari")
	s = strings.ReplaceAll(s, "bogra", "bogura")
	s = strings.ReplaceAll(s, "chittagong", "chattogram")
	s = strings.ReplaceAll(s, "comilla", "cumilla")
	s = strings.ReplaceAll(s, "jessore", "jashore")
	s = strings.ReplaceAll(s, "barisal", "barishal")
	// Clean punctuation spacing: " , " -> ", "
	s = strings.ReplaceAll(s, " ,", ",")
	s = strings.ReplaceAll(s, ", ", " ")
	s = strings.ReplaceAll(s, ",", " ")
	fields := strings.Fields(s)
	for i, f := range fields {
		fields[i] = canonicalizePlaceWord(f)
	}
	return strings.Join(fields, " ")
}

type nominatimAddress struct {
	HouseNumber   string `json:"house_number"`
	Road          string `json:"road"`
	Pedestrian    string `json:"pedestrian"`
	Residential   string `json:"residential"`
	Suburb        string `json:"suburb"`
	Neighbourhood string `json:"neighbourhood"`
	Quarter       string `json:"quarter"`
	CityDistrict  string `json:"city_district"`
	City          string `json:"city"`
	Town          string `json:"town"`
	Village       string `json:"village"`
	Municipality  string `json:"municipality"`
	StateDistrict string `json:"state_district"`
	County        string `json:"county"`
	State         string `json:"state"`
	Postcode      string `json:"postcode"`
	CountryCode   string `json:"country_code"`
	Country       string `json:"country"`
}

var (
	reLeadingHouseNum   = regexp.MustCompile(`^(\d+[A-Za-z]?(?:-\d+[A-Za-z]?)?)\s+(.+)$`)
	reLeadingHouseLabel = regexp.MustCompile(`(?i)^((?:house|flat|apt|apartment|unit|plot|holding)\s*#?\s*\d+[A-Za-z]?(?:\s*,\s*(?:road|rd)\s*#?\s*\d+[A-Za-z]?)?)[,\s]+(.+)$`)
	reBare4DigitZip     = regexp.MustCompile(`^\d{4}$`)
)

func resolveAcceptLanguage(lang string) string {
	l := strings.TrimSpace(lang)
	if l == "" {
		return "en,bn;q=0.8"
	}
	lower := strings.ToLower(l)
	if strings.HasPrefix(lower, "bn") {
		return "bn,en;q=0.8"
	}
	if strings.Contains(l, ",") || strings.Contains(l, ";") {
		return l
	}
	return fmt.Sprintf("%s,en;q=0.8", l)
}

func firstNonEmptyStr(vals ...string) string {
	for _, v := range vals {
		if t := strings.TrimSpace(v); t != "" {
			return t
		}
	}
	return ""
}

func isBareCountryStr(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "bangladesh", "united kingdom", "uk", "great britain", "united states", "united states of america", "usa":
		return true
	default:
		return false
	}
}

func formatNominatimAddress(name string, addr nominatimAddress, displayName string) (formatted, houseNumber, road, suburb, city, postcode string) {
	houseNumber = strings.TrimSpace(addr.HouseNumber)
	road = firstNonEmptyStr(addr.Road, addr.Pedestrian, addr.Residential)
	suburb = firstNonEmptyStr(addr.Neighbourhood, addr.Quarter, addr.Suburb, addr.CityDistrict)
	city = firstNonEmptyStr(addr.City, addr.Town, addr.Village, addr.Municipality, addr.County, addr.StateDistrict)
	postcode = strings.TrimSpace(addr.Postcode)

	streetLine := road
	if houseNumber != "" && road != "" {
		streetLine = houseNumber + " " + road
	} else if houseNumber != "" {
		streetLine = houseNumber
	}

	rawParts := make([]string, 0, 6)
	cleanName := strings.TrimSpace(name)
	if cleanName != "" && !strings.EqualFold(cleanName, road) && !strings.EqualFold(cleanName, houseNumber) && !strings.EqualFold(cleanName, streetLine) {
		rawParts = append(rawParts, cleanName)
	}
	if streetLine != "" {
		rawParts = append(rawParts, streetLine)
	}
	if suburb != "" {
		rawParts = append(rawParts, suburb)
	}
	if city != "" {
		rawParts = append(rawParts, city)
	}
	if postcode != "" && !reBare4DigitZip.MatchString(postcode) {
		rawParts = append(rawParts, postcode)
	}

	dedup := make([]string, 0, len(rawParts))
	seen := make([]string, 0, len(rawParts))
	for _, p := range rawParts {
		p = strings.TrimSpace(p)
		if p == "" || isBareCountryStr(p) {
			continue
		}
		lp := strings.ToLower(p)
		dup := false
		for _, s := range seen {
			if s == lp || strings.Contains(s, lp) || strings.Contains(lp, s) {
				dup = true
				break
			}
		}
		if !dup {
			seen = append(seen, lp)
			dedup = append(dedup, p)
		}
	}

	if len(dedup) == 0 && displayName != "" {
		for _, part := range strings.Split(displayName, ",") {
			p := strings.TrimSpace(part)
			if p == "" || isBareCountryStr(p) {
				continue
			}
			dedup = append(dedup, p)
			if len(dedup) >= 4 {
				break
			}
		}
	}
	if len(dedup) > 4 {
		dedup = dedup[:4]
	}
	formatted = strings.Join(dedup, ", ")
	if formatted == "" {
		formatted = strings.TrimSpace(displayName)
	}
	return formatted, houseNumber, road, suburb, city, postcode
}

// extractLeadingPropertyNumber splits a user-typed house/property prefix such as
// "18 Hartness Close" -> ("18", "Hartness Close", false) or
// "House 12, Road 5, Dhanmondi" -> ("House 12, Road 5", "Dhanmondi", true).
func extractLeadingPropertyNumber(q string) (prefix, rest string, useComma bool) {
	trimmed := strings.TrimSpace(q)
	if m := reLeadingHouseLabel.FindStringSubmatch(trimmed); len(m) == 3 {
		return strings.TrimSpace(m[1]), strings.TrimSpace(m[2]), true
	}
	if m := reLeadingHouseNum.FindStringSubmatch(trimmed); len(m) == 3 {
		return strings.TrimSpace(m[1]), strings.TrimSpace(m[2]), false
	}
	return "", "", false
}

func applyLeadingPropertyNumber(results []GeocodeLocation, prefix string, useComma bool) []GeocodeLocation {
	if prefix == "" || len(results) == 0 {
		return results
	}
	lowerPrefix := strings.ToLower(prefix)
	out := make([]GeocodeLocation, len(results))
	for i, r := range results {
		item := r
		lowerDisp := strings.ToLower(item.DisplayName)
		alreadyHas := strings.EqualFold(strings.TrimSpace(item.HouseNumber), prefix) ||
			strings.HasPrefix(lowerDisp, lowerPrefix+" ") ||
			strings.HasPrefix(lowerDisp, lowerPrefix+",")
		if !alreadyHas {
			item.HouseNumber = prefix
			if useComma {
				item.DisplayName = prefix + ", " + item.DisplayName
			} else {
				item.DisplayName = prefix + " " + item.DisplayName
			}
		}
		out[i] = item
	}
	return out
}

func (s *logisticsService) ReverseGeocode(ctx context.Context, lat, lng float64, lang string) (*ReverseGeocodeResult, error) {
	acceptLang := resolveAcceptLanguage(lang)
	cacheKey := fmt.Sprintf("geocode:reverse:%.5f:%.5f:%s", lat, lng, url.QueryEscape(acceptLang))
	if s.rdb != nil {
		if cached, err := s.rdb.Get(ctx, cacheKey).Result(); err == nil && cached != "" {
			var res ReverseGeocodeResult
			if err := json.Unmarshal([]byte(cached), &res); err == nil && res.Address != "" {
				return &res, nil
			}
		}
	}

	reverseURL := fmt.Sprintf("https://nominatim.openstreetmap.org/reverse?format=jsonv2&lat=%.6f&lon=%.6f&zoom=18&addressdetails=1", lat, lng)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reverseURL, nil)
	if err != nil {
		return &ReverseGeocodeResult{Address: fmt.Sprintf("%.5f, %.5f", lat, lng), Lat: lat, Lng: lng}, nil
	}
	req.Header.Set("User-Agent", "KAZI-SuperApp/1.0 (dev@kazi.local; contact@kazi.app)")
	req.Header.Set("Accept-Language", acceptLang)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil && resp.Body != nil {
			resp.Body.Close()
		}
		return &ReverseGeocodeResult{Address: fmt.Sprintf("%.5f, %.5f", lat, lng), Lat: lat, Lng: lng}, nil
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return &ReverseGeocodeResult{Address: fmt.Sprintf("%.5f, %.5f", lat, lng), Lat: lat, Lng: lng}, nil
	}

	var raw struct {
		DisplayName string           `json:"display_name"`
		Name        string           `json:"name"`
		Error       string           `json:"error"`
		Address     nominatimAddress `json:"address"`
	}
	if err := json.Unmarshal(bodyBytes, &raw); err != nil || raw.Error != "" {
		return &ReverseGeocodeResult{Address: fmt.Sprintf("%.5f, %.5f", lat, lng), Lat: lat, Lng: lng}, nil
	}

	formatted, houseNumber, road, suburb, city, postcode := formatNominatimAddress(raw.Name, raw.Address, raw.DisplayName)
	if formatted == "" {
		formatted = fmt.Sprintf("%.5f, %.5f", lat, lng)
	}
	result := &ReverseGeocodeResult{
		Address:     formatted,
		HouseNumber: houseNumber,
		Road:        road,
		Suburb:      suburb,
		City:        city,
		Postcode:    postcode,
		CountryCode: strings.ToUpper(strings.TrimSpace(raw.Address.CountryCode)),
		CountryName: strings.TrimSpace(raw.Address.Country),
		Lat:         lat,
		Lng:         lng,
	}

	if s.rdb != nil && result.Address != "" {
		if bytes, err := json.Marshal(result); err == nil {
			_ = s.rdb.Set(ctx, cacheKey, string(bytes), 7*24*time.Hour).Err()
		}
	}
	return result, nil
}

var ukPostcodeRe = regexp.MustCompile(`(?i)\b([A-Z]{1,2}\d[A-Z\d]?\s*\d[A-Z]{2})\b`)

// synthesizeUKPostcodeFallback builds a clean, non-duplicative DisplayName like
// "14 Richmond Road, Romford, RM1 2DX" when Nominatim misses a house-level match.
func synthesizeUKPostcodeFallback(streetPart string, pcLoc *GeocodeLocation) GeocodeLocation {
	synth := *pcLoc
	cleanStreet := strings.Trim(strings.TrimSpace(streetPart), ",; ")
	if cleanStreet == "" {
		return synth
	}
	lowerStreet := strings.ToLower(cleanStreet)
	parts := []string{cleanStreet}
	if pcLoc.City != "" && !strings.Contains(lowerStreet, strings.ToLower(pcLoc.City)) {
		parts = append(parts, pcLoc.City)
	}
	if pcLoc.Postcode != "" && !strings.Contains(lowerStreet, strings.ToLower(pcLoc.Postcode)) {
		parts = append(parts, pcLoc.Postcode)
	}
	synth.DisplayName = strings.Join(parts, ", ")
	return synth
}

// resolveUKPostcode resolves a UK postcode (e.g. "RM1 2DX") from Redis cache,
// local uk_postcodes table, or api.postcodes.io so UK postcodes never depend on Nominatim.
func (s *logisticsService) resolveUKPostcode(ctx context.Context, rawPostcode string) *GeocodeLocation {
	compact := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(rawPostcode), " ", ""))
	if len(compact) < 5 || len(compact) > 7 {
		return nil
	}
	cacheKey := "geocode:ukpc:v1:" + compact
	if s.rdb != nil {
		if cached, err := s.rdb.Get(ctx, cacheKey).Result(); err == nil && cached != "" {
			var loc GeocodeLocation
			if err := json.Unmarshal([]byte(cached), &loc); err == nil && loc.Lat != 0 {
				return &loc
			}
		}
	}

	var resolved *GeocodeLocation
	// 1. Offline local uk_postcodes table
	if s.db != nil {
		var row struct {
			Postcode      string  `gorm:"column:postcode"`
			Lat           float64 `gorm:"column:latitude"`
			Lng           float64 `gorm:"column:longitude"`
			City          string  `gorm:"column:city"`
			AdminDistrict string  `gorm:"column:admin_district"`
			Ward          string  `gorm:"column:ward"`
		}
		if err := s.db.WithContext(ctx).Raw(`
			SELECT postcode, latitude, longitude,
			       COALESCE(city, '') AS city,
			       COALESCE(admin_district, '') AS admin_district,
			       COALESCE(ward, '') AS ward
			FROM uk_postcodes
			WHERE REPLACE(UPPER(postcode), ' ', '') = ?
			LIMIT 1
		`, compact).Scan(&row).Error; err == nil && row.Postcode != "" && (row.Lat != 0 || row.Lng != 0) {
			city := strings.TrimSpace(row.City)
			if city == "" {
				city = strings.TrimSpace(row.AdminDistrict)
			}
			parts := []string{strings.ToUpper(strings.TrimSpace(row.Postcode))}
			if row.Ward != "" && !strings.EqualFold(row.Ward, city) {
				parts = append(parts, strings.TrimSpace(row.Ward))
			}
			if city != "" {
				parts = append(parts, city)
			}
			parts = append(parts, "United Kingdom")
			resolved = &GeocodeLocation{
				DisplayName: strings.Join(parts, ", "),
				Suburb:      strings.TrimSpace(row.Ward),
				City:        city,
				Postcode:    strings.ToUpper(strings.TrimSpace(row.Postcode)),
				CountryCode: "GB",
				Lat:         row.Lat,
				Lng:         row.Lng,
			}
		}
	}

	// 2. Fallback to api.postcodes.io
	if resolved == nil {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.postcodes.io/postcodes/"+url.PathEscape(compact), nil)
		if err == nil {
			req.Header.Set("User-Agent", "KAZI-SuperApp/1.0 (contact@kaziai.tech)")
			client := &http.Client{Timeout: 3500 * time.Millisecond}
			if resp, err := client.Do(req); err == nil {
				defer resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					var pcResp struct {
						Status int `json:"status"`
						Result *struct {
							Postcode      string  `json:"postcode"`
							Latitude      float64 `json:"latitude"`
							Longitude     float64 `json:"longitude"`
							AdminDistrict string  `json:"admin_district"`
							AdminWard     string  `json:"admin_ward"`
							Parish        string  `json:"parish"`
							Region        string  `json:"region"`
						} `json:"result"`
					}
					if b, err := io.ReadAll(resp.Body); err == nil {
						if err := json.Unmarshal(b, &pcResp); err == nil && pcResp.Result != nil && (pcResp.Result.Latitude != 0 || pcResp.Result.Longitude != 0) {
							r := pcResp.Result
							city := strings.TrimSpace(r.AdminDistrict)
							if city == "" {
								city = strings.TrimSpace(r.Region)
							}
							suburb := strings.TrimSpace(r.AdminWard)
							if suburb == "" {
								suburb = strings.TrimSpace(r.Parish)
							}
							parts := []string{strings.ToUpper(strings.TrimSpace(r.Postcode))}
							if suburb != "" && !strings.EqualFold(suburb, city) {
								parts = append(parts, suburb)
							}
							if city != "" {
								parts = append(parts, city)
							}
							if r.Region != "" && !strings.EqualFold(r.Region, city) {
								parts = append(parts, strings.TrimSpace(r.Region))
							}
							resolved = &GeocodeLocation{
								DisplayName: strings.Join(parts, ", "),
								Suburb:      suburb,
								City:        city,
								Postcode:    strings.ToUpper(strings.TrimSpace(r.Postcode)),
								CountryCode: "GB",
								Lat:         r.Latitude,
								Lng:         r.Longitude,
							}
						}
					}
				}
			}
		}
	}

	if resolved != nil && s.rdb != nil {
		if b, err := json.Marshal(resolved); err == nil {
			_ = s.rdb.Set(ctx, cacheKey, string(b), 30*24*time.Hour).Err()
		}
	}
	return resolved
}

// fetchPhoton queries OpenStreetMap's Photon prefix-autocomplete engine (photon.komoot.io)
// when Nominatim returns 0 results (e.g. while the user is mid-word typing "14 Richmond Road, Rush Gre").
func fetchPhoton(ctx context.Context, q string, biasLat, biasLng *float64, countryFilter string) []GeocodeLocation {
	q = strings.TrimSpace(q)
	if len(q) < 2 {
		return nil
	}
	u := fmt.Sprintf("https://photon.komoot.io/api/?q=%s&limit=8", url.QueryEscape(q))
	if biasLat != nil && biasLng != nil {
		u += fmt.Sprintf("&lat=%f&lon=%f", *biasLat, *biasLng)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("User-Agent", "KAZI-SuperApp/1.0 (contact@kaziai.tech)")
	client := &http.Client{Timeout: 4 * time.Second}
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil && resp.Body != nil {
			resp.Body.Close()
		}
		return nil
	}
	defer resp.Body.Close()

	var fc struct {
		Features []struct {
			Geometry struct {
				Coordinates []float64 `json:"coordinates"` // [lon, lat]
			} `json:"geometry"`
			Properties struct {
				Name        string `json:"name"`
				HouseNumber string `json:"housenumber"`
				Street      string `json:"street"`
				District    string `json:"district"`
				Locality    string `json:"locality"`
				City        string `json:"city"`
				County      string `json:"county"`
				Postcode    string `json:"postcode"`
				CountryCode string `json:"countrycode"`
			} `json:"properties"`
		} `json:"features"`
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil || json.Unmarshal(b, &fc) != nil {
		return nil
	}

	var matched, fallback []GeocodeLocation
	for _, f := range fc.Features {
		if len(f.Geometry.Coordinates) < 2 {
			continue
		}
		lng, lat := f.Geometry.Coordinates[0], f.Geometry.Coordinates[1]
		if lat < -90 || lat > 90 || lng < -180 || lng > 180 {
			continue
		}
		p := f.Properties
		road := strings.TrimSpace(p.Street)
		if road == "" {
			road = strings.TrimSpace(p.Name)
		}
		suburb := strings.TrimSpace(p.District)
		if suburb == "" {
			suburb = strings.TrimSpace(p.Locality)
		}
		city := strings.TrimSpace(p.City)
		if city == "" {
			city = strings.TrimSpace(p.County)
		}
		pc := strings.ToUpper(strings.TrimSpace(p.Postcode))
		cc := strings.ToUpper(strings.TrimSpace(p.CountryCode))

		var parts []string
		if p.HouseNumber != "" && road != "" {
			parts = append(parts, strings.TrimSpace(p.HouseNumber)+" "+road)
		} else if road != "" {
			parts = append(parts, road)
		}
		if suburb != "" && !strings.EqualFold(suburb, road) {
			parts = append(parts, suburb)
		}
		if city != "" && !strings.EqualFold(city, suburb) {
			parts = append(parts, city)
		}
		if pc != "" {
			parts = append(parts, pc)
		}
		if len(parts) == 0 {
			continue
		}
		loc := GeocodeLocation{
			DisplayName: strings.Join(parts, ", "),
			HouseNumber: strings.TrimSpace(p.HouseNumber),
			Road:        road,
			Suburb:      suburb,
			City:        city,
			Postcode:    pc,
			CountryCode: cc,
			Lat:         lat,
			Lng:         lng,
		}
		if countryFilter == "" || strings.EqualFold(cc, countryFilter) {
			matched = append(matched, loc)
		} else {
			fallback = append(fallback, loc)
		}
	}
	if len(matched) > 0 {
		return matched
	}
	return fallback
}

func (s *logisticsService) GeocodeSearch(ctx context.Context, query string, biasLat, biasLng *float64, lang, countryCode string) ([]GeocodeLocation, error) {
	trimmed := strings.TrimSpace(query)
	if len(trimmed) < 2 {
		return []GeocodeLocation{}, nil
	}

	acceptLang := resolveAcceptLanguage(lang)
	normalized := normalizeGeocodeQuery(trimmed)
	propPrefix, propRest, propUseComma := extractLeadingPropertyNumber(trimmed)

	cc := strings.ToLower(strings.TrimSpace(countryCode))
	if len(cc) != 2 || cc == "al" {
		cc = ""
	}
	// Caller location & country bias results cleanly; include country in cache key.
	cacheKey := fmt.Sprintf("geocode:search:v5:%s:%s:%s", cc, url.QueryEscape(strings.ToLower(normalized)), url.QueryEscape(acceptLang))
	if biasLat != nil && biasLng != nil {
		cacheKey = fmt.Sprintf("%s:%.0f:%.0f", cacheKey, *biasLat, *biasLng)
	}
	if s.rdb != nil {
		if cached, err := s.rdb.Get(ctx, cacheKey).Result(); err == nil && cached != "" {
			var results []GeocodeLocation
			if err := json.Unmarshal([]byte(cached), &results); err == nil && len(results) > 0 {
				return results, nil
			}
		}
	}

	// 1. Offline Google Plus Code (Open Location Code) — instant pinpoint resolution
	if plusResults := s.tryResolvePlusCode(ctx, trimmed, biasLat, biasLng, lang, cc); len(plusResults) > 0 {
		if s.rdb != nil {
			if bytes, err := json.Marshal(plusResults); err == nil {
				_ = s.rdb.Set(ctx, cacheKey, string(bytes), 7*24*time.Hour).Err()
			}
		}
		return plusResults, nil
	}

	// 2. Optional Google Places Autocomplete + Details (when GOOGLE_MAPS_API_KEY is configured)
	if gResults := fetchGooglePlaces(ctx, trimmed, biasLat, biasLng, lang, cc); len(gResults) > 0 {
		if s.rdb != nil {
			if bytes, err := json.Marshal(gResults); err == nil {
				_ = s.rdb.Set(ctx, cacheKey, string(bytes), 7*24*time.Hour).Err()
			}
		}
		return gResults, nil
	}

	// 3. Bangladesh 4-digit postcodes (e.g. "1205", "1212", "4000")
	if bdPostcodeRe.MatchString(trimmed) && (cc == "" || cc == "bd") {
		if bdResults := s.resolveBDPostcode(ctx, trimmed, acceptLang); len(bdResults) > 0 {
			if s.rdb != nil {
				if bytes, err := json.Marshal(bdResults); err == nil {
					_ = s.rdb.Set(ctx, cacheKey, string(bytes), 7*24*time.Hour).Err()
				}
			}
			return bdResults, nil
		}
	}

	// 4. UK outward / partial postcodes (e.g. "E1", "SW1A", "RM1", "E1 6")
	if ukOutwardOrPartialRe.MatchString(trimmed) && !ukPostcodeRe.MatchString(trimmed) {
		if ukPartial := s.resolveUKPartialOrOutward(ctx, trimmed); len(ukPartial) > 0 {
			if s.rdb != nil {
				if bytes, err := json.Marshal(ukPartial); err == nil {
					_ = s.rdb.Set(ctx, cacheKey, string(bytes), 7*24*time.Hour).Err()
				}
			}
			return ukPartial, nil
		}
	}

	// Detect UK postcode regardless of active topbar/store country (e.g. admin on BD topbar
	// editing a UK store with "14 Richmond Road, Romford, RM1 2DX" or standalone "RM1 2DX").
	var ukPCLoc *GeocodeLocation
	var ukStreetPart string
	if m := ukPostcodeRe.FindStringSubmatch(trimmed); len(m) > 1 {
		if pcLoc := s.resolveUKPostcode(ctx, m[1]); pcLoc != nil {
			ukPCLoc = pcLoc
			cc = "gb"
			stripped := ukPostcodeRe.ReplaceAllString(trimmed, "")
			stripped = strings.Trim(strings.TrimSpace(stripped), ",; ")
			ukStreetPart = stripped
			// Tighten proximity bias to the postcode centroid (~8km box)
			latCopy, lngCopy := pcLoc.Lat, pcLoc.Lng
			biasLat, biasLng = &latCopy, &lngCopy
		}
	}

	fetchNominatim := func(q string, boxDelta float64, countryFilter string) []GeocodeLocation {
		searchURL := fmt.Sprintf("https://nominatim.openstreetmap.org/search?format=jsonv2&q=%s&limit=10&addressdetails=1",
			url.QueryEscape(q))
		// Only apply countrycodes when explicitly scoped to a verified UK postcode lookup;
		// general free-text queries stay worldwide (Google-Maps-grade) using soft viewbox bias.
		if countryFilter != "" {
			searchURL += fmt.Sprintf("&countrycodes=%s", url.QueryEscape(countryFilter))
		}
		if biasLat != nil && biasLng != nil && boxDelta > 0 {
			searchURL += fmt.Sprintf("&viewbox=%f,%f,%f,%f&bounded=0",
				*biasLng-boxDelta, *biasLat+boxDelta, *biasLng+boxDelta, *biasLat-boxDelta)
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, searchURL, nil)
		if err != nil {
			return nil
		}
		req.Header.Set("User-Agent", "KAZI-SuperApp/1.0 (dev@kazi.local; contact@kazi.app)")
		req.Header.Set("Accept-Language", acceptLang)

		client := &http.Client{Timeout: 6 * time.Second}
		resp, err := client.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil && resp.Body != nil {
				resp.Body.Close()
			}
			return nil
		}
		defer resp.Body.Close()

		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil
		}

		var rawList []struct {
			DisplayName string           `json:"display_name"`
			Name        string           `json:"name"`
			Lat         string           `json:"lat"`
			Lon         string           `json:"lon"`
			Address     nominatimAddress `json:"address"`
		}
		if err := json.Unmarshal(bodyBytes, &rawList); err != nil {
			return nil
		}

		results := make([]GeocodeLocation, 0, len(rawList))
		for _, item := range rawList {
			var lat, lng float64
			fmt.Sscanf(item.Lat, "%f", &lat)
			fmt.Sscanf(item.Lon, "%f", &lng)
			if lat >= -90.0 && lat <= 90.0 && lng >= -180.0 && lng <= 180.0 {
				formatted, houseNumber, road, suburb, city, postcode := formatNominatimAddress(item.Name, item.Address, item.DisplayName)
				results = append(results, GeocodeLocation{
					DisplayName: formatted,
					HouseNumber: houseNumber,
					Road:        road,
					Suburb:      suburb,
					City:        city,
					Postcode:    postcode,
					CountryCode: strings.ToUpper(strings.TrimSpace(item.Address.CountryCode)),
					Lat:         lat,
					Lng:         lng,
				})
			}
		}
		return results
	}

	var results []GeocodeLocation
	if ukPCLoc != nil {
		if ukStreetPart == "" {
			// Standalone UK postcode (e.g. "RM1 2DX"): return exact centroid immediately at #1
			results = []GeocodeLocation{*ukPCLoc}
		} else {
			// Street + UK postcode: search Nominatim tightly biased around the postcode centroid
			results = fetchNominatim(ukStreetPart+", "+ukPCLoc.Postcode, 0.08, "gb")
			if len(results) == 0 && ukPCLoc.City != "" {
				results = fetchNominatim(ukStreetPart+", "+ukPCLoc.City, 0.08, "gb")
			}
			if len(results) == 0 {
				results = fetchNominatim(ukStreetPart, 0.08, "gb")
			}
			if len(results) == 0 && propPrefix != "" && len(propRest) >= 2 {
				cleanRest := strings.Trim(strings.TrimSpace(ukPostcodeRe.ReplaceAllString(propRest, "")), ",; ")
				if cleanRest != "" {
					results = fetchNominatim(cleanRest+", "+ukPCLoc.Postcode, 0.08, "gb")
					if len(results) == 0 {
						results = fetchNominatim(cleanRest, 0.08, "gb")
					}
				}
			}
			// Ensure every hit inherits the verified UK postcode if Nominatim omitted it
			for i := range results {
				if results[i].Postcode == "" {
					results[i].Postcode = ukPCLoc.Postcode
				}
				if results[i].City == "" {
					results[i].City = ukPCLoc.City
				}
			}
			// If Nominatim returned nothing (or was rate-limited), synthesize clean #1 from postcode centroid
			if len(results) == 0 {
				results = []GeocodeLocation{synthesizeUKPostcodeFallback(ukStreetPart, ukPCLoc)}
			}
		}
	} else {
		// Worldwide Google-Maps-grade search: query Nominatim (unrestricted, soft viewbox bias)
		// and Photon in parallel so cross-country streets/postcodes (e.g. UK from BD) resolve
		// immediately without hitting countrycodes hard-locks or sequential Nominatim 429 limits.
		var nomRes, photonRes []GeocodeLocation
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			nomRes = fetchNominatim(trimmed, 5.0, "")
			if len(nomRes) == 0 && normalized != trimmed {
				nomRes = fetchNominatim(normalized, 5.0, "")
			}
			if len(nomRes) == 0 && propPrefix != "" && len(propRest) >= 2 {
				nomRes = fetchNominatim(propRest, 5.0, "")
			}
		}()
		go func() {
			defer wg.Done()
			photonRes = fetchPhoton(ctx, trimmed, biasLat, biasLng, "")
			if len(photonRes) == 0 && propPrefix != "" && len(propRest) >= 2 {
				photonRes = fetchPhoton(ctx, propRest, biasLat, biasLng, "")
			}
		}()
		wg.Wait()

		// Merge Nominatim first (richer postcode/city details), then non-duplicate Photon hits
		results = append(results, nomRes...)
		for _, pLoc := range photonRes {
			dup := false
			for _, existing := range results {
				if math.Abs(existing.Lat-pLoc.Lat) < 0.002 && math.Abs(existing.Lng-pLoc.Lng) < 0.002 {
					dup = true
					break
				}
			}
			if !dup {
				results = append(results, pLoc)
			}
		}
	}
	if propPrefix != "" && len(results) > 0 {
		results = applyLeadingPropertyNumber(results, propPrefix, propUseComma)
	}

	// Soft proximity ranking: prefer results matching the caller's country ONLY when results
	// actually exist in that country AND the query doesn't name a different city/country.
	// Within the same relevance tier, sort by distance to biasLat/biasLng.
	if biasLat != nil && biasLng != nil && len(results) > 1 {
		lowerTrim := strings.ToLower(trimmed)
		scoreMatch := func(loc GeocodeLocation) int {
			score := 0
			if loc.Postcode != "" {
				score += 1
			}
			if loc.City != "" && strings.Contains(lowerTrim, strings.ToLower(loc.City)) {
				score += 4
			}
			if loc.Suburb != "" && strings.Contains(lowerTrim, strings.ToLower(loc.Suburb)) {
				score += 3
			}
			if loc.Road != "" && strings.Contains(lowerTrim, strings.ToLower(loc.Road)) {
				score += 3
			}
			return score
		}
		sort.SliceStable(results, func(i, j int) bool {
			si, sj := scoreMatch(results[i]), scoreMatch(results[j])
			if si != sj {
				return si > sj
			}
			return haversineDistance(*biasLat, *biasLng, results[i].Lat, results[i].Lng) <
				haversineDistance(*biasLat, *biasLng, results[j].Lat, results[j].Lng)
		})
	}

	// Internal dictionary: last-resort offline fallback only (Nominatim unreachable / 0 results
	// for a known place). Not used to override real Nominatim matches — when the caller's
	// location is known, the viewbox bias above already resolves ambiguous same-named places
	// (e.g. "Domar" existing in both Nilphamari and Tibet) toward wherever the caller actually is.
	if len(results) == 0 {
		lowerQ := strings.ToLower(normalized)
		localDictionary := []GeocodeLocation{
			{DisplayName: "Domar, Nilphamari", Lat: 26.1044, Lng: 88.8354},
			{DisplayName: "Saidpur, Nilphamari", Lat: 25.7787, Lng: 88.8974},
			{DisplayName: "Jaldhaka, Nilphamari", Lat: 26.0094, Lng: 89.0232},
			{DisplayName: "Dimla, Nilphamari", Lat: 26.1287, Lng: 88.9287},
			{DisplayName: "Kishoreganj, Nilphamari", Lat: 25.9100, Lng: 89.0294},
			{DisplayName: "Nilphamari Sadar", Lat: 25.9318, Lng: 88.8475},
			{DisplayName: "Rangpur Sadar", Lat: 25.7439, Lng: 89.2752},
			{DisplayName: "Dinajpur Sadar", Lat: 25.6279, Lng: 88.6332},
			{DisplayName: "Panchagarh Sadar", Lat: 26.3354, Lng: 88.5517},
			{DisplayName: "Thakurgaon Sadar", Lat: 26.0337, Lng: 88.4617},
			{DisplayName: "Bogura Sadar", Lat: 24.8465, Lng: 89.3777},
			{DisplayName: "Dhanmondi, Dhaka", Lat: 23.7512, Lng: 90.3742},
			{DisplayName: "Gulshan, Dhaka", Lat: 23.7808, Lng: 90.4168},
			{DisplayName: "Banani, Dhaka", Lat: 23.7937, Lng: 90.4066},
			{DisplayName: "Uttara, Dhaka", Lat: 23.8682, Lng: 90.4003},
			{DisplayName: "Mirpur, Dhaka", Lat: 23.8069, Lng: 90.3687},
			{DisplayName: "London, United Kingdom", Lat: 51.5074, Lng: -0.1278},
			{DisplayName: "Dubai, United Arab Emirates", Lat: 25.2048, Lng: 55.2708},
			{DisplayName: "New York, USA", Lat: 40.7128, Lng: -74.0060},
		}
		var dictMatches []GeocodeLocation
		for _, loc := range localDictionary {
			locName := strings.ToLower(loc.DisplayName)
			if strings.Contains(locName, lowerQ) || strings.Contains(lowerQ, strings.Split(locName, ",")[0]) {
				dictMatches = append(dictMatches, loc)
			}
		}
		// Prefer a known local match over Nominatim's same-name-wrong-country
		// hits; only keep the foreign results if nothing local matched.
		if len(dictMatches) > 0 {
			results = dictMatches
		}
	}

	if s.rdb != nil && len(results) > 0 {
		if bytes, err := json.Marshal(results); err == nil {
			_ = s.rdb.Set(ctx, cacheKey, string(bytes), 7*24*time.Hour).Err()
		}
	}

	return results, nil
}

func rideMatchesDriverVehicle(driverVehicle, rideVehicle string) bool {
	dv := strings.ToLower(strings.TrimSpace(driverVehicle))
	rv := strings.ToLower(strings.TrimSpace(rideVehicle))
	switch rv {
	case "bike":
		return dv == "motorcycle" || dv == "bicycle" || dv == "scooter" || dv == "ev_bike"
	case "car", "premium":
		return dv == "car" || dv == "ev_car"
	case "shuttle":
		return dv == "van" || dv == "truck" || dv == "car"
	default:
		return false
	}
}

// ── Helpers ─────────────────────────────────────────────────────────

func strPtrIfNotEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func haversineDistance(lat1, lng1, lat2, lng2 float64) float64 {
	const R = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180
	dLng := (lng2 - lng1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}

func formatLatLng(lat, lng float64) string {
	return fmt.Sprintf("%.4f, %.4f", lat, lng)
}
