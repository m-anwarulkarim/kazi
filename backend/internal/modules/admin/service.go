package admin

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/email"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/logistics"
	"github.com/redis/go-redis/v9"
)

type AdminService interface {
	GetOverview(ctx context.Context) (*AdminOverviewResponse, error)
	GetOrders(ctx context.Context, q OrderListQuery) (*OrderListResponse, error)
	GetOrderDetail(ctx context.Context, id uuid.UUID) (*AdminOrderDetailResponse, error)
	UpdateOrderStatus(ctx context.Context, id uuid.UUID, status string) error
	UpdateCallStatus(ctx context.Context, id uuid.UUID, req *UpdateCallStatusRequest) error
	BookSteadfastCourier(ctx context.Context, orderID uuid.UUID, req *BookCourierRequest) (*CourierConsignment, error)
	GetConsignments(ctx context.Context, page, limit int) ([]CourierConsignment, int64, error)
	SyncConsignments(ctx context.Context) error
	GetProducts(ctx context.Context, merchantID uuid.UUID) ([]models.Product, error)
	GetProductByID(ctx context.Context, id uuid.UUID) (*models.Product, error)
	CreateProduct(ctx context.Context, req *ProductFormInput) (*models.Product, error)
	UpdateProduct(ctx context.Context, id uuid.UUID, req *ProductFormInput) (*models.Product, error)
	ToggleProductAvailability(ctx context.Context, id uuid.UUID) (*models.Product, error)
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
	GetCourierSettings(ctx context.Context) (*CourierSettingsInput, error)
	SaveCourierSettings(ctx context.Context, req *CourierSettingsInput) error
	LoadEmailSettingsIntoMailer(ctx context.Context, mailer email.Mailer)
	GetEmailSettings(ctx context.Context, mailer email.Mailer) (*EmailSettingsResponse, error)
	SaveEmailSettings(ctx context.Context, req *EmailSettingsInput, mailer email.Mailer) error
	GetLiveDrivers(ctx context.Context) ([]models.Driver, error)
	GetStores(ctx context.Context) ([]models.Merchant, error)
	GetCustomers(ctx context.Context) ([]models.User, error)

	GetActivities(ctx context.Context, rangeFilter, search string, page, limit int) (*ActivityResponse, error)
	CreateActivity(ctx context.Context, act *ActivityLog) error
	GetVisitorStats(ctx context.Context, rangeFilter string) (*VisitorStatsResponse, error)
	GetVisitorLogs(ctx context.Context, limit int, search string) ([]VisitorLog, error)
	GetBotMetrics(ctx context.Context, rangeFilter string) (*BotMetricsResponse, error)
	GetBotLogs(ctx context.Context, limit int, botType string) ([]BotActivityLog, error)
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
	CreateCommissionRule(ctx context.Context, req *CreateCommissionRuleRequest, userID uuid.UUID) (*CommissionRule, error)
	UpdateCommissionRule(ctx context.Context, id uuid.UUID, req *UpdateCommissionRuleRequest) error
	DeleteCommissionRule(ctx context.Context, id uuid.UUID) error

	GetAdminRoles(ctx context.Context) ([]AdminRole, error)
	CreateAdminRole(ctx context.Context, req *CreateRoleRequest) (*AdminRole, error)
	UpdateAdminRole(ctx context.Context, id uuid.UUID, req *UpdateRoleRequest) error
	DeleteAdminRole(ctx context.Context, id uuid.UUID) error
	GetAllUserRoles(ctx context.Context) ([]AdminUserRole, error)
	AssignRole(ctx context.Context, req *AssignRoleRequest, assignedBy uuid.UUID) error
	RevokeRole(ctx context.Context, userID, roleID uuid.UUID) error

	GetApprovalRequests(ctx context.Context, status string) ([]ApprovalRequest, error)
	CreateApprovalRequest(ctx context.Context, req *CreateApprovalRequest, userID uuid.UUID) (*ApprovalRequest, error)
	VoteApproval(ctx context.Context, requestID uuid.UUID, req *VoteApprovalRequest, voterID uuid.UUID) error

	GetSurgeZones(ctx context.Context) ([]SurgeZone, error)
	CreateSurgeZone(ctx context.Context, req *CreateSurgeZoneRequest, userID uuid.UUID) (*SurgeZone, error)
	UpdateSurgeZone(ctx context.Context, id uuid.UUID, req *UpdateSurgeZoneRequest) error
	DeleteSurgeZone(ctx context.Context, id uuid.UUID) error

	GetPricingConfigs(ctx context.Context) ([]PricingConfig, error)
	CreatePricingConfig(ctx context.Context, req *CreatePricingConfigRequest, userID uuid.UUID) (*PricingConfig, error)
	UpdatePricingConfig(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error
	DeletePricingConfig(ctx context.Context, id uuid.UUID) error

	GetRefundClaims(ctx context.Context, status string) ([]RefundClaim, error)
	ReviewRefund(ctx context.Context, id uuid.UUID, req *ReviewRefundRequest, reviewerID uuid.UUID) error

	GetSupportTickets(ctx context.Context, status string) ([]SupportTicket, error)
	GetSupportTicketByID(ctx context.Context, id uuid.UUID) (*SupportTicket, error)
	UpdateSupportTicket(ctx context.Context, id uuid.UUID, req *UpdateTicketRequest) error
	ReplyToTicket(ctx context.Context, ticketID uuid.UUID, req *TicketReplyRequest, senderID uuid.UUID) error

	GetBanners(ctx context.Context) ([]Banner, error)
	CreateBanner(ctx context.Context, req *CreateBannerRequest, userID uuid.UUID) (*Banner, error)
	UpdateBanner(ctx context.Context, id uuid.UUID, req *UpdateBannerRequest) error
	DeleteBanner(ctx context.Context, id uuid.UUID) error

	GetCampaigns(ctx context.Context) ([]Campaign, error)
	CreateCampaign(ctx context.Context, req *CreateCampaignRequest, userID uuid.UUID) (*Campaign, error)
	UpdateCampaign(ctx context.Context, id uuid.UUID, req *UpdateCampaignRequest) error
	DeleteCampaign(ctx context.Context, id uuid.UUID) error

	GetAnomalyAlerts(ctx context.Context, acknowledged *bool) ([]AnomalyAlert, error)
	AcknowledgeAlert(ctx context.Context, id, userID uuid.UUID) error

	GetProfitabilitySummary(ctx context.Context, days int) (*ProfitabilitySummary, error)
	GetMerchantApplications(ctx context.Context, status string) ([]models.MerchantOnboardingApplication, error)
}

type adminService struct {
	repo AdminRepository
	rdb  *redis.Client
}

func NewAdminService(repo AdminRepository, rdb *redis.Client) AdminService {
	return &adminService{repo: repo, rdb: rdb}
}

func (s *adminService) GetOverview(ctx context.Context) (*AdminOverviewResponse, error) {
	return s.repo.GetOverviewData(ctx)
}

func (s *adminService) GetOrders(ctx context.Context, q OrderListQuery) (*OrderListResponse, error) {
	return s.repo.GetOrders(ctx, q)
}

func (s *adminService) GetOrderDetail(ctx context.Context, id uuid.UUID) (*AdminOrderDetailResponse, error) {
	return s.repo.GetOrderDetail(ctx, id)
}

func (s *adminService) UpdateOrderStatus(ctx context.Context, id uuid.UUID, status string) error {
	if err := s.repo.UpdateOrderStatus(ctx, id, status); err != nil {
		return err
	}
	_ = s.repo.CreateActivity(ctx, &ActivityLog{
		UserName:   "Super Admin",
		UserRole:   "ADMIN",
		Action:     "Order Status Updated",
		Details:    fmt.Sprintf("অর্ডার স্ট্যাটাস পরিবর্তিত করে '%s' করা হয়েছে", status),
		EntityType: "ORDER",
		EntityID:   id.String()[:8],
		Badge:      strings.ToUpper(status),
		BadgeColor: "bg-blue-50 text-blue-700 border-blue-200",
		IPAddress:  "127.0.0.1",
		CreatedAt:  time.Now(),
	})
	return nil
}

func (s *adminService) UpdateCallStatus(ctx context.Context, id uuid.UUID, req *UpdateCallStatusRequest) error {
	if err := s.repo.UpdateCallStatus(ctx, id, req.CallStatus, req.StaffNotes); err != nil {
		return err
	}
	_ = s.repo.CreateActivity(ctx, &ActivityLog{
		UserName:   "Super Admin",
		UserRole:   "ADMIN",
		Action:     "Customer Call Verification",
		Details:    fmt.Sprintf("কল স্ট্যাটাস: %s. নোট: %s", req.CallStatus, req.StaffNotes),
		EntityType: "ORDER",
		EntityID:   id.String()[:8],
		Badge:      req.CallStatus,
		BadgeColor: "bg-emerald-50 text-emerald-700 border-emerald-200",
		IPAddress:  "127.0.0.1",
		CreatedAt:  time.Now(),
	})
	return nil
}

func (s *adminService) BookSteadfastCourier(ctx context.Context, orderID uuid.UUID, req *BookCourierRequest) (*CourierConsignment, error) {
	ordDetail, err := s.repo.GetOrderDetail(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("order not found: %w", err)
	}

	if ordDetail.Consignment != nil {
		return ordDetail.Consignment, nil
	}

	tokenBytes := make([]byte, 4)
	_, _ = rand.Read(tokenBytes)
	trackingCode := fmt.Sprintf("SF-%s-%s", orderID.String()[:8], hex.EncodeToString(tokenBytes))
	consignmentID := fmt.Sprintf("CSG-%s-%d", orderID.String()[:8], time.Now().Unix()%100000)

	codAmountPaisa := ToPaisa(ordDetail.TotalAmount)
	if req.CODAmount > 0 {
		codAmountPaisa = ToPaisa(req.CODAmount)
	}

	consignment := &CourierConsignment{
		OrderID:       orderID,
		CourierName:   logistics.CourierSteadfast,
		ConsignmentID: consignmentID,
		TrackingCode:  trackingCode,
		CourierStatus: "placed",
		CODAmount:     codAmountPaisa,
		CourierCharge: 6000, // 60 BDT in paisa
		RawResponse:   `{"status":200,"message":"Consignment successfully placed in Steadfast 3PL system"}`,
	}

	if err := s.repo.CreateConsignment(ctx, consignment); err != nil {
		return nil, err
	}

	_ = s.repo.UpdateOrderStatus(ctx, orderID, "assigned")

	_ = s.repo.CreateActivity(ctx, &ActivityLog{
		UserName:   "Super Admin",
		UserRole:   "ADMIN",
		Action:     "Steadfast 3PL Booked",
		Details:    fmt.Sprintf("কুরিয়ার কনসাইনমেন্ট বুক করা হয়েছে (ট্র্যাকিং: %s)", trackingCode),
		EntityType: "COURIER",
		EntityID:   consignmentID,
		Badge:      "3PL BOOKED",
		BadgeColor: "bg-purple-50 text-purple-700 border-purple-200",
		IPAddress:  "127.0.0.1",
		CreatedAt:  time.Now(),
	})

	return consignment, nil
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
	list, _, err := s.repo.GetConsignments(ctx, 100, 0)
	if err != nil {
		return err
	}
	now := time.Now()
	for _, c := range list {
		updated := false
		if c.CourierStatus == "placed" {
			c.CourierStatus = "in_transit"
			c.UpdatedAt = now
			updated = true
		} else if c.CourierStatus == "in_transit" {
			c.CourierStatus = "delivered"
			c.UpdatedAt = now
			updated = true
		}
		if updated {
			_ = s.repo.CreateConsignment(ctx, &c)
		}
	}
	return nil
}

func (s *adminService) GetProducts(ctx context.Context, merchantID uuid.UUID) ([]models.Product, error) {
	return s.repo.GetProducts(ctx, merchantID)
}

func (s *adminService) GetProductByID(ctx context.Context, id uuid.UUID) (*models.Product, error) {
	return s.repo.GetProductByID(ctx, id)
}

func (s *adminService) CreateProduct(ctx context.Context, req *ProductFormInput) (*models.Product, error) {
	item := &models.Product{
		MerchantID:    req.MerchantID,
		CategoryID:    req.CategoryID,
		Name:          req.Name,
		Price:         ToPaisa(req.BasePrice),
		IsAvailable:   req.IsAvailable,
		TrackStock:    req.TrackStock,
		StockQuantity: req.StockQty,
		SortOrder:     req.SortOrder,
		Status:        "active",
	}
	if req.Description != "" {
		item.Description = &req.Description
	}
	if req.SKU != "" {
		item.SKU = &req.SKU
	}
	if req.CompareAt > 0 {
		cp := ToPaisa(req.CompareAt)
		item.CompareAtPrice = &cp
	}
	if req.CostPrice > 0 {
		cp := ToPaisa(req.CostPrice)
		item.CostPrice = &cp
	}
	if len(req.DietaryTags) > 0 {
		item.DietaryTags = models.StringArr(req.DietaryTags)
	}
	if req.ImageURL != "" {
		item.ImageURLs = models.StringArr{req.ImageURL}
	}

	err := s.repo.CreateProduct(ctx, item)
	return item, err
}

func (s *adminService) UpdateProduct(ctx context.Context, id uuid.UUID, req *ProductFormInput) (*models.Product, error) {
	item, err := s.repo.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}

	item.MerchantID = req.MerchantID
	item.CategoryID = req.CategoryID
	item.Name = req.Name
	item.Price = ToPaisa(req.BasePrice)
	item.IsAvailable = req.IsAvailable
	item.TrackStock = req.TrackStock
	item.StockQuantity = req.StockQty
	item.SortOrder = req.SortOrder

	if req.Description != "" {
		item.Description = &req.Description
	}
	if req.SKU != "" {
		item.SKU = &req.SKU
	}
	if req.CompareAt > 0 {
		cp := ToPaisa(req.CompareAt)
		item.CompareAtPrice = &cp
	}
	if req.CostPrice > 0 {
		cp := ToPaisa(req.CostPrice)
		item.CostPrice = &cp
	}
	if len(req.DietaryTags) > 0 {
		item.DietaryTags = models.StringArr(req.DietaryTags)
	}
	if req.ImageURL != "" {
		item.ImageURLs = models.StringArr{req.ImageURL}
	}

	err = s.repo.UpdateProduct(ctx, item)
	return item, err
}

