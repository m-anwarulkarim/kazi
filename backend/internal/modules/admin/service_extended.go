package admin

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

func mustJSON(v interface{}) models.JSON {
	b, _ := json.Marshal(v)
	return models.JSON(b)
}

// ── Commission Rules ────────────────────────────────────────────────

func (s *adminService) GetCommissionRules(ctx context.Context) ([]CommissionRule, error) {
	return s.repo.GetCommissionRules(ctx)
}

func (s *adminService) CreateCommissionRule(ctx context.Context, req *CreateCommissionRuleRequest, userID uuid.UUID) (*CommissionRule, error) {
	rule := &CommissionRule{
		Name:          req.Name,
		RuleType:      req.RuleType,
		ZoneID:        req.ZoneID,
		MerchantID:    req.MerchantID,
		CategoryID:    req.CategoryID,
		CommissionPct: req.CommissionPct,
		ServiceFee:    req.ServiceFee,
		MinOrder:      req.MinOrder,
		Priority:      req.Priority,
		IsActive:      true,
		StartsAt:      req.StartsAt,
		EndsAt:        req.EndsAt,
		CreatedBy:     &userID,
	}
	return rule, s.repo.CreateCommissionRule(ctx, rule)
}

func (s *adminService) UpdateCommissionRule(ctx context.Context, id uuid.UUID, req *UpdateCommissionRuleRequest) error {
	updates := make(map[string]interface{})
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.CommissionPct != nil {
		updates["commission_pct"] = *req.CommissionPct
	}
	if req.ServiceFee != nil {
		updates["service_fee"] = *req.ServiceFee
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if req.Priority != nil {
		updates["priority"] = *req.Priority
	}
	return s.repo.UpdateCommissionRule(ctx, id, updates)
}

func (s *adminService) DeleteCommissionRule(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteCommissionRule(ctx, id)
}

// ── RBAC ────────────────────────────────────────────────────────────

func (s *adminService) GetAdminRoles(ctx context.Context) ([]AdminRole, error) {
	return s.repo.GetAdminRoles(ctx)
}

func (s *adminService) CreateAdminRole(ctx context.Context, req *CreateRoleRequest) (*AdminRole, error) {
	role := &AdminRole{
		Name:        req.Name,
		DisplayName: req.DisplayName,
		Permissions: mustJSON(req.Permissions),
		IsSystem:    false,
	}
	if req.Description != "" {
		role.Description = &req.Description
	}
	return role, s.repo.CreateAdminRole(ctx, role)
}

func (s *adminService) UpdateAdminRole(ctx context.Context, id uuid.UUID, req *UpdateRoleRequest) error {
	updates := make(map[string]interface{})
	if req.DisplayName != "" {
		updates["display_name"] = req.DisplayName
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.Permissions != nil {
		updates["permissions"] = mustJSON(req.Permissions)
	}
	return s.repo.UpdateAdminRole(ctx, id, updates)
}

func (s *adminService) DeleteAdminRole(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteAdminRole(ctx, id)
}

func (s *adminService) GetAllUserRoles(ctx context.Context) ([]AdminUserRole, error) {
	return s.repo.GetAllUserRoles(ctx)
}

func (s *adminService) AssignRole(ctx context.Context, req *AssignRoleRequest, assignedBy uuid.UUID) error {
	userID, err := s.repo.ResolveUserIDByIdentifier(ctx, req.UserID)
	if err != nil {
		return err
	}
	roleID, err := uuid.Parse(req.RoleID)
	if err != nil {
		return err
	}
	ur := &AdminUserRole{
		UserID:     userID,
		RoleID:     roleID,
		AssignedBy: &assignedBy,
	}
	return s.repo.AssignRole(ctx, ur)
}

func (s *adminService) RevokeRole(ctx context.Context, userID, roleID uuid.UUID) error {
	return s.repo.RevokeRole(ctx, userID, roleID)
}

// ── Approval Workflows ──────────────────────────────────────────────

func (s *adminService) GetApprovalRequests(ctx context.Context, status string) ([]ApprovalRequest, error) {
	return s.repo.GetApprovalRequests(ctx, status, 50)
}

func (s *adminService) CreateApprovalRequest(ctx context.Context, req *CreateApprovalRequest, userID uuid.UUID) (*ApprovalRequest, error) {
	ar := &ApprovalRequest{
		RequestType:       req.RequestType,
		ReferenceID:       req.ReferenceID,
		Title:             req.Title,
		Amount:            req.Amount,
		RequestedBy:       userID,
		Status:            "pending",
		RequiredApprovals: req.RequiredApprovals,
	}
	if req.ReferenceType != "" {
		ar.ReferenceType = &req.ReferenceType
	}
	if req.Description != "" {
		ar.Description = &req.Description
	}
	if ar.RequiredApprovals == 0 {
		ar.RequiredApprovals = 2
	}
	return ar, s.repo.CreateApprovalRequest(ctx, ar)
}

func (s *adminService) VoteApproval(ctx context.Context, requestID uuid.UUID, req *VoteApprovalRequest, voterID uuid.UUID) error {
	vote := &ApprovalVote{
		RequestID: requestID,
		VoterID:   voterID,
		Vote:      req.Vote,
	}
	if req.Comment != "" {
		vote.Comment = &req.Comment
	}
	return s.repo.CastApprovalVote(ctx, vote)
}

// ── Surge Pricing ───────────────────────────────────────────────────

func (s *adminService) GetSurgeZones(ctx context.Context) ([]SurgeZone, error) {
	return s.repo.GetSurgeZones(ctx)
}

func (s *adminService) CreateSurgeZone(ctx context.Context, req *CreateSurgeZoneRequest, userID uuid.UUID) (*SurgeZone, error) {
	now := time.Now().UTC()
	startsAt := req.StartsAt
	if startsAt == nil {
		startsAt = &now
	}
	sz := &SurgeZone{
		ZoneID:           req.ZoneID,
		Name:             req.Name,
		Multiplier:       req.SurgeMultiplier,
		SurgeMultiplier:  req.SurgeMultiplier,
		IsActive:         true,
		AutoTrigger:      req.AutoTrigger,
		TriggerThreshold: req.TriggerThreshold,
		StartsAt:         startsAt,
		EndsAt:           req.EndsAt,
		CreatedBy:        &userID,
	}
	if req.Reason != "" {
		sz.Reason = &req.Reason
	}
	return sz, s.repo.CreateSurgeZone(ctx, sz)
}

func (s *adminService) UpdateSurgeZone(ctx context.Context, id uuid.UUID, req *UpdateSurgeZoneRequest) error {
	updates := make(map[string]interface{})
	if req.SurgeMultiplier != nil {
		updates["surge_multiplier"] = *req.SurgeMultiplier
		updates["multiplier"] = *req.SurgeMultiplier
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if req.Reason != "" {
		updates["reason"] = req.Reason
	}
	return s.repo.UpdateSurgeZone(ctx, id, updates)
}

func (s *adminService) DeleteSurgeZone(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteSurgeZone(ctx, id)
}

// ── Pricing Config ──────────────────────────────────────────────────

func (s *adminService) GetPricingConfigs(ctx context.Context) ([]PricingConfig, error) {
	return s.repo.GetPricingConfigs(ctx)
}

func (s *adminService) CreatePricingConfig(ctx context.Context, req *CreatePricingConfigRequest, userID uuid.UUID) (*PricingConfig, error) {
	cfg := &PricingConfig{
		Name:            req.Name,
		ConfigType:      req.ConfigType,
		BaseFare:        req.BaseFare,
		PerKmRate:       req.PerKmRate,
		PerMinRate:      req.PerMinRate,
		MinFare:         req.MinFare,
		MaxFare:         req.MaxFare,
		RainMultiplier:  req.RainMultiplier,
		NightMultiplier: req.NightMultiplier,
		PeakMultiplier:  req.PeakMultiplier,
		ZoneID:          req.ZoneID,
		IsActive:        true,
		CreatedBy:       &userID,
	}
	return cfg, s.repo.CreatePricingConfig(ctx, cfg)
}

func (s *adminService) UpdatePricingConfig(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	return s.repo.UpdatePricingConfig(ctx, id, updates)
}

func (s *adminService) DeletePricingConfig(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeletePricingConfig(ctx, id)
}

// ── Refund Claims ───────────────────────────────────────────────────

func (s *adminService) GetRefundClaims(ctx context.Context, status string) ([]RefundClaim, error) {
	return s.repo.GetRefundClaims(ctx, status, 50)
}

func (s *adminService) ReviewRefund(ctx context.Context, id uuid.UUID, req *ReviewRefundRequest, reviewerID uuid.UUID) error {
	status := req.Status
	if status == "refunded" {
		status = "approved"
	}
	updates := map[string]interface{}{
		"status":         status,
		"approved_by_id": reviewerID,
	}
	if status == "approved" {
		now := time.Now().UTC()
		updates["credited_at"] = now
		if claim, err := s.repo.GetRefundClaimByID(ctx, id); err == nil && claim != nil {
			updates["approved_amount"] = claim.Amount
		}
	}
	return s.repo.UpdateRefundClaim(ctx, id, updates)
}

// ── Support Tickets ─────────────────────────────────────────────────

func (s *adminService) GetSupportTickets(ctx context.Context, status string) ([]SupportTicket, error) {
	return s.repo.GetSupportTickets(ctx, status, 50)
}

func (s *adminService) GetSupportTicketByID(ctx context.Context, id uuid.UUID) (*SupportTicket, error) {
	return s.repo.GetSupportTicketByID(ctx, id)
}

func (s *adminService) UpdateSupportTicket(ctx context.Context, id uuid.UUID, req *UpdateTicketRequest) error {
	updates := make(map[string]interface{})
	if req.Status != "" {
		updates["status"] = req.Status
		if req.Status == "resolved" || req.Status == "closed" {
			now := time.Now().UTC()
			updates["resolved_at"] = now
		}
	}
	if req.Priority != "" {
		updates["priority"] = req.Priority
	}
	if req.AssignedTo != nil {
		updates["assigned_to"] = *req.AssignedTo
	}
	return s.repo.UpdateSupportTicket(ctx, id, updates)
}

func (s *adminService) ReplyToTicket(ctx context.Context, ticketID uuid.UUID, req *TicketReplyRequest, senderID uuid.UUID) error {
	msg := &SupportTicketMessage{
		TicketID: ticketID,
		SenderID: senderID,
		IsAdmin:  true,
		Message:  req.Message,
	}
	if err := s.repo.AddTicketMessage(ctx, msg); err != nil {
		return err
	}
	return s.repo.UpdateSupportTicket(ctx, ticketID, map[string]interface{}{"status": "in_progress"})
}

// ── Banners ─────────────────────────────────────────────────────────

func (s *adminService) GetBanners(ctx context.Context) ([]Banner, error) {
	return s.repo.GetBanners(ctx)
}

func (s *adminService) CreateBanner(ctx context.Context, req *CreateBannerRequest, userID uuid.UUID) (*Banner, error) {
	b := &Banner{
		Title:          req.Title,
		ImageURL:       req.ImageURL,
		LinkType:       req.LinkType,
		Position:       req.Position,
		SortOrder:      req.SortOrder,
		IsActive:       true,
		StartsAt:       req.StartsAt,
		EndsAt:         req.EndsAt,
		TargetAudience: req.TargetAudience,
		CreatedBy:      &userID,
	}
	if req.LinkURL != "" {
		b.LinkURL = &req.LinkURL
	}
	if req.LinkRef != "" {
		b.LinkRef = &req.LinkRef
	}
	return b, s.repo.CreateBanner(ctx, b)
}

func (s *adminService) UpdateBanner(ctx context.Context, id uuid.UUID, req *UpdateBannerRequest) error {
	updates := make(map[string]interface{})
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if req.SortOrder != nil {
		updates["sort_order"] = *req.SortOrder
	}
	return s.repo.UpdateBanner(ctx, id, updates)
}

func (s *adminService) DeleteBanner(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteBanner(ctx, id)
}

// ── Campaigns ───────────────────────────────────────────────────────

func (s *adminService) GetCampaigns(ctx context.Context) ([]Campaign, error) {
	return s.repo.GetCampaigns(ctx)
}

func (s *adminService) CreateCampaign(ctx context.Context, req *CreateCampaignRequest, userID uuid.UUID) (*Campaign, error) {
	now := time.Now().UTC()
	startsAt := now
	if req.StartsAt != nil && !req.StartsAt.IsZero() {
		startsAt = *req.StartsAt
	}
	endsAt := now.AddDate(0, 1, 0)
	if req.EndsAt != nil && !req.EndsAt.IsZero() {
		endsAt = *req.EndsAt
	}
	campType := req.CampaignType
	if campType == "" {
		campType = "discount"
	}
	discType := req.DiscountType
	if discType == "" {
		discType = req.Type
	}
	if discType == "" {
		discType = "percentage"
	}
	if discType == "free_delivery" {
		campType = "free_delivery"
	}
	targetAudience := req.TargetAudience
	if targetAudience == "" {
		targetAudience = "all"
	}
	couponCode := req.CouponCode
	if couponCode == "" {
		couponCode = req.Code
	}

	c := &Campaign{
		Name:           req.Name,
		CampaignType:   campType,
		DiscountType:   discType,
		DiscountValue:  req.DiscountValue,
		MinOrder:       req.MinOrder,
		MaxDiscount:    req.MaxDiscount,
		Budget:         req.Budget,
		UsageLimit:     req.UsageLimit,
		TargetAudience: targetAudience,
		IsActive:       true,
		StartsAt:       startsAt,
		EndsAt:         endsAt,
		CreatedBy:      &userID,
	}
	if req.Description != "" {
		c.Description = &req.Description
	}
	if couponCode != "" {
		c.CouponCode = &couponCode
	}
	return c, s.repo.CreateCampaign(ctx, c)
}

func (s *adminService) UpdateCampaign(ctx context.Context, id uuid.UUID, req *UpdateCampaignRequest) error {
	updates := make(map[string]interface{})
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if req.Budget != nil {
		updates["budget"] = *req.Budget
	}
	return s.repo.UpdateCampaign(ctx, id, updates)
}

func (s *adminService) DeleteCampaign(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteCampaign(ctx, id)
}

// ── Anomaly Alerts ──────────────────────────────────────────────────

func (s *adminService) GetAnomalyAlerts(ctx context.Context, acknowledged *bool) ([]AnomalyAlert, error) {
	return s.repo.GetAnomalyAlerts(ctx, acknowledged, 100)
}

func (s *adminService) AcknowledgeAlert(ctx context.Context, id, userID uuid.UUID) error {
	return s.repo.AcknowledgeAlert(ctx, id, userID)
}

// ── Profitability ───────────────────────────────────────────────────

func (s *adminService) GetProfitabilitySummary(ctx context.Context, days int) (*ProfitabilitySummary, error) {
	if days <= 0 {
		days = 30
	}
	return s.repo.GetProfitabilitySummary(ctx, days)
}

// ── Merchant Applications ───────────────────────────────────────────

func (s *adminService) GetMerchantApplications(ctx context.Context, status string) ([]models.MerchantOnboardingApplication, error) {
	return s.repo.GetMerchantApplications(ctx, status, 50)
}
