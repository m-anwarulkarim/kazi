package admin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

var (
	ErrInvalidOrderStatus   = errors.New("invalid order status")
	ErrInvalidPaymentStatus = errors.New("invalid payment status")
)

type AdminRepository interface {
	GetOverviewData(ctx context.Context) (*AdminOverviewResponse, error)
	GetOrders(ctx context.Context, q OrderListQuery) (*OrderListResponse, error)
	GetOrderDetail(ctx context.Context, id uuid.UUID) (*AdminOrderDetailResponse, error)
	UpdateOrderStatus(ctx context.Context, id uuid.UUID, status, cancelReason, note string, changedBy *uuid.UUID, changedByRole string) (string, error)
	UpdatePaymentStatus(ctx context.Context, id uuid.UUID, paymentStatus, note string, changedBy *uuid.UUID, changedByRole string) (string, error)
	UpdateCallStatus(ctx context.Context, id uuid.UUID, callStatus, notes string) error
	CreateConsignment(ctx context.Context, c *CourierConsignment) error
	GetConsignments(ctx context.Context, limit, offset int) ([]CourierConsignment, int64, error)
	GetConsignmentByID(ctx context.Context, id uuid.UUID) (*CourierConsignment, error)
	GetConsignmentByExternalRef(ctx context.Context, consignmentID, trackingCode string) (*CourierConsignment, error)
	GetConsignmentsEnriched(ctx context.Context, q ConsignmentListQuery) ([]ConsignmentView, int64, CourierHubSummary, error)
	GetEligibleOrdersForCourier(ctx context.Context, limit int) ([]EligibleCourierOrder, error)
	GetProducts(ctx context.Context, merchantID uuid.UUID) ([]models.Product, error)
	GetProductByID(ctx context.Context, id uuid.UUID) (*models.Product, error)
	CreateProduct(ctx context.Context, item *models.Product) error
	UpdateProduct(ctx context.Context, item *models.Product) error
	DeleteProduct(ctx context.Context, id uuid.UUID) error
	GetCategories(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error)
	GetCategoryByID(ctx context.Context, id uuid.UUID) (*models.ProductCategory, error)
	CreateCategory(ctx context.Context, cat *models.ProductCategory) error
	UpdateCategory(ctx context.Context, cat *models.ProductCategory) error
	ReassignCategoryProductsMerchant(ctx context.Context, categoryID, newMerchantID uuid.UUID) error
	DeleteCategory(ctx context.Context, id uuid.UUID) error
	GetBlockedIPs(ctx context.Context) ([]BlockedIP, error)
	GetBlockedIPList(ctx context.Context) ([]BlockedIPItem, error)
	GetSecurityStats(ctx context.Context, redisActive bool) (*SecurityStatsResponse, error)
	CheckIPStatus(ctx context.Context, ip string, inRedis bool) (*IPCheckResponse, error)
	GetSuspiciousIPCandidates(ctx context.Context, limit int) ([]SuspiciousIPCandidate, error)
	AddBlockedIP(ctx context.Context, ip *BlockedIP) error
	RemoveBlockedIP(ctx context.Context, id uuid.UUID) (string, error)
	RemoveBlockedIPByAddress(ctx context.Context, ip string) error
	GetUserDisplay(ctx context.Context, userID uuid.UUID) (string, string)
	GetSetting(ctx context.Context, key string) (string, error)
	SaveSetting(ctx context.Context, key, val, desc string) error
	GetLiveDrivers(ctx context.Context) ([]models.Driver, error)
	GetStores(ctx context.Context) ([]AdminStoreItem, error)
	GetStoreByID(ctx context.Context, id uuid.UUID) (*AdminStoreItem, error)
	CreateStore(ctx context.Context, ownerID uuid.UUID, req *AdminStoreFormInput) (*AdminStoreItem, error)
	UpdateStore(ctx context.Context, id uuid.UUID, req *AdminStoreFormInput) (*AdminStoreItem, error)
	UpdateStoreStatus(ctx context.Context, id uuid.UUID, status string) (*AdminStoreItem, error)
	DeleteStore(ctx context.Context, id uuid.UUID) error
	GetGlobalCategories(ctx context.Context) ([]GlobalCategoryItem, error)
	GetGlobalCategoryByID(ctx context.Context, id uuid.UUID) (*GlobalCategoryItem, error)
	CreateGlobalCategory(ctx context.Context, req *GlobalCategoryFormInput) (*GlobalCategoryItem, error)
	UpdateGlobalCategory(ctx context.Context, id uuid.UUID, req *GlobalCategoryFormInput) (*GlobalCategoryItem, error)
	ToggleGlobalCategoryStatus(ctx context.Context, id uuid.UUID) (*GlobalCategoryItem, error)
	DeleteGlobalCategory(ctx context.Context, id uuid.UUID) error
	GetCustomers(ctx context.Context) ([]models.User, error)

	GetActivities(ctx context.Context, rangeFilter, scope string, userID uuid.UUID, search string, page, limit int) (*ActivityResponse, error)
	CreateActivity(ctx context.Context, act *ActivityLog) error
	GetVisitorStats(ctx context.Context, rangeFilter string) (*VisitorStatsResponse, error)
	GetVisitorLogs(ctx context.Context, limit int, search, rangeFilter string) ([]VisitorLog, error)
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
	GetCommissionRuleByID(ctx context.Context, id uuid.UUID) (*CommissionRule, error)
	GetCommissionTargets(ctx context.Context) (*CommissionTargetsResponse, error)
	CreateCommissionRule(ctx context.Context, rule *CommissionRule) error
	UpdateCommissionRule(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error
	DeleteCommissionRule(ctx context.Context, id uuid.UUID) error
	ResolveCommission(ctx context.Context, orderAmountPaisa int64, merchantID, zoneID, categoryID *uuid.UUID) (*CommissionResolution, error)
	WriteAuditLog(ctx context.Context, actorID uuid.UUID, action, resourceType string, resourceID *uuid.UUID, oldVal, newVal interface{}, clientIP, userAgent string) error

	GetAdminRoles(ctx context.Context) ([]AdminRole, error)
	GetAdminRoleByID(ctx context.Context, id uuid.UUID) (*AdminRole, error)
	CreateAdminRole(ctx context.Context, role *AdminRole) error
	UpdateAdminRole(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error
	DeleteAdminRole(ctx context.Context, id uuid.UUID) error
	GetUserRoles(ctx context.Context, userID uuid.UUID) ([]AdminUserRole, error)
	GetAllUserRoles(ctx context.Context) ([]AdminUserRole, error)
	AssignRole(ctx context.Context, ur *AdminUserRole) error
	RevokeRole(ctx context.Context, userID, roleID uuid.UUID) error
	ResolveUserIDByIdentifier(ctx context.Context, identifier string) (uuid.UUID, error)

	GetApprovalRequests(ctx context.Context, status string, limit int) ([]ApprovalRequest, error)
	GetApprovalRequestByID(ctx context.Context, id uuid.UUID) (*ApprovalRequest, error)
	CreateApprovalRequest(ctx context.Context, req *ApprovalRequest) error
	CastApprovalVote(ctx context.Context, vote *ApprovalVote) error

	GetSurgeZones(ctx context.Context) ([]SurgeZone, error)
	CreateSurgeZone(ctx context.Context, sz *SurgeZone) error
	UpdateSurgeZone(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error
	DeleteSurgeZone(ctx context.Context, id uuid.UUID) error

	GetPricingConfigs(ctx context.Context) ([]PricingConfig, error)
	CreatePricingConfig(ctx context.Context, cfg *PricingConfig) error
	UpdatePricingConfig(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error
	DeletePricingConfig(ctx context.Context, id uuid.UUID) error

	GetUnifiedRefunds(ctx context.Context, q RefundListQuery) (*RefundListResponse, error)
	GetUnifiedRefundByID(ctx context.Context, id uuid.UUID, sourceHint string) (*UnifiedRefundItem, error)
	ReviewUnifiedRefund(ctx context.Context, id uuid.UUID, req *ReviewRefundRequest, reviewerID uuid.UUID, clientIP, userAgent string) (*ReviewRefundResponse, error)

	GetSupportTickets(ctx context.Context, status string, limit int) ([]SupportTicket, error)
	GetSupportTicketByID(ctx context.Context, id uuid.UUID) (*SupportTicket, error)
	CreateSupportTicket(ctx context.Context, ticket *SupportTicket) error
	UpdateSupportTicket(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error
	AddTicketMessage(ctx context.Context, msg *SupportTicketMessage) error

	GetBanners(ctx context.Context) ([]Banner, error)
	CreateBanner(ctx context.Context, b *Banner) error
	UpdateBanner(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error
	DeleteBanner(ctx context.Context, id uuid.UUID) error

	GetCampaigns(ctx context.Context) ([]Campaign, error)
	CreateCampaign(ctx context.Context, c *Campaign) error
	UpdateCampaign(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error
	DeleteCampaign(ctx context.Context, id uuid.UUID) error

	GetAnomalyAlerts(ctx context.Context, acknowledged *bool, limit int) ([]AnomalyAlert, error)
	AcknowledgeAlert(ctx context.Context, id, userID uuid.UUID) error

	GetProfitabilitySummary(ctx context.Context, days int) (*ProfitabilitySummary, error)
	GetMerchantApplications(ctx context.Context, status, search string, limit int) ([]MerchantApplicationItem, error)
	ReviewMerchantApplication(ctx context.Context, appID, reviewerID uuid.UUID, action, reason string) error
	GenerateTicketNumber(ctx context.Context) string
}

type adminRepo struct {
	db *gorm.DB
}

func NewAdminRepository(db *gorm.DB) AdminRepository {
	return &adminRepo{db: db}
}

func formatPctChange(current, previous float64) (string, bool) {
	if previous <= 0 {
		if current <= 0 {
			return "0%", true
		}
		return "+100%", true
	}
	pct := ((current - previous) / previous) * 100.0
	if pct >= 0 {
		return fmt.Sprintf("+%.1f%%", pct), true
	}
	return fmt.Sprintf("%.1f%%", pct), false
}

func resolveRangeBounds(rangeFilter string) (time.Time, time.Time) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	switch strings.ToLower(strings.TrimSpace(rangeFilter)) {
	case "today":
		return todayStart, now.Add(time.Minute)
	case "yesterday":
		return todayStart.AddDate(0, 0, -1), todayStart
	case "7days", "7d":
		return todayStart.AddDate(0, 0, -6), now.Add(time.Minute)
	case "30days", "30d":
		return todayStart.AddDate(0, 0, -29), now.Add(time.Minute)
	case "this_month", "month":
		return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()), now.Add(time.Minute)
	default:
		return todayStart, now.Add(time.Minute)
	}
}

func (r *adminRepo) GetOverviewData(ctx context.Context) (*AdminOverviewResponse, error) {
	resp := &AdminOverviewResponse{}
	now := time.Now()
	last7Start := now.AddDate(0, 0, -7)
	prev7Start := now.AddDate(0, 0, -14)

	var totalRevPaisa, revLast7, revPrev7 int64
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("status NOT IN ('cancelled', 'refunded')").
		Select("COALESCE(SUM(total_amount), 0)").
		Scan(&totalRevPaisa)
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("status NOT IN ('cancelled', 'refunded') AND created_at >= ?", last7Start).
		Select("COALESCE(SUM(total_amount), 0)").
		Scan(&revLast7)
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("status NOT IN ('cancelled', 'refunded') AND created_at >= ? AND created_at < ?", prev7Start, last7Start).
		Select("COALESCE(SUM(total_amount), 0)").
		Scan(&revPrev7)

	totalRev := FromPaisa(totalRevPaisa)
	revChangeText, revPositive := formatPctChange(float64(revLast7), float64(revPrev7))
	resp.TotalRevenue = MetricStat{
		Value:      fmt.Sprintf("৳%.0f", totalRev),
		Label:      "Total Sales (GMV)",
		ChangeText: revChangeText,
		IsPositive: revPositive,
		RawNumber:  totalRev,
	}

	var commissionPaisa, commLast7, commPrev7 int64
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("status NOT IN ('cancelled', 'refunded')").
		Select("COALESCE(SUM(subtotal * 15 / 100 + service_fee), 0)").
		Scan(&commissionPaisa)
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("status NOT IN ('cancelled', 'refunded') AND created_at >= ?", last7Start).
		Select("COALESCE(SUM(subtotal * 15 / 100 + service_fee), 0)").
		Scan(&commLast7)
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("status NOT IN ('cancelled', 'refunded') AND created_at >= ? AND created_at < ?", prev7Start, last7Start).
		Select("COALESCE(SUM(subtotal * 15 / 100 + service_fee), 0)").
		Scan(&commPrev7)

	commission := FromPaisa(commissionPaisa)
	commChangeText, commPositive := formatPctChange(float64(commLast7), float64(commPrev7))
	resp.PlatformCommission = MetricStat{
		Value:      fmt.Sprintf("৳%.0f", commission),
		Label:      "Platform Commission",
		ChangeText: commChangeText,
		IsPositive: commPositive,
		RawNumber:  commission,
	}

	var storeCount, newStoresLast7 int64
	r.db.WithContext(ctx).Model(&models.Merchant{}).
		Where("status = 'active'").
		Count(&storeCount)
	r.db.WithContext(ctx).Model(&models.Merchant{}).
		Where("status = 'active' AND created_at >= ?", last7Start).
		Count(&newStoresLast7)

	storeChange := fmt.Sprintf("+%d (7d)", newStoresLast7)
	resp.ActiveStores = MetricStat{
		Value:      fmt.Sprintf("%d", storeCount),
		Label:      "Active Merchants",
		ChangeText: storeChange,
		IsPositive: true,
		RawNumber:  float64(storeCount),
	}

	var activeDriverCount, totalVerifiedDrivers int64
	r.db.WithContext(ctx).Model(&models.Driver{}).
		Where("status IN ('online', 'busy')").
		Count(&activeDriverCount)
	r.db.WithContext(ctx).Model(&models.Driver{}).
		Where("is_verified = true").
		Count(&totalVerifiedDrivers)

	resp.OnlineDrivers = MetricStat{
		Value:      fmt.Sprintf("%d", activeDriverCount),
		Label:      "Online Riders",
		ChangeText: fmt.Sprintf("%d/%d", activeDriverCount, totalVerifiedDrivers),
		IsPositive: activeDriverCount > 0,
		RawNumber:  float64(activeDriverCount),
	}
	resp.OnlineRiders = resp.OnlineDrivers

	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	var todayBookings, inTransit, deliveredToday int64
	var netCODPaisa, deliveredChargesPaisa int64

	r.db.WithContext(ctx).Model(&CourierConsignment{}).
		Where("created_at >= ?", todayStart).Count(&todayBookings)
	r.db.WithContext(ctx).Model(&CourierConsignment{}).
		Where("courier_status IN ('in_transit', 'picked_up', 'placed')").Count(&inTransit)
	r.db.WithContext(ctx).Model(&CourierConsignment{}).
		Where("courier_status = 'delivered' AND updated_at >= ?", todayStart).Count(&deliveredToday)
	r.db.WithContext(ctx).Model(&CourierConsignment{}).
		Where("courier_status = 'delivered'").
		Select("COALESCE(SUM(cod_amount), 0), COALESCE(SUM(courier_charge), 0)").
		Row().Scan(&netCODPaisa, &deliveredChargesPaisa)

	availableBalPaisa := netCODPaisa - deliveredChargesPaisa
	if availableBalPaisa < 0 {
		availableBalPaisa = 0
	}

	lastSyncedAt, _ := r.GetSetting(ctx, "courier:last_synced_at")
	if lastSyncedAt == "" {
		var latestConsignment CourierConsignment
		if err := r.db.WithContext(ctx).Order("updated_at DESC").First(&latestConsignment).Error; err == nil {
			lastSyncedAt = latestConsignment.UpdatedAt.Format("03:04 PM, 02 Jan")
		}
	}

	sfKey, _ := r.GetSetting(ctx, "courier:steadfast:api_key")
	sfSecret, _ := r.GetSetting(ctx, "courier:steadfast:secret_key")
	sfLive := isRealCredential(sfKey) && isRealCredential(sfSecret)
	pEnabledRaw, _ := r.GetSetting(ctx, "courier-partners.pathao_enabled")
	pClientRaw, _ := r.GetSetting(ctx, "courier-partners.pathao_client_id")
	pSecretRaw, _ := r.GetSetting(ctx, "courier-partners.pathao_client_secret")
	pLive := parseJSONBoolSetting(pEnabledRaw) && isRealCredential(parseJSONStringSetting(pClientRaw)) && isRealCredential(parseJSONStringSetting(pSecretRaw))
	rEnabledRaw, _ := r.GetSetting(ctx, "courier-partners.redx_enabled")
	rTokenRaw, _ := r.GetSetting(ctx, "courier-partners.redx_api_token")
	rSandboxRaw, _ := r.GetSetting(ctx, "courier-partners.redx_sandbox")
	rLive := parseJSONBoolSetting(rEnabledRaw) && !parseJSONBoolSetting(rSandboxRaw) && isRealCredential(parseJSONStringSetting(rTokenRaw))

	activeProviders := []string{"Steadfast"}
	if parseJSONBoolSetting(pEnabledRaw) {
		activeProviders = append(activeProviders, "Pathao")
	}
	if parseJSONBoolSetting(rEnabledRaw) {
		activeProviders = append(activeProviders, "RedX")
	}
	courierAPIConnected := sfLive || pLive || rLive
	courierMode := "sandbox"
	if courierAPIConnected {
		courierMode = "live"
	} else if strings.TrimSpace(sfKey) == "" && strings.TrimSpace(sfSecret) == "" && !parseJSONBoolSetting(pEnabledRaw) && !parseJSONBoolSetting(rEnabledRaw) {
		courierMode = "not_configured"
	}
	providerTitle := "Steadfast 3PL Logistics"
	if len(activeProviders) > 1 {
		providerTitle = strings.Join(activeProviders, " • ") + " 3PL"
	}

	resp.CourierBanner = CourierBannerData{
		Provider:        providerTitle,
		AvailableBal:    FromPaisa(availableBalPaisa),
		TodayBookings:   todayBookings,
		InTransit:       inTransit,
		DeliveredToday:  deliveredToday,
		NetCODAmount:    FromPaisa(netCODPaisa),
		LastSyncedAt:    lastSyncedAt,
		APIConnected:    courierAPIConnected,
		Mode:            courierMode,
		ActiveProviders: activeProviders,
	}

	var trend []DailySalesPoint
	for i := 6; i >= 0; i-- {
		targetDate := todayStart.AddDate(0, 0, -i)
		start := targetDate
		end := start.AddDate(0, 0, 1)

		var daySalesPaisa int64
		var dayOrders int64
		r.db.WithContext(ctx).Model(&models.Order{}).
			Where("created_at >= ? AND created_at < ? AND status NOT IN ('cancelled', 'refunded')", start, end).
			Select("COALESCE(SUM(total_amount), 0) as day_sales, COUNT(*) as day_orders").
			Row().Scan(&daySalesPaisa, &dayOrders)

		trend = append(trend, DailySalesPoint{
			Date:   targetDate.Format("02 Jan"),
			Day:    targetDate.Format("Mon"),
			Sales:  FromPaisa(daySalesPaisa),
			Orders: dayOrders,
		})
	}
	resp.SalesTrend = trend

	type statusDef struct {
		Status string
		Color  string
		Where  string
	}
	statuses := []statusDef{
		{"pending", "#3B82F6", "status IN ('pending', 'confirmed')"},
		{"preparing", "#8B5CF6", "status = 'preparing'"},
		{"ready", "#F59E0B", "status = 'ready'"},
		{"on_the_way", "#06B6D4", "status IN ('picked_up', 'on_the_way', 'assigned')"},
		{"delivered", "#10B981", "status = 'delivered'"},
		{"cancelled", "#EF4444", "status IN ('cancelled', 'refunded')"},
	}

	for _, s := range statuses {
		var cnt int64
		r.db.WithContext(ctx).Model(&models.Order{}).Where(s.Where).Count(&cnt)
		resp.StatusBreakdown = append(resp.StatusBreakdown, StatusCount{
			Status: s.Status,
			Count:  cnt,
			Color:  s.Color,
		})
	}

	baseTx := r.db.WithContext(ctx).Table("orders").
		Joins("JOIN users ON users.id = orders.user_id").
		Joins("LEFT JOIN merchants ON merchants.id = orders.merchant_id").
		Joins("LEFT JOIN drivers ON drivers.id = orders.driver_id").
		Joins("LEFT JOIN users du ON du.id = drivers.user_id").
		Order("orders.created_at DESC").
		Limit(10)
	orders, err := r.fetchOrderItemsWithDetails(ctx, baseTx)
	if err == nil {
		resp.RecentOrders = orders
	}

	return resp, nil
}

const (
	whereTabPlaced        = "(orders.status = 'pending' OR (orders.status = 'confirmed' AND orders.driver_id IS NULL))"
	whereTabRiderAssigned = "(orders.status = 'confirmed' AND orders.driver_id IS NOT NULL)"
	whereTabPreparing     = "orders.status = 'preparing'"
	whereTabReady         = "orders.status = 'ready'"
	whereTabPickedUp      = "orders.status IN ('picked_up', 'on_the_way')"
	whereTabDelivered     = "orders.status = 'delivered'"
	whereTabCancelled     = "orders.status IN ('cancelled', 'refunded')"
)

func NormalizeOrderStatus(status string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "placed", "pending":
		return "pending", nil
	case "accepted_by_restaurant", "accepted", "confirmed", "rider_assigned", "assigned":
		return "confirmed", nil
	case "preparing":
		return "preparing", nil
	case "ready", "ready_for_pickup":
		return "ready", nil
	case "picked_up":
		return "picked_up", nil
	case "on_the_way":
		return "on_the_way", nil
	case "delivered":
		return "delivered", nil
	case "cancelled", "canceled":
		return "cancelled", nil
	case "refunded":
		return "refunded", nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidOrderStatus, status)
	}
}

func NormalizePaymentStatus(paymentStatus string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(paymentStatus)) {
	case "pending", "paid", "failed", "refunded", "partially_refunded":
		return strings.ToLower(strings.TrimSpace(paymentStatus)), nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidPaymentStatus, paymentStatus)
	}
}

func formatOrderItemAddons(selectedVariants, selectedAddons models.JSON, specialInstructions *string) string {
	var parts []string

	extractLabels := func(raw models.JSON) {
		trimmed := strings.TrimSpace(string(raw))
		if trimmed == "" || trimmed == "null" || trimmed == "[]" || trimmed == "{}" {
			return
		}
		var arr []interface{}
		if err := json.Unmarshal([]byte(trimmed), &arr); err == nil {
			for _, elem := range arr {
				switch v := elem.(type) {
				case string:
					if s := strings.TrimSpace(v); s != "" {
						parts = append(parts, s)
					}
				case map[string]interface{}:
					label := ""
					for _, key := range []string{"name", "title", "label", "option_name", "value"} {
						if s, ok := v[key].(string); ok && strings.TrimSpace(s) != "" {
							label = strings.TrimSpace(s)
							break
						}
					}
					if label != "" {
						parts = append(parts, label)
					}
				}
			}
			return
		}
		var obj map[string]interface{}
		if err := json.Unmarshal([]byte(trimmed), &obj); err == nil {
			for k, val := range obj {
				valStr := strings.TrimSpace(fmt.Sprintf("%v", val))
				if valStr != "" && valStr != "<nil>" {
					parts = append(parts, fmt.Sprintf("%s: %s", k, valStr))
				}
			}
		}
	}

	extractLabels(selectedVariants)
	extractLabels(selectedAddons)

	if specialInstructions != nil {
		if note := strings.TrimSpace(*specialInstructions); note != "" {
			parts = append(parts, "Note: "+note)
		}
	}

	return strings.Join(parts, " • ")
}

func (r *adminRepo) fetchOrderItemsWithDetails(ctx context.Context, tx *gorm.DB) ([]RecentOrderItem, error) {
	type ResultRow struct {
		ID            uuid.UUID
		OrderNumber   string
		CustomerName  string
		CustomerPhone string
		MerchantName  string
		TotalAmount   int64
		PaymentMethod *string
		PaymentStatus string
		Status        string
		OrderType     string
		CallStatus    string
		DriverID      *uuid.UUID
		DriverName    string
		CreatedAt     time.Time
	}

	var rows []ResultRow
	err := tx.
		Select("orders.id, orders.order_number, users.full_name as customer_name, users.phone as customer_phone, COALESCE(merchants.business_name, '') as merchant_name, orders.total_amount, orders.payment_method, orders.payment_status, orders.status, orders.order_type, COALESCE(NULLIF(orders.metadata->>'call_status', ''), 'PENDING') as call_status, orders.driver_id, COALESCE(du.full_name, '') as driver_name, orders.created_at").
		Scan(&rows).Error

	if err != nil {
		return nil, err
	}

	items := make([]RecentOrderItem, len(rows))
	for i, row := range rows {
		merchantName := row.MerchantName
		if merchantName == "" {
			merchantName = "Parcel Delivery"
		}
		pm := ""
		if row.PaymentMethod != nil {
			pm = *row.PaymentMethod
		}
		cs := row.CallStatus
		if cs == "" {
			cs = "PENDING"
		}
		items[i] = RecentOrderItem{
			ID:             row.ID,
			OrderNumber:    row.OrderNumber,
			CustomerName:   row.CustomerName,
			CustomerPhone:  row.CustomerPhone,
			MerchantName:   merchantName,
			RestaurantName: merchantName,
			TotalAmount:    FromPaisa(row.TotalAmount),
			GrandTotal:     FromPaisa(row.TotalAmount),
			PaymentMethod:  pm,
			PaymentStatus:  row.PaymentStatus,
			Status:         row.Status,
			OrderType:      row.OrderType,
			CallStatus:     cs,
			DriverID:       row.DriverID,
			DriverName:     row.DriverName,
			CreatedAt:      row.CreatedAt,
		}
	}
	return items, nil
}

func (r *adminRepo) GetOrders(ctx context.Context, q OrderListQuery) (*OrderListResponse, error) {
	if q.Limit <= 0 {
		q.Limit = 15
	}
	if q.Page <= 0 {
		q.Page = 1
	}

	loc := time.Now().Location()

	newBaseQuery := func(includeDriverJoin bool) *gorm.DB {
		tx := r.db.WithContext(ctx).Table("orders").
			Joins("JOIN users ON users.id = orders.user_id").
			Joins("LEFT JOIN merchants ON merchants.id = orders.merchant_id")

		if includeDriverJoin {
			tx = tx.Joins("LEFT JOIN drivers ON drivers.id = orders.driver_id").
				Joins("LEFT JOIN users du ON du.id = drivers.user_id")
		}

		if search := strings.TrimSpace(q.Search); search != "" {
			searchPattern := "%" + search + "%"
			tx = tx.Where(
				"(orders.order_number ILIKE ? OR users.phone ILIKE ? OR users.full_name ILIKE ? OR COALESCE(merchants.business_name, '') ILIKE ?)",
				searchPattern, searchPattern, searchPattern, searchPattern,
			)
		}

		if pm := strings.ToLower(strings.TrimSpace(q.PaymentMethod)); pm != "" && pm != "all" {
			tx = tx.Where("LOWER(COALESCE(orders.payment_method, '')) = ?", pm)
		}

		if ps := strings.ToLower(strings.TrimSpace(q.PaymentStatus)); ps != "" && ps != "all" {
			tx = tx.Where("LOWER(orders.payment_status) = ?", ps)
		}

		if mid := strings.TrimSpace(q.MerchantID); mid != "" && strings.ToLower(mid) != "all" {
			if parsed, err := uuid.Parse(mid); err == nil {
				tx = tx.Where("orders.merchant_id = ?", parsed)
			}
		}

		if df := strings.TrimSpace(q.DateFrom); df != "" {
			if t, err := time.ParseInLocation("2006-01-02", df, loc); err == nil {
				tx = tx.Where("orders.created_at >= ?", t)
			}
		}

		if dt := strings.TrimSpace(q.DateTo); dt != "" {
			if t, err := time.ParseInLocation("2006-01-02", dt, loc); err == nil {
				tx = tx.Where("orders.created_at < ?", t.AddDate(0, 0, 1))
			}
		}

		return tx
	}

	applyStatusTab := func(tx *gorm.DB, status string) *gorm.DB {
		st := strings.ToLower(strings.TrimSpace(status))
		if st == "" || st == "all" {
			return tx
		}
		switch st {
		case "placed", "new", "pending":
			return tx.Where(whereTabPlaced)
		case "assigned", "rider_assigned":
			return tx.Where(whereTabRiderAssigned)
		case "preparing":
			return tx.Where(whereTabPreparing)
		case "ready", "ready_for_pickup":
			return tx.Where(whereTabReady)
		case "picked_up", "on_the_way":
			return tx.Where(whereTabPickedUp)
		case "delivered":
			return tx.Where(whereTabDelivered)
		case "cancelled", "canceled":
			return tx.Where(whereTabCancelled)
		default:
			return tx.Where("orders.status = ?", st)
		}
	}

	var total int64
	applyStatusTab(newBaseQuery(false), q.Status).Count(&total)

	offset := (q.Page - 1) * q.Limit
	listTx := applyStatusTab(newBaseQuery(true), q.Status).
		Order("orders.created_at DESC").
		Offset(offset).
		Limit(q.Limit)

	items, err := r.fetchOrderItemsWithDetails(ctx, listTx)
	if err != nil {
		return nil, err
	}

	var allCount, placedCount, riderAssignedCount, preparingCount, readyCount, pickedUpCount, deliveredCount, cancelledCount int64
	newBaseQuery(false).Count(&allCount)
	newBaseQuery(false).Where(whereTabPlaced).Count(&placedCount)
	newBaseQuery(false).Where(whereTabRiderAssigned).Count(&riderAssignedCount)
	newBaseQuery(false).Where(whereTabPreparing).Count(&preparingCount)
	newBaseQuery(false).Where(whereTabReady).Count(&readyCount)
	newBaseQuery(false).Where(whereTabPickedUp).Count(&pickedUpCount)
	newBaseQuery(false).Where(whereTabDelivered).Count(&deliveredCount)
	newBaseQuery(false).Where(whereTabCancelled).Count(&cancelledCount)

	tabCounts := map[string]int64{
		"ALL":              allCount,
		"all":              allCount,
		"PLACED":           placedCount,
		"placed":           placedCount,
		"pending":          placedCount,
		"RIDER_ASSIGNED":   riderAssignedCount,
		"rider_assigned":   riderAssignedCount,
		"assigned":         riderAssignedCount,
		"PREPARING":        preparingCount,
		"preparing":        preparingCount,
		"READY_FOR_PICKUP": readyCount,
		"ready_for_pickup": readyCount,
		"ready":            readyCount,
		"PICKED_UP":        pickedUpCount,
		"picked_up":        pickedUpCount,
		"on_the_way":       pickedUpCount,
		"DELIVERED":        deliveredCount,
		"delivered":        deliveredCount,
		"CANCELLED":        cancelledCount,
		"cancelled":        cancelledCount,
	}

	totalPages := int((total + int64(q.Limit) - 1) / int64(q.Limit))

	return &OrderListResponse{
		Orders:      items,
		Total:       total,
		Page:        q.Page,
		Limit:       q.Limit,
		TotalPages:  totalPages,
		CountsByTab: tabCounts,
	}, nil
}

func (r *adminRepo) GetOrderDetail(ctx context.Context, id uuid.UUID) (*AdminOrderDetailResponse, error) {
	var ord models.Order
	if err := r.db.WithContext(ctx).
		Preload("Items").
		First(&ord, "id = ?", id).Error; err != nil {
		return nil, err
	}

	var cust models.User
	_ = r.db.WithContext(ctx).First(&cust, "id = ?", ord.UserID).Error

	var merch models.Merchant
	_ = r.db.WithContext(ctx).First(&merch, "id = ?", ord.MerchantID).Error

	var driverSummary *DriverSummary
	if ord.DriverID != nil {
		var drv models.Driver
		if err := r.db.WithContext(ctx).Preload("User").First(&drv, "id = ?", *ord.DriverID).Error; err == nil {
			vt := ""
			if drv.VehicleType != nil {
				vt = *drv.VehicleType
			}
			vn := ""
			if drv.VehicleNumber != nil {
				vn = *drv.VehicleNumber
			}
			dName := ""
			dPhone := ""
			if drv.User != nil {
				dName = drv.User.FullName
				dPhone = drv.User.Phone
			}
			driverSummary = &DriverSummary{
				ID:            drv.ID,
				FullName:      dName,
				Phone:         dPhone,
				VehicleType:   vt,
				VehicleNumber: vn,
				Status:        drv.Status,
				RatingAvg:     drv.RatingAvg,
			}
		}
	}

	var custOrderCount int64
	r.db.WithContext(ctx).Model(&models.Order{}).Where("user_id = ?", ord.UserID).Count(&custOrderCount)

	var custReturnCount int64
	r.db.WithContext(ctx).Model(&models.Order{}).Where("user_id = ? AND status IN ('cancelled', 'refunded')", ord.UserID).Count(&custReturnCount)

	returnRate := 0.0
	if custOrderCount > 0 {
		returnRate = (float64(custReturnCount) / float64(custOrderCount)) * 100.0
	}

	var activeSubCount int64
	_ = r.db.WithContext(ctx).Model(&models.Subscription{}).
		Where("user_id = ? AND status = 'active'", ord.UserID).
		Count(&activeSubCount).Error
	isVIP := activeSubCount > 0 || (custOrderCount >= 5 && returnRate <= 15.0)

	riskLevel := "LOW"
	riskColor := "#10B981"
	if returnRate > 40.0 {
		riskLevel = "HIGH"
		riskColor = "#EF4444"
	} else if returnRate > 15.0 {
		riskLevel = "MEDIUM"
		riskColor = "#F59E0B"
	}

	customerName := cust.FullName
	if customerName == "" {
		customerName = "Customer #" + ord.UserID.String()[:8]
	}
	customerPhone := cust.Phone
	customerEmail := ""
	if cust.Email != nil {
		customerEmail = *cust.Email
	}

	merchantName := merch.BusinessName
	if merchantName == "" {
		merchantName = "Parcel Delivery"
	}
	merchantPhone := ""
	if merch.Phone != nil {
		merchantPhone = *merch.Phone
	}
	merchantAddress := ""
	if merch.FullAddress != nil {
		merchantAddress = *merch.FullAddress
	}

	items := make([]OrderItemDetail, len(ord.Items))
	for i, item := range ord.Items {
		items[i] = OrderItemDetail{
			ID:         item.ID,
			ItemName:   item.ProductName,
			Quantity:   item.Quantity,
			UnitPrice:  FromPaisa(item.UnitPrice),
			Subtotal:   FromPaisa(item.TotalPrice),
			AddonsText: formatOrderItemAddons(item.SelectedVariants, item.SelectedAddons, item.SpecialInstructions),
		}
	}

	var histModels []models.OrderStatusHistory
	_ = r.db.WithContext(ctx).
		Where("order_id = ?", ord.ID).
		Order("created_at ASC").
		Find(&histModels).Error

	statusHistory := make([]OrderStatusHistoryItem, len(histModels))
	for i, h := range histModels {
		role := ""
		if h.ChangedByRole != nil {
			role = *h.ChangedByRole
		}
		note := ""
		if h.Note != nil {
			note = *h.Note
		}
		statusHistory[i] = OrderStatusHistoryItem{
			ID:            h.ID,
			Status:        h.Status,
			ChangedByRole: role,
			Note:          note,
			CreatedAt:     h.CreatedAt,
		}
	}

	var consignment CourierConsignment
	var consignmentPtr *CourierConsignment
	if err := r.db.WithContext(ctx).Where("order_id = ?", ord.ID).First(&consignment).Error; err == nil {
		consignmentPtr = &consignment
	}

	var metadata map[string]interface{}
	if len(ord.Metadata) > 0 {
		_ = json.Unmarshal([]byte(ord.Metadata), &metadata)
	}

	pm := ""
	if ord.PaymentMethod != nil {
		pm = *ord.PaymentMethod
	}
	deliveryAddr := ""
	if ord.DeliveryAddress != nil {
		deliveryAddr = *ord.DeliveryAddress
	}
	deliveryNotes := ""
	if ord.DeliveryNote != nil {
		deliveryNotes = *ord.DeliveryNote
	}
	promoCode := ""
	if ord.PromoCode != nil {
		promoCode = *ord.PromoCode
	}
	cancelReason := ""
	if ord.CancelReason != nil {
		cancelReason = *ord.CancelReason
	}
	cancelledBy := ""
	if ord.CancelledBy != nil {
		cancelledBy = *ord.CancelledBy
	}

	callStatus := "PENDING"
	staffNotes := ""
	handoverPIN := ""
	deliveryOTP := ""
	visitorIP := ""
	userAgent := ""

	if metadata != nil {
		if cs, ok := metadata["call_status"].(string); ok && cs != "" {
			callStatus = cs
		}
		if sn, ok := metadata["staff_notes"].(string); ok {
			staffNotes = sn
		}
		if hp, ok := metadata["handover_pin"].(string); ok {
			handoverPIN = hp
		}
		if dotp, ok := metadata["delivery_otp"].(string); ok {
			deliveryOTP = dotp
		}
		if ip, ok := metadata["visitor_ip"].(string); ok && ip != "" {
			visitorIP = ip
		} else if ip, ok := metadata["ip_address"].(string); ok && ip != "" {
			visitorIP = ip
		}
		if ua, ok := metadata["user_agent"].(string); ok && ua != "" {
			userAgent = ua
		}
	}
	if handoverPIN == "" {
		cleanNum := strings.ReplaceAll(ord.OrderNumber, "-", "")
		if len(cleanNum) >= 4 {
			handoverPIN = cleanNum[len(cleanNum)-4:]
		} else {
			handoverPIN = "4829"
		}
	}
	if deliveryOTP == "" {
		otpVal := (int(ord.ID[0])<<8|int(ord.ID[1]))%9000 + 1000
		deliveryOTP = fmt.Sprintf("%04d", otpVal)
	}

	resp := &AdminOrderDetailResponse{
		ID:              ord.ID,
		OrderNumber:     ord.OrderNumber,
		Status:          ord.Status,
		OrderType:       ord.OrderType,
		Subtotal:        FromPaisa(ord.Subtotal),
		ItemsTotal:      FromPaisa(ord.Subtotal),
		DeliveryFee:     FromPaisa(ord.DeliveryFee),
		ServiceFee:      FromPaisa(ord.ServiceFee),
		PlatformFee:     FromPaisa(ord.ServiceFee),
		TaxAmount:       FromPaisa(ord.TaxAmount),
		Discount:        FromPaisa(ord.DiscountAmount),
		DiscountAmount:  FromPaisa(ord.DiscountAmount),
		PromoCode:       promoCode,
		Tip:             FromPaisa(ord.TipAmount),
		RiderTip:        FromPaisa(ord.TipAmount),
		TotalAmount:     FromPaisa(ord.TotalAmount),
		GrandTotal:      FromPaisa(ord.TotalAmount),
		PaymentMethod:   pm,
		PaymentStatus:   ord.PaymentStatus,
		DeliveryAddress: deliveryAddr,
		DeliveryNotes:   deliveryNotes,
		CancelReason:    cancelReason,
		CancelledBy:     cancelledBy,
		DriverID:        ord.DriverID,
		Driver:          driverSummary,
		CallStatus:      callStatus,
		StaffNotes:      staffNotes,
		HandoverPIN:     handoverPIN,
		DeliveryOTP:     deliveryOTP,
		ScheduledAt:     ord.ScheduledAt,
		CreatedAt:       ord.CreatedAt,
		Customer: CustomerFraudProfile{
			TotalOrders: custOrderCount,
			ReturnCount: custReturnCount,
			ReturnRate:  returnRate,
			RiskLevel:   riskLevel,
			RiskColor:   riskColor,
			IsVIP:       isVIP,
			VisitorIP:   visitorIP,
			UserAgent:   userAgent,
		},
		CustomerName:      customerName,
		CustomerPhone:     customerPhone,
		CustomerEmail:     customerEmail,
		MerchantName:      merchantName,
		RestaurantName:    merchantName,
		MerchantPhone:     merchantPhone,
		RestaurantPhone:   merchantPhone,
		MerchantAddress:   merchantAddress,
		RestaurantAddress: merchantAddress,
		Items:             items,
		StatusHistory:     statusHistory,
		Metadata:          metadata,
		Consignment:       consignmentPtr,
	}

	return resp, nil
}

func (r *adminRepo) UpdateOrderStatus(ctx context.Context, id uuid.UUID, status, cancelReason, note string, changedBy *uuid.UUID, changedByRole string) (string, error) {
	normalized, err := NormalizeOrderStatus(status)
	if err != nil {
		return "", err
	}

	now := time.Now()
	updates := map[string]interface{}{
		"status":     normalized,
		"updated_at": now,
	}

	cleanReason := strings.TrimSpace(cancelReason)
	cleanNote := strings.TrimSpace(note)

	switch normalized {
	case "confirmed":
		updates["confirmed_at"] = now
	case "preparing":
		updates["preparing_at"] = now
	case "ready":
		updates["ready_at"] = now
	case "picked_up":
		updates["picked_up_at"] = now
	case "delivered":
		updates["delivered_at"] = now
	case "cancelled":
		updates["cancelled_at"] = now
		updates["cancelled_by"] = "admin"
		reason := cleanReason
		if reason == "" {
			reason = cleanNote
		}
		if reason != "" {
			updates["cancel_reason"] = reason
		}
	}

	role := strings.ToLower(strings.TrimSpace(changedByRole))
	if role == "" {
		role = "admin"
	}
	if len(role) > 20 {
		role = role[:20]
	}

	historyNote := cleanNote
	if historyNote == "" && cleanReason != "" {
		historyNote = cleanReason
	}
	if historyNote == "" {
		historyNote = fmt.Sprintf("Status updated to %s by admin", normalized)
	}

	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.Order{}).
			Where("id = ?", id).
			Updates(updates)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		hist := models.OrderStatusHistory{
			ID:            uuid.New(),
			OrderID:       id,
			Status:        normalized,
			ChangedBy:     changedBy,
			ChangedByRole: &role,
			Note:          &historyNote,
			CreatedAt:     now,
		}
		return tx.Create(&hist).Error
	})
	if err != nil {
		return "", err
	}
	if normalized == "delivered" {
		r.recordOrderCommissionLedger(ctx, id)
	}
	return normalized, nil
}

