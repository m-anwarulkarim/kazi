package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/email"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/reelsync"
	"github.com/kazi/delivery-platform/internal/shared/localize"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type AdminService interface {
	GetDB() *gorm.DB
	GetRDB() *redis.Client
	GetOverview(ctx context.Context, scope OverviewScope) (*AdminOverviewResponse, error)
	GetOrders(ctx context.Context, q OrderListQuery) (*OrderListResponse, error)
	GetOrderDetail(ctx context.Context, id uuid.UUID) (*AdminOrderDetailResponse, error)
	UpdateOrderStatus(ctx context.Context, id uuid.UUID, req *UpdateOrderStatusRequest) error
	SetOrderStatusService(svc OrderStatusService)
	SetReferralService(svc ReferralQualifier)
	UpdatePaymentStatus(ctx context.Context, id uuid.UUID, req *UpdatePaymentStatusRequest) error
	UpdateCallStatus(ctx context.Context, id uuid.UUID, req *UpdateCallStatusRequest) error
	UpdateOrderField(ctx context.Context, id uuid.UUID, req *UpdateOrderFieldRequest) error
	UpdateOrderItemQuantity(ctx context.Context, orderID, itemID uuid.UUID, quantity int) error
	RemoveOrderItem(ctx context.Context, orderID, itemID uuid.UUID) error
	ListReviews(ctx context.Context, q ReviewListQuery) (*ReviewListResponse, error)
	SetReviewFlag(ctx context.Context, id uuid.UUID, flagged bool) error
	DeleteReview(ctx context.Context, id uuid.UUID) error
	BookSteadfastCourier(ctx context.Context, orderID uuid.UUID, req *BookCourierRequest) (*CourierConsignment, error)
	GetConsignments(ctx context.Context, page, limit int) ([]CourierConsignment, int64, error)
	GetConsignmentsEnriched(ctx context.Context, q ConsignmentListQuery) (*ConsignmentsResponse, error)
	SyncConsignments(ctx context.Context) error
	SyncConsignmentsDetailed(ctx context.Context, simulateAdvance bool) (*CourierSyncResponse, error)
	TestCourierConnection(ctx context.Context) (*CourierTestResponse, error)
	UpdateConsignmentStatus(ctx context.Context, consignmentUUID uuid.UUID, req *UpdateConsignmentStatusRequest) (*CourierConsignment, error)
	GetEligibleOrdersForCourier(ctx context.Context, limit int) ([]EligibleCourierOrder, error)
	ProcessCourierWebhook(ctx context.Context, provider, authHeader string, payload *CourierWebhookPayload) (*CourierConsignment, error)
	GetProducts(ctx context.Context, merchantID uuid.UUID) ([]models.Product, error)
	GetProductByID(ctx context.Context, id uuid.UUID) (*models.Product, error)
	CreateProduct(ctx context.Context, req *ProductFormInput) (*models.Product, error)
	UpdateProduct(ctx context.Context, id uuid.UUID, req *ProductFormInput) (*models.Product, error)
	EnsureMasterProductForProduct(ctx context.Context, item *models.Product)
	ToggleProductAvailability(ctx context.Context, id uuid.UUID) (*models.Product, error)
	ToggleProductFeatured(ctx context.Context, id uuid.UUID) (*models.Product, error)
	DeleteProduct(ctx context.Context, id uuid.UUID) error
	GetCategories(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error)
	GetCategoryByID(ctx context.Context, id uuid.UUID) (*models.ProductCategory, error)
	CreateCategory(ctx context.Context, req *CategoryFormInput) (*models.ProductCategory, error)
	UpdateCategory(ctx context.Context, id uuid.UUID, req *CategoryFormInput) (*models.ProductCategory, error)
	ToggleCategoryStatus(ctx context.Context, id uuid.UUID) (*models.ProductCategory, error)
	DeleteCategory(ctx context.Context, id uuid.UUID) error
	GetBlockedIPs(ctx context.Context) ([]BlockedIP, error)
	GetBlockedIPList(ctx context.Context) ([]BlockedIPItem, error)
	GetSecurityStats(ctx context.Context) (*SecurityStatsResponse, error)
	CheckIPStatus(ctx context.Context, ip string) (*IPCheckResponse, error)
	GetSuspiciousIPCandidates(ctx context.Context, limit int) ([]SuspiciousIPCandidate, error)
	AddBlockedIP(ctx context.Context, req *BlockIPInput, adminUserID uuid.UUID) error
	RemoveBlockedIP(ctx context.Context, id uuid.UUID) error
	RemoveBlockedIPByAddress(ctx context.Context, ip string) error
	GetCourierSettings(ctx context.Context) (*CourierSettingsInput, error)
	SaveCourierSettings(ctx context.Context, req *CourierSettingsInput) error
	LoadEmailSettingsIntoMailer(ctx context.Context, mailer email.Mailer)
	GetEmailSettings(ctx context.Context, mailer email.Mailer) (*EmailSettingsResponse, error)
	SaveEmailSettings(ctx context.Context, req *EmailSettingsInput, mailer email.Mailer) error
	GetLiveDrivers(ctx context.Context) ([]LiveDriverItem, error)
	GetDriverByID(ctx context.Context, driverID uuid.UUID) (*models.Driver, error)
	CreateDriver(ctx context.Context, req *AdminCreateDriverInput) (*AdminCreateDriverResult, error)
	ReleaseDriver(ctx context.Context, driverID uuid.UUID) (*ReleaseDriverResult, error)
	UpdateDriver(ctx context.Context, driverID uuid.UUID, req *AdminUpdateDriverInput) (*models.Driver, error)
	UpdateDriverStatus(ctx context.Context, driverID uuid.UUID, status string) (*models.Driver, error)
	DeleteDriver(ctx context.Context, driverID uuid.UUID) error
	GetStores(ctx context.Context) ([]AdminStoreItem, error)
	GetStoreByID(ctx context.Context, id uuid.UUID) (*AdminStoreItem, error)
	CreateStore(ctx context.Context, ownerID uuid.UUID, req *AdminStoreFormInput) (*AdminStoreItem, error)
	UpdateStore(ctx context.Context, id uuid.UUID, req *AdminStoreFormInput) (*AdminStoreItem, error)
	UpdateStoreStatus(ctx context.Context, id uuid.UUID, status string) (*AdminStoreItem, error)
	ReassignStoreZone(ctx context.Context, id uuid.UUID, req *AdminStoreZoneInput) (*AdminStoreItem, error)
	DeleteStore(ctx context.Context, id uuid.UUID) error
	GetGlobalCategories(ctx context.Context) ([]GlobalCategoryItem, error)
	GetGlobalCategoriesFiltered(ctx context.Context, filter GlobalCategoryFilter) ([]GlobalCategoryItem, error)
	CreateGlobalCategory(ctx context.Context, req *GlobalCategoryFormInput) (*GlobalCategoryItem, error)
	UpdateGlobalCategory(ctx context.Context, id uuid.UUID, req *GlobalCategoryFormInput) (*GlobalCategoryItem, error)
	ToggleGlobalCategoryStatus(ctx context.Context, id uuid.UUID) (*GlobalCategoryItem, error)
	ToggleGlobalCategoryFeatured(ctx context.Context, id uuid.UUID) (*GlobalCategoryItem, error)
	ReorderGlobalCategories(ctx context.Context, items []AdminCuisineReorderItem) error
	DeleteGlobalCategory(ctx context.Context, id uuid.UUID) error
	GetCustomers(ctx context.Context) ([]models.User, error)

	GetActivities(ctx context.Context, q ActivityQuery) (*ActivityResponse, error)
	CreateActivity(ctx context.Context, act *ActivityLog) error
	GetVisitorStats(ctx context.Context, rangeFilter string) (*VisitorStatsResponse, error)
	GetVisitorLogs(ctx context.Context, limit int, search, rangeFilter string) ([]VisitorLog, error)
	GetVisitorEvents(ctx context.Context, q VisitorLogQuery) (*VisitorLogsPage, error)
	RecordVisitorEvent(ctx context.Context, log *VisitorLog) error
	GetBotMetrics(ctx context.Context, rangeFilter string) (*BotMetricsResponse, error)
	GetBotLogs(ctx context.Context, limit int, botType, rangeFilter, search string) ([]BotActivityLog, error)
	GetBotPolicies(ctx context.Context) ([]BotCrawlerPolicy, error)
	UpdateBotPolicy(ctx context.Context, key string, isAllowed bool) error
	ClearBotLogs(ctx context.Context) error

	GetGalleryMedia(ctx context.Context, q GalleryListQuery) (*GalleryListResponse, error)
	GetGalleryStats(ctx context.Context) (*GalleryStatsResponse, error)
	SaveGalleryMedia(ctx context.Context, item *GalleryMedia) (*GalleryMedia, error)
	DeleteGalleryMedia(ctx context.Context, id uuid.UUID) error
	SyncExistingMedia(ctx context.Context) (int, error)

	// Extended admin features
	GetCommissionRules(ctx context.Context) ([]CommissionRule, error)
	GetCommissionTargets(ctx context.Context) (*CommissionTargetsResponse, error)
	CreateCommissionRule(ctx context.Context, req *CreateCommissionRuleRequest, userID uuid.UUID) (*CommissionRule, error)
	UpdateCommissionRule(ctx context.Context, id uuid.UUID, req *UpdateCommissionRuleRequest) (*CommissionRule, error)
	DeleteCommissionRule(ctx context.Context, id uuid.UUID) error
	SimulateCommission(ctx context.Context, req *SimulateCommissionRequest) (*CommissionResolution, error)

	GetAdminRoles(ctx context.Context) ([]AdminRole, error)
	GetAdminRoleByID(ctx context.Context, id uuid.UUID) (*AdminRole, error)
	CreateAdminRole(ctx context.Context, req *CreateRoleRequest) (*AdminRole, error)
	UpdateAdminRole(ctx context.Context, id uuid.UUID, req *UpdateRoleRequest) error
	DeleteAdminRole(ctx context.Context, id uuid.UUID) error
	GetAllUserRoles(ctx context.Context) ([]AdminUserRole, error)
	AssignRole(ctx context.Context, req *AssignRoleRequest, assignedBy uuid.UUID) error
	RevokeRole(ctx context.Context, userID, roleID uuid.UUID) error

	GetApprovalRequests(ctx context.Context, status string, countryID *uuid.UUID) ([]ApprovalRequest, error)
	CreateApprovalRequest(ctx context.Context, req *CreateApprovalRequest, userID uuid.UUID, countryID *uuid.UUID, currencyCode string) (*ApprovalRequest, error)
	VoteApproval(ctx context.Context, requestID uuid.UUID, req *VoteApprovalRequest, voterID uuid.UUID) (*ApprovalRequest, error)
	CancelApprovalRequest(ctx context.Context, requestID, actorID uuid.UUID, isSuperAdmin bool) (*ApprovalRequest, error)
	CreateHighRiskApprovalIfRequired(ctx context.Context, reqType string, refID *uuid.UUID, refType, title, description string, amountMinor, thresholdMinor int64, requestedBy uuid.UUID, countryID *uuid.UUID, currencyCode string) (*ApprovalRequest, bool, error)

	GetSurgeZones(ctx context.Context) ([]SurgeZone, error)
	CreateSurgeZone(ctx context.Context, req *CreateSurgeZoneRequest, userID uuid.UUID) (*SurgeZone, error)
	UpdateSurgeZone(ctx context.Context, id uuid.UUID, req *UpdateSurgeZoneRequest) error
	DeleteSurgeZone(ctx context.Context, id uuid.UUID) error

	GetPricingConfigs(ctx context.Context) ([]PricingConfig, error)
	CreatePricingConfig(ctx context.Context, req *CreatePricingConfigRequest, userID uuid.UUID) (*PricingConfig, error)
	UpdatePricingConfig(ctx context.Context, id uuid.UUID, req *UpdatePricingConfigRequest) error
	DeletePricingConfig(ctx context.Context, id uuid.UUID) error

	GetRefundClaims(ctx context.Context, q RefundListQuery) (*RefundListResponse, error)
	ReviewRefund(ctx context.Context, id uuid.UUID, req *ReviewRefundRequest, reviewerID uuid.UUID) (*ReviewRefundResponse, error)

	GetSupportTickets(ctx context.Context, status string) ([]SupportTicket, error)
	GetSupportTicketByID(ctx context.Context, id uuid.UUID) (*SupportTicket, error)
	UpdateSupportTicket(ctx context.Context, id uuid.UUID, req *UpdateTicketRequest) error
	ReplyToTicket(ctx context.Context, ticketID uuid.UUID, req *TicketReplyRequest, senderID uuid.UUID) error

	GetCampaigns(ctx context.Context) ([]Campaign, error)
	CreateCampaign(ctx context.Context, req *CreateCampaignRequest, userID uuid.UUID) (*Campaign, error)
	UpdateCampaign(ctx context.Context, id uuid.UUID, req *UpdateCampaignRequest) error
	DeleteCampaign(ctx context.Context, id uuid.UUID) error

	GetAnomalyAlerts(ctx context.Context, q AnomalyAlertQuery) ([]AnomalyAlert, error)
	AcknowledgeAlert(ctx context.Context, id, userID uuid.UUID) error

	GetProfitabilitySummary(ctx context.Context, days int) (*ProfitabilitySummary, error)
	GetMerchantApplications(ctx context.Context, status, search string) ([]MerchantApplicationItem, error)
	GetMerchantApplicationByID(ctx context.Context, appID uuid.UUID) (*MerchantApplicationItem, error)
	UpdateMerchantApplication(ctx context.Context, appID, adminID uuid.UUID, req *AdminUpdateMerchantAppRequest) (*MerchantApplicationItem, error)
	GetMerchantApplicationHistory(ctx context.Context, appID uuid.UUID) ([]models.OnboardingAuditLog, error)
	ReviewMerchantApplication(ctx context.Context, appID, reviewerID uuid.UUID, req *ReviewMerchantApplicationRequest) error

	// Real-world Meta Ads Manager
	GetAdsSummary(ctx context.Context, merchantID *uuid.UUID) (*AdminAdsSummary, error)
	ListAdCampaigns(ctx context.Context, merchantID *uuid.UUID, status, search string, page, limit int) ([]AdminAdCampaignItem, int64, error)
	GetAdCampaignByID(ctx context.Context, id uuid.UUID) (*AdminAdCampaignItem, error)
	CreateAdCampaign(ctx context.Context, req *CreateAdCampaignRequest) (*AdminAdCampaignItem, error)
	UpdateAdCampaign(ctx context.Context, id uuid.UUID, req *UpdateAdCampaignRequest) error
	ReviewAdCampaign(ctx context.Context, id, reviewerID uuid.UUID, action, reason string) (*AdminAdCampaignItem, error)
	DeleteAdCampaign(ctx context.Context, id uuid.UUID) error

	ListAdSets(ctx context.Context, campaignID, merchantID *uuid.UUID, status, search string, page, limit int) ([]AdminAdSetItem, int64, error)
	GetAdSetByID(ctx context.Context, id uuid.UUID) (*AdminAdSetItem, error)
	CreateAdSet(ctx context.Context, req *CreateAdSetRequest) (*AdminAdSetItem, error)
	UpdateAdSet(ctx context.Context, id uuid.UUID, req *UpdateAdSetRequest) error
	DeleteAdSet(ctx context.Context, id uuid.UUID) error

	ListAds(ctx context.Context, campaignID, adSetID, merchantID *uuid.UUID, status, search string, page, limit int) ([]AdminAdCreativeItem, int64, error)
	GetAdByID(ctx context.Context, id uuid.UUID) (*AdminAdCreativeItem, error)
	CreateAd(ctx context.Context, req *CreateAdRequest) (*AdminAdCreativeItem, error)
	UpdateAd(ctx context.Context, id uuid.UUID, req *UpdateAdRequest) error
	DeleteAd(ctx context.Context, id uuid.UUID) error
}

