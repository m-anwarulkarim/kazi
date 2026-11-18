package restaurant

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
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

	now := time.Now().UTC()
	if err := tx.Model(&app).Updates(map[string]interface{}{
		"status":      models.MerchantOnboardingApproved,
		"reviewer_id": reviewerID,
		"reviewed_at": now,
		"updated_at":  now,
	}).Error; err != nil {
		tx.Rollback()
		return err
	}

	merchant := models.Merchant{
		UserID:       app.UserID,
		BusinessName: app.BusinessName,
		Slug:         fmt.Sprintf("%s-%s", app.BusinessType, uuid.New().String()[:8]),
		BusinessType: &app.BusinessType,
		TaxID:        app.TINNumber,
		Status:       "active",
		IsVerified:   true,
	}
	if app.BankAccount != nil {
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

	return tx.Commit().Error
}

// ── Analytics ───────────────────────────────────────────────────────

func (r *restaurantRepository) GetAnalyticsSummary(ctx context.Context, merchantID uuid.UUID) (*AnalyticsSummary, error) {
	now := time.Now().UTC()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	weekStart := todayStart.AddDate(0, 0, -int(todayStart.Weekday()))
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)

	summary := &AnalyticsSummary{}

	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("merchant_id = ? AND created_at >= ?", merchantID, todayStart).
		Select("COUNT(*) as today_orders, COALESCE(SUM(total_amount), 0) as today_revenue").
		Row().Scan(&summary.TodayOrders, &summary.TodayRevenue)
	if summary.TodayOrders > 0 {
		summary.TodayAvgOrder = summary.TodayRevenue / int64(summary.TodayOrders)
	}

	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("merchant_id = ? AND created_at >= ?", merchantID, weekStart).
		Select("COUNT(*) as week_orders, COALESCE(SUM(total_amount), 0) as week_revenue").
		Row().Scan(&summary.WeekOrders, &summary.WeekRevenue)

	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("merchant_id = ? AND created_at >= ?", merchantID, monthStart).
		Select("COUNT(*) as month_orders, COALESCE(SUM(total_amount), 0) as month_revenue").
		Row().Scan(&summary.MonthOrders, &summary.MonthRevenue)

	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("merchant_id = ?", merchantID).
		Select("COUNT(*) as total_orders, COALESCE(SUM(total_amount), 0) as total_revenue").
		Row().Scan(&summary.TotalOrders, &summary.TotalRevenue)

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
		SELECT TO_CHAR(created_at::date, 'YYYY-MM-DD') AS date,
		       COALESCE(SUM(total_amount), 0) AS revenue,
		       COUNT(*) AS orders
		FROM orders
		WHERE merchant_id = ? AND created_at >= ? AND status = 'delivered'
		GROUP BY created_at::date
		ORDER BY date ASC`, merchantID, since).Scan(&points).Error
	return points, err
}

func (r *restaurantRepository) GetPeakHours(ctx context.Context, merchantID uuid.UUID, days int) ([]PeakHourData, error) {
	since := time.Now().UTC().AddDate(0, 0, -days)
	var hours []PeakHourData
	err := r.db.WithContext(ctx).Raw(`
		SELECT EXTRACT(HOUR FROM created_at AT TIME ZONE 'Asia/Dhaka') AS hour,
		       COUNT(*) AS order_count
		FROM orders
		WHERE merchant_id = ? AND created_at >= ?
		GROUP BY hour
		ORDER BY hour`, merchantID, since).Scan(&hours).Error
	return hours, err
}

// ── Payouts ─────────────────────────────────────────────────────────

func (r *restaurantRepository) CreateMerchantPayout(ctx context.Context, p *models.MerchantPayout) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *restaurantRepository) GetPayoutSummary(ctx context.Context, merchantID uuid.UUID) (*PayoutSummary, error) {
	summary := &PayoutSummary{}
	monthStart := time.Date(time.Now().Year(), time.Now().Month(), 1, 0, 0, 0, 0, time.UTC)

	// This month stats
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("merchant_id = ? AND status = 'delivered' AND created_at >= ?", merchantID, monthStart).
		Select("COALESCE(SUM(total_amount), 0)").Row().Scan(&summary.ThisMonthRevenue)

	r.db.WithContext(ctx).Model(&models.MerchantCommissionLedger{}).
		Where("merchant_id = ? AND created_at >= ?", merchantID, monthStart).
		Select("COALESCE(SUM(commission_amt), 0)").Row().Scan(&summary.ThisMonthCommission)

	// Payout stats
	r.db.WithContext(ctx).Model(&models.MerchantPayout{}).
		Where("merchant_id = ? AND status = 'pending'", merchantID).
		Select("COALESCE(SUM(net_amount), 0)").Row().Scan(&summary.PendingPayouts)

	r.db.WithContext(ctx).Model(&models.MerchantPayout{}).
		Where("merchant_id = ? AND status = 'completed'", merchantID).
		Select("COALESCE(SUM(net_amount), 0)").Row().Scan(&summary.TotalPaidOut)

	// Lifetime net earnings for accurate available balance
	var lifetimeRevenue int64
	var lifetimeCommission int64
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("merchant_id = ? AND status = 'delivered'", merchantID).
		Select("COALESCE(SUM(total_amount), 0)").Row().Scan(&lifetimeRevenue)

	r.db.WithContext(ctx).Model(&models.MerchantCommissionLedger{}).
		Where("merchant_id = ?", merchantID).
		Select("COALESCE(SUM(commission_amt), 0)").Row().Scan(&lifetimeCommission)

	lifetimeNet := lifetimeRevenue - lifetimeCommission
	avail := lifetimeNet - summary.TotalPaidOut - summary.PendingPayouts
	if avail < 0 {
		avail = 0
	}
	summary.AvailableBalance = avail

	return summary, nil
}

func (r *restaurantRepository) GetMerchantPayoutHistory(ctx context.Context, merchantID uuid.UUID, limit int) ([]models.MerchantPayout, error) {
	if limit <= 0 {
		limit = 20
	}
	var payouts []models.MerchantPayout
	err := r.db.WithContext(ctx).Where("merchant_id = ?", merchantID).
		Order("created_at DESC").Limit(limit).Find(&payouts).Error
	return payouts, err
}

func (r *restaurantRepository) GetCommissionHistory(ctx context.Context, merchantID uuid.UUID, limit int) ([]models.MerchantCommissionLedger, error) {
	if limit <= 0 {
		limit = 20
	}
	var entries []models.MerchantCommissionLedger
	err := r.db.WithContext(ctx).Where("merchant_id = ?", merchantID).
		Order("created_at DESC").Limit(limit).Find(&entries).Error
	return entries, err
}

// ── Inventory ───────────────────────────────────────────────────────

func (r *restaurantRepository) UpdateProductStock(ctx context.Context, productID uuid.UUID, changeQty int) error {
	return r.db.WithContext(ctx).Exec(`
		UPDATE products SET
		       track_stock = true,
		       stock_quantity = GREATEST(0, COALESCE(stock_quantity, 0) + ?),
		       is_available = CASE
		           WHEN GREATEST(0, COALESCE(stock_quantity, 0) + ?) <= 0 THEN false
		           ELSE true
		       END,
		       updated_at = now()
		WHERE id = ?`, changeQty, changeQty, productID).Error
}

func (r *restaurantRepository) CreateStockLog(ctx context.Context, log *models.MerchantStockLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *restaurantRepository) GetStockAlerts(ctx context.Context, merchantID uuid.UUID) ([]StockAlert, error) {
	var alerts []StockAlert
	err := r.db.WithContext(ctx).Raw(`
		SELECT p.id AS product_id, p.name AS product_name,
		       COALESCE(p.stock_quantity, 0) AS current_stock,
		       COALESCE(m.low_stock_threshold, 5) AS threshold,
		       CASE WHEN COALESCE(p.stock_quantity, 0) <= 0 THEN true ELSE false END AS is_out_of_stock
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id
		WHERE p.merchant_id = ? AND p.track_stock = true AND p.deleted_at IS NULL
		  AND COALESCE(p.stock_quantity, 0) <= COALESCE(m.low_stock_threshold, 5)
		ORDER BY p.stock_quantity ASC`, merchantID).Scan(&alerts).Error
	return alerts, err
}

func (r *restaurantRepository) GetStockLogs(ctx context.Context, productID uuid.UUID, limit int) ([]models.MerchantStockLog, error) {
	if limit <= 0 {
		limit = 20
	}
	var logs []models.MerchantStockLog
	err := r.db.WithContext(ctx).Where("product_id = ?", productID).
		Order("created_at DESC").Limit(limit).Find(&logs).Error
	return logs, err
}

// ── KDS ─────────────────────────────────────────────────────────────

func (r *restaurantRepository) GetKDSOrders(ctx context.Context, merchantID uuid.UUID) ([]KDSOrder, error) {
	now := time.Now().UTC()
	var orders []struct {
		ID          uuid.UUID `gorm:"column:id"`
		OrderNumber string    `gorm:"column:order_number"`
		Status      string    `gorm:"column:status"`
		PrepTimeMin int       `gorm:"column:prep_time_min"`
		CreatedAt   time.Time `gorm:"column:created_at"`
	}

	err := r.db.WithContext(ctx).Raw(`
		SELECT id, order_number, status, COALESCE(estimated_prep_time, 20) AS prep_time_min, created_at
		FROM orders
		WHERE merchant_id = ? AND status IN ('placed', 'confirmed', 'preparing', 'ready')
		  AND created_at >= ?
		ORDER BY created_at ASC`, merchantID, now.Add(-7*24*time.Hour)).Scan(&orders).Error
	if err != nil {
		return nil, err
	}

	kdsOrders := make([]KDSOrder, 0, len(orders))
	for _, o := range orders {
		elapsed := int(now.Sub(o.CreatedAt).Seconds())
		kds := KDSOrder{
			OrderID:     o.ID,
			OrderNumber: o.OrderNumber,
			Status:      o.Status,
			Items:       make([]KDSItem, 0),
			ElapsedSec:  elapsed,
			PrepTimeMin: o.PrepTimeMin,
			CreatedAt:   o.CreatedAt,
		}

		var items []struct {
			Name     string `gorm:"column:item_name"`
			Quantity int    `gorm:"column:quantity"`
			Notes    string `gorm:"column:special_instructions"`
		}
		r.db.WithContext(ctx).Raw(`
			SELECT product_name AS item_name, quantity, COALESCE(special_instructions, '') AS special_instructions
			FROM order_items WHERE order_id = ?`, o.ID).Scan(&items)

		for _, it := range items {
			kds.Items = append(kds.Items, KDSItem{
				Name:     it.Name,
				Quantity: it.Quantity,
				Notes:    it.Notes,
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

func (r *restaurantRepository) UpdateCategory(ctx context.Context, catID uuid.UUID, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&models.ProductCategory{}).Where("id = ?", catID).Updates(updates).Error
}

func (r *restaurantRepository) DeleteCategory(ctx context.Context, catID uuid.UUID) error {
	if err := r.db.WithContext(ctx).Exec(`UPDATE products SET category_id = NULL WHERE category_id = ?`, catID).Error; err != nil {
		return err
	}
	return r.db.WithContext(ctx).Delete(&models.ProductCategory{}, "id = ?", catID).Error
}
