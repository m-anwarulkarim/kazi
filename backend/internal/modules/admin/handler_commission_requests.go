package admin

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

type reviewCommissionRequestInput struct {
	Action    string `json:"action"` // "approve" | "reject"
	AdminNote string `json:"admin_note,omitempty"`
	AutoApply *bool  `json:"auto_apply,omitempty"`
}

func (h *AdminHandler) GetCommissionRequests(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	merchantIDStr := strings.TrimSpace(r.URL.Query().Get("merchant_id"))

	q := h.db().WithContext(r.Context()).Table("merchant_commission_requests mcr").
		Select(`mcr.*,
			COALESCE(m.business_name, '') AS merchant_name,
			COALESCE(u.full_name, u.phone, '') AS requester_name,
			COALESCE(pc.name, mc.name, '') AS category_name,
			COALESCE(p.name, '') AS product_name`).
		Joins("LEFT JOIN merchants m ON m.id = mcr.merchant_id").
		Joins("LEFT JOIN users u ON u.id = mcr.requested_by").
		Joins("LEFT JOIN product_categories pc ON pc.id = mcr.category_id").
		Joins("LEFT JOIN merchant_categories mc ON mc.id = mcr.category_id").
		Joins("LEFT JOIN products p ON p.id = mcr.product_id").
		Order("mcr.created_at DESC").
		Limit(100)

	if status != "" {
		q = q.Where("mcr.status = ?", status)
	}
	if merchantIDStr != "" {
		if mid, err := uuid.Parse(merchantIDStr); err == nil {
			q = q.Where("mcr.merchant_id = ?", mid)
		}
	}

	var rows []MerchantCommissionRequest
	if err := q.Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load commission requests")
		return
	}
	if rows == nil {
		rows = []MerchantCommissionRequest{}
	}
	response.Success(w, http.StatusOK, "Commission requests retrieved", rows)
}

func (h *AdminHandler) ReviewCommissionRequest(w http.ResponseWriter, r *http.Request) {
	reqID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request ID")
		return
	}
	var body reviewCommissionRequestInput
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	action := strings.ToLower(strings.TrimSpace(body.Action))
	if action != "approve" && action != "reject" {
		response.Error(w, http.StatusBadRequest, "action must be 'approve' or 'reject'")
		return
	}
	autoApply := true
	if body.AutoApply != nil {
		autoApply = *body.AutoApply
	}

	reviewerID := middleware.GetUserID(r)
	var updated MerchantCommissionRequest

	err = h.db().WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", reqID).First(&updated).Error; err != nil {
			return err
		}
		if updated.Status != "pending" {
			return ErrApprovalNotPending
		}

		now := time.Now().UTC()
		note := strings.TrimSpace(body.AdminNote)
		if note != "" {
			updated.AdminNote = &note
		}
		updated.ReviewedBy = &reviewerID
		updated.ReviewedAt = &now
		updated.UpdatedAt = now

		if action == "reject" {
			updated.Status = "rejected"
			return tx.Save(&updated).Error
		}

		updated.Status = "approved"
		if autoApply {
			var tiers []finance.CommissionTier
			if len(updated.ProposedTiers) > 0 {
				_ = json.Unmarshal(updated.ProposedTiers, &tiers)
			}
			pct := 0.0
			if updated.ProposedPct != nil {
				pct = *updated.ProposedPct
			}
			ruleType := updated.Scope
			if ruleType == "" {
				ruleType = "merchant"
			}
			tierBasis := strings.ToLower(strings.TrimSpace(updated.ProposedTierBasis))
			if tierBasis != "quantity" {
				tierBasis = "amount"
			}
			rule := CommissionRule{
				Name:          "Approved Merchant Rate (" + updated.Scope + ")",
				RuleType:      ruleType,
				CalcType:      updated.ProposedCalcType,
				TierBasis:     tierBasis,
				CommissionPct: pct,
				FlatAmount:    updated.ProposedFlatAmount,
				ApplyPer:      updated.ProposedApplyPer,
				Tiers:         models.JSON(updated.ProposedTiers),
				MerchantID:    &updated.MerchantID,
				IsActive:      true,
				Priority:      50,
				CreatedBy:     &reviewerID,
			}
			if rule.ApplyPer == "" {
				rule.ApplyPer = "order"
			}
			if len(rule.Tiers) == 0 {
				rule.Tiers = models.JSON("[]")
			}
			if updated.Scope == "category" && updated.CategoryID != nil {
				rule.ProductCategoryID = updated.CategoryID
				rule.CategoryID = updated.CategoryID
			}
			if updated.Scope == "product" && updated.ProductID != nil {
				rule.ProductID = updated.ProductID
			}
			if err := tx.Create(&rule).Error; err != nil {
				return err
			}
			updated.AppliedRuleID = &rule.ID

			if updated.Scope == "merchant" && updated.ProposedCalcType == "percentage" && updated.ProposedPct != nil {
				_ = tx.Table("merchants").Where("id = ?", updated.MerchantID).Updates(map[string]interface{}{
					"commission_rate": *updated.ProposedPct,
					"updated_at":      now,
				}).Error
			}
		}

		return tx.Save(&updated).Error
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			response.Error(w, http.StatusNotFound, "Commission request not found")
			return
		}
		if err == ErrApprovalNotPending {
			response.Error(w, http.StatusConflict, "Commission request is no longer pending")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to review commission request")
		return
	}

	if reviewerID != uuid.Nil {
		_ = writeAudit(h.db(), reviewerID, "admin.commission_request."+action, "merchant_commission_request", &updated.ID, map[string]any{
			"merchant_id":     updated.MerchantID.String(),
			"applied_rule_id": updated.AppliedRuleID,
			"admin_note":      body.AdminNote,
		})
	}
	response.Success(w, http.StatusOK, "Commission request reviewed", updated)
}
