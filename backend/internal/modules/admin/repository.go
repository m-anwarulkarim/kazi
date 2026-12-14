package admin

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/logistics"
	"github.com/kazi/delivery-platform/internal/shared/phone"
	"gorm.io/gorm"
)

var (
	ErrInvalidOrderStatus   = errors.New("invalid order status")
	ErrInvalidPaymentStatus = errors.New("invalid payment status")
	ErrDuplicatePhone       = errors.New("phone number is already in use by another account")
	ErrDuplicateEmail       = errors.New("email address is already in use by another account")
	ErrDuplicateNID         = errors.New("NID / national ID number is already registered to another rider")
	ErrDuplicateLicense     = errors.New("driving license number is already registered to another rider")
	ErrDuplicateVehicle     = errors.New("vehicle plate number is already registered to another rider")
)

type AdminRepository interface {
	GetDB() *gorm.DB
	GetOverviewData(ctx context.Context, scope OverviewScope) (*AdminOverviewResponse, error)
	GetOrders(ctx context.Context, q OrderListQuery) (*OrderListResponse, error)
	GetOrderDetail(ctx context.Context, id uuid.UUID) (*AdminOrderDetailResponse, error)
	UpdateOrderStatus(ctx context.Context, id uuid.UUID, status, cancelReason, note string, changedBy *uuid.UUID, changedByRole string) (string, error)
	HasCourierConsignment(ctx context.Context, orderID uuid.UUID) bool
	RecordOrderCommission(ctx context.Context, orderID uuid.UUID)
	UpdatePaymentStatus(ctx context.Context, id uuid.UUID, paymentStatus, note string, changedBy *uuid.UUID, changedByRole string) (string, error)
	UpdateCallStatus(ctx context.Context, id uuid.UUID, callStatus, notes string) error
	UpdateOrderField(ctx context.Context, id uuid.UUID, field, value string, actorID uuid.UUID) (oldValue, newValue string, err error)
	UpdateOrderItemQuantity(ctx context.Context, orderID, itemID uuid.UUID, quantity int) (itemName string, oldQty int, err error)
	RemoveOrderItem(ctx context.Context, orderID, itemID uuid.UUID) (itemName string, err error)
	ListReviews(ctx context.Context, q ReviewListQuery) (*ReviewListResponse, error)
	SetReviewFlag(ctx context.Context, id uuid.UUID, flagged bool) error
	DeleteReview(ctx context.Context, id uuid.UUID) error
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
	GetLiveDrivers(ctx context.Context) ([]LiveDriverItem, error)
	GetDriverByID(ctx context.Context, driverID uuid.UUID) (*models.Driver, error)
	CreateDriver(ctx context.Context, req *AdminCreateDriverInput) (*AdminCreateDriverResult, error)
	ReleaseDriver(ctx context.Context, driverID uuid.UUID) (*ReleaseDriverResult, error)
	UpdateDriver(ctx context.Context, driverID uuid.UUID, req *AdminUpdateDriverInput) (*models.Driver, error)
	UpdateDriverStatus(ctx context.Context, driverID uuid.UUID, status string) (*models.Driver, error)
	DeleteDriver(ctx context.Context, driverID uuid.UUID) (string, error)
	GetStores(ctx context.Context) ([]AdminStoreItem, error)
	GetStoreByID(ctx context.Context, id uuid.UUID) (*AdminStoreItem, error)
	CreateStore(ctx context.Context, ownerID uuid.UUID, req *AdminStoreFormInput) (*AdminStoreItem, error)
	UpdateStore(ctx context.Context, id uuid.UUID, req *AdminStoreFormInput) (*AdminStoreItem, error)
	UpdateStoreStatus(ctx context.Context, id uuid.UUID, status string) (*AdminStoreItem, error)
	ReassignStoreZone(ctx context.Context, id uuid.UUID, req *AdminStoreZoneInput) (*AdminStoreItem, error)
	DeleteStore(ctx context.Context, id uuid.UUID) error
	GetGlobalCategories(ctx context.Context) ([]GlobalCategoryItem, error)
	GetGlobalCategoriesFiltered(ctx context.Context, filter GlobalCategoryFilter) ([]GlobalCategoryItem, error)
	GetGlobalCategoryByID(ctx context.Context, id uuid.UUID) (*GlobalCategoryItem, error)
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

	GetApprovalRequests(ctx context.Context, status string, countryID *uuid.UUID, limit int) ([]ApprovalRequest, error)
	GetApprovalRequestByID(ctx context.Context, id uuid.UUID) (*ApprovalRequest, error)
	CreateApprovalRequest(ctx context.Context, req *ApprovalRequest) error
	CastApprovalVote(ctx context.Context, vote *ApprovalVote) (*ApprovalRequest, error)
	CancelApprovalRequest(ctx context.Context, requestID, actorID uuid.UUID, isSuperAdmin bool) (*ApprovalRequest, error)
	ClaimApprovalExecution(ctx context.Context, requestID uuid.UUID, note string) (bool, error)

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

	GetCampaigns(ctx context.Context) ([]Campaign, error)
	GetCampaignByID(ctx context.Context, id uuid.UUID) (*Campaign, error)
	CreateCampaign(ctx context.Context, c *Campaign) error
	UpdateCampaign(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error
	DeleteCampaign(ctx context.Context, id uuid.UUID) error
	SyncCampaignToCoupon(ctx context.Context, c *Campaign, oldCode, titleBn, applicableTo string) error
	DeactivateCouponByCode(ctx context.Context, code string) error

	GetAnomalyAlerts(ctx context.Context, acknowledged *bool, limit int) ([]AnomalyAlert, error)
	AcknowledgeAlert(ctx context.Context, id, userID uuid.UUID) error

	GetProfitabilitySummary(ctx context.Context, days int) (*ProfitabilitySummary, error)
	GetMerchantApplications(ctx context.Context, status, search string, limit int) ([]MerchantApplicationItem, error)
	GetMerchantApplicationByID(ctx context.Context, appID uuid.UUID) (*MerchantApplicationItem, error)
	UpdateMerchantApplication(ctx context.Context, appID, adminID uuid.UUID, req *AdminUpdateMerchantAppRequest) (*MerchantApplicationItem, error)
	ReviewMerchantApplication(ctx context.Context, appID, reviewerID uuid.UUID, action, reason string, force bool) error
	// GetMerchantApplicationUserID is a cheap lookup for the service layer's post-approval referral
	// qualification hook (the review function above doesn't return the application's UserID).
	GetMerchantApplicationUserID(ctx context.Context, appID uuid.UUID) (uuid.UUID, error)
	GenerateTicketNumber(ctx context.Context) string

	// Real-world Meta Ads Manager
	GetAdsSummary(ctx context.Context, merchantID *uuid.UUID) (*AdminAdsSummary, error)
	ListAdCampaigns(ctx context.Context, merchantID *uuid.UUID, status, search string, limit, offset int) ([]AdminAdCampaignItem, int64, error)
	GetAdCampaignByID(ctx context.Context, id uuid.UUID) (*AdminAdCampaignItem, error)
	CreateAdCampaign(ctx context.Context, camp *models.AdCampaign) error
	UpdateAdCampaign(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error
	ReviewAdCampaign(ctx context.Context, id, reviewerID uuid.UUID, action, reason string) (*AdminAdCampaignItem, error)
	DeleteAdCampaign(ctx context.Context, id uuid.UUID) error

	ListAdSets(ctx context.Context, campaignID, merchantID *uuid.UUID, status, search string, limit, offset int) ([]AdminAdSetItem, int64, error)
	GetAdSetByID(ctx context.Context, id uuid.UUID) (*AdminAdSetItem, error)
	CreateAdSet(ctx context.Context, set *models.AdSet) error
	UpdateAdSet(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error
	DeleteAdSet(ctx context.Context, id uuid.UUID) error

	ListAds(ctx context.Context, campaignID, adSetID, merchantID *uuid.UUID, status, search string, limit, offset int) ([]AdminAdCreativeItem, int64, error)
	GetAdByID(ctx context.Context, id uuid.UUID) (*AdminAdCreativeItem, error)
	CreateAd(ctx context.Context, ad *models.Ad) error
	UpdateAd(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error
	DeleteAd(ctx context.Context, id uuid.UUID) error
}

type adminRepo struct {
	db *gorm.DB
}

func NewAdminRepository(db *gorm.DB) AdminRepository {
	return &adminRepo{db: db}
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

func (r *adminRepo) GetLiveDrivers(ctx context.Context) ([]LiveDriverItem, error) {
	var drivers []models.Driver
	if err := r.db.WithContext(ctx).Preload("User").Preload("City").Preload("Zone").Where("deleted_at IS NULL").Find(&drivers).Error; err != nil {
		return nil, err
	}

	var countRows []struct {
		DriverID        uuid.UUID `gorm:"column:driver_id"`
		ActiveTotal     int       `gorm:"column:active_total"`
		IsReturningFlag bool      `gorm:"column:is_returning_flag"`
	}
	_ = r.db.WithContext(ctx).Raw(`
		SELECT d.id AS driver_id,
			(
				(SELECT COUNT(*) FROM orders o WHERE o.driver_id = d.id AND o.status NOT IN ('delivered','cancelled','refunded')) +
				(SELECT COUNT(*) FROM ride_trips rt WHERE rt.driver_id = d.id AND rt.status NOT IN ('completed','cancelled')) +
				(SELECT COUNT(*) FROM parcel_orders p WHERE p.driver_id = d.id AND p.status NOT IN ('delivered','cancelled'))
			)::int AS active_total,
			EXISTS (
				SELECT 1 FROM driver_return_assignments dra
				WHERE dra.driver_id = d.id AND dra.status IN ('assigned','en_route')
			) AS is_returning_flag
		FROM drivers d
		WHERE d.deleted_at IS NULL
	`).Scan(&countRows).Error

	activeMap := make(map[uuid.UUID]int, len(countRows))
	returningMap := make(map[uuid.UUID]bool, len(countRows))
	for _, row := range countRows {
		activeMap[row.DriverID] = row.ActiveTotal
		returningMap[row.DriverID] = row.IsReturningFlag
	}

	// Single batched UNION ALL query across orders, ride_trips, and parcel_orders for all returned drivers (zero N+1)
	jobsByDriver := make(map[uuid.UUID][]LiveDriverActiveJob)
	if len(drivers) > 0 {
		driverIDs := make([]uuid.UUID, 0, len(drivers))
		for _, d := range drivers {
			driverIDs = append(driverIDs, d.ID)
		}
		var jobRows []struct {
			DriverID      uuid.UUID `gorm:"column:driver_id"`
			ID            uuid.UUID `gorm:"column:id"`
			Kind          string    `gorm:"column:kind"`
			Ref           string    `gorm:"column:ref"`
			Status        string    `gorm:"column:status"`
			RouteSequence int       `gorm:"column:route_sequence"`
			PickupLabel   string    `gorm:"column:pickup_label"`
			DropoffLabel  string    `gorm:"column:dropoff_label"`
			PickupLat     *float64  `gorm:"column:pickup_lat"`
			PickupLng     *float64  `gorm:"column:pickup_lng"`
			DropoffLat    *float64  `gorm:"column:dropoff_lat"`
			DropoffLng    *float64  `gorm:"column:dropoff_lng"`
			Href          string    `gorm:"column:href"`
		}
		_ = r.db.WithContext(ctx).Raw(`
			SELECT
				o.driver_id,
				o.id,
				'order' AS kind,
				COALESCE(NULLIF(o.order_number, ''), 'ORD-' || UPPER(LEFT(o.id::text, 6))) AS ref,
				o.status,
				COALESCE(o.route_sequence, 0) AS route_sequence,
				COALESCE(NULLIF(m.business_name, ''), 'Store') AS pickup_label,
				COALESCE(NULLIF(o.delivery_address, ''), NULLIF(cu.full_name, ''), 'Customer') AS dropoff_label,
				CASE WHEN m.location IS NOT NULL THEN ST_Y(m.location::geometry) END AS pickup_lat,
				CASE WHEN m.location IS NOT NULL THEN ST_X(m.location::geometry) END AS pickup_lng,
				COALESCE(o.delivery_lat, CASE WHEN o.delivery_location IS NOT NULL THEN ST_Y(o.delivery_location::geometry) END) AS dropoff_lat,
				COALESCE(o.delivery_lng, CASE WHEN o.delivery_location IS NOT NULL THEN ST_X(o.delivery_location::geometry) END) AS dropoff_lng,
				'/admin/orders/' || o.id::text AS href,
				o.created_at
			FROM orders o
			LEFT JOIN merchants m ON m.id = o.merchant_id
			LEFT JOIN users cu ON cu.id = o.user_id
			WHERE o.driver_id IN ? AND o.status NOT IN ('delivered','cancelled','refunded')

			UNION ALL

			SELECT
				rt.driver_id,
				rt.id,
				'ride' AS kind,
				'RID-' || UPPER(LEFT(rt.id::text, 6)) AS ref,
				rt.status,
				0 AS route_sequence,
				COALESCE(NULLIF(rt.pickup_address, ''), 'Pickup') AS pickup_label,
				COALESCE(NULLIF(rt.dropoff_address, ''), 'Dropoff') AS dropoff_label,
				CASE WHEN rt.pickup_location IS NOT NULL THEN ST_Y(rt.pickup_location::geometry) END AS pickup_lat,
				CASE WHEN rt.pickup_location IS NOT NULL THEN ST_X(rt.pickup_location::geometry) END AS pickup_lng,
				CASE WHEN rt.dropoff_location IS NOT NULL THEN ST_Y(rt.dropoff_location::geometry) END AS dropoff_lat,
				CASE WHEN rt.dropoff_location IS NOT NULL THEN ST_X(rt.dropoff_location::geometry) END AS dropoff_lng,
				'/admin/dispatch?search=' || rt.id::text AS href,
				rt.created_at
			FROM ride_trips rt
			WHERE rt.driver_id IN ? AND rt.status NOT IN ('completed','cancelled')

			UNION ALL

			SELECT
				p.driver_id,
				p.id,
				'parcel' AS kind,
				COALESCE(NULLIF(p.tracking_code, ''), 'PRC-' || UPPER(LEFT(p.id::text, 6))) AS ref,
				p.status,
				0 AS route_sequence,
				COALESCE(NULLIF(p.pickup_address, ''), NULLIF(p.sender_name, ''), 'Pickup') AS pickup_label,
				COALESCE(NULLIF(p.dropoff_address, ''), NULLIF(p.receiver_name, ''), 'Dropoff') AS dropoff_label,
				p.pickup_lat::float8 AS pickup_lat,
				p.pickup_lng::float8 AS pickup_lng,
				p.dropoff_lat::float8 AS dropoff_lat,
				p.dropoff_lng::float8 AS dropoff_lng,
				'/admin/dispatch?search=' || COALESCE(NULLIF(p.tracking_code, ''), p.id::text) AS href,
				p.created_at
			FROM parcel_orders p
			WHERE p.driver_id IN ? AND p.status NOT IN ('delivered','cancelled')

			ORDER BY route_sequence ASC, created_at ASC
		`, driverIDs, driverIDs, driverIDs).Scan(&jobRows).Error

		for _, j := range jobRows {
			jobsByDriver[j.DriverID] = append(jobsByDriver[j.DriverID], LiveDriverActiveJob{
				ID:            j.ID,
				Kind:          j.Kind,
				Ref:           j.Ref,
				Status:        j.Status,
				RouteSequence: j.RouteSequence,
				PickupLabel:   j.PickupLabel,
				DropoffLabel:  j.DropoffLabel,
				PickupLat:     j.PickupLat,
				PickupLng:     j.PickupLng,
				DropoffLat:    j.DropoffLat,
				DropoffLng:    j.DropoffLng,
				Href:          j.Href,
			})
		}
	}

	out := make([]LiveDriverItem, 0, len(drivers))
	for _, d := range drivers {
		activeJobs := jobsByDriver[d.ID]
		if activeJobs == nil {
			activeJobs = []LiveDriverActiveJob{}
		}
		activeTotal := activeMap[d.ID]
		if len(activeJobs) > activeTotal {
			activeTotal = len(activeJobs)
		}
		maxCap := d.MaxConcurrentOrders
		if maxCap <= 0 {
			maxCap = 1
		}
		if d.FleetType == "" {
			d.FleetType = logistics.FleetTypeKaziSystem
		}
		if d.MaxWeightKg <= 0 {
			vt := ""
			if d.VehicleType != nil {
				vt = *d.VehicleType
			}
			d.MaxWeightKg = logistics.DefaultMaxWeightKgForVehicle(vt)
		}
		isReturning := returningMap[d.ID]
		if !isReturning && d.HomeZoneID != nil && d.CurrentDropoffZoneID != nil && *d.HomeZoneID != *d.CurrentDropoffZoneID {
			isReturning = true
		}

		// Resolve avatar_url from user.AvatarURL -> documents["selfie_url"]
		avatarURL := ""
		if d.User != nil && d.User.AvatarURL != nil && strings.TrimSpace(*d.User.AvatarURL) != "" {
			avatarURL = strings.TrimSpace(*d.User.AvatarURL)
		} else if len(d.Documents) > 0 {
			var doc struct {
				SelfieURL string `json:"selfie_url"`
			}
			if err := json.Unmarshal(d.Documents, &doc); err == nil && strings.TrimSpace(doc.SelfieURL) != "" {
				avatarURL = strings.TrimSpace(doc.SelfieURL)
			}
		}

		out = append(out, LiveDriverItem{
			Driver:          d,
			AvatarURL:       avatarURL,
			ActiveTotal:     activeTotal,
			MaxCapacity:     maxCap,
			LiveStatus:      logistics.ComputeLiveStatus(d.Status, activeTotal),
			IsReturningHome: isReturning,
			ActiveJobs:      activeJobs,
		})
	}
	return out, nil
}

func (r *adminRepo) ReleaseDriver(ctx context.Context, driverID uuid.UUID) (*ReleaseDriverResult, error) {
	var drv models.Driver
	if err := r.db.WithContext(ctx).Preload("User").Where("id = ? AND deleted_at IS NULL", driverID).First(&drv).Error; err != nil {
		return nil, err
	}

	driverName := "KAZI Rider"
	if drv.User != nil && drv.User.FullName != "" {
		driverName = drv.User.FullName
	}

	result := &ReleaseDriverResult{
		DriverID:   driverID,
		DriverName: driverName,
		Status:     "online",
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Unassign non-terminal food orders
		// Picked up / on the way -> revert to 'ready' so another rider can deliver
		var pickedUpOrders []uuid.UUID
		if err := tx.Raw(`SELECT id FROM orders WHERE driver_id = ? AND status IN ('picked_up', 'on_the_way')`, driverID).Scan(&pickedUpOrders).Error; err != nil {
			return err
		}
		if len(pickedUpOrders) > 0 {
			if err := tx.Exec(`UPDATE orders SET driver_id = NULL, status = 'ready', updated_at = now() WHERE id IN ?`, pickedUpOrders).Error; err != nil {
				return err
			}
		}

		// Other active food orders -> set driver_id = NULL
		resOrders := tx.Exec(`
			UPDATE orders SET driver_id = NULL, updated_at = now()
			WHERE driver_id = ? AND status NOT IN ('delivered', 'cancelled', 'refunded')
		`, driverID)
		if resOrders.Error != nil {
			return resOrders.Error
		}
		result.UnassignedOrders = int(resOrders.RowsAffected) + len(pickedUpOrders)

		// 2. Unassign non-terminal parcel orders
		resParcels := tx.Exec(`
			UPDATE parcel_orders SET driver_id = NULL, status = 'placed', updated_at = now()
			WHERE driver_id = ? AND status NOT IN ('delivered', 'cancelled')
		`, driverID)
		if resParcels.Error != nil {
			return resParcels.Error
		}
		result.UnassignedParcels = int(resParcels.RowsAffected)

		// 3. Unassign non-terminal ride trips
		resRides := tx.Exec(`
			UPDATE ride_trips SET driver_id = NULL, status = 'cancelled', cancelled_at = now(), cancelled_by = 'admin'
			WHERE driver_id = ? AND status NOT IN ('completed', 'cancelled')
		`, driverID)
		if resRides.Error != nil {
			return resRides.Error
		}
		result.UnassignedRides = int(resRides.RowsAffected)

		// 4. Force driver status = 'online' and ensure is_verified = true
		return tx.Exec(`UPDATE drivers SET status = 'online', is_verified = true, updated_at = now() WHERE id = ?`, driverID).Error
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *adminRepo) UpdateDriverStatus(ctx context.Context, driverID uuid.UUID, status string) (*models.Driver, error) {
	updates := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now().UTC(),
	}
	if status == "online" {
		updates["is_verified"] = true
	}
	res := r.db.WithContext(ctx).Model(&models.Driver{}).
		Where("id = ? AND deleted_at IS NULL", driverID).
		Updates(updates)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	var drv models.Driver
	err := r.db.WithContext(ctx).Preload("User").Preload("City").Preload("Zone").Where("id = ? AND deleted_at IS NULL", driverID).First(&drv).Error
	return &drv, err
}

func (r *adminRepo) GetDriverByID(ctx context.Context, driverID uuid.UUID) (*models.Driver, error) {
	var drv models.Driver
	if err := r.db.WithContext(ctx).
		Preload("User").
		Preload("City").
		Preload("Zone").
		Where("id = ? AND deleted_at IS NULL", driverID).
		First(&drv).Error; err != nil {
		return nil, err
	}
	return &drv, nil
}

func (r *adminRepo) UpdateDriver(ctx context.Context, driverID uuid.UUID, req *AdminUpdateDriverInput) (*models.Driver, error) {
	var drv models.Driver
	if err := r.db.WithContext(ctx).Preload("User").Where("id = ? AND deleted_at IS NULL", driverID).First(&drv).Error; err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	driverUpdates := map[string]interface{}{"updated_at": now}
	userUpdates := map[string]interface{}{}
	appUpdates := map[string]interface{}{}

	if req.FullName != nil && strings.TrimSpace(*req.FullName) != "" {
		fn := strings.TrimSpace(*req.FullName)
		userUpdates["full_name"] = fn
		appUpdates["full_name"] = fn
	}
	if req.Phone != nil && strings.TrimSpace(*req.Phone) != "" {
		targetCC := strings.TrimSpace(drv.CountryCode)
		if req.CountryCode != nil && strings.TrimSpace(*req.CountryCode) != "" {
			targetCC = strings.ToUpper(strings.TrimSpace(*req.CountryCode))
		}
		ph := strings.TrimSpace(*req.Phone)
		if norm, perr := phone.NormalizeE164(ph, targetCC); perr == nil {
			ph = norm
		}
		var dup int64
		if err := r.db.WithContext(ctx).Table("users").
			Where("phone = ? AND id <> ? AND deleted_at IS NULL", ph, drv.UserID).
			Count(&dup).Error; err != nil {
			return nil, err
		}
		if dup > 0 {
			return nil, ErrDuplicatePhone
		}
		userUpdates["phone"] = ph
		appUpdates["phone"] = ph
	}
	if req.Email != nil && strings.TrimSpace(*req.Email) != "" {
		em := strings.ToLower(strings.TrimSpace(*req.Email))
		var dup int64
		if err := r.db.WithContext(ctx).Table("users").
			Where("LOWER(email) = ? AND id <> ? AND deleted_at IS NULL", em, drv.UserID).
			Count(&dup).Error; err != nil {
			return nil, err
		}
		if dup > 0 {
			return nil, ErrDuplicateEmail
		}
		userUpdates["email"] = em
		appUpdates["email"] = em
	}
	if req.AvatarURL != nil {
		av := strings.TrimSpace(*req.AvatarURL)
		if av == "" {
			userUpdates["avatar_url"] = nil
			appUpdates["avatar_url"] = nil
		} else {
			userUpdates["avatar_url"] = av
			appUpdates["avatar_url"] = av
		}
	}
	if req.Address != nil {
		addr := strings.TrimSpace(*req.Address)
		driverUpdates["address"] = addr
		appUpdates["address"] = addr
		if req.BaseZoneName == nil && addr != "" {
			driverUpdates["base_zone_name"] = addr
		}
	}
	if req.Postcode != nil {
		pc := strings.TrimSpace(strings.ToUpper(*req.Postcode))
		driverUpdates["postcode"] = pc
		appUpdates["postcode"] = pc
	}
	if req.CityName != nil {
		cn := strings.TrimSpace(*req.CityName)
		if cn == "" {
			driverUpdates["city_name"] = nil
			appUpdates["city_name"] = nil
		} else {
			driverUpdates["city_name"] = cn
			appUpdates["city_name"] = cn
		}
	}
	if req.Landmark != nil {
		lm := strings.TrimSpace(*req.Landmark)
		if lm == "" {
			driverUpdates["landmark"] = nil
			appUpdates["landmark"] = nil
		} else {
			driverUpdates["landmark"] = lm
			appUpdates["landmark"] = lm
		}
	}
	if req.CountryID != nil && strings.TrimSpace(*req.CountryID) != "" {
		cid, perr := uuid.Parse(strings.TrimSpace(*req.CountryID))
		if perr != nil {
			return nil, errors.New("invalid country_id UUID")
		}
		var cc string
		if err := r.db.WithContext(ctx).Table("countries").Select("code").Where("id = ? AND deleted_at IS NULL", cid).Scan(&cc).Error; err == nil && strings.TrimSpace(cc) != "" {
			cc = strings.ToUpper(strings.TrimSpace(cc))
			driverUpdates["country_id"] = cid
			driverUpdates["country_code"] = cc
			userUpdates["country_code"] = cc
			appUpdates["country_id"] = cid
		}
	} else if req.CountryCode != nil && strings.TrimSpace(*req.CountryCode) != "" {
		cc := strings.ToUpper(strings.TrimSpace(*req.CountryCode))
		driverUpdates["country_code"] = cc
		userUpdates["country_code"] = cc
		var cid uuid.UUID
		if err := r.db.WithContext(ctx).Table("countries").Select("id").Where("UPPER(code) = ? AND deleted_at IS NULL", cc).Scan(&cid).Error; err == nil && cid != uuid.Nil {
			driverUpdates["country_id"] = cid
			appUpdates["country_id"] = cid
		}
	}
	if req.BaseZoneName != nil {
		driverUpdates["base_zone_name"] = strings.TrimSpace(*req.BaseZoneName)
	}
	if req.CityID != nil {
		cstr := strings.TrimSpace(*req.CityID)
		if cstr == "" {
			driverUpdates["city_id"] = nil
		} else if cid, err := uuid.Parse(cstr); err == nil {
			driverUpdates["city_id"] = cid
			appUpdates["city_id"] = cid
		}
	}
	var syncedZoneID *uuid.UUID
	explicitZoneProvided := false
	if req.ZoneID != nil {
		explicitZoneProvided = true
		zstr := strings.TrimSpace(*req.ZoneID)
		if zstr == "" {
			driverUpdates["zone_id"] = nil
		} else if zid, err := uuid.Parse(zstr); err == nil {
			driverUpdates["zone_id"] = zid
			syncedZoneID = &zid
		}
	}
	if req.BaseLat != nil && req.BaseLng != nil {
		driverUpdates["base_lat"] = *req.BaseLat
		driverUpdates["base_lng"] = *req.BaseLng
		driverUpdates["base_zone_set_at"] = now
		driverUpdates["current_location"] = gorm.Expr("ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography", *req.BaseLng, *req.BaseLat)
		driverUpdates["last_location_update"] = now
		appUpdates["base_lat"] = *req.BaseLat
		appUpdates["base_lng"] = *req.BaseLng
		if !explicitZoneProvided {
			if autoZID := resolvePostGISZoneID(ctx, r.db, *req.BaseLat, *req.BaseLng); autoZID != nil {
				driverUpdates["zone_id"] = *autoZID
				syncedZoneID = autoZID
				if drv.HomeZoneID == nil && req.HomeZoneID == nil {
					driverUpdates["home_zone_id"] = *autoZID
				}
			}
		}
	}
	if req.BaseRadiusM != nil && *req.BaseRadiusM > 0 {
		driverUpdates["base_radius_m"] = *req.BaseRadiusM
		appUpdates["base_radius_m"] = *req.BaseRadiusM
	}
	if req.VehicleType != nil && strings.TrimSpace(*req.VehicleType) != "" {
		vt := strings.TrimSpace(*req.VehicleType)
		driverUpdates["vehicle_type"] = vt
		appUpdates["vehicle_type"] = vt
	}
	if req.VehicleNumber != nil {
		vn := strings.TrimSpace(*req.VehicleNumber)
		if vn != "" {
			var dup int64
			if err := r.db.WithContext(ctx).Table("drivers").
				Where("LOWER(TRIM(vehicle_number)) = LOWER(?) AND id <> ? AND deleted_at IS NULL", vn, driverID).
				Count(&dup).Error; err != nil {
				return nil, err
			}
			if dup > 0 {
				return nil, ErrDuplicateVehicle
			}
		}
		driverUpdates["vehicle_number"] = vn
		appUpdates["vehicle_number"] = vn
	}
	if req.VehicleBrand != nil {
		v := strings.TrimSpace(*req.VehicleBrand)
		if v == "" {
			driverUpdates["vehicle_brand"] = nil
			appUpdates["vehicle_brand"] = nil
		} else {
			driverUpdates["vehicle_brand"] = v
			appUpdates["vehicle_brand"] = v
		}
	}
	if req.VehicleModel != nil {
		v := strings.TrimSpace(*req.VehicleModel)
		if v == "" {
			driverUpdates["vehicle_model"] = nil
			appUpdates["vehicle_model"] = nil
		} else {
			driverUpdates["vehicle_model"] = v
			appUpdates["vehicle_model"] = v
		}
	}
	if req.VehicleColor != nil {
		v := strings.TrimSpace(*req.VehicleColor)
		if v == "" {
			driverUpdates["vehicle_color"] = nil
			appUpdates["vehicle_color"] = nil
		} else {
			driverUpdates["vehicle_color"] = v
			appUpdates["vehicle_color"] = v
		}
	}
	if req.LicenseNumber != nil {
		ln := strings.TrimSpace(*req.LicenseNumber)
		if ln != "" {
			var dup int64
			if err := r.db.WithContext(ctx).Table("drivers").
				Where("LOWER(TRIM(license_number)) = LOWER(?) AND id <> ? AND deleted_at IS NULL", ln, driverID).
				Count(&dup).Error; err != nil {
				return nil, err
			}
			if dup > 0 {
				return nil, ErrDuplicateLicense
			}
		}
		driverUpdates["license_number"] = ln
		appUpdates["license_number"] = ln
	}
	if req.LicenseExpiry != nil {
		le := strings.TrimSpace(*req.LicenseExpiry)
		if le == "" {
			driverUpdates["license_expiry"] = nil
			appUpdates["license_expiry"] = nil
		} else if parsed, perr := time.Parse("2006-01-02", le); perr == nil {
			driverUpdates["license_expiry"] = parsed
			appUpdates["license_expiry"] = parsed
		} else {
			return nil, errors.New("invalid license_expiry format: use YYYY-MM-DD")
		}
	}
	if req.NIDNumber != nil {
		nid := strings.TrimSpace(*req.NIDNumber)
		if nid != "" {
			var dup int64
			if err := r.db.WithContext(ctx).Table("drivers").
				Where("LOWER(TRIM(nid_number)) = LOWER(?) AND id <> ? AND deleted_at IS NULL", nid, driverID).
				Count(&dup).Error; err != nil {
				return nil, err
			}
			if dup > 0 {
				return nil, ErrDuplicateNID
			}
		}
		driverUpdates["nid_number"] = nid
		appUpdates["nid_number"] = nid
	}
	if req.NIDVerified != nil {
		driverUpdates["nid_verified"] = *req.NIDVerified
		appUpdates["nid_verified"] = *req.NIDVerified
	}
	sosName := req.SOSContactName
	if sosName == nil {
		sosName = req.EmergencyName
	}
	if sosName != nil {
		v := strings.TrimSpace(*sosName)
		if v == "" {
			driverUpdates["sos_contact_name"] = nil
			appUpdates["sos_contact_name"] = nil
		} else {
			driverUpdates["sos_contact_name"] = v
			appUpdates["sos_contact_name"] = v
		}
	}
	sosPhone := req.SOSContactPhone
	if sosPhone == nil {
		sosPhone = req.EmergencyPhone
	}
	if sosPhone != nil {
		v := strings.TrimSpace(*sosPhone)
		if v == "" {
			driverUpdates["sos_contact_phone"] = nil
			appUpdates["sos_contact_phone"] = nil
		} else {
			driverUpdates["sos_contact_phone"] = v
			appUpdates["sos_contact_phone"] = v
		}
	}
	if req.BankAccount != nil {
		if raw, merr := json.Marshal(req.BankAccount); merr == nil {
			driverUpdates["bank_account"] = gorm.Expr("?::jsonb", string(raw))
			appUpdates["bank_account"] = gorm.Expr("?::jsonb", string(raw))
		}
	}
	if req.Documents != nil {
		mergedDocs := mergeDriverDocuments(drv.Documents, req.Documents)
		if raw, merr := json.Marshal(mergedDocs); merr == nil {
			driverUpdates["documents"] = gorm.Expr("?::jsonb", string(raw))
		}
		syncDocsToAppUpdates(req.Documents, appUpdates)
	}
	if req.MaxConcurrentOrders != nil && *req.MaxConcurrentOrders > 0 {
		driverUpdates["max_concurrent_orders"] = *req.MaxConcurrentOrders
	}
	if req.LocationMode != nil && strings.TrimSpace(*req.LocationMode) != "" {
		driverUpdates["location_mode"] = strings.TrimSpace(*req.LocationMode)
	}
	if req.Status != nil && *req.Status != "" {
		driverUpdates["status"] = *req.Status
		if *req.Status == "online" {
			driverUpdates["is_verified"] = true
		}
	}
	if req.IsVerified != nil {
		driverUpdates["is_verified"] = *req.IsVerified
	}
	if req.FleetType != nil && strings.TrimSpace(*req.FleetType) != "" {
		ft := strings.ToLower(strings.TrimSpace(*req.FleetType))
		if ft != logistics.FleetTypeMerchantOwn && ft != logistics.FleetTypeKaziSystem && ft != logistics.FleetTypeThirdParty {
			return nil, errors.New("invalid fleet_type: must be merchant_own, kazi_system, or third_party")
		}
		driverUpdates["fleet_type"] = ft
	}
	if req.MerchantID != nil {
		mstr := strings.TrimSpace(*req.MerchantID)
		if mstr == "" {
			driverUpdates["merchant_id"] = nil
		} else if mid, err := uuid.Parse(mstr); err == nil {
			driverUpdates["merchant_id"] = mid
		} else {
			return nil, errors.New("invalid merchant_id UUID")
		}
	}
	if req.MaxWeightKg != nil {
		if *req.MaxWeightKg <= 0 {
			return nil, errors.New("max_weight_kg must be greater than 0")
		}
		driverUpdates["max_weight_kg"] = *req.MaxWeightKg
	}
	if req.HomeZoneID != nil {
		hzstr := strings.TrimSpace(*req.HomeZoneID)
		if hzstr == "" {
			driverUpdates["home_zone_id"] = nil
		} else if hzid, err := uuid.Parse(hzstr); err == nil {
			driverUpdates["home_zone_id"] = hzid
		} else {
			return nil, errors.New("invalid home_zone_id UUID")
		}
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Driver{}).Where("id = ? AND deleted_at IS NULL", driverID).Updates(driverUpdates).Error; err != nil {
			return err
		}
		if syncedZoneID != nil {
			syncDriverPrimaryZone(tx, driverID, *syncedZoneID)
		}
		if len(userUpdates) > 0 && drv.UserID != uuid.Nil {
			userUpdates["updated_at"] = now
			if err := tx.Table("users").Where("id = ?", drv.UserID).Updates(userUpdates).Error; err != nil {
				return err
			}
		}
		if len(appUpdates) > 0 && drv.UserID != uuid.Nil {
			appUpdates["updated_at"] = now
			_ = tx.Table("driver_onboarding_applications").Where("user_id = ?", drv.UserID).Updates(appUpdates).Error
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	var updated models.Driver
	if err := r.db.WithContext(ctx).Preload("User").Preload("City").Preload("Zone").Where("id = ?", driverID).First(&updated).Error; err != nil {
		return nil, err
	}
	return &updated, nil
}

// DeleteDriver soft-deletes a rider account (deleted_at, like DeleteStore for merchants) and
// unassigns any active work first, the same way ReleaseDriver does, so an order/ride/parcel never
// gets stuck pointing at a driver who can no longer act on it. Returns the rider's display name.
func (r *adminRepo) DeleteDriver(ctx context.Context, driverID uuid.UUID) (string, error) {
	var drv models.Driver
	if err := r.db.WithContext(ctx).Preload("User").Where("id = ? AND deleted_at IS NULL", driverID).First(&drv).Error; err != nil {
		return "", err
	}
	name := "Rider"
	if drv.User != nil && drv.User.FullName != "" {
		name = drv.User.FullName
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var pickedUpOrders []uuid.UUID
		if err := tx.Raw(`SELECT id FROM orders WHERE driver_id = ? AND status IN ('picked_up', 'on_the_way')`, driverID).Scan(&pickedUpOrders).Error; err != nil {
			return err
		}
		if len(pickedUpOrders) > 0 {
			if err := tx.Exec(`UPDATE orders SET driver_id = NULL, status = 'ready', updated_at = now() WHERE id IN ?`, pickedUpOrders).Error; err != nil {
				return err
			}
		}
		if err := tx.Exec(`
			UPDATE orders SET driver_id = NULL, updated_at = now()
			WHERE driver_id = ? AND status NOT IN ('delivered', 'cancelled', 'refunded')
		`, driverID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
			UPDATE parcel_orders SET driver_id = NULL, status = 'placed', updated_at = now()
			WHERE driver_id = ? AND status NOT IN ('delivered', 'cancelled')
		`, driverID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
			UPDATE ride_trips SET driver_id = NULL, status = 'cancelled', cancelled_at = now(), cancelled_by = 'admin'
			WHERE driver_id = ? AND status NOT IN ('completed', 'cancelled')
		`, driverID).Error; err != nil {
			return err
		}
		res := tx.Exec(`UPDATE drivers SET deleted_at = now(), status = 'offline', updated_at = now() WHERE id = ? AND deleted_at IS NULL`, driverID)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return name, nil
}

func (r *adminRepo) GetCustomers(ctx context.Context) ([]models.User, error) {
	var users []models.User
	err := r.db.WithContext(ctx).Where("role = ?", "customer").Order("created_at DESC").Find(&users).Error
	return users, err
}

// GetDB exposes the underlying gorm.DB for handlers that need raw SQL (admin user management).
func (r *adminRepo) GetDB() *gorm.DB { return r.db }
