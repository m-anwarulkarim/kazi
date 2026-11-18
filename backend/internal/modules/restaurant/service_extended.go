package restaurant

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

// ── Onboarding ──────────────────────────────────────────────────────

func (s *restaurantService) SubmitMerchantOnboarding(ctx context.Context, userID uuid.UUID, req *SubmitMerchantOnboardingRequest) (*models.MerchantOnboardingApplication, error) {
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

	if req.Action == "approve" {
		return s.repo.ApproveMerchantOnboarding(ctx, appID, reviewerID)
	}

	return s.repo.UpdateMerchantOnboarding(ctx, appID, map[string]interface{}{
		"status":           models.MerchantOnboardingRejected,
		"reviewer_id":      reviewerID,
		"rejection_reason": req.Reason,
		"reviewed_at":      time.Now().UTC(),
	})
}

// ── Analytics ───────────────────────────────────────────────────────

func (s *restaurantService) GetMerchantAnalytics(ctx context.Context, merchantID uuid.UUID) (*AnalyticsSummary, error) {
	return s.repo.GetAnalyticsSummary(ctx, merchantID)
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

func (s *restaurantService) RequestPayout(ctx context.Context, merchantID uuid.UUID, req *RequestPayoutRequest) (*models.MerchantPayout, error) {
	summary, err := s.repo.GetPayoutSummary(ctx, merchantID)
	if err != nil {
		return nil, err
	}
	if req.Amount > summary.AvailableBalance {
		return nil, fmt.Errorf("insufficient balance: available ৳%.2f", float64(summary.AvailableBalance)/100)
	}

	fee := int64(0)
	if req.Method == "bkash" || req.Method == "nagad" {
		fee = int64(float64(req.Amount) * 0.015)
	}

	payout := &models.MerchantPayout{
		MerchantID:    merchantID,
		Amount:        req.Amount,
		Fee:           fee,
		NetAmount:     req.Amount - fee,
		Method:        req.Method,
		AccountNumber: &req.AccountNumber,
		Status:        models.PayoutStatusPending,
	}
	if req.AccountName != "" {
		payout.AccountName = &req.AccountName
	}

	if err := s.repo.CreateMerchantPayout(ctx, payout); err != nil {
		return nil, err
	}
	return payout, nil
}

func (s *restaurantService) GetMerchantPayoutSummary(ctx context.Context, merchantID uuid.UUID) (*PayoutSummary, error) {
	return s.repo.GetPayoutSummary(ctx, merchantID)
}

func (s *restaurantService) GetMerchantPayoutHistory(ctx context.Context, merchantID uuid.UUID, limit int) ([]models.MerchantPayout, error) {
	return s.repo.GetMerchantPayoutHistory(ctx, merchantID, limit)
}

func (s *restaurantService) GetMerchantCommissionHistory(ctx context.Context, merchantID uuid.UUID, limit int) ([]models.MerchantCommissionLedger, error) {
	return s.repo.GetCommissionHistory(ctx, merchantID, limit)
}

// ── Inventory ───────────────────────────────────────────────────────

func (s *restaurantService) UpdateStock(ctx context.Context, merchantID uuid.UUID, req *UpdateStockRequest) error {
	if err := s.repo.UpdateProductStock(ctx, req.ProductID, req.ChangeQty); err != nil {
		return err
	}
	log := &models.MerchantStockLog{
		ProductID:  req.ProductID,
		MerchantID: merchantID,
		ChangeQty:  req.ChangeQty,
		Reason:     req.Reason,
	}
	if req.Notes != "" {
		log.Notes = &req.Notes
	}
	if err := s.repo.CreateStockLog(ctx, log); err != nil {
		return err
	}
	s.invalidateMenuCache(ctx, merchantID)
	return nil
}

func (s *restaurantService) GetStockAlerts(ctx context.Context, merchantID uuid.UUID) ([]StockAlert, error) {
	return s.repo.GetStockAlerts(ctx, merchantID)
}

func (s *restaurantService) GetStockLogs(ctx context.Context, productID uuid.UUID, limit int) ([]models.MerchantStockLog, error) {
	return s.repo.GetStockLogs(ctx, productID, limit)
}

// ── KDS ─────────────────────────────────────────────────────────────

func (s *restaurantService) GetKDSOrders(ctx context.Context, merchantID uuid.UUID) ([]KDSOrder, error) {
	return s.repo.GetKDSOrders(ctx, merchantID)
}

func (s *restaurantService) UpdateOrderPrepTime(ctx context.Context, orderID uuid.UUID, prepMin int) error {
	return s.db.WithContext(ctx).Exec(
		`UPDATE orders SET estimated_prep_time = ?, updated_at = now() WHERE id = ?`, prepMin, orderID,
	).Error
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

func (s *restaurantService) UpdateMerchantCategory(ctx context.Context, catID uuid.UUID, req *UpdateCategoryRequest) error {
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
	return s.repo.UpdateCategory(ctx, catID, updates)
}

func (s *restaurantService) DeleteMerchantCategory(ctx context.Context, catID uuid.UUID) error {
	return s.repo.DeleteCategory(ctx, catID)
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
