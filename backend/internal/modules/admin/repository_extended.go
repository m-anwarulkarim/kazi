package admin

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

// ── Commission Rules ────────────────────────────────────────────────

func (r *adminRepo) GetCommissionRules(ctx context.Context) ([]CommissionRule, error) {
	var rules []CommissionRule
	err := r.db.WithContext(ctx).Order("priority DESC, created_at DESC").Find(&rules).Error
	return rules, err
}

func (r *adminRepo) CreateCommissionRule(ctx context.Context, rule *CommissionRule) error {
	return r.db.WithContext(ctx).Create(rule).Error
}

func (r *adminRepo) UpdateCommissionRule(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Model(&CommissionRule{}).Where("id = ?", id).Updates(updates).Error
}

func (r *adminRepo) DeleteCommissionRule(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&CommissionRule{}, "id = ?", id).Error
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
	err := r.db.WithContext(ctx).Order("created_at DESC").Find(&zones).Error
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
	err := r.db.WithContext(ctx).Order("config_type, created_at DESC").Find(&cfgs).Error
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

// ── Refund Claims ───────────────────────────────────────────────────

func (r *adminRepo) GetRefundClaims(ctx context.Context, status string, limit int) ([]RefundClaim, error) {
	if limit <= 0 {
		limit = 20
	}
	q := r.db.WithContext(ctx).Preload("User").Order("created_at DESC").Limit(limit)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var claims []RefundClaim
	err := q.Find(&claims).Error
	return claims, err
}

func (r *adminRepo) GetRefundClaimByID(ctx context.Context, id uuid.UUID) (*RefundClaim, error) {
	var c RefundClaim
	err := r.db.WithContext(ctx).Preload("User").First(&c, "id = ?", id).Error
	return &c, err
}

func (r *adminRepo) UpdateRefundClaim(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Model(&RefundClaim{}).Where("id = ?", id).Updates(updates).Error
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
	since := time.Now().UTC().AddDate(0, 0, -days)
	s := &ProfitabilitySummary{}

	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(total_amount), 0) AS total_gmv,
		       COUNT(*) AS order_count,
		       CASE WHEN COUNT(*) > 0 THEN COALESCE(SUM(total_amount), 0) / COUNT(*) ELSE 0 END AS avg_order_value
		FROM orders WHERE status = 'delivered' AND created_at >= ?`, since).Scan(s)

	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(commission_amt), 0) FROM merchant_commission_ledger WHERE created_at >= ?`, since).Scan(&s.TotalCommission)

	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(delivery_fee), 0) FROM orders WHERE status = 'delivered' AND created_at >= ?`, since).Scan(&s.TotalDeliveryFees)

	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(net_amount), 0) FROM merchant_payouts WHERE status = 'completed' AND created_at >= ?`, since).Scan(&s.TotalPayouts)

	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(COALESCE(NULLIF(approved_amount, 0), requested_amount)), 0) FROM refund_claims WHERE status = 'approved' AND created_at >= ?`, since).Scan(&s.TotalRefunds)

	s.NetRevenue = s.TotalCommission + s.TotalDeliveryFees - s.TotalRefunds
	if s.TotalGMV > 0 {
		s.ContributionMargin = float64(s.NetRevenue) / float64(s.TotalGMV) * 100
	}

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

func (r *adminRepo) GetMerchantApplications(ctx context.Context, status string, limit int) ([]models.MerchantOnboardingApplication, error) {
	if limit <= 0 {
		limit = 20
	}
	q := r.db.WithContext(ctx).Order("created_at DESC").Limit(limit)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var apps []models.MerchantOnboardingApplication
	err := q.Find(&apps).Error
	return apps, err
}

func (r *adminRepo) GenerateTicketNumber(ctx context.Context) string {
	return fmt.Sprintf("TKT-%d", time.Now().UnixMilli()%100000000)
}
