package logistics

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

// ── 1. Offline Google Plus Code (Open Location Code) Decoder ────────────────────

const olcAlphabet = "23456789CFGHJMPQRVWX"

var (
	olcFullRe  = regexp.MustCompile(`(?i)\b([23456789CFGHJMPQRVWX]{8}\+[23456789CFGHJMPQRVWX]{2,3})\b`)
	olcShortRe = regexp.MustCompile(`(?i)\b([23456789CFGHJMPQRVWX]{4,6}\+[23456789CFGHJMPQRVWX]{2,3})\b`)
	// UK outward or partial postcode (e.g. "E1", "SW1A", "RM1", "E1 6", "E1 6A", "RM1 2DX")
	ukOutwardOrPartialRe = regexp.MustCompile(`(?i)^([A-Z]{1,2}\d[A-Z\d]?)(\s*\d?[A-Z]{0,2})?$`)
	bdPostcodeRe         = regexp.MustCompile(`^\d{4}$`)
)

func olcCharVal(c byte) int {
	return strings.IndexByte(olcAlphabet, c)
}

func olcEncodePair(lat, lng float64, pairLen int) string {
	// Normalize lat to [0, 180), lng to [0, 360)
	latAdj := lat + 90.0
	if latAdj < 0 {
		latAdj = 0
	}
	if latAdj >= 180 {
		latAdj = 179.999999
	}
	lngAdj := lng + 180.0
	for lngAdj < 0 {
		lngAdj += 360
	}
	for lngAdj >= 360 {
		lngAdj -= 360
	}

	res := []float64{20.0, 1.0, 0.05, 0.0025, 0.000125}
	var b strings.Builder
	for i := 0; i < pairLen && i < len(res); i++ {
		latDigit := int(math.Floor(latAdj / res[i]))
		lngDigit := int(math.Floor(lngAdj / res[i]))
		if latDigit >= 20 {
			latDigit = 19
		}
		if lngDigit >= 20 {
			lngDigit = 19
		}
		b.WriteByte(olcAlphabet[latDigit])
		b.WriteByte(olcAlphabet[lngDigit])
		latAdj -= float64(latDigit) * res[i]
		lngAdj -= float64(lngDigit) * res[i]
	}
	return b.String()
}

func decodeFullOLC(code string) (lat, lng float64, ok bool) {
	clean := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), "+", ""))
	if len(clean) < 10 {
		return 0, 0, false
	}
	res := []float64{20.0, 1.0, 0.05, 0.0025, 0.000125}
	latLo, lngLo := 0.0, 0.0
	latRes, lngRes := 0.000125, 0.000125
	for i := 0; i < 5; i++ {
		lv := olcCharVal(clean[i*2])
		gv := olcCharVal(clean[i*2+1])
		if lv < 0 || gv < 0 {
			return 0, 0, false
		}
		latLo += float64(lv) * res[i]
		lngLo += float64(gv) * res[i]
	}
	// Optional 11th+ grid refinement characters (4x5 grid per char)
	for i := 10; i < len(clean) && i < 15; i++ {
		v := olcCharVal(clean[i])
		if v < 0 {
			return 0, 0, false
		}
		row := v / 4
		col := v % 4
		latRes /= 5.0
		lngRes /= 4.0
		latLo += float64(row) * latRes
		lngLo += float64(col) * lngRes
	}
	lat = latLo + latRes/2.0 - 90.0
	lng = lngLo + lngRes/2.0 - 180.0
	if lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return 0, 0, false
	}
	return lat, lng, true
}

func recoverAndDecodeShortOLC(shortCode string, refLat, refLng float64) (lat, lng float64, fullCode string, ok bool) {
	upper := strings.ToUpper(strings.TrimSpace(shortCode))
	plusIdx := strings.IndexByte(upper, '+')
	if plusIdx < 2 || plusIdx >= 8 || plusIdx%2 != 0 {
		return 0, 0, "", false
	}
	padLen := 8 - plusIdx
	prefix := olcEncodePair(refLat, refLng, padLen/2)
	fullCode = prefix + upper
	lat, lng, ok = decodeFullOLC(fullCode)
	if !ok {
		return 0, 0, "", false
	}
	// Official OLC nearest-recovery adjustment
	resolution := math.Pow(20.0, 2.0-float64(padLen/2))
	halfRes := resolution / 2.0
	if refLat+halfRes < lat && lat-resolution >= -90 {
		lat -= resolution
	} else if refLat-halfRes > lat && lat+resolution <= 90 {
		lat += resolution
	}
	if refLng+halfRes < lng {
		lng -= resolution
	} else if refLng-halfRes > lng {
		lng += resolution
	}
	return lat, lng, fullCode, true
}