func (r *adminRepo) UpdatePaymentStatus(ctx context.Context, id uuid.UUID, paymentStatus, note string, changedBy *uuid.UUID, changedByRole string) (string, error) {
	normalized, err := NormalizePaymentStatus(paymentStatus)
	if err != nil {
		return "", err
	}

	now := time.Now()
	role := strings.ToLower(strings.TrimSpace(changedByRole))
	if role == "" {
		role = "admin"
	}
	if len(role) > 20 {
		role = role[:20]
	}

	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var ord models.Order
		if err := tx.Select("id, status, payment_status").First(&ord, "id = ?", id).Error; err != nil {
			return err
		}

		if err := tx.Model(&models.Order{}).
			Where("id = ?", id).
			Updates(map[string]interface{}{
				"payment_status": normalized,
				"updated_at":     now,
			}).Error; err != nil {
			return err
		}

		historyNote := fmt.Sprintf("Payment status changed from '%s' to '%s'", ord.PaymentStatus, normalized)
		if cleanNote := strings.TrimSpace(note); cleanNote != "" {
			historyNote = historyNote + " — " + cleanNote
		}

		hist := models.OrderStatusHistory{
			ID:            uuid.New(),
			OrderID:       id,
			Status:        ord.Status,
			ChangedBy:     changedBy,
			ChangedByRole: &role,
			Note:          &historyNote,
			CreatedAt:     now,
		}
		return tx.Create(&hist).Error
	})
	if err != nil {
		return "", err
	}
	return normalized, nil
}

