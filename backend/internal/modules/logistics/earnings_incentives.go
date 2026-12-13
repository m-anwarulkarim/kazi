package logistics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"gorm.io/gorm"
)

const (
	minCashoutAmount      int64 = 5000    // 50 BDT equivalent in minor units
	maxDailyCashoutAmount int64 = 2500000 // 25000 BDT equivalent daily limit in minor units
	maxPendingCashouts    int64 = 5
)

// bstTodayBounds returns (bstDateMidnightUTC, bstDayStartInUTC).
func bstTodayBounds(nowUTC time.Time) (time.Time, time.Time) {
	bst := nowUTC.UTC().Add(6 * time.Hour)
	bstDate := time.Date(bst.Year(), bst.Month(), bst.Day(), 0, 0, 0, 0, time.UTC)
	bstDayStartUTC := bstDate.Add(-6 * time.Hour)
	return bstDate, bstDayStartUTC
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

func parseSavedPayoutAccount(raw models.JSON) *DriverPayoutAccount {
	if len(raw) == 0 {
		return nil
	}
	var acc DriverPayoutAccount
	if err := json.Unmarshal([]byte(raw), &acc); err != nil {
		return nil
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

// bstNow returns current Bangladesh Standard Time (UTC+6) components wrapped in UTC timezone for date math.
func bstNow() time.Time {
	return time.Now().UTC().Add(6 * time.Hour)
}

// bstDateForPeriod computes the canonical period_date bucket for daily/weekly/monthly rules in BST (UTC+6).
func bstDateForPeriod(period string) time.Time {
	now := bstNow()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	switch strings.ToLower(strings.TrimSpace(period)) {
	case "weekly":
		return today.AddDate(0, 0, -int(today.Weekday()))
	case "monthly":
		return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	default:
		return today
	}
}

// isPeakHourBST checks if the current BST hour falls inside a peak window (default 18:00–22:00 BST).
func isPeakHourBST(now time.Time, startHour, endHour *int16) bool {
	sh := 18
	eh := 22
	if startHour != nil && *startHour >= 0 && *startHour <= 23 {
		sh = int(*startHour)
	}
	if endHour != nil && *endHour >= 0 && *endHour <= 23 {
		eh = int(*endHour)
	}
	h := now.Hour()
	if sh <= eh {
		return h >= sh && h < eh
	}
	// Overnight peak window (e.g. 22:00 to 02:00)
	return h >= sh || h < eh
}

func classifyLedgerCategory(eType, desc string) string {
	t := strings.ToLower(strings.TrimSpace(eType))
	d := strings.ToLower(desc)
	switch t {
	case "tip":
		return "tip"
	case "incentive", "peak_bonus", "surge_bonus", "referral", "adjustment":
		return "incentive"
	default:
		if strings.Contains(d, "ride trip") || strings.Contains(d, "kazi ride") {
			return "ride"
		}
		if strings.Contains(d, "parcel") {
			return "parcel"
		}
		return "food"
	}
}

// GetDriverEarningsLedger returns a unified, filterable ledger of all rider earnings (food, ride, parcel, tips, bonuses).
func (s *logisticsService) GetDriverEarningsLedger(ctx context.Context, driverID uuid.UUID, category, period string, limit, offset int) (*EarningsLedgerResponse, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	where := []string{"e.driver_id = ?"}
	args := []interface{}{driverID}

	switch strings.ToLower(strings.TrimSpace(period)) {
	case "today":
		where = append(where, "e.period_date >= ?")
		args = append(args, bstDateForPeriod("daily"))
	case "week":
		where = append(where, "e.period_date >= ?")
		args = append(args, bstDateForPeriod("weekly"))
	case "month":
		where = append(where, "e.period_date >= ?")
		args = append(args, bstDateForPeriod("monthly"))
	}

	switch strings.ToLower(strings.TrimSpace(category)) {
	case "food":
		where = append(where, "COALESCE(e.type, 'delivery') = 'delivery' AND LOWER(COALESCE(e.description, '')) NOT LIKE '%ride trip%' AND LOWER(COALESCE(e.description, '')) NOT LIKE '%kazi ride%' AND LOWER(COALESCE(e.description, '')) NOT LIKE '%parcel%'")
	case "ride":
		where = append(where, "(LOWER(COALESCE(e.description, '')) LIKE '%ride trip%' OR LOWER(COALESCE(e.description, '')) LIKE '%kazi ride%')")
	case "parcel":
		where = append(where, "LOWER(COALESCE(e.description, '')) LIKE '%parcel%'")
	case "tip":
		where = append(where, "e.type = 'tip'")
	case "incentive", "bonus":
		where = append(where, "e.type IN ('incentive', 'peak_bonus', 'surge_bonus', 'referral', 'adjustment')")
	}

	whereSQL := strings.Join(where, " AND ")

	var totalCount int64
	var totalAmt int64
	_ = s.db.WithContext(ctx).Raw(
		`SELECT COUNT(*)::bigint, COALESCE(SUM(e.amount), 0)::bigint FROM driver_earnings e WHERE `+whereSQL,
		args...,
	).Row().Scan(&totalCount, &totalAmt)

	type rawLedgerRow struct {
		ID          uuid.UUID
		OrderID     *uuid.UUID
		Type        string
		Amount      int64
		Description string
		PeriodDate  time.Time
		CreatedAt   time.Time
		OrderNumber string
		OrderAddr   string
		RidePickup  string
		RideDropoff string
		ParcelCode  string
		ParcelAddr  string
	}

	querySQL := `
		SELECT e.id, e.order_id,
		       COALESCE(e.type, 'delivery') AS type,
		       e.amount,
		       COALESCE(e.description, '') AS description,
		       e.period_date,
		       e.created_at,
		       COALESCE(o.order_number, '') AS order_number,
		       COALESCE(o.delivery_address, '') AS order_addr,
		       COALESCE(rt.pickup_address, '') AS ride_pickup,
		       COALESCE(rt.dropoff_address, '') AS ride_dropoff,
		       COALESCE(po.tracking_code, '') AS parcel_code,
		       COALESCE(po.dropoff_address, '') AS parcel_addr
		FROM driver_earnings e
		LEFT JOIN orders o ON o.id = e.order_id
		LEFT JOIN ride_trips rt ON rt.id = e.order_id
		LEFT JOIN parcel_orders po ON po.id = e.order_id
		WHERE ` + whereSQL + `
		ORDER BY e.created_at DESC
		LIMIT ? OFFSET ?`

	queryArgs := append(append([]interface{}{}, args...), limit, offset)
	var rows []rawLedgerRow
	if err := s.db.WithContext(ctx).Raw(querySQL, queryArgs...).Scan(&rows).Error; err != nil {
		return nil, err
	}

	items := make([]EarningsLedgerItem, len(rows))
	for i, row := range rows {
		cat := classifyLedgerCategory(row.Type, row.Description)
		ref := ""
		addr := ""
		if row.OrderNumber != "" {
			ref = "#" + row.OrderNumber
			addr = row.OrderAddr
		} else if row.ParcelCode != "" {
			ref = row.ParcelCode
			addr = row.ParcelAddr
		} else if row.RidePickup != "" || row.RideDropoff != "" {
			ref = "RIDE"
			addr = strings.TrimSpace(row.RidePickup + " → " + row.RideDropoff)
		}

		items[i] = EarningsLedgerItem{
			ID:          row.ID,
			OrderID:     row.OrderID,
			Type:        row.Type,
			Category:    cat,
			Amount:      row.Amount,
			Description: row.Description,
			Reference:   ref,
			Address:     addr,
			PeriodDate:  row.PeriodDate.Format("2006-01-02"),
			CreatedAt:   row.CreatedAt,
		}
	}

	return &EarningsLedgerResponse{
		Items:       items,
		Total:       totalCount,
		TotalAmount: totalAmt,
	}, nil
}

// GetDriverIncentives evaluates each active rule against its own BST period bucket (daily / weekly / monthly).
func (s *logisticsService) GetDriverIncentives(ctx context.Context, driverID uuid.UUID) ([]IncentiveWithProgress, error) {
	rules, err := s.repo.GetActiveIncentiveRules(ctx)
	if err != nil {
		return nil, err
	}

	monthStart := bstDateForPeriod("monthly")
	weekStart := bstDateForPeriod("weekly")
	earliest := monthStart
	if weekStart.Before(earliest) {
		earliest = weekStart
	}

	var progressRows []models.DriverIncentiveProgress
	_ = s.db.WithContext(ctx).
		Where("driver_id = ? AND period_date >= ?", driverID, earliest).
		Find(&progressRows).Error

	type progressKey struct {
		ruleID uuid.UUID
		date   string
	}
	progressMap := make(map[progressKey]models.DriverIncentiveProgress, len(progressRows))
	for _, p := range progressRows {
		progressMap[progressKey{ruleID: p.RuleID, date: p.PeriodDate.Format("2006-01-02")}] = p
	}

	result := make([]IncentiveWithProgress, 0, len(rules))
	for _, rule := range rules {
		expectedDate := bstDateForPeriod(rule.Period).Format("2006-01-02")
		item := IncentiveWithProgress{
			ID:            rule.ID,
			Name:          rule.Name,
			Description:   rule.Description,
			IncentiveType: rule.IncentiveType,
			TargetValue:   rule.TargetValue,
			BonusAmount:   rule.BonusAmount,
			Period:        rule.Period,
			PeakStartHour: rule.PeakStartHour,
			PeakEndHour:   rule.PeakEndHour,
			EndsAt:        rule.EndsAt,
		}
		if p, ok := progressMap[progressKey{ruleID: rule.ID, date: expectedDate}]; ok {
			item.CurrentValue = p.CurrentValue
			item.IsCompleted = p.IsCompleted
			item.BonusPaid = p.BonusPaid
		}
		result = append(result, item)
	}
	return result, nil
}

// IncrementIncentiveProgress increments rules matching incentiveType using each rule's BST period bucket.
func (s *logisticsService) IncrementIncentiveProgress(ctx context.Context, driverID uuid.UUID, incentiveType string) {
	s.incrementIncentiveByDelta(ctx, driverID, incentiveType, 1)
}

func (s *logisticsService) incrementIncentiveByDelta(ctx context.Context, driverID uuid.UUID, incentiveType string, delta int) {
	if delta <= 0 {
		return
	}
	rules, err := s.repo.GetActiveIncentiveRules(ctx)
	if err != nil {
		return
	}
	nowUTC := time.Now().UTC()
	nowBST := nowUTC.Add(6 * time.Hour)
	todayBST := time.Date(nowBST.Year(), nowBST.Month(), nowBST.Day(), 0, 0, 0, 0, time.UTC)

	for _, rule := range rules {
		if rule.IncentiveType != incentiveType {
			continue
		}
		if incentiveType == models.IncentivePeakHour && !isPeakHourBST(nowBST, rule.PeakStartHour, rule.PeakEndHour) {
			continue
		}
		pDate := bstDateForPeriod(rule.Period)
		if err := s.repo.UpsertIncentiveProgress(ctx, driverID, rule.ID, pDate, delta, rule.TargetValue); err != nil {
			continue
		}
		if s.db == nil || rule.BonusAmount <= 0 {
			continue
		}

		// Auto-credit bonus atomically when target is reached and bonus_paid is still false
		var prog models.DriverIncentiveProgress
		if err := s.db.WithContext(ctx).
			Where("driver_id = ? AND rule_id = ? AND period_date = ? AND is_completed = true AND bonus_paid = false", driverID, rule.ID, pDate).
			First(&prog).Error; err != nil {
			continue
		}

		_ = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			res := tx.Exec(`
				UPDATE driver_incentive_progress
				SET bonus_paid = true
				WHERE id = ? AND bonus_paid = false`, prog.ID)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected != 1 {
				return nil
			}

			eType := "incentive"
			if rule.IncentiveType == models.IncentivePeakHour {
				eType = "peak_bonus"
			}
			desc := rule.Name
			earning := models.DriverEarning{
				ID:          uuid.New(),
				DriverID:    driverID,
				Type:        &eType,
				Amount:      rule.BonusAmount,
				Currency:    "BDT",
				Description: &desc,
				PeriodDate:  todayBST,
				CreatedAt:   nowUTC,
			}
			if err := tx.Create(&earning).Error; err != nil {
				return err
			}
			if err := tx.Exec(`
				UPDATE drivers
				SET total_earnings = total_earnings + ?, updated_at = now()
				WHERE id = ?`, rule.BonusAmount, driverID).Error; err != nil {
				return err
			}
			_ = tx.Exec(`
				UPDATE driver_shifts
				SET total_earned = total_earned + ?
				WHERE driver_id = ? AND ended_at IS NULL`, rule.BonusAmount, driverID).Error
			return nil
		})
	}
}

// RecordTripIncentives updates all trip-related quests (delivery_count, peak_hour, earnings_target) for Food, Ride & Parcel.
func (s *logisticsService) RecordTripIncentives(ctx context.Context, driverID uuid.UUID, earnedPaisa int64) {
	s.incrementIncentiveByDelta(ctx, driverID, models.IncentiveDeliveryCount, 1)
	s.incrementIncentiveByDelta(ctx, driverID, models.IncentivePeakHour, 1)
	if earnedPaisa > 0 {
		earnedTaka := int(earnedPaisa / 100)
		if earnedTaka > 0 {
			s.incrementIncentiveByDelta(ctx, driverID, models.IncentiveEarningsTarget, earnedTaka)
		}
	}
}

// RecordRatingIncentive increments 5-star rating streak quests when a driver receives a 5-star rating.
func (s *logisticsService) RecordRatingIncentive(ctx context.Context, driverID uuid.UUID) {
	s.incrementIncentiveByDelta(ctx, driverID, models.IncentiveRatingBonus, 1)
}

// ClaimIncentiveBonus atomically pays out a completed incentive's bonus into driver_earnings & drivers.total_earnings.
func (s *logisticsService) ClaimIncentiveBonus(ctx context.Context, driverID, ruleID uuid.UUID) (*ClaimIncentiveResponse, error) {
	var rule models.DriverIncentiveRule
	if err := s.db.WithContext(ctx).First(&rule, "id = ?", ruleID).Error; err != nil {
		return nil, errors.New("incentive rule not found")
	}

	pDate := bstDateForPeriod(rule.Period)
	todayBST := bstDateForPeriod("daily")
	now := time.Now().UTC()

	var newBalance int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var prog models.DriverIncentiveProgress
		if err := tx.Raw(
			`SELECT * FROM driver_incentive_progress WHERE driver_id = ? AND rule_id = ? AND period_date = ? FOR UPDATE`,
			driverID, ruleID, pDate,
		).Scan(&prog).Error; err != nil {
			return err
		}
		if prog.ID == uuid.Nil {
			return errors.New("no progress has been recorded for this incentive yet")
		}
		if !prog.IsCompleted && prog.CurrentValue < rule.TargetValue {
			return errors.New("target has not been reached yet")
		}
		if prog.BonusPaid {
			return errors.New("this bonus has already been added to your balance")
		}

		// Mark bonus_paid = true
		if err := tx.Model(&models.DriverIncentiveProgress{}).
			Where("id = ?", prog.ID).
			Updates(map[string]interface{}{
				"is_completed": true,
				"bonus_paid":   true,
				"completed_at": gorm.Expr("COALESCE(completed_at, now())"),
			}).Error; err != nil {
			return err
		}

		// Insert incentive earning row (schema CHECK allows 'incentive' & 'peak_bonus')
		eType := "incentive"
		if rule.IncentiveType == models.IncentivePeakHour {
			eType = "peak_bonus"
		}
		desc := fmt.Sprintf("Incentive bonus — %s", rule.Name)
		earning := models.DriverEarning{
			ID:          uuid.New(),
			DriverID:    driverID,
			Type:        &eType,
			Amount:      rule.BonusAmount,
			Currency:    "BDT",
			Description: &desc,
			PeriodDate:  todayBST,
			CreatedAt:   now,
		}
		if err := tx.Create(&earning).Error; err != nil {
			return err
		}

		// Credit driver's total_earnings
		if err := tx.Model(&models.Driver{}).
			Where("id = ?", driverID).
			Updates(map[string]interface{}{
				"total_earnings": gorm.Expr("total_earnings + ?", rule.BonusAmount),
				"updated_at":     now,
			}).Error; err != nil {
			return err
		}

		// Also reflect in open shift if any
		_ = tx.Exec(`
			UPDATE driver_shifts
			SET total_earned = total_earned + ?
			WHERE driver_id = ? AND ended_at IS NULL`, rule.BonusAmount, driverID).Error

		return nil
	})
	if err != nil {
		return nil, err
	}

	if cashout, err := s.repo.GetCashoutSummary(ctx, driverID); err == nil && cashout != nil {
		newBalance = cashout.AvailableBalance
	}

	return &ClaimIncentiveResponse{
		RuleID:      rule.ID,
		BonusAmount: rule.BonusAmount,
		NewBalance:  newBalance,
		Message:     fmt.Sprintf("Congratulations! %s %d bonus has been added to your withdrawable balance.", driverCurrency(ctx, s.db, driverID), rule.BonusAmount/100),
	}, nil
}