// OrderStatusService is the validated order lifecycle owned by the order module.
type OrderStatusService interface {
	AdminUpdateStatus(ctx context.Context, orderID uuid.UUID, status string, actorID *uuid.UUID, notes string, externalCarrier bool) error
	AdminForceUpdateStatus(ctx context.Context, orderID uuid.UUID, status string, actorID *uuid.UUID, notes string, externalCarrier bool, force bool) error
}

type adminService struct {
	repo     AdminRepository
	rdb      *redis.Client
	orderSvc OrderStatusService
	referral ReferralQualifier
}

// ReferralQualifier is the minimal surface adminService needs from the referral module (resolve a
// pending referral once a merchant application is approved via this admin-side review flow) — kept
// narrow so admin doesn't depend on the full referral.ReferralService.
type ReferralQualifier interface {
	QualifyReferral(ctx context.Context, refereeUserID uuid.UUID, resolvedRole string) error
}

func (s *adminService) SetOrderStatusService(svc OrderStatusService) { s.orderSvc = svc }

func (s *adminService) SetReferralService(svc ReferralQualifier) { s.referral = svc }

func (s *adminService) GetRDB() *redis.Client { return s.rdb }

func NewAdminService(repo AdminRepository, rdb *redis.Client) AdminService {
	return &adminService{repo: repo, rdb: rdb}
}

func (s *adminService) GetOverview(ctx context.Context, scope OverviewScope) (*AdminOverviewResponse, error) {
	return s.repo.GetOverviewData(ctx, scope)
}

func (s *adminService) GetOrders(ctx context.Context, q OrderListQuery) (*OrderListResponse, error) {
	return s.repo.GetOrders(ctx, q)
}

func (s *adminService) GetOrderDetail(ctx context.Context, id uuid.UUID) (*AdminOrderDetailResponse, error) {
	return s.repo.GetOrderDetail(ctx, id)
}

type clientIPContextKey struct{}
type userAgentContextKey struct{}

func WithClientIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, clientIPContextKey{}, ip)
}

func WithUserAgent(ctx context.Context, ua string) context.Context {
	return context.WithValue(ctx, userAgentContextKey{}, ua)
}

func getClientIPFromCtx(ctx context.Context) string {
	if ip, ok := ctx.Value(clientIPContextKey{}).(string); ok {
		return ip
	}
	return ""
}

func getUserAgentFromCtx(ctx context.Context) string {
	if ua, ok := ctx.Value(userAgentContextKey{}).(string); ok {
		return ua
	}
	return ""
}

func getActorIDFromCtx(ctx context.Context) uuid.UUID {
	if uid, ok := ctx.Value(middleware.UserIDKey).(uuid.UUID); ok {
		return uid
	}
	return uuid.Nil
}

func (s *adminService) invalidateMerchantMenuCache(ctx context.Context, merchantID uuid.UUID) {
	if s.rdb == nil || merchantID == uuid.Nil {
		return
	}
	_ = s.rdb.Del(ctx,
		fmt.Sprintf("rest:menu:%s", merchantID.String()),
		fmt.Sprintf("restaurant:menu:%s", merchantID.String()),
	).Err()
}

func (s *adminService) logAdminAction(ctx context.Context, action, details, entityType, entityID, badge, badgeColor string) {
	var userIDPtr *uuid.UUID
	userName := "Admin"
	userRole := "ADMIN"

	if uid, ok := ctx.Value(middleware.UserIDKey).(uuid.UUID); ok && uid != uuid.Nil {
		userIDPtr = &uid
		userName, userRole = s.repo.GetUserDisplay(ctx, uid)
	}

	clientIP := ""
	if ip, ok := ctx.Value(clientIPContextKey{}).(string); ok {
		clientIP = ip
	}

	_ = s.repo.CreateActivity(ctx, &ActivityLog{
		UserID:     userIDPtr,
		UserName:   userName,
		UserRole:   userRole,
		Action:     action,
		Details:    details,
		EntityType: entityType,
		EntityID:   entityID,
		Badge:      badge,
		BadgeColor: badgeColor,
		IPAddress:  clientIP,
		CreatedAt:  time.Now(),
	})
}

func (s *adminService) UpdateOrderStatus(ctx context.Context, id uuid.UUID, req *UpdateOrderStatusRequest) error {
	var changedBy *uuid.UUID
	changedByRole := "admin"
	if uid, ok := ctx.Value(middleware.UserIDKey).(uuid.UUID); ok && uid != uuid.Nil {
		changedBy = &uid
		_, role := s.repo.GetUserDisplay(ctx, uid)
		if role != "" {
			changedByRole = role
		}
	}
	normalized, err := NormalizeOrderStatus(req.Status)
	if err != nil {
		return err
	}
	if s.orderSvc == nil {
		return fmt.Errorf("order lifecycle service is not configured")
	}
	notes := strings.TrimSpace(req.CancelReason)
	if notes == "" {
		notes = strings.TrimSpace(req.Note)
	}
	if err := s.orderSvc.AdminForceUpdateStatus(ctx, id, normalized, changedBy, notes, s.repo.HasCourierConsignment(ctx, id), req.Force); err != nil {
		return err
	}
	details := fmt.Sprintf("Updated order status to '%s' by %s", normalized, changedByRole)
	if req.Force {
		details = fmt.Sprintf("[Admin Force Override — no rider assigned] Updated order status to '%s' by %s", normalized, changedByRole)
	}
	if strings.TrimSpace(req.CancelReason) != "" {
		details += " — Reason: " + strings.TrimSpace(req.CancelReason)
	} else if strings.TrimSpace(req.Note) != "" {
		details += " — Note: " + strings.TrimSpace(req.Note)
	}
	s.logAdminAction(
		ctx,
		"Order Status Updated",
		details,
		"ORDER",
		id.String(),
		strings.ToUpper(normalized),
		"bg-blue-50 text-blue-700 border-blue-200",
	)
	return nil
}

