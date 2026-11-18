package restaurant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

// ── Onboarding ──────────────────────────────────────────────────────

func (s *restaurantService) SubmitMerchantOnboarding(ctx context.Context, userID uuid.UUID, req *SubmitMerchantOnboardingRequest) (*models.MerchantOnboardingApplication, error) {
	if existing, err := s.repo.GetMerchantOnboardingByUserID(ctx, userID); err == nil && existing != nil {
		if existing.Status == models.MerchantOnboardingPending ||
			existing.Status == models.MerchantOnboardingDocsUploaded ||
			existing.Status == models.MerchantOnboardingUnderReview {
			return nil, fmt.Errorf("you already have an active merchant application (%s)", existing.Status)
		}
		if existing.Status == models.MerchantOnboardingApproved {
			return nil, fmt.Errorf("your merchant application has already been approved")
		}
	}

	app := &models.MerchantOnboardingApplication{
		UserID:       userID,
		BusinessName: req.BusinessName,
		BusinessType: req.BusinessType,
		Status:       models.MerchantOnboardingPending,
	}
	if req.TradeLicense != "" {
		app.TradeLicense = &req.TradeLicense
	}
	if req.TINNumber != "" {
		app.TINNumber = &req.TINNumber
	}
	if req.NIDNumber != "" {
		app.NIDNumber = &req.NIDNumber
	}
	if req.BankName != "" {
		app.BankName = &req.BankName
	}
	if req.BankAccount != "" {
		app.BankAccount = &req.BankAccount
	}
	if req.BankRouting != "" {
		app.BankRouting = &req.BankRouting
	}
	if req.MFSProvider != "" {
		app.MFSProvider = &req.MFSProvider
	}
	if req.MFSNumber != "" {
		app.MFSNumber = &req.MFSNumber
	}

	if err := s.repo.CreateMerchantOnboarding(ctx, app); err != nil {
		return nil, err
	}
	return app, nil
}

func (s *restaurantService) UploadMerchantDoc(ctx context.Context, userID uuid.UUID, req *UploadMerchantDocRequest) error {
	app, err := s.repo.GetMerchantOnboardingByUserID(ctx, userID)
	if err != nil {
		return fmt.Errorf("no pending application found")
	}

	docs := make(map[string]string)
	if app.Documents != nil {
		_ = json.Unmarshal(app.Documents, &docs)
	}
	docs[req.DocType] = req.FileURL
	docJSON, _ := json.Marshal(docs)

	return s.repo.UpdateMerchantOnboarding(ctx, app.ID, map[string]interface{}{
		"documents": docJSON,
		"status":    models.MerchantOnboardingDocsUploaded,
	})
}

func (s *restaurantService) GetMyOnboardingStatus(ctx context.Context, userID uuid.UUID) (*models.MerchantOnboardingApplication, error) {
	return s.repo.GetMerchantOnboardingByUserID(ctx, userID)
}

func (s *restaurantService) ReviewMerchantOnboarding(ctx context.Context, reviewerID uuid.UUID, req *ReviewMerchantOnboardingRequest) error {
	appID, err := uuid.Parse(req.ApplicationID)
	if err != nil {
		return fmt.Errorf("invalid application ID")
	}

	switch req.Action {
	case "approve":
		return s.repo.ApproveMerchantOnboarding(ctx, appID, reviewerID)
	case "under_review":
		return s.repo.UpdateMerchantOnboarding(ctx, appID, map[string]interface{}{
			"status":      models.MerchantOnboardingUnderReview,
			"reviewer_id": reviewerID,
		})
	default:
		reason := strings.TrimSpace(req.Reason)
		if reason == "" {
			return fmt.Errorf("rejection reason is required")
		}
		return s.repo.UpdateMerchantOnboarding(ctx, appID, map[string]interface{}{
			"status":           models.MerchantOnboardingRejected,
			"reviewer_id":      reviewerID,
			"rejection_reason": reason,
			"reviewed_at":      time.Now().UTC(),
		})
	}
}

// ── Analytics ───────────────────────────────────────────────────────

func (s *restaurantService) GetMerchantAnalytics(ctx context.Context, merchantID uuid.UUID, days int) (*AnalyticsSummary, error) {
	if days <= 0 {
		days = 30
	}
	return s.repo.GetAnalyticsSummary(ctx, merchantID, days)
}

func (s *restaurantService) GetMerchantTopItems(ctx context.Context, merchantID uuid.UUID, days, limit int) ([]TopSellingItem, error) {
	if days <= 0 {
		days = 30
	}
	if limit <= 0 {
		limit = 10
	}
	return s.repo.GetTopSellingItems(ctx, merchantID, days, limit)
}

