package platform

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func callJSONWithStatus(t *testing.T, router chi.Router, method, target string, payload interface{}) (int, map[string]interface{}) {
	t.Helper()
	var bodyReader *bytes.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal payload: %v", err)
		}
		bodyReader = bytes.NewReader(b)
	} else {
		bodyReader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, target, bodyReader)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var parsed map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &parsed)
	return rec.Code, parsed
}

func unwrapData(t *testing.T, raw []byte, dst interface{}) {
	t.Helper()
	var env struct {
		Success bool            `json:"success"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("unmarshal envelope: %v (raw=%s)", err, string(raw))
	}
	if len(env.Data) == 0 || string(env.Data) == "null" {
		t.Fatalf("expected non-empty envelope.Data in response: %s", string(raw))
	}
	if err := json.Unmarshal(env.Data, dst); err != nil {
		t.Fatalf("unmarshal data: %v (data=%s)", err, string(env.Data))
	}
}

func TestIntegration_Phase4_AllergensPhotoCoachSubscriptions(t *testing.T) {
	db := openVerticalTestDB(t)
	h := NewHandler(db, nil, nil)

	custID := uuid.New()
	merchOwnerID := uuid.New()
	merchID := uuid.New()
	prodPeanutID := uuid.New()
	prodSafeID := uuid.New()
	prodSwapID := uuid.New()

	custPhone := fmt.Sprintf("+88016%08d", custID.ID()%100000000)
	merchPhone := fmt.Sprintf("+88017%08d", merchOwnerID.ID()%100000000)

	if err := db.Exec(`
		INSERT INTO users (id, phone, email, password_hash, full_name, role, status) VALUES
		  (?, ?, ?, 'hash', 'Phase4 Customer', 'super_admin', 'active'),
		  (?, ?, ?, 'hash', 'Phase4 Merchant Owner', 'merchant', 'active')`,
		custID, custPhone, fmt.Sprintf("p4c_%s@kazi.local", custID.String()[:8]),
		merchOwnerID, merchPhone, fmt.Sprintf("p4m_%s@kazi.local", merchOwnerID.String()[:8]),
	).Error; err != nil {
		t.Fatalf("create test users: %v", err)
	}

	if err := db.Exec(`
		INSERT INTO wallets (id, user_id, balance, currency, is_active) VALUES
		  (gen_random_uuid(), ?, 500000, 'BDT', true)`, custID,
	).Error; err != nil {
		t.Fatalf("create test wallet: %v", err)
	}

	if err := db.Exec(`
		INSERT INTO merchants (id, user_id, business_name, slug, business_type, location, full_address, status) VALUES
		  (?, ?, 'Phase4 Kitchen', ?, 'restaurant', ST_GeogFromText('POINT(90.4125 23.8103)'), 'Banani, Dhaka', 'active')`,
		merchID, merchOwnerID, "p4-kitchen-"+merchID.String()[:8],
	).Error; err != nil {
		t.Fatalf("create test merchant: %v", err)
	}

	if err := db.Exec(`
		INSERT INTO products (id, merchant_id, name, price, is_available) VALUES
		  (?, ?, 'Satay Peanut Chicken', 32000, true),
		  (?, ?, 'Fresh Lime Fizz', 12000, true),
		  (?, ?, 'Mint Cooler Drink', 15000, true)`,
		prodPeanutID, merchID,
		prodSafeID, merchID,
		prodSwapID, merchID,
	).Error; err != nil {
		t.Fatalf("create test products: %v", err)
	}

	t.Cleanup(func() {
		_ = db.Exec(`DELETE FROM subscription_box_items WHERE subscription_box_id IN (SELECT id FROM subscription_boxes WHERE user_id = ?)`, custID)
		_ = db.Exec(`DELETE FROM subscription_boxes WHERE user_id = ?`, custID)
		_ = db.Exec(`DELETE FROM ai_custom_bundles WHERE user_id = ?`, custID)
		_ = db.Exec(`DELETE FROM ai_audit_logs WHERE user_id = ?`, custID)
		_ = db.Exec(`DELETE FROM user_food_preferences WHERE user_id = ?`, custID)
		_ = db.Exec(`DELETE FROM order_status_history WHERE order_id IN (SELECT id FROM orders WHERE user_id = ?)`, custID)
		_ = db.Exec(`DELETE FROM order_items WHERE order_id IN (SELECT id FROM orders WHERE user_id = ?)`, custID)
		_ = db.Exec(`DELETE FROM orders WHERE user_id = ?`, custID)
		_ = db.Exec(`DELETE FROM loyalty_transactions WHERE account_id IN (SELECT id FROM loyalty_accounts WHERE user_id = ?)`, custID)
		_ = db.Exec(`DELETE FROM loyalty_accounts WHERE user_id = ?`, custID)
		_ = db.Exec(`DELETE FROM wallet_transactions WHERE wallet_id IN (SELECT id FROM wallets WHERE user_id = ?)`, custID)
		_ = db.Exec(`DELETE FROM wallets WHERE user_id = ?`, custID)
		_ = db.Exec(`DELETE FROM products WHERE id IN (?, ?, ?)`, prodPeanutID, prodSafeID, prodSwapID)
		_ = db.Exec(`DELETE FROM merchants WHERE id = ?`, merchID)
		_ = db.Exec(`DELETE FROM audit_logs WHERE user_id = ?`, custID)
		_ = db.Exec(`DELETE FROM users WHERE id IN (?, ?)`, custID, merchOwnerID)
	})

	buildRouter := func(uid uuid.UUID, role string) chi.Router {
		r := chi.NewRouter()
		mw := injectTestAuth(uid, role)
		r.Route("/ai", func(sub chi.Router) {
			sub.Use(mw)
			h.RegisterPhase4AIRoutes(sub)
		})
		r.Route("/orders", func(sub chi.Router) {
			h.RegisterPhase3OrderRoutes(sub, mw, mw)
		})
		r.Route("/restaurants", func(sub chi.Router) {
			sub.Use(mw)
			h.RegisterPhase4MerchantSubscriptionRoutes(sub)
			h.RegisterPhase4MerchantAllergenRoutes(sub)
		})
		h.RegisterPhase4SubscriptionRoutes(r, mw, mw)
		r.Route("/admin", func(sub chi.Router) {
			sub.Use(mw)
			h.RegisterPhase4AdminSubscriptionRoutes(sub)
		})
		return r
	}

	rCust := buildRouter(custID, "super_admin")
	rMerch := buildRouter(merchOwnerID, "merchant")

	// ── 1. Merchant Tags Allergen + Customer Sets Hard-Block Guard ───
	code, _ := callJSONWithStatus(t, rMerch, http.MethodPut, "/restaurants/my/products/"+prodPeanutID.String()+"/allergens", map[string]interface{}{
		"allergens": []string{"peanuts", "soy"},
	})
	if code != http.StatusOK {
		t.Fatalf("expected merchant allergen tag 200, got %d", code)
	}

	mustCallJSON(t, rCust, http.MethodPut, "/ai/allergens/profile", map[string]interface{}{
		"allergen_tags":        []string{"peanuts"},
		"dietary_restrictions": []string{"halal"},
		"hard_block_allergens": true,
	}, http.StatusOK)

	chkRaw := mustCallJSON(t, rCust, http.MethodPost, "/ai/allergens/check", map[string]interface{}{
		"product_ids": []string{prodPeanutID.String(), prodSafeID.String()},
	}, http.StatusOK)
	var chkData struct {
		HasConflicts bool               `json:"has_conflicts"`
		HardBlock    bool               `json:"hard_block"`
		Conflicts    []AllergenConflict `json:"conflicts"`
	}
	unwrapData(t, chkRaw, &chkData)
	if !chkData.HasConflicts || !chkData.HardBlock || len(chkData.Conflicts) != 1 || chkData.Conflicts[0].ProductID != prodPeanutID {
		t.Fatalf("unexpected allergen check response: %+v", chkData)
	}

	// Hard-block enforcement inside multi-checkout (must return 409 Conflict)
	blkCode, _ := callJSONWithStatus(t, rCust, http.MethodPost, "/orders/multi-checkout", map[string]interface{}{
		"merchants": []map[string]interface{}{
			{
				"merchant_id": merchID.String(),
				"order_type":  "delivery",
				"items": []map[string]interface{}{
					{"product_id": prodPeanutID.String(), "quantity": 1},
				},
			},
		},
		"delivery_address": "House 10, Banani, Dhaka",
		"payment_method":   "wallet",
	})
	if blkCode != http.StatusConflict {
		t.Fatalf("expected 409 Conflict when hard-blocked allergen ordered, got %d", blkCode)
	}

	// Safe order succeeds
	okCode, _ := callJSONWithStatus(t, rCust, http.MethodPost, "/orders/multi-checkout", map[string]interface{}{
		"merchants": []map[string]interface{}{
			{
				"merchant_id": merchID.String(),
				"order_type":  "delivery",
				"items": []map[string]interface{}{
					{"product_id": prodSafeID.String(), "quantity": 2},
				},
			},
		},
		"delivery_address": "House 10, Banani, Dhaka",
		"payment_method":   "wallet",
	})
	if okCode != http.StatusCreated {
		t.Fatalf("expected safe multi-checkout 201, got %d", okCode)
	}

	// ── 2. AI Photo-to-Order (1x1 transparent PNG + Dish Hint) ──────
	tinyPNG := "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="
	phRaw := mustCallJSON(t, rCust, http.MethodPost, "/ai/photo-order", map[string]interface{}{
		"image_base64": tinyPNG,
		"mime_type":    "image/png",
		"hint":         "Satay Peanut Chicken",
	}, http.StatusOK)
	var phData struct {
		DetectedDish string `json:"detected_dish"`
		Matches      []struct {
			ProductID           uuid.UUID `json:"product_id"`
			HasAllergenConflict bool      `json:"has_allergen_conflict"`
		} `json:"matches"`
	}
	unwrapData(t, phRaw, &phData)
	if len(phData.Matches) == 0 {
		t.Fatalf("expected photo-order matches, got 0")
	}
	foundPeanutMatch := false
	for _, m := range phData.Matches {
		if m.ProductID == prodPeanutID {
			foundPeanutMatch = true
			if !m.HasAllergenConflict {
				t.Fatalf("expected peanut match to carry allergen conflict warning")
			}
		}
	}
	if !foundPeanutMatch {
		t.Fatalf("expected Satay Peanut Chicken match in photo-order results")
	}

	// ── 3. AI Spending Coach & Generative Bundles ───────────────────
	mustCallJSON(t, rCust, http.MethodPut, "/ai/spending-coach/budget", map[string]interface{}{
		"monthly_budget_bdt": 8000,
	}, http.StatusOK)
	coachRaw := mustCallJSON(t, rCust, http.MethodGet, "/ai/spending-coach", nil, http.StatusOK)
	var coachData struct {
		Spent30dBDT      float64 `json:"spent_30d_bdt"`
		MonthlyBudgetBDT float64 `json:"monthly_budget_bdt"`
		OrderCount30d    int64   `json:"order_count_30d"`
	}
	unwrapData(t, coachRaw, &coachData)
	if coachData.MonthlyBudgetBDT != 8000 || coachData.OrderCount30d < 1 || coachData.Spent30dBDT < 240 {
		t.Fatalf("unexpected spending coach stats: %+v", coachData)
	}

	bunRaw := mustCallJSON(t, rCust, http.MethodPost, "/ai/bundles/generate", map[string]interface{}{
		"occasion":   "Family Refreshment Pack",
		"budget_bdt": 900,
	}, http.StatusCreated)
	var bunData struct {
		ID    uuid.UUID `json:"id"`
		Items []struct {
			ProductID uuid.UUID `json:"product_id"`
		} `json:"items"`
	}
	unwrapData(t, bunRaw, &bunData)
	if bunData.ID == uuid.Nil || len(bunData.Items) == 0 {
		t.Fatalf("expected generated bundle with items, got %+v", bunData)
	}
	for _, bi := range bunData.Items {
		if bi.ProductID == prodPeanutID {
			t.Fatalf("allergen product %s must never appear in user's generated bundle", prodPeanutID)
		}
	}

	// ── 4. Subscription Boxes (Create, Skip, Swap, Replenish, MRR) ─
	boxRaw := mustCallJSON(t, rCust, http.MethodPost, "/subscriptions/boxes", map[string]interface{}{
		"name":             "Daily Refreshers Box",
		"box_type":         "grocery",
		"frequency":        "weekly",
		"delivery_address": "House 10, Banani, Dhaka",
		"payment_method":   "wallet",
		"items": []map[string]interface{}{
			{"product_id": prodSafeID.String(), "quantity": 1},
		},
	}, http.StatusCreated)
	var createdBox struct {
		ID uuid.UUID `json:"id"`
	}
	unwrapData(t, boxRaw, &createdBox)
	if createdBox.ID == uuid.Nil {
		t.Fatalf("expected subscription box ID")
	}

	listRaw := mustCallJSON(t, rCust, http.MethodGet, "/subscriptions/boxes", nil, http.StatusOK)
	var boxes []struct {
		ID    uuid.UUID `json:"id"`
		Items []struct {
			ID uuid.UUID `json:"id"`
		} `json:"items"`
	}
	unwrapData(t, listRaw, &boxes)
	if len(boxes) != 1 || len(boxes[0].Items) != 1 {
		t.Fatalf("expected 1 box with 1 item, got %+v", boxes)
	}
	itemRowID := boxes[0].Items[0].ID

	// Skip date toggle
	skipRaw := mustCallJSON(t, rCust, http.MethodPost, "/subscriptions/boxes/"+createdBox.ID.String()+"/skip", map[string]interface{}{
		"skip_date": "2026-12-01",
	}, http.StatusOK)
	var skipResp struct {
		SkippedDates []string `json:"skipped_dates"`
	}
	unwrapData(t, skipRaw, &skipResp)
	if len(skipResp.SkippedDates) != 1 || skipResp.SkippedDates[0] != "2026-12-01" {
		t.Fatalf("expected skipped_dates=['2026-12-01'], got %+v", skipResp.SkippedDates)
	}

	// Swap box item
	swapRaw := mustCallJSON(t, rCust, http.MethodPut, "/subscriptions/boxes/"+createdBox.ID.String()+"/items", map[string]interface{}{
		"box_item_id":    itemRowID.String(),
		"new_product_id": prodSwapID.String(),
		"quantity":       1,
	}, http.StatusOK)
	var swapResp struct {
		PricePerDeliveryBDT float64 `json:"price_per_delivery_bdt"`
	}
	unwrapData(t, swapRaw, &swapResp)
	if swapResp.PricePerDeliveryBDT != 150 {
		t.Fatalf("expected swapped box price 150 BDT, got %v", swapResp.PricePerDeliveryBDT)
	}

	// Trigger immediate replenishment order
	trigRaw := mustCallJSON(t, rCust, http.MethodPost, "/subscriptions/boxes/"+createdBox.ID.String()+"/trigger-now", map[string]interface{}{}, http.StatusCreated)
	var trigResp struct {
		OrderID     uuid.UUID `json:"order_id"`
		OrderNumber string    `json:"order_number"`
	}
	unwrapData(t, trigRaw, &trigResp)
	if trigResp.OrderID == uuid.Nil || trigResp.OrderNumber == "" {
		t.Fatalf("expected auto-replenish order created, got %+v", trigResp)
	}

	// Pause box
	mustCallJSON(t, rCust, http.MethodPatch, "/subscriptions/boxes/"+createdBox.ID.String()+"/status", map[string]interface{}{
		"is_active":     false,
		"paused_reason": "Traveling out of town",
	}, http.StatusOK)

	// Merchant & Admin analytics checks
	mBoxesRaw := mustCallJSON(t, rMerch, http.MethodGet, "/restaurants/my/subscription-boxes", nil, http.StatusOK)
	var mBoxes struct {
		Boxes []map[string]interface{} `json:"boxes"`
	}
	unwrapData(t, mBoxesRaw, &mBoxes)
	if len(mBoxes.Boxes) < 1 {
		t.Fatalf("expected merchant subscription box listed")
	}

	aBoxesRaw := mustCallJSON(t, rCust, http.MethodGet, "/admin/subscription-boxes", nil, http.StatusOK)
	var aBoxes struct {
		PausedChurnRisk int `json:"paused_churn_risk"`
	}
	unwrapData(t, aBoxesRaw, &aBoxes)
	if aBoxes.PausedChurnRisk < 1 {
		t.Fatalf("expected paused_churn_risk >= 1 after pausing box, got %+v", aBoxes)
	}
}
