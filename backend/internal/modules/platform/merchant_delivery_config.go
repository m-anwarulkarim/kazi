package platform

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/kazi/delivery-platform/internal/shared/response"
)

type deliveryCategory struct {
	Key string `json:"key"`
	En  string `json:"en"`
	Bn  string `json:"bn"`
}

// Defaults used only when the admin has not configured system_settings.delivery.* yet. The frontend no
// longer carries any of these values; it always asks this endpoint.
var defaultDeliveryCategories = []deliveryCategory{
	{"food", "Food", "খাবার"},
	{"grocery", "Grocery", "মুদি"},
	{"medicine", "Medicine", "ওষুধ"},
	{"electronics", "Electronics", "ইলেকট্রনিক্স"},
	{"document", "Document", "ডকুমেন্ট"},
	{"clothing", "Clothing", "পোশাক"},
	{"other", "Other", "অন্যান্য"},
}

// MerchantDeliveryConfig returns what the "Send a delivery" form may offer: parcel categories,
// weight limits, the COD ceiling and the store's currency. Admin-editable through system_settings
// keys delivery.parcel_categories, delivery.min_parcel_weight_kg, delivery.max_parcel_weight_kg.
func (h *Handler) MerchantDeliveryConfig(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleCashier, merchantFixRoleAdmin) {
		return
	}
	ctx := r.Context()

	setting := func(key string) string { return h.deliverySetting(ctx, key) }
	num := func(key string, def float64) float64 {
		if v, err := strconv.ParseFloat(strings.Trim(setting(key), `" `), 64); err == nil && v > 0 {
			return v
		}
		return def
	}

	categories := defaultDeliveryCategories
	if raw := setting("delivery.parcel_categories"); raw != "" {
		var custom []deliveryCategory
		if json.Unmarshal([]byte(raw), &custom) == nil && len(custom) > 0 {
			categories = custom
		}
	}

	currency := "BDT"
	var cur string
	if err := h.db.WithContext(ctx).Raw(`
		SELECT COALESCE(c.currency, '') FROM merchants m LEFT JOIN countries c ON c.id = m.country_id
		WHERE m.id = ? LIMIT 1`, acc.MerchantID).Scan(&cur).Error; err == nil && cur != "" {
		currency = cur
	}

	response.Success(w, http.StatusOK, "Delivery config", map[string]interface{}{
		"categories":    categories,
		"min_weight_kg": num("delivery.min_parcel_weight_kg", 0.5),
		"max_weight_kg": num("delivery.max_parcel_weight_kg", 20),
		"max_cod":       10_000_000,
		"currency":      currency,
		"vehicles":      h.deliveryVehicles(ctx),
		"schedule": map[string]interface{}{
			"min_lead_minutes": int(deliveryScheduleMinLead.Minutes()),
			"max_days_ahead":   int(deliveryScheduleMaxAhead.Hours() / 24),
		},
		"bulk_max": deliveryBulkMax,
	})
}
