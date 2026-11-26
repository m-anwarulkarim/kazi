package platform

import (
	"encoding/json"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

func (h *Handler) RegisterPhase6MerchantPricingRoutes(p chi.Router) {
	p.Get("/my/pricing-intel", h.MerchantGetPricingIntel)
	p.Post("/my/pricing-intel/generate", h.MerchantGenerateDynamicPricing)
	p.Post("/my/pricing-intel/{ruleId}/apply", h.MerchantApplyDynamicPricing)
	p.Post("/my/waste-rescue", h.MerchantPublishSurplusWaste)
}

func (h *Handler) MerchantGetPricingIntel(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleStaff) {
		return
	}
	mid := acc.MerchantID

	var bizType string
	_ = h.db.Raw(`SELECT COALESCE(business_type, 'restaurant') FROM merchants WHERE id = ?`, mid).Scan(&bizType).Error

	// 1. Dynamic pricing rules
	var rules []struct {
		ID             uuid.UUID  `json:"id"`
		ProductID      uuid.UUID  `json:"product_id"`
		ProductName    string     `json:"product_name"`
		CurrentPrice   int64      `json:"current_price"`
		SuggestedPrice int64      `json:"suggested_price"`
		Reason         string     `json:"reason"`
		DemandScore    float64    `json:"demand_score"`
		WeatherFactor  string     `json:"weather_factor"`
		Status         string     `json:"status"`
		CreatedAt      time.Time  `json:"created_at"`
		AppliedAt      *time.Time `json:"applied_at"`
	}
	_ = h.db.Raw(`
		SELECT r.id, r.product_id, COALESCE(p.name, 'Product') AS product_name,
		       r.current_price, r.suggested_price, r.reason, r.demand_score,
		       r.weather_factor, r.status, r.created_at, r.applied_at
		FROM merchant_dynamic_pricing_rules r
		JOIN products p ON p.id = r.product_id AND p.deleted_at IS NULL
		WHERE r.merchant_id = ?
		ORDER BY CASE r.status WHEN 'pending' THEN 0 ELSE 1 END, r.created_at DESC
		LIMIT 30
	`, mid).Scan(&rules).Error

	// 2. Competitor Price Intelligence (compare merchant's products against same business_type peers)
	var myProds []struct {
		ID                 uuid.UUID  `json:"id"`
		Name               string     `json:"name"`
		Price              int64      `json:"price"`
		StockQty           int        `json:"stock_qty"`
		ExpiresAt          *time.Time `json:"expires_at"`
		AutoSurplusEnabled bool       `json:"auto_surplus_enabled"`
		SurplusDiscountPct int        `json:"surplus_discount_pct"`
	}
	_ = h.db.Raw(`
		SELECT id, name, price, COALESCE(stock_qty, 100) AS stock_qty, expires_at,
		       COALESCE(auto_surplus_enabled, false) AS auto_surplus_enabled,
		       COALESCE(surplus_discount_pct, 40) AS surplus_discount_pct
		FROM products
		WHERE merchant_id = ? AND deleted_at IS NULL
		ORDER BY created_at DESC LIMIT 25
	`, mid).Scan(&myProds).Error

	type compIntel struct {
		ProductID       uuid.UUID `json:"product_id"`
		ProductName     string    `json:"product_name"`
		MyPrice         int64     `json:"my_price"`
		MarketAvgPrice  int64     `json:"market_avg_price"`
		MarketMinPrice  int64     `json:"market_min_price"`
		MarketMaxPrice  int64     `json:"market_max_price"`
		CompetitorCount int       `json:"competitor_count"`
		Position        string    `json:"position"` // below_market | competitive | premium
	}

	var peerStats struct {
		AvgPrice  float64
		MinPrice  int64
		MaxPrice  int64
		PeerCount int
	}
	_ = h.db.Raw(`
		SELECT COALESCE(AVG(p.price), 0) AS avg_price,
		       COALESCE(MIN(p.price), 0) AS min_price,
		       COALESCE(MAX(p.price), 0) AS max_price,
		       COUNT(DISTINCT p.merchant_id) AS peer_count
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id
		WHERE m.business_type = ? AND p.merchant_id <> ? AND p.deleted_at IS NULL AND p.price > 0
	`, bizType, mid).Scan(&peerStats).Error

	intel := make([]compIntel, 0, len(myProds))
	for _, p := range myProds {
		avg := int64(math.Round(peerStats.AvgPrice))
		if avg == 0 {
			avg = p.Price
		}
		minP := peerStats.MinPrice
		if minP == 0 {
			minP = int64(float64(p.Price) * 0.85)
		}
		maxP := peerStats.MaxPrice
		if maxP == 0 {
			maxP = int64(float64(p.Price) * 1.2)
		}
		pos := "competitive"
		if p.Price < int64(float64(avg)*0.92) {
			pos = "below_market"
		} else if p.Price > int64(float64(avg)*1.10) {
			pos = "premium"
		}
		intel = append(intel, compIntel{
			ProductID:       p.ID,
			ProductName:     p.Name,
			MyPrice:         p.Price,
			MarketAvgPrice:  avg,
			MarketMinPrice:  minP,
			MarketMaxPrice:  maxP,
			CompetitorCount: peerStats.PeerCount,
			Position:        pos,
		})
	}

	// 3. Active Surplus Rescue Listings
	var surplus []struct {
		ID              uuid.UUID  `json:"id"`
		ProductID       *uuid.UUID `json:"product_id"`
		ProductName     string     `json:"product_name"`
		OriginalPrice   int64      `json:"original_price"`
		DiscountedPrice int64      `json:"discounted_price"`
		Quantity        int        `json:"quantity"`
		Status          string     `json:"status"`
		AvailableUntil  *time.Time `json:"available_until"`
	}
	_ = h.db.Raw(`
		SELECT s.id, s.product_id, COALESCE(p.name, 'Surplus Box') AS product_name,
		       COALESCE(s.original_price, 0) AS original_price,
		       COALESCE(s.discounted_price, 0) AS discounted_price,
		       COALESCE(s.quantity, 1) AS quantity, s.status, s.available_until
		FROM surplus_food_listings s
		LEFT JOIN products p ON p.id = s.product_id
		WHERE s.merchant_id = ?
		ORDER BY s.created_at DESC LIMIT 20
	`, mid).Scan(&surplus).Error

	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"rules":            rules,
		"competitor_intel": intel,
		"products":         myProds,
		"surplus_listings": surplus,
	})
}

