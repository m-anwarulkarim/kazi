package platform

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// ── Merchant Retail Media Ads ───────────────────────────────────────

var ErrInsufficientAdWalletBalance = errors.New("insufficient merchant wallet balance to lock ad budget")

// ComputeUnspentEscrowRefund returns the safe non-negative amount eligible to refund
// when a merchant ad campaign is cancelled, rejected, deleted, or completed early.
func ComputeUnspentEscrowRefund(lockedBudget, spentTotal, alreadyRefunded int64) int64 {
	if lockedBudget <= 0 {
		return 0
	}
	if spentTotal < 0 {
		spentTotal = 0
	}
	if alreadyRefunded < 0 {
		alreadyRefunded = 0
	}
	remaining := lockedBudget - spentTotal - alreadyRefunded
	if remaining <= 0 {
		return 0
	}
	return remaining
}

func lockMerchantWalletForAd(tx *gorm.DB, merchantID, campaignID uuid.UUID, amount int64, campaignName string) error {
	if amount <= 0 {
		return nil
	}
	var ownerUserID uuid.UUID
	if err := tx.Raw(`SELECT user_id FROM merchants WHERE id = ?`, merchantID).Scan(&ownerUserID).Error; err != nil || ownerUserID == uuid.Nil {
		return errors.New("merchant owner account not found")
	}
	var w struct {
		ID      uuid.UUID `gorm:"column:id"`
		Balance int64     `gorm:"column:balance"`
	}
	if err := tx.Raw(`SELECT id, balance FROM wallets WHERE user_id = ? FOR UPDATE`, ownerUserID).Take(&w).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%w: wallet balance is 0", ErrInsufficientAdWalletBalance)
		}
		return err
	}
	if w.Balance < amount {
		return fmt.Errorf("%w: available %d, required %d", ErrInsufficientAdWalletBalance, w.Balance, amount)
	}
	newBal := w.Balance - amount
	if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newBal, w.ID).Error; err != nil {
		return err
	}
	desc := fmt.Sprintf("Ad campaign budget escrow lock: %s", campaignName)
	return tx.Exec(`
		INSERT INTO wallet_transactions (id, created_at, wallet_id, type, amount, balance_after, reference_type, reference_id, description)
		VALUES (gen_random_uuid(), now(), ?, 'debit', ?, ?, 'ad_campaign', ?, ?)`,
		w.ID, amount, newBal, campaignID, desc,
	).Error
}

func refundMerchantWalletForAd(tx *gorm.DB, merchantID, campaignID uuid.UUID, refundAmount int64, reason string) error {
	if refundAmount <= 0 {
		return nil
	}
	var ownerUserID uuid.UUID
	if err := tx.Raw(`SELECT user_id FROM merchants WHERE id = ?`, merchantID).Scan(&ownerUserID).Error; err != nil || ownerUserID == uuid.Nil {
		return nil
	}
	var w struct {
		ID      uuid.UUID `gorm:"column:id"`
		Balance int64     `gorm:"column:balance"`
	}
	if err := tx.Raw(`SELECT id, balance FROM wallets WHERE user_id = ? FOR UPDATE`, ownerUserID).Take(&w).Error; err != nil {
		return nil
	}
	newBal := w.Balance + refundAmount
	if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newBal, w.ID).Error; err != nil {
		return err
	}
	desc := fmt.Sprintf("Unspent ad budget refund (%s)", reason)
	return tx.Exec(`
		INSERT INTO wallet_transactions (id, created_at, wallet_id, type, amount, balance_after, reference_type, reference_id, description)
		VALUES (gen_random_uuid(), now(), ?, 'refund', ?, ?, 'ad_campaign', ?, ?)`,
		w.ID, refundAmount, newBal, campaignID, desc,
	).Error
}

