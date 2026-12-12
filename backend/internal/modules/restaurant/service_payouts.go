// service_payouts.go handles merchant analytics, payout account validation, payout requests, statements, and commission history.
package restaurant

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"gorm.io/gorm"
)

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
	minMerchantPayoutAmount      int64   = 5000     // 50 BDT equivalent in minor units
	maxDailyMerchantPayoutAmount int64   = 10000000 // BDT 100,000 daily limit in paisa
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

var bnDigits = map[rune]rune{
	'\u09e6': '0', '\u09e7': '1', '\u09e8': '2', '\u09e9': '3', '\u09ea': '4',
	'\u09eb': '5', '\u09ec': '6', '\u09ed': '7', '\u09ee': '8', '\u09ef': '9',
}

func normalizeBDPhone(raw string) string {
	var sb strings.Builder
	for _, r := range raw {
		if d, ok := bnDigits[r]; ok {
			sb.WriteRune(d)
		} else {
			sb.WriteRune(r)
		}
	}
	s := strings.TrimSpace(sb.String())
	s = strings.NewReplacer(" ", "", "-", "", "\t", "", "(", "", ")", "", ".", "").Replace(s)
	s = strings.TrimPrefix(s, "+")
	if strings.HasPrefix(s, "8801") {
		s = s[2:]
	} else if strings.HasPrefix(s, "00880") {
		s = s[4:]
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

// normalizeInternationalPhone accepts any non-Bangladeshi E.164-shaped number
// (+<country code><7-14 digits>) so onboarding/contact phone fields aren't
// Bangladesh-only. Bangladeshi-specific payment accounts (bKash/Nagad/Rocket)
// deliberately keep using isValidBDMobile unchanged — those are BD-only wallets.
func normalizeInternationalPhone(raw string) (string, bool) {
	var sb strings.Builder
	for _, r := range raw {
		if d, ok := bnDigits[r]; ok {
			sb.WriteRune(d)
		} else {
			sb.WriteRune(r)
		}
	}
	s := strings.NewReplacer(" ", "", "-", "", "\t", "", "(", "", ")", "", ".", "").Replace(strings.TrimSpace(sb.String()))
	if !strings.HasPrefix(s, "+") {
		return "", false
	}
	digits := s[1:]
	if len(digits) < 8 || len(digits) > 15 || digits[0] < '1' || digits[0] > '9' || !isAllDigits(digits) {
		return "", false
	}
	return "+" + digits, true
}

func resolveMerchantCountryCode(reqCountry, normPhone string) string {
	c := strings.ToUpper(strings.TrimSpace(reqCountry))
	switch c {
	case "UK", "GBR":
		return "GB"
	case "USA":
		return "US"
	case "BGD":
		return "BD"
	case "BD", "GB", "US":
		return c
	}
	switch {
	case strings.HasPrefix(normPhone, "+44"):
		return "GB"
	case strings.HasPrefix(normPhone, "+1"):
		return "US"
	default:
		return "BD"
	}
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
		return nil, restoFixUserErr("Invalid payout request")
	}

	var payout *models.MerchantPayout
	var merchantUserID uuid.UUID
	replay := false
	var idemPtr *string
	if k := strings.TrimSpace(req.IdempotencyKey); k != "" {
		if len(k) > 100 {
			k = k[:100]
		}
		idemPtr = &k
	}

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
			return restoFixUserErr("Merchant profile not found")
		}
		merchantUserID = merchant.UserID

		if idemPtr != nil {
			var prior models.MerchantPayout
			if err := tx.Where("merchant_id = ? AND idempotency_key = ?", merchantID, *idemPtr).Limit(1).Find(&prior).Error; err != nil {
				return err
			}
			if prior.ID != uuid.Nil {
				prior.Replayed = true
				payout = &prior
				replay = true
				return nil
			}
		}

		// 2. Reject suspended or closed stores
		if merchant.Status == StoreStatusSuspended || merchant.Status == StoreStatusClosed {
			return restoFixUserErr("Payouts cannot be requested while your store is suspended or closed")
		}

		// 3. Minimum payout check
		if req.Amount < minMerchantPayoutAmount {
			return restoFixUserErr("Minimum payout is BDT 50")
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
				return restoFixUserErr("Enter a valid 11-digit Bangladeshi mobile number (e.g. 017XXXXXXXX)")
			}
			acctName = rawAcctName

		case models.PayoutMethodRocket:
			acctNum = normalizeBDPhone(req.AccountNumber)
			if !isValidRocket(acctNum) {
				return restoFixUserErr("Enter a valid 11 or 12 digit Rocket number")
			}
			acctName = rawAcctName

		case models.PayoutMethodBank:
			acctNum = strings.TrimSpace(req.AccountNumber)
			if len(acctNum) < 6 {
				return restoFixUserErr("Enter a valid bank account number (at least 6 characters)")
			}
			if rawAcctName == "" {
				return restoFixUserErr("Account holder name is required for bank payouts")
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
			return restoFixUserErr("Invalid payout method")
		}

		cfg := finance.LoadConfig(ctx, s.db)
		if pe := finance.CheckPayoutAccount(ctx, s.db, finance.KindMerchant, merchantID, method, acctNum, cfg, time.Now().UTC()); pe != nil {
			return pe
		}

		// 5. Pending/today payouts inside the locked transaction; balances come from the settlement ledger
		var pendingStats struct {
			Sum   int64 `gorm:"column:sum"`
			Count int64 `gorm:"column:cnt"`
		}
		if err := tx.Raw(`
			SELECT COALESCE(SUM(amount), 0)::bigint AS sum, COUNT(*)::bigint AS cnt
			FROM merchant_payouts
			WHERE merchant_id = ? AND status IN ('pending', 'processing', 'awaiting_second_approval')`, merchantID).Scan(&pendingStats).Error; err != nil {
			return err
		}

		now := time.Now().UTC()
		_, todayStartUTC := bstMonthAndDayBounds(now)
		var todayAmount int64
		if err := tx.Raw(`
			SELECT COALESCE(SUM(amount), 0)::bigint
			FROM merchant_payouts
			WHERE merchant_id = ? AND status IN ('pending', 'processing', 'awaiting_second_approval', 'completed') AND created_at >= ?`,
			merchantID, todayStartUTC).Scan(&todayAmount).Error; err != nil {
			return err
		}

		bals, bErr := finance.GetMerchantBalances(ctx, tx, merchantID, cfg, now)
		if bErr != nil {
			return bErr
		}

		// 6. Enforce balance, max pending count, and daily limit
		if block := finance.MerchantWithdrawalBlock(bals, req.Amount, method == models.PayoutMethodWallet); block != nil {
			return block
		}
		if method != models.PayoutMethodWallet && pendingStats.Count >= maxPendingMerchantPayouts {
			return restoFixUserErr("You can have at most 5 pending payout requests at a time")
		}
		if todayAmount+req.Amount > maxDailyMerchantPayoutAmount {
			return restoFixUserErr("The daily payout limit of BDT 100,000 would be exceeded")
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
				ID:             payoutID,
				MerchantID:     merchantID,
				Amount:         req.Amount,
				Fee:            0,
				NetAmount:      req.Amount,
				Method:         method,
				AccountNumber:  strPtrIfNotEmpty(acctNum),
				AccountName:    strPtrIfNotEmpty(acctName),
				ReferenceID:    &refID,
				Status:         models.PayoutStatusCompleted,
				IdempotencyKey: idemPtr,
				SettledAt:      &now,
				CreatedAt:      now,
			}
			if err := tx.Create(payout).Error; err != nil {
				return err
			}

			refType := "merchant_payout"
			txDesc := "Instant transfer from merchant payout to Kazi Wallet"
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
				ID:             uuid.New(),
				MerchantID:     merchantID,
				Amount:         req.Amount,
				Fee:            fee,
				NetAmount:      req.Amount - fee,
				Method:         method,
				AccountNumber:  strPtrIfNotEmpty(acctNum),
				AccountName:    strPtrIfNotEmpty(acctName),
				Status:         models.PayoutStatusPending,
				IdempotencyKey: idemPtr,
				CreatedAt:      now,
			}
			if err := tx.Create(payout).Error; err != nil {
				return err
			}
		}

		if err := finance.PostPayoutHold(ctx, tx, finance.KindMerchant, merchantID, payout.ID, payout.Amount); err != nil {
			return err
		}
		if payout.Status == models.PayoutStatusCompleted {
			if err := finance.PostPayoutComplete(ctx, tx, finance.KindMerchant, merchantID, payout.ID, payout.Amount, payout.Fee); err != nil {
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
				if uErr := tx.Exec(`UPDATE merchants SET bank_account = ?::jsonb, updated_at = ? WHERE id = ?`, string(b), now, merchantID).Error; uErr != nil {
					return uErr
				}
			}
		}

		return nil
	})
	if err != nil {
		if idemPtr != nil && strings.Contains(err.Error(), "uq_merchant_payout_idem") {
			var prior models.MerchantPayout
			if fErr := s.db.WithContext(ctx).Where("merchant_id = ? AND idempotency_key = ?", merchantID, *idemPtr).Limit(1).Find(&prior).Error; fErr == nil && prior.ID != uuid.Nil {
				prior.Replayed = true
				return &prior, nil
			}
		}
		return nil, err
	}

	// Best-effort post-commit merchant notification
	if merchantUserID != uuid.Nil && payout != nil && s.db != nil && !replay {
		payoutCurrency := "BDT"
		var curRow struct{ Code string }
		if err := s.db.WithContext(ctx).Raw(
			`SELECT COALESCE(c.currency_code, c.currency, 'BDT') AS code FROM merchants m LEFT JOIN countries c ON c.id = m.country_id WHERE m.id = ?`,
			merchantID,
		).Scan(&curRow).Error; err == nil && curRow.Code != "" {
			payoutCurrency = curRow.Code
		}
		notifType := "payout_requested"
		title := "Payout request received"
		body := fmt.Sprintf("Your payout request of %s %.2f (%s) has been submitted. It will be sent to your account after approval.",
			payoutCurrency, float64(payout.Amount)/100.0, strings.ToUpper(payout.Method))
		refStr := ""
		if payout.ReferenceID != nil {
			refStr = *payout.ReferenceID
		}
		if payout.Status == models.PayoutStatusCompleted {
			notifType = "payout_completed"
			title = "Wallet credited"
			body = fmt.Sprintf("Your merchant earnings of %s %.2f have been credited instantly to your Kazi Wallet. Reference: %s",
				payoutCurrency, float64(payout.Amount)/100.0, refStr)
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
			return restoFixUserErr("Payout request not found")
		}
		if row.Status != models.PayoutStatusPending {
			return restoFixUserErr("Only pending payout requests can be cancelled")
		}
		now := time.Now().UTC()
		if err := tx.Exec(`
			UPDATE merchant_payouts
			SET status = ?, failure_reason = ?, settled_at = ?
			WHERE id = ? AND merchant_id = ? AND status = ?`,
			models.PayoutStatusCancelled, "Cancelled by merchant", now, payoutID, merchantID, models.PayoutStatusPending,
		).Error; err != nil {
			return err
		}
		return finance.PostPayoutRelease(ctx, tx, finance.KindMerchant, merchantID, payoutID, "cancelled by merchant")
	})
}

