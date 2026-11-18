package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

var (
	ErrRefundNotFound         = errors.New("refund claim not found")
	ErrRefundAlreadyProcessed = errors.New("refund claim has already been processed")
	ErrCommissionRuleNotFound = errors.New("commission rule not found")
	ErrValidation             = errors.New("validation error")
)

func sanitizeClientIP(raw string) *string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	if idx := strings.Index(s, ","); idx != -1 {
		s = strings.TrimSpace(s[:idx])
	}
	if host, _, err := net.SplitHostPort(s); err == nil {
		s = host
	}
	ip := net.ParseIP(s)
	if ip == nil {
		return nil
	}
	canonical := ip.String()
	return &canonical
}

func insertAuditLog(tx *gorm.DB, actorID uuid.UUID, action, resourceType string, resourceID *uuid.UUID, oldVal, newVal interface{}, clientIP, userAgent string) error {
	if actorID == uuid.Nil {
		return nil
	}
	var oldJSON, newJSON interface{}
	if oldVal != nil {
		if b, err := json.Marshal(oldVal); err == nil {
			oldJSON = string(b)
		}
	}
	if newVal != nil {
		if b, err := json.Marshal(newVal); err == nil {
			newJSON = string(b)
		}
	}
	var resTypePtr *string
	if t := strings.TrimSpace(resourceType); t != "" {
		if len(t) > 30 {
			t = t[:30]
		}
		resTypePtr = &t
	}
	if len(action) > 50 {
		action = action[:50]
	}
	ipPtr := sanitizeClientIP(clientIP)
	var uaPtr *string
	if ua := strings.TrimSpace(userAgent); ua != "" {
		uaPtr = &ua
	}

	return tx.Exec(`
		INSERT INTO audit_logs (id, user_id, action, resource_type, resource_id, old_value, new_value, ip_address, user_agent, created_at)
		VALUES (?, ?, ?, ?, ?, ?::jsonb, ?::jsonb, ?::inet, ?, ?)
	`, uuid.New(), actorID, action, resTypePtr, resourceID, oldJSON, newJSON, ipPtr, uaPtr, time.Now().UTC()).Error
}

func (r *adminRepo) WriteAuditLog(ctx context.Context, actorID uuid.UUID, action, resourceType string, resourceID *uuid.UUID, oldVal, newVal interface{}, clientIP, userAgent string) error {
	return insertAuditLog(r.db.WithContext(ctx), actorID, action, resourceType, resourceID, oldVal, newVal, clientIP, userAgent)
}

// ── Commission Rules ────────────────────────────────────────────────

const commissionRulesSelect = `commission_rules.*,
	COALESCE(zones.name, '') AS zone_name,
	COALESCE(merchants.business_name, '') AS merchant_name,
	COALESCE(merchant_categories.name, '') AS category_name`

func (r *adminRepo) GetCommissionRules(ctx context.Context) ([]CommissionRule, error) {
	var rules []CommissionRule
	err := r.db.WithContext(ctx).Table("commission_rules").
		Select(commissionRulesSelect).
		Joins("LEFT JOIN zones ON zones.id = commission_rules.zone_id").
		Joins("LEFT JOIN merchants ON merchants.id = commission_rules.merchant_id").
		Joins("LEFT JOIN merchant_categories ON merchant_categories.id = commission_rules.category_id").
		Order("commission_rules.priority DESC, commission_rules.created_at DESC").
		Scan(&rules).Error
	if rules == nil {
		rules = []CommissionRule{}
	}
	return rules, err
}

func (r *adminRepo) GetCommissionRuleByID(ctx context.Context, id uuid.UUID) (*CommissionRule, error) {
	var rules []CommissionRule
	err := r.db.WithContext(ctx).Table("commission_rules").
		Select(commissionRulesSelect).
		Joins("LEFT JOIN zones ON zones.id = commission_rules.zone_id").
		Joins("LEFT JOIN merchants ON merchants.id = commission_rules.merchant_id").
		Joins("LEFT JOIN merchant_categories ON merchant_categories.id = commission_rules.category_id").
		Where("commission_rules.id = ?", id).
		Limit(1).
		Scan(&rules).Error
	if err != nil {
		return nil, err
	}
	if len(rules) == 0 {
		return nil, ErrCommissionRuleNotFound
	}
	return &rules[0], nil
}

func (r *adminRepo) GetCommissionTargets(ctx context.Context) (*CommissionTargetsResponse, error) {
	resp := &CommissionTargetsResponse{
		Zones:      []CommissionTargetZone{},
		Merchants:  []CommissionTargetMerchant{},
		Categories: []CommissionTargetCategory{},
	}

	if err := r.db.WithContext(ctx).Raw(`
		SELECT id, name
		FROM zones
		WHERE is_active = true
		ORDER BY name ASC
	`).Scan(&resp.Zones).Error; err != nil {
		return nil, err
	}
	if resp.Zones == nil {
		resp.Zones = []CommissionTargetZone{}
	}

	if err := r.db.WithContext(ctx).Raw(`
		SELECT id, business_name AS name, zone_id, COALESCE(commission_rate, 15.00) AS commission_rate
		FROM merchants
		WHERE deleted_at IS NULL
		ORDER BY business_name ASC
	`).Scan(&resp.Merchants).Error; err != nil {
		return nil, err
	}
	if resp.Merchants == nil {
		resp.Merchants = []CommissionTargetMerchant{}
	}

	if err := r.db.WithContext(ctx).Raw(`
		SELECT id, name, COALESCE(name_bn, '') AS name_bn
		FROM merchant_categories
		WHERE is_active = true
		ORDER BY sort_order ASC, name ASC
	`).Scan(&resp.Categories).Error; err != nil {
		return nil, err
	}
	if resp.Categories == nil {
		resp.Categories = []CommissionTargetCategory{}
	}

	return resp, nil
}