type AdCampaignItem struct {
	ID                uuid.UUID  `json:"id" gorm:"column:id"`
	MerchantID        uuid.UUID  `json:"merchant_id" gorm:"column:merchant_id"`
	CurrencyCode      string     `json:"currency_code" gorm:"column:currency_code"`
	ServiceSlug       *string    `json:"service_slug,omitempty" gorm:"column:service_slug"`
	Name              string     `json:"name" gorm:"column:name"`
	Type              string     `json:"type" gorm:"column:type"`
	BudgetTotal       int64      `json:"budget_total" gorm:"column:budget_total"`
	BudgetDaily       int64      `json:"budget_daily" gorm:"column:budget_daily"`
	SpentTotal        int64      `json:"spent_total" gorm:"column:spent_total"`
	LockedBudget      int64      `json:"locked_budget" gorm:"column:locked_budget"`
	RefundedBudget    int64      `json:"refunded_budget" gorm:"column:refunded_budget"`
	BidAmount         int64      `json:"bid_amount" gorm:"column:bid_amount"`
	Status            string     `json:"status" gorm:"column:status"`
	ApprovalStatus    string     `json:"approval_status" gorm:"column:approval_status"`
	RejectionReason   *string    `json:"rejection_reason,omitempty" gorm:"column:rejection_reason"`
	StartsAt          *time.Time `json:"starts_at,omitempty" gorm:"column:starts_at"`
	EndsAt            *time.Time `json:"ends_at,omitempty" gorm:"column:ends_at"`
	CreatedAt         time.Time  `json:"created_at" gorm:"column:created_at"`
	Impressions       int64      `json:"impressions" gorm:"column:impressions"`
	Clicks            int64      `json:"clicks" gorm:"column:clicks"`
	Conversions       int64      `json:"conversions" gorm:"column:conversions"`
	AttributedOrders  int64      `json:"attributed_orders" gorm:"column:attributed_orders"`
	AttributedRevenue int64      `json:"attributed_revenue" gorm:"column:attributed_revenue"`
	CTRPct            float64    `json:"ctr_pct" gorm:"-"`
	ROAS              float64    `json:"roas" gorm:"-"`
}

type AdCampaignSummary struct {
	ActiveCount            int     `json:"active_count"`
	PausedCount            int     `json:"paused_count"`
	PendingReviewCount     int     `json:"pending_review_count"`
	RejectedCount          int     `json:"rejected_count"`
	TotalBudget            int64   `json:"total_budget"`
	TotalSpent             int64   `json:"total_spent"`
	TotalLockedBudget      int64   `json:"total_locked_budget"`
	TotalImpressions       int64   `json:"total_impressions"`
	TotalClicks            int64   `json:"total_clicks"`
	TotalConversions       int64   `json:"total_conversions"`
	TotalAttributedOrders  int64   `json:"total_attributed_orders"`
	TotalAttributedRevenue int64   `json:"total_attributed_revenue"`
	CTRPct                 float64 `json:"ctr_pct"`
	ROAS                   float64 `json:"roas"`
	WalletBalance          int64   `json:"wallet_balance"`
	WalletCurrency         string  `json:"wallet_currency"`
}

func normalizeAdType(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "sponsored_search", "sponsored_listing":
		return "sponsored_search", true
	case "banner", "home_banner":
		return "banner", true
	case "featured", "featured_dish":
		return "featured", true
	case "checkout":
		return "checkout", true
	default:
		return "", false
	}
}

func parseFlexibleAdTime(raw string) (time.Time, error) {
	s := strings.TrimSpace(raw)
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid timestamp format (expected RFC3339 or YYYY-MM-DD)")
}

