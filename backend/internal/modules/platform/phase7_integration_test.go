package platform

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func TestIntegration_Phase7_GlobalLocalizationOfflineSMS(t *testing.T) {
	db := openVerticalTestDB(t)
	h := NewHandler(db, nil, nil)

	custID := uuid.New()
	merchOwnerID := uuid.New()
	merchID := uuid.New()
	prodID := uuid.New()
	smsPhone := fmt.Sprintf("+88017%08d", custID.ID()%100000000)

	if err := db.Exec(`
		INSERT INTO users (id, phone, email, password_hash, full_name, role, status) VALUES
		(?, ?, ?, 'hash', 'Phase7 Global User', 'super_admin', 'active'),
		(?, ?, ?, 'hash', 'Phase7 Merchant', 'merchant', 'active')
	`,
		custID, smsPhone, fmt.Sprintf("p7u_%s@test.local", custID.String()[:8]),
		merchOwnerID, fmt.Sprintf("+88018%08d", merchOwnerID.ID()%100000000), fmt.Sprintf("p7m_%s@test.local", merchOwnerID.String()[:8]),
	).Error; err != nil {
		t.Fatalf("seed users: %v", err)
	}

	if err := db.Exec(`
		INSERT INTO merchants (id, user_id, business_name, slug, business_type, location, full_address, status)
		VALUES (?, ?, 'Phase7 Global Grill', ?, 'restaurant', ST_GeogFromText('POINT(90.4125 23.8103)'), 'Dhanmondi, Dhaka', 'active')
	`, merchID, merchOwnerID, "p7-grill-"+merchID.String()[:8]).Error; err != nil {
		t.Fatalf("seed merchant: %v", err)
	}

	if err := db.Exec(`
		INSERT INTO products (id, merchant_id, name, price, is_available)
		VALUES (?, ?, 'Phase7Burger Special', 25000, true)
	`, prodID, merchID).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}

	t.Cleanup(func() {
		_ = db.Exec(`DELETE FROM order_items WHERE order_id IN (SELECT id FROM orders WHERE user_id = ?)`, custID)
		_ = db.Exec(`DELETE FROM orders WHERE user_id = ?`, custID)
		_ = db.Exec(`DELETE FROM sms_inbound_orders WHERE phone = ?`, smsPhone)
		_ = db.Exec(`DELETE FROM user_accessibility_prefs WHERE user_id = ?`, custID)
		_ = db.Exec(`DELETE FROM products WHERE id = ?`, prodID)
		_ = db.Exec(`DELETE FROM merchants WHERE id = ?`, merchID)
		_ = db.Exec(`DELETE FROM users WHERE id IN (?, ?)`, custID, merchOwnerID)
	})

	r := chi.NewRouter()
	mw := injectTestAuth(custID, "super_admin")
	h.RegisterPhase7Routes(r, mw, mw)
	r.Route("/admin", func(sub chi.Router) {
		sub.Use(mw)
		h.RegisterPhase7AdminRoutes(sub)
	})

	// ── 1. Multi-Currency FX & VAT Quote ─────────────────────────────
	raw := mustCallJSON(t, r, http.MethodGet, "/localization/currencies", nil, http.StatusOK)
	var curList struct {
		Currencies []struct {
			Currency string `json:"currency"`
		} `json:"currencies"`
	}
	unwrapData(t, raw, &curList)
	if len(curList.Currencies) < 5 {
		t.Fatalf("expected >= 5 currencies, got %d", len(curList.Currencies))
	}

	raw = mustCallJSON(t, r, http.MethodGet, "/localization/quote?currency=AED&amount_bdt=1000", nil, http.StatusOK)
	var quoteResp struct {
		Currency        string  `json:"currency"`
		ConvertedAmount float64 `json:"converted_amount"`
		TotalWithVAT    float64 `json:"total_with_vat"`
	}
	unwrapData(t, raw, &quoteResp)
	if quoteResp.Currency != "AED" || quoteResp.TotalWithVAT <= quoteResp.ConvertedAmount {
		t.Fatalf("unexpected AED quote: %+v", quoteResp)
	}

	// ── 2. AI Real-Time Translation (Arabic RTL + Bengali) ───────────
	raw = mustCallJSON(t, r, http.MethodPost, "/ai/translate", map[string]interface{}{
		"text":        "I am arriving in 5 minutes",
		"source_lang": "en",
		"target_lang": "ar",
	}, http.StatusOK)
	var trResp struct {
		TranslatedText string `json:"translated_text"`
		RTL            bool   `json:"rtl"`
	}
	unwrapData(t, raw, &trResp)
	if !trResp.RTL || trResp.TranslatedText == "" {
		t.Fatalf("expected RTL Arabic translation, got %+v", trResp)
	}

	// ── 3. Accessibility & Low-Bandwidth Prefs ───────────────────────
	mustCallJSON(t, r, http.MethodPut, "/localization/preferences", map[string]interface{}{
		"low_bandwidth":      true,
		"senior_mode":        true,
		"high_contrast":      false,
		"preferred_currency": "SAR",
		"preferred_locale":   "ar",
	}, http.StatusOK)

	raw = mustCallJSON(t, r, http.MethodGet, "/localization/preferences", nil, http.StatusOK)
	var prefResp struct {
		LowBandwidth      bool   `json:"low_bandwidth"`
		SeniorMode        bool   `json:"senior_mode"`
		PreferredCurrency string `json:"preferred_currency"`
	}
	unwrapData(t, raw, &prefResp)
	if !prefResp.LowBandwidth || !prefResp.SeniorMode || prefResp.PreferredCurrency != "SAR" {
		t.Fatalf("preferences did not persist: %+v", prefResp)
	}

	// ── 4. Feature-Phone Inbound SMS Ordering Webhook ────────────────
	raw = mustCallJSON(t, r, http.MethodPost, "/webhooks/sms/inbound", map[string]interface{}{
		"phone":   smsPhone,
		"message": "ORDER Phase7Burger 2 DHANMONDI",
	}, http.StatusCreated)
	var smsOrd struct {
		OrderID     string `json:"order_id"`
		OrderNumber string `json:"order_number"`
		Status      string `json:"status"`
		Reply       string `json:"reply"`
	}
	unwrapData(t, raw, &smsOrd)
	if smsOrd.OrderID == "" || smsOrd.Status != "ordered" {
		t.Fatalf("expected SMS order created, got %+v", smsOrd)
	}

	raw = mustCallJSON(t, r, http.MethodPost, "/webhooks/sms/inbound", map[string]interface{}{
		"phone":   smsPhone,
		"message": "STATUS",
	}, http.StatusOK)
	var smsStatus struct {
		Reply string `json:"reply"`
	}
	unwrapData(t, raw, &smsStatus)
	if !strings.Contains(smsStatus.Reply, smsOrd.OrderNumber) {
		t.Fatalf("expected STATUS reply to reference %s, got %s", smsOrd.OrderNumber, smsStatus.Reply)
	}

	mustCallJSON(t, r, http.MethodGet, "/admin/sms-orders", nil, http.StatusOK)
}
