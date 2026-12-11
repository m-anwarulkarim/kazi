package restaurant

import (
	"time"

	"github.com/kazi/delivery-platform/internal/models"
)

// restoFixBusyEtaMinutes is the extra customer-facing wait shown while a store is in rush mode.
const restoFixBusyEtaMinutes = 15

// normalizeMerchantPause clears expired timed pauses so callers treat an elapsed paused_until
// as neither paused nor busy.
func normalizeMerchantPause(m *models.Merchant) {
	if m == nil {
		return
	}
	if m.PausedUntil != nil && !m.PausedUntil.After(time.Now().UTC()) {
		m.PausedUntil = nil
		m.IsBusy = false
	}
}

// restoFixEtaExtra returns the extra ETA minutes for a store's busy flag.
func restoFixEtaExtra(isBusy bool) int {
	if isBusy {
		return restoFixBusyEtaMinutes
	}
	return 0
}

// PublicMerchant is the customer-facing store payload: the merchant plus the busy ETA bump.
// (is_busy and paused_until are part of models.Merchant's JSON.)
type PublicMerchant struct {
	models.Merchant
	EtaExtraMinutes int `json:"eta_extra_minutes"`
}

func restoFixPublic(m models.Merchant) PublicMerchant {
	normalizeMerchantPause(&m)
	return PublicMerchant{Merchant: m, EtaExtraMinutes: restoFixEtaExtra(m.IsBusy)}
}

func restoFixPublicList(list []models.Merchant) []PublicMerchant {
	out := make([]PublicMerchant, len(list))
	for i := range list {
		out[i] = restoFixPublic(list[i])
	}
	return out
}