func (h *Handler) ListMerchantAds(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}

	rows := []AdCampaignItem{}
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT
			c.id,
			c.merchant_id,
			COALESCE(c.currency_code, 'BDT') AS currency_code,
			c.service_slug,
			COALESCE(c.name, '') AS name,
			COALESCE(c.type, 'sponsored_search') AS type,
			COALESCE(c.budget_total, 0) AS budget_total,
			COALESCE(c.budget_daily, 0) AS budget_daily,
			COALESCE(c.spent_total, 0) AS spent_total,
			COALESCE(c.locked_budget, 0) AS locked_budget,
			COALESCE(c.refunded_budget, 0) AS refunded_budget,
			COALESCE(c.bid_amount, 0) AS bid_amount,
			COALESCE(c.status, 'active') AS status,
			COALESCE(c.approval_status, 'approved') AS approval_status,
			c.rejection_reason,
			c.starts_at,
			c.ends_at,
			c.created_at,
			COALESCE(imp.impressions, 0) AS impressions,
			COALESCE(imp.clicks, 0) AS clicks,
			COALESCE(imp.conversions, 0) AS conversions,
			COALESCE(conv.attributed_orders, 0) AS attributed_orders,
			COALESCE(conv.attributed_revenue, 0) AS attributed_revenue
		FROM ad_campaigns c
		LEFT JOIN (
			SELECT
				campaign_id,
				COUNT(*) AS impressions,
				COUNT(*) FILTER (WHERE clicked = true) AS clicks,
				COUNT(*) FILTER (WHERE converted = true) AS conversions
			FROM ad_impressions
			GROUP BY campaign_id
		) imp ON imp.campaign_id = c.id
		LEFT JOIN (
			SELECT
				campaign_id,
				COUNT(*) AS attributed_orders,
				COALESCE(SUM(attributed_revenue), 0) AS attributed_revenue
			FROM ad_conversions
			GROUP BY campaign_id
		) conv ON conv.campaign_id = c.id
		WHERE c.merchant_id = ?
		ORDER BY c.created_at DESC`, mid).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load ad campaigns: "+err.Error())
		return
	}
	if rows == nil {
		rows = []AdCampaignItem{}
	}

	summary := AdCampaignSummary{WalletCurrency: "BDT"}
	var walletRow struct {
		Balance  int64  `gorm:"column:balance"`
		Currency string `gorm:"column:currency"`
	}
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT COALESCE(w.balance, 0) AS balance, COALESCE(w.currency, c.currency_code, 'BDT') AS currency
		FROM merchants m
		LEFT JOIN wallets w ON w.user_id = m.user_id
		LEFT JOIN countries c ON c.id = m.country_id
		WHERE m.id = ? LIMIT 1`, mid).Scan(&walletRow).Error; err == nil {
		summary.WalletBalance = walletRow.Balance
		if walletRow.Currency != "" {
			summary.WalletCurrency = walletRow.Currency
		}
	}

	for i := range rows {
		if rows[i].Impressions > 0 {
			rows[i].CTRPct = math.Round((float64(rows[i].Clicks)/float64(rows[i].Impressions))*10000) / 100
		}
		if rows[i].AttributedOrders > rows[i].Conversions {
			rows[i].Conversions = rows[i].AttributedOrders
		}
		if rows[i].SpentTotal > 0 && rows[i].AttributedRevenue > 0 {
			rows[i].ROAS = math.Round((float64(rows[i].AttributedRevenue)/float64(rows[i].SpentTotal))*100) / 100
		}
		switch rows[i].ApprovalStatus {
		case "pending_review":
			summary.PendingReviewCount++
		case "rejected":
			summary.RejectedCount++
		default:
			switch rows[i].Status {
			case "active":
				summary.ActiveCount++
			case "paused":
				summary.PausedCount++
			}
		}
		summary.TotalBudget += rows[i].BudgetTotal
		summary.TotalSpent += rows[i].SpentTotal
		summary.TotalLockedBudget += ComputeUnspentEscrowRefund(rows[i].LockedBudget, rows[i].SpentTotal, rows[i].RefundedBudget)
		summary.TotalImpressions += rows[i].Impressions
		summary.TotalClicks += rows[i].Clicks
		summary.TotalConversions += rows[i].Conversions
		summary.TotalAttributedOrders += rows[i].AttributedOrders
		summary.TotalAttributedRevenue += rows[i].AttributedRevenue
	}
	if summary.TotalImpressions > 0 {
		summary.CTRPct = math.Round((float64(summary.TotalClicks)/float64(summary.TotalImpressions))*10000) / 100
	}
	if summary.TotalSpent > 0 && summary.TotalAttributedRevenue > 0 {
		summary.ROAS = math.Round((float64(summary.TotalAttributedRevenue)/float64(summary.TotalSpent))*100) / 100
	}

	response.Success(w, http.StatusOK, "Ad campaigns", map[string]interface{}{
		"campaigns": rows,
		"summary":   summary,
	})
}

