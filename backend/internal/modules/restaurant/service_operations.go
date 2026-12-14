// service_operations.go handles merchant inventory, KDS prep times, staff roles, promotions, reviews, category trees, and store hours.
package restaurant

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/localize"
	"gorm.io/gorm"
)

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
	if prepMin < 1 || prepMin > 240 {
		return restoFixUserErrCode(http.StatusBadRequest, "invalid_prep_time", "Prep time must be between 1 and 240 minutes")
	}
	res := s.db.WithContext(ctx).Exec(
		`UPDATE orders SET estimated_prep_time = ?, updated_at = now()
		 WHERE id = ? AND merchant_id = ? AND status NOT IN ('delivered', 'cancelled', 'refunded')`,
		prepMin, orderID, merchantID,
	)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return restoFixUserErr("Order not found for this restaurant, or it is already finished")
	}
	return nil
}

// ── Staff ───────────────────────────────────────────────────────────

func generateSecureInviteToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (s *restaurantService) isStoreOwner(ctx context.Context, merchantID, userID uuid.UUID) bool {
	if merchantID == uuid.Nil || userID == uuid.Nil {
		return false
	}
	var count int64
	_ = s.db.WithContext(ctx).Raw(
		`SELECT COUNT(*) FROM merchants WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		merchantID, userID,
	).Scan(&count)
	return count > 0
}

func (s *restaurantService) ensureMerchantRoleActive(ctx context.Context, userID uuid.UUID) {
	if userID == uuid.Nil {
		return
	}
	_ = s.db.WithContext(ctx).Exec(
		`INSERT INTO user_active_roles (user_id, role, is_active, approved_at)
		 VALUES (?, 'merchant', true, now())
		 ON CONFLICT (user_id, role) DO UPDATE SET is_active = true, approved_at = COALESCE(user_active_roles.approved_at, now())`,
		userID,
	).Error
}

func (s *restaurantService) AddStaff(ctx context.Context, actor *MerchantAccess, actorUserID uuid.UUID, req *AddStaffRequest) (*models.MerchantStaff, string, error) {
	if actor == nil || !actor.HasPermission("staff.create") {
		return nil, "", restoFixUserErrCode(http.StatusForbidden, "forbidden", "You do not have permission to add staff")
	}
	if !actor.IsOwner() && !middleware.IsPermissionSubset(actor.Permissions, req.Permissions) {
		return nil, "", restoFixUserErrCode(http.StatusForbidden, "privilege_escalation", "Cannot grant permissions you do not hold yourself")
	}

	identifier := strings.TrimSpace(req.UserID)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	phone := strings.TrimSpace(req.Phone)
	if identifier == "" {
		if email != "" {
			identifier = email
		} else if phone != "" {
			identifier = phone
		}
	}
	if identifier == "" {
		return nil, "", restoFixUserErrCode(http.StatusBadRequest, "missing_identifier", "Provide a registered user ID, email, or phone number")
	}

	var foundUser *models.User
	if parsed, err := uuid.Parse(identifier); err == nil {
		var u models.User
		if err := s.db.WithContext(ctx).Select("id, email, phone").First(&u, "id = ? AND deleted_at IS NULL", parsed).Error; err == nil {
			foundUser = &u
		} else {
			return nil, "", restoFixUserErrCode(http.StatusNotFound, "user_not_found", "User not found")
		}
	} else {
		var u models.User
		cleanPhone := strings.TrimPrefix(identifier, "+88")
		if err := s.db.WithContext(ctx).Select("id, email, phone").
			Where("deleted_at IS NULL AND (LOWER(email) = LOWER(?) OR phone = ? OR phone = ? OR phone = ?)", identifier, identifier, cleanPhone, "+88"+cleanPhone).
			First(&u).Error; err == nil {
			foundUser = &u
		}
	}

	permsJSON, _ := json.Marshal(req.Permissions)
	now := time.Now().UTC()

	// Registered user found -> activate immediately (or suspended if explicitly requested)
	if foundUser != nil {
		if s.isStoreOwner(ctx, actor.MerchantID, foundUser.ID) {
			return nil, "", restoFixUserErrCode(http.StatusBadRequest, "cannot_add_owner", "The store owner already has full access")
		}
		status := "active"
		isActive := true
		if strings.EqualFold(req.Status, "suspended") {
			status = "suspended"
			isActive = false
		}
		uid := foundUser.ID
		staff := &models.MerchantStaff{
			MerchantID:  actor.MerchantID,
			UserID:      &uid,
			Role:        strings.ToLower(strings.TrimSpace(req.Role)),
			Permissions: permsJSON,
			IsActive:    isActive,
			Status:      status,
			InvitedBy:   &actorUserID,
			AcceptedAt:  &now,
		}
		if err := s.repo.AddStaff(ctx, staff); err != nil {
			return nil, "", err
		}
		if isActive {
			s.ensureMerchantRoleActive(ctx, uid)
		}
		return staff, "", nil
	}

	// Unregistered email/phone -> create pending invitation with crypto-safe token
	if email == "" && strings.Contains(identifier, "@") {
		email = strings.ToLower(identifier)
	}
	if phone == "" && !strings.Contains(identifier, "@") {
		phone = identifier
	}
	if email == "" && phone == "" {
		return nil, "", restoFixUserErrCode(http.StatusBadRequest, "invalid_invite", "Provide a valid email or phone to send an invitation")
	}

	token, err := generateSecureInviteToken()
	if err != nil {
		return nil, "", fmt.Errorf("generate invite token: %w", err)
	}
	expiresAt := now.Add(7 * 24 * time.Hour)
	var emailPtr, phonePtr *string
	if email != "" {
		emailPtr = &email
	}
	if phone != "" {
		phonePtr = &phone
	}
	staff := &models.MerchantStaff{
		MerchantID:      actor.MerchantID,
		UserID:          nil,
		Role:            strings.ToLower(strings.TrimSpace(req.Role)),
		Permissions:     permsJSON,
		IsActive:        false,
		Status:          "invited",
		InvitedBy:       &actorUserID,
		InvitedEmail:    emailPtr,
		InvitedPhone:    phonePtr,
		InviteToken:     &token,
		InviteExpiresAt: &expiresAt,
	}
	if err := s.repo.AddStaff(ctx, staff); err != nil {
		return nil, "", err
	}
	return staff, token, nil
}

func (s *restaurantService) GetStaff(ctx context.Context, merchantID uuid.UUID) ([]models.MerchantStaff, error) {
	return s.repo.GetStaffByMerchant(ctx, merchantID)
}

func (s *restaurantService) GetStaffByID(ctx context.Context, merchantID, staffID uuid.UUID) (*models.MerchantStaff, error) {
	staff, err := s.repo.GetStaffByID(ctx, merchantID, staffID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, restoFixUserErrCode(http.StatusNotFound, "staff_not_found", "Staff member not found")
		}
		return nil, err
	}
	return staff, nil
}

func (s *restaurantService) UpdateStaffMember(ctx context.Context, actor *MerchantAccess, staffID uuid.UUID, req *UpdateStaffRequest) error {
	if actor == nil || !actor.HasPermission("staff.edit") {
		return restoFixUserErrCode(http.StatusForbidden, "forbidden", "You do not have permission to edit staff")
	}
	existing, err := s.repo.GetStaffByID(ctx, actor.MerchantID, staffID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return restoFixUserErrCode(http.StatusNotFound, "staff_not_found", "Staff member not found in your store")
		}
		return err
	}
	if existing.UserID != nil && s.isStoreOwner(ctx, actor.MerchantID, *existing.UserID) {
		return restoFixUserErrCode(http.StatusForbidden, "cannot_modify_owner", "Store owner cannot be modified")
	}

	if !actor.IsOwner() {
		var existingPerms []string
		_ = json.Unmarshal(existing.Permissions, &existingPerms)
		if !middleware.IsPermissionSubset(actor.Permissions, existingPerms) {
			return restoFixUserErrCode(http.StatusForbidden, "privilege_escalation", "Cannot modify a staff member with higher privileges")
		}
		if req.Permissions != nil && !middleware.IsPermissionSubset(actor.Permissions, req.Permissions) {
			return restoFixUserErrCode(http.StatusForbidden, "privilege_escalation", "Cannot grant permissions you do not hold yourself")
		}
	}

	updates := make(map[string]interface{})
	if req.Role != "" {
		updates["role"] = strings.ToLower(strings.TrimSpace(req.Role))
	}
	if req.Status != "" {
		st := strings.ToLower(strings.TrimSpace(req.Status))
		if st != "active" && st != "invited" && st != "suspended" {
			return restoFixUserErrCode(http.StatusBadRequest, "invalid_status", "Status must be active, invited, or suspended")
		}
		updates["status"] = st
		updates["is_active"] = (st == "active")
	} else if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
		if *req.IsActive {
			updates["status"] = "active"
		} else {
			updates["status"] = "suspended"
		}
	}
	if req.Permissions != nil {
		permsJSON, _ := json.Marshal(req.Permissions)
		updates["permissions"] = permsJSON
	}
	if len(updates) == 0 {
		return nil
	}
	rows, err := s.repo.UpdateStaff(ctx, actor.MerchantID, staffID, updates)
	if err != nil {
		return err
	}
	if rows == 0 {
		return restoFixUserErrCode(http.StatusNotFound, "staff_not_found", "Staff member not found")
	}
	if existing.UserID != nil && updates["is_active"] == true {
		s.ensureMerchantRoleActive(ctx, *existing.UserID)
	}
	return nil
}

func (s *restaurantService) RemoveStaff(ctx context.Context, actor *MerchantAccess, staffID uuid.UUID) error {
	if actor == nil || !actor.HasPermission("staff.delete") {
		return restoFixUserErrCode(http.StatusForbidden, "forbidden", "You do not have permission to remove staff")
	}
	existing, err := s.repo.GetStaffByID(ctx, actor.MerchantID, staffID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return restoFixUserErrCode(http.StatusNotFound, "staff_not_found", "Staff member not found in your store")
		}
		return err
	}
	if existing.UserID != nil && s.isStoreOwner(ctx, actor.MerchantID, *existing.UserID) {
		return restoFixUserErrCode(http.StatusForbidden, "cannot_remove_owner", "Store owner cannot be removed")
	}
	if !actor.IsOwner() {
		var existingPerms []string
		_ = json.Unmarshal(existing.Permissions, &existingPerms)
		if !middleware.IsPermissionSubset(actor.Permissions, existingPerms) {
			return restoFixUserErrCode(http.StatusForbidden, "privilege_escalation", "Cannot remove a staff member with higher privileges")
		}
	}
	rows, err := s.repo.RemoveStaff(ctx, actor.MerchantID, staffID)
	if err != nil {
		return err
	}
	if rows == 0 {
		return restoFixUserErrCode(http.StatusNotFound, "staff_not_found", "Staff member not found")
	}
	return nil
}

func (s *restaurantService) AcceptStaffInvite(ctx context.Context, userID uuid.UUID, token string) (*models.MerchantStaff, error) {
	token = strings.TrimSpace(token)
	if userID == uuid.Nil || token == "" {
		return nil, restoFixUserErrCode(http.StatusBadRequest, "invalid_token", "Valid invite token is required")
	}
	var staff models.MerchantStaff
	err := s.db.WithContext(ctx).
		Where("invite_token = ? AND status = 'invited' AND invite_expires_at > now()", token).
		First(&staff).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, restoFixUserErrCode(http.StatusNotFound, "invalid_or_expired_invite", "Invitation link is invalid or has expired")
		}
		return nil, err
	}
	now := time.Now().UTC()
	if err := s.db.WithContext(ctx).Model(&models.MerchantStaff{}).
		Where("id = ? AND status = 'invited'", staff.ID).
		Updates(map[string]interface{}{
			"user_id":           userID,
			"status":            "active",
			"is_active":         true,
			"accepted_at":       now,
			"invite_token":      nil,
			"invite_expires_at": nil,
			"updated_at":        now,
		}).Error; err != nil {
		return nil, err
	}
	s.ensureMerchantRoleActive(ctx, userID)
	staff.UserID = &userID
	staff.Status = "active"
	staff.IsActive = true
	staff.AcceptedAt = &now
	staff.InviteToken = nil
	staff.InviteExpiresAt = nil
	return &staff, nil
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

func (s *restaurantService) GetPromotion(ctx context.Context, merchantID, promoID uuid.UUID) (*models.MerchantPromotion, error) {
	return s.repo.GetPromotionByID(ctx, merchantID, promoID)
}

func (s *restaurantService) UpdatePromotion(ctx context.Context, merchantID, promoID uuid.UUID, req *CreatePromotionRequest) (*models.MerchantPromotion, error) {
	updates := map[string]interface{}{
		"title":          req.Title,
		"promo_type":     req.PromoType,
		"discount_value": req.DiscountValue,
		"min_order":      req.MinOrder,
		"max_discount":   req.MaxDiscount,
		"usage_limit":    req.UsageLimit,
		"applies_to":     req.AppliesTo,
		"starts_at":      req.StartsAt,
		"ends_at":        req.EndsAt,
	}
	if req.AppliesTo == "" {
		updates["applies_to"] = "all"
	}
	if err := s.repo.UpdatePromotion(ctx, promoID, updates); err != nil {
		return nil, err
	}
	return s.repo.GetPromotionByID(ctx, merchantID, promoID)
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
	var count int64
	if err := s.db.WithContext(ctx).Table("reviews").
		Where("id = ? AND merchant_id = ?", reviewID, merchantID).
		Count(&count).Error; err != nil || count == 0 {
		return restoFixUserErrCode(http.StatusForbidden, "review_not_owned", "Review not found for this store")
	}
	resp := &models.MerchantReviewResponse{
		ReviewID:     reviewID,
		MerchantID:   merchantID,
		ResponseText: text,
	}
	err := s.repo.CreateReviewResponse(ctx, resp)
	if err != nil {
		res := s.db.WithContext(ctx).Table("merchant_review_responses").
			Where("review_id = ? AND merchant_id = ?", reviewID, merchantID).
			Updates(map[string]interface{}{"response_text": text, "updated_at": time.Now().UTC()})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return restoFixUserErrCode(http.StatusForbidden, "review_not_owned", "Review response not owned by this store")
		}
		return nil
	}
	return nil
}

// ── Categories ──────────────────────────────────────────────────────

func (s *restaurantService) CreateMerchantCategory(ctx context.Context, merchantID uuid.UUID, req *CreateCategoryRequest) (*models.ProductCategory, error) {
	pol := resolveEffectiveMerchantCategoryPolicy(ctx, s.db, merchantID)
	if pol.EffectiveMode == "read_only" {
		return nil, restoFixUserErrCode(http.StatusForbidden, "category_read_only", "Creating new categories is disabled for this store by admin policy. Please add dishes to an existing category.")
	}
	isRoot := req.ParentID == nil || *req.ParentID == uuid.Nil
	if isRoot && !pol.CanCreateRoot {
		return nil, restoFixUserErrCode(http.StatusForbidden, "root_category_restricted", "Only admins can create root categories. Please select a parent root category to create a subcategory under it.")
	}
	if !isRoot {
		if !pol.CanCreateSub {
			return nil, restoFixUserErrCode(http.StatusForbidden, "subcategory_restricted", "Creating sub-categories is disabled for this store by admin policy.")
		}
		if err := s.repo.ValidateCategoryOwnership(ctx, merchantID, *req.ParentID); err != nil {
			return nil, restoFixUserErrCode(http.StatusBadRequest, "invalid_parent", "The selected parent category is invalid.")
		}
		var parentCat models.ProductCategory
		if err := s.db.WithContext(ctx).Select("id, allow_merchant_subcategories").Where("id = ? AND merchant_id = ?", *req.ParentID, merchantID).First(&parentCat).Error; err == nil {
			if !parentCat.AllowMerchantSubcategories {
				return nil, restoFixUserErrCode(http.StatusForbidden, "subcategories_disabled", "Admin has disabled merchant sub-categories under this category")
			}
		}
	}
	slugBase := strings.TrimSpace(req.Slug)
	if slugBase == "" {
		slugBase = req.Name
	}
	slug := s.repo.EnsureUniqueCategorySlug(ctx, merchantID, slugBase, nil)

	name := strings.TrimSpace(req.Name)
	nameBn := localize.ResolveBnField(name, req.NameBn, "", false)
	translations := localize.MergeTranslation(nil, map[string]string{"name": name}, req.Translations)

	cat := &models.ProductCategory{
		MerchantID:    merchantID,
		Name:          name,
		Translations:  models.JSON(translations),
		SortOrder:     req.SortOrder,
		Slug:          &slug,
		IsActive:      true,
		CreatedByRole: "merchant",
	}
	if nameBn != "" {
		cat.NameBn = &nameBn
	}
	if strings.TrimSpace(req.IconURL) != "" && pol.AllowIconUpload {
		ic := strings.TrimSpace(req.IconURL)
		cat.IconURL = &ic
	}
	if !isRoot {
		cat.ParentID = req.ParentID
	}
	if mt := strings.TrimSpace(req.MetaTitle); mt != "" {
		if len(mt) > 160 {
			mt = mt[:160]
		}
		cat.MetaTitle = &mt
	}
	if md := strings.TrimSpace(req.MetaDescription); md != "" {
		cat.MetaDescription = &md
	}
	if len(req.MetaKeywords) > 0 {
		cleanKw := make([]string, 0, len(req.MetaKeywords))
		seenKw := make(map[string]struct{}, len(req.MetaKeywords))
		for _, kw := range req.MetaKeywords {
			trimmed := strings.TrimSpace(kw)
			if trimmed == "" {
				continue
			}
			key := strings.ToLower(trimmed)
			if _, ok := seenKw[key]; ok {
				continue
			}
			seenKw[key] = struct{}{}
			cleanKw = append(cleanKw, trimmed)
			if len(cleanKw) >= 20 {
				break
			}
		}
		cat.MetaKeywords = models.StringArr(cleanKw)
	}
	if err := s.repo.CreateCategory(ctx, cat); err != nil {
		return nil, err
	}
	s.invalidateMenuCache(ctx, merchantID)
	return cat, nil
}

func (s *restaurantService) UpdateMerchantCategory(ctx context.Context, merchantID, catID uuid.UUID, req *UpdateCategoryRequest) error {
	pol := resolveEffectiveMerchantCategoryPolicy(ctx, s.db, merchantID)
	if pol.EffectiveMode == "read_only" {
		return restoFixUserErrCode(http.StatusForbidden, "category_read_only", "Editing categories is currently disabled by admin policy.")
	}

	var existing models.ProductCategory
	if err := s.db.WithContext(ctx).Where("id = ? AND merchant_id = ?", catID, merchantID).First(&existing).Error; err != nil {
		return restoFixUserErrCode(http.StatusNotFound, "category_not_found", "Category not found.")
	}
	if isCategoryProtectedFromMerchant(&existing, pol) {
		return restoFixUserErrCode(http.StatusForbidden, "category_locked", "This root category is protected by admin and cannot be edited. You can still add subcategories under it.")
	}

	updates := make(map[string]interface{})
	name := strings.TrimSpace(req.Name)
	if name != "" {
		updates["name"] = name
		curBn := ""
		if existing.NameBn != nil {
			curBn = *existing.NameBn
		}
		resolvedBn := localize.ResolveBnField(name, req.NameBn, curBn, true)
		if resolvedBn != "" {
			updates["name_bn"] = resolvedBn
		} else {
			updates["name_bn"] = nil
		}
	} else if strings.TrimSpace(req.NameBn) != "" {
		updates["name_bn"] = strings.TrimSpace(req.NameBn)
	}
	if name != "" || len(req.Translations) > 0 {
		merged := localize.MergeTranslation([]byte(existing.Translations), map[string]string{"name": name}, req.Translations)
		updates["translations"] = gorm.Expr("?::jsonb", string(merged))
	}
	if strings.TrimSpace(req.Slug) != "" {
		slug := s.repo.EnsureUniqueCategorySlug(ctx, merchantID, req.Slug, &catID)
		updates["slug"] = slug
	}
	if req.IconURL != nil && pol.AllowIconUpload {
		if strings.TrimSpace(*req.IconURL) == "" {
			updates["icon_url"] = nil
		} else {
			updates["icon_url"] = strings.TrimSpace(*req.IconURL)
		}
	}
	if req.ParentID != nil {
		if *req.ParentID == uuid.Nil {
			if !pol.CanCreateRoot {
				return restoFixUserErrCode(http.StatusForbidden, "root_category_restricted", "A subcategory cannot be moved to root level — please select a parent category.")
			}
			updates["parent_id"] = nil
		} else {
			if err := s.repo.ValidateCategoryOwnership(ctx, merchantID, *req.ParentID); err != nil {
				return restoFixUserErrCode(http.StatusBadRequest, "invalid_parent", "The selected parent category is invalid.")
			}
			if err := s.repo.CheckCircularRef(ctx, catID, *req.ParentID); err != nil {
				return restoFixUserErrCode(http.StatusBadRequest, "circular_parent", "A category cannot be placed under its own subcategory.")
			}
			updates["parent_id"] = *req.ParentID
		}
	}
	if req.SortOrder != nil {
		updates["sort_order"] = *req.SortOrder
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if req.MetaTitle != nil {
		mt := strings.TrimSpace(*req.MetaTitle)
		if mt == "" {
			updates["meta_title"] = nil
		} else {
			if len(mt) > 160 {
				mt = mt[:160]
			}
			updates["meta_title"] = mt
		}
	}
	if req.MetaDescription != nil {
		md := strings.TrimSpace(*req.MetaDescription)
		if md == "" {
			updates["meta_description"] = nil
		} else {
			updates["meta_description"] = md
		}
	}
	if req.MetaKeywords != nil {
		cleanKw := make([]string, 0, len(*req.MetaKeywords))
		seenKw := make(map[string]struct{}, len(*req.MetaKeywords))
		for _, kw := range *req.MetaKeywords {
			trimmed := strings.TrimSpace(kw)
			if trimmed == "" {
				continue
			}
			key := strings.ToLower(trimmed)
			if _, ok := seenKw[key]; ok {
				continue
			}
			seenKw[key] = struct{}{}
			cleanKw = append(cleanKw, trimmed)
			if len(cleanKw) >= 20 {
				break
			}
		}
		updates["meta_keywords"] = models.StringArr(cleanKw)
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
	pol := resolveEffectiveMerchantCategoryPolicy(ctx, s.db, merchantID)
	if pol.EffectiveMode == "read_only" {
		return restoFixUserErrCode(http.StatusForbidden, "category_read_only", "Deleting categories is disabled by admin policy.")
	}
	var existing models.ProductCategory
	if err := s.db.WithContext(ctx).Where("id = ? AND merchant_id = ?", catID, merchantID).First(&existing).Error; err != nil {
		return restoFixUserErrCode(http.StatusNotFound, "category_not_found", "Category not found.")
	}
	if isCategoryProtectedFromMerchant(&existing, pol) {
		return restoFixUserErrCode(http.StatusForbidden, "category_locked", "Admin-assigned or locked root categories cannot be deleted.")
	}
	if err := s.repo.DeleteCategoryTree(ctx, merchantID, catID); err != nil {
		return err
	}
	s.invalidateMenuCache(ctx, merchantID)
	return nil
}

func (s *restaurantService) GetCategoryTree(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error) {
	return s.repo.GetCategoryTree(ctx, merchantID)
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