func (s *adminService) UpdatePaymentStatus(ctx context.Context, id uuid.UUID, req *UpdatePaymentStatusRequest) error {
	var changedBy *uuid.UUID
	changedByRole := "admin"
	if uid, ok := ctx.Value(middleware.UserIDKey).(uuid.UUID); ok && uid != uuid.Nil {
		changedBy = &uid
		_, role := s.repo.GetUserDisplay(ctx, uid)
		if role != "" {
			changedByRole = role
		}
	}
	normalized, err := s.repo.UpdatePaymentStatus(ctx, id, req.PaymentStatus, req.Note, changedBy, changedByRole)
	if err != nil {
		return err
	}
	s.logAdminAction(
		ctx,
		"Payment Status Updated",
		fmt.Sprintf("Updated payment status to '%s'", normalized),
		"ORDER",
		id.String(),
		strings.ToUpper(normalized),
		"bg-emerald-50 text-emerald-700 border-emerald-200",
	)
	return nil
}

func (s *adminService) UpdateCallStatus(ctx context.Context, id uuid.UUID, req *UpdateCallStatusRequest) error {
	if err := s.repo.UpdateCallStatus(ctx, id, req.CallStatus, req.StaffNotes); err != nil {
		return err
	}
	details := fmt.Sprintf("Call status: %s", req.CallStatus)
	if strings.TrimSpace(req.StaffNotes) != "" {
		details = fmt.Sprintf("Call status: %s — Note: %s", req.CallStatus, strings.TrimSpace(req.StaffNotes))
	}
	s.logAdminAction(
		ctx,
		"Customer Call Verification",
		details,
		"CALL",
		id.String(),
		strings.ToUpper(req.CallStatus),
		"bg-emerald-50 text-emerald-700 border-emerald-200",
	)
	return nil
}

// UpdateOrderField backs the order-detail inline double-click-to-edit UI. It records
// the old → new value in both the activity feed and the audit_logs table.
func (s *adminService) UpdateOrderField(ctx context.Context, id uuid.UUID, req *UpdateOrderFieldRequest) error {
	actorID := getActorIDFromCtx(ctx)
	oldValue, newValue, err := s.repo.UpdateOrderField(ctx, id, req.Field, req.Value, actorID)
	if err != nil {
		return err
	}

	fieldLabel := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(req.Field)), "_", " ")
	_ = s.repo.WriteAuditLog(
		ctx, actorID, "admin.order.edit_field", "order", &id,
		map[string]string{req.Field: oldValue}, map[string]string{req.Field: newValue},
		getClientIPFromCtx(ctx), getUserAgentFromCtx(ctx),
	)
	s.logAdminAction(
		ctx,
		"Order Field Edited",
		fmt.Sprintf("%s: %q → %q", fieldLabel, oldValue, newValue),
		"ORDER",
		id.String(),
		strings.ToUpper(req.Field),
		"bg-amber-50 text-amber-700 border-amber-200",
	)
	return nil
}

func (s *adminService) UpdateOrderItemQuantity(ctx context.Context, orderID, itemID uuid.UUID, quantity int) error {
	actorID := getActorIDFromCtx(ctx)
	itemName, oldQty, err := s.repo.UpdateOrderItemQuantity(ctx, orderID, itemID, quantity)
	if err != nil {
		return err
	}
	_ = s.repo.WriteAuditLog(
		ctx, actorID, "admin.order.edit_item_qty", "order", &orderID,
		map[string]interface{}{"item_id": itemID.String(), "item": itemName, "quantity": oldQty},
		map[string]interface{}{"item_id": itemID.String(), "item": itemName, "quantity": quantity},
		getClientIPFromCtx(ctx), getUserAgentFromCtx(ctx),
	)
	s.logAdminAction(
		ctx,
		"Order Item Quantity Updated",
		fmt.Sprintf("%s: %d → %d", itemName, oldQty, quantity),
		"ORDER",
		orderID.String(),
		"ITEM_EDIT",
		"bg-amber-50 text-amber-700 border-amber-200",
	)
	return nil
}

func (s *adminService) RemoveOrderItem(ctx context.Context, orderID, itemID uuid.UUID) error {
	actorID := getActorIDFromCtx(ctx)
	itemName, err := s.repo.RemoveOrderItem(ctx, orderID, itemID)
	if err != nil {
		return err
	}
	_ = s.repo.WriteAuditLog(
		ctx, actorID, "admin.order.remove_item", "order", &orderID,
		map[string]interface{}{"item_id": itemID.String(), "item": itemName},
		map[string]interface{}{"removed": true},
		getClientIPFromCtx(ctx), getUserAgentFromCtx(ctx),
	)
	s.logAdminAction(
		ctx,
		"Order Item Removed",
		fmt.Sprintf("Removed %q from order", itemName),
		"ORDER",
		orderID.String(),
		"ITEM_REMOVED",
		"bg-rose-50 text-rose-700 border-rose-200",
	)
	return nil
}

func (s *adminService) ListReviews(ctx context.Context, q ReviewListQuery) (*ReviewListResponse, error) {
	return s.repo.ListReviews(ctx, q)
}

func (s *adminService) SetReviewFlag(ctx context.Context, id uuid.UUID, flagged bool) error {
	if err := s.repo.SetReviewFlag(ctx, id, flagged); err != nil {
		return err
	}
	action := "unflagged"
	if flagged {
		action = "flagged"
	}
	s.logAdminAction(ctx, "Review Moderated", "Review "+action, "REVIEW", id.String(), strings.ToUpper(action), "bg-amber-50 text-amber-700 border-amber-200")
	return nil
}

func (s *adminService) DeleteReview(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.DeleteReview(ctx, id); err != nil {
		return err
	}
	s.logAdminAction(ctx, "Review Deleted", "Review removed", "REVIEW", id.String(), "DELETED", "bg-rose-50 text-rose-700 border-rose-200")
	return nil
}

func (s *adminService) GetConsignments(ctx context.Context, page, limit int) ([]CourierConsignment, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit
	return s.repo.GetConsignments(ctx, limit, offset)
}

func (s *adminService) SyncConsignments(ctx context.Context) error {
	_, err := s.SyncConsignmentsDetailed(ctx, false)
	return err
}

func (s *adminService) GetProducts(ctx context.Context, merchantID uuid.UUID) ([]models.Product, error) {
	return s.repo.GetProducts(ctx, merchantID)
}

func (s *adminService) GetProductByID(ctx context.Context, id uuid.UUID) (*models.Product, error) {
	return s.repo.GetProductByID(ctx, id)
}

