package restaurant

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

// ── Onboarding ──────────────────────────────────────────────────────

func (r *restaurantRepository) CreateMerchantOnboarding(ctx context.Context, app *models.MerchantOnboardingApplication) error {
	return r.db.WithContext(ctx).Create(app).Error
}

func (r *restaurantRepository) GetMerchantOnboardingByUserID(ctx context.Context, userID uuid.UUID) (*models.MerchantOnboardingApplication, error) {
	var app models.MerchantOnboardingApplication
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").First(&app).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (r *restaurantRepository) GetMerchantOnboardingByID(ctx context.Context, id uuid.UUID) (*models.MerchantOnboardingApplication, error) {
	var app models.MerchantOnboardingApplication
	err := r.db.WithContext(ctx).First(&app, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (r *restaurantRepository) UpdateMerchantOnboarding(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Model(&models.MerchantOnboardingApplication{}).Where("id = ?", id).Updates(updates).Error
}

func (r *restaurantRepository) ApproveMerchantOnboarding(ctx context.Context, appID, reviewerID uuid.UUID) error {
	tx := r.db.WithContext(ctx).Begin()

	var app models.MerchantOnboardingApplication
	if err := tx.First(&app, "id = ?", appID).Error; err != nil {
		tx.Rollback()
		return err
	}
	if app.Status == models.MerchantOnboardingApproved {
		tx.Rollback()
		return restoFixUserErrCode(409, "application_approved", "Application is already approved | আবেদন ইতিমধ্যে অনুমোদিত")
	}

	now := time.Now().UTC()
	if err := tx.Model(&app).Updates(map[string]interface{}{
		"status":           models.MerchantOnboardingApproved,
		"reviewer_id":      reviewerID,
		"rejection_reason": nil,
		"reviewed_at":      now,
		"updated_at":       now,
	}).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Avoid creating duplicate merchant if this user already owns a store with the same name
	var existingCount int64
	_ = tx.Model(&models.Merchant{}).Where("user_id = ? AND LOWER(business_name) = LOWER(?)", app.UserID, app.BusinessName).Count(&existingCount).Error
	if existingCount == 0 {
		merchant := models.Merchant{
			UserID:       app.UserID,
			BusinessName: app.BusinessName,
			Slug:         fmt.Sprintf("%s-%s", app.BusinessType, uuid.New().String()[:8]),
			BusinessType: &app.BusinessType,
			TaxID:        app.TINNumber,
			Status:       "active",
			IsVerified:   true,
		}
		if app.BankAccount != nil || app.MFSNumber != nil {
			bankJSON, _ := json.Marshal(map[string]interface{}{
				"bank_name":    app.BankName,
				"account":      app.BankAccount,
				"routing":      app.BankRouting,
				"mfs_provider": app.MFSProvider,
				"mfs_number":   app.MFSNumber,
			})
			merchant.BankAccount = bankJSON
		}

		if err := tx.Create(&merchant).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	// Upgrade customer user role to merchant so they can access the Merchant Portal
	_ = tx.Exec(`UPDATE users SET role = 'merchant', updated_at = now() WHERE id = ? AND role = 'customer'`, app.UserID).Error

	return tx.Commit().Error
}

// ── Analytics ───────────────────────────────────────────────────────

func (r *restaurantRepository) GetAnalyticsSummary(ctx context.Context, merchantID uuid.UUID, days int) (*AnalyticsSummary, error) {
	if days <= 0 {
		days = 30
	}
	dhakaLoc := time.FixedZone("Asia/Dhaka", 6*3600)
	nowLocal := time.Now().In(dhakaLoc)
	todayStart := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, dhakaLoc).UTC()
	weekOffset := int(nowLocal.Weekday())
	weekStart := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day()-weekOffset, 0, 0, 0, 0, dhakaLoc).UTC()
	monthStart := time.Date(nowLocal.Year(), nowLocal.Month(), 1, 0, 0, 0, 0, dhakaLoc).UTC()
	periodStart := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day()-days+1, 0, 0, 0, 0, dhakaLoc).UTC()

	summary := &AnalyticsSummary{
		PeriodDays: days,
	}

	// Delivered-only revenue & completed order metrics (consistent with revenue chart & top items)
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("merchant_id = ? AND status = 'delivered' AND created_at >= ?", merchantID, todayStart).
		Select("COUNT(*) as today_orders, COALESCE(SUM(total_amount), 0) as today_revenue").
		Row().Scan(&summary.TodayOrders, &summary.TodayRevenue)
	if summary.TodayOrders > 0 {
		summary.TodayAvgOrder = summary.TodayRevenue / int64(summary.TodayOrders)
	}

	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("merchant_id = ? AND status = 'delivered' AND created_at >= ?", merchantID, weekStart).
		Select("COUNT(*) as week_orders, COALESCE(SUM(total_amount), 0) as week_revenue").
		Row().Scan(&summary.WeekOrders, &summary.WeekRevenue)

	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("merchant_id = ? AND status = 'delivered' AND created_at >= ?", merchantID, monthStart).
		Select("COUNT(*) as month_orders, COALESCE(SUM(total_amount), 0) as month_revenue").
		Row().Scan(&summary.MonthOrders, &summary.MonthRevenue)

	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("merchant_id = ? AND status = 'delivered'", merchantID).
		Select("COUNT(*) as total_orders, COALESCE(SUM(total_amount), 0) as total_revenue").
		Row().Scan(&summary.TotalOrders, &summary.TotalRevenue)
	if summary.TotalOrders > 0 {
		summary.OverallAvgOrder = summary.TotalRevenue / int64(summary.TotalOrders)
	}

	// Selected period metrics (delivered + cancelled in period)
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("merchant_id = ? AND status = 'delivered' AND created_at >= ?", merchantID, periodStart).
		Select("COUNT(*) as period_orders, COALESCE(SUM(total_amount), 0) as period_revenue").
		Row().Scan(&summary.PeriodOrders, &summary.PeriodRevenue)
	if summary.PeriodOrders > 0 {
		summary.PeriodAvgOrder = summary.PeriodRevenue / int64(summary.PeriodOrders)
	}
	var periodCancelled int64
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("merchant_id = ? AND status IN ('cancelled', 'refunded') AND created_at >= ?", merchantID, periodStart).
		Count(&periodCancelled)
	summary.PeriodCancelled = int(periodCancelled)

	// Active & Cancelled counts across merchant history
	var activeCnt, cancelledCnt, allOrdersCnt int64
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("merchant_id = ? AND status IN ('pending', 'confirmed', 'preparing', 'ready', 'picked_up', 'on_the_way')", merchantID).
		Count(&activeCnt)
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("merchant_id = ? AND status IN ('cancelled', 'refunded')", merchantID).
		Count(&cancelledCnt)
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("merchant_id = ?", merchantID).
		Count(&allOrdersCnt)
	summary.ActiveOrders = int(activeCnt)
	summary.CancelledOrders = int(cancelledCnt)
	if allOrdersCnt > 0 {
		summary.CompletionRate = float64(summary.TotalOrders*1000/int(allOrdersCnt)) / 10.0
		summary.CancellationRate = float64(summary.CancelledOrders*1000/int(allOrdersCnt)) / 10.0
	}

	// Average prep time in minutes (from delivered/non-cancelled orders or active product defaults)
	var avgPrep float64
	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(
			AVG(NULLIF(estimated_prep_time, 0))::float,
			(SELECT AVG(NULLIF(prep_time_min, 0))::float FROM products WHERE merchant_id = ? AND deleted_at IS NULL),
			0
		)
		FROM orders
		WHERE merchant_id = ? AND status NOT IN ('cancelled', 'refunded')`,
		merchantID, merchantID,
	).Row().Scan(&avgPrep)
	summary.AvgPrepTime = int(avgPrep + 0.5)

	// Unique & Repeat customer metrics (delivered orders)
	var uniqueCust, repeatCust int64
	r.db.WithContext(ctx).Raw(`
		WITH cust_counts AS (
			SELECT user_id, COUNT(*) AS cnt
			FROM orders
			WHERE merchant_id = ? AND status = 'delivered' AND user_id IS NOT NULL
			GROUP BY user_id
		)
		SELECT COUNT(*), COUNT(*) FILTER (WHERE cnt >= 2)
		FROM cust_counts`,
		merchantID,
	).Row().Scan(&uniqueCust, &repeatCust)
	summary.UniqueCustomers = int(uniqueCust)
	summary.RepeatCustomers = int(repeatCust)
	if uniqueCust > 0 {
		summary.RepeatCustomerPct = float64(repeatCust*1000/uniqueCust) / 10.0
	}

	return summary, nil
}

func (r *restaurantRepository) GetTopSellingItems(ctx context.Context, merchantID uuid.UUID, days, limit int) ([]TopSellingItem, error) {
	since := time.Now().UTC().AddDate(0, 0, -days)
	var items []TopSellingItem
	err := r.db.WithContext(ctx).Raw(`
		SELECT oi.product_id, p.name AS product_name,
		       SUM(oi.quantity) AS quantity,
		       SUM(oi.total_price) AS revenue
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		JOIN products p ON p.id = oi.product_id
		WHERE o.merchant_id = ? AND o.created_at >= ? AND o.status = 'delivered'
		GROUP BY oi.product_id, p.name
		ORDER BY quantity DESC
		LIMIT ?`, merchantID, since, limit).Scan(&items).Error
	return items, err
}

func (r *restaurantRepository) GetRevenueChart(ctx context.Context, merchantID uuid.UUID, days int) ([]RevenueChartPoint, error) {
	since := time.Now().UTC().AddDate(0, 0, -days)
	var points []RevenueChartPoint
	err := r.db.WithContext(ctx).Raw(`
		SELECT TO_CHAR((created_at AT TIME ZONE 'Asia/Dhaka')::date, 'YYYY-MM-DD') AS date,
		       COALESCE(SUM(total_amount), 0) AS revenue,
		       COUNT(*) AS orders
		FROM orders
		WHERE merchant_id = ? AND created_at >= ? AND status = 'delivered'
		GROUP BY (created_at AT TIME ZONE 'Asia/Dhaka')::date
		ORDER BY date ASC`, merchantID, since).Scan(&points).Error
	return points, err
}

func (r *restaurantRepository) GetPeakHours(ctx context.Context, merchantID uuid.UUID, days int) ([]PeakHourData, error) {
	since := time.Now().UTC().AddDate(0, 0, -days)
	var hours []PeakHourData
	err := r.db.WithContext(ctx).Raw(`
		SELECT EXTRACT(HOUR FROM created_at AT TIME ZONE 'Asia/Dhaka')::int AS hour,
		       COUNT(*) AS order_count
		FROM orders
		WHERE merchant_id = ? AND created_at >= ? AND status NOT IN ('cancelled', 'refunded')
		GROUP BY hour
		ORDER BY hour`, merchantID, since).Scan(&hours).Error
	return hours, err
}

// ── Payouts ─────────────────────────────────────────────────────────

func (r *restaurantRepository) CreateMerchantPayout(ctx context.Context, p *models.MerchantPayout) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *restaurantRepository) GetPayoutSummary(ctx context.Context, merchantID uuid.UUID) (*PayoutSummary, error) {
	monthStart, todayStart := bstMonthAndDayBounds(time.Now().UTC())

	summary := &PayoutSummary{
		MFSFeePercent:  merchantMFSFeePercent,
		MinPayout:      minMerchantPayoutAmount,
		MaxDailyPayout: maxDailyMerchantPayoutAmount,
	}

	var mInfo struct {
		UserID         uuid.UUID   `gorm:"column:user_id"`
		CommissionRate float64     `gorm:"column:commission_rate"`
		BankAccount    models.JSON `gorm:"column:bank_account"`
	}
	if err := r.db.WithContext(ctx).Raw(`
		SELECT user_id, COALESCE(commission_rate, 15.00) AS commission_rate, bank_account
		FROM merchants
		WHERE id = ?`, merchantID).Scan(&mInfo).Error; err == nil {
		summary.CommissionRate = mInfo.CommissionRate
		summary.SavedPayoutAccount = parseSavedMerchantPayoutAccount(mInfo.BankAccount)
		if mInfo.UserID != uuid.Nil {
			_ = r.db.WithContext(ctx).Raw(
				`SELECT COALESCE(balance, 0)::bigint FROM wallets WHERE user_id = ?`,
				mInfo.UserID,
			).Row().Scan(&summary.WalletBalance)
		}
	}

	// This month stats (BST)
	_ = r.db.WithContext(ctx).Model(&models.Order{}).
		Where("merchant_id = ? AND status = 'delivered' AND created_at >= ?", merchantID, monthStart).
		Select("COALESCE(SUM(total_amount), 0)::bigint").Row().Scan(&summary.ThisMonthRevenue)

	_ = r.db.WithContext(ctx).Model(&models.MerchantCommissionLedger{}).
		Where("merchant_id = ? AND created_at >= ?", merchantID, monthStart).
		Select("COALESCE(SUM(commission_amt), 0)::bigint").Row().Scan(&summary.ThisMonthCommission)

	// Pending + processing payouts (sum GROSS amount to prevent double-spend & fee leakage)
	_ = r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(amount), 0)::bigint, COUNT(*)::bigint
		FROM merchant_payouts
		WHERE merchant_id = ? AND status IN ('pending', 'processing', 'awaiting_second_approval')`, merchantID).
		Row().Scan(&summary.PendingPayouts, &summary.PendingCount)

	// Completed payouts (sum GROSS amount + fees)
	_ = r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(amount), 0)::bigint, COALESCE(SUM(fee), 0)::bigint
		FROM merchant_payouts
		WHERE merchant_id = ? AND status = 'completed'`, merchantID).
		Row().Scan(&summary.TotalPaidOut, &summary.TotalFeesPaid)

	// Today's payouts in BST (pending + processing + completed)
	_ = r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(amount), 0)::bigint
		FROM merchant_payouts
		WHERE merchant_id = ? AND status IN ('pending', 'processing', 'awaiting_second_approval', 'completed') AND created_at >= ?`,
		merchantID, todayStart).Row().Scan(&summary.TodayPayouts)

	// Lifetime net earnings for accurate available balance
	_ = r.db.WithContext(ctx).Model(&models.Order{}).
		Where("merchant_id = ? AND status = 'delivered'", merchantID).
		Select("COALESCE(SUM(total_amount), 0)::bigint").Row().Scan(&summary.LifetimeRevenue)

	_ = r.db.WithContext(ctx).Model(&models.MerchantCommissionLedger{}).
		Where("merchant_id = ?", merchantID).
		Select("COALESCE(SUM(commission_amt), 0)::bigint").Row().Scan(&summary.LifetimeCommission)

	// Balances come from the settlement ledger (net of commission, VAT and tips), not gross order totals.
	cfg := finance.LoadConfig(ctx, r.db)
	if bals, bErr := finance.GetMerchantBalances(ctx, r.db, merchantID, cfg, time.Now().UTC()); bErr == nil {
		summary.LifetimeNet = bals.LedgerNet
		summary.AvailableBalance = bals.Available
		summary.InstantAvailable = bals.Available
		summary.SettledAvailable = bals.SettledAvailable
		summary.Reserve = bals.Reserve
		summary.ClawbackDue = bals.ClawbackDue
		summary.UnsettledLegacyOrders = bals.UnsettledLegacyOrders
		summary.SettlementCycle = bals.Cycle
		summary.CycleStart = bals.CycleStart.UTC().Format(time.RFC3339)
	}

	return summary, nil
}