func (s *restaurantService) GetMerchantRevenueChart(ctx context.Context, merchantID uuid.UUID, days int) ([]RevenueChartPoint, error) {
	if days <= 0 {
		days = 30
	}
	return s.repo.GetRevenueChart(ctx, merchantID, days)
}

func (s *restaurantService) GetMerchantPeakHours(ctx context.Context, merchantID uuid.UUID, days int) ([]PeakHourData, error) {
	if days <= 0 {
		days = 30
	}
	return s.repo.GetPeakHours(ctx, merchantID, days)
}

// ── Payouts ─────────────────────────────────────────────────────────

const (
	minMerchantPayoutAmount      int64   = 5000     // ৳50 in paisa
	maxDailyMerchantPayoutAmount int64   = 10000000 // ৳1,00,000 daily limit in paisa
	maxPendingMerchantPayouts    int64   = 5
	merchantMFSFeePercent        float64 = 1.5
)

func bstMonthAndDayBounds(nowUTC time.Time) (time.Time, time.Time) {
	dhakaLoc := time.FixedZone("Asia/Dhaka", 6*3600)
	nowLocal := nowUTC.In(dhakaLoc)
	monthStart := time.Date(nowLocal.Year(), nowLocal.Month(), 1, 0, 0, 0, 0, dhakaLoc).UTC()
	todayStart := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, dhakaLoc).UTC()
	return monthStart, todayStart
}

func normalizeBDPhone(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.NewReplacer(" ", "", "-", "", "\t", "", "(", "", ")", "").Replace(s)
	if strings.HasPrefix(s, "+88") {
		s = strings.TrimPrefix(s, "+88")
	} else if strings.HasPrefix(s, "8801") {
		s = strings.TrimPrefix(s, "88")
	}
	return s
}

