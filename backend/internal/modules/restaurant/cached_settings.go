package restaurant

import (
	"strconv"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
)

var (
	cachedRadiusMu   sync.Mutex
	cachedRadiusKm   float64
	cachedRadiusTime time.Time
)

const radiusCacheTTL = 5 * time.Minute
const defaultDeliveryRadiusKm = 15.0

func deliveryRadiusKm(db *gorm.DB) float64 {
	cachedRadiusMu.Lock()
	defer cachedRadiusMu.Unlock()

	if cachedRadiusKm > 0 && time.Since(cachedRadiusTime) < radiusCacheTTL {
		return cachedRadiusKm
	}

	var raw string
	if err := db.Raw("SELECT value FROM system_settings WHERE key = 'delivery-charge.max_delivery_radius_km'").Scan(&raw).Error; err == nil && raw != "" {
		if v, e := strconv.ParseFloat(strings.Trim(raw, "\" "), 64); e == nil && v > 0 {
			cachedRadiusKm = v
			cachedRadiusTime = time.Now()
			return v
		}
	}

	if cachedRadiusKm > 0 {
		return cachedRadiusKm
	}
	return defaultDeliveryRadiusKm
}