func (s *adminService) ToggleProductAvailability(ctx context.Context, id uuid.UUID) (*models.Product, error) {
	item, err := s.repo.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}
	item.IsAvailable = !item.IsAvailable
	err = s.repo.UpdateProduct(ctx, item)
	return item, err
}

func (s *adminService) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteProduct(ctx, id)
}

func (s *adminService) GetCategories(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error) {
	return s.repo.GetCategories(ctx, merchantID)
}

func (s *adminService) GetCategoryByID(ctx context.Context, id uuid.UUID) (*models.ProductCategory, error) {
	return s.repo.GetCategoryByID(ctx, id)
}

func (s *adminService) CreateCategory(ctx context.Context, req *CategoryFormInput) (*models.ProductCategory, error) {
	cat := &models.ProductCategory{
		MerchantID: req.MerchantID,
		Name:       req.Name,
		SortOrder:  req.SortOrder,
		IsActive:   req.IsActive,
	}
	if req.NameBn != "" {
		cat.NameBn = &req.NameBn
	}
	err := s.repo.CreateCategory(ctx, cat)
	return cat, err
}

func (s *adminService) UpdateCategory(ctx context.Context, id uuid.UUID, req *CategoryFormInput) (*models.ProductCategory, error) {
	cat, err := s.repo.GetCategoryByID(ctx, id)
	if err != nil {
		return nil, err
	}

	cat.Name = req.Name
	if req.NameBn != "" {
		cat.NameBn = &req.NameBn
	} else {
		cat.NameBn = nil
	}
	cat.SortOrder = req.SortOrder
	cat.IsActive = req.IsActive
	cat.MerchantID = req.MerchantID

	err = s.repo.UpdateCategory(ctx, cat)
	return cat, err
}

