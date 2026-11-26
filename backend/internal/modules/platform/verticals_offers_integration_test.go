package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func openVerticalTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("KAZI_TEST_DB_DSN")
	if dsn == "" {
		t.Skip("KAZI_TEST_DB_DSN not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	return db
}

func injectTestAuth(userID uuid.UUID, role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), middleware.UserIDKey, userID)
			ctx = context.WithValue(ctx, middleware.UserRoleKey, role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func TestIntegration_Phase1Verticals_EndToEnd(t *testing.T) {
	db := openVerticalTestDB(t)
	h := NewHandler(db, nil, nil)

	uid := uuid.New()
	walletID := uuid.New()
	phone := fmt.Sprintf("+88019%08d", uid.ID()%100000000)
	email := fmt.Sprintf("vert_test_%s@kazi.local", uid.String()[:8])

	if err := db.Exec(`
		INSERT INTO users (id, phone, email, password_hash, full_name, role, status)
		VALUES (?, ?, ?, 'test_hash', 'Vertical E2E Tester', 'super_admin', 'active')`,
		uid, phone, email,
	).Error; err != nil {
		t.Fatalf("create test user: %v", err)
	}
	if err := db.Exec(`
		INSERT INTO wallets (id, user_id, balance, currency, is_active)
		VALUES (?, ?, 500000, 'BDT', true)`,
		walletID, uid,
	).Error; err != nil {
		t.Fatalf("create test wallet: %v", err)
	}

	var createdOfferIDs []uuid.UUID
	t.Cleanup(func() {
		_ = db.Exec(`DELETE FROM event_tickets WHERE user_id = ?`, uid)
		_ = db.Exec(`DELETE FROM telehealth_sessions WHERE patient_id = ?`, uid)
		_ = db.Exec(`DELETE FROM charity_donations WHERE user_id = ?`, uid)
		_ = db.Exec(`DELETE FROM home_service_bookings WHERE user_id = ?`, uid)
		_ = db.Exec(`DELETE FROM travel_bookings WHERE user_id = ?`, uid)
		_ = db.Exec(`DELETE FROM transport_tickets WHERE user_id = ?`, uid)
		_ = db.Exec(`DELETE FROM service_bookings WHERE user_id = ?`, uid)
		for _, oid := range createdOfferIDs {
			_ = db.Exec(`DELETE FROM service_offers WHERE id = ?`, oid)
		}
		_ = db.Exec(`DELETE FROM wallet_transactions WHERE wallet_id = ?`, walletID)
		_ = db.Exec(`DELETE FROM wallets WHERE id = ?`, walletID)
		_ = db.Exec(`DELETE FROM audit_logs WHERE user_id = ?`, uid)
		_ = db.Exec(`DELETE FROM users WHERE id = ?`, uid)
	})

	r := chi.NewRouter()
	authMw := injectTestAuth(uid, "super_admin")
	r.Route("/verticals", func(sub chi.Router) {
		h.RegisterVerticalsRoutes(sub, authMw, authMw)
	})
	r.Route("/admin", func(sub chi.Router) {
		h.RegisterAdminRoutes(sub, authMw)
	})

	doReq := func(method, path string, body interface{}) (int, map[string]interface{}) {
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		var out map[string]interface{}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}

	// 1. Admin creates Events offer with VIP row pricing + 20 seats capacity
	code, res := doReq(http.MethodPost, "/admin/verticals/offers", map[string]interface{}{
		"vertical":       "events",
		"category":       "concert",
		"title":          "Integration Test Live Concert",
		"title_bn":       "টেস্ট লাইভ কনসার্ট",
		"provider_name":  "ICCB Hall",
		"price_bdt":      500,
		"duration_label": "8:00 PM",
		"total_capacity": 20,
		"metadata": map[string]interface{}{
			"rows": 4, "cols": 5, "vip_rows": []string{"A"}, "vip_price_bdt": 1200, "venue": "ICCB Dhaka",
		},
	})
	if code != http.StatusCreated {
		t.Fatalf("create event offer status=%d body=%v", code, res)
	}
	evtOfferID, _ := uuid.Parse(res["data"].(map[string]interface{})["id"].(string))
	createdOfferIDs = append(createdOfferIDs, evtOfferID)

	// 2. Book VIP A1 (1200) + regular B2 (500) via Wallet => expects 1700 BDT deducted
	code, bkRes := doReq(http.MethodPost, "/verticals/bookings", map[string]interface{}{
		"vertical":       "events",
		"offer_id":       evtOfferID.String(),
		"seat_labels":    []string{"A1", "B2"},
		"payment_method": "wallet",
		"address":        "Dhaka",
	})
	if code != http.StatusCreated {
		t.Fatalf("create event booking status=%d body=%v", code, bkRes)
	}
	bkData := bkRes["data"].(map[string]interface{})
	bkEvtID := bkData["id"].(string)
	if int(bkData["amount_bdt"].(float64)) != 1700 {
		t.Fatalf("expected amount_bdt 1700, got %v", bkData["amount_bdt"])
	}

	var walBal int64
	_ = db.Raw(`SELECT balance FROM wallets WHERE id = ?`, walletID).Scan(&walBal)
	if walBal != 330000 { // 500000 - 170000 = 330000 paisa
		t.Fatalf("expected wallet balance 330000 paisa after debit, got %d", walBal)
	}

	// 3. Verify occupied_seats on public GET /verticals/offers/{id} & double-seat conflict protection
	code, detRes := doReq(http.MethodGet, "/verticals/offers/"+evtOfferID.String(), nil)
	if code != http.StatusOK {
		t.Fatalf("get offer detail failed: %d", code)
	}
	occSeats := detRes["data"].(map[string]interface{})["occupied_seats"].([]interface{})
	if len(occSeats) != 2 {
		t.Fatalf("expected 2 occupied seats, got %v", occSeats)
	}
	dupCode, _ := doReq(http.MethodPost, "/verticals/bookings", map[string]interface{}{
		"vertical": "events", "offer_id": evtOfferID.String(), "seat_labels": []string{"A1"}, "payment_method": "cod",
	})
	if dupCode != http.StatusBadRequest {
		t.Fatalf("expected 400 on duplicate seat A1, got %d", dupCode)
	}

	// 4. Cancel Event Booking => wallet auto-refunds back to 500000 paisa & seats freed
	cancelCode, _ := doReq(http.MethodPost, "/verticals/bookings/"+bkEvtID+"/cancel", map[string]interface{}{})
	if cancelCode != http.StatusOK {
		t.Fatalf("cancel booking failed: %d", cancelCode)
	}
	_ = db.Raw(`SELECT balance FROM wallets WHERE id = ?`, walletID).Scan(&walBal)
	if walBal != 500000 {
		t.Fatalf("expected wallet balance refunded to 500000, got %d", walBal)
	}

	// 5. Telehealth offer -> booking -> E-Prescription -> Rate -> rating_avg verified
	code, docOfferRes := doReq(http.MethodPost, "/admin/verticals/offers", map[string]interface{}{
		"vertical": "telehealth", "category": "general_physician", "title": "Dr. Test Video Consult",
		"provider_name": "Dr. Test BMDC", "price_bdt": 400, "duration_label": "20 min",
		"metadata": map[string]interface{}{"bmdc_no": "BMDC-999"},
	})
	if code != http.StatusCreated {
		t.Fatalf("create doc offer status=%d", code)
	}
	docOfferID, _ := uuid.Parse(docOfferRes["data"].(map[string]interface{})["id"].(string))
	createdOfferIDs = append(createdOfferIDs, docOfferID)

	code, docBkRes := doReq(http.MethodPost, "/verticals/bookings", map[string]interface{}{
		"vertical": "telehealth", "offer_id": docOfferID.String(), "consult_mode": "video", "symptoms": "Fever", "payment_method": "cod",
	})
	if code != http.StatusCreated {
		t.Fatalf("create telehealth booking status=%d", code)
	}
	docBkID := docBkRes["data"].(map[string]interface{})["id"].(string)
	if docBkRes["data"].(map[string]interface{})["meeting_url"].(string) == "" {
		t.Fatalf("expected generated Jitsi meeting URL")
	}

	rxCode, _ := doReq(http.MethodPut, "/admin/verticals/bookings/"+docBkID+"/prescription", map[string]interface{}{
		"diagnosis":          "Viral Fever",
		"prescription":       []map[string]interface{}{{"medicine": "Napa 500mg", "dosage": "1+0+1", "duration": "5 Days"}},
		"prescription_notes": "Rest well",
		"mark_completed":     true,
	})
	if rxCode != http.StatusOK {
		t.Fatalf("save prescription status=%d", rxCode)
	}

	rateCode, _ := doReq(http.MethodPost, "/verticals/bookings/"+docBkID+"/rate", map[string]interface{}{
		"rating": 5, "comment": "Very helpful",
	})
	if rateCode != http.StatusOK {
		t.Fatalf("rate booking failed: %d", rateCode)
	}
	_, docDetail := doReq(http.MethodGet, "/verticals/offers/"+docOfferID.String(), nil)
	if docDetail["data"].(map[string]interface{})["rating_avg"].(float64) != 5 {
		t.Fatalf("expected rating_avg 5, got %v", docDetail["data"].(map[string]interface{})["rating_avg"])
	}
}