func (r *restaurantRepository) GetMerchantPayoutHistory(ctx context.Context, merchantID uuid.UUID, statusFilter string, limit int) ([]models.MerchantPayout, error) {
	if limit <= 0 {
		limit = 50
	} else if limit > 100 {
		limit = 100
	}
	payouts := make([]models.MerchantPayout, 0)
	q := r.db.WithContext(ctx).Where("merchant_id = ?", merchantID)
	sf := strings.ToLower(strings.TrimSpace(statusFilter))
	if sf != "" && sf != "all" {
		q = q.Where("status = ?", sf)
	}
	err := q.Order("created_at DESC").Limit(limit).Find(&payouts).Error
	if payouts == nil {
		payouts = make([]models.MerchantPayout, 0)
	}
	return payouts, err
}

func (r *restaurantRepository) GetCommissionHistory(ctx context.Context, merchantID uuid.UUID, limit int) ([]MerchantCommissionEntry, error) {
	if limit <= 0 {
		limit = 50
	} else if limit > 100 {
		limit = 100
	}
	entries := make([]MerchantCommissionEntry, 0)
	err := r.db.WithContext(ctx).Raw(`
		SELECT l.id, l.merchant_id, l.order_id,
		       COALESCE(o.order_number, '') AS order_number,
		       COALESCE(o.status, '') AS order_status,
		       COALESCE(o.payment_method, '') AS payment_method,
		       l.order_total, l.commission_rate, l.commission_amt,
		       l.tax_on_commission, l.net_to_merchant, l.created_at
		FROM merchant_commission_ledger l
		LEFT JOIN orders o ON o.id = l.order_id
		WHERE l.merchant_id = ?
		ORDER BY l.created_at DESC
		LIMIT ?`, merchantID, limit).Scan(&entries).Error
	if entries == nil {
		entries = make([]MerchantCommissionEntry, 0)
	}
	return entries, err
}