func (r *adminRepo) CreateCommissionRule(ctx context.Context, rule *CommissionRule) error {
	return r.db.WithContext(ctx).Create(rule).Error
}

func (r *adminRepo) UpdateCommissionRule(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	res := r.db.WithContext(ctx).Model(&CommissionRule{}).Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrCommissionRuleNotFound
	}
	return nil
}

func (r *adminRepo) DeleteCommissionRule(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&CommissionRule{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrCommissionRuleNotFound
	}
	return nil
}

func commissionRuleSpecificity(ruleType string) int {
	switch ruleType {
	case "merchant":
		return 4
	case "category":
		return 3
	case "zone":
		return 2
	case "global":
		return 1
	default:
		return 0
	}
}

func (r *adminRepo) ResolveCommission(ctx context.Context, orderAmountPaisa int64, merchantID, zoneID, categoryID *uuid.UUID) (*CommissionResolution, error) {
	if orderAmountPaisa < 0 {
		orderAmountPaisa = 0
	}

	effZoneID := zoneID
	effCategoryID := categoryID
	hasMerchantRate := false
	var merchantRate float64

	if merchantID != nil && *merchantID != uuid.Nil {
		var mRow struct {
			ZoneID         *uuid.UUID `gorm:"column:zone_id"`
			CommissionRate float64    `gorm:"column:commission_rate"`
		}
		res := r.db.WithContext(ctx).Raw(`
			SELECT zone_id, COALESCE(commission_rate, 15.00) AS commission_rate
			FROM merchants
			WHERE id = ?
			LIMIT 1
		`, *merchantID).Scan(&mRow)
		if res.Error == nil && res.RowsAffected > 0 {
			hasMerchantRate = true
			merchantRate = mRow.CommissionRate
			if effZoneID == nil && mRow.ZoneID != nil {
				z := *mRow.ZoneID
				effZoneID = &z
			}
		}

		if effCategoryID == nil {
			var cRow struct {
				CategoryID uuid.UUID `gorm:"column:category_id"`
			}
			cRes := r.db.WithContext(ctx).Raw(`
				SELECT category_id
				FROM merchant_category_map
				WHERE merchant_id = ?
				LIMIT 1
			`, *merchantID).Scan(&cRow)
			if cRes.Error == nil && cRes.RowsAffected > 0 && cRow.CategoryID != uuid.Nil {
				c := cRow.CategoryID
				effCategoryID = &c
			}
		}
	}

	var activeRules []CommissionRule
	err := r.db.WithContext(ctx).Table("commission_rules").
		Select(commissionRulesSelect).
		Joins("LEFT JOIN zones ON zones.id = commission_rules.zone_id").
		Joins("LEFT JOIN merchants ON merchants.id = commission_rules.merchant_id").
		Joins("LEFT JOIN merchant_categories ON merchant_categories.id = commission_rules.category_id").
		Where("commission_rules.is_active = true").
		Where("(commission_rules.starts_at IS NULL OR commission_rules.starts_at <= NOW())").
		Where("(commission_rules.ends_at IS NULL OR commission_rules.ends_at >= NOW())").
		Where("commission_rules.min_order <= ?", orderAmountPaisa).
		Order("commission_rules.priority DESC, commission_rules.created_at DESC").
		Scan(&activeRules).Error
	if err != nil {
		return nil, err
	}

	matched := make([]CommissionRule, 0, len(activeRules))
	for _, rule := range activeRules {
		switch rule.RuleType {
		case "global":
			matched = append(matched, rule)
		case "zone":
			if effZoneID != nil && rule.ZoneID != nil && *rule.ZoneID == *effZoneID {
				matched = append(matched, rule)
			}
		case "category":
			if effCategoryID != nil && rule.CategoryID != nil && *rule.CategoryID == *effCategoryID {
				matched = append(matched, rule)
			}
		case "merchant":
			if merchantID != nil && rule.MerchantID != nil && *rule.MerchantID == *merchantID {
				matched = append(matched, rule)
			}
		}
	}

	sort.SliceStable(matched, func(i, j int) bool {
		if matched[i].Priority != matched[j].Priority {
			return matched[i].Priority > matched[j].Priority
		}
		si := commissionRuleSpecificity(matched[i].RuleType)
		sj := commissionRuleSpecificity(matched[j].RuleType)
		if si != sj {
			return si > sj
		}
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})

	out := &CommissionResolution{
		OrderAmountPaisa: orderAmountPaisa,
		EvaluatedCount:   len(activeRules),
	}

	if len(matched) > 0 {
		winner := matched[0]
		out.MatchedRule = &winner
		out.FallbackUsed = false
		out.CommissionPct = winner.CommissionPct
		out.ServiceFeePaisa = winner.ServiceFee
	} else {
		out.FallbackUsed = true
		out.ServiceFeePaisa = 0
		if hasMerchantRate {
			out.CommissionPct = merchantRate
			out.FallbackSource = "merchant_default"
		} else {
			out.CommissionPct = 15.00
			out.FallbackSource = "platform_default"
		}
	}

	out.CommissionAmountPaisa = int64(math.Round(float64(orderAmountPaisa) * out.CommissionPct / 100.0))
	out.NetToMerchantPaisa = orderAmountPaisa - out.CommissionAmountPaisa
	if out.NetToMerchantPaisa < 0 {
		out.NetToMerchantPaisa = 0
	}

	return out, nil
}