// driverCurrency resolves a rider's own currency from the countries table
// (via drivers.country_id, falling back to drivers.country_code) instead of
// a hardcoded "BDT" literal, so cashout/bonus notifications show the right
// currency for every market, not just Bangladesh.
func driverCurrency(ctx context.Context, db *gorm.DB, driverID uuid.UUID) string {
	const lastResort = "BDT"
	if db == nil {
		return lastResort
	}
	var row struct{ Code string }
	err := db.WithContext(ctx).Raw(`
		SELECT COALESCE(c.currency_code, c.currency, '') AS code
		FROM drivers d
		LEFT JOIN countries c ON c.id = d.country_id OR c.code = d.country_code
		WHERE d.id = ? LIMIT 1`, driverID).Scan(&row).Error
	if err != nil || row.Code == "" {
		return lastResort
	}
	return row.Code
}

func cashoutLimitsForCurrency(currencyCode string) (minMinor int64, maxDailyMinor int64) {
	if strings.EqualFold(strings.TrimSpace(currencyCode), "BDT") {
		return minCashoutAmount, maxDailyCashoutAmount // 50 BDT min, 25,000 BDT daily max
	}
	return 500, 100000 // 5.00 min, 1,000.00 daily max for GBP/USD/EUR/etc.
}

// RequestCashout performs an atomic balance check with a row-level lock on drivers to prevent race-condition overdrafts,
// supports country-aware payout limits & account validation, instant KAZI Wallet payouts, and saving payout accounts.
func (s *logisticsService) RequestCashout(ctx context.Context, driverID uuid.UUID, req *RequestCashoutRequest) (*models.DriverCashoutRequest, error) {
	drvCurrency := driverCurrency(ctx, s.db, driverID)
	minLimit, maxDailyLimit := cashoutLimitsForCurrency(drvCurrency)
	if req.Amount < minLimit {
		return nil, fmt.Errorf("minimum cashout is %s %.2f", drvCurrency, float64(minLimit)/100.0)
	}

	method := strings.ToLower(strings.TrimSpace(req.Method))
	switch method {
	case models.CashoutBkash, models.CashoutNagad, models.CashoutRocket:
		if !strings.EqualFold(drvCurrency, "BDT") {
			return nil, fmt.Errorf("%s payouts are only available in Bangladesh", method)
		}
	case models.CashoutBank, models.CashoutWallet:
	default:
		return nil, errors.New("invalid payout method")
	}

	var cashout *models.DriverCashoutRequest
	var driverUserID uuid.UUID
	replay := false
	var idemPtr *string
	if k := strings.TrimSpace(req.IdempotencyKey); k != "" {
		if len(k) > 100 {
			k = k[:100]
		}
		idemPtr = &k
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Lock the driver row to prevent concurrent double-spend
		var driver models.Driver
		if err := tx.Raw(`
			SELECT id, user_id, status, total_earnings, bank_account
			FROM drivers
			WHERE id = ?
			FOR UPDATE`, driverID).Scan(&driver).Error; err != nil {
			return err
		}
		if driver.ID == uuid.Nil {
			return errors.New("driver profile not found")
		}
		driverUserID = driver.UserID

		if idemPtr != nil {
			var prior models.DriverCashoutRequest
			if err := tx.Where("driver_id = ? AND idempotency_key = ?", driverID, *idemPtr).Limit(1).Find(&prior).Error; err != nil {
				return err
			}
			if prior.ID != uuid.Nil {
				prior.Replayed = true
				prior.NetAmount = prior.Amount - prior.Fee
				cashout = &prior
				replay = true
				return nil
			}
		}

		// 2. Reject suspended drivers
		if driver.Status == models.DriverStatusSuspended {
			return errors.New("cannot cash out while your account is temporarily suspended")
		}

		// 3. Per-method account validation
		var acctNum string
		var acctName string
		rawBankName := strings.TrimSpace(req.BankName)
		rawAcctName := strings.TrimSpace(req.AccountName)

		switch method {
		case models.CashoutBkash, models.CashoutNagad:
			acctNum = normalizeBDPhone(req.AccountNumber)
			if !isValidBDMobile(acctNum) {
				return errors.New("enter a valid 11-digit Bangladeshi mobile number (e.g. 017XXXXXXXX)")
			}
			acctName = rawAcctName

		case models.CashoutRocket:
			acctNum = normalizeBDPhone(req.AccountNumber)
			if !isValidRocket(acctNum) {
				return errors.New("enter a valid 11 or 12-digit Rocket number")
			}
			acctName = rawAcctName

		case models.CashoutBank:
			acctNum = strings.TrimSpace(req.AccountNumber)
			if len(acctNum) < 6 {
				return errors.New("enter a valid bank account number (at least 6 characters)")
			}
			if rawAcctName == "" {
				return errors.New("account holder name is required for bank cashout")
			}
			acctName = rawAcctName
			if rawBankName != "" && !strings.Contains(strings.ToLower(acctName), strings.ToLower(rawBankName)) {
				acctName = fmt.Sprintf("%s (%s)", acctName, rawBankName)
			}

		case models.CashoutWallet:
			var userInfo struct {
				Phone    string `gorm:"column:phone"`
				FullName string `gorm:"column:full_name"`
			}
			_ = tx.Raw(`SELECT COALESCE(phone, '') AS phone, COALESCE(full_name, '') AS full_name FROM users WHERE id = ?`, driver.UserID).Scan(&userInfo).Error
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
		}

		cfg := finance.LoadConfig(ctx, s.db)
		if pe := finance.CheckPayoutAccount(ctx, s.db, finance.KindRider, driverID, method, acctNum, cfg, time.Now().UTC()); pe != nil {
			return pe
		}

		// 4. Compute pending, completed, and BST today sums inside the same locked transaction
		var pendingStats struct {
			Sum   int64 `gorm:"column:sum"`
			Count int64 `gorm:"column:cnt"`
		}
		if err := tx.Raw(`
			SELECT COALESCE(SUM(amount), 0)::bigint AS sum, COUNT(*)::bigint AS cnt
			FROM driver_cashout_requests
			WHERE driver_id = ? AND status IN ('pending','processing','awaiting_second_approval')`, driverID).Scan(&pendingStats).Error; err != nil {
			return err
		}

		var completedSum int64
		if err := tx.Raw(`
			SELECT COALESCE(SUM(amount), 0)::bigint
			FROM driver_cashout_requests
			WHERE driver_id = ? AND status = 'completed'`, driverID).Scan(&completedSum).Error; err != nil {
			return err
		}

		now := time.Now().UTC()
		_, bstDayStartUTC := bstTodayBounds(now)
		var todaySum int64
		if err := tx.Raw(`
			SELECT COALESCE(SUM(amount), 0)::bigint
			FROM driver_cashout_requests
			WHERE driver_id = ? AND status IN ('pending','processing','awaiting_second_approval','completed') AND created_at >= ?`,
			driverID, bstDayStartUTC).Scan(&todaySum).Error; err != nil {
			return err
		}

		balances := finance.ComputeRiderBalances(driver.TotalEarnings, pendingStats.Sum, completedSum, finance.RiderCashHeld(ctx, tx, driverID))
		if block := finance.RiderWithdrawalBlock(balances, req.Amount); block != nil {
			return block
		}
		if method != models.CashoutWallet && pendingStats.Count >= maxPendingCashouts {
			return errors.New("maximum of 5 pending cashout requests allowed at a time")
		}
		if todaySum+req.Amount > maxDailyLimit {
			return fmt.Errorf("daily maximum cashout limit of %s %.2f exceeded", drvCurrency, float64(maxDailyLimit)/100.0)
		}

		// 5. Instant KAZI Wallet credit OR pending MFS/Bank request
		if method == models.CashoutWallet {
			var w models.Wallet
			if err := tx.Raw(`
				SELECT id, user_id, balance, currency, is_active, daily_limit, created_at, updated_at
				FROM wallets
				WHERE user_id = ?
				FOR UPDATE`, driver.UserID).Scan(&w).Error; err != nil {
				return err
			}
			if w.ID == uuid.Nil {
				if err := tx.Exec(`
					INSERT INTO wallets (id, user_id, balance, currency, is_active, daily_limit, created_at, updated_at)
					VALUES (?, ?, 0, 'BDT', true, 50000000, ?, ?)
					ON CONFLICT (user_id) DO NOTHING`,
					uuid.New(), driver.UserID, now, now,
				).Error; err != nil {
					return err
				}
				if err := tx.Raw(`
					SELECT id, user_id, balance, currency, is_active, daily_limit, created_at, updated_at
					FROM wallets
					WHERE user_id = ?
					FOR UPDATE`, driver.UserID).Scan(&w).Error; err != nil {
					return err
				}
			}

			newBalance := w.Balance + req.Amount
			if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = ? WHERE id = ?`, newBalance, now, w.ID).Error; err != nil {
				return err
			}

			cashoutID := uuid.New()
			refID := "KZW-" + strings.ToUpper(cashoutID.String()[:8])
			cashout = &models.DriverCashoutRequest{
				ID:             cashoutID,
				DriverID:       driverID,
				Amount:         req.Amount,
				Method:         method,
				AccountNumber:  acctNum,
				AccountName:    strPtrIfNotEmpty(acctName),
				Status:         models.CashoutCompleted,
				IdempotencyKey: idemPtr,
				ReferenceID:    &refID,
				ProcessedAt:    &now,
				CreatedAt:      now,
			}
			if err := tx.Create(cashout).Error; err != nil {
				return err
			}

			refType := "driver_cashout"
			txDesc := "Instant transfer from rider earnings to Kazi Wallet"
			wtx := models.WalletTransaction{
				ID:            uuid.New(),
				WalletID:      w.ID,
				Type:          models.WalletTxPayout,
				Amount:        req.Amount,
				BalanceAfter:  newBalance,
				ReferenceType: &refType,
				ReferenceID:   &cashout.ID,
				Description:   &txDesc,
				CreatedAt:     now,
			}
			if err := tx.Create(&wtx).Error; err != nil {
				return err
			}
		} else {
			cashout = &models.DriverCashoutRequest{
				ID:             uuid.New(),
				DriverID:       driverID,
				Amount:         req.Amount,
				Method:         method,
				AccountNumber:  acctNum,
				AccountName:    strPtrIfNotEmpty(acctName),
				Status:         models.CashoutPending,
				Fee:            finance.PayoutFee(method, req.Amount, cfg.RiderPayoutFeePct),
				IdempotencyKey: idemPtr,
				CreatedAt:      now,
			}
			if err := tx.Create(cashout).Error; err != nil {
				return err
			}
		}

		cashout.NetAmount = cashout.Amount - cashout.Fee
		if err := finance.PostPayoutHold(ctx, tx, finance.KindRider, driverID, cashout.ID, cashout.Amount); err != nil {
			return err
		}
		if cashout.Status == models.CashoutCompleted {
			if err := finance.PostPayoutComplete(ctx, tx, finance.KindRider, driverID, cashout.ID, cashout.Amount, cashout.Fee); err != nil {
				return err
			}
		}

		// 6. Save/merge payout account into drivers.bank_account JSONB if requested
		if req.SaveAccount && method != models.CashoutWallet {
			var saved DriverPayoutAccount
			if len(driver.BankAccount) > 0 {
				_ = json.Unmarshal(driver.BankAccount, &saved)
			}
			saved.DefaultMethod = method
			switch method {
			case models.CashoutBkash:
				saved.BkashNumber = acctNum
			case models.CashoutNagad:
				saved.NagadNumber = acctNum
			case models.CashoutRocket:
				saved.RocketNumber = acctNum
			case models.CashoutBank:
				saved.BankAccountNumber = acctNum
				saved.BankAccountName = rawAcctName
				if rawBankName != "" {
					saved.BankName = rawBankName
				}
			}
			if b, mErr := json.Marshal(saved); mErr == nil {
				_ = tx.Exec(`UPDATE drivers SET bank_account = ?::jsonb, updated_at = ? WHERE id = ?`, string(b), now, driverID).Error
			}
		}

		return nil
	})
	if err != nil {
		if idemPtr != nil && strings.Contains(err.Error(), "uq_driver_cashout_idem") {
			var prior models.DriverCashoutRequest
			if fErr := s.db.WithContext(ctx).Where("driver_id = ? AND idempotency_key = ?", driverID, *idemPtr).Limit(1).Find(&prior).Error; fErr == nil && prior.ID != uuid.Nil {
				prior.Replayed = true
				prior.NetAmount = prior.Amount - prior.Fee
				return &prior, nil
			}
		}
		return nil, err
	}

	// Best-effort rider notification after commit
	if driverUserID != uuid.Nil && cashout != nil && s.db != nil && !replay {
		cashoutCurrency := driverCurrency(ctx, s.db, driverID)
		notifType := "cashout_requested"
		title := "Cashout Request Received"
		body := fmt.Sprintf("Your cashout request of %s %.2f (%s) has been submitted. It will be sent to your account after approval.",
			cashoutCurrency, float64(cashout.Amount)/100.0, strings.ToUpper(cashout.Method))
		refStr := ""
		if cashout.ReferenceID != nil {
			refStr = *cashout.ReferenceID
		}
		if cashout.Status == models.CashoutCompleted {
			notifType = "cashout_completed"
			title = "Wallet Credited"
			body = fmt.Sprintf("Your rider earnings of %s %.2f have been instantly credited to your Kazi Wallet. Reference: %s",
				cashoutCurrency, float64(cashout.Amount)/100.0, refStr)
		}
		dataBytes, _ := json.Marshal(map[string]interface{}{
			"cashout_id":   cashout.ID.String(),
			"driver_id":    driverID.String(),
			"amount":       cashout.Amount,
			"method":       cashout.Method,
			"status":       cashout.Status,
			"reference_id": refStr,
		})
		_ = s.db.WithContext(ctx).Exec(`
			INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, sent_at, created_at)
			VALUES (gen_random_uuid(), ?, ?, ?, ?, ?::jsonb, 'in_app', false, now(), now())`,
			driverUserID, notifType, title, body, string(dataBytes),
		).Error
	}

	return cashout, nil
}

// refreshDriverAvailability checks if the driver still has any active food order, parcel, or ride before marking them online.
func (s *logisticsService) refreshDriverAvailability(ctx context.Context, driverID uuid.UUID) {
	var activeOrders, activeParcels, activeRides int64
	_ = s.db.WithContext(ctx).Model(&models.Order{}).
		Where("driver_id = ? AND status NOT IN ('delivered','cancelled','refunded')", driverID).
		Count(&activeOrders).Error
	_ = s.db.WithContext(ctx).Raw(
		`SELECT COUNT(*) FROM parcel_orders WHERE driver_id = ? AND status NOT IN ('delivered','cancelled')`, driverID,
	).Scan(&activeParcels).Error
	_ = s.db.WithContext(ctx).Model(&models.RideTrip{}).
		Where("driver_id = ? AND status NOT IN ('completed','cancelled')", driverID).
		Count(&activeRides).Error

	isAvailable := (activeOrders + activeParcels + activeRides) == 0
	_ = s.repo.UpdateDriverAvailability(ctx, driverID, isAvailable)
}

func (s *logisticsService) CancelCashout(ctx context.Context, driverID, cashoutID uuid.UUID) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row struct {
			ID     uuid.UUID `gorm:"column:id"`
			Status string    `gorm:"column:status"`
		}
		if err := tx.Raw(`
			SELECT id, status
			FROM driver_cashout_requests
			WHERE id = ? AND driver_id = ?
			FOR UPDATE`, cashoutID, driverID).Scan(&row).Error; err != nil {
			return err
		}
		if row.ID == uuid.Nil {
			return errors.New("cashout request not found")
		}
		if row.Status != models.CashoutPending {
			return errors.New("only pending requests can be cancelled")
		}
		now := time.Now().UTC()
		if err := tx.Exec(`
			UPDATE driver_cashout_requests
			SET status = ?, failure_reason = ?, processed_at = ?
			WHERE id = ? AND driver_id = ? AND status = ?`,
			models.CashoutCancelled, "Cancelled by rider", now, cashoutID, driverID, models.CashoutPending,
		).Error; err != nil {
			return err
		}
		return finance.PostPayoutRelease(ctx, tx, finance.KindRider, driverID, cashoutID, "cancelled by rider")
	})
}

func (s *logisticsService) GetPayoutAccounts(ctx context.Context, driverID uuid.UUID) (*DriverPayoutAccount, error) {
	var drv models.Driver
	if err := s.db.WithContext(ctx).Select("bank_account").First(&drv, "id = ?", driverID).Error; err != nil {
		return nil, err
	}
	acc := parseSavedPayoutAccount(drv.BankAccount)
	if acc == nil {
		return &DriverPayoutAccount{}, nil
	}
	return acc, nil
}

func (s *logisticsService) UpdatePayoutAccounts(ctx context.Context, driverID uuid.UUID, req *DriverPayoutAccount) (*DriverPayoutAccount, error) {
	if req == nil {
		return nil, errors.New("invalid payout account payload")
	}

	cleaned := DriverPayoutAccount{
		DefaultMethod:     strings.ToLower(strings.TrimSpace(req.DefaultMethod)),
		BankName:          strings.TrimSpace(req.BankName),
		BankBranch:        strings.TrimSpace(req.BankBranch),
		BankAccountNumber: strings.TrimSpace(req.BankAccountNumber),
		BankAccountName:   strings.TrimSpace(req.BankAccountName),
		RoutingNumber:     strings.TrimSpace(req.RoutingNumber),
	}

	if cleaned.DefaultMethod != "" {
		switch cleaned.DefaultMethod {
		case models.CashoutBkash, models.CashoutNagad, models.CashoutRocket, models.CashoutBank, models.CashoutWallet:
		default:
			return nil, errors.New("invalid default payout method")
		}
	}

	if strings.TrimSpace(req.BkashNumber) != "" {
		n := normalizeBDPhone(req.BkashNumber)
		if !isValidBDMobile(n) {
			return nil, errors.New("enter a valid 11-digit bKash number (e.g. 017XXXXXXXX)")
		}
		cleaned.BkashNumber = n
	}

	if strings.TrimSpace(req.NagadNumber) != "" {
		n := normalizeBDPhone(req.NagadNumber)
		if !isValidBDMobile(n) {
			return nil, errors.New("enter a valid 11-digit Nagad number (e.g. 017XXXXXXXX)")
		}
		cleaned.NagadNumber = n
	}

	if strings.TrimSpace(req.RocketNumber) != "" {
		n := normalizeBDPhone(req.RocketNumber)
		if !isValidRocket(n) {
			return nil, errors.New("enter a valid 11 or 12-digit Rocket number")
		}
		cleaned.RocketNumber = n
	}

	if cleaned.BankAccountNumber != "" && len(cleaned.BankAccountNumber) < 6 {
		return nil, errors.New("enter a valid bank account number (at least 6 characters)")
	}

	b, err := json.Marshal(cleaned)
	if err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Exec(`
		UPDATE drivers
		SET bank_account = ?::jsonb, updated_at = now()
		WHERE id = ?`, string(b), driverID).Error; err != nil {
		return nil, err
	}
	return &cleaned, nil
}

func (s *logisticsService) GetEarningsLedger(ctx context.Context, driverID uuid.UUID, earningType string, limit int) ([]models.DriverEarning, error) {
	return s.repo.GetDriverEarningsLedger(ctx, driverID, earningType, limit)
}