func (s *adminService) CreateProduct(ctx context.Context, req *ProductFormInput) (*models.Product, error) {
	if req.MerchantID == uuid.Nil && len(req.MerchantIDs) > 0 {
		for _, mid := range req.MerchantIDs {
			if mid != uuid.Nil {
				req.MerchantID = mid
				break
			}
		}
	}
	if req.MerchantID == uuid.Nil {
		return nil, fmt.Errorf("merchant_id or merchant_ids is required")
	}
	name := strings.TrimSpace(req.Name)
	desc := strings.TrimSpace(req.Description)
	nameBn := localize.ResolveBnField(name, req.NameBn, "", false)
	descBn := localize.ResolveBnField(desc, req.DescriptionBn, "", false)
	translations := localize.MergeTranslation(nil, map[string]string{
		"name":        name,
		"description": desc,
	}, req.Translations)

	item := &models.Product{
		MerchantID:    req.MerchantID,
		CategoryID:    req.CategoryID,
		Name:          name,
		NameBn:        nullIfEmptyString(nameBn),
		Description:   nullIfEmptyString(desc),
		DescriptionBn: nullIfEmptyString(descBn),
		Translations:  models.JSON(translations),
		Price:         ToPaisa(req.BasePrice),
		IsAvailable:   req.IsAvailable,
		IsFeatured:    req.IsFeatured,
		TrackStock:    req.TrackStock,
		StockQuantity: req.StockQty,
		SortOrder:     req.SortOrder,
		Status:        "active",
	}
	if req.PrepTimeMin != nil && *req.PrepTimeMin >= 0 {
		item.PrepTimeMin = req.PrepTimeMin
	}
	if req.SKU != "" {
		sku := strings.TrimSpace(req.SKU)
		item.SKU = &sku
	}
	if b := strings.TrimSpace(req.Barcode); b != "" {
		item.Barcode = &b
	}
	if br := strings.TrimSpace(req.Brand); br != "" {
		item.Brand = &br
	}
	if sl := strings.TrimSpace(req.Slug); sl != "" {
		if slugged := slugifyBrand(sl); slugged != "" {
			item.Slug = &slugged
		}
	}
	if mt := strings.TrimSpace(req.MetaTitle); mt != "" {
		item.MetaTitle = &mt
	}
	if md := strings.TrimSpace(req.MetaDescription); md != "" {
		item.MetaDescription = &md
	}
	if req.MetaKeywords != nil {
		item.MetaKeywords = models.StringArr(normalizeSEOKeywords(req.MetaKeywords))
	}
	if req.CompareAt > 0 {
		cp := ToPaisa(req.CompareAt)
		item.CompareAtPrice = &cp
	}
	if req.CostPrice > 0 {
		cp := ToPaisa(req.CostPrice)
		item.CostPrice = &cp
	}
	if req.DietaryTags != nil {
		item.DietaryTags = models.StringArr(req.DietaryTags)
	}
	if req.Allergens != nil {
		item.Allergens = models.StringArr(req.Allergens)
	}
	if sn := strings.TrimSpace(req.ShortName); sn != "" {
		item.ShortName = &sn
	}
	if ad := strings.TrimSpace(req.AIDescription); ad != "" {
		item.AIDescription = &ad
	} else {
		item.AIDescription = nil
	}
	if sl := strings.TrimSpace(req.SpiceLevel); sl != "" {
		item.SpiceLevel = &sl
	}
	if req.UnitID != nil {
		item.UnitID = req.UnitID
	}
	item.Currency = s.resolveMerchantCurrency(ctx, item.MerchantID)
	if req.DiscountReason != "" {
		dr := strings.TrimSpace(req.DiscountReason)
		item.DiscountReason = &dr
	}
	{
		mode := req.DiscountMode
		if mode == "" && item.CompareAtPrice != nil && *item.CompareAtPrice > item.Price {
			mode = models.DiscountModeSingle
		}
		normMode, normTiers := models.NormalizeAndValidateDiscountTiers(mode, req.DiscountTiers)
		item.DiscountMode = normMode
		item.DiscountTiers = models.MarshalDiscountTiers(normTiers)
		item.DiscountStartsAt = models.ParseOptionalTimestamp(req.DiscountStartsAt)
		item.DiscountEndsAt = models.ParseOptionalTimestamp(req.DiscountEndsAt)
	}
	if req.Unit != "" {
		u := strings.TrimSpace(req.Unit)
		item.Unit = &u
	}
	if req.SKU != "" {
		sku := strings.TrimSpace(req.SKU)
		item.SKU = &sku
	}
	if b := strings.TrimSpace(req.Barcode); b != "" {
		item.Barcode = &b
	} else {
		item.Barcode = nil
	}
	if br := strings.TrimSpace(req.Brand); br != "" {
		item.Brand = &br
	} else {
		item.Brand = nil
		item.BrandID = nil
	}
	if sl := strings.TrimSpace(req.Slug); sl != "" {
		if slugged := slugifyBrand(sl); slugged != "" {
			item.Slug = &slugged
		}
	} else {
		item.Slug = nil
	}
	if mt := strings.TrimSpace(req.MetaTitle); mt != "" {
		item.MetaTitle = &mt
	} else {
		item.MetaTitle = nil
	}
	if md := strings.TrimSpace(req.MetaDescription); md != "" {
		item.MetaDescription = &md
	} else {
		item.MetaDescription = nil
	}
	if req.MetaKeywords != nil {
		item.MetaKeywords = models.StringArr(normalizeSEOKeywords(req.MetaKeywords))
	}
	if req.BrandID != nil {
		item.BrandID = req.BrandID
		if item.Brand == nil || strings.TrimSpace(*item.Brand) == "" {
			var brandName string
			if err := s.repo.GetDB().WithContext(ctx).Table("brands").Select("name").Where("id = ?", *req.BrandID).Scan(&brandName).Error; err == nil && strings.TrimSpace(brandName) != "" {
				bn := strings.TrimSpace(brandName)
				item.Brand = &bn
			}
		}
	}
	if req.UnitValue != nil {
		item.UnitValue = req.UnitValue
	}
	if req.IsGlobalShippable != nil {
		item.IsGlobalShippable = *req.IsGlobalShippable
	}
	if req.ShippingWeightGram != nil && *req.ShippingWeightGram > 0 {
		item.ShippingWeightGram = req.ShippingWeightGram
	}
	if req.ShippingCategory != "" {
		sc := strings.TrimSpace(req.ShippingCategory)
		item.ShippingCategory = &sc
	}
	if req.ShelfLifeDays != nil && *req.ShelfLifeDays > 0 {
		item.ShelfLifeDays = req.ShelfLifeDays
	}
	if req.RequiresPrescription != nil {
		item.RequiresPrescription = *req.RequiresPrescription
	}
	if gn := strings.TrimSpace(req.GenericName); gn != "" {
		item.GenericName = &gn
	}
	if ds := strings.TrimSpace(req.DosageStrength); ds != "" {
		item.DosageStrength = &ds
	}
	if st := strings.ToLower(strings.TrimSpace(req.StorageType)); st != "" {
		item.StorageType = &st
	}
	if wt := strings.TrimSpace(req.WarrantyText); wt != "" {
		item.WarrantyText = &wt
	}
	if req.CountryOfOrigin != "" {
		co := strings.ToUpper(strings.TrimSpace(req.CountryOfOrigin))
		if len(co) == 2 {
			item.CountryOfOrigin = &co
		}
	}
	if req.GlobalPrice != nil && *req.GlobalPrice > 0 {
		gp := ToPaisa(*req.GlobalPrice)
		item.GlobalPrice = &gp
	}
	if req.GlobalCurrency != "" {
		gc := strings.ToUpper(strings.TrimSpace(req.GlobalCurrency))
		item.GlobalCurrency = &gc
	}
	if len(req.ImageURLs) > 0 {
		cleaned := make([]string, 0, len(req.ImageURLs))
		for _, u := range req.ImageURLs {
			if t := strings.TrimSpace(u); t != "" {
				cleaned = append(cleaned, t)
			}
		}
		if len(cleaned) > 0 {
			item.ImageURLs = models.StringArr(cleaned)
		}
	} else if req.ImageURL != "" {
		item.ImageURLs = models.StringArr{req.ImageURL}
	}

	err := s.repo.CreateProduct(ctx, item)
	if err == nil {
		_ = s.syncAdminProductCategoryLinks(ctx, item.ID, item.CategoryID, req.CategoryIDs)
		_ = s.syncAdminProductSKUVariants(ctx, item.ID, req.SKUVariants)
		_ = s.syncProductVariantsAndAddons(ctx, item.ID, req.Variants, req.Addons)
		_ = s.syncAdminProductModifierGroups(ctx, item.ID, req.ModifierGroups)
		if req.VideoURL != nil || req.ReelID != nil {
			var thumb string
			if len(item.ImageURLs) > 0 {
				thumb = item.ImageURLs[0]
			}
			vURL := ""
			if req.VideoURL != nil {
				vURL = *req.VideoURL
			}
			if res, sErr := reelsync.SyncProductReel(ctx, s.repo.GetDB(), reelsync.Params{
				ProductID:    item.ID,
				MerchantID:   item.MerchantID,
				ProductName:  item.Name,
				ThumbnailURL: thumb,
				VideoURL:     vURL,
				ReelID:       req.ReelID,
				IsAdmin:      true,
				ShouldSync:   true,
			}); sErr == nil {
				item.VideoURL = res.VideoURL
				item.ReelID = res.ReelID
			}
		}
		s.ensureMasterProductForAdminProduct(ctx, item, req)
		s.invalidateMerchantMenuCache(ctx, item.MerchantID)
		if len(req.MerchantIDs) > 1 && item.MasterProductID != nil && *item.MasterProductID != uuid.Nil {
			var extraIDs []uuid.UUID
			for _, mid := range req.MerchantIDs {
				if mid != uuid.Nil && mid != item.MerchantID {
					extraIDs = append(extraIDs, mid)
				}
			}
			if len(extraIDs) > 0 {
				var mp models.MasterProduct
				if db := s.repo.GetDB(); db != nil {
					if mErr := db.WithContext(ctx).First(&mp, "id = ?", *item.MasterProductID).Error; mErr == nil && mp.ID != uuid.Nil {
						initStock := 0
						if req.StockQty != nil {
							initStock = *req.StockQty
						}
						_ = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
							_, _, txErr := assignMasterProductTx(tx, &mp, extraIDs, nil, initStock)
							return txErr
						})
						for _, mid := range extraIDs {
							s.invalidateMerchantMenuCache(ctx, mid)
						}
					}
				}
			}
		}
	}
	return item, err
}

func (s *adminService) EnsureMasterProductForProduct(ctx context.Context, item *models.Product) {
	s.ensureMasterProductForAdminProduct(ctx, item, nil)
}

func canonicalMasterVertical(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch s {
	case "restaurant", "cafe", "cafe_tea", "bakery", "cloud_kitchen", "food", "dessert", "sweet_shop", "fast_food", "coffee":
		return "food"
	case "pharmacy", "medical", "healthcare", "medicine":
		return "pharmacy"
	case "grocery", "supermarket", "super_store", "superstore", "mart", "grocery_mart", "fresh_market", "meat_fish", "dark_store":
		return "grocery_mart"
	case "convenience", "convenience_store", "corner_shop", "retail", "retail_shop", "lifestyle", "pet_shop", "flowers_gifts":
		return "retail"
	case "fashion", "apparel", "clothing":
		return "fashion"
	case "electronics", "gadgets", "tech":
		return "electronics"
	default:
		if s == "" {
			return "grocery_mart"
		}
		return s
	}
}

func (s *adminService) ensureMasterProductForAdminProduct(ctx context.Context, item *models.Product, req *ProductFormInput) {
	if item == nil || item.ID == uuid.Nil || strings.TrimSpace(item.Name) == "" {
		return
	}
	if item.MasterProductID != nil && *item.MasterProductID != uuid.Nil {
		return
	}
	db := s.repo.GetDB().WithContext(ctx)
	if db == nil {
		return
	}

	var btype string
	_ = db.Table("merchants").Select("COALESCE(business_type, '')").Where("id = ?", item.MerchantID).Scan(&btype).Error
	vertical := canonicalMasterVertical(btype)
	serviceSlug := strings.ToLower(strings.TrimSpace(btype))
	if serviceSlug == "" {
		serviceSlug = vertical
	}

	// Resolve master_category_id from store's product_categories or merchant_categories fallback
	var masterCatID *uuid.UUID
	if item.CategoryID != nil && *item.CategoryID != uuid.Nil {
		var catRow struct {
			MasterCategoryID *uuid.UUID `gorm:"column:master_category_id"`
			Name             string     `gorm:"column:name"`
			Slug             string     `gorm:"column:slug"`
		}
		if err := db.Table("product_categories").
			Select("master_category_id, COALESCE(name, '') AS name, COALESCE(slug, '') AS slug").
			Where("id = ?", *item.CategoryID).
			Limit(1).Scan(&catRow).Error; err == nil {
			if catRow.MasterCategoryID != nil && *catRow.MasterCategoryID != uuid.Nil {
				mcid := *catRow.MasterCategoryID
				masterCatID = &mcid
			} else if catRow.Name != "" || catRow.Slug != "" {
				var matchedID uuid.UUID
				_ = db.Table("merchant_categories").
					Select("id").
					Where("is_active = true AND COALESCE(taxonomy_type, 'category') = 'category' AND LOWER(COALESCE(vertical, '')) = ? AND (LOWER(name) = LOWER(?) OR LOWER(slug) = LOWER(?))", vertical, catRow.Name, catRow.Slug).
					Limit(1).Scan(&matchedID).Error
				if matchedID != uuid.Nil {
					masterCatID = &matchedID
				}
			}
		}
	}

	// Dedupe against existing active master_products (barcode/sku first, then vertical + name)
	var existing models.MasterProduct
	found := false
	if item.Barcode != nil && strings.TrimSpace(*item.Barcode) != "" {
		if err := db.Where("is_active = true AND barcode = ?", strings.TrimSpace(*item.Barcode)).Limit(1).Find(&existing).Error; err == nil && existing.ID != uuid.Nil {
			found = true
		}
	}
	if !found && item.SKU != nil && strings.TrimSpace(*item.SKU) != "" {
		if err := db.Where("is_active = true AND sku = ?", strings.TrimSpace(*item.SKU)).Limit(1).Find(&existing).Error; err == nil && existing.ID != uuid.Nil {
			found = true
		}
	}
	if !found {
		if err := db.Where("is_active = true AND LOWER(vertical) = ? AND LOWER(BTRIM(name)) = LOWER(BTRIM(?))", vertical, item.Name).Limit(1).Find(&existing).Error; err == nil && existing.ID != uuid.Nil {
			found = true
		}
	}

	if found {
		if len(existing.Images) == 0 && len(item.ImageURLs) > 0 {
			_ = db.Model(&models.MasterProduct{}).Where("id = ?", existing.ID).Updates(map[string]any{
				"images":     item.ImageURLs,
				"updated_at": time.Now().UTC(),
			}).Error
		}
		_ = db.Table("products").Where("id = ?", item.ID).Update("master_product_id", existing.ID).Error
		mpID := existing.ID
		item.MasterProductID = &mpID
		return
	}

	modJSON := models.JSON("[]")
	if req != nil && req.ModifierGroups != nil && len(*req.ModifierGroups) > 0 {
		if b, err := json.Marshal(*req.ModifierGroups); err == nil {
			modJSON = models.JSON(b)
		}
	}
	addonJSON := models.JSON("[]")
	if req != nil && req.Addons != nil && len(*req.Addons) > 0 {
		if b, err := json.Marshal(*req.Addons); err == nil {
			addonJSON = models.JSON(b)
		}
	}
	skuJSON := models.JSON("[]")
	if req != nil && req.SKUVariants != nil && len(*req.SKUVariants) > 0 {
		if b, err := json.Marshal(*req.SKUVariants); err == nil {
			skuJSON = models.JSON(b)
		}
	}

	images := item.ImageURLs
	if images == nil {
		images = models.StringArr{}
	}
	dietary := item.DietaryTags
	if dietary == nil {
		dietary = models.StringArr{}
	}
	allergens := item.Allergens
	if allergens == nil {
		allergens = models.StringArr{}
	}
	curr := strings.ToUpper(strings.TrimSpace(item.Currency))
	if len(curr) != 3 {
		curr = "BDT"
	}

	now := time.Now().UTC()
	mp := &models.MasterProduct{
		ID:                    uuid.New(),
		MasterCategoryID:      masterCatID,
		Vertical:              vertical,
		ServiceSlug:           &serviceSlug,
		Name:                  item.Name,
		NameBn:                item.NameBn,
		Brand:                 item.Brand,
		SKU:                   item.SKU,
		Barcode:               item.Barcode,
		Description:           item.Description,
		AIDescription:         item.AIDescription,
		Images:                images,
		DefaultPrice:          item.Price,
		Currency:              curr,
		Unit:                  item.Unit,
		UnitValue:             item.UnitValue,
		DietaryTags:           dietary,
		Allergens:             allergens,
		SpiceLevel:            item.SpiceLevel,
		ShelfLifeDays:         item.ShelfLifeDays,
		RequiresPrescription:  item.RequiresPrescription,
		GenericName:           item.GenericName,
		DosageStrength:        item.DosageStrength,
		StorageType:           item.StorageType,
		WarrantyText:          item.WarrantyText,
		DefaultModifierGroups: modJSON,
		DefaultAddons:         addonJSON,
		DefaultSKUVariants:    skuJSON,
		IsActive:              true,
		CreatedAt:             now,
		UpdatedAt:             now,
	}
	if err := db.Create(mp).Error; err == nil {
		_ = db.Table("products").Where("id = ?", item.ID).Update("master_product_id", mp.ID).Error
		mpID := mp.ID
		item.MasterProductID = &mpID
	}
}