func (s *restaurantService) GetMerchantStatement(ctx context.Context, merchantID uuid.UUID, from, to time.Time) (*finance.MerchantStatement, error) {
	return finance.GetMerchantStatement(ctx, s.db, merchantID, from, to)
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
		return nil, restoFixUserErr("Invalid payout account details")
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
			return nil, restoFixUserErr("Invalid default payout method")
		}
	}

	if strings.TrimSpace(req.BkashNumber) != "" {
		n := normalizeBDPhone(req.BkashNumber)
		if !isValidBDMobile(n) {
			return nil, restoFixUserErr("Enter a valid 11-digit bKash number (e.g. 017XXXXXXXX)")
		}
		cleaned.BkashNumber = n
	}

	if strings.TrimSpace(req.NagadNumber) != "" {
		n := normalizeBDPhone(req.NagadNumber)
		if !isValidBDMobile(n) {
			return nil, restoFixUserErr("Enter a valid 11-digit Nagad number (e.g. 017XXXXXXXX)")
		}
		cleaned.NagadNumber = n
	}

	if strings.TrimSpace(req.RocketNumber) != "" {
		n := normalizeBDPhone(req.RocketNumber)
		if !isValidRocket(n) {
			return nil, restoFixUserErr("Enter a valid 11 or 12 digit Rocket number")
		}
		cleaned.RocketNumber = n
	}

	if cleaned.BankAccountNumber != "" && len(cleaned.BankAccountNumber) < 6 {
		return nil, restoFixUserErr("Enter a valid bank account number (at least 6 characters)")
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
