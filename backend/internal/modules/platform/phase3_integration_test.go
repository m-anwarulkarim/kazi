package platform

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func TestIntegration_Phase3_LoyaltyCheckoutDineInReturns(t *testing.T) {
	db := openVerticalTestDB(t)
	h := NewHandler(db, nil, nil)

	custID := uuid.New()
	merchOwnerID := uuid.New()
	riderID := uuid.New()
	merch1ID := uuid.New()
	merch2ID := uuid.New()
	prod1ID := uuid.New()
	prod1ExtraID := uuid.New()
	prod2ID := uuid.New()
	couponPctID := uuid.New()
	couponFlatID := uuid.New()

	custPhone := fmt.Sprintf("+88015%08d", custID.ID()%100000000)
	merchPhone := fmt.Sprintf("+88014%08d", merchOwnerID.ID()%100000000)
	riderPhone := fmt.Sprintf("+88013%08d", riderID.ID()%100000000)

	if err := db.Exec(`
		INSERT INTO users (id, phone, email, password_hash, full_name, role, status) VALUES
		  (?, ?, ?, 'hash', 'Phase3 Customer', 'super_admin', 'active'),
		  (?, ?, ?, 'hash', 'Phase3 Merchant Owner', 'merchant', 'active'),
		  (?, ?, ?, 'hash', 'Phase3 Rider', 'driver', 'active')`,
		custID, custPhone, fmt.Sprintf("p3c_%s@kazi.local", custID.String()[:8]),
		merchOwnerID, merchPhone, fmt.Sprintf("p3m_%s@kazi.local", merchOwnerID.String()[:8]),
		riderID, riderPhone, fmt.Sprintf("p3r_%s@kazi.local", riderID.String()[:8]),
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
		  (?, ?, 'Phase3 Bistro', ?, 'restaurant', ST_GeogFromText('POINT(90.4125 23.8103)'), 'Gulshan 1, Dhaka', 'active'),
		  (?, ?, 'Phase3 Bakery', ?, 'grocery', ST_GeogFromText('POINT(90.4125 23.8103)'), 'Banani, Dhaka', 'active')`,
		merch1ID, merchOwnerID, "p3-bistro-"+merch1ID.String()[:8],
		merch2ID, merchOwnerID, "p3-bakery-"+merch2ID.String()[:8],
	).Error; err != nil {
		t.Fatalf("create test merchants: %v", err)
	}

	if err := db.Exec(`
		INSERT INTO products (id, merchant_id, name, price, is_available) VALUES
		  (?, ?, 'Biryani Platter', 45000, true),
		  (?, ?, 'Mint Borhani', 8000, true),
		  (?, ?, 'Artisan Croissant', 25000, true)`,
		prod1ID, merch1ID,
		prod1ExtraID, merch1ID,
		prod2ID, merch2ID,
	).Error; err != nil {
		t.Fatalf("create test products: %v", err)
	}

	codePct := "P3PCT_" + custID.String()[:6]
	codeFlat := "P3FLAT_" + custID.String()[:6]
	if err := db.Exec(`
		INSERT INTO coupons (id, code, title, type, value, max_discount, min_order_amount, max_uses_per_user, applicable_to, starts_at, expires_at, is_active) VALUES
		  (?, ?, '10% Off Cap 50', 'percentage', 10, 5000, 10000, 5, 'all', now() - interval '1 day', now() + interval '7 days', true),
		  (?, ?, 'Flat 150 BDT Off', 'fixed', 15000, NULL, 50000, 5, 'all', now() - interval '1 day', now() + interval '7 days', true)`,
		couponPctID, codePct,
		couponFlatID, codeFlat,
	).Error; err != nil {
		t.Fatalf("create test coupons: %v", err)
	}

	var tierCreatedID, chCheckinID, chOrderID uuid.UUID

	t.Cleanup(func() {
		_ = db.Exec(`DELETE FROM return_shipments WHERE user_id = ? OR merchant_id IN (?, ?)`, custID, merch1ID, merch2ID)
		_ = db.Exec(`DELETE FROM table_reservations WHERE user_id = ? OR merchant_id IN (?, ?)`, custID, merch1ID, merch2ID)
		_ = db.Exec(`DELETE FROM order_status_history WHERE order_id IN (SELECT id FROM orders WHERE user_id = ?)`, custID)
		_ = db.Exec(`DELETE FROM order_items WHERE order_id IN (SELECT id FROM orders WHERE user_id = ?)`, custID)
		_ = db.Exec(`DELETE FROM orders WHERE user_id = ?`, custID)
		_ = db.Exec(`DELETE FROM coupon_usages WHERE user_id = ?`, custID)
		_ = db.Exec(`DELETE FROM coupons WHERE id IN (?, ?)`, couponPctID, couponFlatID)
		_ = db.Exec(`DELETE FROM user_challenge_progress WHERE user_id = ?`, custID)
		if chCheckinID != uuid.Nil {
			_ = db.Exec(`DELETE FROM gamification_challenges WHERE id = ?`, chCheckinID)
		}
		if chOrderID != uuid.Nil {
			_ = db.Exec(`DELETE FROM gamification_challenges WHERE id = ?`, chOrderID)
		}
		_ = db.Exec(`DELETE FROM loyalty_transactions WHERE account_id IN (SELECT id FROM loyalty_accounts WHERE user_id = ?)`, custID)
		_ = db.Exec(`DELETE FROM loyalty_accounts WHERE user_id = ?`, custID)
		if tierCreatedID != uuid.Nil {
			_ = db.Exec(`DELETE FROM loyalty_tiers WHERE id = ?`, tierCreatedID)
		}
		_ = db.Exec(`DELETE FROM products WHERE id IN (?, ?, ?)`, prod1ID, prod1ExtraID, prod2ID)
		_ = db.Exec(`DELETE FROM merchants WHERE id IN (?, ?)`, merch1ID, merch2ID)
		_ = db.Exec(`DELETE FROM wallet_transactions WHERE wallet_id IN (SELECT id FROM wallets WHERE user_id = ?)`, custID)
		_ = db.Exec(`DELETE FROM wallets WHERE user_id = ?`, custID)
		_ = db.Exec(`DELETE FROM audit_logs WHERE user_id = ?`, custID)
		_ = db.Exec(`DELETE FROM users WHERE id IN (?, ?, ?)`, custID, merchOwnerID, riderID)
	})

	buildRouter := func(uid uuid.UUID, role string) chi.Router {
		r := chi.NewRouter()
		mw := injectTestAuth(uid, role)
		r.Route("/loyalty", func(sub chi.Router) { h.RegisterPhase3LoyaltyRoutes(sub, mw) })
		r.Route("/orders", func(sub chi.Router) { h.RegisterPhase3OrderRoutes(sub, mw, mw) })
		r.Route("/restaurants", func(sub chi.Router) {
			sub.Use(mw)
			h.RegisterPhase3MerchantRoutes(sub)
		})
		r.Group(func(sub chi.Router) {
			sub.Use(mw)
			h.RegisterPhase3DriverReturnRoutes(sub)
		})
		h.RegisterPhase3DineInAndReturnRoutes(r, mw)
		r.Route("/admin", func(sub chi.Router) {
			sub.Use(mw)
			h.RegisterPhase3AdminLoyaltyRoutes(sub)
		})
		return r
	}

	routerCust := buildRouter(custID, "super_admin")
	routerMerch := buildRouter(merchOwnerID, "merchant")
	routerRider := buildRouter(riderID, "driver")

	// ── 1. Admin Loyalty Tier & Missions + Customer Check-In, Claim & Family Pool ──
	tRaw := mustCallJSON(t, routerCust, http.MethodPost, "/admin/loyalty/tiers", map[string]interface{}{
		"name":       "Diamond QA",
		"name_bn":    "ডায়মন্ড",
		"min_points": 50000,
		"multiplier": 2.5,
		"benefits":   []string{"Priority Delivery"},
		"sort_order": 9,
	}, http.StatusCreated)
	var idWrap struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(tRaw, &idWrap)
	tierCreatedID, _ = uuid.Parse(idWrap.Data.ID)

	ch1Raw := mustCallJSON(t, routerCust, http.MethodPost, "/admin/loyalty/challenges", map[string]interface{}{
		"title":         "Daily Check-In Test",
		"type":          "daily",
		"target_action": "daily_checkin",
		"target_value":  1,
		"reward_points": 75,
	}, http.StatusCreated)
	_ = json.Unmarshal(ch1Raw, &idWrap)
	chCheckinID, _ = uuid.Parse(idWrap.Data.ID)

	ch2Raw := mustCallJSON(t, routerCust, http.MethodPost, "/admin/loyalty/challenges", map[string]interface{}{
		"title":         "Multi Store Order Mission",
		"type":          "weekly",
		"target_action": "orders",
		"target_value":  2,
		"reward_points": 120,
	}, http.StatusCreated)
	_ = json.Unmarshal(ch2Raw, &idWrap)
	chOrderID, _ = uuid.Parse(idWrap.Data.ID)

	mustCallJSON(t, routerCust, http.MethodPost, "/loyalty/challenges/"+chCheckinID.String()+"/progress", map[string]interface{}{}, http.StatusOK)
	mustCallJSON(t, routerCust, http.MethodPost, "/loyalty/challenges/"+chCheckinID.String()+"/claim", map[string]interface{}{}, http.StatusOK)
	mustCallJSON(t, routerCust, http.MethodPut, "/loyalty/family-pool", map[string]interface{}{"enabled": true}, http.StatusOK)

	// ── 2. Best Coupon Finder ───────────────────────────────────────────────
	bestRaw := mustCallJSON(t, routerCust, http.MethodPost, "/orders/coupons/best", map[string]interface{}{
		"subtotal":     700,
		"delivery_fee": 30,
	}, http.StatusOK)
	var bestWrap struct {
		Data struct {
			BestCoupon *struct {
				Code string `json:"code"`
			} `json:"best_coupon"`
			SavingsBDT float64 `json:"savings_bdt"`
		} `json:"data"`
	}
	_ = json.Unmarshal(bestRaw, &bestWrap)
	if bestWrap.Data.BestCoupon == nil || bestWrap.Data.BestCoupon.Code != codeFlat || bestWrap.Data.SavingsBDT != 150 {
		t.Fatalf("expected best coupon %s (৳150), got %+v (%.2f)", codeFlat, bestWrap.Data.BestCoupon, bestWrap.Data.SavingsBDT)
	}

	// ── 3. Multi-Merchant Unified Checkout + Wallet Payment ─────────────────
	// Merch1: 450 + 30 delivery = 480; Merch2: 250 + 30 delivery = 280; combined sub = 700, flat discount = 150 => 610 BDT total
	multiRaw := mustCallJSON(t, routerCust, http.MethodPost, "/orders/multi-checkout", map[string]interface{}{
		"merchants": []map[string]interface{}{
			{
				"merchant_id":      merch1ID.String(),
				"order_type":       "delivery",
				"delivery_fee_bdt": 30,
				"table_number":     "",
				"items":            []map[string]interface{}{{"product_id": prod1ID.String(), "quantity": 1}},
			},
			{
				"merchant_id":      merch2ID.String(),
				"order_type":       "delivery",
				"delivery_fee_bdt": 30,
				"items":            []map[string]interface{}{{"product_id": prod2ID.String(), "quantity": 1}},
			},
		},
		"delivery_address": "House 12, Gulshan 1, Dhaka",
		"delivery_lat":     23.8103,
		"delivery_lng":     90.4125,
		"payment_method":   "wallet",
		"coupon_code":      codeFlat,
	}, http.StatusCreated)
	var multiWrap struct {
		Data struct {
			GrandTotalBDT float64 `json:"grand_total_bdt"`
			Orders        []struct {
				ID          string `json:"id"`
				OrderNumber string `json:"order_number"`
			} `json:"orders"`
		} `json:"data"`
	}
	_ = json.Unmarshal(multiRaw, &multiWrap)
	if len(multiWrap.Data.Orders) != 2 || multiWrap.Data.GrandTotalBDT != 610 {
		t.Fatalf("unexpected multi-checkout response: %+v", multiWrap.Data)
	}
	order1ID := multiWrap.Data.Orders[0].ID

	// Verify 2-order challenge completed automatically & claim its +120 pts reward
	mustCallJSON(t, routerCust, http.MethodPost, "/loyalty/challenges/"+chOrderID.String()+"/claim", map[string]interface{}{}, http.StatusOK)

	// ── 4. Post-Checkout 2-Minute Quick Edit ────────────────────────────────
	qeStatus := mustCallJSON(t, routerCust, http.MethodGet, "/orders/"+order1ID+"/quick-edit-status", nil, http.StatusOK)
	if !bytes.Contains(qeStatus, []byte(`"can_edit":true`)) {
		t.Fatalf("expected quick-edit window active, got: %s", string(qeStatus))
	}
	mustCallJSON(t, routerCust, http.MethodPatch, "/orders/"+order1ID+"/quick-edit", map[string]interface{}{
		"delivery_note": "Ring bell twice please",
		"add_items":     []map[string]interface{}{{"product_id": prod1ExtraID.String(), "quantity": 1}},
	}, http.StatusOK)

	// ── 5. Dine-In Table Reservation, QR Table Links & Curbside ─────────────
	resRaw := mustCallJSON(t, routerCust, http.MethodPost, "/dine-in/reservations", map[string]interface{}{
		"merchant_id":  merch1ID.String(),
		"booking_type": "dine_in",
		"guest_name":   "Phase3 Customer",
		"party_size":   4,
		"notes":        "Corner booth",
	}, http.StatusCreated)
	_ = json.Unmarshal(resRaw, &idWrap)
	resID := idWrap.Data.ID

	mustCallJSON(t, routerMerch, http.MethodGet, "/restaurants/my/reservations", nil, http.StatusOK)
	mustCallJSON(t, routerMerch, http.MethodPut, "/restaurants/my/reservations/"+resID+"/status", map[string]interface{}{
		"status":     "confirmed",
		"table_code": "T-05",
	}, http.StatusOK)
	tblRaw := mustCallJSON(t, routerMerch, http.MethodGet, "/restaurants/my/dine-in/tables", nil, http.StatusOK)
	if !bytes.Contains(tblRaw, []byte("T-01")) {
		t.Fatalf("expected QR table paths, got: %s", string(tblRaw))
	}

	// ── 6. Reverse Return Pickup -> Rider -> Merchant Inspect & Auto-Refund ──
	// Mark order1 delivered so customer can request reverse pickup
	_ = db.Exec(`UPDATE orders SET status = 'delivered', delivered_at = now() WHERE id = ?`, order1ID).Error
	balBeforeRefund := readWalletBalanceBDT(t, db, custID)

	retRaw := mustCallJSON(t, routerCust, http.MethodPost, "/returns", map[string]interface{}{
		"order_id":        order1ID,
		"reason_category": "damaged",
		"reason":          "Spilled container in transit",
		"pickup_address":  "House 12, Gulshan 1, Dhaka",
		"pickup_slot":     "Evening 5-7 PM",
		"refund_method":   "wallet",
	}, http.StatusCreated)
	_ = json.Unmarshal(retRaw, &idWrap)
	retID := idWrap.Data.ID

	mustCallJSON(t, routerRider, http.MethodGet, "/drivers/returns", nil, http.StatusOK)
	mustCallJSON(t, routerRider, http.MethodPut, "/drivers/returns/"+retID+"/status", map[string]string{"action": "accept_pickup"}, http.StatusOK)
	mustCallJSON(t, routerRider, http.MethodPut, "/drivers/returns/"+retID+"/status", map[string]string{"action": "picked_up"}, http.StatusOK)
	mustCallJSON(t, routerRider, http.MethodPut, "/drivers/returns/"+retID+"/status", map[string]string{"action": "delivered_to_merchant"}, http.StatusOK)

	mustCallJSON(t, routerMerch, http.MethodGet, "/restaurants/my/returns", nil, http.StatusOK)
	mustCallJSON(t, routerMerch, http.MethodPut, "/restaurants/my/returns/"+retID+"/inspect", map[string]interface{}{
		"inspection_result": "approved",
		"inspection_notes":  "Confirmed damaged seal, full wallet refund approved",
	}, http.StatusOK)

	balAfterRefund := readWalletBalanceBDT(t, db, custID)
	if balAfterRefund <= balBeforeRefund {
		t.Fatalf("expected wallet balance to increase after approved return refund: before=%.2f after=%.2f", balBeforeRefund, balAfterRefund)
	}
}