func (r *adminRepo) recordOrderCommissionLedger(ctx context.Context, orderID uuid.UUID) {
	if orderID == uuid.Nil {
		return
	}
	var ord struct {
		ID          uuid.UUID  `gorm:"column:id"`
		MerchantID  *uuid.UUID `gorm:"column:merchant_id"`
		TotalAmount int64      `gorm:"column:total_amount"`
	}
	res := r.db.WithContext(ctx).Raw(`
		SELECT id, merchant_id, total_amount
		FROM orders
		WHERE id = ?
		LIMIT 1
	`, orderID).Scan(&ord)
	if res.Error != nil || res.RowsAffected == 0 || ord.MerchantID == nil || *ord.MerchantID == uuid.Nil || ord.TotalAmount <= 0 {
		return
	}

	var existing int64
	if err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FROM merchant_commission_ledger WHERE order_id = ?
	`, orderID).Scan(&existing).Error; err != nil || existing > 0 {
		return
	}

	resolved, err := r.ResolveCommission(ctx, ord.TotalAmount, ord.MerchantID, nil, nil)
	if err != nil || resolved == nil {
		return
	}

	ledger := models.MerchantCommissionLedger{
		ID:              uuid.New(),
		MerchantID:      *ord.MerchantID,
		OrderID:         orderID,
		OrderTotal:      ord.TotalAmount,
		CommissionRate:  resolved.CommissionPct,
		CommissionAmt:   resolved.CommissionAmountPaisa,
		TaxOnCommission: 0,
		NetToMerchant:   resolved.NetToMerchantPaisa,
		CreatedAt:       time.Now().UTC(),
	}
	_ = r.db.WithContext(ctx).Create(&ledger).Error
}

// ── RBAC ────────────────────────────────────────────────────────────

func (r *adminRepo) GetAdminRoles(ctx context.Context) ([]AdminRole, error) {
	var roles []AdminRole
	err := r.db.WithContext(ctx).Order("is_system DESC, name ASC").Find(&roles).Error
	return roles, err
}

func (r *adminRepo) GetAdminRoleByID(ctx context.Context, id uuid.UUID) (*AdminRole, error) {
	var role AdminRole
	err := r.db.WithContext(ctx).First(&role, "id = ?", id).Error
	return &role, err
}

func (r *adminRepo) CreateAdminRole(ctx context.Context, role *AdminRole) error {
	return r.db.WithContext(ctx).Create(role).Error
}

func (r *adminRepo) UpdateAdminRole(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Model(&AdminRole{}).Where("id = ? AND is_system = false", id).Updates(updates).Error
}

func (r *adminRepo) DeleteAdminRole(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&AdminRole{}, "id = ? AND is_system = false", id).Error
}

func (r *adminRepo) GetUserRoles(ctx context.Context, userID uuid.UUID) ([]AdminUserRole, error) {
	var urs []AdminUserRole
	err := r.db.WithContext(ctx).Preload("Role").Preload("User").Where("user_id = ?", userID).Find(&urs).Error
	return urs, err
}

func (r *adminRepo) GetAllUserRoles(ctx context.Context) ([]AdminUserRole, error) {
	var urs []AdminUserRole
	err := r.db.WithContext(ctx).Preload("Role").Preload("User").Order("created_at DESC").Find(&urs).Error
	return urs, err
}

func (r *adminRepo) AssignRole(ctx context.Context, ur *AdminUserRole) error {
	return r.db.WithContext(ctx).Create(ur).Error
}

func (r *adminRepo) RevokeRole(ctx context.Context, userID, roleID uuid.UUID) error {
	return r.db.WithContext(ctx).Where("user_id = ? AND role_id = ?", userID, roleID).Delete(&AdminUserRole{}).Error
}

// ── Approval Workflows ──────────────────────────────────────────────

func (r *adminRepo) GetApprovalRequests(ctx context.Context, status string, limit int) ([]ApprovalRequest, error) {
	if limit <= 0 {
		limit = 20
	}
	q := r.db.WithContext(ctx).Preload("Requester").Preload("Votes.Voter").Order("created_at DESC").Limit(limit)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var reqs []ApprovalRequest
	err := q.Find(&reqs).Error
	return reqs, err
}

func (r *adminRepo) GetApprovalRequestByID(ctx context.Context, id uuid.UUID) (*ApprovalRequest, error) {
	var req ApprovalRequest
	err := r.db.WithContext(ctx).Preload("Requester").Preload("Votes.Voter").First(&req, "id = ?", id).Error
	return &req, err
}

func (r *adminRepo) CreateApprovalRequest(ctx context.Context, req *ApprovalRequest) error {
	return r.db.WithContext(ctx).Create(req).Error
}

func (r *adminRepo) CastApprovalVote(ctx context.Context, vote *ApprovalVote) error {
	tx := r.db.WithContext(ctx).Begin()
	if err := tx.Create(vote).Error; err != nil {
		tx.Rollback()
		return err
	}

	var req ApprovalRequest
	if err := tx.First(&req, "id = ?", vote.RequestID).Error; err != nil {
		tx.Rollback()
		return err
	}

	if vote.Vote == "approve" {
		req.CurrentApprovals++
		if req.CurrentApprovals >= req.RequiredApprovals {
			req.Status = "approved"
			now := time.Now().UTC()
			req.ResolvedAt = &now
		}
	} else {
		req.Status = "rejected"
		now := time.Now().UTC()
		req.ResolvedAt = &now
	}
	req.UpdatedAt = time.Now().UTC()

	if err := tx.Save(&req).Error; err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit().Error
}

// ── Surge Pricing ───────────────────────────────────────────────────

func (r *adminRepo) GetSurgeZones(ctx context.Context) ([]SurgeZone, error) {
	var zones []SurgeZone
	err := r.db.WithContext(ctx).Table("surge_zones").
		Select("surge_zones.*, COALESCE(zones.name, '') AS zone_name").
		Joins("LEFT JOIN zones ON zones.id = surge_zones.zone_id").
		Order("surge_zones.is_active DESC, surge_zones.created_at DESC").
		Scan(&zones).Error
	if zones == nil {
		zones = []SurgeZone{}
	}
	return zones, err
}

func (r *adminRepo) CreateSurgeZone(ctx context.Context, sz *SurgeZone) error {
	return r.db.WithContext(ctx).Create(sz).Error
}

func (r *adminRepo) UpdateSurgeZone(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Model(&SurgeZone{}).Where("id = ?", id).Updates(updates).Error
}

func (r *adminRepo) DeleteSurgeZone(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&SurgeZone{}, "id = ?", id).Error
}

// ── Pricing Config ──────────────────────────────────────────────────

func (r *adminRepo) GetPricingConfigs(ctx context.Context) ([]PricingConfig, error) {
	var cfgs []PricingConfig
	err := r.db.WithContext(ctx).Table("pricing_configs").
		Select("pricing_configs.*, COALESCE(zones.name, '') AS zone_name").
		Joins("LEFT JOIN zones ON zones.id = pricing_configs.zone_id").
		Order("pricing_configs.config_type ASC, pricing_configs.is_active DESC, pricing_configs.created_at DESC").
		Scan(&cfgs).Error
	if cfgs == nil {
		cfgs = []PricingConfig{}
	}
	return cfgs, err
}

func (r *adminRepo) CreatePricingConfig(ctx context.Context, cfg *PricingConfig) error {
	return r.db.WithContext(ctx).Create(cfg).Error
}

func (r *adminRepo) UpdatePricingConfig(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Model(&PricingConfig{}).Where("id = ?", id).Updates(updates).Error
}

func (r *adminRepo) DeletePricingConfig(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&PricingConfig{}, "id = ?", id).Error
}

// ── Refund Claims (Unified Engine) ──────────────────────────────────

const unifiedRefundsCTE = `
WITH unified AS (
	SELECT
		r.id,
		'refund'::text AS source,
		('RF-' || UPPER(LEFT(REPLACE(r.id::text, '-', ''), 8))) AS refund_number,
		r.order_id,
		COALESCE(o.order_number, '') AS order_number,
		COALESCE(o.total_amount, 0) AS order_total,
		COALESCE(o.payment_method, '') AS payment_method,
		NULL::uuid AS support_ticket_id,
		r.user_id,
		COALESCE(u.full_name, '') AS customer_name,
		COALESCE(u.phone, '') AS customer_phone,
		COALESCE(u.email, '') AS customer_email,
		r.amount AS amount,
		COALESCE(r.approved_amount, 0) AS approved_amount,
		COALESCE(r.reason, '') AS reason,
		r.status AS status,
		COALESCE(NULLIF(r.refund_to, ''), 'wallet') AS refund_method,
		COALESCE(r.review_notes, '') AS review_notes,
		r.approved_by AS reviewed_by,
		COALESCE(rev.full_name, '') AS reviewer_name,
		r.processed_at AS processed_at,
		r.created_at AS created_at
	FROM refunds r
	LEFT JOIN users u ON u.id = r.user_id
	LEFT JOIN orders o ON o.id = r.order_id
	LEFT JOIN users rev ON rev.id = r.approved_by

	UNION ALL

	SELECT
		rc.id,
		'refund_claim'::text AS source,
		('RC-' || UPPER(LEFT(REPLACE(rc.id::text, '-', ''), 8))) AS refund_number,
		rc.order_id,
		COALESCE(o.order_number, '') AS order_number,
		COALESCE(o.total_amount, 0) AS order_total,
		COALESCE(o.payment_method, '') AS payment_method,
		rc.support_ticket_id,
		rc.user_id,
		COALESCE(u.full_name, '') AS customer_name,
		COALESCE(u.phone, '') AS customer_phone,
		COALESCE(u.email, '') AS customer_email,
		rc.requested_amount AS amount,
		COALESCE(rc.approved_amount, 0) AS approved_amount,
		COALESCE(rc.reason, '') AS reason,
		rc.status AS status,
		COALESCE(NULLIF(rc.refund_method, ''), 'wallet') AS refund_method,
		COALESCE(rc.review_notes, '') AS review_notes,
		rc.approved_by_id AS reviewed_by,
		COALESCE(rev.full_name, '') AS reviewer_name,
		rc.credited_at AS processed_at,
		rc.created_at AS created_at
	FROM refund_claims rc
	LEFT JOIN users u ON u.id = rc.user_id
	LEFT JOIN orders o ON o.id = rc.order_id
	LEFT JOIN users rev ON rev.id = rc.approved_by_id
)
`

func (r *adminRepo) GetUnifiedRefunds(ctx context.Context, q RefundListQuery) (*RefundListResponse, error) {
	limit := q.Limit
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}

	// 1. Unfiltered global stats across both tables so badge counts & totals remain accurate
	var stats RefundStats
	if err := r.db.WithContext(ctx).Raw(`
		WITH all_refunds AS (
			SELECT status, amount, COALESCE(approved_amount, 0) AS approved_amount FROM refunds
			UNION ALL
			SELECT status, requested_amount AS amount, COALESCE(approved_amount, 0) AS approved_amount FROM refund_claims
		)
		SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE status = 'pending') AS pending,
			COUNT(*) FILTER (WHERE status = 'approved') AS approved,
			COUNT(*) FILTER (WHERE status = 'completed') AS completed,
			COUNT(*) FILTER (WHERE status = 'rejected') AS rejected,
			COALESCE(SUM(CASE WHEN status IN ('approved', 'completed') THEN (CASE WHEN approved_amount > 0 THEN approved_amount ELSE amount END) ELSE 0 END), 0) AS total_refunded_paisa,
			COALESCE(SUM(CASE WHEN status = 'pending' THEN amount ELSE 0 END), 0) AS pending_amount_paisa
		FROM all_refunds
	`).Scan(&stats).Error; err != nil {
		return nil, err
	}

	// 2. Build dynamic WHERE clauses for filtered list & filtered total
	var conds []string
	var args []interface{}

	if st := strings.ToLower(strings.TrimSpace(q.Status)); st != "" && st != "all" {
		if st == "approved_or_completed" {
			conds = append(conds, "status IN ('approved', 'completed')")
		} else {
			conds = append(conds, "status = ?")
			args = append(args, st)
		}
	}

	if src := strings.ToLower(strings.TrimSpace(q.Source)); src != "" && src != "all" {
		conds = append(conds, "source = ?")
		args = append(args, src)
	}

	if search := strings.TrimSpace(q.Search); search != "" {
		pat := "%" + strings.ToLower(search) + "%"
		conds = append(conds, `(LOWER(refund_number) LIKE ? OR LOWER(order_number) LIKE ? OR LOWER(customer_name) LIKE ? OR LOWER(customer_phone) LIKE ? OR LOWER(customer_email) LIKE ? OR LOWER(reason) LIKE ?)`)
		args = append(args, pat, pat, pat, pat, pat, pat)
	}

	whereClause := ""
	if len(conds) > 0 {
		whereClause = " WHERE " + strings.Join(conds, " AND ")
	}

	var total int64
	if err := r.db.WithContext(ctx).Raw(
		unifiedRefundsCTE+"SELECT COUNT(*) FROM unified"+whereClause,
		args...,
	).Scan(&total).Error; err != nil {
		return nil, err
	}

	listArgs := append(append([]interface{}{}, args...), limit)
	var items []UnifiedRefundItem
	if err := r.db.WithContext(ctx).Raw(
		unifiedRefundsCTE+"SELECT * FROM unified"+whereClause+" ORDER BY created_at DESC LIMIT ?",
		listArgs...,
	).Scan(&items).Error; err != nil {
		return nil, err
	}
	if items == nil {
		items = []UnifiedRefundItem{}
	}

	return &RefundListResponse{
		Refunds: items,
		Total:   total,
		Stats:   stats,
	}, nil
}

func (r *adminRepo) GetUnifiedRefundByID(ctx context.Context, id uuid.UUID, sourceHint string) (*UnifiedRefundItem, error) {
	where := " WHERE id = ?"
	args := []interface{}{id}
	if src := strings.ToLower(strings.TrimSpace(sourceHint)); src == "refund" || src == "refund_claim" {
		where += " AND source = ?"
		args = append(args, src)
	}
	var items []UnifiedRefundItem
	if err := r.db.WithContext(ctx).Raw(
		unifiedRefundsCTE+"SELECT * FROM unified"+where+" LIMIT 1",
		args...,
	).Scan(&items).Error; err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, ErrRefundNotFound
	}
	return &items[0], nil
}

func (r *adminRepo) ReviewUnifiedRefund(ctx context.Context, id uuid.UUID, req *ReviewRefundRequest, reviewerID uuid.UUID, clientIP, userAgent string) (*ReviewRefundResponse, error) {
	sourceHint := strings.ToLower(strings.TrimSpace(req.Source))
	if sourceHint != "" && sourceHint != "refund" && sourceHint != "refund_claim" {
		return nil, fmt.Errorf("%w: invalid source %q (expected 'refund' or 'refund_claim')", ErrValidation, req.Source)
	}

	actionStatus := strings.ToLower(strings.TrimSpace(req.Status))
	if actionStatus != "approved" && actionStatus != "rejected" {
		return nil, fmt.Errorf("%w: invalid status %q (expected 'approved' or 'rejected')", ErrValidation, req.Status)
	}

	reviewNotes := strings.TrimSpace(req.ReviewNotes)
	now := time.Now().UTC()

	var (
		foundSource    string
		finalStatus    string
		approvedAmt    int64
		walletCredited bool
		walletBalance  *int64
	)

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		type refundRecord struct {
			ID             uuid.UUID  `gorm:"column:id"`
			OrderID        *uuid.UUID `gorm:"column:order_id"`
			UserID         uuid.UUID  `gorm:"column:user_id"`
			Amount         int64      `gorm:"column:amount"`
			ApprovedAmount int64      `gorm:"column:approved_amount"`
			Status         string     `gorm:"column:status"`
			Reason         string     `gorm:"column:reason"`
			RefundMethod   string     `gorm:"column:refund_method"`
		}

		var rec refundRecord
		found := false

		if sourceHint == "" || sourceHint == "refund" {
			res := tx.Raw(`
				SELECT id, order_id, user_id, amount,
				       COALESCE(approved_amount, 0) AS approved_amount,
				       status, COALESCE(reason, '') AS reason,
				       COALESCE(NULLIF(refund_to, ''), 'wallet') AS refund_method
				FROM refunds
				WHERE id = ?
				FOR UPDATE
			`, id).Scan(&rec)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected > 0 {
				found = true
				foundSource = "refund"
			}
		}

		if !found && (sourceHint == "" || sourceHint == "refund_claim") {
			res := tx.Raw(`
				SELECT id, order_id, user_id, requested_amount AS amount,
				       COALESCE(approved_amount, 0) AS approved_amount,
				       status, COALESCE(reason, '') AS reason,
				       COALESCE(NULLIF(refund_method, ''), 'wallet') AS refund_method
				FROM refund_claims
				WHERE id = ?
				FOR UPDATE
			`, id).Scan(&rec)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected > 0 {
				found = true
				foundSource = "refund_claim"
			}
		}

		if !found {
			return ErrRefundNotFound
		}

		// Idempotency guard
		if strings.ToLower(strings.TrimSpace(rec.Status)) != "pending" {
			return ErrRefundAlreadyProcessed
		}

		oldVal := map[string]interface{}{
			"status":          rec.Status,
			"amount":          rec.Amount,
			"approved_amount": rec.ApprovedAmount,
			"refund_method":   rec.RefundMethod,
		}

		var orderNumber string
		var orderTotal int64
		var orderStatus string
		hasOrder := false
		if rec.OrderID != nil && *rec.OrderID != uuid.Nil {
			var ordRow struct {
				OrderNumber string `gorm:"column:order_number"`
				TotalAmount int64  `gorm:"column:total_amount"`
				Status      string `gorm:"column:status"`
			}
			oRes := tx.Raw(`
				SELECT order_number, total_amount, status
				FROM orders
				WHERE id = ?
				LIMIT 1
			`, *rec.OrderID).Scan(&ordRow)
			if oRes.Error == nil && oRes.RowsAffected > 0 {
				hasOrder = true
				orderNumber = ordRow.OrderNumber
				orderTotal = ordRow.TotalAmount
				orderStatus = ordRow.Status
			}
		}

		var reviewerPtr *uuid.UUID
		if reviewerID != uuid.Nil {
			reviewerPtr = &reviewerID
		}

		if actionStatus == "approved" {
			if req.ApprovedAmount == nil || *req.ApprovedAmount <= 0 {
				approvedAmt = rec.Amount
			} else {
				approvedAmt = *req.ApprovedAmount
			}
			if approvedAmt > rec.Amount {
				return fmt.Errorf("%w: approved_amount (%d) cannot exceed requested amount (%d)", ErrValidation, approvedAmt, rec.Amount)
			}
			if approvedAmt <= 0 {
				return fmt.Errorf("%w: approved_amount must be greater than zero", ErrValidation)
			}

			if foundSource == "refund" {
				finalStatus = "completed"
				if err := tx.Exec(`
					UPDATE refunds
					SET status = 'completed',
					    approved_amount = ?,
					    approved_by = ?,
					    review_notes = ?,
					    processed_at = ?,
					    updated_at = ?
					WHERE id = ?
				`, approvedAmt, reviewerPtr, reviewNotes, now, now, id).Error; err != nil {
					return err
				}
			} else {
				finalStatus = "approved"
				if err := tx.Exec(`
					UPDATE refund_claims
					SET status = 'approved',
					    approved_amount = ?,
					    approved_by_id = ?,
					    review_notes = ?,
					    credited_at = ?,
					    updated_at = ?
					WHERE id = ?
				`, approvedAmt, reviewerPtr, reviewNotes, now, now, id).Error; err != nil {
					return err
				}
			}

			// Wallet credit when refund_method != 'original'
			if strings.ToLower(strings.TrimSpace(rec.RefundMethod)) != "original" {
				var wRow struct {
					ID      uuid.UUID `gorm:"column:id"`
					Balance int64     `gorm:"column:balance"`
				}
				if err := tx.Raw(`
					INSERT INTO wallets (id, user_id, balance, currency, is_active, created_at, updated_at)
					VALUES (gen_random_uuid(), ?, ?, 'BDT', true, ?, ?)
					ON CONFLICT (user_id) DO UPDATE
					SET balance = wallets.balance + EXCLUDED.balance, updated_at = EXCLUDED.updated_at
					RETURNING id, balance
				`, rec.UserID, approvedAmt, now, now).Scan(&wRow).Error; err != nil {
					return err
				}

				desc := fmt.Sprintf("Refund credited (৳%.2f)", FromPaisa(approvedAmt))
				if orderNumber != "" {
					desc = fmt.Sprintf("Refund credited (৳%.2f) for order %s", FromPaisa(approvedAmt), orderNumber)
				}
				if err := tx.Exec(`
					INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
					VALUES (?, ?, 'refund', ?, ?, ?, ?, ?, ?)
				`, uuid.New(), wRow.ID, approvedAmt, wRow.Balance, foundSource, id, desc, now).Error; err != nil {
					return err
				}

				walletCredited = true
				bal := wRow.Balance
				walletBalance = &bal
			}

			// Order payment_status update + order_status_history entry
			if hasOrder && rec.OrderID != nil {
				newPayStatus := "partially_refunded"
				if approvedAmt >= orderTotal {
					newPayStatus = "refunded"
				}
				if err := tx.Exec(`
					UPDATE orders
					SET payment_status = ?, updated_at = ?
					WHERE id = ?
				`, newPayStatus, now, *rec.OrderID).Error; err != nil {
					return err
				}

				role := "admin"
				histNote := fmt.Sprintf("Refund of ৳%.2f approved (%s)", FromPaisa(approvedAmt), foundSource)
				if walletCredited {
					histNote += " and credited to customer wallet"
				}
				if reviewNotes != "" {
					histNote += " — " + reviewNotes
				}
				hist := models.OrderStatusHistory{
					ID:            uuid.New(),
					OrderID:       *rec.OrderID,
					Status:        orderStatus,
					ChangedBy:     reviewerPtr,
					ChangedByRole: &role,
					Note:          &histNote,
					CreatedAt:     now,
				}
				if err := tx.Create(&hist).Error; err != nil {
					return err
				}
			}

			// Customer in-app notification
			notifBody := fmt.Sprintf("Your refund of ৳%.2f has been approved", FromPaisa(approvedAmt))
			if orderNumber != "" {
				notifBody += fmt.Sprintf(" for order %s", orderNumber)
			}
			if walletCredited {
				notifBody += " and credited to your KAZI Wallet."
			} else {
				notifBody += " and will be refunded to your original payment method."
			}
			notifData, _ := json.Marshal(map[string]interface{}{
				"refund_id":       id,
				"source":          foundSource,
				"order_id":        rec.OrderID,
				"order_number":    orderNumber,
				"approved_amount": approvedAmt,
				"wallet_credited": walletCredited,
				"status":          finalStatus,
			})
			if err := tx.Exec(`
				INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, created_at)
				VALUES (?, ?, 'refund_approved', ?, ?, ?::jsonb, 'in_app', false, ?)
			`, uuid.New(), rec.UserID, "Refund Approved", notifBody, string(notifData), now).Error; err != nil {
				return err
			}
		} else {
			finalStatus = "rejected"
			approvedAmt = 0
			if foundSource == "refund" {
				if err := tx.Exec(`
					UPDATE refunds
					SET status = 'rejected',
					    approved_by = ?,
					    review_notes = ?,
					    processed_at = ?,
					    updated_at = ?
					WHERE id = ?
				`, reviewerPtr, reviewNotes, now, now, id).Error; err != nil {
					return err
				}
			} else {
				if err := tx.Exec(`
					UPDATE refund_claims
					SET status = 'rejected',
					    approved_by_id = ?,
					    review_notes = ?,
					    updated_at = ?
					WHERE id = ?
				`, reviewerPtr, reviewNotes, now, id).Error; err != nil {
					return err
				}
			}

			// Customer rejection notification
			notifBody := fmt.Sprintf("Your refund request of ৳%.2f was rejected.", FromPaisa(rec.Amount))
			if orderNumber != "" {
				notifBody = fmt.Sprintf("Your refund request of ৳%.2f for order %s was rejected.", FromPaisa(rec.Amount), orderNumber)
			}
			if reviewNotes != "" {
				notifBody += " Reason: " + reviewNotes
			}
			notifData, _ := json.Marshal(map[string]interface{}{
				"refund_id":    id,
				"source":       foundSource,
				"order_id":     rec.OrderID,
				"order_number": orderNumber,
				"status":       "rejected",
				"review_notes": reviewNotes,
			})
			if err := tx.Exec(`
				INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, created_at)
				VALUES (?, ?, 'refund_rejected', ?, ?, ?::jsonb, 'in_app', false, ?)
			`, uuid.New(), rec.UserID, "Refund Request Rejected", notifBody, string(notifData), now).Error; err != nil {
				return err
			}
		}

		// Audit log entry inside transaction
		newVal := map[string]interface{}{
			"status":          finalStatus,
			"approved_amount": approvedAmt,
			"wallet_credited": walletCredited,
			"review_notes":    reviewNotes,
			"source":          foundSource,
		}
		if err := insertAuditLog(tx, reviewerID, "admin.refund.review", foundSource, &id, oldVal, newVal, clientIP, userAgent); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	updatedItem, _ := r.GetUnifiedRefundByID(ctx, id, foundSource)
	return &ReviewRefundResponse{
		ID:             id,
		Source:         foundSource,
		Status:         finalStatus,
		ApprovedAmount: approvedAmt,
		WalletCredited: walletCredited,
		WalletBalance:  walletBalance,
		ReviewNotes:    reviewNotes,
		Refund:         updatedItem,
	}, nil
}

// ── Support Tickets ─────────────────────────────────────────────────

func (r *adminRepo) GetSupportTickets(ctx context.Context, status string, limit int) ([]SupportTicket, error) {
	if limit <= 0 {
		limit = 20
	}
	q := r.db.WithContext(ctx).Preload("User").Order("CASE priority WHEN 'urgent' THEN 1 WHEN 'high' THEN 2 WHEN 'medium' THEN 3 ELSE 4 END, created_at DESC").Limit(limit)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var tickets []SupportTicket
	err := q.Find(&tickets).Error
	return tickets, err
}

func (r *adminRepo) GetSupportTicketByID(ctx context.Context, id uuid.UUID) (*SupportTicket, error) {
	var t SupportTicket
	err := r.db.WithContext(ctx).Preload("User").Preload("Messages.Sender").First(&t, "id = ?", id).Error
	return &t, err
}

func (r *adminRepo) CreateSupportTicket(ctx context.Context, ticket *SupportTicket) error {
	return r.db.WithContext(ctx).Create(ticket).Error
}

func (r *adminRepo) UpdateSupportTicket(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Model(&SupportTicket{}).Where("id = ?", id).Updates(updates).Error
}

func (r *adminRepo) AddTicketMessage(ctx context.Context, msg *SupportTicketMessage) error {
	return r.db.WithContext(ctx).Create(msg).Error
}

// ── Banners ─────────────────────────────────────────────────────────

func (r *adminRepo) GetBanners(ctx context.Context) ([]Banner, error) {
	var banners []Banner
	err := r.db.WithContext(ctx).Order("position, sort_order ASC, created_at DESC").Find(&banners).Error
	return banners, err
}

func (r *adminRepo) CreateBanner(ctx context.Context, b *Banner) error {
	return r.db.WithContext(ctx).Create(b).Error
}

func (r *adminRepo) UpdateBanner(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Model(&Banner{}).Where("id = ?", id).Updates(updates).Error
}

func (r *adminRepo) DeleteBanner(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&Banner{}, "id = ?", id).Error
}

// ── Campaigns ───────────────────────────────────────────────────────

func (r *adminRepo) GetCampaigns(ctx context.Context) ([]Campaign, error) {
	var campaigns []Campaign
	err := r.db.WithContext(ctx).Order("created_at DESC").Find(&campaigns).Error
	return campaigns, err
}

func (r *adminRepo) CreateCampaign(ctx context.Context, c *Campaign) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *adminRepo) UpdateCampaign(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Model(&Campaign{}).Where("id = ?", id).Updates(updates).Error
}

func (r *adminRepo) DeleteCampaign(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&Campaign{}, "id = ?", id).Error
}

// ── Anomaly Alerts ──────────────────────────────────────────────────

func (r *adminRepo) GetAnomalyAlerts(ctx context.Context, acknowledged *bool, limit int) ([]AnomalyAlert, error) {
	if limit <= 0 {
		limit = 50
	}
	q := r.db.WithContext(ctx).Order("created_at DESC").Limit(limit)
	if acknowledged != nil {
		q = q.Where("is_acknowledged = ?", *acknowledged)
	}
	var alerts []AnomalyAlert
	err := q.Find(&alerts).Error
	return alerts, err
}

func (r *adminRepo) AcknowledgeAlert(ctx context.Context, id, userID uuid.UUID) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&AnomalyAlert{}).Where("id = ?", id).Updates(map[string]interface{}{
		"is_acknowledged": true,
		"acknowledged_by": userID,
		"acknowledged_at": now,
	}).Error
}

// ── Profitability ───────────────────────────────────────────────────

func (r *adminRepo) GetProfitabilitySummary(ctx context.Context, days int) (*ProfitabilitySummary, error) {
	if days < 1 {
		days = 30
	}
	if days > 3650 {
		days = 3650
	}
	since := time.Now().UTC().AddDate(0, 0, -days)
	s := &ProfitabilitySummary{}

	// 1. Delivered orders GMV, delivery fees, service fees, discounts, and count
	var ordAgg struct {
		TotalGMV          int64 `gorm:"column:total_gmv"`
		OrderCount        int   `gorm:"column:order_count"`
		AvgOrderValue     int64 `gorm:"column:avg_order_value"`
		TotalDeliveryFees int64 `gorm:"column:total_delivery_fees"`
		TotalServiceFees  int64 `gorm:"column:total_service_fees"`
		TotalDiscounts    int64 `gorm:"column:total_discounts"`
	}
	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(total_amount), 0)::bigint AS total_gmv,
		       COUNT(*)::int AS order_count,
		       CASE WHEN COUNT(*) > 0 THEN (COALESCE(SUM(total_amount), 0) / COUNT(*))::bigint ELSE 0::bigint END AS avg_order_value,
		       COALESCE(SUM(delivery_fee), 0)::bigint AS total_delivery_fees,
		       COALESCE(SUM(service_fee), 0)::bigint AS total_service_fees,
		       COALESCE(SUM(discount_amount), 0)::bigint AS total_discounts
		FROM orders
		WHERE status = 'delivered' AND created_at >= ?
	`, since).Scan(&ordAgg)

	s.TotalGMV = ordAgg.TotalGMV
	s.OrderCount = ordAgg.OrderCount
	s.AvgOrderValue = ordAgg.AvgOrderValue
	s.TotalDeliveryFees = ordAgg.TotalDeliveryFees
	s.TotalServiceFees = ordAgg.TotalServiceFees
	s.TotalDiscounts = ordAgg.TotalDiscounts

	// 2. Commission: prefer actual ledger entries per order, fallback to 15% of subtotal for delivered orders lacking a ledger row
	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(COALESCE(l.commission_amt, (o.subtotal * 15 / 100)::bigint)), 0)::bigint
		FROM orders o
		LEFT JOIN merchant_commission_ledger l ON l.order_id = o.id
		WHERE o.status = 'delivered' AND o.created_at >= ?
	`, since).Scan(&s.TotalCommission)

	// 3. Merchant payouts (completed vs pending — settlement cashflow, separate from platform P&L)
	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(net_amount), 0)::bigint FROM merchant_payouts WHERE status = 'completed' AND created_at >= ?
	`, since).Scan(&s.TotalPayouts)
	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(net_amount), 0)::bigint FROM merchant_payouts WHERE status IN ('pending', 'processing') AND created_at >= ?
	`, since).Scan(&s.PendingPayouts)

	// 4. Refunds: approved refund_claims + directly refunded orders not already in approved refund_claims
	var claimRefunds, orderRefunds int64
	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(COALESCE(NULLIF(approved_amount, 0), requested_amount)), 0)::bigint
		FROM refund_claims
		WHERE status = 'approved' AND created_at >= ?
	`, since).Scan(&claimRefunds)
	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(total_amount), 0)::bigint
		FROM orders
		WHERE status = 'refunded' AND created_at >= ?
		  AND id NOT IN (SELECT order_id FROM refund_claims WHERE status = 'approved')
	`, since).Scan(&orderRefunds)
	s.TotalRefunds = claimRefunds + orderRefunds

	// 5. Reconciled Platform Net Revenue & Merchant Gross Payable
	s.NetRevenue = s.TotalCommission + s.TotalServiceFees + s.TotalDeliveryFees - s.TotalDiscounts - s.TotalRefunds
	s.MerchantGrossPayable = s.TotalGMV - s.TotalDeliveryFees - s.TotalServiceFees - s.TotalCommission
	if s.MerchantGrossPayable < 0 {
		s.MerchantGrossPayable = 0
	}
	if s.TotalGMV > 0 {
		s.ContributionMargin = float64(s.NetRevenue) / float64(s.TotalGMV) * 100
	}

	// 6. Real daily trend (up to last 14 days within selected window)
	chartDays := days
	if chartDays > 14 {
		chartDays = 14
	}
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	trend := make([]ProfitabilityDayPoint, 0, chartDays)
	for i := chartDays - 1; i >= 0; i-- {
		dayStart := todayStart.AddDate(0, 0, -i)
		dayEnd := dayStart.AddDate(0, 0, 1)
		var row struct {
			GMV        int64 `gorm:"column:gmv"`
			NetRevenue int64 `gorm:"column:net_revenue"`
			Orders     int64 `gorm:"column:orders"`
		}
		r.db.WithContext(ctx).Raw(`
			SELECT COALESCE(SUM(o.total_amount), 0)::bigint AS gmv,
			       COALESCE(SUM(COALESCE(l.commission_amt, (o.subtotal * 15 / 100)::bigint) + o.service_fee + o.delivery_fee - o.discount_amount), 0)::bigint AS net_revenue,
			       COUNT(*)::bigint AS orders
			FROM orders o
			LEFT JOIN merchant_commission_ledger l ON l.order_id = o.id
			WHERE o.status = 'delivered' AND o.created_at >= ? AND o.created_at < ?
		`, dayStart, dayEnd).Scan(&row)

		trend = append(trend, ProfitabilityDayPoint{
			Date:       dayStart.Format("Jan 2"),
			GMV:        row.GMV,
			NetRevenue: row.NetRevenue,
			Orders:     row.Orders,
		})
	}
	s.DailyTrend = trend

	return s, nil
}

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

func (r *adminRepo) GenerateTicketNumber(ctx context.Context) string {
	return fmt.Sprintf("TKT-%d", time.Now().UnixMilli()%100000000)
}
