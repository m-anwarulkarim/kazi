package routing

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"strings"
	"time"
)

// RouteEstimate holds a road distance & travel duration estimate.
type RouteEstimate struct {
	DistanceKm  float64
	DurationMin int
	Source      string // "vps-osrm" | "haversine"
}

var osrmHTTPClient = &http.Client{
	Timeout: 1200 * time.Millisecond,
}

func getOSRMBaseURL() string {
	if v := strings.TrimSpace(os.Getenv("OSRM_URL")); v != "" {
		return strings.TrimRight(v, "/")
	}
	return "http://127.0.0.1:5000"
}

// EstimateDrivingRoute queries the self-hosted VPS OSRM server for real road distance and ETA,
// falling back deterministically to road-adjusted Haversine if OSRM is unreachable or outside extract bounds.
func EstimateDrivingRoute(ctx context.Context, fromLat, fromLng, toLat, toLng float64) RouteEstimate {
	baseURL := getOSRMBaseURL()
	reqURL := fmt.Sprintf("%s/route/v1/driving/%.6f,%.6f;%.6f,%.6f?overview=false", baseURL, fromLng, fromLat, toLng, toLat)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err == nil {
		resp, err := osrmHTTPClient.Do(req)
		if err == nil {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				var parsed struct {
					Code   string `json:"code"`
					Routes []struct {
						Distance float64 `json:"distance"`
						Duration float64 `json:"duration"`
					} `json:"routes"`
				}
				if decErr := json.NewDecoder(resp.Body).Decode(&parsed); decErr == nil && parsed.Code == "Ok" && len(parsed.Routes) > 0 {
					distKm := math.Round((parsed.Routes[0].Distance/1000.0)*100) / 100
					durMin := int(math.Max(1, math.Round(parsed.Routes[0].Duration/60.0)))
					return RouteEstimate{
						DistanceKm:  distKm,
						DurationMin: durMin,
						Source:      "vps-osrm",
					}
				}
			}
		}
	}

	return haversineFallback(fromLat, fromLng, toLat, toLng)
}

func haversineFallback(fromLat, fromLng, toLat, toLng float64) RouteEstimate {
	const earthRadiusKm = 6371.0
	dLat := (toLat - fromLat) * math.Pi / 180.0
	dLng := (toLng - fromLng) * math.Pi / 180.0
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(fromLat*math.Pi/180.0)*math.Cos(toLat*math.Pi/180.0)*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	straightKm := 2 * earthRadiusKm * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	// Road detour factor (~1.25x urban average) at ~22 km/h city speed
	roadKm := math.Round(straightKm*1.25*100) / 100
	durMin := int(math.Max(1, math.Round((roadKm/22.0)*60.0)))
	return RouteEstimate{
		DistanceKm:  roadKm,
		DurationMin: durMin,
		Source:      "haversine",
	}
}