func (s *logisticsService) tryResolvePlusCode(ctx context.Context, trimmed string, biasLat, biasLng *float64, lang, cc string) []GeocodeLocation {
	var code string
	var isShort bool
	if m := olcFullRe.FindStringSubmatch(trimmed); len(m) > 1 {
		code = strings.ToUpper(m[1])
		isShort = false
	} else if m := olcShortRe.FindStringSubmatch(trimmed); len(m) > 1 {
		code = strings.ToUpper(m[1])
		isShort = true
	} else {
		return nil
	}

	var lat, lng float64
	var ok bool
	if !isShort {
		lat, lng, ok = decodeFullOLC(code)
	} else {
		refLat, refLng := 23.8103, 90.4125 // Dhaka default
		if cc == "gb" {
			refLat, refLng = 51.5074, -0.1278 // London default
		} else if cc == "us" {
			refLat, refLng = 40.7128, -74.0060
		}
		if biasLat != nil && biasLng != nil && (*biasLat != 0 || *biasLng != 0) {
			refLat, refLng = *biasLat, *biasLng
		} else {
			// If user typed a locality alongside short code (e.g. "Q8X9+4M Dhaka"), resolve locality via Nominatim
			locality := strings.Trim(strings.TrimSpace(olcShortRe.ReplaceAllString(trimmed, "")), ",; ")
			if len(locality) >= 2 {
				if locs := fetchPhoton(ctx, locality, nil, nil, cc); len(locs) > 0 {
					refLat, refLng = locs[0].Lat, locs[0].Lng
				}
			}
		}
		lat, lng, _, ok = recoverAndDecodeShortOLC(code, refLat, refLng)
	}
	if !ok {
		return nil
	}

	display := fmt.Sprintf("%s (%.5f, %.5f)", code, lat, lng)
	var city, postcode, countryCode string
	if rev, err := s.ReverseGeocode(ctx, lat, lng, lang); err == nil && rev != nil {
		if strings.TrimSpace(rev.Address) != "" {
			display = fmt.Sprintf("%s — %s", code, strings.TrimSpace(rev.Address))
		}
		city = rev.City
		postcode = rev.Postcode
		countryCode = strings.ToUpper(strings.TrimSpace(rev.CountryCode))
	}
	return []GeocodeLocation{
		{
			DisplayName: display,
			City:        city,
			Postcode:    postcode,
			CountryCode: countryCode,
			Lat:         math.Round(lat*1e6) / 1e6,
			Lng:         math.Round(lng*1e6) / 1e6,
		},
	}
}

// ── 2. UK Outward & Partial Postcode Resolver ("E1", "SW1A", "RM1 2") ──────────

