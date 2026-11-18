package smartnotif

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type WeatherCondition string

const (
	WeatherRain     WeatherCondition = "rain"
	WeatherHot      WeatherCondition = "hot"
	WeatherCold     WeatherCondition = "cold"
	WeatherPleasant WeatherCondition = "pleasant"
)

type WeatherSnapshot struct {
	Latitude     float64          `json:"latitude"`
	Longitude    float64          `json:"longitude"`
	TemperatureC float64          `json:"temperature_c"`
	RainMM       float64          `json:"rain_mm"`
	WeatherCode  int              `json:"weather_code"`
	Condition    WeatherCondition `json:"condition"`
	Emoji        string           `json:"emoji"`
	SummaryBn    string           `json:"summary_bn"`
	SummaryEn    string           `json:"summary_en"`
	Source       string           `json:"source"`
	FetchedAt    time.Time        `json:"fetched_at"`
}

type WeatherConfig struct {
	Provider      string
	OpenWeatherAK string
	CacheMinutes  int
	HotTempC      float64
	ColdTempC     float64
	RainThreshold float64
	DefaultLat    float64
	DefaultLng    float64
}

func LoadWeatherConfig() WeatherConfig {
	return WeatherConfig{
		Provider:      envStr("WEATHER_PROVIDER", "open-meteo"),
		OpenWeatherAK: strings.TrimSpace(os.Getenv("OPENWEATHER_API_KEY")),
		CacheMinutes:  envInt("WEATHER_CACHE_MINUTES", 20),
		HotTempC:      envFloat("WEATHER_HOT_TEMP_C", 34.0),
		ColdTempC:     envFloat("WEATHER_COLD_TEMP_C", 18.0),
		RainThreshold: envFloat("WEATHER_RAIN_MM_THRESHOLD", 0.5),
		DefaultLat:    envFloat("SMART_NOTIF_DEFAULT_LAT", 23.8103),
		DefaultLng:    envFloat("SMART_NOTIF_DEFAULT_LNG", 90.4125),
	}
}

type WeatherService struct {
	rdb    *redis.Client
	cfg    WeatherConfig
	client *http.Client
}

func NewWeatherService(rdb *redis.Client) *WeatherService {
	return &WeatherService{
		rdb: rdb,
		cfg: LoadWeatherConfig(),
		client: &http.Client{
			Timeout: 6 * time.Second,
		},
	}
}

func (ws *WeatherService) GetWeather(ctx context.Context, lat, lng float64) (*WeatherSnapshot, error) {
	return ws.GetWeatherWithOptions(ctx, lat, lng, false, ws.cfg.HotTempC, ws.cfg.ColdTempC, ws.cfg.RainThreshold)
}

func (ws *WeatherService) GetWeatherWithOptions(
	ctx context.Context,
	lat, lng float64,
	forceRefresh bool,
	hotTempC, coldTempC, rainThreshold float64,
) (*WeatherSnapshot, error) {
	if lat == 0 && lng == 0 {
		lat = ws.cfg.DefaultLat
		lng = ws.cfg.DefaultLng
	}
	if hotTempC <= 0 {
		hotTempC = ws.cfg.HotTempC
	}
	if coldTempC <= 0 {
		coldTempC = ws.cfg.ColdTempC
	}
	if rainThreshold <= 0 {
		rainThreshold = ws.cfg.RainThreshold
	}

	// Round to ~5km grid so nearby users share the same Redis weather cache
	gLat := math.Round(lat*20) / 20
	gLng := math.Round(lng*20) / 20
	cacheKey := fmt.Sprintf("smartnotif:weather:%.2f:%.2f", gLat, gLng)

	if !forceRefresh && ws.rdb != nil {
		if raw, err := ws.rdb.Get(ctx, cacheKey).Bytes(); err == nil && len(raw) > 0 {
			var snap WeatherSnapshot
			if json.Unmarshal(raw, &snap) == nil {
				// Re-classify dynamically using live admin thresholds!
				return ws.classifyWithThresholds(snap.Latitude, snap.Longitude, snap.TemperatureC, snap.RainMM, snap.WeatherCode, snap.Source, hotTempC, coldTempC, rainThreshold), nil
			}
		}
	}

	var snap *WeatherSnapshot
	var err error
	if strings.EqualFold(ws.cfg.Provider, "openweathermap") && ws.cfg.OpenWeatherAK != "" {
		snap, err = ws.fetchOpenWeatherMap(ctx, gLat, gLng)
	}
	if snap == nil {
		snap, err = ws.fetchOpenMeteo(ctx, gLat, gLng)
	}
	if err != nil || snap == nil {
		// Graceful fallback snapshot if offline/rate-limited
		snap = ws.classifyWithThresholds(gLat, gLng, 28.0, 0.0, 1, "fallback", hotTempC, coldTempC, rainThreshold)
	} else {
		snap = ws.classifyWithThresholds(snap.Latitude, snap.Longitude, snap.TemperatureC, snap.RainMM, snap.WeatherCode, snap.Source, hotTempC, coldTempC, rainThreshold)
	}

	if ws.rdb != nil && snap != nil {
		if b, mErr := json.Marshal(snap); mErr == nil {
			ttl := time.Duration(ws.cfg.CacheMinutes) * time.Minute
			if ttl < 5*time.Minute {
				ttl = 20 * time.Minute
			}
			_ = ws.rdb.Set(ctx, cacheKey, b, ttl).Err()
		}
	}
	return snap, nil
}

