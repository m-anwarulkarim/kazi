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
	"sort"
	"strings"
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
// variants of Bengali place-name endings (e.g. "-gonj"/"-gunj" for গঞ্জ,
// "-pore"/"-poor" for পুর) to the single spelling Nominatim actually indexes.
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

func (s *logisticsService) GeocodeSearch(ctx context.Context, query string, biasLat, biasLng *float64) ([]GeocodeLocation, error) {
	trimmed := strings.TrimSpace(query)
	if len(trimmed) < 2 {
		return []GeocodeLocation{}, nil
	}

	normalized := normalizeGeocodeQuery(trimmed)

	// Caller location biases results (country-agnostic "near me" ranking) instead of being
	// baked into the cache key — the same place name should resolve the same way for everyone
	// searching from roughly the same area, so round to ~1 degree for a shared cache bucket.
	cacheKey := fmt.Sprintf("geocode:search:%s", url.QueryEscape(strings.ToLower(normalized)))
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

	fetchNominatim := func(q string) []GeocodeLocation {
		searchURL := fmt.Sprintf("https://nominatim.openstreetmap.org/search?format=json&q=%s&limit=6&addressdetails=1",
			url.QueryEscape(q))
		// Soft proximity bias (not a country filter): bounded=0 means Nominatim prefers results
		// near the caller's location but still returns real matches anywhere else on Earth.
		if biasLat != nil && biasLng != nil {
			searchURL += fmt.Sprintf("&viewbox=%f,%f,%f,%f&bounded=0",
				*biasLng-5, *biasLat+5, *biasLng+5, *biasLat-5)
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, searchURL, nil)
		if err != nil {
			return nil
		}
		req.Header.Set("User-Agent", "KAZI-SuperApp/1.0 (dev@kazi.local; contact@kazi.app)")
		req.Header.Set("Accept-Language", "bn,en;q=0.8")

		client := &http.Client{Timeout: 4 * time.Second}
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
			DisplayName string `json:"display_name"`
			Lat         string `json:"lat"`
			Lon         string `json:"lon"`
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
				parts := strings.Split(item.DisplayName, ",")
				shortName := item.DisplayName
				if len(parts) > 3 {
					shortName = strings.TrimSpace(strings.Join(parts[:3], ", "))
				}
				results = append(results, GeocodeLocation{
					DisplayName: shortName,
					Lat:         lat,
					Lng:         lng,
				})
			}
		}
		return results
	}

	results := fetchNominatim(normalized)
	if len(results) == 0 && normalized != trimmed {
		results = fetchNominatim(trimmed)
	}

	// Nominatim's own relevance ranking doesn't always put the nearest match first even with
	// a viewbox bias (e.g. a more "prominent" same-named place worldwide can still rank above
	// a closer, smaller one). Re-sort by actual distance to the caller when we know where they
	// are, so "Domar" searched from Nilphamari surfaces the Nilphamari Domar first, not Tibet's.
	if biasLat != nil && biasLng != nil && len(results) > 1 {
		sort.SliceStable(results, func(i, j int) bool {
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