func (h *Handler) MerchantGenerateDynamicPricing(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager) {
		return
	}
	mid := acc.MerchantID

	var req struct {
		Weather string `json:"weather"` // clear | rainy | peak_heat
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	weather := strings.TrimSpace(req.Weather)
	if weather == "" {
		weather = "clear"
	}

	// Compute real 7-day order velocity for this merchant
	var recentOrders int
	_ = h.db.Raw(`
		SELECT COUNT(*) FROM orders
		WHERE merchant_id = ? AND created_at >= now() - interval '7 days'
	`, mid).Scan(&recentOrders).Error

	hour := time.Now().Hour()
	isPeak := (hour >= 12 && hour <= 14) || (hour >= 19 && hour <= 22)

	var prods []struct {
		ID       uuid.UUID
		Name     string
		Price    int64
		StockQty int
	}
	_ = h.db.Raw(`
		SELECT id, name, price, COALESCE(stock_qty, 100) AS stock_qty
		FROM products WHERE merchant_id = ? AND deleted_at IS NULL AND price > 0
		ORDER BY created_at DESC LIMIT 8
	`, mid).Scan(&prods).Error

	created := 0
	for _, p := range prods {
		mult := 1.0
		reason := "Standard demand equilibrium"
		demand := 1.0

		if weather == "rainy" {
			mult = 1.08
			demand = 1.28
			reason = "Rainy weather surge (+8% delivery demand boost)"
		} else if isPeak {
			mult = 1.05
			demand = 1.18
			reason = "Peak dining hour demand window (+5% optimal margin)"
		} else if p.StockQty <= 15 {
			mult = 0.88
			demand = 0.80
			reason = "Low remaining stock / fast-clear discount (-12%)"
		} else if recentOrders > 10 {
			mult = 1.06
			demand = 1.15
			reason = "High 7-day order velocity (+6% smart pricing)"
		} else {
			mult = 0.95
			demand = 0.92
			reason = "Off-peak conversion booster (-5% to lift cart rate)"
		}

		suggested := int64(math.Round(float64(p.Price)*mult/100.0)) * 100
		if suggested < 1000 {
			suggested = p.Price
		}
		if suggested == p.Price {
			continue
		}

		ruleID := uuid.New()
		if err := h.db.Exec(`
			INSERT INTO merchant_dynamic_pricing_rules (id, merchant_id, product_id, current_price, suggested_price, reason, demand_score, weather_factor, status)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'pending')
		`, ruleID, mid, p.ID, p.Price, suggested, reason, demand, weather).Error; err == nil {
			created++
		}
	}

	response.Success(w, http.StatusCreated, "", map[string]interface{}{
		"generated": created,
		"weather":   weather,
		"is_peak":   isPeak,
	})
}

