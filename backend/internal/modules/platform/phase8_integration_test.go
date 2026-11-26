package platform

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func TestIntegration_Phase8_EcosystemIoTLedger3D(t *testing.T) {
	db := openVerticalTestDB(t)
	h := NewHandler(db, nil, nil)

	devID := uuid.New()
	merchID := uuid.New()
	prodID := uuid.New()

	if err := db.Exec(`
		INSERT INTO users (id, phone, email, password_hash, full_name, role, status)
		VALUES (?, ?, ?, 'hash', 'Phase8 Dev', 'super_admin', 'active')
	`, devID, fmt.Sprintf("+88017%08d", devID.ID()%100000000), fmt.Sprintf("p8d_%s@test.local", devID.String()[:8])).Error; err != nil {
		t.Fatalf("seed user: %v", err)
	}

	if err := db.Exec(`
		INSERT INTO merchants (id, user_id, business_name, slug, business_type, location, full_address, status)
		VALUES (?, ?, 'Phase8 Smart Store', ?, 'grocery', ST_GeogFromText('POINT(90.4125 23.8103)'), 'Gulshan, Dhaka', 'active')
	`, merchID, devID, "p8-store-"+merchID.String()[:8]).Error; err != nil {
		t.Fatalf("seed merchant: %v", err)
	}

	if err := db.Exec(`
		INSERT INTO products (id, merchant_id, name, price, is_available)
		VALUES (?, ?, 'Phase8 AR Coffee Mug', 35000, true)
	`, prodID, merchID).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}

	var createdVerificationCode string
	var createdMiniAppID string

	t.Cleanup(func() {
		if createdVerificationCode != "" {
			_ = db.Exec(`DELETE FROM supply_chain_ledger WHERE verification_code = ?`, createdVerificationCode)
		}
		_ = db.Exec(`DELETE FROM b2b_wholesale_orders WHERE buyer_user_id = ?`, devID)
		_ = db.Exec(`DELETE FROM dark_store_picks WHERE merchant_id = ?`, merchID)
		_ = db.Exec(`DELETE FROM iot_device_events WHERE user_id = ?`, devID)
		_ = db.Exec(`DELETE FROM locker_bookings WHERE user_id = ?`, devID)
		if createdMiniAppID != "" {
			_ = db.Exec(`DELETE FROM mini_app_installs WHERE mini_app_id = ?`, createdMiniAppID)
			_ = db.Exec(`DELETE FROM mini_apps WHERE id = ?`, createdMiniAppID)
		}
		_ = db.Exec(`DELETE FROM webhook_delivery_logs WHERE webhook_id IN (SELECT id FROM webhooks WHERE merchant_id = ?)`, merchID)
		_ = db.Exec(`DELETE FROM webhooks WHERE merchant_id = ?`, merchID)
		_ = db.Exec(`DELETE FROM api_keys WHERE user_id = ?`, devID)
		_ = db.Exec(`DELETE FROM products WHERE id = ?`, prodID)
		_ = db.Exec(`DELETE FROM merchants WHERE id = ?`, merchID)
		_ = db.Exec(`DELETE FROM users WHERE id = ?`, devID)
	})

	r := chi.NewRouter()
	mw := injectTestAuth(devID, "super_admin")
	h.RegisterPhase8DeveloperRoutes(r, mw, mw)
	h.RegisterPhase8EcosystemRoutes(r, mw, mw)
	r.Route("/restaurants", func(sub chi.Router) {
		sub.Use(mw)
		h.RegisterPhase8MerchantRoutes(sub)
	})
	r.Route("/admin", func(sub chi.Router) {
		sub.Use(mw)
		h.RegisterPhase8AdminDeveloperRoutes(sub)
	})

	// ── 1. API Key + X-API-Key POS Ping + Webhook ────────────────────
	raw := mustCallJSON(t, r, http.MethodPost, "/developer/keys", map[string]interface{}{
		"name": "Phase8 POS Terminal",
	}, http.StatusCreated)
	var keyCreated struct {
		SecretKey string `json:"secret_key"`
	}
	unwrapData(t, raw, &keyCreated)
	if keyCreated.SecretKey == "" {
		t.Fatalf("expected secret_key")
	}

	req := httptest.NewRequest(http.MethodGet, "/pos/ping", nil)
	req.Header.Set("X-API-Key", keyCreated.SecretKey)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected POS ping 200, got %d: %s", rec.Code, rec.Body.String())
	}

	raw = mustCallJSON(t, r, http.MethodPost, "/developer/webhooks", map[string]interface{}{
		"url":    "https://pos.kazi.test/hook",
		"events": []string{"order.created"},
	}, http.StatusCreated)
	var hookCreated struct {
		ID string `json:"id"`
	}
	unwrapData(t, raw, &hookCreated)
	mustCallJSON(t, r, http.MethodPost, "/developer/webhooks/"+hookCreated.ID+"/test", map[string]interface{}{}, http.StatusOK)

	// ── 2. Mini-App Submit -> Admin Approve -> Install ───────────────
	raw = mustCallJSON(t, r, http.MethodPost, "/mini-apps", map[string]interface{}{
		"name":        "Phase8 Calorie Tracker",
		"app_url":     "https://miniapps.kazi.test/calories",
		"description": "Track meal calories",
		"category":    "utility",
	}, http.StatusCreated)
	var appCreated struct {
		ID string `json:"id"`
	}
	unwrapData(t, raw, &appCreated)
	createdMiniAppID = appCreated.ID

	mustCallJSON(t, r, http.MethodPut, "/admin/mini-apps/"+createdMiniAppID+"/review", map[string]interface{}{
		"status": "approved",
	}, http.StatusOK)
	mustCallJSON(t, r, http.MethodPost, "/mini-apps/"+createdMiniAppID+"/install", map[string]interface{}{}, http.StatusOK)

	// ── 3. Smart Parcel Locker Book & Unlock ─────────────────────────
	raw = mustCallJSON(t, r, http.MethodGet, "/lockers", nil, http.StatusOK)
	var lockersResp struct {
		Lockers []struct {
			ID string `json:"id"`
		} `json:"lockers"`
	}
	unwrapData(t, raw, &lockersResp)
	if len(lockersResp.Lockers) == 0 {
		t.Fatalf("expected seeded smart lockers")
	}

	raw = mustCallJSON(t, r, http.MethodPost, "/lockers/book", map[string]interface{}{
		"locker_id": lockersResp.Lockers[0].ID,
	}, http.StatusCreated)
	var lockerBooked struct {
		PickupPIN string `json:"pickup_pin"`
	}
	unwrapData(t, raw, &lockerBooked)
	if len(lockerBooked.PickupPIN) != 6 {
		t.Fatalf("expected 6-digit pickup pin, got %s", lockerBooked.PickupPIN)
	}
	mustCallJSON(t, r, http.MethodPost, "/lockers/unlock", map[string]interface{}{
		"pickup_pin": lockerBooked.PickupPIN,
	}, http.StatusOK)

	// ── 4. IoT Cold-Chain, EV Carbon, Dark Store & B2B Wholesale ─────
	mustCallJSON(t, r, http.MethodPost, "/iot/events", map[string]interface{}{
		"device_type": "cold_chain",
		"device_id":   "FRIDGE-P8-01",
		"payload":     map[string]interface{}{"temp_c": 3.8},
	}, http.StatusCreated)

	mustCallJSON(t, r, http.MethodPost, "/iot/carbon", map[string]interface{}{
		"distance_km":  5.0,
		"vehicle_type": "ev_bike",
	}, http.StatusCreated)

	mustCallJSON(t, r, http.MethodPost, "/restaurants/my/dark-store-pick", map[string]interface{}{
		"picker_name":       "Picker Rahim",
		"item_count":        8,
		"pick_duration_sec": 95,
	}, http.StatusCreated)

	raw = mustCallJSON(t, r, http.MethodGet, "/b2b/wholesale", nil, http.StatusOK)
	var wsResp struct {
		Offers []struct {
			ID         string `json:"id"`
			MinOrderKg int    `json:"min_order_kg"`
		} `json:"offers"`
	}
	unwrapData(t, raw, &wsResp)
	if len(wsResp.Offers) == 0 {
		t.Fatalf("expected seeded B2B wholesale offers")
	}
	mustCallJSON(t, r, http.MethodPost, "/b2b/wholesale/orders", map[string]interface{}{
		"offer_id":    wsResp.Offers[0].ID,
		"quantity_kg": wsResp.Offers[0].MinOrderKg,
	}, http.StatusCreated)

	// ── 5. Cryptographic SHA-256 Supply-Chain Ledger & Verify ────────
	raw = mustCallJSON(t, r, http.MethodPost, "/ledger/record", map[string]interface{}{
		"entity_type":   "farm_batch",
		"product_name":  "Dinajpur Rice",
		"origin_farm":   "Padma Farm #1",
		"batch_lot":     "LOT-P8",
		"temperature_c": 4.1,
		"payload":       map[string]interface{}{"organic": true},
	}, http.StatusCreated)
	var ledgerResp struct {
		VerificationCode string `json:"verification_code"`
		BlockHash        string `json:"block_hash"`
	}
	unwrapData(t, raw, &ledgerResp)
	createdVerificationCode = ledgerResp.VerificationCode

	raw = mustCallJSON(t, r, http.MethodGet, "/ledger/verify/"+createdVerificationCode, nil, http.StatusOK)
	var verifyResp struct {
		Verified bool `json:"verified"`
	}
	unwrapData(t, raw, &verifyResp)
	if !verifyResp.Verified {
		t.Fatalf("expected SHA-256 ledger proof verified=true")
	}

	// ── 6. 3D / AR Product Update & Showcase ─────────────────────────
	mustCallJSON(t, r, http.MethodPut, "/restaurants/my/products/"+prodID.String()+"/3d", map[string]interface{}{
		"model_3d_url": "https://cdn.kazi.test/mug.glb",
		"ar_scale":     "1 1 1",
	}, http.StatusOK)
	mustCallJSON(t, r, http.MethodGet, "/showcase/3d", nil, http.StatusOK)
}