func (r *adminRepo) UpdateCallStatus(ctx context.Context, id uuid.UUID, callStatus, notes string) error {
	metadata := map[string]interface{}{
		"call_status": callStatus,
		"staff_notes": notes,
	}
	metaJSON, _ := json.Marshal(metadata)
	return r.db.WithContext(ctx).Model(&models.Order{}).Where("id = ?", id).
		Update("metadata", gorm.Expr("COALESCE(metadata, '{}'::jsonb) || ?::jsonb", string(metaJSON))).Error
}

func (r *adminRepo) CreateConsignment(ctx context.Context, c *CourierConsignment) error {
	return r.db.WithContext(ctx).Save(c).Error
}

func (r *adminRepo) GetConsignments(ctx context.Context, limit, offset int) ([]CourierConsignment, int64, error) {
	var list []CourierConsignment
	var total int64
	r.db.WithContext(ctx).Model(&CourierConsignment{}).Count(&total)
	err := r.db.WithContext(ctx).Order("created_at DESC").Limit(limit).Offset(offset).Find(&list).Error
	return list, total, err
}

func (r *adminRepo) GetConsignmentByID(ctx context.Context, id uuid.UUID) (*CourierConsignment, error) {
	var c CourierConsignment
	if err := r.db.WithContext(ctx).First(&c, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *adminRepo) GetConsignmentByExternalRef(ctx context.Context, consignmentID, trackingCode string) (*CourierConsignment, error) {
	var c CourierConsignment
	tx := r.db.WithContext(ctx).Model(&CourierConsignment{})
	if consignmentID != "" && trackingCode != "" {
		tx = tx.Where("consignment_id = ? OR tracking_code = ?", consignmentID, trackingCode)
	} else if consignmentID != "" {
		tx = tx.Where("consignment_id = ?", consignmentID)
	} else {
		tx = tx.Where("tracking_code = ?", trackingCode)
	}
	if err := tx.First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *adminRepo) GetConsignmentsEnriched(ctx context.Context, q ConsignmentListQuery) ([]ConsignmentView, int64, CourierHubSummary, error) {
	var summary CourierHubSummary

	// 1. Server-side summary across ALL consignments (consistent with Dashboard Overview Banner)
	var statusRows []struct {
		Status    string
		Cnt       int64
		CODSum    int64
		ChargeSum int64
	}
	_ = r.db.WithContext(ctx).Raw(`
		SELECT LOWER(COALESCE(courier_status, 'placed')) AS status,
		       COUNT(*) AS cnt,
		       COALESCE(SUM(cod_amount), 0) AS cod_sum,
		       COALESCE(SUM(courier_charge), 0) AS charge_sum
		FROM courier_consignments
		GROUP BY LOWER(COALESCE(courier_status, 'placed'))
	`).Scan(&statusRows).Error

	var deliveredCODPaisa, deliveredChargesPaisa, pendingCODPaisa, totalChargesPaisa int64
	for _, row := range statusRows {
		summary.TotalCount += row.Cnt
		switch row.Status {
		case "placed":
			summary.PlacedCount += row.Cnt
			pendingCODPaisa += row.CODSum
			totalChargesPaisa += row.ChargeSum
		case "in_transit", "picked_up":
			summary.InTransitCount += row.Cnt
			pendingCODPaisa += row.CODSum
			totalChargesPaisa += row.ChargeSum
		case "delivered":
			summary.DeliveredCount += row.Cnt
			deliveredCODPaisa += row.CODSum
			deliveredChargesPaisa += row.ChargeSum
			totalChargesPaisa += row.ChargeSum
		case "cancelled":
			summary.CancelledCount += row.Cnt
		}
	}
	netSettlementPaisa := deliveredCODPaisa - deliveredChargesPaisa
	if netSettlementPaisa < 0 {
		netSettlementPaisa = 0
	}
	summary.DeliveredCODTaka = FromPaisa(deliveredCODPaisa)
	summary.PendingCODTaka = FromPaisa(pendingCODPaisa)
	summary.TotalChargesTaka = FromPaisa(totalChargesPaisa)
	summary.NetSettlementTaka = FromPaisa(netSettlementPaisa)
	summary.LastSyncedAt, _ = r.GetSetting(ctx, "courier:last_synced_at")

	// 2. Filtered & paginated list joined with orders, users, merchants
	whereClauses := []string{"1=1"}
	args := []interface{}{}

	if st := strings.ToLower(strings.TrimSpace(q.Status)); st != "" && st != "all" {
		if st == "in_transit" {
			whereClauses = append(whereClauses, "LOWER(c.courier_status) IN ('in_transit', 'picked_up')")
		} else {
			whereClauses = append(whereClauses, "LOWER(c.courier_status) = ?")
			args = append(args, st)
		}
	}
	if prov := strings.ToLower(strings.TrimSpace(q.Provider)); prov != "" && prov != "all" {
		whereClauses = append(whereClauses, "LOWER(c.courier_name) = ?")
		args = append(args, prov)
	}
	if srch := strings.TrimSpace(q.Search); srch != "" {
		like := "%" + strings.ToLower(srch) + "%"
		whereClauses = append(whereClauses, `(
			LOWER(COALESCE(c.tracking_code, '')) LIKE ? OR
			LOWER(COALESCE(c.consignment_id, '')) LIKE ? OR
			LOWER(CAST(c.order_id AS TEXT)) LIKE ? OR
			LOWER(COALESCE(o.order_number, '')) LIKE ? OR
			LOWER(COALESCE(u.full_name, '')) LIKE ? OR
			LOWER(COALESCE(u.phone, '')) LIKE ?
		)`)
		args = append(args, like, like, like, like, like, like)
	}

	whereSQL := strings.Join(whereClauses, " AND ")
	baseFrom := `
		FROM courier_consignments c
		LEFT JOIN orders o ON o.id = c.order_id
		LEFT JOIN users u ON u.id = o.user_id
		LEFT JOIN merchants m ON m.id = o.merchant_id
		WHERE ` + whereSQL

	var total int64
	if err := r.db.WithContext(ctx).Raw("SELECT COUNT(*) "+baseFrom, args...).Scan(&total).Error; err != nil {
		return nil, 0, summary, err
	}

	offset := (q.Page - 1) * q.Limit
	type rawRow struct {
		ID              uuid.UUID
		OrderID         uuid.UUID
		OrderNumber     string
		OrderStatus     string
		PaymentMethod   string
		PaymentStatus   string
		OrderTotalPaisa int64
		CustomerName    string
		CustomerPhone   string
		DeliveryAddress string
		DeliveryNotes   string
		MerchantName    string
		CourierName     string
		ConsignmentID   string
		TrackingCode    string
		CourierStatus   string
		CODAmount       int64
		CourierCharge   int64
		RawResponse     string
		CreatedAt       time.Time
		UpdatedAt       time.Time
	}

	var rows []rawRow
	selectSQL := `
		SELECT c.id, c.order_id,
		       COALESCE(o.order_number, '') AS order_number,
		       COALESCE(o.status, '') AS order_status,
		       COALESCE(o.payment_method, '') AS payment_method,
		       COALESCE(o.payment_status, '') AS payment_status,
		       COALESCE(o.total_amount, 0) AS order_total_paisa,
		       COALESCE(u.full_name, '') AS customer_name,
		       COALESCE(u.phone, '') AS customer_phone,
		       COALESCE(o.delivery_address, '') AS delivery_address,
		       COALESCE(o.delivery_note, '') AS delivery_notes,
		       COALESCE(m.business_name, '') AS merchant_name,
		       c.courier_name, c.consignment_id, c.tracking_code, c.courier_status,
		       c.cod_amount, c.courier_charge, COALESCE(c.raw_response, '') AS raw_response,
		       c.created_at, c.updated_at
	` + baseFrom + ` ORDER BY c.created_at DESC LIMIT ? OFFSET ?`

	queryArgs := append(append([]interface{}{}, args...), q.Limit, offset)
	if err := r.db.WithContext(ctx).Raw(selectSQL, queryArgs...).Scan(&rows).Error; err != nil {
		return nil, 0, summary, err
	}

	views := make([]ConsignmentView, len(rows))
	for i, row := range rows {
		views[i] = ConsignmentView{
			ID:              row.ID,
			OrderID:         row.OrderID,
			OrderNumber:     row.OrderNumber,
			OrderStatus:     row.OrderStatus,
			PaymentMethod:   row.PaymentMethod,
			PaymentStatus:   row.PaymentStatus,
			OrderTotal:      FromPaisa(row.OrderTotalPaisa),
			CustomerName:    row.CustomerName,
			CustomerPhone:   row.CustomerPhone,
			DeliveryAddress: row.DeliveryAddress,
			DeliveryNotes:   row.DeliveryNotes,
			MerchantName:    row.MerchantName,
			CourierName:     row.CourierName,
			ConsignmentID:   row.ConsignmentID,
			TrackingCode:    row.TrackingCode,
			CourierStatus:   row.CourierStatus,
			CODAmount:       row.CODAmount,
			CourierCharge:   row.CourierCharge,
			Mode:            detectConsignmentMode(row.RawResponse),
			RawResponse:     row.RawResponse,
			CreatedAt:       row.CreatedAt,
			UpdatedAt:       row.UpdatedAt,
		}
	}

	return views, total, summary, nil
}

func (r *adminRepo) GetEligibleOrdersForCourier(ctx context.Context, limit int) ([]EligibleCourierOrder, error) {
	type rawEligible struct {
		ID              uuid.UUID
		OrderNumber     string
		Status          string
		CustomerName    string
		CustomerPhone   string
		DeliveryAddress string
		MerchantName    string
		TotalPaisa      int64
		PaymentMethod   string
		CreatedAt       time.Time
	}
	var rows []rawEligible
	err := r.db.WithContext(ctx).Raw(`
		SELECT o.id,
		       COALESCE(o.order_number, '') AS order_number,
		       COALESCE(o.status, '') AS status,
		       COALESCE(u.full_name, 'Guest Customer') AS customer_name,
		       COALESCE(u.phone, '') AS customer_phone,
		       COALESCE(o.delivery_address, '') AS delivery_address,
		       COALESCE(m.business_name, '') AS merchant_name,
		       COALESCE(o.total_amount, 0) AS total_paisa,
		       COALESCE(o.payment_method, 'cod') AS payment_method,
		       o.created_at
		FROM orders o
		LEFT JOIN users u ON u.id = o.user_id
		LEFT JOIN merchants m ON m.id = o.merchant_id
		LEFT JOIN courier_consignments c ON c.order_id = o.id
		WHERE c.id IS NULL
		  AND o.status NOT IN ('delivered', 'cancelled', 'refunded')
		ORDER BY o.created_at DESC
		LIMIT ?
	`, limit).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	out := make([]EligibleCourierOrder, len(rows))
	for i, row := range rows {
		out[i] = EligibleCourierOrder{
			ID:              row.ID,
			OrderNumber:     row.OrderNumber,
			Status:          row.Status,
			CustomerName:    row.CustomerName,
			CustomerPhone:   row.CustomerPhone,
			DeliveryAddress: row.DeliveryAddress,
			MerchantName:    row.MerchantName,
			TotalAmount:     FromPaisa(row.TotalPaisa),
			PaymentMethod:   row.PaymentMethod,
			CreatedAt:       row.CreatedAt,
		}
	}
	return out, nil
}

func (r *adminRepo) GetProducts(ctx context.Context, merchantID uuid.UUID) ([]models.Product, error) {
	var items []models.Product
	tx := r.db.WithContext(ctx).Preload("Merchant").Preload("Category").Preload("Addons")
	if merchantID != uuid.Nil {
		tx = tx.Where("merchant_id = ?", merchantID)
	}
	err := tx.Order("sort_order DESC, created_at DESC").Find(&items).Error
	return items, err
}

func (r *adminRepo) GetProductByID(ctx context.Context, id uuid.UUID) (*models.Product, error) {
	var item models.Product
	err := r.db.WithContext(ctx).Preload("Merchant").Preload("Category").Preload("Addons").Preload("Variants.Options").First(&item, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *adminRepo) CreateProduct(ctx context.Context, item *models.Product) error {
	return r.db.WithContext(ctx).Create(item).Error
}

func (r *adminRepo) UpdateProduct(ctx context.Context, item *models.Product) error {
	return r.db.WithContext(ctx).Save(item).Error
}

func (r *adminRepo) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Product{}, "id = ?", id).Error
}