// ── Inventory ───────────────────────────────────────────────────────

var (
	ErrInventoryProductNotFound = errors.New("product not found for this merchant")
	ErrInvalidStockRequest      = errors.New("invalid stock update request")
)

func (r *restaurantRepository) UpdateProductStockAtomic(ctx context.Context, merchantID uuid.UUID, req *UpdateStockRequest) (*UpdateStockResponse, error) {
	if req == nil || req.ProductID == uuid.Nil {
		return nil, fmt.Errorf("%w: product_id is required", ErrInvalidStockRequest)
	}

	reason := strings.ToLower(strings.TrimSpace(req.Reason))
	if reason == "" {
		reason = "manual"
	}
	switch reason {
	case "manual", "restock", "order", "return", "expiry":
	default:
		return nil, fmt.Errorf("%w: invalid reason %q", ErrInvalidStockRequest, req.Reason)
	}

	if req.SetQty != nil && *req.SetQty < 0 {
		return nil, fmt.Errorf("%w: set_qty must be >= 0", ErrInvalidStockRequest)
	}
	if req.TrackStock == nil && req.SetQty == nil && req.ChangeQty == 0 {
		return nil, fmt.Errorf("%w: change_qty must be non-zero when set_qty and track_stock are not provided", ErrInvalidStockRequest)
	}

	var result *UpdateStockResponse
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row struct {
			ID            uuid.UUID `gorm:"column:id"`
			StockQuantity int       `gorm:"column:stock_quantity"`
			TrackStock    bool      `gorm:"column:track_stock"`
			IsAvailable   bool      `gorm:"column:is_available"`
		}
		res := tx.Raw(`
			SELECT id,
			       COALESCE(stock_quantity, 0) AS stock_quantity,
			       COALESCE(track_stock, false) AS track_stock,
			       COALESCE(is_available, true) AS is_available
			FROM products
			WHERE id = ? AND merchant_id = ? AND deleted_at IS NULL
			FOR UPDATE`, req.ProductID, merchantID).Scan(&row)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 || row.ID == uuid.Nil {
			return ErrInventoryProductNotFound
		}

		oldQty := row.StockQuantity
		var newQty int
		var newTrack bool
		var newAvailable bool

		if req.TrackStock != nil && !*req.TrackStock {
			newTrack = false
			newAvailable = true
			if req.SetQty != nil {
				newQty = *req.SetQty
			} else if req.ChangeQty != 0 {
				newQty = oldQty + req.ChangeQty
				if newQty < 0 {
					newQty = 0
				}
			} else {
				newQty = oldQty
			}
		} else if req.SetQty != nil {
			newTrack = true
			newQty = *req.SetQty
			newAvailable = newQty > 0
		} else if req.TrackStock != nil && *req.TrackStock && req.ChangeQty == 0 {
			newTrack = true
			newQty = oldQty
			newAvailable = newQty > 0
		} else {
			newTrack = true
			newQty = oldQty + req.ChangeQty
			if newQty < 0 {
				newQty = 0
			}
			newAvailable = newQty > 0
		}

		delta := newQty - oldQty

		if err := tx.Exec(`
			UPDATE products
			SET track_stock = ?, stock_quantity = ?, is_available = ?, updated_at = NOW()
			WHERE id = ? AND merchant_id = ?`,
			newTrack, newQty, newAvailable, req.ProductID, merchantID,
		).Error; err != nil {
			return err
		}

		if delta != 0 || req.TrackStock != nil {
			logEntry := &models.MerchantStockLog{
				ProductID:  req.ProductID,
				MerchantID: merchantID,
				ChangeQty:  delta,
				Reason:     reason,
			}
			if trimmedNotes := strings.TrimSpace(req.Notes); trimmedNotes != "" {
				logEntry.Notes = &trimmedNotes
			}
			if err := tx.Create(logEntry).Error; err != nil {
				return err
			}
		}

		result = &UpdateStockResponse{
			ProductID:     req.ProductID,
			StockQuantity: newQty,
			TrackStock:    newTrack,
			IsAvailable:   newAvailable,
			ChangeQty:     delta,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *restaurantRepository) GetStockAlerts(ctx context.Context, merchantID uuid.UUID) ([]StockAlert, error) {
	alerts := make([]StockAlert, 0)
	defaultThreshold := productSettingInt(ctx, r.db, "default_low_stock_alert", 5)
	err := r.db.WithContext(ctx).Raw(`
		SELECT p.id AS product_id, p.name AS product_name,
		       COALESCE(p.stock_quantity, 0) AS current_stock,
		       COALESCE(m.low_stock_threshold, ?) AS threshold,
		       CASE WHEN COALESCE(p.stock_quantity, 0) <= 0 THEN true ELSE false END AS is_out_of_stock
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id
		WHERE p.merchant_id = ? AND p.status = 'active' AND p.track_stock = true AND p.deleted_at IS NULL
		  AND COALESCE(p.stock_quantity, 0) <= COALESCE(m.low_stock_threshold, ?)
		ORDER BY COALESCE(p.stock_quantity, 0) ASC, p.name ASC`, defaultThreshold, merchantID, defaultThreshold).Scan(&alerts).Error
	if err != nil {
		return nil, err
	}
	if alerts == nil {
		alerts = make([]StockAlert, 0)
	}
	return alerts, nil
}

func (r *restaurantRepository) GetStockLogs(ctx context.Context, merchantID, productID uuid.UUID, limit int) ([]models.MerchantStockLog, error) {
	var count int64
	if err := r.db.WithContext(ctx).Raw(
		`SELECT COUNT(*) FROM products WHERE id = ? AND merchant_id = ? AND deleted_at IS NULL`,
		productID, merchantID,
	).Scan(&count).Error; err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, ErrInventoryProductNotFound
	}

	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}

	logs := make([]models.MerchantStockLog, 0)
	err := r.db.WithContext(ctx).
		Where("product_id = ? AND merchant_id = ?", productID, merchantID).
		Order("created_at DESC").
		Limit(limit).
		Find(&logs).Error
	if err != nil {
		return nil, err
	}
	if logs == nil {
		logs = make([]models.MerchantStockLog, 0)
	}
	return logs, nil
}

