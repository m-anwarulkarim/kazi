package platform

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/referral"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// ── Referral program admin endpoints ────────────────────────────────────────
// See migrations/000069_referral_role_rewards.up.sql and 000072_admin_referrals_payout_analytics.up.sql
// for the underlying schema and internal/modules/referral for detection/crediting logic.

func referralPageParams(r *http.Request) (limit, offset int) {
	limit, offset = 50, 0
	if v, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && v > 0 && v <= 200 {
		limit = v
	}
	if v, err := strconv.Atoi(r.URL.Query().Get("offset")); err == nil && v >= 0 {
		offset = v
	}
	return limit, offset
}

func parseReferralFilter(r *http.Request) referral.AdminListFilter {
	limit, offset := referralPageParams(r)
	return referral.AdminListFilter{
		Status:       strings.TrimSpace(r.URL.Query().Get("status")),
		PayoutStatus: strings.TrimSpace(r.URL.Query().Get("payout_status")),
		Search:       strings.TrimSpace(r.URL.Query().Get("search")),
		ReferrerRole: strings.TrimSpace(r.URL.Query().Get("referrer_role")),
		ReferredRole: strings.TrimSpace(r.URL.Query().Get("referred_role")),
		Limit:        limit,
		Offset:       offset,
	}
}

// GetAdminReferralAnalytics implements GET /admin/referrals/analytics.
func (h *Handler) GetAdminReferralAnalytics(w http.ResponseWriter, r *http.Request) {
	stats, err := h.referral.GetAdminAnalytics(r.Context())
	if err != nil {
		dispatchCoreFail(w, "admin referral analytics", err)
		return
	}
	response.Success(w, http.StatusOK, "Referral analytics loaded", stats)
}

// GetAdminReferrals implements GET /admin/referrals with search and multi-facet filtering.
func (h *Handler) GetAdminReferrals(w http.ResponseWriter, r *http.Request) {
	filter := parseReferralFilter(r)
	rows, total, err := h.referral.ListAdmin(r.Context(), filter)
	if err != nil {
		dispatchCoreFail(w, "admin referrals", err)
		return
	}
	response.Success(w, http.StatusOK, "Referrals loaded", map[string]interface{}{
		"referrals": rows,
		"total":     total,
	})
}

// GetAdminReferralRules implements GET /admin/referrals/rules.
func (h *Handler) GetAdminReferralRules(w http.ResponseWriter, r *http.Request) {
	rules, err := h.referral.ListRewardRules(r.Context())
	if err != nil {
		dispatchCoreFail(w, "referral reward rules", err)
		return
	}
	response.Success(w, http.StatusOK, "Reward rules loaded", rules)
}

// UpdateAdminReferralRule implements PUT /admin/referrals/rules/{id} — tunes reward_amount/is_active
// only; the role-pair and qualification_type are structural and not editable here.
func (h *Handler) UpdateAdminReferralRule(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		dispatchCoreFail(w, "update referral rule", dispatchCoreErr(http.StatusBadRequest, "invalid_request",
			"Invalid rule ID", "সঠিক রুল আইডি দিন"))
		return
	}
	var req struct {
		RewardAmount *int64 `json:"reward_amount"`
		IsActive     *bool  `json:"is_active"`
	}
	if !dispatchCoreDecode(w, r, &req) {
		return
	}
	if err := h.referral.UpdateRewardRule(r.Context(), id, req.RewardAmount, req.IsActive); err != nil {
		dispatchCoreFail(w, "update referral rule", err)
		return
	}
	_ = h.writeAuditErr(r, "admin.referral.rule_update", "referral_reward_rule", id.String(),
		map[string]interface{}{"id": id, "reward_amount": req.RewardAmount, "is_active": req.IsActive})
	response.Success(w, http.StatusOK, "Reward rule updated", nil)
}

