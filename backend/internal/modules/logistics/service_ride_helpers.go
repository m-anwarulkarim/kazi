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
	return lat >= 20.5 && lat <= 26.7 && lng >= 88.0 && lng <= 92.8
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

func (s *logisticsService) GeocodeSearch(ctx context.Context, query string) ([]GeocodeLocation, error) {
	trimmed := strings.TrimSpace(query)
	if len(trimmed) < 2 {
		return []GeocodeLocation{}, nil
	}

	cacheKey := fmt.Sprintf("geocode:search:%s", url.QueryEscape(strings.ToLower(trimmed)))
	if s.rdb != nil {
		if cached, err := s.rdb.Get(ctx, cacheKey).Result(); err == nil && cached != "" {
			var results []GeocodeLocation
			if err := json.Unmarshal([]byte(cached), &results); err == nil && len(results) > 0 {
				return results, nil
			}
		}
	}

	searchURL := fmt.Sprintf("https://nominatim.openstreetmap.org/search?format=json&q=%s&countrycodes=bd&limit=6&addressdetails=1",
		url.QueryEscape(trimmed+", Bangladesh"))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, searchURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "KAZI-SuperApp/1.0 (dev@kazi.local; contact@kazi.app)")
	req.Header.Set("Accept-Language", "bn,en;q=0.8")

	client := &http.Client{Timeout: 4 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return []GeocodeLocation{}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return []GeocodeLocation{}, nil
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return []GeocodeLocation{}, nil
	}

	var rawList []struct {
		DisplayName string `json:"display_name"`
		Lat         string `json:"lat"`
		Lon         string `json:"lon"`
	}
	if err := json.Unmarshal(bodyBytes, &rawList); err != nil {
		return []GeocodeLocation{}, nil
	}

	results := make([]GeocodeLocation, 0, len(rawList))
	for _, item := range rawList {
		var lat, lng float64
		fmt.Sscanf(item.Lat, "%f", &lat)
		fmt.Sscanf(item.Lon, "%f", &lng)
		if isValidBangladeshCoord(lat, lng) {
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