func (h *Handler) CreateMerchantAd(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}

	var req struct {
		Name           string  `json:"name"`
		Type           string  `json:"type"`
		Objective      string  `json:"objective"`
		BudgetTotalBDT float64 `json:"budget_total_bdt"`
		BudgetDailyBDT float64 `json:"budget_daily_bdt"`
		BidAmountBDT   float64 `json:"bid_amount_bdt"`
		Headline       *string `json:"headline"`
		Body           *string `json:"body"`
		MediaURL       *string `json:"media_url"`
		CTAText        *string `json:"cta_text"`
		CTALink        *string `json:"cta_link"`
		Format         *string `json:"format"`
		StylePreset    *string `json:"style_preset"`
		StartsAt       *string `json:"starts_at"`
		EndsAt         *string `json:"ends_at"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	name := strings.TrimSpace(req.Name)
	if len([]rune(name)) < 2 {
		response.Error(w, http.StatusBadRequest, "Campaign name must be at least 2 characters")
		return
	}

	adType, ok := normalizeAdType(req.Type)
	if !ok {
		response.Error(w, http.StatusBadRequest, "Invalid campaign type (allowed: sponsored_search, banner, checkout, featured)")
		return
	}

	objective := strings.ToLower(strings.TrimSpace(req.Objective))
	if objective != "awareness" && objective != "traffic" && objective != "conversion" {
		objective = "traffic"
	}

	if req.BudgetTotalBDT < 100 {
		response.Error(w, http.StatusBadRequest, "budget_total_bdt must be at least 100 BDT")
		return
	}
	if req.BudgetDailyBDT < 50 {
		response.Error(w, http.StatusBadRequest, "budget_daily_bdt must be at least 50 BDT")
		return
	}
	if req.BudgetDailyBDT > req.BudgetTotalBDT {
		response.Error(w, http.StatusBadRequest, "budget_daily_bdt cannot exceed budget_total_bdt")
		return
	}
	if req.BidAmountBDT < 1 {
		response.Error(w, http.StatusBadRequest, "bid_amount_bdt must be at least 1 BDT")
		return
	}

	now := time.Now().UTC()
	startsAt := now
	if req.StartsAt != nil && strings.TrimSpace(*req.StartsAt) != "" {
		parsed, err := parseFlexibleAdTime(*req.StartsAt)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid starts_at: "+err.Error())
			return
		}
		startsAt = parsed
	}
	endsAt := startsAt.Add(14 * 24 * time.Hour)
	if req.EndsAt != nil && strings.TrimSpace(*req.EndsAt) != "" {
		parsed, err := parseFlexibleAdTime(*req.EndsAt)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid ends_at: "+err.Error())
			return
		}
		endsAt = parsed
	}
	if !endsAt.After(startsAt) {
		response.Error(w, http.StatusBadRequest, "ends_at must be after starts_at")
		return
	}

	budgetTotal := int64(math.Round(req.BudgetTotalBDT * 100))
	budgetDaily := int64(math.Round(req.BudgetDailyBDT * 100))
	bidAmount := int64(math.Round(req.BidAmountBDT * 100))

	id := uuid.New()
	adSetID := uuid.New()
	adID := uuid.New()

	format := "single_image"
	if req.Format != nil && strings.TrimSpace(*req.Format) != "" {
		format = strings.TrimSpace(*req.Format)
	}
	headline := name
	if req.Headline != nil && strings.TrimSpace(*req.Headline) != "" {
		headline = strings.TrimSpace(*req.Headline)
	}
	bodyText := "Order now from our store"
	if req.Body != nil && strings.TrimSpace(*req.Body) != "" {
		bodyText = strings.TrimSpace(*req.Body)
	}
	ctaText := "Order Now"
	if req.CTAText != nil && strings.TrimSpace(*req.CTAText) != "" {
		ctaText = strings.TrimSpace(*req.CTAText)
	}

	var mCurrency string
	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		// Fetch merchant's country_id, country_code, currency_code, and service_slug
		var mInfo struct {
			CountryID    *uuid.UUID `gorm:"column:country_id"`
			CountryCode  string     `gorm:"column:country_code"`
			CurrencyCode string     `gorm:"column:currency_code"`
			ServiceSlug  *string    `gorm:"column:service_slug"`
		}
		_ = tx.Raw(`
			SELECT m.country_id,
			       COALESCE(c.code, 'BD') AS country_code,
			       COALESCE(c.currency_code, 'BDT') AS currency_code,
			       COALESCE(NULLIF(m.business_type, ''), 'food') AS service_slug
			FROM merchants m
			LEFT JOIN countries c ON c.id = m.country_id
			WHERE m.id = ?`, mid).Scan(&mInfo).Error
		if mInfo.CountryCode == "" {
			mInfo.CountryCode = "BD"
		}
		if mInfo.CurrencyCode == "" {
			mInfo.CurrencyCode = "BDT"
		}
		mCurrency = mInfo.CurrencyCode

		// Lock total budget from merchant wallet inside the same FOR UPDATE transaction
		if err := lockMerchantWalletForAd(tx, mid, id, budgetTotal, name); err != nil {
			return err
		}

		targetingJSON, _ := json.Marshal(map[string]interface{}{
			"countries": []string{mInfo.CountryCode},
		})

		// 1. ad_campaigns (merchant submissions enter pending_review for Admin moderation)
		if err := tx.Exec(`
			INSERT INTO ad_campaigns (
				id, merchant_id, country_id, currency_code, service_slug,
				name, type, objective, budget_total, budget_daily, spent_total,
				locked_budget, refunded_budget, bid_amount, status, approval_status,
				starts_at, ends_at, targeting, created_at, updated_at
			)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, 0, ?, 'active', 'pending_review', ?, ?, ?, now(), now())`,
			id, mid, mInfo.CountryID, mInfo.CurrencyCode, mInfo.ServiceSlug,
			name, adType, objective,
			budgetTotal, budgetDaily, budgetTotal, bidAmount,
			startsAt, endsAt, targetingJSON,
		).Error; err != nil {
			return err
		}

		// 2. ad_sets
		if err := tx.Exec(`
			INSERT INTO ad_sets (
				id, campaign_id, merchant_id, country_id, currency_code, service_slug,
				name, status, bid_model, bid_amount, budget_type, budget, spent,
				placements, targeting, starts_at, ends_at, created_at, updated_at
			)
			VALUES (?, ?, ?, ?, ?, ?, ?, 'active', 'cpc', ?, 'daily', ?, 0, jsonb_build_array(?), ?, ?, ?, now(), now())`,
			adSetID, id, mid, mInfo.CountryID, mInfo.CurrencyCode, mInfo.ServiceSlug,
			name+" - Ad Set", bidAmount, budgetDaily, adType, targetingJSON, startsAt, endsAt,
		).Error; err != nil {
			return err
		}

		// 3. ads
		if err := tx.Exec(`
			INSERT INTO ads (id, campaign_id, ad_set_id, merchant_id, name, status, format, headline, body, media_url, cta_text, cta_link, style_preset, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, 'active', ?, ?, ?, ?, ?, ?, ?, now(), now())`,
			adID, id, adSetID, mid, name+" - Creative", format, headline, bodyText, req.MediaURL, ctaText, req.CTALink, req.StylePreset,
		).Error; err != nil {
			return err
		}

		return nil
	})

	if txErr != nil {
		if errors.Is(txErr, ErrInsufficientAdWalletBalance) {
			response.Error(w, http.StatusPaymentRequired, "Insufficient merchant wallet balance to lock campaign budget. Please top up your wallet first.")
			return
		}
		response.Error(w, http.StatusInternalServerError, txErr.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Ad campaign submitted for admin review", AdCampaignItem{
		ID:             id,
		MerchantID:     mid,
		CurrencyCode:   mCurrency,
		Name:           name,
		Type:           adType,
		BudgetTotal:    budgetTotal,
		BudgetDaily:    budgetDaily,
		SpentTotal:     0,
		LockedBudget:   budgetTotal,
		RefundedBudget: 0,
		BidAmount:      bidAmount,
		Status:         "active",
		ApprovalStatus: "pending_review",
		StartsAt:       &startsAt,
		EndsAt:         &endsAt,
		CreatedAt:      now,
		Impressions:    0,
		Clicks:         0,
		Conversions:    0,
		CTRPct:         0,
	})
}

func (h *Handler) GetMerchantAdDetails(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid campaign ID")
		return
	}

	var camp AdCampaignItem
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT
			c.id, c.merchant_id,
			COALESCE(c.currency_code, 'BDT') AS currency_code,
			c.service_slug,
			COALESCE(c.name, '') AS name,
			COALESCE(c.type, 'sponsored_search') AS type,
			COALESCE(c.budget_total, 0) AS budget_total,
			COALESCE(c.budget_daily, 0) AS budget_daily,
			COALESCE(c.spent_total, 0) AS spent_total,
			COALESCE(c.locked_budget, 0) AS locked_budget,
			COALESCE(c.refunded_budget, 0) AS refunded_budget,
			COALESCE(c.bid_amount, 0) AS bid_amount,
			COALESCE(c.status, 'active') AS status,
			COALESCE(c.approval_status, 'approved') AS approval_status,
			c.rejection_reason,
			c.starts_at, c.ends_at, c.created_at,
			COALESCE(imp.impressions, 0) AS impressions,
			COALESCE(imp.clicks, 0) AS clicks,
			COALESCE(imp.conversions, 0) AS conversions,
			COALESCE(conv.attributed_orders, 0) AS attributed_orders,
			COALESCE(conv.attributed_revenue, 0) AS attributed_revenue
		FROM ad_campaigns c
		LEFT JOIN (
			SELECT campaign_id, COUNT(*) AS impressions,
				COUNT(*) FILTER (WHERE clicked = true) AS clicks,
				COUNT(*) FILTER (WHERE converted = true) AS conversions
			FROM ad_impressions GROUP BY campaign_id
		) imp ON imp.campaign_id = c.id
		LEFT JOIN (
			SELECT campaign_id, COUNT(*) AS attributed_orders, COALESCE(SUM(attributed_revenue), 0) AS attributed_revenue
			FROM ad_conversions GROUP BY campaign_id
		) conv ON conv.campaign_id = c.id
		WHERE c.id = ? AND c.merchant_id = ?`, id, mid).Scan(&camp).Error; err != nil || camp.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Ad campaign not found")
		return
	}

	if camp.Impressions > 0 {
		camp.CTRPct = math.Round((float64(camp.Clicks)/float64(camp.Impressions))*10000) / 100
	}
	if camp.AttributedOrders > camp.Conversions {
		camp.Conversions = camp.AttributedOrders
	}
	if camp.SpentTotal > 0 && camp.AttributedRevenue > 0 {
		camp.ROAS = math.Round((float64(camp.AttributedRevenue)/float64(camp.SpentTotal))*100) / 100
	}

	var creative struct {
		ID          uuid.UUID `json:"id"`
		Format      string    `json:"format"`
		Headline    *string   `json:"headline"`
		Body        *string   `json:"body"`
		MediaURL    *string   `json:"media_url"`
		CTAText     *string   `json:"cta_text"`
		CTALink     *string   `json:"cta_link"`
		StylePreset *string   `json:"style_preset"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT id, format, headline, body, media_url, cta_text, cta_link, style_preset
		FROM ads WHERE campaign_id = ? AND merchant_id = ? LIMIT 1`, id, mid).Scan(&creative)

	response.Success(w, http.StatusOK, "Ad campaign details", map[string]interface{}{
		"campaign": camp,
		"creative": creative,
	})
}

