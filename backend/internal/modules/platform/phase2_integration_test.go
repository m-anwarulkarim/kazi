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
	"gorm.io/gorm"
)

func mustCallJSON(t *testing.T, h http.Handler, method, target string, payload interface{}, wantStatus int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if payload != nil {
		if err := json.NewEncoder(&buf).Encode(payload); err != nil {
			t.Fatalf("encode %s %s: %v", method, target, err)
		}
	}
	req := httptest.NewRequest(method, target, &buf)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != wantStatus {
		t.Fatalf("%s %s status = %d, want %d; body: %s", method, target, rec.Code, wantStatus, rec.Body.String())
	}
	return rec.Body.Bytes()
}

func readWalletBalanceBDT(t *testing.T, db *gorm.DB, userID uuid.UUID) float64 {
	t.Helper()
	var bal int64
	if err := db.Raw(`SELECT balance FROM wallets WHERE user_id = ?`, userID).Scan(&bal).Error; err != nil {
		t.Fatalf("query wallet balance: %v", err)
	}
	return float64(bal) / 100.0
}

func TestIntegration_Phase2FintechIdentityKYC_EndToEnd(t *testing.T) {
	db := openVerticalTestDB(t)
	h := NewHandler(db, nil, nil)

	userA := uuid.New()
	userB := uuid.New()
	walA := uuid.New()
	walB := uuid.New()
	driverID := uuid.New()

	phoneA := fmt.Sprintf("+88017%08d", userA.ID()%100000000)
	phoneB := fmt.Sprintf("+88018%08d", userB.ID()%100000000)
	emailA := fmt.Sprintf("p2_a_%s@kazi.local", userA.String()[:8])
	emailB := fmt.Sprintf("p2_b_%s@kazi.local", userB.String()[:8])

	if err := db.Exec(`
		INSERT INTO users (id, phone, email, password_hash, full_name, role, status)
		VALUES
		  (?, ?, ?, 'test_hash', 'Phase2 Primary User', 'super_admin', 'active'),
		  (?, ?, ?, 'test_hash', 'Phase2 Secondary User', 'customer', 'active')`,
		userA, phoneA, emailA,
		userB, phoneB, emailB,
	).Error; err != nil {
		t.Fatalf("create test users: %v", err)
	}

	// Give User A ৳5003.50 (500350 paisa so round-up nearest 10 sweeps ৳3.50) and User B ৳2000.00 (200000 paisa)
	if err := db.Exec(`
		INSERT INTO wallets (id, user_id, balance, currency, is_active)
		VALUES
		  (?, ?, 500350, 'BDT', true),
		  (?, ?, 200000, 'BDT', true)`,
		walA, userA,
		walB, userB,
	).Error; err != nil {
		t.Fatalf("create test wallets: %v", err)
	}

	if err := db.Exec(`
		INSERT INTO drivers (id, user_id, vehicle_type, status, is_verified, total_earnings)
		VALUES (?, ?, 'motorcycle', 'online', true, 1000000)`,
		driverID, userA,
	).Error; err != nil {
		t.Fatalf("create test driver: %v", err)
	}

	t.Cleanup(func() {
		_ = db.Exec(`DELETE FROM kyc_verifications WHERE user_id IN (?, ?)`, userA, userB)
		_ = db.Exec(`DELETE FROM family_members WHERE user_id IN (?, ?)`, userA, userB)
		_ = db.Exec(`DELETE FROM family_accounts WHERE owner_id IN (?, ?)`, userA, userB)
		_ = db.Exec(`DELETE FROM rider_ewa_advances WHERE driver_id = ?`, driverID)
		_ = db.Exec(`DELETE FROM drivers WHERE id = ?`, driverID)
		_ = db.Exec(`DELETE FROM bnpl_installments WHERE user_id IN (?, ?)`, userA, userB)
		_ = db.Exec(`DELETE FROM bnpl_accounts WHERE user_id IN (?, ?)`, userA, userB)
		_ = db.Exec(`DELETE FROM group_expense_members WHERE user_id IN (?, ?)`, userA, userB)
		_ = db.Exec(`DELETE FROM group_expenses WHERE creator_id IN (?, ?)`, userA, userB)
		_ = db.Exec(`DELETE FROM wallet_auto_topup_rules WHERE wallet_id IN (?, ?)`, walA, walB)
		_ = db.Exec(`UPDATE wallets SET round_up_pocket_id = NULL WHERE id IN (?, ?)`, walA, walB)
		_ = db.Exec(`DELETE FROM wallet_savings_pockets WHERE wallet_id IN (?, ?)`, walA, walB)
		_ = db.Exec(`DELETE FROM wallet_transactions WHERE wallet_id IN (?, ?)`, walA, walB)
		_ = db.Exec(`DELETE FROM wallets WHERE id IN (?, ?)`, walA, walB)
		_ = db.Exec(`DELETE FROM audit_logs WHERE user_id IN (?, ?)`, userA, userB)
		_ = db.Exec(`DELETE FROM users WHERE id IN (?, ?)`, userA, userB)
	})

	buildRouter := func(uid uuid.UUID, role string) chi.Router {
		r := chi.NewRouter()
		authMw := injectTestAuth(uid, role)
		r.Route("/wallet", func(sub chi.Router) {
			h.RegisterWalletRoutes(sub, authMw)
		})
		r.Group(func(sub chi.Router) {
			sub.Use(authMw)
			h.RegisterPhase2DriverRoutes(sub)
		})
		h.RegisterPhase2IdentityRoutes(r, authMw)
		r.Route("/admin", func(sub chi.Router) {
			h.RegisterAdminRoutes(sub, authMw)
		})
		return r
	}

	routerA := buildRouter(userA, "super_admin")
	routerB := buildRouter(userB, "customer")

	// ── 1. Wallet Auto Top-Up Rule ──────────────────────────────────────
	mustCallJSON(t, routerA, http.MethodPut, "/wallet/auto-topup", map[string]interface{}{
		"is_enabled":       true,
		"min_balance_bdt":  150,
		"topup_amount_bdt": 1000,
		"source_method":    "nagad",
		"max_per_day":      2,
	}, http.StatusOK)

	autoRaw := mustCallJSON(t, routerA, http.MethodGet, "/wallet/auto-topup", nil, http.StatusOK)
	var autoWrap struct {
		Data struct {
			IsEnabled      bool    `json:"is_enabled"`
			MinBalanceBDT  float64 `json:"min_balance_bdt"`
			TopupAmountBDT float64 `json:"topup_amount_bdt"`
			SourceMethod   string  `json:"source_method"`
		} `json:"data"`
	}
	_ = json.Unmarshal(autoRaw, &autoWrap)
	if !autoWrap.Data.IsEnabled || autoWrap.Data.MinBalanceBDT != 150 || autoWrap.Data.SourceMethod != "nagad" {
		t.Fatalf("unexpected auto top-up config: %+v", autoWrap.Data)
	}

	// ── 2. Savings Pockets + Lock + Round-Up Sweep + Refund Close ───────
	pktRaw := mustCallJSON(t, routerA, http.MethodPost, "/wallet/savings", map[string]interface{}{
		"name":     "Emergency Reserve",
		"emoji":    "🏥",
		"goal_bdt": 5000,
	}, http.StatusCreated)
	var pktWrap struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(pktRaw, &pktWrap)
	pocketID := pktWrap.Data.ID
	if pocketID == "" {
		t.Fatal("expected pocket id")
	}

	// Deposit ৳1000 into pocket
	mustCallJSON(t, routerA, http.MethodPost, "/wallet/savings/"+pocketID+"/transfer", map[string]interface{}{
		"direction":  "deposit",
		"amount_bdt": 1000,
	}, http.StatusOK)

	// Enable round-up nearest 10 and sweep the ৳3.50 spare change
	mustCallJSON(t, routerA, http.MethodPut, "/wallet/roundup", map[string]interface{}{
		"round_up_enabled":     true,
		"round_up_pocket_id":   pocketID,
		"round_up_nearest_bdt": 10,
	}, http.StatusOK)

	sweepRaw := mustCallJSON(t, routerA, http.MethodPost, "/wallet/roundup/sweep", map[string]interface{}{}, http.StatusOK)
	var sweepWrap struct {
		Data struct {
			SweptBDT float64 `json:"swept_bdt"`
		} `json:"data"`
	}
	_ = json.Unmarshal(sweepRaw, &sweepWrap)
	if sweepWrap.Data.SweptBDT != 3.50 {
		t.Fatalf("expected round-up sweep of ৳3.50, got %.2f", sweepWrap.Data.SweptBDT)
	}

	// Lock pocket and verify withdrawal fails while locked
	mustCallJSON(t, routerA, http.MethodPatch, "/wallet/savings/"+pocketID+"/lock", map[string]interface{}{}, http.StatusOK)
	mustCallJSON(t, routerA, http.MethodPost, "/wallet/savings/"+pocketID+"/transfer", map[string]interface{}{
		"direction":  "withdraw",
		"amount_bdt": 100,
	}, http.StatusBadRequest)

	// Unlock pocket, withdraw ৳200, then close pocket (refunds remaining ৳803.50 back to main wallet -> full ৳5003.50)
	mustCallJSON(t, routerA, http.MethodPatch, "/wallet/savings/"+pocketID+"/lock", map[string]interface{}{}, http.StatusOK)
	mustCallJSON(t, routerA, http.MethodPost, "/wallet/savings/"+pocketID+"/transfer", map[string]interface{}{
		"direction":  "withdraw",
		"amount_bdt": 200,
	}, http.StatusOK)
	mustCallJSON(t, routerA, http.MethodDelete, "/wallet/savings/"+pocketID, nil, http.StatusOK)

	if bal := readWalletBalanceBDT(t, db, userA); bal != 5003.50 {
		t.Fatalf("expected User A wallet restored to ৳5003.50 after savings refund, got %.2f", bal)
	}

	// ── 3. Group Bill Split (Equal Split + Settle) ──────────────────────
	splitRaw := mustCallJSON(t, routerA, http.MethodPost, "/wallet/bill-splits", map[string]interface{}{
		"title":         "Team Lunch",
		"total_bdt":     1000,
		"split_type":    "equal",
		"member_phones": []string{phoneB},
	}, http.StatusCreated)
	var splitWrap struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(splitRaw, &splitWrap)
	splitID := splitWrap.Data.ID

	// User B pays their ৳500 share -> User B ৳1500, User A ৳5500, split settled
	mustCallJSON(t, routerB, http.MethodPost, "/wallet/bill-splits/"+splitID+"/pay", map[string]interface{}{}, http.StatusOK)

	splitsListRaw := mustCallJSON(t, routerA, http.MethodGet, "/wallet/bill-splits", nil, http.StatusOK)
	var splitsListWrap struct {
		Data []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"data"`
	}
	_ = json.Unmarshal(splitsListRaw, &splitsListWrap)
	foundSettled := false
	for _, s := range splitsListWrap.Data {
		if s.ID == splitID && s.Status == "settled" {
			foundSettled = true
		}
	}
	if !foundSettled {
		t.Fatalf("expected bill split %s status=settled, body=%s", splitID, string(splitsListRaw))
	}
	if balB := readWalletBalanceBDT(t, db, userB); balB != 1500.00 {
		t.Fatalf("expected User B balance ৳1500 after bill split pay, got %.2f", balB)
	}

	// ── 4. KAZI PayLater BNPL Draw & EMI Repay ──────────────────────────
	mustCallJSON(t, routerA, http.MethodPost, "/wallet/bnpl/draw", map[string]interface{}{
		"amount_bdt":        1200,
		"installment_count": 3,
		"reference_label":   "Winter Jacket",
	}, http.StatusCreated)

	bnplRaw := mustCallJSON(t, routerA, http.MethodGet, "/wallet/bnpl", nil, http.StatusOK)
	var bnplWrap struct {
		Data struct {
			UsedBDT      float64 `json:"used_bdt"`
			AvailableBDT float64 `json:"available_bdt"`
			Installments []struct {
				ID               string  `json:"id"`
				PaidInstallments int     `json:"paid_installments"`
				RemainingBDT     float64 `json:"remaining_bdt"`
			} `json:"installments"`
		} `json:"data"`
	}
	_ = json.Unmarshal(bnplRaw, &bnplWrap)
	if bnplWrap.Data.UsedBDT != 1200 || len(bnplWrap.Data.Installments) == 0 {
		t.Fatalf("unexpected BNPL summary after draw: %+v", bnplWrap.Data)
	}
	planID := bnplWrap.Data.Installments[0].ID

	// Repay 1st EMI (৳400)
	mustCallJSON(t, routerA, http.MethodPost, "/wallet/bnpl/installments/"+planID+"/repay", map[string]interface{}{}, http.StatusOK)
	bnplAfter := mustCallJSON(t, routerA, http.MethodGet, "/wallet/bnpl", nil, http.StatusOK)
	_ = json.Unmarshal(bnplAfter, &bnplWrap)
	if bnplWrap.Data.UsedBDT != 800 || bnplWrap.Data.Installments[0].PaidInstallments != 1 {
		t.Fatalf("unexpected BNPL summary after repay: %+v", bnplWrap.Data)
	}

	// ── 5. Rider Earned Wage Access (EWA) ───────────────────────────────
	ewaRaw := mustCallJSON(t, routerA, http.MethodGet, "/drivers/ewa", nil, http.StatusOK)
	var ewaWrap struct {
		Data struct {
			HasRiderProfile bool    `json:"has_rider_profile"`
			EarnedBDT       float64 `json:"earned_bdt"`
			EligibleBDT     float64 `json:"eligible_bdt"`
		} `json:"data"`
	}
	_ = json.Unmarshal(ewaRaw, &ewaWrap)
	if !ewaWrap.Data.HasRiderProfile || ewaWrap.Data.EligibleBDT != 7000 {
		t.Fatalf("expected rider EWA eligible_bdt=7000, got %+v", ewaWrap.Data)
	}

	balBeforeEWA := readWalletBalanceBDT(t, db, userA)
	advRaw := mustCallJSON(t, routerA, http.MethodPost, "/drivers/ewa/advance", map[string]interface{}{
		"amount_bdt": 1000,
	}, http.StatusCreated)
	var advWrap struct {
		Data struct {
			NetBDT float64 `json:"net_bdt"`
		} `json:"data"`
	}
	_ = json.Unmarshal(advRaw, &advWrap)
	if advWrap.Data.NetBDT != 985.00 {
		t.Fatalf("expected EWA net_bdt=985 (1.5%% fee on 1000), got %.2f", advWrap.Data.NetBDT)
	}
	if balAfterEWA := readWalletBalanceBDT(t, db, userA); balAfterEWA != balBeforeEWA+985.00 {
		t.Fatalf("expected wallet credited by 985 to %.2f, got %.2f", balBeforeEWA+985.00, balAfterEWA)
	}

	// ── 6. Family Accounts & Parental Controls ──────────────────────────
	mustCallJSON(t, routerA, http.MethodPost, "/family", map[string]interface{}{
		"name":               "Karim Household",
		"monthly_budget_bdt": 25000,
	}, http.StatusCreated)
	mustCallJSON(t, routerA, http.MethodPost, "/family/members", map[string]interface{}{
		"identifier":         phoneB,
		"role":               "teen",
		"spending_limit_bdt": 2500,
	}, http.StatusCreated)

	famRaw := mustCallJSON(t, routerA, http.MethodGet, "/family", nil, http.StatusOK)
	var famWrap struct {
		Data struct {
			Name    string `json:"name"`
			Members []struct {
				ID         string `json:"id"`
				Role       string `json:"role"`
				IsApproved bool   `json:"is_approved"`
			} `json:"members"`
		} `json:"data"`
	}
	_ = json.Unmarshal(famRaw, &famWrap)
	if famWrap.Data.Name != "Karim Household" || len(famWrap.Data.Members) != 1 || famWrap.Data.Members[0].IsApproved {
		t.Fatalf("expected teen member awaiting approval, got %+v", famWrap.Data)
	}
	memID := famWrap.Data.Members[0].ID

	mustCallJSON(t, routerA, http.MethodPut, "/family/members/"+memID, map[string]interface{}{
		"role":               "teen",
		"spending_limit_bdt": 3500,
		"is_approved":        true,
	}, http.StatusOK)
	mustCallJSON(t, routerA, http.MethodDelete, "/family/members/"+memID, nil, http.StatusOK)

	// ── 7. KYC Verification Vault & Admin Queue Review ──────────────────
	kycSubRaw := mustCallJSON(t, routerB, http.MethodPost, "/kyc/submit", map[string]interface{}{
		"document_type":   "nid",
		"document_number": "1999123456789",
		"document_url":    "/uploads/kyb/nid-sample.jpg",
		"selfie_url":      "/uploads/kyb/selfie-sample.jpg",
	}, http.StatusCreated)
	var kycSubWrap struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(kycSubRaw, &kycSubWrap)
	kycID := kycSubWrap.Data.ID

	myKycRaw := mustCallJSON(t, routerB, http.MethodGet, "/kyc/status", nil, http.StatusOK)
	if !bytes.Contains(myKycRaw, []byte("1999123456789")) {
		t.Fatalf("expected submitted KYC in GET /kyc/status: %s", string(myKycRaw))
	}

	adminKycRaw := mustCallJSON(t, routerA, http.MethodGet, "/admin/kyc?status=pending&q=1999123456789", nil, http.StatusOK)
	if !bytes.Contains(adminKycRaw, []byte(kycID)) {
		t.Fatalf("expected pending KYC %s in admin queue: %s", kycID, string(adminKycRaw))
	}

	mustCallJSON(t, routerA, http.MethodPut, "/admin/kyc/"+kycID+"/review", map[string]interface{}{
		"status": "verified",
	}, http.StatusOK)

	myKycAfter := mustCallJSON(t, routerB, http.MethodGet, "/kyc/status", nil, http.StatusOK)
	if !bytes.Contains(myKycAfter, []byte(`"status":"verified"`)) {
		t.Fatalf("expected KYC status=verified after admin approval, got: %s", string(myKycAfter))
	}
}