func (s *logisticsService) resolveUKPartialOrOutward(ctx context.Context, raw string) []GeocodeLocation {
	compact := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(raw), " ", ""))
	if len(compact) < 2 || len(compact) > 7 {
		return nil
	}
	cacheKey := "geocode:ukpartial:v1:" + compact
	if s.rdb != nil {
		if cached, err := s.rdb.Get(ctx, cacheKey).Result(); err == nil && cached != "" {
			var list []GeocodeLocation
			if json.Unmarshal([]byte(cached), &list) == nil && len(list) > 0 {
				return list
			}
		}
	}

	var results []GeocodeLocation
	seen := make(map[string]bool)
	addLoc := func(loc GeocodeLocation) {
		k := strings.ToUpper(strings.ReplaceAll(loc.Postcode, " ", ""))
		if k == "" {
			k = loc.DisplayName
		}
		if seen[k] {
			return
		}
		seen[k] = true
		results = append(results, loc)
	}

	// 1) Local uk_postcodes prefix search (instant offline)
	if s.db != nil {
		var rows []struct {
			Postcode string
			Lat      float64
			Lng      float64
			District string
			Town     string
			County   string
		}
		_ = s.db.WithContext(ctx).Raw(`
			SELECT postcode, lat, lng, COALESCE(district,'') AS district, COALESCE(town,'') AS town, COALESCE(county,'') AS county
			FROM uk_postcodes
			WHERE REPLACE(UPPER(postcode), ' ', '') LIKE ?
			ORDER BY postcode ASC
			LIMIT 6`, compact+"%").Scan(&rows).Error
		for _, r := range rows {
			if r.Lat == 0 && r.Lng == 0 {
				continue
			}
			city := r.Town
			if city == "" {
				city = r.District
			}
			parts := []string{r.Postcode}
			if r.Town != "" {
				parts = append(parts, r.Town)
			}
			if r.District != "" && !strings.EqualFold(r.District, r.Town) {
				parts = append(parts, r.District)
			}
			parts = append(parts, "UK")
			addLoc(GeocodeLocation{
				DisplayName: strings.Join(parts, ", "),
				Suburb:      r.District,
				City:        city,
				Postcode:    r.Postcode,
				CountryCode: "GB",
				Lat:         r.Lat,
				Lng:         r.Lng,
			})
		}
	}

	client := &http.Client{Timeout: 3500 * time.Millisecond}

	// 2) For 2–4 char outward codes (e.g. "E1", "SW1A", "RM1"), query postcodes.io/outcodes/{code}
	if len(compact) <= 4 {
		u := fmt.Sprintf("https://api.postcodes.io/outcodes/%s", url.PathEscape(compact))
		if req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil); err == nil {
			req.Header.Set("User-Agent", "KAZI-SuperApp/1.0")
			if resp, err := client.Do(req); err == nil {
				defer resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					var payload struct {
						Status int `json:"status"`
						Result struct {
							Outcode       string   `json:"outcode"`
							Latitude      float64  `json:"latitude"`
							Longitude     float64  `json:"longitude"`
							AdminDistrict []string `json:"admin_district"`
							AdminWard     []string `json:"admin_ward"`
							Country       []string `json:"country"`
						} `json:"result"`
					}
					if json.NewDecoder(resp.Body).Decode(&payload) == nil && payload.Status == 200 &&
						(payload.Result.Latitude != 0 || payload.Result.Longitude != 0) {
						district := ""
						if len(payload.Result.AdminDistrict) > 0 {
							district = payload.Result.AdminDistrict[0]
						}
						ward := ""
						if len(payload.Result.AdminWard) > 0 {
							ward = payload.Result.AdminWard[0]
						}
						parts := []string{payload.Result.Outcode}
						if ward != "" {
							parts = append(parts, ward)
						}
						if district != "" && !strings.EqualFold(district, ward) {
							parts = append(parts, district)
						}
						parts = append(parts, "United Kingdom")
						// Put exact outcode centroid first
						outLoc := GeocodeLocation{
							DisplayName: strings.Join(parts, ", "),
							Suburb:      ward,
							City:        district,
							Postcode:    payload.Result.Outcode,
							CountryCode: "GB",
							Lat:         payload.Result.Latitude,
							Lng:         payload.Result.Longitude,
						}
						results = append([]GeocodeLocation{outLoc}, results...)
						seen[strings.ToUpper(payload.Result.Outcode)] = true
					}
				}
			}
		}
	}

	// 3) If still fewer than 4 hits, call postcodes.io?q={compact}&limit=6 for autocomplete matches
	if len(results) < 4 {
		u := fmt.Sprintf("https://api.postcodes.io/postcodes?q=%s&limit=6", url.QueryEscape(compact))
		if req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil); err == nil {
			req.Header.Set("User-Agent", "KAZI-SuperApp/1.0")
			if resp, err := client.Do(req); err == nil {
				defer resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					var payload struct {
						Status int `json:"status"`
						Result []struct {
							Postcode      string  `json:"postcode"`
							Latitude      float64 `json:"latitude"`
							Longitude     float64 `json:"longitude"`
							AdminDistrict string  `json:"admin_district"`
							AdminWard     string  `json:"admin_ward"`
							Region        string  `json:"region"`
						} `json:"result"`
					}
					if json.NewDecoder(resp.Body).Decode(&payload) == nil && payload.Status == 200 {
						for _, item := range payload.Result {
							if item.Latitude == 0 && item.Longitude == 0 {
								continue
							}
							parts := []string{item.Postcode}
							if item.AdminWard != "" {
								parts = append(parts, item.AdminWard)
							}
							if item.AdminDistrict != "" && !strings.EqualFold(item.AdminDistrict, item.AdminWard) {
								parts = append(parts, item.AdminDistrict)
							}
							if item.Region != "" && !strings.EqualFold(item.Region, item.AdminDistrict) {
								parts = append(parts, item.Region)
							}
							addLoc(GeocodeLocation{
								DisplayName: strings.Join(parts, ", "),
								Suburb:      item.AdminWard,
								City:        item.AdminDistrict,
								Postcode:    item.Postcode,
								CountryCode: "GB",
								Lat:         item.Latitude,
								Lng:         item.Longitude,
							})
						}
					}
				}
			}
		}
	}

	if len(results) > 8 {
		results = results[:8]
	}
	if s.rdb != nil && len(results) > 0 {
		if b, err := json.Marshal(results); err == nil {
			_ = s.rdb.Set(ctx, cacheKey, string(b), 7*24*time.Hour).Err()
		}
	}
	return results
}