func (s *adminService) resolveMerchantCurrency(ctx context.Context, merchantID uuid.UUID) string {
	var m models.Merchant
	if err := s.repo.GetDB().WithContext(ctx).Select("id", "country_id").First(&m, "id = ?", merchantID).Error; err == nil {
		if c := strings.TrimSpace(m.ResolveCurrency(s.repo.GetDB().WithContext(ctx))); c != "" {
			return strings.ToUpper(c)
		}
	}
	return "BDT"
}

func (s *adminService) UpdateProduct(ctx context.Context, id uuid.UUID, req *ProductFormInput) (*models.Product, error) {
	item, err := s.repo.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}
	oldMerchantID := item.MerchantID

	curNameBn := ""
	if item.NameBn != nil {
		curNameBn = *item.NameBn
	}
	curDescBn := ""
	if item.DescriptionBn != nil {
		curDescBn = *item.DescriptionBn
	}
	name := strings.TrimSpace(req.Name)
	desc := strings.TrimSpace(req.Description)
	nameBn := localize.ResolveBnField(name, req.NameBn, curNameBn, true)
	descBn := localize.ResolveBnField(desc, req.DescriptionBn, curDescBn, true)
	translations := localize.MergeTranslation([]byte(item.Translations), map[string]string{
		"name":        name,
		"description": desc,
	}, req.Translations)

	item.MerchantID = req.MerchantID
	item.CategoryID = req.CategoryID
	item.Name = name
	item.NameBn = nullIfEmptyString(nameBn)
	item.Description = nullIfEmptyString(desc)
	item.DescriptionBn = nullIfEmptyString(descBn)
	item.Translations = models.JSON(translations)
	item.Price = ToPaisa(req.BasePrice)
	item.Currency = s.resolveMerchantCurrency(ctx, item.MerchantID)
	item.IsAvailable = req.IsAvailable
	item.IsFeatured = req.IsFeatured
	item.TrackStock = req.TrackStock
	item.StockQuantity = req.StockQty
	item.SortOrder = req.SortOrder

	if req.PrepTimeMin != nil && *req.PrepTimeMin >= 0 {
		item.PrepTimeMin = req.PrepTimeMin
	}

	if trimmed := strings.TrimSpace(req.SKU); trimmed != "" {
		item.SKU = &trimmed
	} else {
		item.SKU = nil
	}
	if trimmed := strings.TrimSpace(req.DiscountReason); trimmed != "" {
		item.DiscountReason = &trimmed
	} else {
		item.DiscountReason = nil
	}
	{
		mode := req.DiscountMode
		if mode == "" && item.CompareAtPrice != nil && *item.CompareAtPrice > item.Price {
			mode = models.DiscountModeSingle
		}
		normMode, normTiers := models.NormalizeAndValidateDiscountTiers(mode, req.DiscountTiers)
		item.DiscountMode = normMode
		item.DiscountTiers = models.MarshalDiscountTiers(normTiers)
		item.DiscountStartsAt = models.ParseOptionalTimestamp(req.DiscountStartsAt)
		item.DiscountEndsAt = models.ParseOptionalTimestamp(req.DiscountEndsAt)
	}
	if trimmed := strings.TrimSpace(req.Unit); trimmed != "" {
		item.Unit = &trimmed
	} else {
		item.Unit = nil
	}
	if req.UnitID != nil {
		item.UnitID = req.UnitID
		if item.Unit == nil || strings.TrimSpace(*item.Unit) == "" {
			var unitCode string
			if err := s.repo.GetDB().WithContext(ctx).Table("product_units").Select("COALESCE(NULLIF(code,''), label)").Where("id = ?", *req.UnitID).Scan(&unitCode).Error; err == nil && strings.TrimSpace(unitCode) != "" {
				uc := strings.TrimSpace(unitCode)
				item.Unit = &uc
			}
		}
	}
	if req.SKU != "" {
		sku := strings.TrimSpace(req.SKU)
		item.SKU = &sku
	}
	if b := strings.TrimSpace(req.Barcode); b != "" {
		item.Barcode = &b
	} else {
		item.Barcode = nil
	}
	if br := strings.TrimSpace(req.Brand); br != "" {
		item.Brand = &br
	} else {
		item.Brand = nil
		item.BrandID = nil
	}
	if sl := strings.TrimSpace(req.Slug); sl != "" {
		if slugged := slugifyBrand(sl); slugged != "" {
			item.Slug = &slugged
		}
	} else {
		item.Slug = nil
	}
	if mt := strings.TrimSpace(req.MetaTitle); mt != "" {
		item.MetaTitle = &mt
	} else {
		item.MetaTitle = nil
	}
	if md := strings.TrimSpace(req.MetaDescription); md != "" {
		item.MetaDescription = &md
	} else {
		item.MetaDescription = nil
	}
	if req.MetaKeywords != nil {
		item.MetaKeywords = models.StringArr(normalizeSEOKeywords(req.MetaKeywords))
	}
	if req.BrandID != nil {
		item.BrandID = req.BrandID
		if item.Brand == nil || strings.TrimSpace(*item.Brand) == "" {
			var brandName string
			if err := s.repo.GetDB().WithContext(ctx).Table("brands").Select("name").Where("id = ?", *req.BrandID).Scan(&brandName).Error; err == nil && strings.TrimSpace(brandName) != "" {
				bn := strings.TrimSpace(brandName)
				item.Brand = &bn
			}
		}
	}
	if req.UnitValue != nil {
		item.UnitValue = req.UnitValue
	}
	if req.CompareAt > 0 {
		cp := ToPaisa(req.CompareAt)
		item.CompareAtPrice = &cp
	} else {
		item.CompareAtPrice = nil
	}
	if req.CostPrice > 0 {
		cp := ToPaisa(req.CostPrice)
		item.CostPrice = &cp
	} else {
		item.CostPrice = nil
	}
	if req.DietaryTags != nil {
		item.DietaryTags = models.StringArr(req.DietaryTags)
	}
	if req.Allergens != nil {
		item.Allergens = models.StringArr(req.Allergens)
	}
	if sn := strings.TrimSpace(req.ShortName); sn != "" {
		item.ShortName = &sn
	} else {
		item.ShortName = nil
	}
	if ad := strings.TrimSpace(req.AIDescription); ad != "" {
		item.AIDescription = &ad
	} else {
		item.AIDescription = nil
	}
	if sl := strings.TrimSpace(req.SpiceLevel); sl != "" {
		item.SpiceLevel = &sl
	} else {
		item.SpiceLevel = nil
	}
	if req.UnitID != nil {
		item.UnitID = req.UnitID
	}
	if req.IsGlobalShippable != nil {
		item.IsGlobalShippable = *req.IsGlobalShippable
	}
	if req.ShippingWeightGram != nil {
		if *req.ShippingWeightGram > 0 {
			item.ShippingWeightGram = req.ShippingWeightGram
		} else {
			item.ShippingWeightGram = nil
		}
	}
	if req.ShippingCategory != "" {
		sc := strings.TrimSpace(req.ShippingCategory)
		item.ShippingCategory = &sc
	} else if req.IsGlobalShippable != nil && !*req.IsGlobalShippable {
		item.ShippingCategory = nil
	}
	if req.ShelfLifeDays != nil {
		if *req.ShelfLifeDays > 0 {
			item.ShelfLifeDays = req.ShelfLifeDays
		} else {
			item.ShelfLifeDays = nil
		}
	}
	if req.RequiresPrescription != nil {
		item.RequiresPrescription = *req.RequiresPrescription
	}
	if gn := strings.TrimSpace(req.GenericName); gn != "" {
		item.GenericName = &gn
	} else {
		item.GenericName = nil
	}
	if ds := strings.TrimSpace(req.DosageStrength); ds != "" {
		item.DosageStrength = &ds
	} else {
		item.DosageStrength = nil
	}
	if st := strings.ToLower(strings.TrimSpace(req.StorageType)); st != "" {
		item.StorageType = &st
	} else {
		item.StorageType = nil
	}
	if wt := strings.TrimSpace(req.WarrantyText); wt != "" {
		item.WarrantyText = &wt
	} else {
		item.WarrantyText = nil
	}
	if trimmed := strings.ToUpper(strings.TrimSpace(req.CountryOfOrigin)); len(trimmed) == 2 {
		item.CountryOfOrigin = &trimmed
	} else if req.CountryOfOrigin == "" && req.IsGlobalShippable != nil {
		item.CountryOfOrigin = nil
	}
	if req.GlobalPrice != nil {
		if *req.GlobalPrice > 0 {
			gp := ToPaisa(*req.GlobalPrice)
			item.GlobalPrice = &gp
		} else {
			item.GlobalPrice = nil
		}
	}
	if trimmed := strings.ToUpper(strings.TrimSpace(req.GlobalCurrency)); trimmed != "" {
		item.GlobalCurrency = &trimmed
	}

	if req.ImageURLs != nil {
		cleaned := make([]string, 0, len(req.ImageURLs))
		for _, u := range req.ImageURLs {
			if t := strings.TrimSpace(u); t != "" {
				cleaned = append(cleaned, t)
			}
		}
		item.ImageURLs = models.StringArr(cleaned)
	} else if req.ImageURL != "" {
		item.ImageURLs = models.StringArr{req.ImageURL}
	}

	// Clear association slices before Save so GORM doesn't try partial upserts
	item.Variants = nil
	item.SKUVariants = nil
	item.Addons = nil
	item.ModifierGroups = nil
	item.Merchant = nil
	item.Category = nil

	err = s.repo.UpdateProduct(ctx, item)
	if err == nil {
		_ = s.syncAdminProductCategoryLinks(ctx, item.ID, item.CategoryID, req.CategoryIDs)
		_ = s.syncAdminProductSKUVariants(ctx, item.ID, req.SKUVariants)
		if syncErr := s.syncProductVariantsAndAddons(ctx, item.ID, req.Variants, req.Addons); syncErr != nil {
			return nil, syncErr
		}
		if syncErr := s.syncAdminProductModifierGroups(ctx, item.ID, req.ModifierGroups); syncErr != nil {
			return nil, syncErr
		}
		if item.MasterProductID == nil || *item.MasterProductID == uuid.Nil {
			s.ensureMasterProductForAdminProduct(ctx, item, req)
		}
		if req.VideoURL != nil || req.ReelID != nil {
			var thumb string
			if len(item.ImageURLs) > 0 {
				thumb = item.ImageURLs[0]
			}
			vURL := ""
			if req.VideoURL != nil {
				vURL = *req.VideoURL
			}
			if res, sErr := reelsync.SyncProductReel(ctx, s.repo.GetDB(), reelsync.Params{
				ProductID:    item.ID,
				MerchantID:   item.MerchantID,
				ProductName:  item.Name,
				ThumbnailURL: thumb,
				VideoURL:     vURL,
				ReelID:       req.ReelID,
				IsAdmin:      true,
				ShouldSync:   true,
			}); sErr == nil {
				item.VideoURL = res.VideoURL
				item.ReelID = res.ReelID
			}
		}
		s.invalidateMerchantMenuCache(ctx, item.MerchantID)
		if oldMerchantID != item.MerchantID {
			s.invalidateMerchantMenuCache(ctx, oldMerchantID)
		}
	}
	return item, err
}