func (h *Handler) MerchantApplyDynamicPricing(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager) {
		return
	}
	ruleID, err := uuid.Parse(chi.URLParam(r, "ruleId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid ruleId")
		return
	}

	var rule struct {
		ProductID      uuid.UUID
		SuggestedPrice int64
	}
	if err := h.db.Raw(`
		SELECT product_id, suggested_price FROM merchant_dynamic_pricing_rules
		WHERE id = ? AND merchant_id = ? AND status = 'pending'
	`, ruleID, acc.MerchantID).Scan(&rule).Error; err != nil || rule.ProductID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "pending rule not found")
		return
	}

	_ = h.db.Exec(`UPDATE products SET price = ?, updated_at = now() WHERE id = ? AND merchant_id = ?`, rule.SuggestedPrice, rule.ProductID, acc.MerchantID).Error
	_ = h.db.Exec(`UPDATE merchant_dynamic_pricing_rules SET status = 'applied', applied_at = now() WHERE id = ?`, ruleID).Error

	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"rule_id":   ruleID,
		"new_price": rule.SuggestedPrice,
		"status":    "applied",
	})
}

func (h *Handler) MerchantPublishSurplusWaste(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager) {
		return
	}
	var req struct {
		ProductID   string `json:"product_id"`
		DiscountPct int    `json:"discount_pct"`
		Quantity    int    `json:"quantity"`
		HoursValid  int    `json:"hours_valid"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	pid, err := uuid.Parse(strings.TrimSpace(req.ProductID))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid product_id")
		return
	}
	if req.DiscountPct <= 0 || req.DiscountPct >= 90 {
		req.DiscountPct = 40
	}
	if req.Quantity <= 0 {
		req.Quantity = 5
	}
	if req.HoursValid <= 0 {
		req.HoursValid = 6
	}

	var origPrice int64
	if err := h.db.Raw(`SELECT price FROM products WHERE id = ? AND merchant_id = ? AND deleted_at IS NULL`, pid, acc.MerchantID).Scan(&origPrice).Error; err != nil || origPrice <= 0 {
		response.Error(w, http.StatusNotFound, "product not found")
		return
	}

	discPrice := int64(math.Round(float64(origPrice) * float64(100-req.DiscountPct) / 100.0))
	availUntil := time.Now().UTC().Add(time.Duration(req.HoursValid) * time.Hour)

	_ = h.db.Exec(`
		UPDATE products SET expires_at = ?, auto_surplus_enabled = true, surplus_discount_pct = ?, updated_at = now()
		WHERE id = ? AND merchant_id = ?
	`, availUntil, req.DiscountPct, pid, acc.MerchantID).Error

	listingID := uuid.New()
	if err := h.db.Exec(`
		INSERT INTO surplus_food_listings (id, merchant_id, product_id, original_price, discounted_price, quantity, available_until, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'available')
	`, listingID, acc.MerchantID, pid, origPrice, discPrice, req.Quantity, availUntil).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to publish surplus rescue listing")
		return
	}

	response.Success(w, http.StatusCreated, "", map[string]interface{}{
		"id":               listingID,
		"original_price":   origPrice,
		"discounted_price": discPrice,
		"available_until":  availUntil,
		"status":           "available",
	})
}
