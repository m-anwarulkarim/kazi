package restaurant

import "github.com/kazi/delivery-platform/internal/models"

// restoFixBusyEtaMinutes is the extra customer-facing wait shown while a store is in rush mode.
const restoFixBusyEtaMinutes = 15

// restoFixEtaExtra returns the extra ETA minutes for a store's busy flag.
func restoFixEtaExtra(isBusy bool) int {
	if isBusy {
		return restoFixBusyEtaMinutes
	}
	return 0
}

// PublicMerchant is the customer-facing store payload: the merchant plus the busy ETA bump.
// (is_busy itself is already part of models.Merchant's JSON.)
type PublicMerchant struct {
	models.Merchant
	EtaExtraMinutes int `json:"eta_extra_minutes"`
}

func restoFixPublic(m models.Merchant) PublicMerchant {
	return PublicMerchant{Merchant: m, EtaExtraMinutes: restoFixEtaExtra(m.IsBusy)}
}

func restoFixPublicList(list []models.Merchant) []PublicMerchant {
	out := make([]PublicMerchant, len(list))
	for i := range list {
		out[i] = restoFixPublic(list[i])
	}
	return out
}