// ── 3. Bangladesh 4-Digit Postcode Resolver ("1205", "1212", "4000") ────────────

var majorBDPostcodes = map[string]GeocodeLocation{
	"1000": {DisplayName: "Motijheel, Dhaka 1000, Bangladesh", Suburb: "Motijheel", City: "Dhaka", Postcode: "1000", CountryCode: "BD", Lat: 23.7330, Lng: 90.4172},
	"1100": {DisplayName: "Old Dhaka (Sadarghat), Dhaka 1100, Bangladesh", Suburb: "Sadarghat", City: "Dhaka", Postcode: "1100", CountryCode: "BD", Lat: 23.7099, Lng: 90.4071},
	"1204": {DisplayName: "Jatrabari, Dhaka 1204, Bangladesh", Suburb: "Jatrabari", City: "Dhaka", Postcode: "1204", CountryCode: "BD", Lat: 23.7104, Lng: 90.4349},
	"1205": {DisplayName: "Dhanmondi, Dhaka 1205, Bangladesh", Suburb: "Dhanmondi", City: "Dhaka", Postcode: "1205", CountryCode: "BD", Lat: 23.7461, Lng: 90.3742},
	"1206": {DisplayName: "Dhaka Cantonment, Dhaka 1206, Bangladesh", Suburb: "Cantonment", City: "Dhaka", Postcode: "1206", CountryCode: "BD", Lat: 23.8151, Lng: 90.3995},
	"1207": {DisplayName: "Mohammadpur, Dhaka 1207, Bangladesh", Suburb: "Mohammadpur", City: "Dhaka", Postcode: "1207", CountryCode: "BD", Lat: 23.7662, Lng: 90.3589},
	"1209": {DisplayName: "Jigatola / Dhanmondi, Dhaka 1209, Bangladesh", Suburb: "Jigatola", City: "Dhaka", Postcode: "1209", CountryCode: "BD", Lat: 23.7388, Lng: 90.3712},
	"1211": {DisplayName: "Lalbagh, Dhaka 1211, Bangladesh", Suburb: "Lalbagh", City: "Dhaka", Postcode: "1211", CountryCode: "BD", Lat: 23.7190, Lng: 90.3881},
	"1212": {DisplayName: "Gulshan, Dhaka 1212, Bangladesh", Suburb: "Gulshan", City: "Dhaka", Postcode: "1212", CountryCode: "BD", Lat: 23.7925, Lng: 90.4078},
	"1213": {DisplayName: "Banani, Dhaka 1213, Bangladesh", Suburb: "Banani", City: "Dhaka", Postcode: "1213", CountryCode: "BD", Lat: 23.7937, Lng: 90.4066},
	"1214": {DisplayName: "Basabo / Sabujbagh, Dhaka 1214, Bangladesh", Suburb: "Basabo", City: "Dhaka", Postcode: "1214", CountryCode: "BD", Lat: 23.7419, Lng: 90.4310},
	"1215": {DisplayName: "Tejgaon / Farmgate, Dhaka 1215, Bangladesh", Suburb: "Tejgaon", City: "Dhaka", Postcode: "1215", CountryCode: "BD", Lat: 23.7575, Lng: 90.3897},
	"1216": {DisplayName: "Mirpur, Dhaka 1216, Bangladesh", Suburb: "Mirpur", City: "Dhaka", Postcode: "1216", CountryCode: "BD", Lat: 23.8069, Lng: 90.3687},
	"1217": {DisplayName: "Shantinagar / Ramna, Dhaka 1217, Bangladesh", Suburb: "Shantinagar", City: "Dhaka", Postcode: "1217", CountryCode: "BD", Lat: 23.7393, Lng: 90.4137},
	"1219": {DisplayName: "Khilgaon / Rampura, Dhaka 1219, Bangladesh", Suburb: "Khilgaon", City: "Dhaka", Postcode: "1219", CountryCode: "BD", Lat: 23.7566, Lng: 90.4259},
	"1229": {DisplayName: "Khilkhet / Bashundhara, Dhaka 1229, Bangladesh", Suburb: "Bashundhara", City: "Dhaka", Postcode: "1229", CountryCode: "BD", Lat: 23.8191, Lng: 90.4526},
	"1230": {DisplayName: "Uttara, Dhaka 1230, Bangladesh", Suburb: "Uttara", City: "Dhaka", Postcode: "1230", CountryCode: "BD", Lat: 23.8759, Lng: 90.3795},
	"1340": {DisplayName: "Savar, Dhaka 1340, Bangladesh", Suburb: "Savar", City: "Dhaka", Postcode: "1340", CountryCode: "BD", Lat: 23.8583, Lng: 90.2667},
	"1400": {DisplayName: "Narayanganj 1400, Bangladesh", City: "Narayanganj", Postcode: "1400", CountryCode: "BD", Lat: 23.6238, Lng: 90.5000},
	"1700": {DisplayName: "Gazipur Sadar 1700, Bangladesh", City: "Gazipur", Postcode: "1700", CountryCode: "BD", Lat: 23.9999, Lng: 90.4203},
	"2200": {DisplayName: "Mymensingh Sadar 2200, Bangladesh", City: "Mymensingh", Postcode: "2200", CountryCode: "BD", Lat: 24.7471, Lng: 90.4203},
	"3100": {DisplayName: "Sylhet Sadar 3100, Bangladesh", City: "Sylhet", Postcode: "3100", CountryCode: "BD", Lat: 24.8949, Lng: 91.8687},
	"3500": {DisplayName: "Cumilla Sadar 3500, Bangladesh", City: "Cumilla", Postcode: "3500", CountryCode: "BD", Lat: 23.4607, Lng: 91.1809},
	"4000": {DisplayName: "Chattogram GPO 4000, Bangladesh", City: "Chattogram", Postcode: "4000", CountryCode: "BD", Lat: 22.3569, Lng: 91.7832},
	"4203": {DisplayName: "Nasirabad / GEC, Chattogram 4203, Bangladesh", Suburb: "Nasirabad", City: "Chattogram", Postcode: "4203", CountryCode: "BD", Lat: 22.3596, Lng: 91.8215},
	"4700": {DisplayName: "Cox's Bazar 4700, Bangladesh", City: "Cox's Bazar", Postcode: "4700", CountryCode: "BD", Lat: 21.4272, Lng: 92.0058},
	"5000": {DisplayName: "Panchagarh Sadar 5000, Bangladesh", City: "Panchagarh", Postcode: "5000", CountryCode: "BD", Lat: 26.3354, Lng: 88.5517},
	"5100": {DisplayName: "Thakurgaon Sadar 5100, Bangladesh", City: "Thakurgaon", Postcode: "5100", CountryCode: "BD", Lat: 26.0337, Lng: 88.4617},
	"5200": {DisplayName: "Dinajpur Sadar 5200, Bangladesh", City: "Dinajpur", Postcode: "5200", CountryCode: "BD", Lat: 25.6279, Lng: 88.6332},
	"5300": {DisplayName: "Nilphamari Sadar 5300, Bangladesh", City: "Nilphamari", Postcode: "5300", CountryCode: "BD", Lat: 25.9318, Lng: 88.8475},
	"5310": {DisplayName: "Saidpur, Nilphamari 5310, Bangladesh", Suburb: "Saidpur", City: "Nilphamari", Postcode: "5310", CountryCode: "BD", Lat: 25.7787, Lng: 88.8974},
	"5340": {DisplayName: "Domar, Nilphamari 5340, Bangladesh", Suburb: "Domar", City: "Nilphamari", Postcode: "5340", CountryCode: "BD", Lat: 26.1044, Lng: 88.8354},
	"5400": {DisplayName: "Rangpur Sadar 5400, Bangladesh", City: "Rangpur", Postcode: "5400", CountryCode: "BD", Lat: 25.7439, Lng: 89.2752},
	"5800": {DisplayName: "Bogura Sadar 5800, Bangladesh", City: "Bogura", Postcode: "5800", CountryCode: "BD", Lat: 24.8465, Lng: 89.3777},
	"6000": {DisplayName: "Rajshahi GPO 6000, Bangladesh", City: "Rajshahi", Postcode: "6000", CountryCode: "BD", Lat: 24.3745, Lng: 88.6042},
	"8200": {DisplayName: "Barishal Sadar 8200, Bangladesh", City: "Barishal", Postcode: "8200", CountryCode: "BD", Lat: 22.7010, Lng: 90.3535},
	"9000": {DisplayName: "Khulna GPO 9000, Bangladesh", City: "Khulna", Postcode: "9000", CountryCode: "BD", Lat: 22.8456, Lng: 89.5403},
}

