package platform

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func TestIntegration_Phase6_MerchantAICorpExperiments(t *testing.T) {
	db := openVerticalTestDB(t)
	h := NewHandler(db, nil, nil)

	ownerID := uuid.New()
	empID := uuid.New()
	peerOwnerID := uuid.New()
	merchID := uuid.New()
	peerMerchID := uuid.New()
	prodID := uuid.New()
	peerProdID := uuid.New()

	if err := db.Exec(`
		INSERT INTO users (id, phone, email, password_hash, full_name, role, status) VALUES
		(?, ?, ?, 'hash', 'P6 Owner', 'super_admin', 'active'),
		(?, ?, ?, 'hash', 'P6 Employee', 'customer', 'active'),
		(?, ?, ?, 'hash', 'P6 Peer', 'merchant', 'active')
	`,
		ownerID, fmt.Sprintf("+88015%08d", ownerID.ID()%100000000), fmt.Sprintf("p6o_%s@test.local", ownerID.String()[:8]),
		empID, fmt.Sprintf("+88014%08d", empID.ID()%100000000), fmt.Sprintf("p6e_%s@test.local", empID.String()[:8]),
		peerOwnerID, fmt.Sprintf("+88013%08d", peerOwnerID.ID()%100000000), fmt.Sprintf("p6p_%s@test.local", peerOwnerID.String()[:8]),
	).Error; err != nil {
		t.Fatalf("seed users: %v", err)
	}

	if err := db.Exec(`
		INSERT INTO merchants (id, user_id, business_name, slug, business_type, location, full_address, status) VALUES
		(?, ?, 'P6 Bistro', ?, 'restaurant', ST_GeogFromText('POINT(90.4125 23.8103)'), 'Gulshan, Dhaka', 'active'),
		(?, ?, 'P6 Peer Grill', ?, 'restaurant', ST_GeogFromText('POINT(90.4130 23.8110)'), 'Banani, Dhaka', 'active')
	`,
		merchID, ownerID, "p6-bistro-"+merchID.String()[:8],
		peerMerchID, peerOwnerID, "p6-peer-"+peerMerchID.String()[:8],
	).Error; err != nil {
		t.Fatalf("seed merchants: %v", err)
	}

	if err := db.Exec(`
		INSERT INTO products (id, merchant_id, name, price, is_available, stock_qty) VALUES
		(?, ?, 'Grilled Platter', 50000, true, 12),
		(?, ?, 'Peer Platter', 42000, true, 50)
	`, prodID, merchID, peerProdID, peerMerchID).Error; err != nil {
		t.Fatalf("seed products: %v", err)
	}

	var createdExpID string

	t.Cleanup(func() {
		if createdExpID != "" {
			_ = db.Exec(`DELETE FROM experiment_events WHERE experiment_id = ?`, createdExpID)
			_ = db.Exec(`DELETE FROM experiment_assignments WHERE experiment_id = ?`, createdExpID)
			_ = db.Exec(`DELETE FROM experiments WHERE id = ?`, createdExpID)
		}
		_ = db.Exec(`DELETE FROM corporate_allowance_txns WHERE user_id IN (?, ?)`, ownerID, empID)
		_ = db.Exec(`DELETE FROM corporate_invoices WHERE corporate_id IN (SELECT id FROM corporate_accounts WHERE owner_user_id = ?)`, ownerID)
		_ = db.Exec(`DELETE FROM corporate_employees WHERE user_id IN (?, ?)`, ownerID, empID)
		_ = db.Exec(`DELETE FROM corporate_accounts WHERE owner_user_id = ?`, ownerID)
		_ = db.Exec(`DELETE FROM surplus_food_listings WHERE merchant_id = ?`, merchID)
		_ = db.Exec(`DELETE FROM merchant_dynamic_pricing_rules WHERE merchant_id = ?`, merchID)
		_ = db.Exec(`DELETE FROM products WHERE id IN (?, ?)`, prodID, peerProdID)
		_ = db.Exec(`DELETE FROM merchants WHERE id IN (?, ?)`, merchID, peerMerchID)
		_ = db.Exec(`DELETE FROM users WHERE id IN (?, ?, ?)`, ownerID, empID, peerOwnerID)
	})

	buildRouter := func(uid uuid.UUID, role string) chi.Router {
		r := chi.NewRouter()
		mw := injectTestAuth(uid, role)
		r.Route("/restaurants", func(sub chi.Router) {
			sub.Use(mw)
			h.RegisterPhase6MerchantPricingRoutes(sub)
		})
		r.Route("/verticals", func(sub chi.Router) {
			h.RegisterVerticalsRoutes(sub, mw, mw)
		})
		h.RegisterPhase6CorporateAndExperimentRoutes(r, mw, mw)
		r.Route("/admin", func(sub chi.Router) {
			sub.Use(mw)
			sub.Post("/experiments", h.CreateExperiment)
			sub.Get("/experiments", h.ListExperiments)
			h.RegisterPhase6AdminRoutes(sub)
		})
		return r
	}

	rOwner := buildRouter(ownerID, "super_admin")
	rEmp := buildRouter(empID, "customer")

	// ── 1. Merchant AI Dynamic Pricing + Competitor Intel + Waste Rescue ──
	raw := mustCallJSON(t, rOwner, http.MethodPost, "/restaurants/my/pricing-intel/generate", map[string]interface{}{
		"weather": "rainy",
	}, http.StatusCreated)
	var genResp struct {
		Generated int `json:"generated"`
	}
	unwrapData(t, raw, &genResp)
	if genResp.Generated == 0 {
		t.Fatalf("expected generated dynamic pricing rules > 0")
	}

	raw = mustCallJSON(t, rOwner, http.MethodGet, "/restaurants/my/pricing-intel", nil, http.StatusOK)
	var intelResp struct {
		Rules []struct {
			ID             string `json:"id"`
			SuggestedPrice int64  `json:"suggested_price"`
		} `json:"rules"`
		CompetitorIntel []struct {
			Position string `json:"position"`
		} `json:"competitor_intel"`
	}
	unwrapData(t, raw, &intelResp)
	if len(intelResp.Rules) == 0 || len(intelResp.CompetitorIntel) == 0 {
		t.Fatalf("expected rules and competitor_intel in response")
	}

	mustCallJSON(t, rOwner, http.MethodPost, "/restaurants/my/pricing-intel/"+intelResp.Rules[0].ID+"/apply", map[string]interface{}{}, http.StatusOK)

	var updatedPrice int64
	_ = db.Raw(`SELECT price FROM products WHERE id = ?`, prodID).Scan(&updatedPrice).Error
	if updatedPrice != intelResp.Rules[0].SuggestedPrice {
		t.Fatalf("expected product price %d after apply, got %d", intelResp.Rules[0].SuggestedPrice, updatedPrice)
	}

	mustCallJSON(t, rOwner, http.MethodPost, "/restaurants/my/waste-rescue", map[string]interface{}{
		"product_id":   prodID.String(),
		"discount_pct": 40,
		"quantity":     6,
		"hours_valid":  5,
	}, http.StatusCreated)

	// ── 2. Corporate B2B Account, Employee Allowance & Invoice ─────────
	mustCallJSON(t, rOwner, http.MethodPost, "/verticals/corporate", map[string]interface{}{
		"company_name":       "KAZI Tech Ltd",
		"company_email":      "billing@kazitech.local",
		"monthly_budget_bdt": 100000,
		"employee_count":     10,
		"per_employee_bdt":   500,
	}, http.StatusCreated)

	empEmail := fmt.Sprintf("p6e_%s@test.local", empID.String()[:8])
	mustCallJSON(t, rOwner, http.MethodPost, "/verticals/corporate/employees", map[string]interface{}{
		"email":                 empEmail,
		"full_name":             "P6 Employee",
		"department":            "Engineering",
		"cost_center":           "ENG-01",
		"daily_allowance_bdt":   600,
		"monthly_allowance_bdt": 12000,
	}, http.StatusCreated)

	raw = mustCallJSON(t, rEmp, http.MethodGet, "/verticals/corporate/my-allowance", nil, http.StatusOK)
	var allowResp struct {
		Eligible       bool  `json:"eligible"`
		RemainingDaily int64 `json:"remaining_daily"`
	}
	unwrapData(t, raw, &allowResp)
	if !allowResp.Eligible || allowResp.RemainingDaily != 60000 {
		t.Fatalf("expected eligible=true and remaining_daily=60000, got %+v", allowResp)
	}

	mustCallJSON(t, rEmp, http.MethodPost, "/verticals/corporate/spend", map[string]interface{}{
		"amount": 35000,
		"note":   "Team lunch",
	}, http.StatusOK)

	raw = mustCallJSON(t, rOwner, http.MethodGet, "/verticals/corporate/invoices", nil, http.StatusOK)
	var invResp struct {
		Invoices []struct {
			TotalAmount int64 `json:"total_amount"`
		} `json:"invoices"`
	}
	unwrapData(t, raw, &invResp)
	if len(invResp.Invoices) == 0 || invResp.Invoices[0].TotalAmount != 35000 {
		t.Fatalf("expected corporate invoice total 35000, got %+v", invResp)
	}

	// ── 3. Real A/B Experiment Bucketing + Live Demo Overview ────────
	raw = mustCallJSON(t, rOwner, http.MethodPost, "/admin/experiments", map[string]interface{}{
		"name":        "Phase6 Checkout Green CTA",
		"description": "50/50 split test",
		"type":        "ab_test",
	}, http.StatusCreated)
	var expCreated struct {
		ID string `json:"id"`
	}
	unwrapData(t, raw, &expCreated)
	createdExpID = expCreated.ID

	raw = mustCallJSON(t, rEmp, http.MethodPost, "/experiments/"+createdExpID+"/assign", map[string]interface{}{
		"geo_zone": "gulshan",
	}, http.StatusOK)
	var assignResp struct {
		Variant string `json:"variant"`
	}
	unwrapData(t, raw, &assignResp)
	if assignResp.Variant != "control" && assignResp.Variant != "variant_b" {
		t.Fatalf("unexpected variant: %s", assignResp.Variant)
	}

	mustCallJSON(t, rEmp, http.MethodPost, "/experiments/"+createdExpID+"/convert", map[string]interface{}{
		"variant": assignResp.Variant,
		"revenue": 45000,
	}, http.StatusOK)

	mustCallJSON(t, rOwner, http.MethodGet, "/admin/experiments/metrics", nil, http.StatusOK)
	mustCallJSON(t, rOwner, http.MethodGet, "/admin/demo/live-overview", nil, http.StatusOK)
}
