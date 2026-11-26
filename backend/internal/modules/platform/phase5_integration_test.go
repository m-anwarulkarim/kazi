package platform

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func TestIntegration_Phase5_ReelsLiveCreatorsWetMarket(t *testing.T) {
	db := openVerticalTestDB(t)
	h := NewHandler(db, nil, nil)

	custID := uuid.New()
	merchOwnerID := uuid.New()
	riderID := uuid.New()
	merchID := uuid.New()
	prodID := uuid.New()

	// Seed users, merchant, product & loyalty account
	if err := db.Exec(`
		INSERT INTO users (id, phone, email, password_hash, full_name, role, status) VALUES
		(?, ?, ?, 'hash', 'Phase5 Customer', 'customer', 'active'),
		(?, ?, ?, 'hash', 'Phase5 Merchant', 'merchant', 'active'),
		(?, ?, ?, 'hash', 'Phase5 Shopper', 'driver', 'active')
	`,
		custID, fmt.Sprintf("+88017%08d", custID.ID()%100000000), fmt.Sprintf("p5c_%s@test.local", custID.String()[:8]),
		merchOwnerID, fmt.Sprintf("+88018%08d", merchOwnerID.ID()%100000000), fmt.Sprintf("p5m_%s@test.local", merchOwnerID.String()[:8]),
		riderID, fmt.Sprintf("+88019%08d", riderID.ID()%100000000), fmt.Sprintf("p5r_%s@test.local", riderID.String()[:8]),
	).Error; err != nil {
		t.Fatalf("seed users: %v", err)
	}

	if err := db.Exec(`
		INSERT INTO merchants (id, user_id, business_name, slug, business_type, location, full_address, status)
		VALUES (?, ?, 'Dhaka Fresh Kitchen', ?, 'restaurant', ST_GeogFromText('POINT(90.4125 23.8103)'), 'Banani, Dhaka', 'active')
	`, merchID, merchOwnerID, "p5-kitchen-"+merchID.String()[:8]).Error; err != nil {
		t.Fatalf("seed merchant: %v", err)
	}

	if err := db.Exec(`
		INSERT INTO products (id, merchant_id, name, name_bn, price, is_available)
		VALUES (?, ?, 'Special Kacchi Platter', 'স্পেশাল কাচ্চি প্ল্যাটার', 45000, true)
	`, prodID, merchID).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}

	if err := db.Exec(`
		INSERT INTO loyalty_accounts (id, user_id, total_points, available_points)
		VALUES (?, ?, 100, 100) ON CONFLICT DO NOTHING
	`, uuid.New(), custID).Error; err != nil {
		t.Fatalf("seed loyalty: %v", err)
	}

	t.Cleanup(func() {
		_ = db.Exec(`DELETE FROM fresh_market_orders WHERE user_id = ?`, custID)
		_ = db.Exec(`DELETE FROM creator_affiliate_events WHERE creator_id IN (SELECT id FROM creator_storefronts WHERE user_id = ?)`, custID)
		_ = db.Exec(`DELETE FROM creator_follows WHERE user_id = ?`, custID)
		_ = db.Exec(`DELETE FROM creator_curated_products WHERE product_id = ?`, prodID)
		_ = db.Exec(`DELETE FROM creator_storefronts WHERE user_id = ?`, custID)
		_ = db.Exec(`DELETE FROM live_stream_comments WHERE user_id = ?`, custID)
		_ = db.Exec(`DELETE FROM live_shopping_streams WHERE merchant_id = ?`, merchID)
		_ = db.Exec(`DELETE FROM ugc_submissions WHERE user_id = ?`, custID)
		_ = db.Exec(`DELETE FROM reel_likes WHERE user_id = ?`, custID)
		_ = db.Exec(`DELETE FROM shoppable_reels WHERE merchant_id = ? OR author_id = ?`, merchID, custID)
		_ = db.Exec(`DELETE FROM loyalty_accounts WHERE user_id = ?`, custID)
		_ = db.Exec(`DELETE FROM products WHERE id = ?`, prodID)
		_ = db.Exec(`DELETE FROM merchants WHERE id = ?`, merchID)
		_ = db.Exec(`DELETE FROM users WHERE id IN (?, ?, ?)`, custID, merchOwnerID, riderID)
	})

	buildRouter := func(uid uuid.UUID, role string) chi.Router {
		r := chi.NewRouter()
		mw := injectTestAuth(uid, role)
		h.RegisterPhase5ReelsLiveRoutes(r, mw, mw)
		h.RegisterPhase5CreatorsAndWetMarketRoutes(r, mw, mw)
		r.Route("/merchants", func(sub chi.Router) {
			sub.Use(mw)
			h.RegisterPhase5MerchantReelsRoutes(sub)
		})
		r.Route("/admin", func(sub chi.Router) {
			sub.Use(mw)
			h.RegisterPhase5AdminReelsRoutes(sub)
			h.RegisterPhase5AdminCreatorsAndWetMarketRoutes(sub)
		})
		r.Group(func(sub chi.Router) {
			sub.Use(mw)
			h.RegisterPhase5DriverWetMarketRoutes(sub)
		})
		return r
	}

	rCust := buildRouter(custID, "customer")
	rMerch := buildRouter(merchOwnerID, "merchant")
	rAdmin := buildRouter(custID, "super_admin")
	rRider := buildRouter(riderID, "driver")

	// ── 1. Shoppable Reels + Like + Cart-Add + UGC Reward ────────────
	raw := mustCallJSON(t, rMerch, http.MethodPost, "/merchants/my/reels", map[string]interface{}{
		"title":       "Sizzling Kacchi Reel",
		"title_bn":    "গরম কাচ্চি রিল",
		"video_url":   "https://cdn.kazi.test/kacchi.mp4",
		"product_ids": []string{prodID.String()},
		"tags":        []string{"kacchi", "dhaka"},
	}, http.StatusCreated)
	var reelCreated struct {
		ID string `json:"id"`
	}
	unwrapData(t, raw, &reelCreated)
	if reelCreated.ID == "" {
		t.Fatalf("expected reel id")
	}

	raw = mustCallJSON(t, rCust, http.MethodGet, "/reels/feed", nil, http.StatusOK)
	var feedResp struct {
		Reels []struct {
			ID       string `json:"id"`
			Products []struct {
				ID string `json:"id"`
			} `json:"products"`
		} `json:"reels"`
	}
	unwrapData(t, raw, &feedResp)
	if len(feedResp.Reels) == 0 {
		t.Fatalf("expected reels in feed")
	}

	mustCallJSON(t, rCust, http.MethodPost, "/reels/"+reelCreated.ID+"/like", map[string]interface{}{}, http.StatusOK)
	mustCallJSON(t, rCust, http.MethodPost, "/reels/"+reelCreated.ID+"/cart-add", map[string]interface{}{}, http.StatusOK)

	// Submit UGC & Admin Approve
	raw = mustCallJSON(t, rCust, http.MethodPost, "/reels/ugc", map[string]interface{}{
		"title":      "My Unboxing Review",
		"video_url":  "https://cdn.kazi.test/ugc.mp4",
		"product_id": prodID.String(),
	}, http.StatusCreated)
	var ugcCreated struct {
		ID string `json:"id"`
	}
	unwrapData(t, raw, &ugcCreated)

	mustCallJSON(t, rAdmin, http.MethodPut, "/admin/ugc/"+ugcCreated.ID+"/review", map[string]interface{}{
		"status":        "approved",
		"reward_points": 150,
		"publish_reel":  true,
	}, http.StatusOK)

	var pts int
	_ = db.Raw(`SELECT available_points FROM loyalty_accounts WHERE user_id = ?`, custID).Scan(&pts).Error
	if pts != 250 {
		t.Fatalf("expected 250 loyalty points after UGC approval, got %d", pts)
	}

	// ── 2. Live Shopping Stream + Viewer + Comments ──────────────────
	raw = mustCallJSON(t, rMerch, http.MethodPost, "/merchants/my/live-streams", map[string]interface{}{
		"title":             "Midnight Kacchi Flash Live",
		"stream_url":        "https://cdn.kazi.test/live.mp4",
		"product_ids":       []string{prodID.String()},
		"pinned_product_id": prodID.String(),
		"go_live_now":       true,
	}, http.StatusCreated)
	var liveCreated struct {
		ID string `json:"id"`
	}
	unwrapData(t, raw, &liveCreated)

	mustCallJSON(t, rCust, http.MethodPost, "/live-streams/"+liveCreated.ID+"/join", map[string]interface{}{}, http.StatusOK)
	mustCallJSON(t, rCust, http.MethodPost, "/live-streams/"+liveCreated.ID+"/comments", map[string]interface{}{
		"message": "Looks delicious! Ordering now.",
	}, http.StatusCreated)

	// ── 3. Creator Storefront + Curation + Affiliate Commission ──────
	slug := "chef-rafi-" + custID.String()[:6]
	mustCallJSON(t, rCust, http.MethodPost, "/creators/me/onboard", map[string]interface{}{
		"name":      "Chef Rafi",
		"slug":      slug,
		"bio":       "Dhaka food explorer",
		"specialty": "Biryani",
	}, http.StatusCreated)

	mustCallJSON(t, rCust, http.MethodPost, "/creators/me/products", map[string]interface{}{
		"product_id": prodID.String(),
		"note":       "Must try!",
	}, http.StatusCreated)

	mustCallJSON(t, rCust, http.MethodPost, "/creators/"+slug+"/follow", map[string]interface{}{}, http.StatusOK)
	raw = mustCallJSON(t, rCust, http.MethodPost, "/creators/"+slug+"/track", map[string]interface{}{
		"product_id":   prodID.String(),
		"event_type":   "purchase",
		"order_amount": 100000, // 1000 BDT
	}, http.StatusOK)
	var trackResp struct {
		CommissionAmount int64 `json:"commission_amount"`
	}
	unwrapData(t, raw, &trackResp)
	if trackResp.CommissionAmount != 6000 {
		t.Fatalf("expected 6%% commission = 6000 paisa, got %d", trackResp.CommissionAmount)
	}

	// ── 4. Wet-Market Personal Shopper & Weight Confirmation ─────────
	raw = mustCallJSON(t, rCust, http.MethodPost, "/fresh-market/orders", map[string]interface{}{
		"market_name":     "Karwan Bazar",
		"delivery_slot":   "morning_express",
		"stalls":          []string{"fish", "veg"},
		"estimated_total": 50000,
		"items": []map[string]interface{}{
			{"name": "Rui Fish", "est_weight": "1.5kg", "est_price_bdt": 500},
		},
	}, http.StatusCreated)
	var wmCreated struct {
		ID string `json:"id"`
	}
	unwrapData(t, raw, &wmCreated)

	mustCallJSON(t, rRider, http.MethodPost, "/drivers/fresh-market/"+wmCreated.ID+"/claim", map[string]interface{}{}, http.StatusOK)
	mustCallJSON(t, rRider, http.MethodPut, "/drivers/fresh-market/"+wmCreated.ID+"/weight-adjust", map[string]interface{}{
		"actual_total":          56000,
		"voice_note_transcript": "Rui fish weighed 1.65kg fresh from Arot 4",
		"weight_adjustments":    []map[string]interface{}{{"item": "Rui Fish", "actual": "1.65kg"}},
	}, http.StatusOK)

	mustCallJSON(t, rCust, http.MethodPost, "/fresh-market/orders/"+wmCreated.ID+"/confirm-weight", map[string]interface{}{}, http.StatusOK)
	mustCallJSON(t, rRider, http.MethodPut, "/drivers/fresh-market/"+wmCreated.ID+"/status", map[string]interface{}{
		"status": "delivered",
	}, http.StatusOK)
}