func (s *logisticsService) resolveBDPostcode(ctx context.Context, code, acceptLang string) []GeocodeLocation {
	var results []GeocodeLocation
	if curated, ok := majorBDPostcodes[code]; ok {
		results = append(results, curated)
	}

	searchURL := fmt.Sprintf(
		"https://nominatim.openstreetmap.org/search?format=jsonv2&postalcode=%s&countrycodes=bd&addressdetails=1&limit=6",
		url.QueryEscape(code),
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, searchURL, nil)
	if err == nil {
		req.Header.Set("User-Agent", "KAZI-SuperApp/1.0 (dev@kazi.local; contact@kazi.app)")
		req.Header.Set("Accept-Language", acceptLang)
		client := &http.Client{Timeout: 4500 * time.Millisecond}
		if resp, err := client.Do(req); err == nil {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				var rawList []struct {
					DisplayName string           `json:"display_name"`
					Name        string           `json:"name"`
					Lat         string           `json:"lat"`
					Lon         string           `json:"lon"`
					Address     nominatimAddress `json:"address"`
				}
				if bodyBytes, err := io.ReadAll(resp.Body); err == nil && json.Unmarshal(bodyBytes, &rawList) == nil {
					for _, item := range rawList {
						var lat, lng float64
						fmt.Sscanf(item.Lat, "%f", &lat)
						fmt.Sscanf(item.Lon, "%f", &lng)
						if lat == 0 && lng == 0 {
							continue
						}
						formatted, houseNumber, road, suburb, city, postcode := formatNominatimAddress(item.Name, item.Address, item.DisplayName)
						if postcode == "" {
							postcode = code
						}
						// Skip near-duplicate of curated entry
						dup := false
						for _, existing := range results {
							if math.Abs(existing.Lat-lat) < 0.005 && math.Abs(existing.Lng-lng) < 0.005 {
								dup = true
								break
							}
						}
						if !dup {
							results = append(results, GeocodeLocation{
								DisplayName: formatted,
								HouseNumber: houseNumber,
								Road:        road,
								Suburb:      suburb,
								City:        city,
								Postcode:    postcode,
								CountryCode: "BD",
								Lat:         lat,
								Lng:         lng,
							})
						}
					}
				}
			}
		}
	}
	return results
}