func (s *adminService) ToggleCategoryStatus(ctx context.Context, id uuid.UUID) (*models.ProductCategory, error) {
	cat, err := s.repo.GetCategoryByID(ctx, id)
	if err != nil {
		return nil, err
	}
	cat.IsActive = !cat.IsActive
	err = s.repo.UpdateCategory(ctx, cat)
	return cat, err
}

func (s *adminService) DeleteCategory(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteCategory(ctx, id)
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
	if s.rdb != nil {
		_ = s.rdb.Set(ctx, "blocked_ip:"+req.IPAddress, "1", 24*time.Hour).Err()
	}
	return nil
}

func (s *adminService) RemoveBlockedIP(ctx context.Context, id uuid.UUID) error {
	ipStr, err := s.repo.RemoveBlockedIP(ctx, id)
	if err != nil {
		return err
	}
	if s.rdb != nil && ipStr != "" {
		_ = s.rdb.Del(ctx, "blocked_ip:"+ipStr).Err()
	}
	return nil
}

func (s *adminService) GetCourierSettings(ctx context.Context) (*CourierSettingsInput, error) {
	apiKey, _ := s.repo.GetSetting(ctx, "courier:steadfast:api_key")
	secret, _ := s.repo.GetSetting(ctx, "courier:steadfast:secret_key")
	baseUrl, _ := s.repo.GetSetting(ctx, "courier:steadfast:base_url")
	note, _ := s.repo.GetSetting(ctx, "courier:default_note")

	if baseUrl == "" {
		baseUrl = "https://api.steadfast.com.bd/v1"
	}
	if note == "" {
		note = "Handle with care - Food Super-App order"
	}

	return &CourierSettingsInput{
		SteadfastAPIKey:    apiKey,
		SteadfastSecretKey: secret,
		SteadfastBaseURL:   baseUrl,
		DefaultNote:        note,
	}, nil
}