func (r *adminRepo) GetCategories(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error) {
	var cats []models.ProductCategory
	tx := r.db.WithContext(ctx).
		Preload("Products", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "merchant_id", "category_id", "name").Where("deleted_at IS NULL")
		}).
		Preload("Merchant")
	if merchantID != uuid.Nil {
		tx = tx.Where("merchant_id = ?", merchantID)
	}
	err := tx.Order("sort_order ASC, name ASC").Find(&cats).Error
	return cats, err
}

func (r *adminRepo) GetCategoryByID(ctx context.Context, id uuid.UUID) (*models.ProductCategory, error) {
	var cat models.ProductCategory
	err := r.db.WithContext(ctx).
		Preload("Products", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "merchant_id", "category_id", "name").Where("deleted_at IS NULL")
		}).
		Preload("Merchant").
		Where("id = ?", id).
		First(&cat).Error
	if err != nil {
		return nil, err
	}
	return &cat, nil
}

func (r *adminRepo) CreateCategory(ctx context.Context, cat *models.ProductCategory) error {
	return r.db.WithContext(ctx).Create(cat).Error
}

func (r *adminRepo) UpdateCategory(ctx context.Context, cat *models.ProductCategory) error {
	return r.db.WithContext(ctx).Save(cat).Error
}

func (r *adminRepo) ReassignCategoryProductsMerchant(ctx context.Context, categoryID, newMerchantID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Exec("UPDATE products SET merchant_id = ?, updated_at = now() WHERE category_id = ?", newMerchantID, categoryID).Error
}