func (h *Handler) UpdateMerchantAd(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid campaign ID")
		return
	}

	var req struct {
		Name           *string  `json:"name"`
		Type           *string  `json:"type"`
		BudgetTotalBDT *float64 `json:"budget_total_bdt"`
		BudgetDailyBDT *float64 `json:"budget_daily_bdt"`
		BidAmountBDT   *float64 `json:"bid_amount_bdt"`
		Status         *string  `json:"status"`
		Headline       *string  `json:"headline"`
		Body           *string  `json:"body"`
		MediaURL       *string  `json:"media_url"`
		CTAText        *string  `json:"cta_text"`
		CTALink        *string  `json:"cta_link"`
		Format         *string  `json:"format"`
		StylePreset    *string  `json:"style_preset"`
		StartsAt       *string  `json:"starts_at"`
		EndsAt         *string  `json:"ends_at"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	var existing AdCampaignItem
	findErr := h.db.WithContext(r.Context()).Table("ad_campaigns").
		Select("id, merchant_id, COALESCE(name, '') AS name, COALESCE(type, 'sponsored_search') AS type, COALESCE(budget_total, 0) AS budget_total, COALESCE(budget_daily, 0) AS budget_daily, COALESCE(spent_total, 0) AS spent_total, COALESCE(bid_amount, 0) AS bid_amount, COALESCE(status, 'draft') AS status, starts_at, ends_at, created_at").
		Where("id = ? AND merchant_id = ?", id, mid).
		Take(&existing).Error
	if findErr != nil {
		if errors.Is(findErr, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Ad campaign not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, findErr.Error())
		return
	}

	updates := map[string]interface{}{"updated_at": time.Now().UTC()}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if len([]rune(name)) < 2 {
			response.Error(w, http.StatusBadRequest, "Campaign name must be at least 2 characters")
			return
		}
		existing.Name = name
		updates["name"] = name
	}

	if req.Type != nil {
		adType, ok := normalizeAdType(*req.Type)
		if !ok {
			response.Error(w, http.StatusBadRequest, "Invalid campaign type (allowed: sponsored_search, banner, checkout, featured)")
			return
		}
		existing.Type = adType
		updates["type"] = adType
	}

	if req.BudgetTotalBDT != nil {
		if *req.BudgetTotalBDT < 100 {
			response.Error(w, http.StatusBadRequest, "budget_total_bdt must be at least 100 BDT")
			return
		}
		existing.BudgetTotal = int64(math.Round(*req.BudgetTotalBDT * 100))
		updates["budget_total"] = existing.BudgetTotal
	}

	if req.BudgetDailyBDT != nil {
		if *req.BudgetDailyBDT < 50 {
			response.Error(w, http.StatusBadRequest, "budget_daily_bdt must be at least 50 BDT")
			return
		}
		existing.BudgetDaily = int64(math.Round(*req.BudgetDailyBDT * 100))
		updates["budget_daily"] = existing.BudgetDaily
	}

	if existing.BudgetTotal > 0 && existing.BudgetDaily > existing.BudgetTotal {
		response.Error(w, http.StatusBadRequest, "budget_daily_bdt cannot exceed budget_total_bdt")
		return
	}

	if req.BidAmountBDT != nil {
		if *req.BidAmountBDT < 1 {
			response.Error(w, http.StatusBadRequest, "bid_amount_bdt must be at least 1 BDT")
			return
		}
		existing.BidAmount = int64(math.Round(*req.BidAmountBDT * 100))
		updates["bid_amount"] = existing.BidAmount
	}

	if req.Status != nil {
		st := strings.ToLower(strings.TrimSpace(*req.Status))
		switch st {
		case "draft", "active", "paused", "completed":
			existing.Status = st
			updates["status"] = st
		default:
			response.Error(w, http.StatusBadRequest, "Invalid status (allowed: draft, active, paused, completed)")
			return
		}
	}

	if req.StartsAt != nil && strings.TrimSpace(*req.StartsAt) != "" {
		parsed, err := parseFlexibleAdTime(*req.StartsAt)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid starts_at: "+err.Error())
			return
		}
		existing.StartsAt = &parsed
		updates["starts_at"] = parsed
	}

	if req.EndsAt != nil && strings.TrimSpace(*req.EndsAt) != "" {
		parsed, err := parseFlexibleAdTime(*req.EndsAt)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid ends_at: "+err.Error())
			return
		}
		existing.EndsAt = &parsed
		updates["ends_at"] = parsed
	}

	if existing.StartsAt != nil && existing.EndsAt != nil && !existing.EndsAt.After(*existing.StartsAt) {
		response.Error(w, http.StatusBadRequest, "ends_at must be after starts_at")
		return
	}

	res := h.db.WithContext(r.Context()).Table("ad_campaigns").
		Where("id = ? AND merchant_id = ?", id, mid).
		Updates(updates)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Ad campaign not found")
		return
	}

	adSetUpdates := map[string]interface{}{"updated_at": time.Now().UTC()}
	if req.Name != nil {
		adSetUpdates["name"] = *req.Name + " - Ad Set"
	}
	if req.Status != nil {
		adSetUpdates["status"] = *req.Status
	}
	if req.BudgetDailyBDT != nil {
		adSetUpdates["budget"] = existing.BudgetDaily
	}
	if req.BidAmountBDT != nil {
		adSetUpdates["bid_amount"] = existing.BidAmount
	}
	if req.StartsAt != nil {
		adSetUpdates["starts_at"] = existing.StartsAt
	}
	if req.EndsAt != nil {
		adSetUpdates["ends_at"] = existing.EndsAt
	}
	if len(adSetUpdates) > 1 {
		_ = h.db.WithContext(r.Context()).Table("ad_sets").Where("campaign_id = ? AND merchant_id = ?", id, mid).Updates(adSetUpdates)
	}

	adUpdates := map[string]interface{}{"updated_at": time.Now().UTC()}
	if req.Name != nil {
		adUpdates["name"] = *req.Name + " - Creative"
	}
	if req.Status != nil {
		adUpdates["status"] = *req.Status
	}
	if req.Headline != nil {
		adUpdates["headline"] = *req.Headline
	}
	if req.Body != nil {
		adUpdates["body"] = *req.Body
	}
	if req.MediaURL != nil {
		adUpdates["media_url"] = *req.MediaURL
	}
	if req.CTAText != nil {
		adUpdates["cta_text"] = *req.CTAText
	}
	if req.CTALink != nil {
		adUpdates["cta_link"] = *req.CTALink
	}
	if req.Format != nil {
		adUpdates["format"] = *req.Format
	}
	if req.StylePreset != nil {
		adUpdates["style_preset"] = *req.StylePreset
	}
	if len(adUpdates) > 1 {
		_ = h.db.WithContext(r.Context()).Table("ads").Where("campaign_id = ? AND merchant_id = ?", id, mid).Updates(adUpdates)
	}

	// If campaign was marked completed, auto-refund any unspent locked budget
	if req.Status != nil && strings.EqualFold(strings.TrimSpace(*req.Status), "completed") {
		_ = h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
			var c struct {
				LockedBudget   int64 `gorm:"column:locked_budget"`
				SpentTotal     int64 `gorm:"column:spent_total"`
				RefundedBudget int64 `gorm:"column:refunded_budget"`
			}
			if err := tx.Raw(`SELECT COALESCE(locked_budget,0) AS locked_budget, COALESCE(spent_total,0) AS spent_total, COALESCE(refunded_budget,0) AS refunded_budget FROM ad_campaigns WHERE id = ? AND merchant_id = ? FOR UPDATE`, id, mid).Take(&c).Error; err != nil {
				return err
			}
			refundAmt := ComputeUnspentEscrowRefund(c.LockedBudget, c.SpentTotal, c.RefundedBudget)
			if refundAmt > 0 {
				if err := refundMerchantWalletForAd(tx, mid, id, refundAmt, "campaign completed early"); err != nil {
					return err
				}
				return tx.Exec(`UPDATE ad_campaigns SET refunded_budget = refunded_budget + ?, updated_at = now() WHERE id = ?`, refundAmt, id).Error
			}
			return nil
		})
	}

	response.Success(w, http.StatusOK, "Ad campaign updated", existing)
}

func (h *Handler) DeleteMerchantAd(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid campaign ID")
		return
	}

	var refunded int64
	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var c struct {
			LockedBudget   int64 `gorm:"column:locked_budget"`
			SpentTotal     int64 `gorm:"column:spent_total"`
			RefundedBudget int64 `gorm:"column:refunded_budget"`
		}
		if err := tx.Raw(`SELECT COALESCE(locked_budget,0) AS locked_budget, COALESCE(spent_total,0) AS spent_total, COALESCE(refunded_budget,0) AS refunded_budget FROM ad_campaigns WHERE id = ? AND merchant_id = ? FOR UPDATE`, id, mid).Take(&c).Error; err != nil {
			return err
		}
		refunded = ComputeUnspentEscrowRefund(c.LockedBudget, c.SpentTotal, c.RefundedBudget)
		if refunded > 0 {
			if err := refundMerchantWalletForAd(tx, mid, id, refunded, "campaign deleted"); err != nil {
				return err
			}
		}
		res := tx.Exec(`DELETE FROM ad_campaigns WHERE id = ? AND merchant_id = ?`, id, mid)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
	if txErr != nil {
		if errors.Is(txErr, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Ad campaign not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, txErr.Error())
		return
	}
	response.Success(w, http.StatusOK, "Ad campaign deleted", map[string]interface{}{
		"id":              id,
		"refunded_budget": refunded,
	})
}