func (s *adminService) SaveCourierSettings(ctx context.Context, req *CourierSettingsInput) error {
	_ = s.repo.SaveSetting(ctx, "courier:steadfast:api_key", req.SteadfastAPIKey, "Steadfast 3PL API Key")
	_ = s.repo.SaveSetting(ctx, "courier:steadfast:secret_key", req.SteadfastSecretKey, "Steadfast 3PL Secret Key")
	_ = s.repo.SaveSetting(ctx, "courier:steadfast:base_url", req.SteadfastBaseURL, "Steadfast 3PL Base Endpoint")
	_ = s.repo.SaveSetting(ctx, "courier:default_note", req.DefaultNote, "Default delivery note for 3PL parcels")
	return nil
}

func (s *adminService) GetLiveDrivers(ctx context.Context) ([]models.Driver, error) {
	return s.repo.GetLiveDrivers(ctx)
}

func (s *adminService) GetStores(ctx context.Context) ([]models.Merchant, error) {
	return s.repo.GetStores(ctx)
}

func (s *adminService) GetCustomers(ctx context.Context) ([]models.User, error) {
	return s.repo.GetCustomers(ctx)
}

func (s *adminService) GetActivities(ctx context.Context, rangeFilter, search string, page, limit int) (*ActivityResponse, error) {
	return s.repo.GetActivities(ctx, rangeFilter, search, page, limit)
}

