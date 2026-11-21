package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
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

func (s *adminService) GetCommissionTargets(ctx context.Context) (*CommissionTargetsResponse, error) {
	return s.repo.GetCommissionTargets(ctx)
}

func (s *adminService) CreateCommissionRule(ctx context.Context, req *CreateCommissionRuleRequest, userID uuid.UUID) (*CommissionRule, error) {
	name := strings.TrimSpace(req.Name)
	if len(name) < 2 {
		return nil, fmt.Errorf("%w: name must be at least 2 characters", ErrValidation)
	}
	if req.CommissionPct < 0 || req.CommissionPct > 100 {
		return nil, fmt.Errorf("%w: commission_pct must be between 0 and 100", ErrValidation)
	}
	if req.ServiceFee < 0 {
		return nil, fmt.Errorf("%w: service_fee must be >= 0", ErrValidation)
	}
	if req.MinOrder < 0 {
		return nil, fmt.Errorf("%w: min_order must be >= 0", ErrValidation)
	}
	if req.StartsAt != nil && req.EndsAt != nil && !req.EndsAt.After(*req.StartsAt) {
		return nil, fmt.Errorf("%w: ends_at must be after starts_at", ErrValidation)
	}

	var zoneID, merchantID, categoryID *uuid.UUID
	switch req.RuleType {
	case "global":
		// all target IDs remain nil
	case "zone":
		if req.ZoneID == nil || *req.ZoneID == uuid.Nil {
			return nil, fmt.Errorf("%w: zone_id is required when rule_type is 'zone'", ErrValidation)
		}
		zoneID = req.ZoneID
	case "merchant":
		if req.MerchantID == nil || *req.MerchantID == uuid.Nil {
			return nil, fmt.Errorf("%w: merchant_id is required when rule_type is 'merchant'", ErrValidation)
		}
		merchantID = req.MerchantID
	case "category":
		if req.CategoryID == nil || *req.CategoryID == uuid.Nil {
			return nil, fmt.Errorf("%w: category_id is required when rule_type is 'category'", ErrValidation)
		}
		categoryID = req.CategoryID
	default:
		return nil, fmt.Errorf("%w: invalid rule_type %q", ErrValidation, req.RuleType)
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	var createdBy *uuid.UUID
	if userID != uuid.Nil {
		createdBy = &userID
	}

	rule := &CommissionRule{
		Name:          name,
		RuleType:      req.RuleType,
		ZoneID:        zoneID,
		MerchantID:    merchantID,
		CategoryID:    categoryID,
		CommissionPct: req.CommissionPct,
		ServiceFee:    req.ServiceFee,
		MinOrder:      req.MinOrder,
		Priority:      req.Priority,
		IsActive:      isActive,
		StartsAt:      req.StartsAt,
		EndsAt:        req.EndsAt,
		CreatedBy:     createdBy,
	}
	if err := s.repo.CreateCommissionRule(ctx, rule); err != nil {
		return nil, err
	}

	enriched := rule
	if fetched, err := s.repo.GetCommissionRuleByID(ctx, rule.ID); err == nil && fetched != nil {
		enriched = fetched
	}

	actorID := userID
	if actorID == uuid.Nil {
		actorID = getActorIDFromCtx(ctx)
	}
	_ = s.repo.WriteAuditLog(ctx, actorID, "admin.commission_rule.create", "commission_rule", &enriched.ID, nil, enriched, getClientIPFromCtx(ctx), getUserAgentFromCtx(ctx))
	s.logAdminAction(
		ctx,
		"Commission Rule Created",
		fmt.Sprintf("Created %s commission rule '%s' (%.2f%%)", enriched.RuleType, enriched.Name, enriched.CommissionPct),
		"COMMISSION",
		enriched.ID.String(),
		fmt.Sprintf("%.1f%%", enriched.CommissionPct),
		"bg-emerald-50 text-emerald-700 border-emerald-200",
	)
	return enriched, nil
}

func (s *adminService) UpdateCommissionRule(ctx context.Context, id uuid.UUID, req *UpdateCommissionRuleRequest) (*CommissionRule, error) {
	existing, err := s.repo.GetCommissionRuleByID(ctx, id)
	if err != nil {
		return nil, err
	}

	updates := make(map[string]interface{})

	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		if len(trimmed) < 2 {
			return nil, fmt.Errorf("%w: name must be at least 2 characters", ErrValidation)
		}
		updates["name"] = trimmed
	}

	effRuleType := existing.RuleType
	ruleTypeChanged := false
	if req.RuleType != nil {
		rt := strings.TrimSpace(*req.RuleType)
		if rt != "global" && rt != "zone" && rt != "merchant" && rt != "category" {
			return nil, fmt.Errorf("%w: invalid rule_type %q", ErrValidation, rt)
		}
		effRuleType = rt
		ruleTypeChanged = (rt != existing.RuleType)
		updates["rule_type"] = rt
	}

	effZoneID := existing.ZoneID
	if req.ZoneID != nil {
		effZoneID = req.ZoneID
	}
	effMerchantID := existing.MerchantID
	if req.MerchantID != nil {
		effMerchantID = req.MerchantID
	}
	effCategoryID := existing.CategoryID
	if req.CategoryID != nil {
		effCategoryID = req.CategoryID
	}

	switch effRuleType {
	case "global":
		if ruleTypeChanged || existing.ZoneID != nil || existing.MerchantID != nil || existing.CategoryID != nil || req.ZoneID != nil || req.MerchantID != nil || req.CategoryID != nil {
			updates["zone_id"] = nil
			updates["merchant_id"] = nil
			updates["category_id"] = nil
		}
	case "zone":
		if effZoneID == nil || *effZoneID == uuid.Nil {
			return nil, fmt.Errorf("%w: zone_id is required when rule_type is 'zone'", ErrValidation)
		}
		if req.ZoneID != nil {
			updates["zone_id"] = *req.ZoneID
		}
		if ruleTypeChanged || existing.MerchantID != nil || existing.CategoryID != nil {
			updates["merchant_id"] = nil
			updates["category_id"] = nil
		}
	case "merchant":
		if effMerchantID == nil || *effMerchantID == uuid.Nil {
			return nil, fmt.Errorf("%w: merchant_id is required when rule_type is 'merchant'", ErrValidation)
		}
		if req.MerchantID != nil {
			updates["merchant_id"] = *req.MerchantID
		}
		if ruleTypeChanged || existing.ZoneID != nil || existing.CategoryID != nil {
			updates["zone_id"] = nil
			updates["category_id"] = nil
		}
	case "category":
		if effCategoryID == nil || *effCategoryID == uuid.Nil {
			return nil, fmt.Errorf("%w: category_id is required when rule_type is 'category'", ErrValidation)
		}
		if req.CategoryID != nil {
			updates["category_id"] = *req.CategoryID
		}
		if ruleTypeChanged || existing.ZoneID != nil || existing.MerchantID != nil {
			updates["zone_id"] = nil
			updates["merchant_id"] = nil
		}
	}

	if req.CommissionPct != nil {
		if *req.CommissionPct < 0 || *req.CommissionPct > 100 {
			return nil, fmt.Errorf("%w: commission_pct must be between 0 and 100", ErrValidation)
		}
		updates["commission_pct"] = *req.CommissionPct
	}
	if req.ServiceFee != nil {
		if *req.ServiceFee < 0 {
			return nil, fmt.Errorf("%w: service_fee must be >= 0", ErrValidation)
		}
		updates["service_fee"] = *req.ServiceFee
	}
	if req.MinOrder != nil {
		if *req.MinOrder < 0 {
			return nil, fmt.Errorf("%w: min_order must be >= 0", ErrValidation)
		}
		updates["min_order"] = *req.MinOrder
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if req.Priority != nil {
		updates["priority"] = *req.Priority
	}

	if req.ClearSchedule {
		updates["starts_at"] = nil
		updates["ends_at"] = nil
	} else {
		effStarts := existing.StartsAt
		effEnds := existing.EndsAt
		if req.StartsAt != nil {
			effStarts = req.StartsAt
			updates["starts_at"] = *req.StartsAt
		}
		if req.EndsAt != nil {
			effEnds = req.EndsAt
			updates["ends_at"] = *req.EndsAt
		}
		if effStarts != nil && effEnds != nil && !effEnds.After(*effStarts) {
			return nil, fmt.Errorf("%w: ends_at must be after starts_at", ErrValidation)
		}
	}

	if len(updates) == 0 {
		return nil, fmt.Errorf("%w: no valid fields provided to update", ErrValidation)
	}

	if err := s.repo.UpdateCommissionRule(ctx, id, updates); err != nil {
		return nil, err
	}

	updated, err := s.repo.GetCommissionRuleByID(ctx, id)
	if err != nil {
		return nil, err
	}

	_ = s.repo.WriteAuditLog(ctx, getActorIDFromCtx(ctx), "admin.commission_rule.update", "commission_rule", &id, existing, updated, getClientIPFromCtx(ctx), getUserAgentFromCtx(ctx))
	badge := "UPDATED"
	if req.IsActive != nil {
		if *req.IsActive {
			badge = "ACTIVE"
		} else {
			badge = "PAUSED"
		}
	}
	s.logAdminAction(
		ctx,
		"Commission Rule Updated",
		fmt.Sprintf("Updated commission rule '%s' (%.2f%%)", updated.Name, updated.CommissionPct),
		"COMMISSION",
		id.String(),
		badge,
		"bg-indigo-50 text-indigo-700 border-indigo-200",
	)
	return updated, nil
}

func (s *adminService) DeleteCommissionRule(ctx context.Context, id uuid.UUID) error {
	existing, err := s.repo.GetCommissionRuleByID(ctx, id)
	if err != nil {
		return err
	}
	if err := s.repo.DeleteCommissionRule(ctx, id); err != nil {
		return err
	}
	_ = s.repo.WriteAuditLog(ctx, getActorIDFromCtx(ctx), "admin.commission_rule.delete", "commission_rule", &id, existing, nil, getClientIPFromCtx(ctx), getUserAgentFromCtx(ctx))
	s.logAdminAction(
		ctx,
		"Commission Rule Deleted",
		fmt.Sprintf("Deleted commission rule '%s'", existing.Name),
		"COMMISSION",
		id.String(),
		"DELETED",
		"bg-rose-50 text-rose-700 border-rose-200",
	)
	return nil
}

func (s *adminService) SimulateCommission(ctx context.Context, req *SimulateCommissionRequest) (*CommissionResolution, error) {
	if req.OrderAmountPaisa <= 0 {
		return nil, fmt.Errorf("%w: order_amount_paisa must be greater than zero", ErrValidation)
	}
	return s.repo.ResolveCommission(ctx, req.OrderAmountPaisa, req.MerchantID, req.ZoneID, req.CategoryID)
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
	if req.SurgeMultiplier < 1.0 || req.SurgeMultiplier > 5.0 {
		return nil, fmt.Errorf("surge multiplier must be between 1.0 and 5.0")
	}
	if req.StartsAt != nil && req.EndsAt != nil && req.EndsAt.Before(*req.StartsAt) {
		return nil, fmt.Errorf("ends_at must be after starts_at")
	}
	now := time.Now().UTC()
	startsAt := req.StartsAt
	if startsAt == nil {
		startsAt = &now
	}
	sz := &SurgeZone{
		ZoneID:           req.ZoneID,
		Name:             strings.TrimSpace(req.Name),
		Multiplier:       req.SurgeMultiplier,
		SurgeMultiplier:  req.SurgeMultiplier,
		IsActive:         true,
		AutoTrigger:      req.AutoTrigger,
		TriggerThreshold: req.TriggerThreshold,
		StartsAt:         startsAt,
		EndsAt:           req.EndsAt,
		CreatedBy:        &userID,
	}
	if strings.TrimSpace(req.Reason) != "" {
		r := strings.TrimSpace(req.Reason)
		sz.Reason = &r
	}
	if err := s.repo.CreateSurgeZone(ctx, sz); err != nil {
		return nil, err
	}
	s.logAdminAction(
		ctx,
		"Surge Zone Created",
		fmt.Sprintf("Created surge zone '%s' at %.2fx multiplier", sz.Name, sz.SurgeMultiplier),
		"PRICING",
		sz.ID.String(),
		fmt.Sprintf("%.2fx", sz.SurgeMultiplier),
		"bg-amber-50 text-amber-700 border-amber-200",
	)
	return sz, nil
}

func (s *adminService) UpdateSurgeZone(ctx context.Context, id uuid.UUID, req *UpdateSurgeZoneRequest) error {
	updates := make(map[string]interface{})
	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		if len(trimmed) < 2 {
			return fmt.Errorf("name must be at least 2 characters")
		}
		updates["name"] = trimmed
	}
	if req.ClearZone {
		updates["zone_id"] = nil
	} else if req.ZoneID != nil {
		updates["zone_id"] = *req.ZoneID
	}
	if req.SurgeMultiplier != nil {
		if *req.SurgeMultiplier < 1.0 || *req.SurgeMultiplier > 5.0 {
			return fmt.Errorf("surge multiplier must be between 1.0 and 5.0")
		}
		updates["surge_multiplier"] = *req.SurgeMultiplier
		updates["multiplier"] = *req.SurgeMultiplier
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if req.Reason != nil {
		trimmed := strings.TrimSpace(*req.Reason)
		if trimmed == "" {
			updates["reason"] = nil
		} else {
			updates["reason"] = trimmed
		}
	}
	if req.AutoTrigger != nil {
		updates["auto_trigger"] = *req.AutoTrigger
	}
	if req.TriggerThreshold != nil {
		updates["trigger_threshold"] = *req.TriggerThreshold
	}
	if req.StartsAt != nil {
		updates["starts_at"] = *req.StartsAt
	}
	if req.ClearEndsAt {
		updates["ends_at"] = nil
	} else if req.EndsAt != nil {
		updates["ends_at"] = *req.EndsAt
	}
	if len(updates) == 0 {
		return fmt.Errorf("no valid fields provided to update")
	}
	if err := s.repo.UpdateSurgeZone(ctx, id, updates); err != nil {
		return err
	}
	badge := "UPDATED"
	if req.IsActive != nil {
		if *req.IsActive {
			badge = "ACTIVE"
		} else {
			badge = "PAUSED"
		}
	}
	s.logAdminAction(
		ctx,
		"Surge Zone Updated",
		fmt.Sprintf("Updated surge zone %s", id.String()[:8]),
		"PRICING",
		id.String(),
		badge,
		"bg-amber-50 text-amber-700 border-amber-200",
	)
	return nil
}

func (s *adminService) DeleteSurgeZone(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.DeleteSurgeZone(ctx, id); err != nil {
		return err
	}
	s.logAdminAction(
		ctx,
		"Surge Zone Deleted",
		fmt.Sprintf("Deleted surge zone %s", id.String()[:8]),
		"PRICING",
		id.String(),
		"DELETED",
		"bg-rose-50 text-rose-700 border-rose-200",
	)
	return nil
}

// ── Pricing Config ──────────────────────────────────────────────────

func (s *adminService) GetPricingConfigs(ctx context.Context) ([]PricingConfig, error) {
	return s.repo.GetPricingConfigs(ctx)
}

func (s *adminService) CreatePricingConfig(ctx context.Context, req *CreatePricingConfigRequest, userID uuid.UUID) (*PricingConfig, error) {
	if req.MaxFare != nil && *req.MaxFare > 0 && *req.MaxFare < req.MinFare {
		return nil, fmt.Errorf("max_fare must be greater than or equal to min_fare")
	}
	rainMult := req.RainMultiplier
	if rainMult <= 0 {
		rainMult = 1.0
	}
	nightMult := req.NightMultiplier
	if nightMult <= 0 {
		nightMult = 1.0
	}
	peakMult := req.PeakMultiplier
	if peakMult <= 0 {
		peakMult = 1.0
	}

	cfg := &PricingConfig{
		Name:            strings.TrimSpace(req.Name),
		ConfigType:      req.ConfigType,
		BaseFare:        req.BaseFare,
		PerKmRate:       req.PerKmRate,
		PerMinRate:      req.PerMinRate,
		MinFare:         req.MinFare,
		MaxFare:         req.MaxFare,
		RainMultiplier:  rainMult,
		NightMultiplier: nightMult,
		PeakMultiplier:  peakMult,
		ZoneID:          req.ZoneID,
		IsActive:        true,
		CreatedBy:       &userID,
	}
	if err := s.repo.CreatePricingConfig(ctx, cfg); err != nil {
		return nil, err
	}
	s.logAdminAction(
		ctx,
		"Pricing Config Created",
		fmt.Sprintf("Created %s pricing config '%s' (base ৳%.0f)", cfg.ConfigType, cfg.Name, FromPaisa(cfg.BaseFare)),
		"PRICING",
		cfg.ID.String(),
		strings.ToUpper(cfg.ConfigType),
		"bg-indigo-50 text-indigo-700 border-indigo-200",
	)
	return cfg, nil
}

func (s *adminService) UpdatePricingConfig(ctx context.Context, id uuid.UUID, req *UpdatePricingConfigRequest) error {
	updates := make(map[string]interface{})
	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		if len(trimmed) < 2 {
			return fmt.Errorf("name must be at least 2 characters")
		}
		updates["name"] = trimmed
	}
	if req.ConfigType != nil {
		updates["config_type"] = *req.ConfigType
	}
	if req.BaseFare != nil {
		updates["base_fare"] = *req.BaseFare
	}
	if req.PerKmRate != nil {
		updates["per_km_rate"] = *req.PerKmRate
	}
	if req.PerMinRate != nil {
		updates["per_min_rate"] = *req.PerMinRate
	}
	if req.MinFare != nil {
		updates["min_fare"] = *req.MinFare
	}
	if req.ClearMaxFare {
		updates["max_fare"] = nil
	} else if req.MaxFare != nil {
		if req.MinFare != nil && *req.MaxFare > 0 && *req.MaxFare < *req.MinFare {
			return fmt.Errorf("max_fare must be greater than or equal to min_fare")
		}
		updates["max_fare"] = *req.MaxFare
	}
	if req.RainMultiplier != nil {
		updates["rain_multiplier"] = *req.RainMultiplier
	}
	if req.NightMultiplier != nil {
		updates["night_multiplier"] = *req.NightMultiplier
	}
	if req.PeakMultiplier != nil {
		updates["peak_multiplier"] = *req.PeakMultiplier
	}
	if req.ClearZone {
		updates["zone_id"] = nil
	} else if req.ZoneID != nil {
		updates["zone_id"] = *req.ZoneID
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if len(updates) == 0 {
		return fmt.Errorf("no valid fields provided to update")
	}
	if err := s.repo.UpdatePricingConfig(ctx, id, updates); err != nil {
		return err
	}
	s.logAdminAction(
		ctx,
		"Pricing Config Updated",
		fmt.Sprintf("Updated pricing config %s", id.String()[:8]),
		"PRICING",
		id.String(),
		"UPDATED",
		"bg-indigo-50 text-indigo-700 border-indigo-200",
	)
	return nil
}

func (s *adminService) DeletePricingConfig(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.DeletePricingConfig(ctx, id); err != nil {
		return err
	}
	s.logAdminAction(
		ctx,
		"Pricing Config Deleted",
		fmt.Sprintf("Deleted pricing config %s", id.String()[:8]),
		"PRICING",
		id.String(),
		"DELETED",
		"bg-rose-50 text-rose-700 border-rose-200",
	)
	return nil
}

// ── Refund Claims ───────────────────────────────────────────────────

func (s *adminService) GetRefundClaims(ctx context.Context, q RefundListQuery) (*RefundListResponse, error) {
	return s.repo.GetUnifiedRefunds(ctx, q)
}

func (s *adminService) ReviewRefund(ctx context.Context, id uuid.UUID, req *ReviewRefundRequest, reviewerID uuid.UUID) (*ReviewRefundResponse, error) {
	res, err := s.repo.ReviewUnifiedRefund(ctx, id, req, reviewerID, getClientIPFromCtx(ctx), getUserAgentFromCtx(ctx))
	if err != nil {
		return nil, err
	}

	badge := strings.ToUpper(res.Status)
	badgeColor := "bg-emerald-50 text-emerald-700 border-emerald-200"
	details := fmt.Sprintf("Approved %s %s for ৳%.2f", res.Source, id.String()[:8], FromPaisa(res.ApprovedAmount))
	if res.WalletCredited {
		details += " (credited to wallet)"
	}
	if res.Status == "rejected" {
		badgeColor = "bg-rose-50 text-rose-700 border-rose-200"
		details = fmt.Sprintf("Rejected %s %s", res.Source, id.String()[:8])
	}
	if res.ReviewNotes != "" {
		details += " — " + res.ReviewNotes
	}

	s.logAdminAction(
		ctx,
		"Refund Reviewed",
		details,
		"REFUND",
		id.String(),
		badge,
		badgeColor,
	)
	return res, nil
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
	if days > 3650 {
		days = 3650
	}
	return s.repo.GetProfitabilitySummary(ctx, days)
}

// ── Merchant Applications ───────────────────────────────────────────

func (s *adminService) GetMerchantApplications(ctx context.Context, status, search string) ([]MerchantApplicationItem, error) {
	return s.repo.GetMerchantApplications(ctx, status, search, 100)
}

func (s *adminService) ReviewMerchantApplication(ctx context.Context, appID, reviewerID uuid.UUID, req *ReviewMerchantApplicationRequest) error {
	if err := s.repo.ReviewMerchantApplication(ctx, appID, reviewerID, req.Action, req.Reason, req.Force); err != nil {
		return err
	}
	badge := strings.ToUpper(req.Action)
	badgeColor := "bg-blue-50 text-blue-700 border-blue-200"
	if req.Action == "approve" {
		badge = "APPROVED"
		badgeColor = "bg-emerald-50 text-emerald-700 border-emerald-200"
	} else if req.Action == "reject" {
		badge = "REJECTED"
		badgeColor = "bg-rose-50 text-rose-700 border-rose-200"
	}
	details := fmt.Sprintf("Merchant application %s marked as %s", appID.String()[:8], badge)
	if strings.TrimSpace(req.Reason) != "" {
		details = fmt.Sprintf("%s — Reason: %s", details, strings.TrimSpace(req.Reason))
	}
	s.logAdminAction(
		ctx,
		"Merchant Application Reviewed",
		details,
		"MERCHANT_APP",
		appID.String(),
		badge,
		badgeColor,
	)
	return nil
}