// ── 4. Optional Google Places Autocomplete + Details (when GOOGLE_MAPS_API_KEY is set) ──

func fetchGooglePlaces(ctx context.Context, query string, biasLat, biasLng *float64, lang, countryFilter string) []GeocodeLocation {
	apiKey := strings.TrimSpace(os.Getenv("GOOGLE_MAPS_API_KEY"))
	if apiKey == "" {
		return nil
	}

	params := url.Values{}
	params.Set("input", query)
	params.Set("key", apiKey)
	// Unrestricted types (no `types=address`) so postcodes, Plus Codes, landmarks, POIs & streets all match
	if lang != "" {
		if idx := strings.IndexAny(lang, ",-_;"); idx > 0 {
			params.Set("language", strings.ToLower(lang[:idx]))
		} else {
			params.Set("language", strings.ToLower(lang))
		}
	}
	if biasLat != nil && biasLng != nil && (*biasLat != 0 || *biasLng != 0) {
		params.Set("location", fmt.Sprintf("%.5f,%.5f", *biasLat, *biasLng))
		params.Set("radius", "30000")
	}
	// Soft country bias only when not a cross-country postcode/plus-code query
	if countryFilter != "" && !ukOutwardOrPartialRe.MatchString(query) && !olcFullRe.MatchString(query) && !olcShortRe.MatchString(query) {
		params.Set("components", "country:"+strings.ToLower(countryFilter))
	}

	client := &http.Client{Timeout: 4 * time.Second}
	acURL := "https://maps.googleapis.com/maps/api/place/autocomplete/json?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, acURL, nil)
	if err != nil {
		return nil
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	var acPayload struct {
		Status      string `json:"status"`
		Predictions []struct {
			PlaceID     string `json:"place_id"`
			Description string `json:"description"`
		} `json:"predictions"`
	}
	if json.NewDecoder(resp.Body).Decode(&acPayload) != nil || acPayload.Status != "OK" || len(acPayload.Predictions) == 0 {
		return nil
	}

	limit := len(acPayload.Predictions)
	if limit > 5 {
		limit = 5
	}
	out := make([]GeocodeLocation, limit)
	valid := make([]bool, limit)
	var wg sync.WaitGroup
	for i := 0; i < limit; i++ {
		wg.Add(1)
		go func(idx int, placeID, desc string) {
			defer wg.Done()
			dParams := url.Values{}
			dParams.Set("place_id", placeID)
			dParams.Set("fields", "formatted_address,geometry,address_components,name")
			dParams.Set("key", apiKey)
			dReq, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://maps.googleapis.com/maps/api/place/details/json?"+dParams.Encode(), nil)
			if err != nil {
				return
			}
			dResp, err := client.Do(dReq)
			if err != nil {
				return
			}
			defer dResp.Body.Close()
			if dResp.StatusCode != http.StatusOK {
				return
			}
			var dp struct {
				Status string `json:"status"`
				Result struct {
					Name             string `json:"name"`
					FormattedAddress string `json:"formatted_address"`
					Geometry         struct {
						Location struct {
							Lat float64 `json:"lat"`
							Lng float64 `json:"lng"`
						} `json:"location"`
					} `json:"geometry"`
					AddressComponents []struct {
						LongName  string   `json:"long_name"`
						ShortName string   `json:"short_name"`
						Types     []string `json:"types"`
					} `json:"address_components"`
				} `json:"result"`
			}
			if json.NewDecoder(dResp.Body).Decode(&dp) != nil || dp.Status != "OK" {
				return
			}
			loc := GeocodeLocation{
				DisplayName: dp.Result.FormattedAddress,
				Lat:         dp.Result.Geometry.Location.Lat,
				Lng:         dp.Result.Geometry.Location.Lng,
			}
			if loc.DisplayName == "" {
				loc.DisplayName = desc
			}
			for _, comp := range dp.Result.AddressComponents {
				for _, tp := range comp.Types {
					switch tp {
					case "street_number":
						loc.HouseNumber = comp.LongName
					case "route":
						loc.Road = comp.LongName
					case "sublocality", "sublocality_level_1", "neighborhood":
						if loc.Suburb == "" {
							loc.Suburb = comp.LongName
						}
					case "locality", "postal_town":
						if loc.City == "" {
							loc.City = comp.LongName
						}
					case "postal_code":
						loc.Postcode = comp.LongName
					case "country":
						loc.CountryCode = strings.ToUpper(comp.ShortName)
					}
				}
			}
			if loc.Lat != 0 || loc.Lng != 0 {
				out[idx] = loc
				valid[idx] = true
			}
		}(i, acPayload.Predictions[i].PlaceID, acPayload.Predictions[i].Description)
	}
	wg.Wait()

	final := make([]GeocodeLocation, 0, limit)
	for i := 0; i < limit; i++ {
		if valid[i] {
			final = append(final, out[i])
		}
	}
	return final
}