func (s *adminService) syncAdminProductSKUVariants(ctx context.Context, productID uuid.UUID, list *[]AdminSKUVariantInput) error {
	if list == nil || productID == uuid.Nil {
		return nil
	}
	db := s.repo.GetDB()
	if db == nil {
		return nil
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("product_id = ?", productID).Delete(&models.ProductSKUVariant{}).Error; err != nil {
			return err
		}
		for i, v := range *list {
			name := strings.TrimSpace(v.Name)
			if name == "" {
				continue
			}
			var attrJSON models.JSON
			if len(v.Attributes) > 0 {
				if raw, merr := json.Marshal(v.Attributes); merr == nil {
					attrJSON = models.JSON(raw)
				}
			}
			avail := true
			if v.IsAvailable != nil {
				avail = *v.IsAvailable
			}
			var cmpPtr, costPtr *int64
			if v.CompareAtPrice > 0 {
				c := ToPaisa(v.CompareAtPrice)
				cmpPtr = &c
			}
			if v.CostPrice > 0 {
				c := ToPaisa(v.CostPrice)
				costPtr = &c
			}
			row := models.ProductSKUVariant{
				ID:             uuid.New(),
				ProductID:      productID,
				Name:           name,
				Attributes:     attrJSON,
				SKU:            trimStrPtrVal(v.SKU),
				Barcode:        trimStrPtrVal(v.Barcode),
				Price:          ToPaisa(v.Price),
				CompareAtPrice: cmpPtr,
				CostPrice:      costPtr,
				StockQuantity:  v.StockQuantity,
				IsAvailable:    avail,
				ImageURL:       trimStrPtrVal(v.ImageURL),
				SortOrder:      i,
			}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *adminService) syncAdminProductCategoryLinks(ctx context.Context, productID uuid.UUID, primaryID *uuid.UUID, categoryIDs []uuid.UUID) error {
	db := s.repo.GetDB()
	if db == nil || productID == uuid.Nil {
		return nil
	}
	// Merge primaryID + unique categoryIDs
	seen := map[uuid.UUID]bool{}
	ordered := make([]uuid.UUID, 0, len(categoryIDs)+1)
	if primaryID != nil && *primaryID != uuid.Nil {
		seen[*primaryID] = true
		ordered = append(ordered, *primaryID)
	}
	for _, cid := range categoryIDs {
		if cid != uuid.Nil && !seen[cid] {
			seen[cid] = true
			ordered = append(ordered, cid)
		}
	}
	if len(ordered) == 0 {
		return nil
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`DELETE FROM product_category_links WHERE product_id = ?`, productID).Error; err != nil {
			return err
		}
		for i, cid := range ordered {
			isPrimary := i == 0
			if primaryID != nil && *primaryID != uuid.Nil {
				isPrimary = cid == *primaryID
			}
			if err := tx.Exec(`
				INSERT INTO product_category_links (product_id, category_id, is_primary)
				VALUES (?, ?, ?)
				ON CONFLICT (product_id, category_id) DO UPDATE SET is_primary = EXCLUDED.is_primary`,
				productID, cid, isPrimary,
			).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *adminService) syncAdminProductModifierGroups(ctx context.Context, productID uuid.UUID, groups *[]AdminModifierGroupInput) error {
	if groups == nil {
		return nil
	}
	db := s.repo.GetDB()
	if db == nil {
		return nil
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`DELETE FROM product_modifier_options WHERE group_id IN (SELECT id FROM product_modifier_groups WHERE product_id = ?)`, productID).Error; err != nil {
			return err
		}
		if err := tx.Where("product_id = ?", productID).Delete(&models.ProductModifierGroup{}).Error; err != nil {
			return err
		}
		for i, g := range *groups {
			name := strings.TrimSpace(g.Name)
			if name == "" {
				continue
			}
			selType := strings.ToLower(strings.TrimSpace(g.SelectionType))
			if selType != models.ModifierSelectionMultiple {
				selType = models.ModifierSelectionSingle
			}
			minSel := g.MinSelect
			maxSel := g.MaxSelect
			if selType == models.ModifierSelectionSingle {
				maxSel = 1
				if g.IsMandatory {
					minSel = 1
				} else {
					minSel = 0
				}
			} else {
				if maxSel < 1 {
					maxSel = 1
				}
				if minSel < 0 {
					minSel = 0
				}
				if g.IsMandatory && minSel < 1 {
					minSel = 1
				}
				if minSel > maxSel {
					maxSel = minSel
				}
			}
			mg := models.ProductModifierGroup{
				ID:            uuid.New(),
				ProductID:     productID,
				Name:          name,
				IsMandatory:   g.IsMandatory,
				SelectionType: selType,
				MinSelect:     minSel,
				MaxSelect:     maxSel,
				SortOrder:     i,
				IsActive:      true,
			}
			if bn := strings.TrimSpace(g.NameBn); bn != "" {
				mg.NameBn = &bn
			}
			if err := tx.Create(&mg).Error; err != nil {
				return err
			}
			for j, opt := range g.Options {
				optName := strings.TrimSpace(opt.Name)
				if optName == "" {
					continue
				}
				avail := true
				if opt.IsAvailable != nil {
					avail = *opt.IsAvailable
				}
				mo := models.ProductModifierOption{
					ID:          uuid.New(),
					GroupID:     mg.ID,
					Name:        optName,
					PriceDelta:  opt.PriceDelta,
					IsDefault:   opt.IsDefault,
					IsAvailable: avail,
					SortOrder:   j,
					Metadata:    models.JSON("{}"),
				}
				if bn := strings.TrimSpace(opt.NameBn); bn != "" {
					mo.NameBn = &bn
				}
				if err := tx.Create(&mo).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (s *adminService) syncProductVariantsAndAddons(ctx context.Context, productID uuid.UUID, variants *[]AdminVariantInput, addons *[]AdminAddonInput) error {
	if variants == nil && addons == nil {
		return nil
	}
	db := s.repo.GetDB()
	if db == nil {
		return nil
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if variants != nil {
			if err := tx.Exec(`DELETE FROM product_variant_options WHERE variant_id IN (SELECT id FROM product_variants WHERE product_id = ?)`, productID).Error; err != nil {
				return err
			}
			if err := tx.Exec(`DELETE FROM product_variants WHERE product_id = ?`, productID).Error; err != nil {
				return err
			}
			for i, v := range *variants {
				vName := strings.TrimSpace(v.Name)
				if vName == "" {
					continue
				}
				var vNameBn *string
				if t := strings.TrimSpace(v.NameBn); t != "" {
					vNameBn = &t
				}
				maxSel := v.MaxSelect
				if maxSel < 1 {
					maxSel = 1
				}
				mv := models.ProductVariant{
					ID:         uuid.New(),
					ProductID:  productID,
					Name:       vName,
					NameBn:     vNameBn,
					IsRequired: v.IsRequired,
					MinSelect:  v.MinSelect,
					MaxSelect:  maxSel,
					SortOrder:  i,
				}
				if err := tx.Create(&mv).Error; err != nil {
					return err
				}
				for j, opt := range v.Options {
					oName := strings.TrimSpace(opt.Name)
					if oName == "" {
						continue
					}
					var oNameBn *string
					if t := strings.TrimSpace(opt.NameBn); t != "" {
						oNameBn = &t
					}
					mo := models.ProductVariantOption{
						ID:            uuid.New(),
						VariantID:     mv.ID,
						Name:          oName,
						NameBn:        oNameBn,
						PriceModifier: ToPaisa(opt.PriceModifier),
						IsDefault:     opt.IsDefault,
						IsAvailable:   opt.IsAvailable,
						SortOrder:     j,
					}
					if err := tx.Create(&mo).Error; err != nil {
						return err
					}
				}
			}
		}

		if addons != nil {
			if err := tx.Exec(`DELETE FROM product_addons WHERE product_id = ?`, productID).Error; err != nil {
				return err
			}
			for i, a := range *addons {
				aName := strings.TrimSpace(a.Name)
				if aName == "" {
					continue
				}
				var aNameBn *string
				if t := strings.TrimSpace(a.NameBn); t != "" {
					aNameBn = &t
				}
				ma := models.ProductAddon{
					ID:          uuid.New(),
					ProductID:   productID,
					Name:        aName,
					NameBn:      aNameBn,
					Price:       ToPaisa(a.Price),
					IsAvailable: a.IsAvailable,
					SortOrder:   i,
				}
				if err := tx.Create(&ma).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (s *adminService) ToggleProductAvailability(ctx context.Context, id uuid.UUID) (*models.Product, error) {
	item, err := s.repo.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}
	item.IsAvailable = !item.IsAvailable
	err = s.repo.UpdateProduct(ctx, item)
	if err == nil {
		s.invalidateMerchantMenuCache(ctx, item.MerchantID)
	}
	return item, err
}

func (s *adminService) ToggleProductFeatured(ctx context.Context, id uuid.UUID) (*models.Product, error) {
	item, err := s.repo.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}
	item.IsFeatured = !item.IsFeatured
	err = s.repo.UpdateProduct(ctx, item)
	if err == nil {
		s.invalidateMerchantMenuCache(ctx, item.MerchantID)
	}
	return item, err
}

func (s *adminService) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	item, _ := s.repo.GetProductByID(ctx, id)
	if err := s.repo.DeleteProduct(ctx, id); err != nil {
		return err
	}
	if item != nil {
		s.invalidateMerchantMenuCache(ctx, item.MerchantID)
	}
	return nil
}

func (s *adminService) GetCategories(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error) {
	return s.repo.GetCategories(ctx, merchantID)
}

func (s *adminService) GetCategoryByID(ctx context.Context, id uuid.UUID) (*models.ProductCategory, error) {
	return s.repo.GetCategoryByID(ctx, id)
}

func (s *adminService) CreateCategory(ctx context.Context, req *CategoryFormInput) (*models.ProductCategory, error) {
	name := strings.TrimSpace(req.Name)
	nameBn := localize.ResolveBnField(name, req.NameBn, "", false)
	translations := localize.MergeTranslation(nil, map[string]string{"name": name}, req.Translations)

	cat := &models.ProductCategory{
		MerchantID:    req.MerchantID,
		Name:          name,
		NameBn:        nullIfEmptyString(nameBn),
		Translations:  models.JSON(translations),
		SortOrder:     req.SortOrder,
		IsActive:      req.IsActive,
		CreatedByRole: "admin",
	}
	if req.ParentID != nil && *req.ParentID != uuid.Nil {
		cat.ParentID = req.ParentID
	}
	if strings.TrimSpace(req.Slug) != "" {
		sl := strings.TrimSpace(req.Slug)
		cat.Slug = &sl
	}
	if mt := strings.TrimSpace(req.MetaTitle); mt != "" {
		cat.MetaTitle = &mt
	}
	if md := strings.TrimSpace(req.MetaDescription); md != "" {
		cat.MetaDescription = &md
	}
	if req.MetaKeywords != nil {
		cat.MetaKeywords = models.StringArr(normalizeSEOKeywords(req.MetaKeywords))
	}
	if strings.TrimSpace(req.IconURL) != "" {
		ic := strings.TrimSpace(req.IconURL)
		cat.IconURL = &ic
	}
	if req.IsLockedByAdmin != nil {
		cat.IsLockedByAdmin = *req.IsLockedByAdmin
	}
	if err := s.repo.CreateCategory(ctx, cat); err != nil {
		return nil, err
	}
	s.invalidateMerchantMenuCache(ctx, cat.MerchantID)
	s.logAdminAction(
		ctx,
		"Category Created",
		fmt.Sprintf("Created menu category '%s' (sort order %d)", cat.Name, cat.SortOrder),
		"CATEGORY",
		cat.ID.String(),
		"CREATED",
		"bg-emerald-50 text-emerald-700 border-emerald-200",
	)
	return cat, nil
}

func (s *adminService) UpdateCategory(ctx context.Context, id uuid.UUID, req *CategoryFormInput) (*models.ProductCategory, error) {
	cat, err := s.repo.GetCategoryByID(ctx, id)
	if err != nil {
		return nil, err
	}
	oldMerchantID := cat.MerchantID

	curNameBn := ""
	if cat.NameBn != nil {
		curNameBn = *cat.NameBn
	}
	name := strings.TrimSpace(req.Name)
	nameBn := localize.ResolveBnField(name, req.NameBn, curNameBn, true)
	translations := localize.MergeTranslation([]byte(cat.Translations), map[string]string{"name": name}, req.Translations)

	cat.Name = name
	cat.NameBn = nullIfEmptyString(nameBn)
	cat.Translations = models.JSON(translations)
	if strings.TrimSpace(req.Slug) != "" {
		sl := strings.TrimSpace(req.Slug)
		cat.Slug = &sl
	}
	if mt := strings.TrimSpace(req.MetaTitle); mt != "" {
		cat.MetaTitle = &mt
	} else {
		cat.MetaTitle = nil
	}
	if md := strings.TrimSpace(req.MetaDescription); md != "" {
		cat.MetaDescription = &md
	} else {
		cat.MetaDescription = nil
	}
	if req.MetaKeywords != nil {
		cat.MetaKeywords = models.StringArr(normalizeSEOKeywords(req.MetaKeywords))
	}
	if strings.TrimSpace(req.IconURL) != "" {
		ic := strings.TrimSpace(req.IconURL)
		cat.IconURL = &ic
	} else {
		cat.IconURL = nil
	}
	if req.ParentID != nil && *req.ParentID != uuid.Nil {
		cat.ParentID = req.ParentID
	} else {
		cat.ParentID = nil
	}
	if oldMerchantID != req.MerchantID && cat.ParentID != nil {
		// Moving to another store: detach old-store parent if needed
		if p, pErr := s.repo.GetCategoryByID(ctx, *cat.ParentID); pErr != nil || p.MerchantID != req.MerchantID {
			cat.ParentID = nil
		}
	}
	if req.IsLockedByAdmin != nil {
		cat.IsLockedByAdmin = *req.IsLockedByAdmin
	}
	cat.SortOrder = req.SortOrder
	cat.IsActive = req.IsActive
	cat.MerchantID = req.MerchantID

	if err := s.repo.UpdateCategory(ctx, cat); err != nil {
		return nil, err
	}
	if oldMerchantID != req.MerchantID {
		if err := s.repo.ReassignCategoryProductsMerchant(ctx, id, req.MerchantID); err != nil {
			return nil, err
		}
		s.invalidateMerchantMenuCache(ctx, oldMerchantID)
	}
	s.invalidateMerchantMenuCache(ctx, req.MerchantID)
	s.logAdminAction(
		ctx,
		"Category Updated",
		fmt.Sprintf("Updated menu category '%s' (sort order %d)", cat.Name, cat.SortOrder),
		"CATEGORY",
		cat.ID.String(),
		"UPDATED",
		"bg-blue-50 text-blue-700 border-blue-200",
	)
	return cat, nil
}

func (s *adminService) ToggleCategoryStatus(ctx context.Context, id uuid.UUID) (*models.ProductCategory, error) {
	cat, err := s.repo.GetCategoryByID(ctx, id)
	if err != nil {
		return nil, err
	}
	cat.IsActive = !cat.IsActive
	if err := s.repo.UpdateCategory(ctx, cat); err != nil {
		return nil, err
	}
	s.invalidateMerchantMenuCache(ctx, cat.MerchantID)
	badge := "DISABLED"
	badgeColor := "bg-amber-50 text-amber-700 border-amber-200"
	if cat.IsActive {
		badge = "ACTIVE"
		badgeColor = "bg-emerald-50 text-emerald-700 border-emerald-200"
	}
	s.logAdminAction(
		ctx,
		"Category Status Toggled",
		fmt.Sprintf("Set menu category '%s' status to %s", cat.Name, badge),
		"CATEGORY",
		cat.ID.String(),
		badge,
		badgeColor,
	)
	return cat, nil
}

func (s *adminService) DeleteCategory(ctx context.Context, id uuid.UUID) error {
	cat, _ := s.repo.GetCategoryByID(ctx, id)
	if err := s.repo.DeleteCategory(ctx, id); err != nil {
		return err
	}
	name := id.String()
	if cat != nil {
		name = cat.Name
		s.invalidateMerchantMenuCache(ctx, cat.MerchantID)
	}
	s.logAdminAction(
		ctx,
		"Category Deleted",
		fmt.Sprintf("Deleted menu category '%s' (linked products unlinked)", name),
		"CATEGORY",
		id.String(),
		"DELETED",
		"bg-rose-50 text-rose-700 border-rose-200",
	)
	return nil
}

func (s *adminService) GetBlockedIPs(ctx context.Context) ([]BlockedIP, error) {
	return s.repo.GetBlockedIPs(ctx)
}

func (s *adminService) GetBlockedIPList(ctx context.Context) ([]BlockedIPItem, error) {
	return s.repo.GetBlockedIPList(ctx)
}

func (s *adminService) GetSecurityStats(ctx context.Context) (*SecurityStatsResponse, error) {
	redisActive := false
	if s.rdb != nil {
		if err := s.rdb.Ping(ctx).Err(); err == nil {
			redisActive = true
		}
	}
	return s.repo.GetSecurityStats(ctx, redisActive)
}

func (s *adminService) CheckIPStatus(ctx context.Context, ip string) (*IPCheckResponse, error) {
	inRedis := false
	if s.rdb != nil {
		c, err := s.rdb.Exists(ctx, "blocked_ip:"+ip).Result()
		if err == nil && c > 0 {
			inRedis = true
		}
	}
	return s.repo.CheckIPStatus(ctx, ip, inRedis)
}

func (s *adminService) GetSuspiciousIPCandidates(ctx context.Context, limit int) ([]SuspiciousIPCandidate, error) {
	return s.repo.GetSuspiciousIPCandidates(ctx, limit)
}

func (s *adminService) AddBlockedIP(ctx context.Context, req *BlockIPInput, adminUserID uuid.UUID) error {
	var adminIDPtr *uuid.UUID
	if adminUserID != uuid.Nil {
		adminIDPtr = &adminUserID
	}
	blockType := req.BlockType
	if blockType == "" {
		blockType = "Permanent"
	}
	item := &BlockedIP{
		IPAddress:   req.IPAddress,
		PhoneNumber: req.PhoneNumber,
		BlockType:   blockType,
		Reason:      req.Reason,
		BlockedByID: adminIDPtr,
	}
	if err := s.repo.AddBlockedIP(ctx, item); err != nil {
		return err
	}
	middleware.InvalidateIPBlockCache(req.IPAddress)
	if s.rdb != nil {
		_ = s.rdb.Set(ctx, "blocked_ip:"+req.IPAddress, "1", 24*time.Hour).Err()
	}
	s.logAdminAction(
		ctx,
		"IP Address Blocked",
		fmt.Sprintf("Blocked IP %s (%s)", req.IPAddress, req.Reason),
		"SECURITY",
		req.IPAddress,
		"BLOCKED",
		"bg-rose-50 text-rose-700 border-rose-200",
	)
	return nil
}

func (s *adminService) RemoveBlockedIP(ctx context.Context, id uuid.UUID) error {
	ipStr, err := s.repo.RemoveBlockedIP(ctx, id)
	if err != nil {
		return err
	}
	middleware.InvalidateIPBlockCache(ipStr)
	if s.rdb != nil && ipStr != "" {
		_ = s.rdb.Del(ctx, "blocked_ip:"+ipStr).Err()
	}
	s.logAdminAction(
		ctx,
		"IP Address Unblocked",
		fmt.Sprintf("Removed IP %s from WAF blocklist", ipStr),
		"SECURITY",
		ipStr,
		"UNBLOCKED",
		"bg-emerald-50 text-emerald-700 border-emerald-200",
	)
	return nil
}

func (s *adminService) RemoveBlockedIPByAddress(ctx context.Context, ip string) error {
	cleanIP := strings.TrimSpace(ip)
	if err := s.repo.RemoveBlockedIPByAddress(ctx, cleanIP); err != nil {
		return err
	}
	middleware.InvalidateIPBlockCache(cleanIP)
	if s.rdb != nil && cleanIP != "" {
		_ = s.rdb.Del(ctx, "blocked_ip:"+cleanIP).Err()
	}
	s.logAdminAction(
		ctx,
		"IP Address Unblocked",
		fmt.Sprintf("Removed IP %s from WAF blocklist", cleanIP),
		"SECURITY",
		cleanIP,
		"UNBLOCKED",
		"bg-emerald-50 text-emerald-700 border-emerald-200",
	)
	return nil
}

func (s *adminService) GetCourierSettings(ctx context.Context) (*CourierSettingsInput, error) {
	apiKey, _ := s.repo.GetSetting(ctx, "courier:steadfast:api_key")
	secret, _ := s.repo.GetSetting(ctx, "courier:steadfast:secret_key")
	baseUrl, _ := s.repo.GetSetting(ctx, "courier:steadfast:base_url")
	note, _ := s.repo.GetSetting(ctx, "courier:default_note")
	webhookSecret, _ := s.repo.GetSetting(ctx, "courier:webhook_secret")
	_, mode, apiConnected, dhakaCharge, outsideCharge := s.getProviderStatuses(ctx)

	if baseUrl == "" {
		baseUrl = "https://portal.packzy.com/api/v1"
	}
	if note == "" {
		note = "Handle with care - Food Super-App order"
	}

	return &CourierSettingsInput{
		SteadfastAPIKey:    apiKey,
		SteadfastSecretKey: secret,
		SteadfastBaseURL:   baseUrl,
		DefaultNote:        note,
		DhakaCharge:        dhakaCharge,
		OutsideDhakaCharge: outsideCharge,
		WebhookSecret:      webhookSecret,
		Mode:               mode,
		APIConnected:       apiConnected,
		WebhookURL:         "/api/v1/webhooks/courier/steadfast",
	}, nil
}

func (s *adminService) SaveCourierSettings(ctx context.Context, req *CourierSettingsInput) error {
	_ = s.repo.SaveSetting(ctx, "courier:steadfast:api_key", strings.TrimSpace(req.SteadfastAPIKey), "Steadfast 3PL API Key")
	_ = s.repo.SaveSetting(ctx, "courier:steadfast:secret_key", strings.TrimSpace(req.SteadfastSecretKey), "Steadfast 3PL Secret Key")
	_ = s.repo.SaveSetting(ctx, "courier:steadfast:base_url", strings.TrimSpace(req.SteadfastBaseURL), "Steadfast 3PL Base Endpoint")
	_ = s.repo.SaveSetting(ctx, "courier:default_note", strings.TrimSpace(req.DefaultNote), "Default delivery note for 3PL parcels")
	if req.DhakaCharge > 0 {
		_ = s.repo.SaveSetting(ctx, "courier:dhaka_charge", fmt.Sprintf("%.0f", req.DhakaCharge), "Inside Dhaka 3PL courier charge (BDT)")
	}
	if req.OutsideDhakaCharge > 0 {
		_ = s.repo.SaveSetting(ctx, "courier:outside_dhaka_charge", fmt.Sprintf("%.0f", req.OutsideDhakaCharge), "Outside Dhaka 3PL courier charge (BDT)")
	}
	_ = s.repo.SaveSetting(ctx, "courier:webhook_secret", strings.TrimSpace(req.WebhookSecret), "Shared secret token for incoming 3PL webhooks")

	s.logAdminAction(
		ctx,
		"Courier Settings Updated",
		"Updated 3PL courier API credentials, delivery rates, and webhook secret",
		"COURIER",
		"settings",
		"UPDATED",
		"bg-blue-50 text-blue-700 border-blue-200",
	)
	return nil
}

func (s *adminService) GetLiveDrivers(ctx context.Context) ([]LiveDriverItem, error) {
	return s.repo.GetLiveDrivers(ctx)
}

func (s *adminService) GetDriverByID(ctx context.Context, driverID uuid.UUID) (*models.Driver, error) {
	return s.repo.GetDriverByID(ctx, driverID)
}

func (s *adminService) CreateDriver(ctx context.Context, req *AdminCreateDriverInput) (*AdminCreateDriverResult, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}
	if strings.TrimSpace(req.FullName) == "" {
		return nil, errors.New("full_name is required")
	}
	if strings.TrimSpace(req.Phone) == "" {
		return nil, errors.New("phone is required")
	}
	res, err := s.repo.CreateDriver(ctx, req)
	if err != nil {
		return nil, err
	}
	name := req.FullName
	if res.Driver != nil && res.Driver.User != nil && res.Driver.User.FullName != "" {
		name = res.Driver.User.FullName
	}
	idStr := ""
	if res.Driver != nil {
		idStr = res.Driver.ID.String()
	}
	s.logAdminAction(
		ctx,
		"Rider Created",
		fmt.Sprintf("Created rider '%s' directly from admin panel", name),
		"DRIVER",
		idStr,
		"CREATED",
		"bg-emerald-50 text-emerald-700 border-emerald-200",
	)
	return res, nil
}

func (s *adminService) ReleaseDriver(ctx context.Context, driverID uuid.UUID) (*ReleaseDriverResult, error) {
	return s.repo.ReleaseDriver(ctx, driverID)
}

func (s *adminService) UpdateDriverStatus(ctx context.Context, driverID uuid.UUID, status string) (*models.Driver, error) {
	status = strings.ToLower(strings.TrimSpace(status))
	if status == "active" {
		status = "online"
	}
	if status != "online" && status != "offline" && status != "busy" && status != "inactive" && status != "suspended" {
		return nil, errors.New("status must be online, offline, busy, active, inactive or suspended")
	}
	return s.repo.UpdateDriverStatus(ctx, driverID, status)
}

func (s *adminService) UpdateDriver(ctx context.Context, driverID uuid.UUID, req *AdminUpdateDriverInput) (*models.Driver, error) {
	if req.Status != nil {
		st := strings.ToLower(strings.TrimSpace(*req.Status))
		if st == "active" {
			st = "online"
		}
		if st != "" && st != "online" && st != "offline" && st != "busy" && st != "inactive" && st != "suspended" {
			return nil, errors.New("status must be online, offline, busy, active, inactive or suspended")
		}
		req.Status = &st
	}
	drv, err := s.repo.UpdateDriver(ctx, driverID, req)
	if err != nil {
		return nil, err
	}
	name := driverID.String()
	if drv.User != nil && drv.User.FullName != "" {
		name = drv.User.FullName
	}
	s.logAdminAction(
		ctx,
		"Rider Updated",
		fmt.Sprintf("Updated profile/location for rider '%s'", name),
		"DRIVER",
		driverID.String(),
		"UPDATED",
		"bg-blue-50 text-blue-700 border-blue-200",
	)
	return drv, nil
}

func (s *adminService) DeleteDriver(ctx context.Context, driverID uuid.UUID) error {
	name, err := s.repo.DeleteDriver(ctx, driverID)
	if err != nil {
		return err
	}
	if name == "" {
		name = driverID.String()
	}
	s.logAdminAction(
		ctx,
		"Rider Deleted",
		fmt.Sprintf("Soft-deleted rider '%s' and unassigned their active work", name),
		"DRIVER",
		driverID.String(),
		"DELETED",
		"bg-rose-50 text-rose-700 border-rose-200",
	)
	return nil
}

func (s *adminService) GetCustomers(ctx context.Context) ([]models.User, error) {
	return s.repo.GetCustomers(ctx)
}

func (s *adminService) GetActivities(ctx context.Context, q ActivityQuery) (*ActivityResponse, error) {
	return s.repo.GetActivities(ctx, q)
}

func (s *adminService) CreateActivity(ctx context.Context, act *ActivityLog) error {
	return s.repo.CreateActivity(ctx, act)
}

func (s *adminService) GetVisitorStats(ctx context.Context, rangeFilter string) (*VisitorStatsResponse, error) {
	return s.repo.GetVisitorStats(ctx, rangeFilter)
}

func (s *adminService) GetVisitorEvents(ctx context.Context, q VisitorLogQuery) (*VisitorLogsPage, error) {
	return s.repo.GetVisitorEvents(ctx, q)
}

func (s *adminService) GetVisitorLogs(ctx context.Context, limit int, search, rangeFilter string) ([]VisitorLog, error) {
	return s.repo.GetVisitorLogs(ctx, limit, search, rangeFilter)
}

func (s *adminService) RecordVisitorEvent(ctx context.Context, log *VisitorLog) error {
	return s.repo.RecordVisitorEvent(ctx, log)
}

func (s *adminService) GetBotMetrics(ctx context.Context, rangeFilter string) (*BotMetricsResponse, error) {
	return s.repo.GetBotMetrics(ctx, rangeFilter)
}

func (s *adminService) GetBotLogs(ctx context.Context, limit int, botType, rangeFilter, search string) ([]BotActivityLog, error) {
	return s.repo.GetBotLogs(ctx, limit, botType, rangeFilter, search)
}

func (s *adminService) GetBotPolicies(ctx context.Context) ([]BotCrawlerPolicy, error) {
	return s.repo.GetBotPolicies(ctx)
}

func (s *adminService) UpdateBotPolicy(ctx context.Context, key string, isAllowed bool) error {
	if err := s.repo.UpdateBotPolicy(ctx, key, isAllowed); err != nil {
		return err
	}
	middleware.InvalidateBotPolicyCache()
	statusLabel := "BLOCKED"
	badgeColor := "bg-rose-50 text-rose-700 border-rose-200"
	if isAllowed {
		statusLabel = "ALLOWED"
		badgeColor = "bg-emerald-50 text-emerald-700 border-emerald-200"
	}
	s.logAdminAction(
		ctx,
		"Bot Policy Updated",
		fmt.Sprintf("Updated edge bot policy '%s' to %s", key, statusLabel),
		"BOT_POLICY",
		key,
		statusLabel,
		badgeColor,
	)
	return nil
}

func (s *adminService) ClearBotLogs(ctx context.Context) error {
	if err := s.repo.ClearBotLogs(ctx); err != nil {
		return err
	}
	s.logAdminAction(
		ctx,
		"Bot Logs Cleared",
		"Cleared bot activity telemetry log table",
		"BOT_POLICY",
		"clear",
		"CLEARED",
		"bg-amber-50 text-amber-700 border-amber-200",
	)
	return nil
}

func (s *adminService) GetGalleryMedia(ctx context.Context, q GalleryListQuery) (*GalleryListResponse, error) {
	return s.repo.GetGalleryMedia(ctx, q)
}

func (s *adminService) GetGalleryStats(ctx context.Context) (*GalleryStatsResponse, error) {
	return s.repo.GetGalleryStats(ctx)
}

func (s *adminService) SaveGalleryMedia(ctx context.Context, item *GalleryMedia) (*GalleryMedia, error) {
	return s.repo.SaveGalleryMedia(ctx, item)
}

func (s *adminService) DeleteGalleryMedia(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteGalleryMedia(ctx, id)
}

func (s *adminService) SyncExistingMedia(ctx context.Context) (int, error) {
	return s.repo.SyncExistingMedia(ctx)
}

// GetDB forwards to the repository so handlers can execute raw queries (admin user management).
func (s *adminService) GetDB() *gorm.DB { return s.repo.GetDB() }
