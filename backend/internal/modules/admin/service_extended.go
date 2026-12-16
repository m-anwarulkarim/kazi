package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/finance"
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

	calcType := strings.ToLower(strings.TrimSpace(req.CalcType))
	if calcType == "" {
		calcType = "percentage"
	}
	tierBasis := strings.ToLower(strings.TrimSpace(req.TierBasis))
	if tierBasis == "" {
		tierBasis = "amount"
	}
	if tierBasis != "amount" && tierBasis != "quantity" {
		return nil, fmt.Errorf("%w: invalid tier_basis %q", ErrValidation, tierBasis)
	}
	applyPer := strings.ToLower(strings.TrimSpace(req.ApplyPer))
	if applyPer == "" {
		applyPer = "order"
	}
	if calcType == "flat_amount" && req.FlatAmount < 0 {
		return nil, fmt.Errorf("%w: flat_amount must be >= 0", ErrValidation)
	}
	if calcType == "tiered" {
		if err := finance.ValidateTiers(req.Tiers); err != nil {
			return nil, fmt.Errorf("%w: %s", ErrValidation, err.Error())
		}
	}
	tiersJSON := mustJSON(req.Tiers)
	if len(req.Tiers) == 0 {
		tiersJSON = models.JSON("[]")
	}

	var countryID, zoneID, merchantID, categoryID, productID, productCategoryID *uuid.UUID
	var cityName string
	switch req.RuleType {
	case "global":
		// all target IDs remain nil
	case "country":
		if req.CountryID == nil || *req.CountryID == uuid.Nil {
			return nil, fmt.Errorf("%w: country_id is required when rule_type is 'country'", ErrValidation)
		}
		countryID = req.CountryID
	case "city":
		cityName = strings.TrimSpace(req.CityName)
		if cityName == "" {
			return nil, fmt.Errorf("%w: city_name is required when rule_type is 'city'", ErrValidation)
		}
		if req.CountryID != nil && *req.CountryID != uuid.Nil {
			countryID = req.CountryID
		}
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
		if (req.CategoryID == nil || *req.CategoryID == uuid.Nil) && (req.ProductCategoryID == nil || *req.ProductCategoryID == uuid.Nil) {
			return nil, fmt.Errorf("%w: category_id or product_category_id is required when rule_type is 'category'", ErrValidation)
		}
		categoryID = req.CategoryID
		productCategoryID = req.ProductCategoryID
		if req.MerchantID != nil && *req.MerchantID != uuid.Nil {
			merchantID = req.MerchantID // optional store-specific category override
		}
	case "product":
		if req.ProductID == nil || *req.ProductID == uuid.Nil {
			return nil, fmt.Errorf("%w: product_id is required when rule_type is 'product'", ErrValidation)
		}
		productID = req.ProductID
		if req.MerchantID != nil && *req.MerchantID != uuid.Nil {
			merchantID = req.MerchantID
		}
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
		Name:              name,
		RuleType:          req.RuleType,
		CalcType:          calcType,
		TierBasis:         tierBasis,
		FlatAmount:        req.FlatAmount,
		ApplyPer:          applyPer,
		Tiers:             tiersJSON,
		CountryID:         countryID,
		CityName:          cityName,
		ZoneID:            zoneID,
		MerchantID:        merchantID,
		CategoryID:        categoryID,
		ProductID:         productID,
		ProductCategoryID: productCategoryID,
		CommissionPct:     req.CommissionPct,
		ServiceFee:        req.ServiceFee,
		MinOrder:          req.MinOrder,
		Priority:          req.Priority,
		IsActive:          isActive,
		StartsAt:          req.StartsAt,
		EndsAt:            req.EndsAt,
		CreatedBy:         createdBy,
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
		if rt != "global" && rt != "zone" && rt != "merchant" && rt != "category" && rt != "product" {
			return nil, fmt.Errorf("%w: invalid rule_type %q", ErrValidation, rt)
		}
		effRuleType = rt
		ruleTypeChanged = (rt != existing.RuleType)
		updates["rule_type"] = rt
	}
	if req.CalcType != nil {
		ct := strings.ToLower(strings.TrimSpace(*req.CalcType))
		if ct != "percentage" && ct != "flat_amount" && ct != "tiered" {
			return nil, fmt.Errorf("%w: invalid calc_type %q", ErrValidation, ct)
		}
		updates["calc_type"] = ct
	}
	if req.TierBasis != nil {
		tb := strings.ToLower(strings.TrimSpace(*req.TierBasis))
		if tb != "amount" && tb != "quantity" {
			return nil, fmt.Errorf("%w: invalid tier_basis %q", ErrValidation, tb)
		}
		updates["tier_basis"] = tb
	}
	if req.FlatAmount != nil {
		if *req.FlatAmount < 0 {
			return nil, fmt.Errorf("%w: flat_amount must be >= 0", ErrValidation)
		}
		updates["flat_amount"] = *req.FlatAmount
	}
	if req.ApplyPer != nil {
		ap := strings.ToLower(strings.TrimSpace(*req.ApplyPer))
		if ap != "order" && ap != "item" {
			return nil, fmt.Errorf("%w: invalid apply_per %q", ErrValidation, ap)
		}
		updates["apply_per"] = ap
	}
	if req.Tiers != nil {
		if len(req.Tiers) > 0 {
			if err := finance.ValidateTiers(req.Tiers); err != nil {
				return nil, fmt.Errorf("%w: %s", ErrValidation, err.Error())
			}
		}
		updates["tiers"] = mustJSON(req.Tiers)
	}
	if req.ProductID != nil {
		updates["product_id"] = *req.ProductID
	}
	if req.ProductCategoryID != nil {
		updates["product_category_id"] = *req.ProductCategoryID
	}

	effCountryID := existing.CountryID
	if req.CountryID != nil {
		effCountryID = req.CountryID
	}
	effCityName := existing.CityName
	if req.CityName != nil {
		effCityName = strings.TrimSpace(*req.CityName)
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
		if ruleTypeChanged || existing.CountryID != nil || existing.CityName != "" || existing.ZoneID != nil || existing.MerchantID != nil || existing.CategoryID != nil || req.ZoneID != nil || req.MerchantID != nil || req.CategoryID != nil {
			updates["country_id"] = nil
			updates["city_name"] = ""
			updates["zone_id"] = nil
			updates["merchant_id"] = nil
			updates["category_id"] = nil
		}
	case "country":
		if effCountryID == nil || *effCountryID == uuid.Nil {
			return nil, fmt.Errorf("%w: country_id is required when rule_type is 'country'", ErrValidation)
		}
		if req.CountryID != nil {
			updates["country_id"] = *req.CountryID
		}
		if ruleTypeChanged || existing.CityName != "" || existing.ZoneID != nil || existing.MerchantID != nil || existing.CategoryID != nil {
			updates["city_name"] = ""
			updates["zone_id"] = nil
			updates["merchant_id"] = nil
			updates["category_id"] = nil
		}
	case "city":
		if effCityName == "" {
			return nil, fmt.Errorf("%w: city_name is required when rule_type is 'city'", ErrValidation)
		}
		updates["city_name"] = effCityName
		if req.CountryID != nil {
			updates["country_id"] = *req.CountryID
		}
		if ruleTypeChanged || existing.ZoneID != nil || existing.MerchantID != nil || existing.CategoryID != nil {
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
		effProdCat := existing.ProductCategoryID
		if req.ProductCategoryID != nil {
			effProdCat = req.ProductCategoryID
		}
		if (effCategoryID == nil || *effCategoryID == uuid.Nil) && (effProdCat == nil || *effProdCat == uuid.Nil) {
			return nil, fmt.Errorf("%w: category_id or product_category_id is required when rule_type is 'category'", ErrValidation)
		}
		if req.CategoryID != nil {
			updates["category_id"] = *req.CategoryID
		}
		if req.MerchantID != nil {
			updates["merchant_id"] = *req.MerchantID
		}
		if ruleTypeChanged || existing.ZoneID != nil {
			updates["zone_id"] = nil
		}
	case "product":
		effProd := existing.ProductID
		if req.ProductID != nil {
			effProd = req.ProductID
		}
		if effProd == nil || *effProd == uuid.Nil {
			return nil, fmt.Errorf("%w: product_id is required when rule_type is 'product'", ErrValidation)
		}
		if req.MerchantID != nil {
			updates["merchant_id"] = *req.MerchantID
		}
		if ruleTypeChanged || existing.ZoneID != nil {
			updates["zone_id"] = nil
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
	items := make([]finance.CommissionLineInput, 0, len(req.Items))
	var sumItems int64
	for _, it := range req.Items {
		qty := it.Quantity
		if qty <= 0 {
			qty = 1
		}
		lt := it.UnitPricePaisa * int64(qty)
		sumItems += lt
		items = append(items, finance.CommissionLineInput{
			ProductID:         it.ProductID,
			ProductCategoryID: it.ProductCategoryID,
			Name:              it.Name,
			Quantity:          qty,
			LineTotal:         lt,
		})
	}
	base := req.OrderAmountPaisa
	if base <= 0 && sumItems > 0 {
		base = sumItems
	}
	if base <= 0 {
		return nil, fmt.Errorf("%w: order_amount_paisa or items with positive total is required", ErrValidation)
	}

	var mid uuid.UUID
	if req.MerchantID != nil {
		mid = *req.MerchantID
	}
	cfg := finance.LoadConfig(ctx, s.repo.GetDB())
	evalRes, err := finance.EvaluateOrderCommissionDB(ctx, s.repo.GetDB(), mid, req.ZoneID, base, items, cfg)
	if err != nil {
		return nil, err
	}

	// If CategoryID was explicitly chosen without items, pass it as a synthetic single-line item so category rules match
	if len(items) == 0 && req.CategoryID != nil && *req.CategoryID != uuid.Nil {
		items = []finance.CommissionLineInput{{
			ProductCategoryID: req.CategoryID,
			Name:              "Order",
			Quantity:          1,
			LineTotal:         base,
		}}
		evalRes, _ = finance.EvaluateOrderCommissionDB(ctx, s.repo.GetDB(), mid, req.ZoneID, base, items, cfg)
	}

	var matched *CommissionRule
	var serviceFee int64
	if evalRes.WinningRuleID != nil && *evalRes.WinningRuleID != uuid.Nil {
		if r, rerr := s.repo.GetCommissionRuleByID(ctx, *evalRes.WinningRuleID); rerr == nil && r != nil {
			matched = r
			serviceFee = r.ServiceFee
		}
	}

	fallbackUsed := evalRes.WinningScope == "merchant_default" || evalRes.WinningScope == "platform_default"
	return &CommissionResolution{
		MatchedRule:           matched,
		FallbackUsed:          fallbackUsed,
		FallbackSource:        evalRes.WinningScope,
		OrderAmountPaisa:      base,
		CommissionPct:         evalRes.EffectiveRatePct,
		CommissionAmountPaisa: evalRes.TotalCommission,
		ServiceFeePaisa:       serviceFee,
		NetToMerchantPaisa:    evalRes.NetToMerchant,
		EvaluatedCount:        len(evalRes.Lines),
		IsHybrid:              evalRes.IsHybrid,
		WinningScope:          evalRes.WinningScope,
		WinningRuleName:       evalRes.WinningRuleName,
		Lines:                 evalRes.Lines,
	}, nil
}

// ── RBAC ────────────────────────────────────────────────────────────

func (s *adminService) GetAdminRoles(ctx context.Context) ([]AdminRole, error) {
	return s.repo.GetAdminRoles(ctx)
}

func (s *adminService) GetAdminRoleByID(ctx context.Context, id uuid.UUID) (*AdminRole, error) {
	return s.repo.GetAdminRoleByID(ctx, id)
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

var ErrSystemRoleImmutable = errors.New("system roles cannot be modified or deleted")

func (s *adminService) UpdateAdminRole(ctx context.Context, id uuid.UUID, req *UpdateRoleRequest) error {
	existing, err := s.repo.GetAdminRoleByID(ctx, id)
	if err != nil {
		return err
	}
	if existing.IsSystem {
		return ErrSystemRoleImmutable
	}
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
	if err := s.repo.UpdateAdminRole(ctx, id, updates); err != nil {
		return err
	}
	middleware.InvalidateAllAdminRBACCache(ctx, s.rdb)
	return nil
}

func (s *adminService) DeleteAdminRole(ctx context.Context, id uuid.UUID) error {
	existing, err := s.repo.GetAdminRoleByID(ctx, id)
	if err != nil {
		return err
	}
	if existing.IsSystem {
		return ErrSystemRoleImmutable
	}
	if err := s.repo.DeleteAdminRole(ctx, id); err != nil {
		return err
	}
	middleware.InvalidateAllAdminRBACCache(ctx, s.rdb)
	return nil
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
	if err := s.repo.AssignRole(ctx, ur); err != nil {
		return err
	}
	middleware.InvalidateAdminRBACCache(ctx, s.rdb, userID)
	return nil
}

func (s *adminService) RevokeRole(ctx context.Context, userID, roleID uuid.UUID) error {
	if err := s.repo.RevokeRole(ctx, userID, roleID); err != nil {
		return err
	}
	middleware.InvalidateAdminRBACCache(ctx, s.rdb, userID)
	return nil
}

// ── Approval Workflows ──────────────────────────────────────────────

func (s *adminService) GetApprovalRequests(ctx context.Context, status string, countryID *uuid.UUID) ([]ApprovalRequest, error) {
	return s.repo.GetApprovalRequests(ctx, status, countryID, 100)
}

func (s *adminService) CreateApprovalRequest(ctx context.Context, req *CreateApprovalRequest, userID uuid.UUID, countryID *uuid.UUID, currencyCode string) (*ApprovalRequest, error) {
	curr := strings.ToUpper(strings.TrimSpace(currencyCode))
	if curr == "" {
		curr = "BDT"
	}
	exp := time.Now().UTC().Add(7 * 24 * time.Hour)
	ar := &ApprovalRequest{
		RequestType:       req.RequestType,
		ReferenceID:       req.ReferenceID,
		Title:             strings.TrimSpace(req.Title),
		Amount:            req.Amount,
		CountryID:         countryID,
		CurrencyCode:      curr,
		RequestedBy:       userID,
		Status:            "pending",
		RequiredApprovals: req.RequiredApprovals,
		ExpiresAt:         &exp,
	}
	if req.ReferenceType != "" {
		rt := strings.TrimSpace(req.ReferenceType)
		ar.ReferenceType = &rt
	}
	if req.Description != "" {
		desc := strings.TrimSpace(req.Description)
		ar.Description = &desc
	}
	if ar.RequiredApprovals == 0 {
		ar.RequiredApprovals = 2
	}
	if err := s.repo.CreateApprovalRequest(ctx, ar); err != nil {
		return nil, err
	}
	s.logAdminAction(
		ctx,
		"Approval Request Created",
		fmt.Sprintf("Created %s approval request '%s' (%s %.2f)", ar.RequestType, ar.Title, ar.CurrencyCode, float64(ar.Amount)/100.0),
		"APPROVAL_REQUEST",
		ar.ID.String(),
		"PENDING",
		"bg-amber-50 text-amber-700 border-amber-200",
	)
	return s.repo.GetApprovalRequestByID(ctx, ar.ID)
}

func (s *adminService) VoteApproval(ctx context.Context, requestID uuid.UUID, req *VoteApprovalRequest, voterID uuid.UUID) (*ApprovalRequest, error) {
	vote := &ApprovalVote{
		RequestID: requestID,
		VoterID:   voterID,
		Vote:      req.Vote,
	}
	if trimmed := strings.TrimSpace(req.Comment); trimmed != "" {
		vote.Comment = &trimmed
	}
	updated, err := s.repo.CastApprovalVote(ctx, vote)
	if err != nil {
		return nil, err
	}

	badge := "bg-emerald-50 text-emerald-700 border-emerald-200"
	if req.Vote == "reject" {
		badge = "bg-rose-50 text-rose-700 border-rose-200"
	}
	s.logAdminAction(
		ctx,
		"Approval Vote Recorded",
		fmt.Sprintf("Voted %s on '%s' (status: %s, %d/%d)", req.Vote, updated.Title, updated.Status, updated.CurrentApprovals, updated.RequiredApprovals),
		"APPROVAL_REQUEST",
		updated.ID.String(),
		strings.ToUpper(updated.Status),
		badge,
	)

	if updated.Status == "approved" && updated.ReferenceID != nil && *updated.ReferenceID != uuid.Nil {
		s.executeApprovedRequest(ctx, updated)
		if reloaded, rerr := s.repo.GetApprovalRequestByID(ctx, updated.ID); rerr == nil && reloaded != nil {
			updated = reloaded
		}
	}
	return updated, nil
}

func (s *adminService) CancelApprovalRequest(ctx context.Context, requestID, actorID uuid.UUID, isSuperAdmin bool) (*ApprovalRequest, error) {
	updated, err := s.repo.CancelApprovalRequest(ctx, requestID, actorID, isSuperAdmin)
	if err != nil {
		return nil, err
	}
	s.logAdminAction(
		ctx,
		"Approval Request Withdrawn",
		fmt.Sprintf("Withdrew approval request '%s'", updated.Title),
		"APPROVAL_REQUEST",
		updated.ID.String(),
		"CANCELLED",
		"bg-slate-100 text-slate-600 border-slate-200",
	)
	return updated, nil
}

// CreateHighRiskApprovalIfRequired routes an above-threshold high-risk action into /admin/approvals.
// Returns (request, true, nil) when approval is required and queued, or (nil, false, nil) when below threshold.
func (s *adminService) CreateHighRiskApprovalIfRequired(
	ctx context.Context,
	reqType string,
	refID *uuid.UUID,
	refType, title, description string,
	amountMinor, thresholdMinor int64,
	requestedBy uuid.UUID,
	countryID *uuid.UUID,
	currencyCode string,
) (*ApprovalRequest, bool, error) {
	if thresholdMinor <= 0 || amountMinor < thresholdMinor {
		return nil, false, nil
	}
	ar, err := s.CreateApprovalRequest(ctx, &CreateApprovalRequest{
		RequestType:       reqType,
		ReferenceID:       refID,
		ReferenceType:     refType,
		Title:             title,
		Description:       description,
		Amount:            amountMinor,
		RequiredApprovals: 2,
	}, requestedBy, countryID, currencyCode)
	if err != nil {
		return nil, false, err
	}
	return ar, true, nil
}

// executeApprovedRequest atomically claims execution (WHERE executed_at IS NULL) and applies the
// linked high-risk action safely so concurrent approvals can never double-execute.
func (s *adminService) executeApprovedRequest(ctx context.Context, ar *ApprovalRequest) {
	if ar == nil || ar.ReferenceID == nil || *ar.ReferenceID == uuid.Nil {
		return
	}
	refType := ""
	if ar.ReferenceType != nil {
		refType = strings.ToLower(strings.TrimSpace(*ar.ReferenceType))
	}
	db := s.repo.GetDB().WithContext(ctx)
	refID := *ar.ReferenceID

	switch ar.RequestType {
	case "merchant_ban":
		if refType == "" || refType == "merchant" {
			claimed, err := s.repo.ClaimApprovalExecution(ctx, ar.ID, "Merchant suspended automatically on final approval")
			if err != nil || !claimed {
				return
			}
			_ = db.Table("merchants").
				Where("id = ? AND deleted_at IS NULL", refID).
				Updates(map[string]interface{}{"status": "suspended", "updated_at": time.Now().UTC()}).Error
		}
	case "payout_release":
		if refType == "" || refType == "payout" || refType == "settlement" {
			claimed, err := s.repo.ClaimApprovalExecution(ctx, ar.ID, "Payout marked approved for release on final approval")
			if err != nil || !claimed {
				return
			}
			_ = db.Exec(
				`UPDATE merchant_payouts SET status = 'approved', updated_at = now() WHERE id = ? AND status = 'pending'`,
				refID,
			).Error
		}
	case "large_refund":
		if refType == "" || refType == "refund_claim" || refType == "refund" {
			claimed, err := s.repo.ClaimApprovalExecution(ctx, ar.ID, "Refund claim approved for disbursement on final approval")
			if err != nil || !claimed {
				return
			}
			_ = db.Exec(
				`UPDATE refund_claims SET status = 'approved', updated_at = now() WHERE id = ? AND status = 'pending'`,
				refID,
			).Error
		}
	}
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
	currCode := middleware.GetCurrencyCodeFromContext(ctx)
	s.logAdminAction(
		ctx,
		"Pricing Config Created",
		fmt.Sprintf("Created %s pricing config '%s' (base %s %.0f)", cfg.ConfigType, cfg.Name, currCode, FromPaisa(cfg.BaseFare)),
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
	currCode := middleware.GetCurrencyCodeFromContext(ctx)
	details := fmt.Sprintf("Approved %s %s for %s %.2f", res.Source, id.String()[:8], currCode, FromPaisa(res.ApprovedAmount))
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
		upper := strings.ToUpper(strings.TrimSpace(couponCode))
		c.CouponCode = &upper
	}
	if err := s.repo.CreateCampaign(ctx, c); err != nil {
		return nil, err
	}
	if c.CouponCode != nil && *c.CouponCode != "" {
		_ = s.repo.SyncCampaignToCoupon(ctx, c, "", req.TitleBn, req.ApplicableTo)
	}
	return c, nil
}

func (s *adminService) UpdateCampaign(ctx context.Context, id uuid.UUID, req *UpdateCampaignRequest) error {
	existing, err := s.repo.GetCampaignByID(ctx, id)
	if err != nil {
		return err
	}
	oldCode := ""
	if existing.CouponCode != nil {
		oldCode = *existing.CouponCode
	}

	updates := make(map[string]interface{})
	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		name := strings.TrimSpace(*req.Name)
		updates["name"] = name
		existing.Name = name
	}
	if req.Description != nil {
		desc := strings.TrimSpace(*req.Description)
		updates["description"] = desc
		existing.Description = &desc
	}
	if req.CampaignType != nil && strings.TrimSpace(*req.CampaignType) != "" {
		ct := strings.TrimSpace(*req.CampaignType)
		updates["campaign_type"] = ct
		existing.CampaignType = ct
	}
	if req.DiscountType != nil && strings.TrimSpace(*req.DiscountType) != "" {
		dt := strings.TrimSpace(*req.DiscountType)
		updates["discount_type"] = dt
		existing.DiscountType = dt
		if dt == "free_delivery" {
			updates["campaign_type"] = "free_delivery"
			existing.CampaignType = "free_delivery"
		}
	}
	if req.DiscountValue != nil {
		updates["discount_value"] = *req.DiscountValue
		existing.DiscountValue = *req.DiscountValue
	}
	if req.MinOrder != nil {
		updates["min_order"] = *req.MinOrder
		existing.MinOrder = *req.MinOrder
	}
	if req.MaxDiscount != nil {
		updates["max_discount"] = req.MaxDiscount
		existing.MaxDiscount = req.MaxDiscount
	}
	if req.Budget != nil {
		updates["budget"] = *req.Budget
		existing.Budget = *req.Budget
	}
	if req.UsageLimit != nil {
		updates["usage_limit"] = req.UsageLimit
		existing.UsageLimit = req.UsageLimit
	}
	if req.CouponCode != nil {
		upper := strings.ToUpper(strings.TrimSpace(*req.CouponCode))
		updates["coupon_code"] = upper
		existing.CouponCode = &upper
	}
	if req.TargetAudience != nil && strings.TrimSpace(*req.TargetAudience) != "" {
		ta := strings.TrimSpace(*req.TargetAudience)
		updates["target_audience"] = ta
		existing.TargetAudience = ta
	}
	if req.StartsAt != nil && !req.StartsAt.IsZero() {
		updates["starts_at"] = *req.StartsAt
		existing.StartsAt = *req.StartsAt
	}
	if req.EndsAt != nil && !req.EndsAt.IsZero() {
		updates["ends_at"] = *req.EndsAt
		existing.EndsAt = *req.EndsAt
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
		existing.IsActive = *req.IsActive
	}
	if err := s.repo.UpdateCampaign(ctx, id, updates); err != nil {
		return err
	}
	titleBn := ""
	if req.TitleBn != nil {
		titleBn = *req.TitleBn
	}
	applicableTo := ""
	if req.ApplicableTo != nil {
		applicableTo = *req.ApplicableTo
	}
	_ = s.repo.SyncCampaignToCoupon(ctx, existing, oldCode, titleBn, applicableTo)
	return nil
}

func (s *adminService) DeleteCampaign(ctx context.Context, id uuid.UUID) error {
	if existing, err := s.repo.GetCampaignByID(ctx, id); err == nil && existing.CouponCode != nil && *existing.CouponCode != "" {
		_ = s.repo.DeactivateCouponByCode(ctx, *existing.CouponCode)
	}
	return s.repo.DeleteCampaign(ctx, id)
}

// ── Anomaly Alerts ──────────────────────────────────────────────────

func (s *adminService) GetAnomalyAlerts(ctx context.Context, q AnomalyAlertQuery) ([]AnomalyAlert, error) {
	return s.repo.GetAnomalyAlerts(ctx, q)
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

func (s *adminService) GetMerchantApplicationByID(ctx context.Context, appID uuid.UUID) (*MerchantApplicationItem, error) {
	return s.repo.GetMerchantApplicationByID(ctx, appID)
}

func (s *adminService) UpdateMerchantApplication(ctx context.Context, appID, adminID uuid.UUID, req *AdminUpdateMerchantAppRequest) (*MerchantApplicationItem, error) {
	updated, err := s.repo.UpdateMerchantApplication(ctx, appID, adminID, req)
	if err != nil {
		return nil, err
	}
	details := fmt.Sprintf("Edited merchant application %s (%s)", updated.BusinessName, appID.String()[:8])
	if strings.TrimSpace(req.EditReason) != "" {
		details = fmt.Sprintf("%s — Reason: %s", details, strings.TrimSpace(req.EditReason))
	}
	s.logAdminAction(
		ctx,
		"Merchant Application Edited",
		details,
		"MERCHANT_APP",
		appID.String(),
		"MERCHANT EDIT",
		"bg-indigo-50 text-indigo-700 border-indigo-200",
	)
	return updated, nil
}

func (s *adminService) GetMerchantApplicationHistory(ctx context.Context, appID uuid.UUID) ([]models.OnboardingAuditLog, error) {
	return models.ListOnboardingAuditLogs(ctx, s.repo.GetDB(), "merchant_app", appID)
}

func (s *adminService) ReviewMerchantApplication(ctx context.Context, appID, reviewerID uuid.UUID, req *ReviewMerchantApplicationRequest) error {
	provisional := req.Force || req.PublishWithPendingDocs || req.PendingDocsFollowup
	if err := s.repo.ReviewMerchantApplication(ctx, appID, reviewerID, req.Action, req.Reason, provisional); err != nil {
		return err
	}
	if s.rdb != nil {
		_ = s.rdb.Del(ctx, "badge:admin:global").Err()
	}
	if req.Action == "approve" && s.referral != nil {
		if userID, err := s.repo.GetMerchantApplicationUserID(ctx, appID); err == nil && userID != uuid.Nil {
			if err := s.referral.QualifyReferral(ctx, userID, "merchant"); err != nil {
				log.Printf("[admin] referral qualification failed for merchant %s: %v", userID, err)
			}
		}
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

// ── Meta Ads Manager Service Implementation ────────────────────────

func (s *adminService) GetAdsSummary(ctx context.Context, merchantID *uuid.UUID) (*AdminAdsSummary, error) {
	return s.repo.GetAdsSummary(ctx, merchantID)
}

func (s *adminService) ListAdCampaigns(ctx context.Context, merchantID *uuid.UUID, status, search string, page, limit int) ([]AdminAdCampaignItem, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit
	return s.repo.ListAdCampaigns(ctx, merchantID, status, search, limit, offset)
}

func (s *adminService) GetAdCampaignByID(ctx context.Context, id uuid.UUID) (*AdminAdCampaignItem, error) {
	return s.repo.GetAdCampaignByID(ctx, id)
}

func (s *adminService) CreateAdCampaign(ctx context.Context, req *CreateAdCampaignRequest) (*AdminAdCampaignItem, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, fmt.Errorf("%w: campaign name is required", ErrValidation)
	}
	objective := strings.ToLower(strings.TrimSpace(req.Objective))
	if objective != "awareness" && objective != "traffic" && objective != "conversion" {
		objective = "traffic"
	}
	buyingType := strings.ToLower(strings.TrimSpace(req.BuyingType))
	if buyingType == "" {
		buyingType = "auction"
	}
	budgetType := strings.ToLower(strings.TrimSpace(req.BudgetType))
	if budgetType == "" {
		budgetType = "adset"
	}
	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status == "" {
		status = "active"
	}

	currencyCode := strings.ToUpper(strings.TrimSpace(req.CurrencyCode))
	if currencyCode == "" {
		currencyCode = "BDT"
	}
	camp := &models.AdCampaign{
		MerchantID:   req.MerchantID,
		CountryID:    req.CountryID,
		CurrencyCode: currencyCode,
		ServiceSlug:  req.ServiceSlug,
		Name:         &name,
		Objective:    objective,
		BuyingType:   buyingType,
		BudgetType:   budgetType,
		BudgetTotal:  req.BudgetTotal,
		BudgetDaily:  req.BudgetDaily,
		Status:       status,
		StartsAt:     req.StartsAt,
		EndsAt:       req.EndsAt,
	}
	if req.Targeting != nil {
		camp.Targeting = *req.Targeting
	}

	if err := s.repo.CreateAdCampaign(ctx, camp); err != nil {
		return nil, err
	}

	return s.repo.GetAdCampaignByID(ctx, camp.ID)
}

func (s *adminService) UpdateAdCampaign(ctx context.Context, id uuid.UUID, req *UpdateAdCampaignRequest) error {
	updates := map[string]interface{}{}
	if req.Name != nil {
		n := strings.TrimSpace(*req.Name)
		if n != "" {
			updates["name"] = n
		}
	}
	if req.CountryID != nil {
		updates["country_id"] = req.CountryID
	}
	if req.CurrencyCode != nil && strings.TrimSpace(*req.CurrencyCode) != "" {
		updates["currency_code"] = strings.ToUpper(strings.TrimSpace(*req.CurrencyCode))
	}
	if req.ServiceSlug != nil {
		updates["service_slug"] = strings.ToLower(strings.TrimSpace(*req.ServiceSlug))
	}
	if req.Objective != nil {
		updates["objective"] = strings.ToLower(strings.TrimSpace(*req.Objective))
	}
	if req.BuyingType != nil {
		updates["buying_type"] = strings.ToLower(strings.TrimSpace(*req.BuyingType))
	}
	if req.BudgetType != nil {
		updates["budget_type"] = strings.ToLower(strings.TrimSpace(*req.BudgetType))
	}
	if req.Status != nil {
		updates["status"] = strings.ToLower(strings.TrimSpace(*req.Status))
	}
	if req.BudgetTotal != nil {
		updates["budget_total"] = *req.BudgetTotal
	}
	if req.BudgetDaily != nil {
		updates["budget_daily"] = *req.BudgetDaily
	}
	if req.StartsAt != nil {
		updates["starts_at"] = *req.StartsAt
	}
	if req.EndsAt != nil {
		updates["ends_at"] = *req.EndsAt
	}
	if req.MerchantID != nil {
		updates["merchant_id"] = req.MerchantID
	}
	if req.CountryID != nil {
		updates["country_id"] = req.CountryID
	}
	if req.CurrencyCode != nil && strings.TrimSpace(*req.CurrencyCode) != "" {
		updates["currency_code"] = strings.ToUpper(strings.TrimSpace(*req.CurrencyCode))
	}
	if req.ServiceSlug != nil {
		updates["service_slug"] = strings.ToLower(strings.TrimSpace(*req.ServiceSlug))
	}
	if req.Targeting != nil {
		updates["targeting"] = *req.Targeting
	}
	if len(updates) == 0 {
		return nil
	}
	return s.repo.UpdateAdCampaign(ctx, id, updates)
}

func (s *adminService) DeleteAdCampaign(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteAdCampaign(ctx, id)
}

func (s *adminService) ListAdSets(ctx context.Context, campaignID, merchantID *uuid.UUID, status, search string, page, limit int) ([]AdminAdSetItem, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit
	return s.repo.ListAdSets(ctx, campaignID, merchantID, status, search, limit, offset)
}

func (s *adminService) GetAdSetByID(ctx context.Context, id uuid.UUID) (*AdminAdSetItem, error) {
	return s.repo.GetAdSetByID(ctx, id)
}

func (s *adminService) CreateAdSet(ctx context.Context, req *CreateAdSetRequest) (*AdminAdSetItem, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, fmt.Errorf("%w: ad set name is required", ErrValidation)
	}
	bidModel := strings.ToLower(strings.TrimSpace(req.BidModel))
	if bidModel != "cpc" && bidModel != "cpm" && bidModel != "cpa" {
		bidModel = "cpc"
	}
	budgetType := strings.ToLower(strings.TrimSpace(req.BudgetType))
	if budgetType != "daily" && budgetType != "lifetime" {
		budgetType = "daily"
	}
	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status == "" {
		status = "active"
	}
	audType := strings.ToLower(strings.TrimSpace(req.AudienceType))
	if audType == "" {
		audType = "core"
	}

	setCurrency := strings.ToUpper(strings.TrimSpace(req.CurrencyCode))
	if setCurrency == "" {
		setCurrency = "BDT"
	}
	set := &models.AdSet{
		CampaignID:   req.CampaignID,
		MerchantID:   req.MerchantID,
		CountryID:    req.CountryID,
		CurrencyCode: setCurrency,
		ServiceSlug:  req.ServiceSlug,
		Name:         name,
		Status:       status,
		BidModel:     bidModel,
		BidAmount:    req.BidAmount,
		BudgetType:   budgetType,
		Budget:       req.Budget,
		Placements:   req.Placements,
		AudienceType: audType,
		Targeting:    req.Targeting,
		StartsAt:     req.StartsAt,
		EndsAt:       req.EndsAt,
	}

	if err := s.repo.CreateAdSet(ctx, set); err != nil {
		return nil, err
	}

	return s.repo.GetAdSetByID(ctx, set.ID)
}

func (s *adminService) UpdateAdSet(ctx context.Context, id uuid.UUID, req *UpdateAdSetRequest) error {
	updates := map[string]interface{}{}
	if req.Name != nil {
		n := strings.TrimSpace(*req.Name)
		if n != "" {
			updates["name"] = n
		}
	}
	if req.CountryID != nil {
		updates["country_id"] = req.CountryID
	}
	if req.CurrencyCode != nil && strings.TrimSpace(*req.CurrencyCode) != "" {
		updates["currency_code"] = strings.ToUpper(strings.TrimSpace(*req.CurrencyCode))
	}
	if req.ServiceSlug != nil {
		updates["service_slug"] = strings.ToLower(strings.TrimSpace(*req.ServiceSlug))
	}
	if req.Status != nil {
		updates["status"] = strings.ToLower(strings.TrimSpace(*req.Status))
	}
	if req.BidModel != nil {
		updates["bid_model"] = strings.ToLower(strings.TrimSpace(*req.BidModel))
	}
	if req.BidAmount != nil {
		updates["bid_amount"] = *req.BidAmount
	}
	if req.BudgetType != nil {
		updates["budget_type"] = strings.ToLower(strings.TrimSpace(*req.BudgetType))
	}
	if req.Budget != nil {
		updates["budget"] = *req.Budget
	}
	if req.Placements != nil {
		updates["placements"] = *req.Placements
	}
	if req.AudienceType != nil {
		updates["audience_type"] = strings.ToLower(strings.TrimSpace(*req.AudienceType))
	}
	if req.Targeting != nil {
		updates["targeting"] = *req.Targeting
	}
	if req.StartsAt != nil {
		updates["starts_at"] = *req.StartsAt
	}
	if req.EndsAt != nil {
		updates["ends_at"] = *req.EndsAt
	}
	if len(updates) == 0 {
		return nil
	}
	return s.repo.UpdateAdSet(ctx, id, updates)
}

func (s *adminService) DeleteAdSet(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteAdSet(ctx, id)
}

func (s *adminService) ListAds(ctx context.Context, campaignID, adSetID, merchantID *uuid.UUID, status, search string, page, limit int) ([]AdminAdCreativeItem, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit
	return s.repo.ListAds(ctx, campaignID, adSetID, merchantID, status, search, limit, offset)
}

func (s *adminService) GetAdByID(ctx context.Context, id uuid.UUID) (*AdminAdCreativeItem, error) {
	return s.repo.GetAdByID(ctx, id)
}

func (s *adminService) CreateAd(ctx context.Context, req *CreateAdRequest) (*AdminAdCreativeItem, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, fmt.Errorf("%w: ad name is required", ErrValidation)
	}
	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status == "" {
		status = "active"
	}
	format := strings.ToLower(strings.TrimSpace(req.Format))
	if format == "" {
		format = "single_image"
	}

	ad := &models.Ad{
		CampaignID:    req.CampaignID,
		AdSetID:       req.AdSetID,
		MerchantID:    req.MerchantID,
		Name:          name,
		Status:        status,
		Format:        format,
		Headline:      req.Headline,
		Body:          req.Body,
		MediaURL:      req.MediaURL,
		CarouselCards: req.CarouselCards,
		CTAText:       req.CTAText,
		CTALink:       req.CTALink,
		StylePreset:   req.StylePreset,
	}

	if err := s.repo.CreateAd(ctx, ad); err != nil {
		return nil, err
	}

	return s.repo.GetAdByID(ctx, ad.ID)
}

func (s *adminService) UpdateAd(ctx context.Context, id uuid.UUID, req *UpdateAdRequest) error {
	updates := map[string]interface{}{}
	if req.Name != nil {
		n := strings.TrimSpace(*req.Name)
		if n != "" {
			updates["name"] = n
		}
	}
	if req.Status != nil {
		updates["status"] = strings.ToLower(strings.TrimSpace(*req.Status))
	}
	if req.Format != nil {
		updates["format"] = strings.ToLower(strings.TrimSpace(*req.Format))
	}
	if req.Headline != nil {
		updates["headline"] = *req.Headline
	}
	if req.Body != nil {
		updates["body"] = *req.Body
	}
	if req.MediaURL != nil {
		updates["media_url"] = *req.MediaURL
	}
	if req.CarouselCards != nil {
		updates["carousel_cards"] = *req.CarouselCards
	}
	if req.CTAText != nil {
		updates["cta_text"] = *req.CTAText
	}
	if req.CTALink != nil {
		updates["cta_link"] = *req.CTALink
	}
	if req.StylePreset != nil {
		updates["style_preset"] = strings.TrimSpace(*req.StylePreset)
	}
	if len(updates) == 0 {
		return nil
	}
	return s.repo.UpdateAd(ctx, id, updates)
}

func (s *adminService) DeleteAd(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteAd(ctx, id)
}
