package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"strings"
	"time"
)

func (r *adminRepo) ResolveUserIDByIdentifier(ctx context.Context, identifier string) (uuid.UUID, error) {
	idStr := identifier
	if parsed, err := uuid.Parse(idStr); err == nil {
		var u models.User
		if err := r.db.WithContext(ctx).Select("id").First(&u, "id = ?", parsed).Error; err != nil {
			return uuid.Nil, fmt.Errorf("user not found with ID %s", idStr)
		}
		return u.ID, nil
	}
	var u models.User
	cleanPhone := idStr
	if len(cleanPhone) > 3 && cleanPhone[:3] == "+88" {
		cleanPhone = cleanPhone[3:]
	}
	if err := r.db.WithContext(ctx).Select("id").
		Where("LOWER(email) = LOWER(?) OR phone = ? OR phone = ? OR phone = ?", idStr, idStr, cleanPhone, "+88"+cleanPhone).
		First(&u).Error; err != nil {
		return uuid.Nil, fmt.Errorf("user not found for %q (provide registered email, phone, or UUID)", idStr)
	}
	return u.ID, nil
}

// ── Merchant Onboarding Applications ────────────────────────────────

func (r *adminRepo) GetMerchantApplications(ctx context.Context, status, search string, limit int) ([]MerchantApplicationItem, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	q := r.db.WithContext(ctx).Table("merchant_onboarding_applications AS a").
		Select(`a.id, a.user_id,
		        COALESCE(u.full_name, '') AS applicant_name,
		        COALESCE(u.phone, '') AS applicant_phone,
		        COALESCE(u.email, '') AS applicant_email,
		        a.business_name, a.business_type,
		        a.trade_license, a.tin_number, a.nid_number,
		        a.bank_name, a.bank_account, a.bank_routing,
		        a.mfs_provider, a.mfs_number,
		        COALESCE(a.documents::text, '{}') AS documents,
		        a.status, a.reviewer_id,
		        COALESCE(rev.full_name, '') AS reviewer_name,
		        a.rejection_reason, a.reviewed_at, a.created_at, a.updated_at`).
		Joins("LEFT JOIN users u ON u.id = a.user_id").
		Joins("LEFT JOIN users rev ON rev.id = a.reviewer_id").
		Order("a.created_at DESC").
		Limit(limit)

	if strings.TrimSpace(status) != "" {
		q = q.Where("a.status = ?", strings.TrimSpace(status))
	}
	if strings.TrimSpace(search) != "" {
		pat := "%" + strings.ToLower(strings.TrimSpace(search)) + "%"
		q = q.Where(`LOWER(a.business_name) LIKE ? OR LOWER(COALESCE(a.trade_license, '')) LIKE ? OR LOWER(COALESCE(a.tin_number, '')) LIKE ? OR LOWER(COALESCE(u.full_name, '')) LIKE ? OR LOWER(COALESCE(u.phone, '')) LIKE ?`,
			pat, pat, pat, pat, pat)
	}

	var apps []MerchantApplicationItem
	err := q.Scan(&apps).Error
	if apps == nil {
		apps = []MerchantApplicationItem{}
	}
	return apps, err
}

func (r *adminRepo) ReviewMerchantApplication(ctx context.Context, appID, reviewerID uuid.UUID, action, reason string) error {
	tx := r.db.WithContext(ctx).Begin()

	var app models.MerchantOnboardingApplication
	if err := tx.First(&app, "id = ?", appID).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("application not found")
	}

	now := time.Now().UTC()
	switch action {
	case "under_review":
		if app.Status == models.MerchantOnboardingApproved {
			tx.Rollback()
			return fmt.Errorf("approved application cannot be moved back to under_review")
		}
		if err := tx.Model(&app).Updates(map[string]interface{}{
			"status":      models.MerchantOnboardingUnderReview,
			"reviewer_id": reviewerID,
			"updated_at":  now,
		}).Error; err != nil {
			tx.Rollback()
			return err
		}
		return tx.Commit().Error

	case "reject":
		cleanReason := strings.TrimSpace(reason)
		if cleanReason == "" {
			tx.Rollback()
			return fmt.Errorf("rejection reason is required")
		}
		if app.Status == models.MerchantOnboardingApproved {
			tx.Rollback()
			return fmt.Errorf("already approved application cannot be rejected")
		}
		if err := tx.Model(&app).Updates(map[string]interface{}{
			"status":           models.MerchantOnboardingRejected,
			"reviewer_id":      reviewerID,
			"rejection_reason": cleanReason,
			"reviewed_at":      now,
			"updated_at":       now,
		}).Error; err != nil {
			tx.Rollback()
			return err
		}
		return tx.Commit().Error

	case "approve":
		if app.Status == models.MerchantOnboardingApproved {
			tx.Rollback()
			return fmt.Errorf("application is already approved")
		}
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

		// Upgrade customer role to merchant so they gain immediate Merchant Portal access
		_ = tx.Exec(`UPDATE users SET role = 'merchant', updated_at = now() WHERE id = ? AND role = 'customer'`, app.UserID).Error
		return tx.Commit().Error

	default:
		tx.Rollback()
		return fmt.Errorf("invalid review action: %s", action)
	}
}