func (r *adminRepo) DeleteCategory(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("UPDATE products SET category_id = NULL, updated_at = now() WHERE category_id = ?", id).Error; err != nil {
			return err
		}
		res := tx.Where("id = ?", id).Delete(&models.ProductCategory{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}

func (r *adminRepo) GetBlockedIPs(ctx context.Context) ([]BlockedIP, error) {
	var list []BlockedIP
	err := r.db.WithContext(ctx).Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *adminRepo) GetBlockedIPList(ctx context.Context) ([]BlockedIPItem, error) {
	type Result struct {
		ID            uuid.UUID
		IPAddress     string
		PhoneNumber   string
		BlockType     string
		Reason        string
		BlockedByID   *uuid.UUID
		BlockedByName *string
		CreatedAt     time.Time
		UpdatedAt     time.Time
	}
	var rows []Result
	err := r.db.WithContext(ctx).Table("blocked_ips").
		Select("blocked_ips.id, blocked_ips.ip_address, COALESCE(blocked_ips.phone_number, '') as phone_number, COALESCE(blocked_ips.block_type, 'Permanent') as block_type, blocked_ips.reason, blocked_ips.blocked_by_id, users.full_name as blocked_by_name, blocked_ips.created_at, blocked_ips.updated_at").
		Joins("LEFT JOIN users ON users.id = blocked_ips.blocked_by_id").
		Order("blocked_ips.created_at DESC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	items := make([]BlockedIPItem, len(rows))
	for i, row := range rows {
		name := "Automated WAF"
		if row.BlockedByName != nil && *row.BlockedByName != "" {
			name = *row.BlockedByName
		} else if row.BlockedByID != nil {
			name = "Admin Staff"
		}
		items[i] = BlockedIPItem{
			ID:            row.ID,
			IPAddress:     row.IPAddress,
			PhoneNumber:   row.PhoneNumber,
			BlockType:     row.BlockType,
			Reason:        row.Reason,
			BlockedByID:   row.BlockedByID,
			BlockedByName: name,
			CreatedAt:     row.CreatedAt,
			UpdatedAt:     row.UpdatedAt,
		}
	}
	return items, nil
}

func (r *adminRepo) GetSecurityStats(ctx context.Context, redisActive bool) (*SecurityStatsResponse, error) {
	var totalBlocked int64
	_ = r.db.WithContext(ctx).Table("blocked_ips").Count(&totalBlocked).Error

	var permanentBlocks int64
	_ = r.db.WithContext(ctx).Table("blocked_ips").Where("block_type = ? OR block_type IS NULL OR block_type = ''", "Permanent").Count(&permanentBlocks).Error

	var autoFraudBlocks int64
	_ = r.db.WithContext(ctx).Table("blocked_ips").Where("block_type ILIKE ?", "%Auto%").Count(&autoFraudBlocks).Error

	var manualAdminBlocks int64
	_ = r.db.WithContext(ctx).Table("blocked_ips").Where("block_type ILIKE ?", "%Manual%").Count(&manualAdminBlocks).Error

	startOfDay := time.Now().Truncate(24 * time.Hour)
	var botBlocked int64
	_ = r.db.WithContext(ctx).Table("bot_activity_logs").Where("action_taken = ? AND created_at >= ?", "BLOCKED", startOfDay).Count(&botBlocked).Error
	var visitorBlocked int64
	_ = r.db.WithContext(ctx).Table("visitor_logs").Where("is_blocked = ? AND created_at >= ?", true, startOfDay).Count(&visitorBlocked).Error
	threatsToday := botBlocked + visitorBlocked

	var vHits, bHits int64
	_ = r.db.WithContext(ctx).Table("visitor_logs").Count(&vHits).Error
	_ = r.db.WithContext(ctx).Table("bot_activity_logs").Count(&bHits).Error
	totalHits := vHits + bHits

	var latest BlockedIP
	var latestIP string
	var latestAt *time.Time
	if err := r.db.WithContext(ctx).Order("created_at DESC").First(&latest).Error; err == nil {
		latestIP = latest.IPAddress
		latestAt = &latest.CreatedAt
	}

	redisStatus := "CONNECTED"
	if !redisActive {
		redisStatus = "OFFLINE"
	}

	return &SecurityStatsResponse{
		TotalBlockedIPs:     totalBlocked,
		PermanentBlocks:     permanentBlocks,
		AutoFraudBlocks:     autoFraudBlocks,
		ManualAdminBlocks:   manualAdminBlocks,
		ThreatsBlockedToday: threatsToday,
		RedisWAFStatus:      redisStatus,
		LatestBlockedIP:     latestIP,
		LatestBlockedAt:     latestAt,
		TotalInspectedHits:  totalHits,
	}, nil
}

func (r *adminRepo) CheckIPStatus(ctx context.Context, ip string, inRedis bool) (*IPCheckResponse, error) {
	var item BlockedIP
	isBlocked := false
	var blockedItem *BlockedIPItem

	if err := r.db.WithContext(ctx).Where("ip_address = ?", ip).First(&item).Error; err == nil {
		isBlocked = true
		blockedItem = &BlockedIPItem{
			ID:          item.ID,
			IPAddress:   item.IPAddress,
			Reason:      item.Reason,
			BlockedByID: item.BlockedByID,
			CreatedAt:   item.CreatedAt,
			UpdatedAt:   item.UpdatedAt,
		}
	} else if inRedis {
		isBlocked = true
	}

	var visitorCount int64
	var loc string
	var v VisitorLog
	if err := r.db.WithContext(ctx).Where("ip_address = ?", ip).Order("created_at DESC").First(&v).Error; err == nil {
		loc = v.Location
		if v.Country != "" && v.Country != "Bangladesh" {
			loc = loc + ", " + v.Country
		}
	}
	_ = r.db.WithContext(ctx).Table("visitor_logs").Where("ip_address = ?", ip).Count(&visitorCount).Error

	var botCount int64
	_ = r.db.WithContext(ctx).Table("bot_activity_logs").Where("ip_address = ?", ip).Count(&botCount).Error

	riskScore := 5
	if isBlocked {
		riskScore = 95
	} else if botCount > 0 {
		riskScore = 70
	} else if visitorCount > 5 {
		riskScore = 40
	}

	riskLevel := "LOW"
	if riskScore >= 80 {
		riskLevel = "CRITICAL"
	} else if riskScore >= 60 {
		riskLevel = "HIGH"
	} else if riskScore >= 30 {
		riskLevel = "MEDIUM"
	}

	if loc == "" {
		loc = "অজানা লোকেশন"
	}

	return &IPCheckResponse{
		IPAddress:        ip,
		IsBlocked:        isBlocked,
		InRedisCache:     inRedis,
		BlockedRecord:    blockedItem,
		VisitorHitsCount: visitorCount,
		BotHitsCount:     botCount,
		Location:         loc,
		RiskScore:        riskScore,
		RiskLevel:        riskLevel,
	}, nil
}

func (r *adminRepo) GetSuspiciousIPCandidates(ctx context.Context, limit int) ([]SuspiciousIPCandidate, error) {
	if limit <= 0 {
		limit = 6
	}

	type RawCandidate struct {
		IPAddress  string
		Location   string
		UserAgent  string
		HitsCount  int64
		LastSeenAt time.Time
		IsBot      bool
	}
	var raw []RawCandidate

	_ = r.db.WithContext(ctx).Raw(`
		SELECT
			ip_address,
			location,
			browser as user_agent,
			COUNT(*) as hits_count,
			MAX(created_at) as last_seen_at,
			bool_or(is_bot) as is_bot
		FROM visitor_logs
		WHERE ip_address IS NOT NULL AND ip_address != '' AND ip_address NOT IN ('127.0.0.1', '::1', 'localhost')
		GROUP BY ip_address, location, browser
		ORDER BY last_seen_at DESC
		LIMIT ?
	`, limit*2).Scan(&raw).Error

	var blockedIPs []string
	_ = r.db.WithContext(ctx).Table("blocked_ips").Pluck("ip_address", &blockedIPs).Error
	blockedMap := make(map[string]bool)
	for _, bip := range blockedIPs {
		blockedMap[bip] = true
	}

	var results []SuspiciousIPCandidate
	seen := make(map[string]bool)

	for _, item := range raw {
		if seen[item.IPAddress] {
			continue
		}
		seen[item.IPAddress] = true

		hint := "স্বাভাবিক ট্রাফিক"
		if item.IsBot {
			hint = "স্বয়ংক্রিয় বট স্ক্র্যাপার"
		} else if item.HitsCount > 3 {
			hint = "ঘন ঘন রিকোয়েস্ট প্যাটার্ন"
		}

		results = append(results, SuspiciousIPCandidate{
			IPAddress:  item.IPAddress,
			Location:   item.Location,
			UserAgent:  item.UserAgent,
			HitsCount:  item.HitsCount,
			IsBlocked:  blockedMap[item.IPAddress],
			ReasonHint: hint,
			LastSeenAt: item.LastSeenAt,
		})
		if len(results) >= limit {
			break
		}
	}
	return results, nil
}

func (r *adminRepo) AddBlockedIP(ctx context.Context, ip *BlockedIP) error {
	var existing BlockedIP
	if err := r.db.WithContext(ctx).Where("ip_address = ?", ip.IPAddress).First(&existing).Error; err == nil {
		existing.Reason = ip.Reason
		if ip.PhoneNumber != "" {
			existing.PhoneNumber = ip.PhoneNumber
		}
		if ip.BlockType != "" {
			existing.BlockType = ip.BlockType
		}
		_ = r.db.WithContext(ctx).Model(&VisitorLog{}).Where("ip_address = ?", ip.IPAddress).Update("is_blocked", true).Error
		_ = r.db.WithContext(ctx).Model(&BotActivityLog{}).Where("ip_address = ?", ip.IPAddress).Update("action_taken", "BLOCKED").Error
		return r.db.WithContext(ctx).Save(&existing).Error
	}
	if ip.BlockType == "" {
		ip.BlockType = "Permanent"
	}
	_ = r.db.WithContext(ctx).Model(&VisitorLog{}).Where("ip_address = ?", ip.IPAddress).Update("is_blocked", true).Error
	_ = r.db.WithContext(ctx).Model(&BotActivityLog{}).Where("ip_address = ?", ip.IPAddress).Update("action_taken", "BLOCKED").Error
	return r.db.WithContext(ctx).Create(ip).Error
}

func (r *adminRepo) RemoveBlockedIP(ctx context.Context, id uuid.UUID) (string, error) {
	var item BlockedIP
	if err := r.db.WithContext(ctx).First(&item, "id = ?", id).Error; err != nil {
		return "", err
	}
	ipStr := item.IPAddress
	_ = r.db.WithContext(ctx).Model(&VisitorLog{}).Where("ip_address = ?", ipStr).Update("is_blocked", false).Error
	_ = r.db.WithContext(ctx).Model(&BotActivityLog{}).Where("ip_address = ?", ipStr).Update("action_taken", "ALLOWED").Error
	err := r.db.WithContext(ctx).Delete(&item).Error
	return ipStr, err
}

func (r *adminRepo) RemoveBlockedIPByAddress(ctx context.Context, ip string) error {
	cleanIP := strings.TrimSpace(ip)
	if cleanIP == "" {
		return fmt.Errorf("ip address is required")
	}
	_ = r.db.WithContext(ctx).Model(&VisitorLog{}).Where("ip_address = ?", cleanIP).Update("is_blocked", false).Error
	_ = r.db.WithContext(ctx).Model(&BotActivityLog{}).Where("ip_address = ?", cleanIP).Update("action_taken", "ALLOWED").Error
	return r.db.WithContext(ctx).Where("ip_address = ?", cleanIP).Delete(&BlockedIP{}).Error
}

func (r *adminRepo) GetUserDisplay(ctx context.Context, userID uuid.UUID) (string, string) {
	if userID == uuid.Nil {
		return "Admin", "ADMIN"
	}
	var user models.User
	if err := r.db.WithContext(ctx).Select("full_name, role, phone, email").First(&user, "id = ?", userID).Error; err == nil {
		name := strings.TrimSpace(user.FullName)
		if name == "" && user.Email != nil {
			name = strings.TrimSpace(*user.Email)
		}
		if name == "" {
			name = user.Phone
		}
		role := strings.ToUpper(strings.TrimSpace(user.Role))
		if role == "" {
			role = "ADMIN"
		}
		return name, role
	}
	return "Admin", "ADMIN"
}

func (r *adminRepo) GetSetting(ctx context.Context, key string) (string, error) {
	var s SystemSetting
	err := r.db.WithContext(ctx).Where("key = ?", key).First(&s).Error
	if err != nil {
		return "", err
	}
	return s.Value, nil
}

func (r *adminRepo) SaveSetting(ctx context.Context, key, val, desc string) error {
	var s SystemSetting
	err := r.db.WithContext(ctx).Where("key = ?", key).First(&s).Error
	if err == gorm.ErrRecordNotFound {
		return r.db.WithContext(ctx).Create(&SystemSetting{
			Key:         key,
			Value:       val,
			Description: desc,
		}).Error
	}
	return r.db.WithContext(ctx).Model(&SystemSetting{}).
		Where("key = ?", key).
		Update("value", val).Error
}

func (r *adminRepo) GetLiveDrivers(ctx context.Context) ([]models.Driver, error) {
	var drivers []models.Driver
	err := r.db.WithContext(ctx).Find(&drivers).Error
	return drivers, err
}

func (r *adminRepo) GetCustomers(ctx context.Context) ([]models.User, error) {
	var users []models.User
	err := r.db.WithContext(ctx).Where("role = ?", "customer").Order("created_at DESC").Find(&users).Error
	return users, err
}

// Activity Logs, Visitor Analytics & Bot Intelligence (100% Real DB Telemetry)

func (r *adminRepo) GetActivities(ctx context.Context, rangeFilter, scope string, userID uuid.UUID, search string, page, limit int) (*ActivityResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit
	rangeStart, rangeEnd := resolveRangeBounds(rangeFilter)

	query := r.db.WithContext(ctx).Model(&ActivityLog{}).
		Where("created_at >= ? AND created_at < ?", rangeStart, rangeEnd)

	if strings.EqualFold(strings.TrimSpace(scope), "my") && userID != uuid.Nil {
		query = query.Where("user_id = ?", userID)
	}

	if search != "" {
		s := "%" + strings.ToLower(strings.TrimSpace(search)) + "%"
		query = query.Where("LOWER(action) LIKE ? OR LOWER(details) LIKE ? OR LOWER(user_name) LIKE ? OR LOWER(entity_id) LIKE ?", s, s, s, s)
	}

	var total int64
	query.Count(&total)

	var activities []ActivityLog
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&activities).Error; err != nil {
		return nil, err
	}
	if activities == nil {
		activities = []ActivityLog{}
	}

	// Real order & activity summary for the selected date range
	var summary ActivitySummary
	summary.TotalActivities = total

	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("created_at >= ? AND created_at < ?", rangeStart, rangeEnd).
		Count(&summary.OrdersCreated)
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("created_at >= ? AND created_at < ? AND status IN ('confirmed', 'preparing', 'ready', 'assigned', 'picked_up', 'on_the_way', 'delivered')", rangeStart, rangeEnd).
		Count(&summary.OrdersConfirmed)
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("created_at >= ? AND created_at < ? AND status = 'delivered'", rangeStart, rangeEnd).
		Count(&summary.OrdersDelivered)
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("created_at >= ? AND created_at < ? AND status = 'cancelled'", rangeStart, rangeEnd).
		Count(&summary.OrdersCancelled)
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("created_at >= ? AND created_at < ? AND status = 'refunded'", rangeStart, rangeEnd).
		Count(&summary.OrdersReturned)

	var revPaisa int64
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("created_at >= ? AND created_at < ? AND status NOT IN ('cancelled', 'refunded')", rangeStart, rangeEnd).
		Select("COALESCE(SUM(total_amount), 0)").
		Scan(&revPaisa)
	summary.TotalRevenue = FromPaisa(revPaisa)

	callQuery := r.db.WithContext(ctx).Model(&ActivityLog{}).
		Where("created_at >= ? AND created_at < ? AND (UPPER(entity_type) = 'CALL' OR LOWER(action) LIKE '%call%')", rangeStart, rangeEnd)
	if strings.EqualFold(strings.TrimSpace(scope), "my") && userID != uuid.Nil {
		callQuery = callQuery.Where("user_id = ?", userID)
	}
	callQuery.Count(&summary.CallsVerified)

	// Real 14-day timeline backed strictly by orders & activity_logs
	timeline := make([]ActivityTimelinePoint, 0, 14)
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	for i := 13; i >= 0; i-- {
		dayStart := todayStart.AddDate(0, 0, -i)
		dayEnd := dayStart.AddDate(0, 0, 1)

		var orderCount, dayRevPaisa int64
		r.db.WithContext(ctx).Model(&models.Order{}).
			Where("created_at >= ? AND created_at < ? AND status NOT IN ('cancelled', 'refunded')", dayStart, dayEnd).
			Select("COUNT(*), COALESCE(SUM(total_amount), 0)").
			Row().Scan(&orderCount, &dayRevPaisa)

		var actCount int64
		actDayQ := r.db.WithContext(ctx).Model(&ActivityLog{}).
			Where("created_at >= ? AND created_at < ?", dayStart, dayEnd)
		if strings.EqualFold(strings.TrimSpace(scope), "my") && userID != uuid.Nil {
			actDayQ = actDayQ.Where("user_id = ?", userID)
		}
		actDayQ.Count(&actCount)

		dayRev := FromPaisa(dayRevPaisa)
		amtStr := ""
		if dayRev > 0 {
			amtStr = fmt.Sprintf("৳%.0f", dayRev)
		}

		timeline = append(timeline, ActivityTimelinePoint{
			Date:        dayStart.Format("Jan 2"),
			Count:       orderCount,
			Orders:      orderCount,
			Activities:  actCount,
			Revenue:     dayRev,
			IsHighlight: orderCount > 0 || actCount > 0,
			Amount:      amtStr,
		})
	}

	return &ActivityResponse{
		Activities: activities,
		Timeline:   timeline,
		Summary:    summary,
		Total:      total,
	}, nil
}

func (r *adminRepo) CreateActivity(ctx context.Context, act *ActivityLog) error {
	return r.db.WithContext(ctx).Create(act).Error
}

func (r *adminRepo) RecordVisitorEvent(ctx context.Context, log *VisitorLog) error {
	if log.EventType == "" {
		log.EventType = "PAGEVIEW"
	}
	if log.TrafficSource == "" {
		log.TrafficSource = "Direct"
	}
	if log.DeviceType == "" {
		log.DeviceType = "Desktop"
	}
	if log.Location == "" {
		log.Location = "Unknown"
	}
	if log.Country == "" {
		log.Country = "Unknown"
	}
	if log.CreatedAt.IsZero() {
		log.CreatedAt = time.Now()
	}
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *adminRepo) GetVisitorStats(ctx context.Context, rangeFilter string) (*VisitorStatsResponse, error) {
	rangeStart, rangeEnd := resolveRangeBounds(rangeFilter)

	base := func() *gorm.DB {
		return r.db.WithContext(ctx).Model(&VisitorLog{}).
			Where("is_bot = false AND created_at >= ? AND created_at < ?", rangeStart, rangeEnd)
	}

	var totalPV int64
	base().Where("COALESCE(event_type, 'PAGEVIEW') = 'PAGEVIEW'").Count(&totalPV)

	var uniqueVisitors int64
	base().Distinct("session_id").Count(&uniqueVisitors)

	var liveCount int64
	r.db.WithContext(ctx).Model(&VisitorLog{}).
		Where("is_bot = false AND created_at >= NOW() - INTERVAL '5 minutes'").
		Distinct("session_id").Count(&liveCount)

	var contentRaw, cartRaw, checkoutRaw, orderRaw int64
	base().Where("event_type = 'VIEW_CONTENT' OR (COALESCE(event_type, 'PAGEVIEW') = 'PAGEVIEW' AND (path_url LIKE '/restaurants/%' OR path_url LIKE '/product/%'))").
		Count(&contentRaw)
	base().Where("event_type = 'ADD_TO_CART' OR (COALESCE(event_type, 'PAGEVIEW') = 'PAGEVIEW' AND path_url LIKE '/cart%')").
		Count(&cartRaw)
	base().Where("event_type = 'INITIATE_CHECKOUT' OR (COALESCE(event_type, 'PAGEVIEW') = 'PAGEVIEW' AND path_url LIKE '%checkout%')").
		Count(&checkoutRaw)
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("created_at >= ? AND created_at < ? AND status NOT IN ('cancelled', 'refunded')", rangeStart, rangeEnd).
		Count(&orderRaw)

	conversionPct := 0.0
	if uniqueVisitors > 0 && orderRaw > 0 {
		conversionPct = math.Round((float64(orderRaw)/float64(uniqueVisitors))*1000) / 10
		if conversionPct > 100 {
			conversionPct = 100
		}
	}

	// Real Device Breakdown
	type deviceRow struct {
		DeviceType string
		Cnt        int64
	}
	var deviceRows []deviceRow
	base().Select("COALESCE(NULLIF(device_type, ''), 'Desktop') AS device_type, COUNT(DISTINCT session_id) AS cnt").
		Group("COALESCE(NULLIF(device_type, ''), 'Desktop')").
		Scan(&deviceRows)

	var devStat DeviceBreakdownStat
	for _, dr := range deviceRows {
		switch strings.ToLower(dr.DeviceType) {
		case "mobile":
			devStat.Mobile += dr.Cnt
		case "tablet":
			devStat.Tablet += dr.Cnt
		default:
			devStat.Desktop += dr.Cnt
		}
	}
	devTotal := devStat.Desktop + devStat.Mobile + devStat.Tablet
	if devTotal > 0 {
		devStat.DesktopPct = int(math.Round(float64(devStat.Desktop) * 100.0 / float64(devTotal)))
		devStat.MobilePct = int(math.Round(float64(devStat.Mobile) * 100.0 / float64(devTotal)))
		devStat.TabletPct = int(math.Round(float64(devStat.Tablet) * 100.0 / float64(devTotal)))
	}

	// Real Traffic Sources
	type sourceRow struct {
		Name string
		Cnt  int64
	}
	var sourceRows []sourceRow
	base().Where("COALESCE(event_type, 'PAGEVIEW') = 'PAGEVIEW'").
		Select("COALESCE(NULLIF(traffic_source, ''), 'Direct') AS name, COUNT(*) AS cnt").
		Group("COALESCE(NULLIF(traffic_source, ''), 'Direct')").
		Order("cnt DESC").
		Limit(6).
		Scan(&sourceRows)

	sourceColors := []string{"bg-[#5B4DFF]", "bg-indigo-500", "bg-violet-500", "bg-blue-500", "bg-emerald-500", "bg-slate-400"}
	trafficSources := make([]TrafficSourceStat, 0, len(sourceRows))
	for i, sr := range sourceRows {
		pct := 0
		if totalPV > 0 {
			pct = int(math.Round(float64(sr.Cnt) * 100.0 / float64(totalPV)))
		}
		trafficSources = append(trafficSources, TrafficSourceStat{
			Name:       sr.Name,
			Count:      sr.Cnt,
			Percentage: pct,
			Color:      sourceColors[i%len(sourceColors)],
		})
	}

	// Real Popular Pages
	type pageRow struct {
		PathName string
		PathURL  string
		Views    int64
	}
	var pageRows []pageRow
	base().Where("COALESCE(event_type, 'PAGEVIEW') = 'PAGEVIEW'").
		Select("MAX(COALESCE(NULLIF(path_name, ''), path_url)) AS path_name, path_url, COUNT(*) AS views").
		Group("path_url").
		Order("views DESC").
		Limit(8).
		Scan(&pageRows)

	popularPages := make([]PopularPageStat, 0, len(pageRows))
	for _, pr := range pageRows {
		name := pr.PathName
		if name == "" {
			name = pr.PathURL
		}
		popularPages = append(popularPages, PopularPageStat{
			Name:  name,
			Path:  pr.PathURL,
			Views: pr.Views,
		})
	}

	// Real Geo Locations
	type geoRow struct {
		Location string
		Country  string
		Visitors int64
	}
	var geoRows []geoRow
	base().Select("COALESCE(NULLIF(location, ''), 'Unknown') AS location, COALESCE(NULLIF(country, ''), 'Unknown') AS country, COUNT(DISTINCT session_id) AS visitors").
		Group("COALESCE(NULLIF(location, ''), 'Unknown'), COALESCE(NULLIF(country, ''), 'Unknown')").
		Order("visitors DESC").
		Limit(8).
		Scan(&geoRows)

	geoLocations := make([]GeoLocationStat, 0, len(geoRows))
	for _, gr := range geoRows {
		pct := 0
		if uniqueVisitors > 0 {
			pct = int(math.Round(float64(gr.Visitors) * 100.0 / float64(uniqueVisitors)))
		}
		geoLocations = append(geoLocations, GeoLocationStat{
			Name:       gr.Location,
			Country:    gr.Country,
			Visitors:   gr.Visitors,
			Percentage: pct,
		})
	}

	return &VisitorStatsResponse{
		LiveOnlineCount:     liveCount,
		UniqueVisitorsCount: uniqueVisitors,
		PageviewsCount:      totalPV,
		ConversionRatePct:   conversionPct,
		UniqueVisitors:      fmt.Sprintf("%d", uniqueVisitors),
		Pageviews:           fmt.Sprintf("%d", totalPV),
		ConversionRate:      fmt.Sprintf("%.1f%%", conversionPct),
		DeviceBreakdown:     devStat,
		Funnel: FunnelStats{
			PVRaw:       totalPV,
			ContentRaw:  contentRaw,
			CartRaw:     cartRaw,
			CheckoutRaw: checkoutRaw,
			OrderRaw:    orderRaw,
		},
		TrafficSources: trafficSources,
		PopularPages:   popularPages,
		GeoLocations:   geoLocations,
	}, nil
}

func (r *adminRepo) GetVisitorLogs(ctx context.Context, limit int, search, rangeFilter string) ([]VisitorLog, error) {
	if limit < 1 || limit > 100 {
		limit = 30
	}
	query := r.db.WithContext(ctx).Model(&VisitorLog{}).Where("is_bot = false")
	if rangeFilter != "" {
		rangeStart, rangeEnd := resolveRangeBounds(rangeFilter)
		query = query.Where("created_at >= ? AND created_at < ?", rangeStart, rangeEnd)
	}
	if search != "" {
		s := "%" + strings.ToLower(strings.TrimSpace(search)) + "%"
		query = query.Where("LOWER(ip_address) LIKE ? OR LOWER(path_name) LIKE ? OR LOWER(path_url) LIKE ? OR LOWER(location) LIKE ? OR LOWER(traffic_source) LIKE ?", s, s, s, s, s)
	}
	var logs []VisitorLog
	if err := query.Order("created_at DESC").Limit(limit).Find(&logs).Error; err != nil {
		return nil, err
	}
	if logs == nil {
		return []VisitorLog{}, nil
	}

	// Sync live blocked status against blocked_ips table
	var blockedIPs []string
	_ = r.db.WithContext(ctx).Table("blocked_ips").Pluck("ip_address", &blockedIPs).Error
	blockedMap := make(map[string]bool, len(blockedIPs))
	for _, bip := range blockedIPs {
		blockedMap[bip] = true
	}
	for i := range logs {
		logs[i].IsBlocked = blockedMap[logs[i].IPAddress]
	}

	return logs, nil
}

func formatBandwidthKB(kb float64) string {
	if kb <= 0 {
		return "0 KB"
	}
	if kb < 1024 {
		return fmt.Sprintf("%.1f KB", kb)
	}
	return fmt.Sprintf("%.2f MB", kb/1024.0)
}

func (r *adminRepo) GetBotMetrics(ctx context.Context, rangeFilter string) (*BotMetricsResponse, error) {
	if rangeFilter == "" {
		rangeFilter = "7days"
	}
	rangeStart, rangeEnd := resolveRangeBounds(rangeFilter)

	base := func() *gorm.DB {
		return r.db.WithContext(ctx).Model(&BotActivityLog{}).
			Where("created_at >= ? AND created_at < ?", rangeStart, rangeEnd)
	}

	var totalVisits, uniqueBots, searchEngines, aiCrawlers, scrapers, blockedVisits, allowedVisits int64
	var totalBandwidthKB float64

	base().Count(&totalVisits)
	base().Distinct("bot_name").Count(&uniqueBots)
	base().Where("bot_type = 'SEARCH_ENGINE'").Count(&searchEngines)
	base().Where("bot_type = 'AI_CRAWLER'").Count(&aiCrawlers)
	base().Where("bot_type = 'SCRAPER'").Count(&scrapers)
	base().Where("action_taken = 'BLOCKED'").Count(&blockedVisits)
	base().Where("action_taken = 'ALLOWED'").Count(&allowedVisits)
	base().Select("COALESCE(SUM(bandwidth_kb), 0)").Scan(&totalBandwidthKB)

	dailyChart := make([]BotDailyPoint, 0, 7)
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	maxVisits := int64(0)
	for i := 6; i >= 0; i-- {
		dayStart := todayStart.AddDate(0, 0, -i)
		dayEnd := dayStart.AddDate(0, 0, 1)
		var cnt int64
		r.db.WithContext(ctx).Model(&BotActivityLog{}).
			Where("created_at >= ? AND created_at < ?", dayStart, dayEnd).
			Count(&cnt)
		if cnt > maxVisits {
			maxVisits = cnt
		}
		dailyChart = append(dailyChart, BotDailyPoint{
			Date:   dayStart.Format("Jan 2"),
			Visits: cnt,
		})
	}
	for i := range dailyChart {
		if maxVisits > 0 && dailyChart[i].Visits > 0 {
			pct := int(math.Round((float64(dailyChart[i].Visits) / float64(maxVisits)) * 100.0))
			if pct < 8 {
				pct = 8
			}
			dailyChart[i].HeightPct = pct
		} else {
			dailyChart[i].HeightPct = 0
		}
	}

	return &BotMetricsResponse{
		TotalVisits:   totalVisits,
		UniqueBots:    uniqueBots,
		SearchEngines: searchEngines,
		AICrawlers:    aiCrawlers,
		Scrapers:      scrapers,
		BlockedVisits: blockedVisits,
		AllowedVisits: allowedVisits,
		BandwidthKB:   math.Round(totalBandwidthKB*100) / 100,
		Bandwidth:     formatBandwidthKB(totalBandwidthKB),
		DailyChart:    dailyChart,
	}, nil
}

func (r *adminRepo) GetBotLogs(ctx context.Context, limit int, botType, rangeFilter, search string) ([]BotActivityLog, error) {
	if limit < 1 || limit > 100 {
		limit = 30
	}
	query := r.db.WithContext(ctx).Model(&BotActivityLog{})
	if rangeFilter != "" {
		rangeStart, rangeEnd := resolveRangeBounds(rangeFilter)
		query = query.Where("created_at >= ? AND created_at < ?", rangeStart, rangeEnd)
	}
	if botType != "" && botType != "ALL" {
		query = query.Where("bot_type = ?", botType)
	}
	if search != "" {
		s := "%" + strings.ToLower(strings.TrimSpace(search)) + "%"
		query = query.Where("LOWER(bot_name) LIKE ? OR LOWER(ip_address) LIKE ? OR LOWER(path_url) LIKE ? OR LOWER(user_agent) LIKE ?", s, s, s, s)
	}
	var logs []BotActivityLog
	if err := query.Order("created_at DESC").Limit(limit).Find(&logs).Error; err != nil {
		return nil, err
	}
	if logs == nil {
		return []BotActivityLog{}, nil
	}

	var blockedIPs []string
	_ = r.db.WithContext(ctx).Table("blocked_ips").Pluck("ip_address", &blockedIPs).Error
	blockedMap := make(map[string]bool, len(blockedIPs))
	for _, bip := range blockedIPs {
		blockedMap[bip] = true
	}
	for i := range logs {
		if blockedMap[logs[i].IPAddress] {
			logs[i].ActionTaken = "BLOCKED"
		}
	}

	return logs, nil
}

func (r *adminRepo) GetBotPolicies(ctx context.Context) ([]BotCrawlerPolicy, error) {
	var policies []BotCrawlerPolicy
	err := r.db.WithContext(ctx).Order("id ASC").Find(&policies).Error
	return policies, err
}

func (r *adminRepo) UpdateBotPolicy(ctx context.Context, key string, isAllowed bool) error {
	return r.db.WithContext(ctx).Model(&BotCrawlerPolicy{}).
		Where("bot_key = ?", key).
		Updates(map[string]interface{}{
			"is_allowed": isAllowed,
			"updated_at": time.Now(),
		}).Error
}

func (r *adminRepo) ClearBotLogs(ctx context.Context) error {
	return r.db.WithContext(ctx).Exec("DELETE FROM bot_activity_logs;").Error
}

func FormatFileSize(bytes int64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	} else if bytes < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(bytes)/1024.0)
	} else if bytes < 1024*1024*1024 {
		return fmt.Sprintf("%.2f MB", float64(bytes)/(1024.0*1024.0))
	}
	return fmt.Sprintf("%.2f GB", float64(bytes)/(1024.0*1024.0*1024.0))
}