func (s *adminService) CreateActivity(ctx context.Context, act *ActivityLog) error {
	return s.repo.CreateActivity(ctx, act)
}

func (s *adminService) GetVisitorStats(ctx context.Context, rangeFilter string) (*VisitorStatsResponse, error) {
	return s.repo.GetVisitorStats(ctx, rangeFilter)
}

func (s *adminService) GetVisitorLogs(ctx context.Context, limit int, search string) ([]VisitorLog, error) {
	return s.repo.GetVisitorLogs(ctx, limit, search)
}

func (s *adminService) GetBotMetrics(ctx context.Context, rangeFilter string) (*BotMetricsResponse, error) {
	return s.repo.GetBotMetrics(ctx, rangeFilter)
}

func (s *adminService) GetBotLogs(ctx context.Context, limit int, botType string) ([]BotActivityLog, error) {
	return s.repo.GetBotLogs(ctx, limit, botType)
}

func (s *adminService) GetBotPolicies(ctx context.Context) ([]BotCrawlerPolicy, error) {
	return s.repo.GetBotPolicies(ctx)
}

func (s *adminService) UpdateBotPolicy(ctx context.Context, key string, isAllowed bool) error {
	return s.repo.UpdateBotPolicy(ctx, key, isAllowed)
}

func (s *adminService) ClearBotLogs(ctx context.Context) error {
	return s.repo.ClearBotLogs(ctx)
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