func (r *restaurantRepository) GetInventoryOverview(ctx context.Context, merchantID uuid.UUID) (*InventoryOverviewResponse, error) {
	threshold := productSettingInt(ctx, r.db, "default_low_stock_alert", 5)
	var mRow struct {
		LowStockThreshold int `gorm:"column:low_stock_threshold"`
	}
	if err := r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(low_stock_threshold, ?) AS low_stock_threshold
		FROM merchants
		WHERE id = ?`, threshold, merchantID).Scan(&mRow).Error; err != nil {
		return nil, err
	}
	if mRow.LowStockThreshold > 0 {
		threshold = mRow.LowStockThreshold
	}

	items := make([]InventoryItem, 0)
	if err := r.db.WithContext(ctx).Raw(`
		SELECT p.id, p.name, COALESCE(p.name_bn, '') AS name_bn,
		       COALESCE(c.name, 'Uncategorized') AS category_name,
		       COALESCE(c.name_bn, '') AS category_name_bn,
		       p.price, COALESCE(p.stock_quantity, 0) AS stock_quantity,
		       COALESCE(p.track_stock, false) AS track_stock,
		       COALESCE(p.is_available, true) AS is_available,
		       p.updated_at
		FROM products p
		LEFT JOIN product_categories c ON c.id = p.category_id
		WHERE p.merchant_id = ? AND p.status = 'active' AND p.deleted_at IS NULL
		ORDER BY COALESCE(p.track_stock, false) DESC, COALESCE(p.stock_quantity, 0) ASC, p.name ASC`,
		merchantID,
	).Scan(&items).Error; err != nil {
		return nil, err
	}
	if items == nil {
		items = make([]InventoryItem, 0)
	}

	alerts := make([]StockAlert, 0)
	summary := InventorySummary{
		TotalProducts: len(items),
	}
	for _, it := range items {
		if it.TrackStock {
			summary.TrackedCount++
			summary.TotalUnits += it.StockQuantity
			if it.StockQuantity > 0 && it.StockQuantity <= threshold {
				summary.LowStockCount++
			}
			if it.StockQuantity <= threshold {
				alerts = append(alerts, StockAlert{
					ProductID:    it.ID,
					ProductName:  it.Name,
					CurrentStock: it.StockQuantity,
					Threshold:    threshold,
					IsOutOfStock: it.StockQuantity <= 0,
				})
			}
		}
		if (it.TrackStock && it.StockQuantity <= 0) || !it.IsAvailable {
			summary.OutOfStockCount++
		}
	}

	return &InventoryOverviewResponse{
		Items:             items,
		Alerts:            alerts,
		LowStockThreshold: threshold,
		Summary:           summary,
	}, nil
}

func (r *restaurantRepository) UpdateLowStockThreshold(ctx context.Context, merchantID uuid.UUID, threshold int) error {
	return r.db.WithContext(ctx).Exec(`
		UPDATE merchants
		SET low_stock_threshold = ?, updated_at = NOW()
		WHERE id = ?`, threshold, merchantID,
	).Error
}

// ── KDS ─────────────────────────────────────────────────────────────

func (r *restaurantRepository) GetKDSOrders(ctx context.Context, merchantID uuid.UUID) ([]KDSOrder, error) {
	now := time.Now().UTC()
	var orders []struct {
		ID            uuid.UUID  `gorm:"column:id"`
		OrderNumber   string     `gorm:"column:order_number"`
		Status        string     `gorm:"column:status"`
		PrepTimeMin   int        `gorm:"column:prep_time_min"`
		DriverID      *uuid.UUID `gorm:"column:driver_id"`
		TotalAmount   int64      `gorm:"column:total_amount"`
		PaymentMethod string     `gorm:"column:payment_method"`
		PaymentStatus string     `gorm:"column:payment_status"`
		DeliveryNote  string     `gorm:"column:delivery_note"`
		HandoverPIN   string     `gorm:"column:handover_pin"`
		CreatedAt     time.Time  `gorm:"column:created_at"`
		OrderType     string     `gorm:"column:order_type"`
		ScheduledAt   *time.Time `gorm:"column:scheduled_at"`
	}

	// Newest 150 tickets, returned oldest-first with a stable tie-break so cards never reshuffle.
	err := r.db.WithContext(ctx).Raw(`
		SELECT * FROM (
		SELECT
			id,
			order_number,
			status,
			COALESCE(estimated_prep_time, 20) AS prep_time_min,
			driver_id,
			total_amount,
			COALESCE(payment_method, '') AS payment_method,
			COALESCE(payment_status, 'pending') AS payment_status,
			COALESCE(delivery_note, '') AS delivery_note,
			COALESCE(metadata->>'handover_pin', '') AS handover_pin,
			created_at,
			COALESCE(order_type, 'delivery') AS order_type,
			scheduled_at
		FROM orders
		WHERE merchant_id = ?
		  AND (
		      status IN ('pending', 'confirmed', 'preparing', 'ready', 'picked_up', 'on_the_way')
		      OR (status IN ('delivered', 'cancelled') AND created_at >= ?)
		  )
		ORDER BY created_at DESC, id DESC
		LIMIT 150) t
		ORDER BY created_at ASC, id ASC`, merchantID, now.Add(-24*time.Hour)).Scan(&orders).Error
	if err != nil {
		return nil, err
	}
	autoCancelMin := restoFixAutoCancelMinutes(ctx, r.db)

	var mLat, mLng *float64
	{
		var mp struct {
			Lat *float64 `gorm:"column:lat"`
			Lng *float64 `gorm:"column:lng"`
		}
		if err := r.db.WithContext(ctx).Raw(`
			SELECT ST_Y(location::geometry) AS lat, ST_X(location::geometry) AS lng
			FROM merchants WHERE id = ? AND location IS NOT NULL`, merchantID).Scan(&mp).Error; err == nil &&
			mp.Lat != nil && mp.Lng != nil && (*mp.Lat != 0 || *mp.Lng != 0) {
			mLat, mLng = mp.Lat, mp.Lng
		}
	}

	type riderPos struct {
		ID  uuid.UUID  `gorm:"column:id"`
		Lat float64    `gorm:"column:lat"`
		Lng float64    `gorm:"column:lng"`
		At  *time.Time `gorm:"column:at"`
	}
	riderPositions := map[uuid.UUID]riderPos{}
	{
		var driverIDs []uuid.UUID
		seen := map[uuid.UUID]struct{}{}
		for _, o := range orders {
			if o.DriverID == nil {
				continue
			}
			if _, ok := seen[*o.DriverID]; !ok {
				seen[*o.DriverID] = struct{}{}
				driverIDs = append(driverIDs, *o.DriverID)
			}
		}
		if len(driverIDs) > 0 {
			var rows []riderPos
			if err := r.db.WithContext(ctx).Raw(`
				SELECT id, ST_Y(current_location::geometry) AS lat, ST_X(current_location::geometry) AS lng,
					last_location_update AS at
				FROM drivers WHERE id IN ? AND current_location IS NOT NULL`, driverIDs).Scan(&rows).Error; err == nil {
				for _, p := range rows {
					if p.Lat != 0 || p.Lng != 0 {
						riderPositions[p.ID] = p
					}
				}
			}
		}
	}

	kdsOrders := make([]KDSOrder, 0, len(orders))
	for _, o := range orders {
		elapsed := int(now.Sub(o.CreatedAt).Seconds())
		if elapsed < 0 {
			elapsed = 0
		}
		kds := KDSOrder{
			OrderID:       o.ID,
			OrderNumber:   o.OrderNumber,
			Status:        o.Status,
			Items:         make([]KDSItem, 0),
			PrepTimeMin:   o.PrepTimeMin,
			ElapsedSec:    elapsed,
			HandoverPIN:   o.HandoverPIN,
			DeliveryNotes: o.DeliveryNote,
			DriverID:      o.DriverID,
			GrandTotal:    float64(o.TotalAmount) / 100.0,
			PaymentMethod: o.PaymentMethod,
			PaymentStatus: o.PaymentStatus,
			CreatedAt:     o.CreatedAt,
			OrderType:     o.OrderType,
			RequiresRider: restoFixRequiresRider(o.OrderType),
			AutoCancelAt:  restoFixAutoCancelAt(o.Status, o.CreatedAt, o.ScheduledAt, autoCancelMin),
			MerchantLat:   mLat,
			MerchantLng:   mLng,
		}
		if o.DriverID != nil {
			if p, ok := riderPositions[*o.DriverID]; ok {
				lat, lng := p.Lat, p.Lng
				kds.RiderLat, kds.RiderLng = &lat, &lng
				if p.At != nil {
					s := p.At.UTC().Format(time.RFC3339)
					kds.RiderLocationAt = &s
				}
			}
		}

		var items []struct {
			Name   string `gorm:"column:item_name"`
			Qty    int    `gorm:"column:quantity"`
			Notes  string `gorm:"column:special_instructions"`
			Addons string `gorm:"column:addons_text"`
		}
		r.db.WithContext(ctx).Raw(`
			SELECT
				product_name AS item_name,
				quantity,
				COALESCE(special_instructions, '') AS special_instructions,
				COALESCE(
					(
						SELECT string_agg(elem->>'addon_name', ', ')
						FROM jsonb_array_elements(COALESCE(selected_addons, '[]'::jsonb)) elem
						WHERE elem->>'addon_name' IS NOT NULL
					),
					''
				) AS addons_text
			FROM order_items
			WHERE order_id = ?`, o.ID).Scan(&items)

		for _, it := range items {
			kds.Items = append(kds.Items, KDSItem{
				Name:     it.Name,
				Quantity: it.Qty,
				Notes:    it.Notes,
				Addons:   it.Addons,
			})
		}
		kdsOrders = append(kdsOrders, kds)
	}

	return kdsOrders, nil
}

// ── Staff ───────────────────────────────────────────────────────────

func (r *restaurantRepository) AddStaff(ctx context.Context, staff *models.MerchantStaff) error {
	return r.db.WithContext(ctx).Create(staff).Error
}

func (r *restaurantRepository) GetStaffByMerchant(ctx context.Context, merchantID uuid.UUID) ([]models.MerchantStaff, error) {
	var staff []models.MerchantStaff
	err := r.db.WithContext(ctx).Preload("User").
		Where("merchant_id = ?", merchantID).
		Order("created_at ASC").Find(&staff).Error
	return staff, err
}

func (r *restaurantRepository) UpdateStaff(ctx context.Context, staffID uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Model(&models.MerchantStaff{}).Where("id = ?", staffID).Updates(updates).Error
}

func (r *restaurantRepository) RemoveStaff(ctx context.Context, staffID uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.MerchantStaff{}, "id = ?", staffID).Error
}

// ── Promotions ──────────────────────────────────────────────────────

func (r *restaurantRepository) CreatePromotion(ctx context.Context, promo *models.MerchantPromotion) error {
	return r.db.WithContext(ctx).Create(promo).Error
}

func (r *restaurantRepository) GetPromotionsByMerchant(ctx context.Context, merchantID uuid.UUID) ([]models.MerchantPromotion, error) {
	var promos []models.MerchantPromotion
	err := r.db.WithContext(ctx).Where("merchant_id = ?", merchantID).
		Order("created_at DESC").Find(&promos).Error
	return promos, err
}

func (r *restaurantRepository) UpdatePromotion(ctx context.Context, promoID uuid.UUID, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&models.MerchantPromotion{}).Where("id = ?", promoID).Updates(updates).Error
}

func (r *restaurantRepository) DeletePromotion(ctx context.Context, promoID uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.MerchantPromotion{}, "id = ?", promoID).Error
}

// ── Reviews ─────────────────────────────────────────────────────────

func (r *restaurantRepository) GetMerchantReviews(ctx context.Context, merchantID uuid.UUID, limit, offset int) ([]ReviewWithResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	var reviews []ReviewWithResponse
	err := r.db.WithContext(ctx).Raw(`
		SELECT r.id AS review_id, COALESCE(u.full_name, 'Anonymous') AS user_name,
		       r.rating::float AS rating, COALESCE(r.comment, '') AS comment, r.created_at,
		       mrr.response_text, mrr.created_at AS responded_at
		FROM reviews r
		LEFT JOIN users u ON u.id = r.user_id
		LEFT JOIN merchant_review_responses mrr ON mrr.review_id = r.id
		WHERE r.merchant_id = ?
		ORDER BY r.created_at DESC
		LIMIT ? OFFSET ?`, merchantID, limit, offset).Scan(&reviews).Error
	return reviews, err
}

func (r *restaurantRepository) CreateReviewResponse(ctx context.Context, resp *models.MerchantReviewResponse) error {
	return r.db.WithContext(ctx).Create(resp).Error
}

func (r *restaurantRepository) UpdateReviewResponse(ctx context.Context, reviewID uuid.UUID, text string) error {
	return r.db.WithContext(ctx).Model(&models.MerchantReviewResponse{}).
		Where("review_id = ?", reviewID).
		Updates(map[string]interface{}{
			"response_text": text,
			"updated_at":    time.Now().UTC(),
		}).Error
}

// ── Categories ──────────────────────────────────────────────────────

func (r *restaurantRepository) CreateCategory(ctx context.Context, cat *models.ProductCategory) error {
	return r.db.WithContext(ctx).Create(cat).Error
}

func (r *restaurantRepository) UpdateCategory(ctx context.Context, merchantID, catID uuid.UUID, updates map[string]interface{}) error {
	res := r.db.WithContext(ctx).Model(&models.ProductCategory{}).
		Where("id = ? AND merchant_id = ?", catID, merchantID).
		Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *restaurantRepository) DeleteCategory(ctx context.Context, merchantID, catID uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cat models.ProductCategory
		if err := tx.Where("id = ? AND merchant_id = ?", catID, merchantID).First(&cat).Error; err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE products SET category_id = NULL, updated_at = now() WHERE category_id = ? AND merchant_id = ?`, catID, merchantID).Error; err != nil {
			return err
		}
		return tx.Delete(&models.ProductCategory{}, "id = ? AND merchant_id = ?", catID, merchantID).Error
	})
}