func isAllDigits(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func isValidBDMobile(s string) bool {
	return len(s) == 11 && strings.HasPrefix(s, "01") && s[2] >= '3' && s[2] <= '9' && isAllDigits(s)
}

func isValidRocket(s string) bool {
	return (len(s) == 11 || len(s) == 12) && strings.HasPrefix(s, "01") && s[2] >= '3' && s[2] <= '9' && isAllDigits(s)
}

func strPtrIfNotEmpty(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	v := strings.TrimSpace(s)
	return &v
}

func parseSavedMerchantPayoutAccount(raw models.JSON) *MerchantPayoutAccount {
	if len(raw) == 0 {
		return nil
	}
	var acc MerchantPayoutAccount
	if err := json.Unmarshal([]byte(raw), &acc); err != nil {
		return nil
	}
	// Backfill from legacy onboarding bank_account keys if present
	if acc.BankAccountNumber == "" || (acc.BkashNumber == "" && acc.NagadNumber == "" && acc.RocketNumber == "") {
		var legacy struct {
			Account     string `json:"account"`
			Routing     string `json:"routing"`
			MFSProvider string `json:"mfs_provider"`
			MFSNumber   string `json:"mfs_number"`
		}
		if err := json.Unmarshal([]byte(raw), &legacy); err == nil {
			if acc.BankAccountNumber == "" && strings.TrimSpace(legacy.Account) != "" {
				acc.BankAccountNumber = strings.TrimSpace(legacy.Account)
			}
			if acc.RoutingNumber == "" && strings.TrimSpace(legacy.Routing) != "" {
				acc.RoutingNumber = strings.TrimSpace(legacy.Routing)
			}
			if num := normalizeBDPhone(legacy.MFSNumber); num != "" {
				switch strings.ToLower(strings.TrimSpace(legacy.MFSProvider)) {
				case "bkash":
					if acc.BkashNumber == "" {
						acc.BkashNumber = num
					}
				case "nagad":
					if acc.NagadNumber == "" {
						acc.NagadNumber = num
					}
				case "rocket":
					if acc.RocketNumber == "" {
						acc.RocketNumber = num
					}
				}
			}
		}
	}

	if acc.DefaultMethod == "" &&
		acc.BkashNumber == "" &&
		acc.NagadNumber == "" &&
		acc.RocketNumber == "" &&
		acc.BankName == "" &&
		acc.BankBranch == "" &&
		acc.BankAccountNumber == "" &&
		acc.BankAccountName == "" &&
		acc.RoutingNumber == "" {
		return nil
	}
	return &acc
}

func (s *restaurantService) RequestPayout(ctx context.Context, merchantID uuid.UUID, req *RequestPayoutRequest) (*models.MerchantPayout, error) {
	if req == nil {
		return nil, errors.New("অবৈধ পেআউট অনুরোধ")
	}

	var payout *models.MerchantPayout
	var merchantUserID uuid.UUID

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Lock the merchant row to prevent concurrent double-spend
		var merchant struct {
			ID           uuid.UUID   `gorm:"column:id"`
			UserID       uuid.UUID   `gorm:"column:user_id"`
			BusinessName string      `gorm:"column:business_name"`
			Status       string      `gorm:"column:status"`
			BankAccount  models.JSON `gorm:"column:bank_account"`
		}
		if err := tx.Raw(`
			SELECT id, user_id, business_name, status, bank_account
			FROM merchants
			WHERE id = ?
			FOR UPDATE`, merchantID).Scan(&merchant).Error; err != nil {
			return err
		}
		if merchant.ID == uuid.Nil {
			return errors.New("মার্চেন্ট প্রোফাইল পাওয়া যায়নি")
		}
		merchantUserID = merchant.UserID

		// 2. Reject suspended or closed stores
		if merchant.Status == StoreStatusSuspended || merchant.Status == StoreStatusClosed {
			return errors.New("আপনার স্টোর সাময়িকভাবে স্থগিত বা বন্ধ থাকায় পেআউট অনুরোধ করা যাবে না")
		}

		// 3. Minimum payout check
		if req.Amount < minMerchantPayoutAmount {
			return errors.New("সর্বনিম্ন পেআউট ৳৫০")
		}

		// 4. Method & per-method account validation
		method := strings.ToLower(strings.TrimSpace(req.Method))
		var acctNum string
		var acctName string
		rawBankName := strings.TrimSpace(req.BankName)
		rawAcctName := strings.TrimSpace(req.AccountName)

		switch method {
		case models.PayoutMethodBkash, models.PayoutMethodNagad:
			acctNum = normalizeBDPhone(req.AccountNumber)
			if !isValidBDMobile(acctNum) {
				return errors.New("সঠিক ১১ ডিজিটের বাংলাদেশি মোবাইল নম্বর দিন (যেমন: 017XXXXXXXX)")
			}
			acctName = rawAcctName

		case models.PayoutMethodRocket:
			acctNum = normalizeBDPhone(req.AccountNumber)
			if !isValidRocket(acctNum) {
				return errors.New("সঠিক ১১ বা ১২ ডিজিটের রকেট নম্বর দিন")
			}
			acctName = rawAcctName

		case models.PayoutMethodBank:
			acctNum = strings.TrimSpace(req.AccountNumber)
			if len(acctNum) < 6 {
				return errors.New("সঠিক ব্যাংক অ্যাকাউন্ট নম্বর দিন (কমপক্ষে ৬ অক্ষর)")
			}
			if rawAcctName == "" {
				return errors.New("ব্যাংক পেআউটের জন্য অ্যাকাউন্ট হোল্ডারের নাম আবশ্যক")
			}
			acctName = rawAcctName
			if rawBankName != "" && !strings.Contains(strings.ToLower(acctName), strings.ToLower(rawBankName)) {
				acctName = fmt.Sprintf("%s (%s)", acctName, rawBankName)
			}

		case models.PayoutMethodWallet:
			var userInfo struct {
				Phone    string `gorm:"column:phone"`
				FullName string `gorm:"column:full_name"`
			}
			_ = tx.Raw(`SELECT COALESCE(phone, '') AS phone, COALESCE(full_name, '') AS full_name FROM users WHERE id = ?`, merchant.UserID).Scan(&userInfo).Error
			acctNum = strings.TrimSpace(req.AccountNumber)
			if acctNum == "" {
				acctNum = strings.TrimSpace(userInfo.Phone)
			}
			if acctNum == "" {
				acctNum = "KAZI-WALLET"
			}
			acctName = rawAcctName
			if acctName == "" {
				acctName = strings.TrimSpace(userInfo.FullName)
			}
			if acctName == "" {
				acctName = strings.TrimSpace(merchant.BusinessName)
			}

		default:
			return errors.New("অবৈধ পেআউট মেথড")
		}

		// 5. Recompute lifetime earnings, pending/completed/today payouts inside the locked transaction
		var lifetimeRevenue int64
		if err := tx.Raw(`
			SELECT COALESCE(SUM(total_amount), 0)::bigint
			FROM orders
			WHERE merchant_id = ? AND status = 'delivered'`, merchantID).Scan(&lifetimeRevenue).Error; err != nil {
			return err
		}

		var lifetimeCommission int64
		if err := tx.Raw(`
			SELECT COALESCE(SUM(commission_amt), 0)::bigint
			FROM merchant_commission_ledger
			WHERE merchant_id = ?`, merchantID).Scan(&lifetimeCommission).Error; err != nil {
			return err
		}

		var pendingStats struct {
			Sum   int64 `gorm:"column:sum"`
			Count int64 `gorm:"column:cnt"`
		}
		if err := tx.Raw(`
			SELECT COALESCE(SUM(amount), 0)::bigint AS sum, COUNT(*)::bigint AS cnt
			FROM merchant_payouts
			WHERE merchant_id = ? AND status IN ('pending', 'processing')`, merchantID).Scan(&pendingStats).Error; err != nil {
			return err
		}

		var completedAmount int64
		if err := tx.Raw(`
			SELECT COALESCE(SUM(amount), 0)::bigint
			FROM merchant_payouts
			WHERE merchant_id = ? AND status = 'completed'`, merchantID).Scan(&completedAmount).Error; err != nil {
			return err
		}

		now := time.Now().UTC()
		_, todayStartUTC := bstMonthAndDayBounds(now)
		var todayAmount int64
		if err := tx.Raw(`
			SELECT COALESCE(SUM(amount), 0)::bigint
			FROM merchant_payouts
			WHERE merchant_id = ? AND status IN ('pending', 'processing', 'completed') AND created_at >= ?`,
			merchantID, todayStartUTC).Scan(&todayAmount).Error; err != nil {
			return err
		}

		avail := (lifetimeRevenue - lifetimeCommission) - completedAmount - pendingStats.Sum
		if avail < 0 {
			avail = 0
		}

		// 6. Enforce balance, max pending count, and daily limit
		if req.Amount > avail {
			return errors.New("পর্যাপ্ত ব্যালেন্স নেই")
		}
		if method != models.PayoutMethodWallet && pendingStats.Count >= maxPendingMerchantPayouts {
			return errors.New("একসাথে সর্বোচ্চ ৫টি পেন্ডিং পেআউট অনুরোধ থাকতে পারবে")
		}
		if todayAmount+req.Amount > maxDailyMerchantPayoutAmount {
			return errors.New("দৈনিক সর্বোচ্চ ৳১,০০,০০০ পেআউট সীমা অতিক্রম করেছে")
		}

		// 7. Fee calculation: 0 for bank & wallet, 1.5% rounded for MFS (bKash, Nagad, Rocket)
		fee := int64(0)
		if method == models.PayoutMethodBkash || method == models.PayoutMethodNagad || method == models.PayoutMethodRocket {
			fee = int64(math.Round(float64(req.Amount) * (merchantMFSFeePercent / 100.0)))
		}

		// 8/9. Instant KAZI Wallet credit OR pending MFS/Bank payout
		if method == models.PayoutMethodWallet {
			var w models.Wallet
			if err := tx.Raw(`
				SELECT id, user_id, balance, currency, is_active, daily_limit, created_at, updated_at
				FROM wallets
				WHERE user_id = ?
				FOR UPDATE`, merchant.UserID).Scan(&w).Error; err != nil {
				return err
			}
			if w.ID == uuid.Nil {
				if err := tx.Exec(`
					INSERT INTO wallets (id, user_id, balance, currency, is_active, daily_limit, created_at, updated_at)
					VALUES (?, ?, 0, 'BDT', true, 50000000, ?, ?)
					ON CONFLICT (user_id) DO NOTHING`,
					uuid.New(), merchant.UserID, now, now,
				).Error; err != nil {
					return err
				}
				if err := tx.Raw(`
					SELECT id, user_id, balance, currency, is_active, daily_limit, created_at, updated_at
					FROM wallets
					WHERE user_id = ?
					FOR UPDATE`, merchant.UserID).Scan(&w).Error; err != nil {
					return err
				}
			}

			newBalance := w.Balance + req.Amount
			if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = ? WHERE id = ?`, newBalance, now, w.ID).Error; err != nil {
				return err
			}

			payoutID := uuid.New()
			refID := "KZW-" + strings.ToUpper(payoutID.String()[:8])
			payout = &models.MerchantPayout{
				ID:            payoutID,
				MerchantID:    merchantID,
				Amount:        req.Amount,
				Fee:           0,
				NetAmount:     req.Amount,
				Method:        method,
				AccountNumber: strPtrIfNotEmpty(acctNum),
				AccountName:   strPtrIfNotEmpty(acctName),
				ReferenceID:   &refID,
				Status:        models.PayoutStatusCompleted,
				SettledAt:     &now,
				CreatedAt:     now,
			}
			if err := tx.Create(payout).Error; err != nil {
				return err
			}

			refType := "merchant_payout"
			txDesc := "মার্চেন্ট পেআউট থেকে কাজী ওয়ালেটে ইনস্ট্যান্ট ট্রান্সফার"
			wtx := models.WalletTransaction{
				ID:            uuid.New(),
				WalletID:      w.ID,
				Type:          models.WalletTxPayout,
				Amount:        req.Amount,
				BalanceAfter:  newBalance,
				ReferenceType: &refType,
				ReferenceID:   &payout.ID,
				Description:   &txDesc,
				CreatedAt:     now,
			}
			if err := tx.Create(&wtx).Error; err != nil {
				return err
			}
		} else {
			payout = &models.MerchantPayout{
				ID:            uuid.New(),
				MerchantID:    merchantID,
				Amount:        req.Amount,
				Fee:           fee,
				NetAmount:     req.Amount - fee,
				Method:        method,
				AccountNumber: strPtrIfNotEmpty(acctNum),
				AccountName:   strPtrIfNotEmpty(acctName),
				Status:        models.PayoutStatusPending,
				CreatedAt:     now,
			}
			if err := tx.Create(payout).Error; err != nil {
				return err
			}
		}

		// 10. Save/merge payout account into merchants.bank_account JSONB if requested
		if req.SaveAccount && method != models.PayoutMethodWallet {
			saved := MerchantPayoutAccount{}
			if existing := parseSavedMerchantPayoutAccount(merchant.BankAccount); existing != nil {
				saved = *existing
			}
			saved.DefaultMethod = method
			switch method {
			case models.PayoutMethodBkash:
				saved.BkashNumber = acctNum
			case models.PayoutMethodNagad:
				saved.NagadNumber = acctNum
			case models.PayoutMethodRocket:
				saved.RocketNumber = acctNum
			case models.PayoutMethodBank:
				saved.BankAccountNumber = acctNum
				saved.BankAccountName = rawAcctName
				if rawBankName != "" {
					saved.BankName = rawBankName
				}
			}
			if b, mErr := json.Marshal(saved); mErr == nil {
				_ = tx.Exec(`UPDATE merchants SET bank_account = ?::jsonb, updated_at = ? WHERE id = ?`, string(b), now, merchantID).Error
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	// Best-effort post-commit merchant notification
	if merchantUserID != uuid.Nil && payout != nil && s.db != nil {
		notifType := "payout_requested"
		title := "পেআউট অনুরোধ গৃহীত হয়েছে"
		body := fmt.Sprintf("আপনার ৳%.2f (%s) পেআউট অনুরোধ জমা হয়েছে। অনুমোদনের পর আপনার অ্যাকাউন্টে পাঠানো হবে।",
			float64(payout.Amount)/100.0, strings.ToUpper(payout.Method))
		refStr := ""
		if payout.ReferenceID != nil {
			refStr = *payout.ReferenceID
		}
		if payout.Status == models.PayoutStatusCompleted {
			notifType = "payout_completed"
			title = "ওয়ালেটে টাকা জমা হয়েছে"
			body = fmt.Sprintf("আপনার ৳%.2f মার্চেন্ট আয় কাজী ওয়ালেটে তাৎক্ষণিকভাবে জমা হয়েছে। রেফারেন্স: %s",
				float64(payout.Amount)/100.0, refStr)
		}
		dataBytes, _ := json.Marshal(map[string]interface{}{
			"payout_id":    payout.ID.String(),
			"merchant_id":  merchantID.String(),
			"amount":       payout.Amount,
			"net_amount":   payout.NetAmount,
			"fee":          payout.Fee,
			"method":       payout.Method,
			"status":       payout.Status,
			"reference_id": refStr,
		})
		_ = s.db.WithContext(ctx).Exec(`
			INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, sent_at, created_at)
			VALUES (gen_random_uuid(), ?, ?, ?, ?, ?::jsonb, 'in_app', false, now(), now())`,
			merchantUserID, notifType, title, body, string(dataBytes),
		).Error
	}

	return payout, nil
}

func (s *restaurantService) CancelPayout(ctx context.Context, merchantID, payoutID uuid.UUID) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row struct {
			ID     uuid.UUID `gorm:"column:id"`
			Status string    `gorm:"column:status"`
		}
		if err := tx.Raw(`
			SELECT id, status
			FROM merchant_payouts
			WHERE id = ? AND merchant_id = ?
			FOR UPDATE`, payoutID, merchantID).Scan(&row).Error; err != nil {
			return err
		}
		if row.ID == uuid.Nil {
			return errors.New("পেআউট অনুরোধ পাওয়া যায়নি")
		}
		if row.Status != models.PayoutStatusPending {
			return errors.New("শুধুমাত্র পেন্ডিং পেআউট অনুরোধ বাতিল করা যাবে")
		}
		now := time.Now().UTC()
		return tx.Exec(`
			UPDATE merchant_payouts
			SET status = ?, failure_reason = ?, settled_at = ?
			WHERE id = ? AND merchant_id = ? AND status = ?`,
			models.PayoutStatusCancelled, "মার্চেন্ট নিজে বাতিল করেছেন", now, payoutID, merchantID, models.PayoutStatusPending,
		).Error
	})
}

func (s *restaurantService) GetMerchantPayoutSummary(ctx context.Context, merchantID uuid.UUID) (*PayoutSummary, error) {
	return s.repo.GetPayoutSummary(ctx, merchantID)
}

func (s *restaurantService) GetMerchantPayoutHistory(ctx context.Context, merchantID uuid.UUID, statusFilter string, limit int) ([]models.MerchantPayout, error) {
	return s.repo.GetMerchantPayoutHistory(ctx, merchantID, statusFilter, limit)
}

func (s *restaurantService) GetMerchantCommissionHistory(ctx context.Context, merchantID uuid.UUID, limit int) ([]MerchantCommissionEntry, error) {
	return s.repo.GetCommissionHistory(ctx, merchantID, limit)
}

func (s *restaurantService) GetPayoutAccounts(ctx context.Context, merchantID uuid.UUID) (*MerchantPayoutAccount, error) {
	var m struct {
		BankAccount models.JSON `gorm:"column:bank_account"`
	}
	if err := s.db.WithContext(ctx).Raw(`SELECT bank_account FROM merchants WHERE id = ?`, merchantID).Scan(&m).Error; err != nil {
		return nil, err
	}
	acc := parseSavedMerchantPayoutAccount(m.BankAccount)
	if acc == nil {
		return &MerchantPayoutAccount{}, nil
	}
	return acc, nil
}

func (s *restaurantService) UpdatePayoutAccounts(ctx context.Context, merchantID uuid.UUID, req *MerchantPayoutAccount) (*MerchantPayoutAccount, error) {
	if req == nil {
		return nil, errors.New("অবৈধ পেআউট অ্যাকাউন্ট তথ্য")
	}

	cleaned := MerchantPayoutAccount{
		DefaultMethod:     strings.ToLower(strings.TrimSpace(req.DefaultMethod)),
		BankName:          strings.TrimSpace(req.BankName),
		BankBranch:        strings.TrimSpace(req.BankBranch),
		BankAccountNumber: strings.TrimSpace(req.BankAccountNumber),
		BankAccountName:   strings.TrimSpace(req.BankAccountName),
		RoutingNumber:     strings.TrimSpace(req.RoutingNumber),
	}

	if cleaned.DefaultMethod != "" {
		switch cleaned.DefaultMethod {
		case models.PayoutMethodBkash, models.PayoutMethodNagad, models.PayoutMethodRocket, models.PayoutMethodBank, models.PayoutMethodWallet:
		default:
			return nil, errors.New("অবৈধ ডিফল্ট পেআউট মেথড")
		}
	}

	if strings.TrimSpace(req.BkashNumber) != "" {
		n := normalizeBDPhone(req.BkashNumber)
		if !isValidBDMobile(n) {
			return nil, errors.New("সঠিক ১১ ডিজিটের বিকাশ নম্বর দিন (যেমন: 017XXXXXXXX)")
		}
		cleaned.BkashNumber = n
	}

	if strings.TrimSpace(req.NagadNumber) != "" {
		n := normalizeBDPhone(req.NagadNumber)
		if !isValidBDMobile(n) {
			return nil, errors.New("সঠিক ১১ ডিজিটের নগদ নম্বর দিন (যেমন: 017XXXXXXXX)")
		}
		cleaned.NagadNumber = n
	}

	if strings.TrimSpace(req.RocketNumber) != "" {
		n := normalizeBDPhone(req.RocketNumber)
		if !isValidRocket(n) {
			return nil, errors.New("সঠিক ১১ বা ১২ ডিজিটের রকেট নম্বর দিন")
		}
		cleaned.RocketNumber = n
	}

	if cleaned.BankAccountNumber != "" && len(cleaned.BankAccountNumber) < 6 {
		return nil, errors.New("সঠিক ব্যাংক অ্যাকাউন্ট নম্বর দিন (কমপক্ষে ৬ অক্ষর)")
	}

	b, err := json.Marshal(cleaned)
	if err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Exec(`
		UPDATE merchants
		SET bank_account = ?::jsonb, updated_at = now()
		WHERE id = ?`, string(b), merchantID).Error; err != nil {
		return nil, err
	}
	return &cleaned, nil
}

// ── Inventory ───────────────────────────────────────────────────────

func (s *restaurantService) UpdateStock(ctx context.Context, merchantID uuid.UUID, req *UpdateStockRequest) (*UpdateStockResponse, error) {
	res, err := s.repo.UpdateProductStockAtomic(ctx, merchantID, req)
	if err != nil {
		return nil, err
	}
	s.invalidateMenuCache(ctx, merchantID)
	return res, nil
}

func (s *restaurantService) GetStockAlerts(ctx context.Context, merchantID uuid.UUID) ([]StockAlert, error) {
	return s.repo.GetStockAlerts(ctx, merchantID)
}

func (s *restaurantService) GetStockLogs(ctx context.Context, merchantID, productID uuid.UUID, limit int) ([]models.MerchantStockLog, error) {
	return s.repo.GetStockLogs(ctx, merchantID, productID, limit)
}

func (s *restaurantService) GetInventoryItems(ctx context.Context, merchantID uuid.UUID) (*InventoryOverviewResponse, error) {
	return s.repo.GetInventoryOverview(ctx, merchantID)
}

func (s *restaurantService) UpdateLowStockThreshold(ctx context.Context, merchantID uuid.UUID, threshold int) error {
	if threshold < 1 || threshold > 1000 {
		return fmt.Errorf("%w: low_stock_threshold must be between 1 and 1000", ErrInvalidStockRequest)
	}
	return s.repo.UpdateLowStockThreshold(ctx, merchantID, threshold)
}

// ── KDS ─────────────────────────────────────────────────────────────

func (s *restaurantService) GetKDSOrders(ctx context.Context, merchantID uuid.UUID) ([]KDSOrder, error) {
	return s.repo.GetKDSOrders(ctx, merchantID)
}

func (s *restaurantService) UpdateOrderPrepTime(ctx context.Context, merchantID, orderID uuid.UUID, prepMin int) error {
	res := s.db.WithContext(ctx).Exec(
		`UPDATE orders SET estimated_prep_time = ?, updated_at = now() WHERE id = ? AND merchant_id = ?`,
		prepMin, orderID, merchantID,
	)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("order not found for this restaurant")
	}
	return nil
}

// ── Staff ───────────────────────────────────────────────────────────

func (s *restaurantService) AddStaff(ctx context.Context, merchantID uuid.UUID, req *AddStaffRequest) (*models.MerchantStaff, error) {
	identifier := strings.TrimSpace(req.UserID)
	var uid uuid.UUID

	if parsed, err := uuid.Parse(identifier); err == nil {
		var u models.User
		if err := s.db.WithContext(ctx).Select("id").First(&u, "id = ?", parsed).Error; err != nil {
			return nil, fmt.Errorf("user not found with ID %s", identifier)
		}
		uid = u.ID
	} else {
		var u models.User
		// Allow lookup by email or phone number (with or without +88 prefix)
		cleanPhone := strings.TrimPrefix(identifier, "+88")
		if err := s.db.WithContext(ctx).Select("id").
			Where("LOWER(email) = LOWER(?) OR phone = ? OR phone = ? OR phone = ?", identifier, identifier, cleanPhone, "+88"+cleanPhone).
			First(&u).Error; err != nil {
			return nil, fmt.Errorf("user not found for %q (provide registered phone, email, or UUID)", identifier)
		}
		uid = u.ID
	}

	permsJSON, _ := json.Marshal(req.Permissions)
	staff := &models.MerchantStaff{
		MerchantID:  merchantID,
		UserID:      uid,
		Role:        req.Role,
		Permissions: permsJSON,
		IsActive:    true,
	}
	if err := s.repo.AddStaff(ctx, staff); err != nil {
		return nil, err
	}
	return staff, nil
}

func (s *restaurantService) GetStaff(ctx context.Context, merchantID uuid.UUID) ([]models.MerchantStaff, error) {
	return s.repo.GetStaffByMerchant(ctx, merchantID)
}

func (s *restaurantService) UpdateStaffMember(ctx context.Context, staffID uuid.UUID, req *UpdateStaffRequest) error {
	updates := make(map[string]interface{})
	if req.Role != "" {
		updates["role"] = req.Role
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if req.Permissions != nil {
		permsJSON, _ := json.Marshal(req.Permissions)
		updates["permissions"] = permsJSON
	}
	if len(updates) == 0 {
		return nil
	}
	return s.repo.UpdateStaff(ctx, staffID, updates)
}

func (s *restaurantService) RemoveStaff(ctx context.Context, staffID uuid.UUID) error {
	return s.repo.RemoveStaff(ctx, staffID)
}

// ── Promotions ──────────────────────────────────────────────────────

func (s *restaurantService) CreatePromotion(ctx context.Context, merchantID uuid.UUID, req *CreatePromotionRequest) (*models.MerchantPromotion, error) {
	promo := &models.MerchantPromotion{
		MerchantID:    merchantID,
		Title:         req.Title,
		PromoType:     req.PromoType,
		DiscountValue: req.DiscountValue,
		MinOrder:      req.MinOrder,
		MaxDiscount:   req.MaxDiscount,
		UsageLimit:    req.UsageLimit,
		AppliesTo:     req.AppliesTo,
		StartsAt:      req.StartsAt,
		EndsAt:        req.EndsAt,
		IsActive:      true,
	}
	if promo.AppliesTo == "" {
		promo.AppliesTo = "all"
	}
	if err := s.repo.CreatePromotion(ctx, promo); err != nil {
		return nil, err
	}
	return promo, nil
}

func (s *restaurantService) GetPromotions(ctx context.Context, merchantID uuid.UUID) ([]models.MerchantPromotion, error) {
	return s.repo.GetPromotionsByMerchant(ctx, merchantID)
}

func (s *restaurantService) TogglePromotion(ctx context.Context, promoID uuid.UUID, active bool) error {
	return s.repo.UpdatePromotion(ctx, promoID, map[string]interface{}{"is_active": active})
}

func (s *restaurantService) DeletePromotion(ctx context.Context, promoID uuid.UUID) error {
	return s.repo.DeletePromotion(ctx, promoID)
}

// ── Reviews ─────────────────────────────────────────────────────────

func (s *restaurantService) GetMerchantReviews(ctx context.Context, merchantID uuid.UUID, limit, offset int) ([]ReviewWithResponse, error) {
	return s.repo.GetMerchantReviews(ctx, merchantID, limit, offset)
}

func (s *restaurantService) RespondToReview(ctx context.Context, merchantID, reviewID uuid.UUID, text string) error {
	resp := &models.MerchantReviewResponse{
		ReviewID:     reviewID,
		MerchantID:   merchantID,
		ResponseText: text,
	}
	err := s.repo.CreateReviewResponse(ctx, resp)
	if err != nil {
		return s.repo.UpdateReviewResponse(ctx, reviewID, text)
	}
	return nil
}

// ── Categories ──────────────────────────────────────────────────────

func (s *restaurantService) CreateMerchantCategory(ctx context.Context, merchantID uuid.UUID, req *CreateCategoryRequest) (*models.ProductCategory, error) {
	cat := &models.ProductCategory{
		MerchantID: merchantID,
		Name:       req.Name,
		SortOrder:  req.SortOrder,
	}
	if req.NameBn != "" {
		cat.NameBn = &req.NameBn
	}
	if err := s.repo.CreateCategory(ctx, cat); err != nil {
		return nil, err
	}
	s.invalidateMenuCache(ctx, merchantID)
	return cat, nil
}

func (s *restaurantService) UpdateMerchantCategory(ctx context.Context, merchantID, catID uuid.UUID, req *UpdateCategoryRequest) error {
	updates := make(map[string]interface{})
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.NameBn != "" {
		updates["name_bn"] = req.NameBn
	}
	if req.SortOrder != nil {
		updates["sort_order"] = *req.SortOrder
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if len(updates) == 0 {
		return nil
	}
	if err := s.repo.UpdateCategory(ctx, merchantID, catID, updates); err != nil {
		return err
	}
	s.invalidateMenuCache(ctx, merchantID)
	return nil
}

func (s *restaurantService) DeleteMerchantCategory(ctx context.Context, merchantID, catID uuid.UUID) error {
	if err := s.repo.DeleteCategory(ctx, merchantID, catID); err != nil {
		return err
	}
	s.invalidateMenuCache(ctx, merchantID)
	return nil
}

// ── Store Hours ─────────────────────────────────────────────────────

func (s *restaurantService) UpdateStoreHours(ctx context.Context, merchantID uuid.UUID, req *UpdateStoreHoursRequest) error {
	hoursJSON, _ := json.Marshal(req.Hours)
	updates := map[string]interface{}{
		"operating_hours": hoursJSON,
		"updated_at":      time.Now().UTC(),
	}
	if req.Holidays != nil {
		holidaysJSON, _ := json.Marshal(req.Holidays)
		updates["holidays"] = holidaysJSON
	}
	return s.db.WithContext(ctx).Model(&models.Merchant{}).Where("id = ?", merchantID).Updates(updates).Error
}

// ── Auto-accept ─────────────────────────────────────────────────────

func (s *restaurantService) UpdateMerchantSettings(ctx context.Context, merchantID uuid.UUID, settings map[string]interface{}) error {
	settings["updated_at"] = time.Now().UTC()
	return s.db.WithContext(ctx).Model(&models.Merchant{}).Where("id = ?", merchantID).Updates(settings).Error
}