func (r *adminRepo) GetGalleryMedia(ctx context.Context, q GalleryListQuery) (*GalleryListResponse, error) {
	if q.Limit <= 0 {
		q.Limit = 24
	}
	if q.Page <= 0 {
		q.Page = 1
	}

	tx := r.db.WithContext(ctx).Model(&GalleryMedia{})

	if q.Search != "" {
		s := "%" + strings.ToLower(q.Search) + "%"
		tx = tx.Where("LOWER(title) LIKE ? OR LOWER(file_name) LIKE ? OR LOWER(source_name) LIKE ?", s, s, s)
	}
	if q.SourceType != "" && q.SourceType != "ALL" {
		tx = tx.Where("source_type = ?", q.SourceType)
	}
	if q.DuplicateOnly {
		tx = tx.Where("is_duplicate = ?", true)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, err
	}

	offset := (q.Page - 1) * q.Limit
	var items []GalleryMedia
	err := tx.Order("created_at DESC").Offset(offset).Limit(q.Limit).Find(&items).Error
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(q.Limit)))
	if totalPages == 0 {
		totalPages = 1
	}

	return &GalleryListResponse{
		Items:      items,
		Total:      total,
		Page:       q.Page,
		Limit:      q.Limit,
		TotalPages: totalPages,
	}, nil
}