// MarkAdminReferralPaid implements POST /admin/referrals/{id}/mark-paid — records that an admin
// has manually paid out a merchant-tier referral bonus through existing finance tooling (e.g., bKash/Nagad/Bank).
func (h *Handler) MarkAdminReferralPaid(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		dispatchCoreFail(w, "mark referral paid", dispatchCoreErr(http.StatusBadRequest, "invalid_request",
			"Invalid referral ID", "সঠিক রেফারেল আইডি দিন"))
		return
	}

	var req struct {
		TransactionID string `json:"transaction_id"`
		Notes         string `json:"notes"`
	}
	// Decode optional body (doesn't fail if empty JSON)
	_ = dispatchCoreDecode(w, r, &req)

	adminID := middleware.GetUserID(r)
	var paidBy *uuid.UUID
	if adminID != uuid.Nil {
		paidBy = &adminID
	}

	if err := h.referral.MarkPayoutPaid(r.Context(), id, paidBy, strings.TrimSpace(req.TransactionID), strings.TrimSpace(req.Notes)); err != nil {
		dispatchCoreFail(w, "mark referral paid", err)
		return
	}
	_ = h.writeAuditErr(r, "admin.referral.mark_paid", "referral", id.String(), map[string]interface{}{
		"id":             id,
		"transaction_id": req.TransactionID,
		"notes":          req.Notes,
		"paid_by":        adminID,
	})
	response.Success(w, http.StatusOK, "Referral marked as paid", nil)
}

// ExportAdminReferralsCSV implements GET /admin/referrals/export — outputs UTF-8 CSV stream for finance/marketing.
func (h *Handler) ExportAdminReferralsCSV(w http.ResponseWriter, r *http.Request) {
	filter := parseReferralFilter(r)
	filter.Limit = 5000
	filter.Offset = 0

	rows, _, err := h.referral.ListAdmin(r.Context(), filter)
	if err != nil {
		dispatchCoreFail(w, "export referrals", err)
		return
	}

	filename := fmt.Sprintf("kazi_referrals_%s.csv", time.Now().Format("2006-01-02_150405"))
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))

	// UTF-8 BOM so Microsoft Excel renders Unicode Bengali text cleanly
	_, _ = w.Write([]byte("\xef\xbb\xbf"))

	writer := csv.NewWriter(w)
	defer writer.Flush()

	header := []string{
		"Referral Code",
		"Status",
		"Referrer Name",
		"Referrer Phone",
		"Referrer Role",
		"Referee Name",
		"Referee Phone",
		"Referred Role",
		"Reward Type",
		"Reward Amount",
		"Payout Status",
		"Payout Reference (TrxID)",
		"Payout Notes",
		"Paid By Admin",
		"Created Date",
		"Completed Date",
	}
	_ = writer.Write(header)

	for _, row := range rows {
		refRole := ""
		if row.ReferrerRole != nil {
			refRole = *row.ReferrerRole
		}
		refereeName := ""
		if row.RefereeName != nil {
			refereeName = *row.RefereeName
		}
		refereePhone := ""
		if row.RefereePhone != nil {
			refereePhone = *row.RefereePhone
		}
		referredRole := ""
		if row.ReferredRole != nil {
			referredRole = *row.ReferredRole
		}
		rewType := ""
		if row.RewardType != nil {
			rewType = *row.RewardType
		}
		rewAmount := "0"
		if row.RewardAmount != nil {
			if rewType == "wallet_cash" || rewType == "pending_manual" {
				rewAmount = fmt.Sprintf("BDT %.2f", float64(*row.RewardAmount)/100.0)
			} else {
				rewAmount = fmt.Sprintf("%d pts", *row.RewardAmount)
			}
		}
		payoutRef := ""
		if row.PayoutReference != nil {
			payoutRef = *row.PayoutReference
		}
		payoutNotes := ""
		if row.PayoutNotes != nil {
			payoutNotes = *row.PayoutNotes
		}
		paidByName := ""
		if row.PaidByName != nil {
			paidByName = *row.PaidByName
		}
		completedAtStr := ""
		if row.CompletedAt != nil {
			completedAtStr = row.CompletedAt.Format("2006-01-02 15:04:05")
		}

		record := []string{
			row.Code,
			row.Status,
			row.ReferrerName,
			row.ReferrerPhone,
			refRole,
			refereeName,
			refereePhone,
			referredRole,
			rewType,
			rewAmount,
			row.PayoutStatus,
			payoutRef,
			payoutNotes,
			paidByName,
			row.CreatedAt.Format("2006-01-02 15:04:05"),
			completedAtStr,
		}
		_ = writer.Write(record)
	}
}