func (ws *WeatherService) fetchOpenMeteo(ctx context.Context, lat, lng float64) (*WeatherSnapshot, error) {
	url := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f&current=temperature_2m,precipitation,rain,weather_code&timezone=Asia%%2FDhaka",
		lat, lng,
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := ws.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("open-meteo status %d", resp.StatusCode)
	}

	var body struct {
		Current struct {
			Temperature2m float64 `json:"temperature_2m"`
			Precipitation float64 `json:"precipitation"`
			Rain          float64 `json:"rain"`
			WeatherCode   int     `json:"weather_code"`
		} `json:"current"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, err
	}
	rainMM := math.Max(body.Current.Rain, body.Current.Precipitation)
	return ws.classify(lat, lng, body.Current.Temperature2m, rainMM, body.Current.WeatherCode, "open-meteo"), nil
}

func (ws *WeatherService) fetchOpenWeatherMap(ctx context.Context, lat, lng float64) (*WeatherSnapshot, error) {
	url := fmt.Sprintf(
		"https://api.openweathermap.org/data/2.5/weather?lat=%.4f&lon=%.4f&units=metric&appid=%s",
		lat, lng, ws.cfg.OpenWeatherAK,
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := ws.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("openweather status %d", resp.StatusCode)
	}
	var body struct {
		Main struct {
			Temp float64 `json:"temp"`
		} `json:"main"`
		Rain struct {
			OneH float64 `json:"1h"`
		} `json:"rain"`
		Weather []struct {
			ID int `json:"id"`
		} `json:"weather"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, err
	}
	code := 0
	if len(body.Weather) > 0 && body.Weather[0].ID >= 200 && body.Weather[0].ID < 600 {
		code = 61 // map to WMO rain code
	}
	return ws.classify(lat, lng, body.Main.Temp, body.Rain.OneH, code, "openweathermap"), nil
}

func isWMORainCode(code int) bool {
	return (code >= 51 && code <= 67) || (code >= 80 && code <= 82) || (code >= 95 && code <= 99)
}

func (ws *WeatherService) classify(lat, lng, tempC, rainMM float64, code int, source string) *WeatherSnapshot {
	return ws.classifyWithThresholds(lat, lng, tempC, rainMM, code, source, ws.cfg.HotTempC, ws.cfg.ColdTempC, ws.cfg.RainThreshold)
}

func (ws *WeatherService) classifyWithThresholds(lat, lng, tempC, rainMM float64, code int, source string, hotTempC, coldTempC, rainThreshold float64) *WeatherSnapshot {
	tempRounded := math.Round(tempC*10) / 10
	cond := WeatherPleasant
	emoji := "🌤️"
	sumBn := fmt.Sprintf("চমৎকার আবহাওয়া (%.0f°C)", tempRounded)
	sumEn := fmt.Sprintf("Pleasant weather (%.0f°C)", tempRounded)

	switch {
	case rainMM >= rainThreshold || isWMORainCode(code):
		cond = WeatherRain
		emoji = "🌧️"
		sumBn = fmt.Sprintf("বাইরে বৃষ্টি হচ্ছে (%.0f°C)", tempRounded)
		sumEn = fmt.Sprintf("Rainy outside (%.0f°C)", tempRounded)
	case tempC >= hotTempC:
		cond = WeatherHot
		emoji = "☀️"
		sumBn = fmt.Sprintf("প্রচণ্ড গরম (%.0f°C)", tempRounded)
		sumEn = fmt.Sprintf("Hot weather (%.0f°C)", tempRounded)
	case tempC <= coldTempC:
		cond = WeatherCold
		emoji = "❄️"
		sumBn = fmt.Sprintf("হালকা শীতল আবহাওয়া (%.0f°C)", tempRounded)
		sumEn = fmt.Sprintf("Chilly weather (%.0f°C)", tempRounded)
	}

	return &WeatherSnapshot{
		Latitude:     lat,
		Longitude:    lng,
		TemperatureC: tempRounded,
		RainMM:       math.Round(rainMM*100) / 100,
		WeatherCode:  code,
		Condition:    cond,
		Emoji:        emoji,
		SummaryBn:    sumBn,
		SummaryEn:    sumEn,
		Source:       source,
		FetchedAt:    time.Now().UTC(),
	}
}

func envStr(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func envInt(k string, def int) int {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func envFloat(k string, def float64) float64 {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return def
}

func envBool(k string, def bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(k)))
	if v == "" {
		return def
	}
	return v == "true" || v == "1" || v == "yes"
}