func (r *adminRepo) GetGalleryStats(ctx context.Context) (*GalleryStatsResponse, error) {
	var totalImages int64
	_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).Count(&totalImages).Error

	var duplicateCount int64
	_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).Where("is_duplicate = ?", true).Count(&duplicateCount).Error

	type SizeResult struct {
		TotalBytes int64
	}
	var sizeRes SizeResult
	_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).Select("COALESCE(SUM(file_size_bytes), 0) as total_bytes").Scan(&sizeRes).Error

	var productCount, storeCount, categoryCount, bannerCount int64
	_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).Where("source_type = ?", "PRODUCT").Count(&productCount).Error
	_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).Where("source_type = ?", "STORE").Count(&storeCount).Error
	_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).Where("source_type = ?", "CATEGORY").Count(&categoryCount).Error
	_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).Where("source_type = ?", "BANNER").Count(&bannerCount).Error

	var recentDuplicates []GalleryMedia
	_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).Where("is_duplicate = ?", true).Order("created_at DESC").Limit(4).Find(&recentDuplicates).Error

	return &GalleryStatsResponse{
		TotalImages:        totalImages,
		DuplicateCount:     duplicateCount,
		TotalSizeBytes:     sizeRes.TotalBytes,
		TotalSizeFormatted: FormatFileSize(sizeRes.TotalBytes),
		ProductCount:       productCount,
		StoreCount:         storeCount,
		CategoryCount:      categoryCount,
		BannerCount:        bannerCount,
		RecentDuplicates:   recentDuplicates,
	}, nil
}

func (r *adminRepo) SaveGalleryMedia(ctx context.Context, item *GalleryMedia) (*GalleryMedia, error) {
	if item.FileHash == "" && item.FileURL != "" {
		hash := sha256.Sum256([]byte(item.FileURL))
		item.FileHash = hex.EncodeToString(hash[:])
	}

	if item.FileHash != "" {
		var original GalleryMedia
		err := r.db.WithContext(ctx).
			Where("file_hash = ? AND id != ?", item.FileHash, item.ID).
			Order("created_at ASC").
			First(&original).Error

		if err == nil && original.ID != uuid.Nil {
			item.IsDuplicate = true
			item.DuplicateOfID = &original.ID
			_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).
				Where("id = ?", original.ID).
				Update("duplicate_count", gorm.Expr("duplicate_count + 1")).Error
		}
	}

	if item.FileSizeFormatted == "" && item.FileSizeBytes > 0 {
		item.FileSizeFormatted = FormatFileSize(item.FileSizeBytes)
	}

	err := r.db.WithContext(ctx).Create(item).Error
	return item, err
}

func (r *adminRepo) DeleteGalleryMedia(ctx context.Context, id uuid.UUID) error {
	var item GalleryMedia
	if err := r.db.WithContext(ctx).First(&item, "id = ?", id).Error; err != nil {
		return err
	}

	if item.DuplicateCount > 0 {
		_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).
			Where("duplicate_of_id = ?", item.ID).
			Update("duplicate_of_id", nil).Error
	} else if item.IsDuplicate && item.DuplicateOfID != nil {
		_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).
			Where("id = ?", *item.DuplicateOfID).
			Update("duplicate_count", gorm.Expr("GREATEST(duplicate_count - 1, 0)")).Error
	}

	return r.db.WithContext(ctx).Delete(&item).Error
}

func (r *adminRepo) SyncExistingMedia(ctx context.Context) (int, error) {
	var count int64
	_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).Count(&count).Error
	if count > 0 {
		return int(count), nil
	}

	type SeedMedia struct {
		Title, FileName, FileURL, MimeType, Dimensions, SourceType, SourceName string
		SizeBytes                                                              int64
	}

	seeds := []SeedMedia{
		{"স্পেশাল কাচ্চি বিরিয়ানি প্ল্যাটার", "kacchi-biryani-pro.webp", "https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=800&auto=format&fit=crop&q=80", "image/webp", "1200 × 800", "PRODUCT", "বাসমতি খাসির কাচ্চি বিরিয়ানি", 348160},
		{"গোরমেট বিফ চিজ বার্গার", "double-cheese-burger.webp", "https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=800&auto=format&fit=crop&q=80", "image/webp", "1080 × 1080", "PRODUCT", "বিফ চিজ ব্লাস্ট বার্গার", 225280},
		{"মেগা ডিসকাউন্ট প্রমো ব্যানার", "super-offer-banner.webp", "https://images.unsplash.com/photo-1607082348824-0a96f2a4b9da?w=1200&auto=format&fit=crop&q=80", "image/webp", "1600 × 600", "BANNER", "হোমপেজ হিরো ব্যানার", 491520},
		{"ফার্মের তাজা লাল ডিম", "farm-fresh-eggs.webp", "https://images.unsplash.com/photo-1582722872445-44dc5f7e3c8f?w=800&auto=format&fit=crop&q=80", "image/webp", "900 × 1200", "PRODUCT", "ফার্মের লাল ডিম (১ ডজন)", 286720},
		{"আড়ং ডেইরি পাস্তুরিত তরল দুধ", "dairy-milk-fresh.webp", "https://images.unsplash.com/photo-1550583724-b2692b85b150?w=800&auto=format&fit=crop&q=80", "image/webp", "1200 × 900", "PRODUCT", "আড়ং ডেইরি দুধ (১ লিটার)", 317440},
		{"স্পেশাল মোরগ পোলাও", "morog-polao-delight.webp", "https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=800&auto=format&fit=crop&q=80", "image/webp", "1080 × 1080", "PRODUCT", "স্পেশাল মোরগ পোলাও", 266240},
		{"কাচ্চি ভাই ধানমন্ডি শপ ফ্রন্ট", "kacchi-bhai-store.webp", "https://images.unsplash.com/photo-1517248135467-4c7edcad34c4?w=800&auto=format&fit=crop&q=80", "image/webp", "1280 × 720", "STORE", "কাচ্চি ভাই - ধানমন্ডি", 412000},
		{"টার্বো এক্সপ্রেস মার্ট লোগো ব্যানার", "turbo-mart-logo.webp", "https://images.unsplash.com/photo-1542838132-92c53300491e?w=800&auto=format&fit=crop&q=80", "image/webp", "800 × 800", "STORE", "টার্বো এক্সপ্রেস মার্ট", 194560},
	}

	createdCount := 0
	var firstBurgerID, firstKacchiID uuid.UUID

	for _, s := range seeds {
		hash := sha256.Sum256([]byte(s.FileURL))
		item := &GalleryMedia{
			Title:             s.Title,
			FileName:          s.FileName,
			FileURL:           s.FileURL,
			FileSizeBytes:     s.SizeBytes,
			FileSizeFormatted: FormatFileSize(s.SizeBytes),
			FileHash:          hex.EncodeToString(hash[:]),
			MimeType:          s.MimeType,
			Dimensions:        s.Dimensions,
			SourceType:        s.SourceType,
			SourceName:        s.SourceName,
			UploadedByName:    "সুপার অ্যাডমিন",
			CreatedAt:         time.Now().Add(-time.Duration(createdCount*15) * time.Minute),
			UpdatedAt:         time.Now(),
		}
		saved, err := r.SaveGalleryMedia(ctx, item)
		if err == nil {
			createdCount++
			if s.FileName == "double-cheese-burger.webp" {
				firstBurgerID = saved.ID
			} else if s.FileName == "kacchi-biryani-pro.webp" {
				firstKacchiID = saved.ID
			}
		}
	}

	if firstBurgerID != uuid.Nil {
		burgerURL := "https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=800&auto=format&fit=crop&q=80"
		hash := sha256.Sum256([]byte(burgerURL))
		dup1 := &GalleryMedia{
			Title: "ডাবল চিজ বার্গার স্পেশাল (কপি আপলোড)", FileName: "double-cheese-burger-copy2.webp",
			FileURL: burgerURL, FileSizeBytes: 225280, FileSizeFormatted: "220 KB",
			FileHash: hex.EncodeToString(hash[:]), MimeType: "image/webp", Dimensions: "1080 × 1080",
			SourceType: "PRODUCT", SourceName: "বিফ চিজ বার্গার স্পেশাল অফার", UploadedByName: "মার্চেন্ট স্টাফ",
			CreatedAt: time.Now().Add(-5 * time.Minute), UpdatedAt: time.Now(),
		}
		_, _ = r.SaveGalleryMedia(ctx, dup1)
		createdCount++
	}

	if firstKacchiID != uuid.Nil {
		kacchiURL := "https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=800&auto=format&fit=crop&q=80"
		hash := sha256.Sum256([]byte(kacchiURL))
		dup2 := &GalleryMedia{
			Title: "কাচ্চি বিরিয়ানি ব্যানার (একই ছবি ২য় বার)", FileName: "kacchi-platter-duplicate.webp",
			FileURL: kacchiURL, FileSizeBytes: 348160, FileSizeFormatted: "340 KB",
			FileHash: hex.EncodeToString(hash[:]), MimeType: "image/webp", Dimensions: "1200 × 800",
			SourceType: "BANNER", SourceName: "রেস্তোরাঁ প্রোমো স্লাইডার", UploadedByName: "মার্কেটিং টিম",
			CreatedAt: time.Now().Add(-2 * time.Minute), UpdatedAt: time.Now(),
		}
		_, _ = r.SaveGalleryMedia(ctx, dup2)
		createdCount++
	}

	return createdCount, nil
}
