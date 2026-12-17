// service.go defines the RestaurantService interface and handles store CRUD, menus, products, favorites, and categories.
package restaurant

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/catalogspell"
	"github.com/kazi/delivery-platform/internal/shared/reelsync"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"github.com/kazi/delivery-platform/internal/search"
	"github.com/kazi/delivery-platform/internal/shared/geozone"
	"github.com/kazi/delivery-platform/internal/shared/tablebooking"
	"github.com/kazi/delivery-platform/internal/shared/localize"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// ImageSearchResponse is returned by the AI image search endpoint.
type ImageSearchResponse struct {
	DetectedFoods []string             `json:"detected_foods"`
	DetectedItems []string             `json:"detected_items,omitempty"`
	QueryUsed     string               `json:"query_used"`
	Products      *search.SearchResult `json:"products"`
	Merchants     *search.SearchResult `json:"merchants"`
	IsFallback    bool                 `json:"is_fallback"`
}

type RestaurantService interface {
	GetRestaurants(ctx context.Context, zoneID *uuid.UUID, businessType *string, limit, offset int) ([]models.Merchant, error)
	GetNearbyRestaurants(ctx context.Context, lat, lng float64, radiusKm float64, businessType *string, limit int) ([]NearbyMerchant, error)
	GetRestaurantByID(ctx context.Context, id uuid.UUID) (*models.Merchant, error)
	GetRestaurantBySlug(ctx context.Context, slug string) (*models.Merchant, error)
	GetRestaurantMenu(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error)
	GetMerchantMenuAll(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error)
	CreateRestaurant(ctx context.Context, ownerID uuid.UUID, req *CreateRestaurantRequest) (*models.Merchant, error)
	UpdateRestaurant(ctx context.Context, id uuid.UUID, req *UpdateRestaurantRequest) (*models.Merchant, error)
	// UpdateRestaurantAsAdmin is UpdateRestaurant that also honours admin-only fields (is_featured).
	UpdateRestaurantAsAdmin(ctx context.Context, id uuid.UUID, req *UpdateRestaurantRequest) (*models.Merchant, error)
	RequestCODChange(ctx context.Context, userID uuid.UUID, req *CODRequestInput) (*models.Merchant, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) error
	// UpdateStatusIf sets the status only while the CURRENT status is one of from (atomic guard
	// against a concurrent admin suspend). It reports whether a row was changed.
	UpdateStatusIf(ctx context.Context, id uuid.UUID, status string, from []string) (bool, error)
	UpdateBusy(ctx context.Context, id uuid.UUID, isBusy bool, pauseMinutes *int, pauseUntilEOD bool) (*time.Time, error)
	CreateProduct(ctx context.Context, req *CreateProductRequest) (*models.Product, error)
	UpdateProduct(ctx context.Context, merchantID, productID uuid.UUID, req *UpdateProductRequest) (*models.Product, error)
	DeleteProduct(ctx context.Context, merchantID, productID uuid.UUID) error
	UpdateItemAvailability(ctx context.Context, merchantID, productID uuid.UUID, isAvailable bool) error
	ToggleFavorite(ctx context.Context, userID, merchantID uuid.UUID, add bool) error
	GetFavorites(ctx context.Context, userID uuid.UUID) ([]models.Merchant, error)
	GetMerchantCategories(ctx context.Context) ([]models.MerchantCategory, error)
	GetMerchantsByCategory(ctx context.Context, categoryID uuid.UUID, limit, offset int) ([]models.Merchant, error)
	SearchMerchants(ctx context.Context, query string, limit, offset int, coords ...float64) (*search.SearchResult, error)
	SearchProducts(ctx context.Context, query string, merchantID *uuid.UUID, limit, offset int, coords ...float64) (*search.SearchResult, error)
	SearchByImage(ctx context.Context, imageBase64, mimeType, geminiKey string, coords ...float64) (*ImageSearchResponse, error)
	TranscribeVoice(ctx context.Context, audioBase64, mimeType, lang, geminiKey string) (string, error)
	GetMyRestaurant(ctx context.Context, userID uuid.UUID) (*models.Merchant, error)
	// ResolveMerchantAccess returns the store the user owns or is active staff of (nil if none).
	ResolveMerchantAccess(ctx context.Context, userID uuid.UUID) (*MerchantAccess, error)
	// IsActiveStaff reports whether userID is an active staff member of merchantID.
	IsActiveStaff(ctx context.Context, merchantID, userID uuid.UUID) bool
	// GetTodaySummary returns the Asia/Dhaka "today" earnings/orders card.
	GetTodaySummary(ctx context.Context, merchantID uuid.UUID) (*TodaySummary, error)

	// Onboarding
	CheckMerchantAvailability(ctx context.Context, userID uuid.UUID, phone, tradeLicense, nid string) (*MerchantAvailabilityResponse, error)
	SubmitMerchantOnboarding(ctx context.Context, userID uuid.UUID, req *SubmitMerchantOnboardingRequest) (*models.MerchantOnboardingApplication, error)
	UpdateMerchantOnboarding(ctx context.Context, userID uuid.UUID, req *SubmitMerchantOnboardingRequest) (*models.MerchantOnboardingApplication, error)
	UploadMerchantDoc(ctx context.Context, userID uuid.UUID, req *UploadMerchantDocRequest) error
	SubmitMerchantOnboardingForReview(ctx context.Context, userID uuid.UUID) (*models.MerchantOnboardingApplication, error)
	GetMyOnboardingStatus(ctx context.Context, userID uuid.UUID) (*models.MerchantOnboardingApplication, error)
	GetMyOnboardingAuditLogs(ctx context.Context, userID uuid.UUID) ([]models.OnboardingAuditLog, error)
	ReviewMerchantOnboarding(ctx context.Context, reviewerID uuid.UUID, req *ReviewMerchantOnboardingRequest) error
	SetNotificationService(notifSvc notification.NotificationService)
	SetStorageBaseURL(base string)
	SetReferralService(r ReferralQualifier)

	// Analytics
	GetMerchantAnalytics(ctx context.Context, merchantID uuid.UUID, days int) (*AnalyticsSummary, error)
	GetMerchantTopItems(ctx context.Context, merchantID uuid.UUID, days, limit int) ([]TopSellingItem, error)
	GetMerchantRevenueChart(ctx context.Context, merchantID uuid.UUID, days int) ([]RevenueChartPoint, error)
	GetMerchantPeakHours(ctx context.Context, merchantID uuid.UUID, days int) ([]PeakHourData, error)

	// Payouts
	RequestPayout(ctx context.Context, merchantID uuid.UUID, req *RequestPayoutRequest) (*models.MerchantPayout, error)
	CancelPayout(ctx context.Context, merchantID, payoutID uuid.UUID) error
	GetMerchantPayoutSummary(ctx context.Context, merchantID uuid.UUID) (*PayoutSummary, error)
	GetMerchantStatement(ctx context.Context, merchantID uuid.UUID, from, to time.Time) (*finance.MerchantStatement, error)
	GetMerchantPayoutHistory(ctx context.Context, merchantID uuid.UUID, statusFilter string, limit int) ([]models.MerchantPayout, error)
	GetMerchantCommissionHistory(ctx context.Context, merchantID uuid.UUID, limit int) ([]MerchantCommissionEntry, error)
	GetPayoutAccounts(ctx context.Context, merchantID uuid.UUID) (*MerchantPayoutAccount, error)
	UpdatePayoutAccounts(ctx context.Context, merchantID uuid.UUID, req *MerchantPayoutAccount) (*MerchantPayoutAccount, error)

	// Inventory
	UpdateStock(ctx context.Context, merchantID uuid.UUID, req *UpdateStockRequest) (*UpdateStockResponse, error)
	GetStockAlerts(ctx context.Context, merchantID uuid.UUID) ([]StockAlert, error)
	GetStockLogs(ctx context.Context, merchantID, productID uuid.UUID, limit int) ([]models.MerchantStockLog, error)
	GetInventoryItems(ctx context.Context, merchantID uuid.UUID) (*InventoryOverviewResponse, error)
	UpdateLowStockThreshold(ctx context.Context, merchantID uuid.UUID, threshold int) error

	// KDS
	GetKDSOrders(ctx context.Context, merchantID uuid.UUID) ([]KDSOrder, error)
	UpdateOrderPrepTime(ctx context.Context, merchantID, orderID uuid.UUID, prepMin int) error

	// Staff
	AddStaff(ctx context.Context, actor *MerchantAccess, actorUserID uuid.UUID, req *AddStaffRequest) (*models.MerchantStaff, string, error)
	GetStaff(ctx context.Context, merchantID uuid.UUID) ([]models.MerchantStaff, error)
	GetStaffByID(ctx context.Context, merchantID, staffID uuid.UUID) (*models.MerchantStaff, error)
	UpdateStaffMember(ctx context.Context, actor *MerchantAccess, staffID uuid.UUID, req *UpdateStaffRequest) error
	RemoveStaff(ctx context.Context, actor *MerchantAccess, staffID uuid.UUID) error
	AcceptStaffInvite(ctx context.Context, userID uuid.UUID, token string) (*models.MerchantStaff, error)

	// Promotions
	CreatePromotion(ctx context.Context, merchantID uuid.UUID, req *CreatePromotionRequest) (*models.MerchantPromotion, error)
	GetPromotions(ctx context.Context, merchantID uuid.UUID) ([]models.MerchantPromotion, error)
	GetPromotion(ctx context.Context, merchantID, promoID uuid.UUID) (*models.MerchantPromotion, error)
	UpdatePromotion(ctx context.Context, merchantID, promoID uuid.UUID, req *CreatePromotionRequest) (*models.MerchantPromotion, error)
	TogglePromotion(ctx context.Context, promoID uuid.UUID, active bool) error
	DeletePromotion(ctx context.Context, promoID uuid.UUID) error

	// Reviews
	GetMerchantReviews(ctx context.Context, merchantID uuid.UUID, limit, offset int) ([]ReviewWithResponse, error)
	RespondToReview(ctx context.Context, merchantID, reviewID uuid.UUID, text string) error

	// Categories
	CreateMerchantCategory(ctx context.Context, merchantID uuid.UUID, req *CreateCategoryRequest) (*models.ProductCategory, error)
	UpdateMerchantCategory(ctx context.Context, merchantID, catID uuid.UUID, req *UpdateCategoryRequest) error
	DeleteMerchantCategory(ctx context.Context, merchantID, catID uuid.UUID) error
	GetCategoryTree(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error)

	// Store hours & settings
	UpdateStoreHours(ctx context.Context, merchantID uuid.UUID, req *UpdateStoreHoursRequest) error
	UpdateMerchantSettings(ctx context.Context, merchantID uuid.UUID, settings map[string]interface{}) error

	GetDB() *gorm.DB
}

type restaurantService struct {
	repo         RestaurantRepository
	db           *gorm.DB
	rdb          *redis.Client
	searchClient *search.SearchClient
	notifSvc     notification.NotificationService
	// storageBase is STORAGE_PUBLIC_URL: onboarding documents must live under it.
	storageBase string
	// referral resolves pending referrals once a merchant onboarding application is approved.
	// Optional: nil in contexts that don't wire it.
	referral ReferralQualifier
}

// ReferralQualifier is the minimal surface restaurantService needs from the referral module
// (resolve a pending referral once a merchant application is approved) — kept narrow so restaurant
// doesn't depend on the full referral.ReferralService.
type ReferralQualifier interface {
	QualifyReferral(ctx context.Context, refereeUserID uuid.UUID, resolvedRole string) error
}

func (s *restaurantService) SetStorageBaseURL(base string) {
	s.storageBase = base
}

func (s *restaurantService) SetReferralService(r ReferralQualifier) {
	s.referral = r
}

func (s *restaurantService) SetNotificationService(notifSvc notification.NotificationService) {
	s.notifSvc = notifSvc
}

func NewRestaurantService(repo RestaurantRepository, db *gorm.DB, rdb *redis.Client, searchClient *search.SearchClient) RestaurantService {
	EnsureCatalogTreeAndCuisineSchema(db)
	EnsureDiscoverySchema(db)
	EnsureFeatureFlagsSchema(db)
	EnsureBusinessTypesSchema(db)
	EnsureCategoryTreeSchema(db)
	EnsureChangeRequestSchema(db)
	EnsureProductOriginSchema(db)
	return &restaurantService{repo: repo, db: db, rdb: rdb, searchClient: searchClient}
}

func (s *restaurantService) GetRestaurants(ctx context.Context, zoneID *uuid.UUID, businessType *string, limit, offset int) ([]models.Merchant, error) {
	return s.repo.FindAll(ctx, zoneID, businessType, limit, offset)
}

func haversineKm(lat1, lng1, lat2, lng2 float64) float64 {
	const R = 6371.0 // Earth radius in km
	dLat := (lat2 - lat1) * (math.Pi / 180.0)
	dLng := (lng2 - lng1) * (math.Pi / 180.0)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*(math.Pi/180.0))*math.Cos(lat2*(math.Pi/180.0))*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return math.Round(R*c*10) / 10.0
}

func (s *restaurantService) GetNearbyRestaurants(ctx context.Context, lat, lng float64, radiusKm float64, businessType *string, limit int) ([]NearbyMerchant, error) {
	bt := "all"
	if businessType != nil && *businessType != "" {
		bt = *businessType
	}
	countryKey := "any"
	if cid := resolveCountryIDFromCtx(ctx); cid != nil {
		countryKey = cid.String()
	}
	cacheKey := fmt.Sprintf("rest:nearby:%s:%.3f:%.3f:%.0f:%s:%d", countryKey, lat, lng, radiusKm, bt, limit)
	if s.rdb != nil {
		if raw, err := s.rdb.Get(ctx, cacheKey).Bytes(); err == nil && len(raw) > 0 {
			var cached []NearbyMerchant
			if json.Unmarshal(raw, &cached) == nil {
				// Recalculate distance and re-sort based on caller's exact coordinates
				for i := range cached {
					if cached[i].Location.Lat != 0 || cached[i].Location.Lng != 0 {
						cached[i].DistanceKm = haversineKm(lat, lng, cached[i].Location.Lat, cached[i].Location.Lng)
					}
				}
				sort.Slice(cached, func(i, j int) bool {
					return cached[i].DistanceKm < cached[j].DistanceKm
				})
				return cached, nil
			}
		}
	}

	res, err := s.repo.FindNear(ctx, lat, lng, radiusKm, businessType, limit)
	if err != nil {
		return nil, err
	}
	if s.rdb != nil && len(res) > 0 {
		if raw, mErr := json.Marshal(res); mErr == nil {
			_ = s.rdb.Set(ctx, cacheKey, raw, 60*time.Second).Err()
		}
	}
	return res, nil
}

func (s *restaurantService) GetRestaurantByID(ctx context.Context, id uuid.UUID) (*models.Merchant, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *restaurantService) GetRestaurantBySlug(ctx context.Context, slug string) (*models.Merchant, error) {
	return s.repo.FindBySlug(ctx, slug)
}

func (s *restaurantService) GetMyRestaurant(ctx context.Context, userID uuid.UUID) (*models.Merchant, error) {
	if mid, ok := middleware.GetManagedMerchantID(ctx); ok {
		return s.GetRestaurantByID(ctx, mid)
	}
	m, err := s.repo.FindByUserID(ctx, userID)
	if err == nil && m != nil {
		return m, nil
	}
	access, aerr := s.ResolveMerchantAccess(ctx, userID)
	if aerr == nil && access != nil {
		if staffRest, sErr := s.GetRestaurantByID(ctx, access.MerchantID); sErr == nil && staffRest != nil {
			return staffRest, nil
		}
	}
	return m, err
}

func (s *restaurantService) GetRestaurantMenu(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error) {
	categories, err := s.loadMenuCached(ctx, merchantID)
	if err != nil {
		return nil, err
	}
	if !productSettingBool(ctx, s.db, "show_out_of_stock", false) {
		for i := range categories {
			available := make([]models.Product, 0, len(categories[i].Products))
			for _, p := range categories[i].Products {
				if p.IsAvailable {
					available = append(available, p)
				}
			}
			categories[i].Products = available
		}
	}
	return categories, nil
}

// loadMenuCached returns the full active menu (including temporarily unavailable
// items); availability filtering happens per-request so the admin
// "show_out_of_stock" setting takes effect immediately despite the cache.
func (s *restaurantService) loadMenuCached(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error) {
	cacheKey := fmt.Sprintf("rest:menu:%s", merchantID.String())

	if s.rdb != nil {
		cachedData, err := s.rdb.Get(ctx, cacheKey).Result()
		if err == nil && cachedData != "" {
			var categories []models.ProductCategory
			if json.Unmarshal([]byte(cachedData), &categories) == nil {
				return categories, nil
			}
		}
	}

	categories, err := s.repo.GetMenuWithItems(ctx, merchantID)
	if err != nil {
		return nil, err
	}

	if s.rdb != nil && len(categories) > 0 {
		jsonData, err := json.Marshal(categories)
		if err == nil {
			_ = s.rdb.Set(ctx, cacheKey, string(jsonData), 1*time.Hour).Err()
		}
	}

	return categories, nil
}

func (s *restaurantService) GetMerchantMenuAll(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error) {
	return s.repo.GetMerchantMenuAll(ctx, merchantID)
}

func (s *restaurantService) CreateRestaurant(ctx context.Context, ownerID uuid.UUID, req *CreateRestaurantRequest) (*models.Merchant, error) {
	slug := generateSlug(req.Name)

	businessType := req.BusinessType
	if businessType == "" {
		businessType = StoreTypeRestaurant
	}

	commission := req.CommissionRate
	if commission <= 0 {
		commission = 20.00
	}

	merchant := &models.Merchant{
		UserID:         ownerID,
		BusinessName:   req.Name,
		Slug:           slug,
		CommissionRate: commission,
		Location:       models.GeoPoint{Lat: req.Latitude, Lng: req.Longitude},
		Status:         StoreStatusPending,
		RatingAvg:      5.0,
		RatingCount:    0,
	}
	if req.BusinessType != "" {
		merchant.BusinessType = &req.BusinessType
	}
	if req.Description != "" {
		merchant.Description = &req.Description
	}
	if req.CoverImageURL != "" {
		merchant.CoverImageURL = &req.CoverImageURL
	}
	if req.LogoURL != "" {
		merchant.LogoURL = &req.LogoURL
	}
	if req.FullAddress != "" {
		merchant.FullAddress = &req.FullAddress
	}
	if req.ZoneID != uuid.Nil {
		merchant.ZoneID = &req.ZoneID
	} else if geozone.IsValidCoord(req.Latitude, req.Longitude) {
		if resolved, zErr := geozone.ResolveZoneForPoint(ctx, s.db, merchant.CountryID, req.Latitude, req.Longitude); zErr == nil && resolved != nil {
			merchant.ZoneID = resolved
		}
	}
	if req.AvgPrepTime > 0 {
		merchant.PrepTimeAvg = &req.AvgPrepTime
	}
	if req.MinOrderAmount > 0 {
		if !restoFixValidBDT(req.MinOrderAmount) {
			return nil, restoFixUserErrCode(http.StatusBadRequest, "invalid_min_order",
				"Minimum order amount is not valid")
		}
		cfg, _ := json.Marshal(restoFixMinOrderConfig(req.MinOrderAmount))
		merchant.Config = models.JSON(cfg)
	}

	if err := s.repo.Create(ctx, merchant); err != nil {
		return nil, fmt.Errorf("failed to create restaurant: %w", err)
	}

	s.indexMerchant(merchant)
	return merchant, nil
}

// restoFixMinOrderConfig is the config JSON fragment for a minimum order amount: the canonical
// paisa value plus the BDT figure the merchant settings screen displays.
func restoFixMinOrderConfig(bdt float64) map[string]interface{} {
	return map[string]interface{}{
		"min_order_paisa":  restoFixToPaisa(bdt),
		"min_order_amount": restoFixPaisaToBDT(restoFixToPaisa(bdt)),
	}
}

// restoFixTrimmed returns the trimmed value of an optional string, or nil.
func restoFixTrimmed(p *string) *string {
	if p == nil {
		return nil
	}
	v := strings.TrimSpace(*p)
	return &v
}

// restoFixNullable maps a cleared ("") text value to SQL NULL, otherwise the string itself.
func restoFixNullable(v string) interface{} {
	if v == "" {
		return nil
	}
	return v
}

func restoFixBadField(code, msg string) error {
	return restoFixUserErrCode(http.StatusBadRequest, code, msg)
}

// restoFixBuildUpdates validates req and turns it into a column->value map. Only fields the
// client actually sent are included, so every other column (notably status) is left alone.
// allowFeatured is false for non-admins (the handler also rejects them up front).
func restoFixBuildUpdates(req *UpdateRestaurantRequest, allowFeatured bool) (map[string]interface{}, error) {
	u := make(map[string]interface{})

	if name := restoFixTrimmed(req.Name); name != nil {
		if len(*name) < 2 || len(*name) > 200 {
			return nil, restoFixBadField("invalid_name", "Store name must be 2-200 characters")
		}
		u["business_name"] = *name
	}
	if d := restoFixTrimmed(req.Description); d != nil {
		if len(*d) > 5000 {
			return nil, restoFixBadField("invalid_description", "Description is too long")
		}
		u["description"] = restoFixNullable(*d)
	}
	cover := restoFixTrimmed(req.CoverImageURL)
	if cover == nil {
		cover = restoFixTrimmed(req.BannerURL)
	}
	if cover != nil {
		if len(*cover) > 500 {
			return nil, restoFixBadField("invalid_image_url", "Image URL is too long")
		}
		u["cover_image_url"] = restoFixNullable(*cover)
	}
	if logo := restoFixTrimmed(req.LogoURL); logo != nil {
		if len(*logo) > 500 {
			return nil, restoFixBadField("invalid_image_url", "Image URL is too long")
		}
		u["logo_url"] = restoFixNullable(*logo)
	}
	if phone := restoFixTrimmed(req.Phone); phone != nil {
		if *phone == "" {
			u["phone"] = nil
		} else {
			norm := normalizeBDPhone(*phone)
			if isValidBDMobile(norm) {
				u["phone"] = "+88" + norm
			} else if intl, ok := normalizeInternationalPhone(*phone); ok {
				u["phone"] = intl
			} else {
				return nil, restoFixBadField("invalid_phone", "Enter a valid mobile number")
			}
		}
	}
	if email := restoFixTrimmed(req.Email); email != nil {
		if *email == "" {
			u["email"] = nil
		} else {
			if len(*email) > 255 || !strings.Contains(*email, "@") {
				return nil, restoFixBadField("invalid_email", "Enter a valid email address")
			}
			u["email"] = strings.ToLower(*email)
		}
	}
	if owner := restoFixTrimmed(req.OwnerName); owner != nil {
		if len(*owner) > 120 {
			return nil, restoFixBadField("invalid_owner_name", "Owner name is too long")
		}
		u["owner_name"] = restoFixNullable(*owner)
	}
	if taxID := restoFixTrimmed(req.TaxID); taxID != nil {
		if len(*taxID) > 100 {
			return nil, restoFixBadField("invalid_tax_id", "Tax/VAT ID is too long")
		}
		u["tax_id"] = restoFixNullable(*taxID)
	}
	if addr := restoFixTrimmed(req.FullAddress); addr != nil {
		if len(*addr) > 1000 {
			return nil, restoFixBadField("invalid_address", "Address is too long")
		}
		u["full_address"] = restoFixNullable(*addr)
	}
	if pc := restoFixTrimmed(req.Postcode); pc != nil {
		if len(*pc) > 32 {
			return nil, restoFixBadField("invalid_postcode", "Postcode is too long")
		}
		u["postcode"] = restoFixNullable(strings.ToUpper(*pc))
	}
	if cn := restoFixTrimmed(req.CityName); cn != nil {
		if len(*cn) > 100 {
			return nil, restoFixBadField("invalid_city", "City name is too long")
		}
		u["city_name"] = restoFixNullable(*cn)
	}
	if req.Latitude != nil && req.Longitude != nil {
		lat := math.Round(*req.Latitude*1e6) / 1e6
		lng := math.Round(*req.Longitude*1e6) / 1e6
		if math.IsNaN(lat) || math.IsInf(lat, 0) || math.IsNaN(lng) || math.IsInf(lng, 0) ||
			lat < -90.0 || lat > 90.0 || lng < -180.0 || lng > 180.0 {
			return nil, restoFixBadField("invalid_coordinates", "Coordinates must be valid geographical coordinates (lat -90 to 90, lng -180 to 180)")
		}
		u["location"] = gorm.Expr(`ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography`, lng, lat)
		u["config"] = gorm.Expr(`COALESCE(config, '{}'::jsonb) || '{"needs_location": false}'::jsonb`)
	}
	if req.AvgPrepTime != nil {
		switch {
		case *req.AvgPrepTime == 0:
			u["prep_time_avg"] = nil
		case *req.AvgPrepTime < 0 || *req.AvgPrepTime > 600:
			return nil, restoFixBadField("invalid_prep_time", "Prep time must be between 1 and 600 minutes")
		default:
			u["prep_time_avg"] = *req.AvgPrepTime
		}
	}
	if req.AvgPrepTimeMins != nil {
		switch {
		case *req.AvgPrepTimeMins == 0:
			u["avg_prep_time_mins"] = nil
		case *req.AvgPrepTimeMins < 0 || *req.AvgPrepTimeMins > 600:
			return nil, restoFixBadField("invalid_prep_time", "Prep time must be between 1 and 600 minutes")
		default:
			u["avg_prep_time_mins"] = *req.AvgPrepTimeMins
		}
	}
	if req.CustomerDeliveryTimeMins != nil {
		switch {
		case *req.CustomerDeliveryTimeMins == 0:
			u["customer_delivery_time_mins"] = nil
		case *req.CustomerDeliveryTimeMins < 0 || *req.CustomerDeliveryTimeMins > 600:
			return nil, restoFixBadField("invalid_delivery_time", "Delivery time must be between 1 and 600 minutes")
		default:
			u["customer_delivery_time_mins"] = *req.CustomerDeliveryTimeMins
		}
	}
	if req.FreeDeliveryRadius != nil {
		if *req.FreeDeliveryRadius < 0 || *req.FreeDeliveryRadius > 1000 {
			return nil, restoFixBadField("invalid_free_delivery_radius", "Free delivery radius must be between 0 and 1000")
		}
		u["free_delivery_radius"] = *req.FreeDeliveryRadius
	}
	if req.FreeDeliveryMinOrder != nil {
		if *req.FreeDeliveryMinOrder < 0 {
			return nil, restoFixBadField("invalid_free_delivery_min_order", "Free delivery minimum order cannot be negative")
		}
		u["free_delivery_min_order"] = *req.FreeDeliveryMinOrder
	}
	if req.ExtraPerMileCharge != nil {
		if *req.ExtraPerMileCharge < 0 {
			return nil, restoFixBadField("invalid_extra_per_mile_charge", "Extra per-mile charge cannot be negative")
		}
		u["extra_per_mile_charge"] = *req.ExtraPerMileCharge
	}
	if req.MaxDeliveryRadius != nil {
		switch {
		case *req.MaxDeliveryRadius == 0:
			u["max_delivery_radius"] = nil
		case *req.MaxDeliveryRadius < 0 || *req.MaxDeliveryRadius > 1000:
			return nil, restoFixBadField("invalid_max_delivery_radius", "Maximum delivery radius must be between 0 and 1000")
		default:
			u["max_delivery_radius"] = *req.MaxDeliveryRadius
		}
	}
	if req.VATRateOverride.Set {
		if v := req.VATRateOverride.Value; v != nil {
			if *v < 0 || *v > 100 {
				return nil, restoFixBadField("invalid_vat_rate", "VAT rate must be between 0 and 100")
			}
			u["vat_rate_override"] = *v
		} else {
			u["vat_rate_override"] = nil
		}
	}
	if req.AutoAcceptOrders != nil {
		u["auto_accept_orders"] = *req.AutoAcceptOrders
	}
	if req.AutoPrintOrders != nil {
		u["auto_print_orders"] = *req.AutoPrintOrders
	}
	if req.AutoPrintFormat != nil {
		fmtVal := strings.ToLower(strings.TrimSpace(*req.AutoPrintFormat))
		if fmtVal == "receipt" || fmtVal == "both" || fmtVal == "kot" {
			u["auto_print_format"] = fmtVal
		} else {
			u["auto_print_format"] = "kot"
		}
	}
	if req.AutoPrintCopies != nil {
		copies := *req.AutoPrintCopies
		if copies < 1 {
			copies = 1
		} else if copies > 5 {
			copies = 5
		}
		u["auto_print_copies"] = copies
	}
	if req.IsFeatured != nil && allowFeatured {
		u["is_featured"] = *req.IsFeatured
	}
	if req.DrugLicenseNumber != nil {
		dl := strings.TrimSpace(*req.DrugLicenseNumber)
		if len(dl) > 100 {
			return nil, restoFixBadField("invalid_drug_license", "Drug license number is too long")
		}
		u["drug_license_number"] = restoFixNullable(dl)
	}
	if req.IsInstantPharmacy != nil {
		u["is_instant_pharmacy"] = *req.IsInstantPharmacy
	}
	if req.BusinessModels != nil {
		seen := make(map[string]bool, 4)
		cleaned := make(models.StringArr, 0, len(*req.BusinessModels))
		for _, raw := range *req.BusinessModels {
			v := strings.ToUpper(strings.TrimSpace(raw))
			if v == "" {
				continue
			}
			switch v {
			case "B2B", "B2C", "C2C", "D2C":
				if !seen[v] {
					seen[v] = true
					cleaned = append(cleaned, v)
				}
			default:
				return nil, restoFixBadField("invalid_business_models", fmt.Sprintf("Invalid business model %q: must be B2B, B2C, C2C, or D2C", raw))
			}
		}
		if len(cleaned) == 0 {
			cleaned = models.StringArr{"B2C"}
		}
		u["business_models"] = cleaned
	}
	if lm := restoFixTrimmed(req.Landmark); lm != nil {
		if len(*lm) > 255 {
			return nil, restoFixBadField("invalid_landmark", "Landmark is too long (max 255 characters)")
		}
		u["landmark"] = restoFixNullable(*lm)
	}
	if req.MetaTitle != nil {
		mt := strings.TrimSpace(*req.MetaTitle)
		if len(mt) > 160 {
			mt = mt[:160]
		}
		u["meta_title"] = restoFixNullable(mt)
	}
	if req.MetaDescription != nil {
		md := strings.TrimSpace(*req.MetaDescription)
		u["meta_description"] = restoFixNullable(md)
	}
	if req.MetaKeywords != nil {
		cleanKw := make([]string, 0, len(*req.MetaKeywords))
		seenKw := make(map[string]struct{}, len(*req.MetaKeywords))
		for _, kw := range *req.MetaKeywords {
			trimmed := strings.TrimSpace(kw)
			if trimmed == "" {
				continue
			}
			key := strings.ToLower(trimmed)
			if _, ok := seenKw[key]; ok {
				continue
			}
			seenKw[key] = struct{}{}
			cleanKw = append(cleanKw, trimmed)
			if len(cleanKw) >= 20 {
				break
			}
		}
		u["meta_keywords"] = models.StringArr(cleanKw)
	}
	if allowFeatured {
		if req.CODStatus != nil {
			st := strings.ToLower(strings.TrimSpace(*req.CODStatus))
			switch st {
			case "disabled", "pending_approval", "approved", "rejected":
				u["cod_status"] = st
				if req.CODEnabled == nil {
					u["cod_enabled"] = (st == "approved")
				}
			default:
				return nil, restoFixBadField("invalid_cod_status", "Invalid COD status")
			}
		}
		if req.CODEnabled != nil {
			u["cod_enabled"] = *req.CODEnabled
			if req.CODStatus == nil {
				if *req.CODEnabled {
					u["cod_status"] = "approved"
				} else {
					u["cod_status"] = "disabled"
				}
			}
		}
	} else if req.CODEnabled != nil && !*req.CODEnabled {
		// Merchants may disable COD immediately; enabling requires POST /restaurants/my/cod-request.
		u["cod_enabled"] = false
		u["cod_status"] = "disabled"
	}

	configPatch := map[string]interface{}{}
	if req.MinOrderAmount != nil {
		v := *req.MinOrderAmount
		if !restoFixValidBDT(v) {
			return nil, restoFixBadField("invalid_min_order", "Minimum order amount is not valid")
		}
		if v != 0 {
			for k, val := range restoFixMinOrderConfig(v) {
				configPatch[k] = val
			}
		}
	}
	if req.DineInEnabled != nil {
		configPatch["dine_in_enabled"] = *req.DineInEnabled
	}
	if req.DeliveryEnabled != nil {
		configPatch["delivery_enabled"] = *req.DeliveryEnabled
	}
	if req.PickupEnabled != nil {
		configPatch["pickup_enabled"] = *req.PickupEnabled
	}
	if req.BrandID != nil {
		trimmedBID := strings.TrimSpace(*req.BrandID)
		if trimmedBID == "" {
			u["brand_id"] = nil
		} else if bid, bErr := uuid.Parse(trimmedBID); bErr == nil {
			u["brand_id"] = bid
		}
	}
	if req.ReturnWindowDays != nil {
		days := *req.ReturnWindowDays
		if days < 0 || days > 365 {
			return nil, restoFixBadField("invalid_return_window", "Return window must be 0-365 days")
		}
		configPatch["return_window_days"] = days
	}
	if req.WarrantyPolicy != nil {
		wp := strings.TrimSpace(*req.WarrantyPolicy)
		if len(wp) > 500 {
			return nil, restoFixBadField("invalid_warranty_policy", "Warranty policy is too long")
		}
		configPatch["warranty_policy"] = wp
	}

	if req.MinOrderAmount != nil && *req.MinOrderAmount == 0 && len(configPatch) == 0 {
		u["config"] = gorm.Expr(`COALESCE(config, '{}'::jsonb) - 'min_order_paisa' - 'min_order_amount'`)
	} else if req.MinOrderAmount != nil && *req.MinOrderAmount == 0 && len(configPatch) > 0 {
		frag, _ := json.Marshal(configPatch)
		u["config"] = gorm.Expr(`(COALESCE(config, '{}'::jsonb) - 'min_order_paisa' - 'min_order_amount') || ?::jsonb`, string(frag))
	} else if len(configPatch) > 0 {
		frag, _ := json.Marshal(configPatch)
		u["config"] = gorm.Expr(`COALESCE(config, '{}'::jsonb) || ?::jsonb`, string(frag))
	}
	return u, nil
}

func (s *restaurantService) UpdateRestaurant(ctx context.Context, id uuid.UUID, req *UpdateRestaurantRequest) (*models.Merchant, error) {
	return s.updateRestaurant(ctx, id, req, false)
}

func (s *restaurantService) UpdateRestaurantAsAdmin(ctx context.Context, id uuid.UUID, req *UpdateRestaurantRequest) (*models.Merchant, error) {
	return s.updateRestaurant(ctx, id, req, true)
}

func (s *restaurantService) updateRestaurant(ctx context.Context, id uuid.UUID, req *UpdateRestaurantRequest, allowFeatured bool) (*models.Merchant, error) {
	updates, err := restoFixBuildUpdates(req, allowFeatured)
	if err != nil {
		return nil, err
	}
	if req.Slug != nil {
		rawSlug := slugifyMerchantBrand(strings.TrimSpace(*req.Slug))
		if rawSlug != "" {
			candidate := rawSlug
			for suffix := 2; suffix <= 50; suffix++ {
				var count int64
				_ = s.db.WithContext(ctx).Table("merchants").
					Where("slug = ? AND id <> ?", candidate, id).
					Count(&count).Error
				if count == 0 {
					break
				}
				candidate = fmt.Sprintf("%s-%d", rawSlug, suffix)
			}
			updates["slug"] = candidate
		}
	}
	if req.Latitude != nil && req.Longitude != nil && geozone.IsValidCoord(*req.Latitude, *req.Longitude) {
		var existingCountry struct {
			CountryID *uuid.UUID `gorm:"column:country_id"`
		}
		_ = s.db.WithContext(ctx).Table("merchants").Select("country_id").Where("id = ?", id).Take(&existingCountry).Error
		if resolved, zErr := geozone.ResolveZoneForPoint(ctx, s.db, existingCountry.CountryID, *req.Latitude, *req.Longitude); zErr == nil && resolved != nil {
			updates["zone_id"] = *resolved
		}
	}
	if len(updates) > 0 {
		updates["updated_at"] = time.Now().UTC()
		rows, uErr := s.repo.UpdateColumns(ctx, id, updates)
		if uErr != nil {
			return nil, fmt.Errorf("update restaurant columns: %w", uErr)
		}
		if rows == 0 {
			return nil, restoFixUserErrCode(http.StatusNotFound, "not_found", "Restaurant not found")
		}
	}
	if req.DineInEnabled != nil {
		if syncErr := tablebooking.SyncMerchantDineInEnabled(ctx, s.db, id, *req.DineInEnabled, allowFeatured); syncErr != nil {
			return nil, fmt.Errorf("sync dine-in state: %w", syncErr)
		}
	}
	merchant, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("reload restaurant: %w", err)
	}
	if merchant == nil {
		return nil, restoFixUserErrCode(http.StatusNotFound, "not_found", "Restaurant not found")
	}

	s.invalidateMenuCache(ctx, id)
	s.indexMerchant(merchant)
	return merchant, nil
}

func (s *restaurantService) RequestCODChange(ctx context.Context, userID uuid.UUID, req *CODRequestInput) (*models.Merchant, error) {
	access, err := s.ResolveMerchantAccess(ctx, userID)
	if err != nil {
		return nil, err
	}
	if access == nil {
		return nil, restoFixUserErrCode(http.StatusNotFound, "not_found", "No restaurant linked to this account")
	}
	merchant, err := s.repo.FindByID(ctx, access.MerchantID)
	if err != nil || merchant == nil {
		return nil, restoFixUserErrCode(http.StatusNotFound, "not_found", "Restaurant not found")
	}

	if !req.Enable {
		if err := s.db.WithContext(ctx).Exec(`
			UPDATE merchants SET cod_enabled = false, cod_status = 'disabled', updated_at = now()
			WHERE id = ? AND deleted_at IS NULL
		`, merchant.ID).Error; err != nil {
			return nil, fmt.Errorf("disable COD: %w", err)
		}
		s.invalidateMenuCache(ctx, merchant.ID)
		return s.repo.FindByID(ctx, merchant.ID)
	}

	if merchant.CODEnabled && merchant.CODStatus == "approved" {
		return merchant, nil
	}

	// Resolve application_id for merchant_change_requests (fallback to merchant.ID when store was created directly by admin).
	appID := merchant.ID
	if app, appErr := s.repo.GetMerchantOnboardingByUserID(ctx, merchant.UserID); appErr == nil && app != nil && app.ID != uuid.Nil {
		appID = app.ID
	}

	changes := map[string]models.FieldChange{
		"cod_enabled": {Old: fmt.Sprintf("%t", merchant.CODEnabled), New: "true"},
	}
	if reason := strings.TrimSpace(req.Reason); reason != "" {
		changes["cod_reason"] = models.FieldChange{Old: "", New: reason}
	}
	rawChanges, _ := json.Marshal(changes)

	EnsureChangeRequestSchema(s.db)
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`
			UPDATE merchants SET cod_status = 'pending_approval', updated_at = now()
			WHERE id = ? AND deleted_at IS NULL
		`, merchant.ID).Error; err != nil {
			return err
		}
		res := tx.Exec(`
			UPDATE merchant_change_requests
			SET changes = COALESCE(changes, '{}'::jsonb) || ?::jsonb,
			    merchant_id = ?,
			    request_type = 'scope',
			    updated_at = now()
			WHERE application_id = ? AND status = 'pending'
		`, string(rawChanges), merchant.ID, appID)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			if err := tx.Exec(`
				INSERT INTO merchant_change_requests (application_id, user_id, merchant_id, request_type, changes)
				VALUES (?, ?, ?, 'scope', ?::jsonb)
			`, appID, merchant.UserID, merchant.ID, string(rawChanges)).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("request COD approval: %w", err)
	}

	s.invalidateMenuCache(ctx, merchant.ID)
	return s.repo.FindByID(ctx, merchant.ID)
}

func (s *restaurantService) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	rows, err := s.repo.UpdateColumns(ctx, id, map[string]interface{}{"status": status, "updated_at": time.Now().UTC()})
	if err != nil {
		return fmt.Errorf("update status: %w", err)
	}
	if rows == 0 {
		return restoFixUserErrCode(http.StatusNotFound, "not_found", "Restaurant not found")
	}
	s.afterStatusChange(ctx, id)
	return nil
}

func (s *restaurantService) UpdateStatusIf(ctx context.Context, id uuid.UUID, status string, from []string) (bool, error) {
	res := s.db.WithContext(ctx).Model(&models.Merchant{}).
		Where("id = ? AND deleted_at IS NULL AND status IN ?", id, from).
		Updates(map[string]interface{}{"status": status, "updated_at": time.Now().UTC()})
	if res.Error != nil {
		return false, fmt.Errorf("update status (guarded): %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return false, nil
	}
	s.afterStatusChange(ctx, id)
	return true, nil
}

// afterStatusChange refreshes caches/search after a status column update.
func (s *restaurantService) afterStatusChange(ctx context.Context, id uuid.UUID) {
	s.invalidateMenuCache(ctx, id)
	if m, err := s.repo.FindByID(ctx, id); err == nil && m != nil {
		go s.indexMerchant(m)
	}
}

func (s *restaurantService) IsActiveStaff(ctx context.Context, merchantID, userID uuid.UUID) bool {
	ok, err := restoFixIsActiveStaff(ctx, s.db, merchantID, userID)
	return err == nil && ok
}

func (s *restaurantService) UpdateBusy(ctx context.Context, id uuid.UUID, isBusy bool, pauseMinutes *int, pauseUntilEOD bool) (*time.Time, error) {
	if pauseMinutes != nil && (*pauseMinutes <= 0 || *pauseMinutes > 720) {
		return nil, restoFixBadField("invalid_pause_minutes", "pause_minutes must be between 1 and 720")
	}

	var pausedUntil *time.Time
	effectiveBusy := isBusy

	if pauseMinutes != nil && *pauseMinutes > 0 {
		effectiveBusy = true
		t := time.Now().UTC().Add(time.Duration(*pauseMinutes) * time.Minute)
		pausedUntil = &t
	} else if pauseUntilEOD {
		effectiveBusy = true
		tzName := "UTC"
		var row struct {
			Timezone string `gorm:"column:timezone"`
		}
		if err := s.db.WithContext(ctx).Raw(`
			SELECT COALESCE(NULLIF(c.timezone, ''), 'UTC') AS timezone
			FROM merchants m
			LEFT JOIN countries c ON c.id = m.country_id
			WHERE m.id = ? AND m.deleted_at IS NULL
		`, id).Scan(&row).Error; err == nil && strings.TrimSpace(row.Timezone) != "" {
			tzName = strings.TrimSpace(row.Timezone)
		}
		loc, err := time.LoadLocation(tzName)
		if err != nil {
			loc = time.UTC
		}
		nowLocal := time.Now().In(loc)
		eodUTC := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 23, 59, 59, 0, loc).UTC()
		pausedUntil = &eodUTC
	} else if !isBusy {
		effectiveBusy = false
		pausedUntil = nil
	} else {
		effectiveBusy = true
		pausedUntil = nil
	}

	updates := map[string]interface{}{
		"is_busy":      effectiveBusy,
		"paused_until": pausedUntil,
		"updated_at":   time.Now().UTC(),
	}
	if err := s.db.WithContext(ctx).Model(&models.Merchant{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	return pausedUntil, nil
}

func (s *restaurantService) CreateProduct(ctx context.Context, req *CreateProductRequest) (*models.Product, error) {
	for _, v := range []float64{req.Price, req.CompareAt, req.CostPrice} {
		if !restoFixValidBDT(v) {
			return nil, restoFixUserErrCode(http.StatusBadRequest, "invalid_price", "Price is not valid")
		}
	}
	pricePaisa := restoFixToPaisa(req.Price)

	currency := "BDT"
	var merchant models.Merchant
	if err := s.db.WithContext(ctx).Select("id", "country_id").First(&merchant, "id = ?", req.MerchantID).Error; err == nil {
		if resolved := merchant.ResolveCurrency(s.db.WithContext(ctx)); resolved != "" {
			currency = resolved
		}
	}

	// A multi-service Superstore picks which of its services this product belongs to (by slug); a
	// single-service store (the overwhelming majority) never sends this, so it falls back to the
	// merchant's own primary service - existing single-service behavior is unchanged either way.
	var serviceID *uuid.UUID
	if slug := strings.ToLower(strings.TrimSpace(req.ServiceSlug)); slug != "" {
		serviceID, _ = resolveServiceAndVertical(ctx, s.db, slug)
	}
	if serviceID == nil {
		var msRow struct{ ServiceID uuid.UUID }
		if err := s.db.WithContext(ctx).Table("merchant_services").
			Select("service_id").
			Where("merchant_id = ? AND is_primary = true", req.MerchantID).
			Take(&msRow).Error; err == nil && msRow.ServiceID != uuid.Nil {
			serviceID = &msRow.ServiceID
		}
	}

	name := strings.TrimSpace(req.Name)
	desc := strings.TrimSpace(req.Description)
	nameBn := localize.ResolveBnField(name, req.NameBn, "", false)
	descBn := localize.ResolveBnField(desc, req.DescriptionBn, "", false)
	translations := localize.MergeTranslation(nil, map[string]string{
		"name":        name,
		"description": desc,
	}, req.Translations)

	product := &models.Product{
		MerchantID:   req.MerchantID,
		CategoryID:   req.CategoryID,
		ServiceID:    serviceID,
		Name:         name,
		Translations: models.JSON(translations),
		Price:        pricePaisa,
		Currency:     currency,
		TrackStock:   req.TrackStock,
		IsAvailable:  true,
		Status:       "active",
		SortOrder:    req.SortOrder,
	}
	if nameBn != "" {
		product.NameBn = &nameBn
	}
	if desc != "" {
		product.Description = &desc
	}
	if descBn != "" {
		product.DescriptionBn = &descBn
	}
	if sn := strings.TrimSpace(req.ShortName); sn != "" {
		product.ShortName = &sn
	} else if gen := catalogspell.GenerateShortCode(name); gen != "" {
		product.ShortName = &gen
	}
	if req.MasterProductID != nil && *req.MasterProductID != uuid.Nil {
		product.MasterProductID = req.MasterProductID
	} else if canon, ok := catalogspell.ResolveMasterAntiPollution(name, req.CanonicalMasterName, false); ok {
		shortCode := ""
		if product.ShortName != nil {
			shortCode = *product.ShortName
		}
		btype := ""
		if merchant.BusinessType != nil {
			btype = *merchant.BusinessType
		}
		product.MasterProductID = catalogspell.EnsureCanonicalMasterProduct(ctx, s.db, canon, btype, pricePaisa, currency, shortCode)
	}
	if ad := strings.TrimSpace(req.AIDescription); ad != "" {
		product.AIDescription = &ad
	}
	if sl := strings.TrimSpace(req.SpiceLevel); sl != "" {
		product.SpiceLevel = &sl
	}
	if u := strings.TrimSpace(req.Unit); u != "" {
		product.Unit = &u
	}
	if req.UnitID != nil {
		product.UnitID = req.UnitID
		if product.Unit == nil || strings.TrimSpace(*product.Unit) == "" {
			var unitCode string
			if err := s.db.WithContext(ctx).Table("product_units").Select("COALESCE(NULLIF(code,''), label)").Where("id = ?", *req.UnitID).Scan(&unitCode).Error; err == nil && strings.TrimSpace(unitCode) != "" {
				uc := strings.TrimSpace(unitCode)
				product.Unit = &uc
			}
		}
	}
	if req.UnitValue != nil && *req.UnitValue > 0 {
		product.UnitValue = req.UnitValue
	}
	if len(req.Allergens) > 0 {
		product.Allergens = models.StringArr(req.Allergens)
	}
	if sl := strings.TrimSpace(req.Slug); sl != "" {
		if slugged := slugifyMerchantBrand(sl); slugged != "" {
			product.Slug = &slugged
		}
	}
	if mt := strings.TrimSpace(req.MetaTitle); mt != "" {
		product.MetaTitle = &mt
	}
	if md := strings.TrimSpace(req.MetaDescription); md != "" {
		product.MetaDescription = &md
	}
	if len(req.MetaKeywords) > 0 {
		cleanKw := make([]string, 0, len(req.MetaKeywords))
		seenKw := make(map[string]struct{}, len(req.MetaKeywords))
		for _, kw := range req.MetaKeywords {
			t := strings.TrimSpace(kw)
			if t == "" {
				continue
			}
			k := strings.ToLower(t)
			if _, ok := seenKw[k]; !ok {
				seenKw[k] = struct{}{}
				cleanKw = append(cleanKw, t)
			}
		}
		product.MetaKeywords = models.StringArr(cleanKw)
	}
	if len(req.ImageURLs) > 0 {
		cleanImgs := make([]string, 0, len(req.ImageURLs))
		seen := make(map[string]struct{}, len(req.ImageURLs))
		for _, u := range req.ImageURLs {
			u = strings.TrimSpace(u)
			if u == "" {
				continue
			}
			if _, ok := seen[u]; !ok {
				seen[u] = struct{}{}
				cleanImgs = append(cleanImgs, u)
			}
		}
		if len(cleanImgs) > 0 {
			product.ImageURLs = models.StringArr(cleanImgs)
		}
	} else if strings.TrimSpace(req.ImageURL) != "" {
		product.ImageURLs = models.StringArr{strings.TrimSpace(req.ImageURL)}
	}
	if req.SKU != "" {
		sku := strings.TrimSpace(req.SKU)
		product.SKU = &sku
	}
	if b := strings.TrimSpace(req.Barcode); b != "" {
		product.Barcode = &b
	}
	if br := strings.TrimSpace(req.Brand); br != "" {
		product.Brand = &br
	}
	if req.BrandID != nil {
		product.BrandID = req.BrandID
		if product.Brand == nil || strings.TrimSpace(*product.Brand) == "" {
			var brandName string
			if err := s.db.WithContext(ctx).Table("brands").Select("name").Where("id = ?", *req.BrandID).Scan(&brandName).Error; err == nil && strings.TrimSpace(brandName) != "" {
				bn := strings.TrimSpace(brandName)
				product.Brand = &bn
			}
		}
	}
	if req.StockQty > 0 {
		product.StockQuantity = &req.StockQty
	}
	if req.PrepTimeMin > 0 {
		product.PrepTimeMin = &req.PrepTimeMin
	}
	if req.CompareAt > 0 {
		cp := restoFixToPaisa(req.CompareAt)
		product.CompareAtPrice = &cp
	}
	if dr := strings.TrimSpace(req.DiscountReason); dr != "" {
		product.DiscountReason = &dr
	}
	{
		mode := req.DiscountMode
		if mode == "" && product.CompareAtPrice != nil && *product.CompareAtPrice > product.Price {
			mode = models.DiscountModeSingle
		}
		normMode, normTiers := models.NormalizeAndValidateDiscountTiers(mode, req.DiscountTiers)
		product.DiscountMode = normMode
		product.DiscountTiers = models.MarshalDiscountTiers(normTiers)
		product.DiscountStartsAt = models.ParseOptionalTimestamp(req.DiscountStartsAt)
		product.DiscountEndsAt = models.ParseOptionalTimestamp(req.DiscountEndsAt)
	}
	if req.CostPrice > 0 {
		cp := restoFixToPaisa(req.CostPrice)
		product.CostPrice = &cp
	}
	if len(req.DietaryTags) > 0 {
		product.DietaryTags = models.StringArr(req.DietaryTags)
	}
	if req.CountryOfOrigin != nil {
		origin, err := normalizeCountryOfOrigin(*req.CountryOfOrigin)
		if err != nil {
			return nil, err
		}
		product.CountryOfOrigin = origin
	}

	if err := s.db.WithContext(ctx).Create(product).Error; err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	if len(req.Variants) > 0 || len(req.Addons) > 0 {
		if err := s.syncProductCustomizations(ctx, product.ID, req.Variants, req.Addons); err != nil {
			return nil, fmt.Errorf("failed to save product customizations: %w", err)
		}
	}
	if len(req.ModifierGroups) > 0 {
		if err := s.syncProductModifierGroups(ctx, product.ID, req.ModifierGroups); err != nil {
			return nil, fmt.Errorf("failed to save product modifier groups: %w", err)
		}
	}
	if len(req.SKUVariants) > 0 {
		if err := s.syncProductSKUVariants(ctx, product.ID, req.SKUVariants); err != nil {
			return nil, fmt.Errorf("failed to save product SKU variants: %w", err)
		}
	}

	if req.VideoURL != nil || req.ReelID != nil {
		var thumb string
		if len(product.ImageURLs) > 0 {
			thumb = product.ImageURLs[0]
		}
		vURL := ""
		if req.VideoURL != nil {
			vURL = *req.VideoURL
		}
		if res, sErr := reelsync.SyncProductReel(ctx, s.db, reelsync.Params{
			ProductID:    product.ID,
			MerchantID:   product.MerchantID,
			ProductName:  product.Name,
			ThumbnailURL: thumb,
			VideoURL:     vURL,
			ReelID:       req.ReelID,
			ShouldSync:   true,
		}); sErr == nil {
			product.VideoURL = res.VideoURL
			product.ReelID = res.ReelID
		}
	}

	s.indexProduct(product)
	s.invalidateMenuCache(ctx, req.MerchantID)
	return product, nil
}

func (s *restaurantService) UpdateProduct(ctx context.Context, merchantID, productID uuid.UUID, req *UpdateProductRequest) (*models.Product, error) {
	var product models.Product
	if err := s.db.WithContext(ctx).First(&product, "id = ? AND merchant_id = ?", productID, merchantID).Error; err != nil {
		return nil, restoFixUserErr("Product not found for this restaurant")
	}

	if req.CategoryID != nil {
		product.CategoryID = req.CategoryID
	}
	if req.ServiceSlug != nil {
		if slug := strings.ToLower(strings.TrimSpace(*req.ServiceSlug)); slug != "" {
			if sid, _ := resolveServiceAndVertical(ctx, s.db, slug); sid != nil {
				product.ServiceID = sid
			}
		}
	}
	transFields := map[string]string{}
	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		name := strings.TrimSpace(*req.Name)
		product.Name = name
		transFields["name"] = name
		explicitBn := ""
		if req.NameBn != nil {
			explicitBn = *req.NameBn
		}
		curBn := ""
		if product.NameBn != nil {
			curBn = *product.NameBn
		}
		resolvedBn := localize.ResolveBnField(name, explicitBn, curBn, true)
		if resolvedBn != "" {
			product.NameBn = &resolvedBn
		} else {
			product.NameBn = nil
		}
	} else if req.NameBn != nil {
		if trimmed := strings.TrimSpace(*req.NameBn); trimmed != "" {
			product.NameBn = &trimmed
		} else {
			product.NameBn = nil
		}
	}
	if req.Description != nil {
		desc := strings.TrimSpace(*req.Description)
		if desc != "" {
			product.Description = &desc
			transFields["description"] = desc
		} else {
			product.Description = nil
		}
		explicitBn := ""
		if req.DescriptionBn != nil {
			explicitBn = *req.DescriptionBn
		}
		curBn := ""
		if product.DescriptionBn != nil {
			curBn = *product.DescriptionBn
		}
		resolvedBn := localize.ResolveBnField(desc, explicitBn, curBn, true)
		if resolvedBn != "" {
			product.DescriptionBn = &resolvedBn
		} else {
			product.DescriptionBn = nil
		}
	} else if req.DescriptionBn != nil {
		if trimmed := strings.TrimSpace(*req.DescriptionBn); trimmed != "" {
			product.DescriptionBn = &trimmed
		} else {
			product.DescriptionBn = nil
		}
	}
	if len(transFields) > 0 || len(req.Translations) > 0 {
		product.Translations = models.JSON(localize.MergeTranslation([]byte(product.Translations), transFields, req.Translations))
	}
	if req.ImageURLs != nil {
		cleanImgs := make([]string, 0, len(*req.ImageURLs))
		seen := make(map[string]struct{}, len(*req.ImageURLs))
		for _, u := range *req.ImageURLs {
			u = strings.TrimSpace(u)
			if u == "" {
				continue
			}
			if _, ok := seen[u]; !ok {
				seen[u] = struct{}{}
				cleanImgs = append(cleanImgs, u)
			}
		}
		product.ImageURLs = models.StringArr(cleanImgs)
	} else if req.ImageURL != nil {
		if trimmed := strings.TrimSpace(*req.ImageURL); trimmed != "" {
			product.ImageURLs = models.StringArr{trimmed}
		} else {
			product.ImageURLs = models.StringArr{}
		}
	}
	if req.Price != nil && restoFixValidBDT(*req.Price) {
		product.Price = restoFixToPaisa(*req.Price)
	}
	if req.Slug != nil {
		if sl := slugifyMerchantBrand(*req.Slug); sl != "" {
			product.Slug = &sl
		} else {
			product.Slug = nil
		}
	}
	if req.MetaTitle != nil {
		if mt := strings.TrimSpace(*req.MetaTitle); mt != "" {
			product.MetaTitle = &mt
		} else {
			product.MetaTitle = nil
		}
	}
	if req.MetaDescription != nil {
		if md := strings.TrimSpace(*req.MetaDescription); md != "" {
			product.MetaDescription = &md
		} else {
			product.MetaDescription = nil
		}
	}
	if req.MetaKeywords != nil {
		cleanKw := make([]string, 0, len(*req.MetaKeywords))
		seenKw := make(map[string]struct{}, len(*req.MetaKeywords))
		for _, kw := range *req.MetaKeywords {
			t := strings.TrimSpace(kw)
			if t == "" {
				continue
			}
			k := strings.ToLower(t)
			if _, ok := seenKw[k]; !ok {
				seenKw[k] = struct{}{}
				cleanKw = append(cleanKw, t)
			}
		}
		product.MetaKeywords = models.StringArr(cleanKw)
	}
	if req.CompareAt != nil && restoFixValidBDT(*req.CompareAt) {
		if *req.CompareAt > 0 {
			ca := restoFixToPaisa(*req.CompareAt)
			product.CompareAtPrice = &ca
		} else {
			product.CompareAtPrice = nil
		}
	}
	if req.CostPrice != nil && restoFixValidBDT(*req.CostPrice) {
		if *req.CostPrice > 0 {
			cp := restoFixToPaisa(*req.CostPrice)
			product.CostPrice = &cp
		} else {
			product.CostPrice = nil
		}
	}
	if req.SKU != nil {
		v := strings.TrimSpace(*req.SKU)
		if v != "" {
			product.SKU = &v
		} else {
			product.SKU = nil
		}
	}
	if req.Barcode != nil {
		v := strings.TrimSpace(*req.Barcode)
		if v != "" {
			product.Barcode = &v
		} else {
			product.Barcode = nil
		}
	}
	if req.Brand != nil {
		v := strings.TrimSpace(*req.Brand)
		if v != "" {
			product.Brand = &v
		} else {
			product.Brand = nil
			product.BrandID = nil
		}
	}
	if req.BrandID != nil {
		product.BrandID = req.BrandID
		if product.Brand == nil || strings.TrimSpace(*product.Brand) == "" {
			var brandName string
			if err := s.db.WithContext(ctx).Table("brands").Select("name").Where("id = ?", *req.BrandID).Scan(&brandName).Error; err == nil && strings.TrimSpace(brandName) != "" {
				bn := strings.TrimSpace(brandName)
				product.Brand = &bn
			}
		}
	}
	if req.DiscountReason != nil {
		dr := strings.TrimSpace(*req.DiscountReason)
		if dr != "" {
			product.DiscountReason = &dr
		} else {
			product.DiscountReason = nil
		}
	}
	if req.DiscountMode != nil || req.DiscountTiers != nil {
		mode := product.DiscountMode
		if req.DiscountMode != nil {
			mode = *req.DiscountMode
		}
		var rawTiers []models.ProductDiscountTier
		if req.DiscountTiers != nil {
			rawTiers = *req.DiscountTiers
		} else if len(product.DiscountTiers) > 0 {
			_ = json.Unmarshal(product.DiscountTiers, &rawTiers)
		}
		normMode, normTiers := models.NormalizeAndValidateDiscountTiers(mode, rawTiers)
		product.DiscountMode = normMode
		product.DiscountTiers = models.MarshalDiscountTiers(normTiers)
	}
	if req.DiscountStartsAt != nil {
		product.DiscountStartsAt = models.ParseOptionalTimestamp(req.DiscountStartsAt)
	}
	if req.DiscountEndsAt != nil {
		product.DiscountEndsAt = models.ParseOptionalTimestamp(req.DiscountEndsAt)
	}
	if req.DietaryTags != nil {
		product.DietaryTags = models.StringArr(req.DietaryTags)
	}
	if req.Allergens != nil {
		product.Allergens = models.StringArr(req.Allergens)
	}
	if req.ShortName != nil {
		sn := strings.TrimSpace(*req.ShortName)
		if sn != "" {
			product.ShortName = &sn
		} else {
			product.ShortName = nil
		}
	}
	if req.MasterProductID != nil && *req.MasterProductID != uuid.Nil {
		product.MasterProductID = req.MasterProductID
	} else if req.CanonicalMasterName != nil {
		if canon, ok := catalogspell.ResolveMasterAntiPollution(product.Name, *req.CanonicalMasterName, false); ok {
			shortCode := ""
			if product.ShortName != nil {
				shortCode = *product.ShortName
			}
			product.MasterProductID = catalogspell.EnsureCanonicalMasterProduct(ctx, s.db, canon, "", product.Price, product.Currency, shortCode)
		}
	}
	if req.AIDescription != nil {
		ad := strings.TrimSpace(*req.AIDescription)
		if ad != "" {
			product.AIDescription = &ad
		} else {
			product.AIDescription = nil
		}
	}
	if req.SpiceLevel != nil {
		sl := strings.TrimSpace(*req.SpiceLevel)
		if sl != "" {
			product.SpiceLevel = &sl
		} else {
			product.SpiceLevel = nil
		}
	}
	if req.Unit != nil {
		u := strings.TrimSpace(*req.Unit)
		if u != "" {
			product.Unit = &u
		} else {
			product.Unit = nil
		}
	}
	if req.UnitID != nil {
		product.UnitID = req.UnitID
		if product.Unit == nil || strings.TrimSpace(*product.Unit) == "" {
			var unitCode string
			if err := s.db.WithContext(ctx).Table("product_units").Select("COALESCE(NULLIF(code,''), label)").Where("id = ?", *req.UnitID).Scan(&unitCode).Error; err == nil && strings.TrimSpace(unitCode) != "" {
				uc := strings.TrimSpace(unitCode)
				product.Unit = &uc
			}
		}
	}
	if req.UnitValue != nil {
		if *req.UnitValue > 0 {
			product.UnitValue = req.UnitValue
		} else {
			product.UnitValue = nil
		}
	}
	if req.PrepTimeMin != nil && *req.PrepTimeMin > 0 {
		product.PrepTimeMin = req.PrepTimeMin
	}
	if req.CountryOfOrigin != nil {
		origin, err := normalizeCountryOfOrigin(*req.CountryOfOrigin)
		if err != nil {
			return nil, err
		}
		product.CountryOfOrigin = origin
	}
	if req.StockQty != nil && *req.StockQty >= 0 {
		product.StockQuantity = req.StockQty
	}
	if req.IsAvailable != nil {
		product.IsAvailable = *req.IsAvailable
	}
	if req.VATRateOverride.Set {
		if v := req.VATRateOverride.Value; v != nil {
			if *v < 0 || *v > 100 {
				return nil, restoFixBadField("invalid_vat_rate", "VAT rate must be between 0 and 100")
			}
			product.VATRateOverride = v
		} else {
			product.VATRateOverride = nil
		}
	}

	var merchant models.Merchant
	if err := s.db.WithContext(ctx).Select("id", "country_id").First(&merchant, "id = ?", merchantID).Error; err == nil {
		if resolved := merchant.ResolveCurrency(s.db.WithContext(ctx)); resolved != "" {
			product.Currency = resolved
		}
	}

	if err := s.db.WithContext(ctx).Save(&product).Error; err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	if req.Variants != nil || req.Addons != nil {
		var variants []ProductVariantInput
		var addons []ProductAddonInput
		if req.Variants != nil {
			variants = *req.Variants
		}
		if req.Addons != nil {
			addons = *req.Addons
		}
		if err := s.syncProductCustomizations(ctx, product.ID, variants, addons); err != nil {
			return nil, fmt.Errorf("failed to update product customizations: %w", err)
		}
	}
	if req.ModifierGroups != nil {
		if err := s.syncProductModifierGroups(ctx, product.ID, *req.ModifierGroups); err != nil {
			return nil, fmt.Errorf("failed to update product modifier groups: %w", err)
		}
	}
	if req.SKUVariants != nil {
		if err := s.syncProductSKUVariants(ctx, product.ID, *req.SKUVariants); err != nil {
			return nil, fmt.Errorf("failed to update product SKU variants: %w", err)
		}
	}

	if req.VideoURL != nil || req.ReelID != nil {
		var thumb string
		if len(product.ImageURLs) > 0 {
			thumb = product.ImageURLs[0]
		}
		vURL := ""
		if req.VideoURL != nil {
			vURL = *req.VideoURL
		}
		if res, sErr := reelsync.SyncProductReel(ctx, s.db, reelsync.Params{
			ProductID:    product.ID,
			MerchantID:   merchantID,
			ProductName:  product.Name,
			ThumbnailURL: thumb,
			VideoURL:     vURL,
			ReelID:       req.ReelID,
			ShouldSync:   true,
		}); sErr == nil {
			product.VideoURL = res.VideoURL
			product.ReelID = res.ReelID
		}
	}

	s.invalidateMenuCache(ctx, merchantID)
	go s.indexProduct(&product)
	return &product, nil
}

func (s *restaurantService) syncProductSKUVariants(ctx context.Context, productID uuid.UUID, variants []ProductSKUVariantInput) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		keepIDs := make([]uuid.UUID, 0, len(variants))
		for i, v := range variants {
			name := strings.TrimSpace(v.Name)
			if name == "" {
				continue
			}
			isAvail := true
			if v.IsAvailable != nil {
				isAvail = *v.IsAvailable
			}
			attrsJSON := models.JSON(`{}`)
			if len(v.Attributes) > 0 {
				if raw, err := json.Marshal(v.Attributes); err == nil {
					attrsJSON = models.JSON(raw)
				}
			}
			sortOrder := v.SortOrder
			if sortOrder == 0 {
				sortOrder = i
			}
			var skuPtr, barcodePtr, imgPtr *string
			if sVal := strings.TrimSpace(v.SKU); sVal != "" {
				skuPtr = &sVal
			}
			if bVal := strings.TrimSpace(v.Barcode); bVal != "" {
				barcodePtr = &bVal
			}
			if imVal := strings.TrimSpace(v.ImageURL); imVal != "" {
				imgPtr = &imVal
			}
			pricePaisa := restoFixToPaisa(v.Price)
			var comparePtr, costPtr *int64
			if v.CompareAtPrice > 0 {
				cp := restoFixToPaisa(v.CompareAtPrice)
				comparePtr = &cp
			}
			if v.CostPrice > 0 {
				cp := restoFixToPaisa(v.CostPrice)
				costPtr = &cp
			}
			stock := v.StockQuantity
			if stock < 0 {
				stock = 0
			}

			if v.ID != nil && *v.ID != uuid.Nil {
				res := tx.Model(&models.ProductSKUVariant{}).
					Where("id = ? AND product_id = ?", *v.ID, productID).
					Updates(map[string]interface{}{
						"name":             name,
						"attributes":       attrsJSON,
						"sku":              skuPtr,
						"barcode":          barcodePtr,
						"price":            pricePaisa,
						"compare_at_price": comparePtr,
						"cost_price":       costPtr,
						"stock_quantity":   stock,
						"is_available":     isAvail,
						"image_url":        imgPtr,
						"sort_order":       sortOrder,
						"updated_at":       time.Now().UTC(),
					})
				if res.Error != nil {
					return res.Error
				}
				if res.RowsAffected > 0 {
					keepIDs = append(keepIDs, *v.ID)
					continue
				}
			}

			row := models.ProductSKUVariant{
				ProductID:      productID,
				Name:           name,
				Attributes:     attrsJSON,
				SKU:            skuPtr,
				Barcode:        barcodePtr,
				Price:          pricePaisa,
				CompareAtPrice: comparePtr,
				CostPrice:      costPtr,
				StockQuantity:  stock,
				IsAvailable:    isAvail,
				ImageURL:       imgPtr,
				SortOrder:      sortOrder,
			}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
			keepIDs = append(keepIDs, row.ID)
		}

		delQ := tx.Where("product_id = ?", productID)
		if len(keepIDs) > 0 {
			delQ = delQ.Where("id NOT IN ?", keepIDs)
		}
		return delQ.Delete(&models.ProductSKUVariant{}).Error
	})
}

func (s *restaurantService) syncProductModifierGroups(ctx context.Context, productID uuid.UUID, groups []ProductModifierGroupInput) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`DELETE FROM product_modifier_options WHERE group_id IN (SELECT id FROM product_modifier_groups WHERE product_id = ?)`, productID).Error; err != nil {
			return err
		}
		if err := tx.Where("product_id = ?", productID).Delete(&models.ProductModifierGroup{}).Error; err != nil {
			return err
		}
		for i, g := range groups {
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

func (s *restaurantService) syncProductCustomizations(ctx context.Context, productID uuid.UUID, variants []ProductVariantInput, addons []ProductAddonInput) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`DELETE FROM product_variant_options WHERE variant_id IN (SELECT id FROM product_variants WHERE product_id = ?)`, productID).Error; err != nil {
			return err
		}
		if err := tx.Where("product_id = ?", productID).Delete(&models.ProductVariant{}).Error; err != nil {
			return err
		}
		if err := tx.Where("product_id = ?", productID).Delete(&models.ProductAddon{}).Error; err != nil {
			return err
		}

		for i, v := range variants {
			name := strings.TrimSpace(v.Name)
			if name == "" {
				continue
			}
			maxSel := v.MaxSelect
			if maxSel <= 0 {
				maxSel = 1
			}
			pv := models.ProductVariant{
				ID:         uuid.New(),
				ProductID:  productID,
				Name:       name,
				IsRequired: v.IsRequired,
				MinSelect:  v.MinSelect,
				MaxSelect:  maxSel,
				SortOrder:  i,
			}
			if bn := strings.TrimSpace(v.NameBn); bn != "" {
				pv.NameBn = &bn
			}
			if err := tx.Create(&pv).Error; err != nil {
				return err
			}
			for j, opt := range v.Options {
				optName := strings.TrimSpace(opt.Name)
				if optName == "" {
					continue
				}
				pvo := models.ProductVariantOption{
					ID:            uuid.New(),
					VariantID:     pv.ID,
					Name:          optName,
					PriceModifier: restoFixToPaisa(opt.PriceModifier),
					IsDefault:     opt.IsDefault,
					IsAvailable:   true,
					SortOrder:     j,
				}
				if bn := strings.TrimSpace(opt.NameBn); bn != "" {
					pvo.NameBn = &bn
				}
				if img := strings.TrimSpace(opt.ImageURL); img != "" {
					pvo.ImageURL = &img
				}
				if err := tx.Create(&pvo).Error; err != nil {
					return err
				}
			}
		}

		for i, a := range addons {
			name := strings.TrimSpace(a.Name)
			if name == "" {
				continue
			}
			pa := models.ProductAddon{
				ID:          uuid.New(),
				ProductID:   productID,
				Name:        name,
				Price:       restoFixToPaisa(a.Price),
				IsAvailable: true,
				SortOrder:   i,
			}
			if bn := strings.TrimSpace(a.NameBn); bn != "" {
				pa.NameBn = &bn
			}
			if img := strings.TrimSpace(a.ImageURL); img != "" {
				pa.ImageURL = &img
			}
			if err := tx.Create(&pa).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *restaurantService) DeleteProduct(ctx context.Context, merchantID, productID uuid.UUID) error {
	now := time.Now().UTC()
	res := s.db.WithContext(ctx).Model(&models.Product{}).
		Where("id = ? AND merchant_id = ? AND deleted_at IS NULL", productID, merchantID).
		Updates(map[string]interface{}{
			"deleted_at":   &now,
			"is_available": false,
			"status":       "archived",
			"updated_at":   now,
		})
	if res.Error != nil {
		return fmt.Errorf("failed to delete product: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return restoFixUserErr("Product not found for this restaurant")
	}

	s.invalidateMenuCache(ctx, merchantID)
	return nil
}

func (s *restaurantService) UpdateItemAvailability(ctx context.Context, merchantID, productID uuid.UUID, isAvailable bool) error {
	res := s.db.WithContext(ctx).Model(&models.Product{}).
		Where("id = ? AND merchant_id = ? AND deleted_at IS NULL", productID, merchantID).
		Updates(map[string]interface{}{
			"is_available": isAvailable,
			"updated_at":   time.Now().UTC(),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return restoFixUserErr("Product not found for this restaurant")
	}

	s.invalidateMenuCache(ctx, merchantID)
	go func() {
		if s.searchClient == nil {
			return
		}
		var p models.Product
		if err := s.db.WithContext(ctx).First(&p, "id = ?", productID).Error; err == nil {
			s.indexProduct(&p)
		}
	}()
	return nil
}

func (s *restaurantService) ToggleFavorite(ctx context.Context, userID, merchantID uuid.UUID, add bool) error {
	if add {
		return s.repo.AddFavorite(ctx, userID, merchantID)
	}
	return s.repo.RemoveFavorite(ctx, userID, merchantID)
}

func (s *restaurantService) GetFavorites(ctx context.Context, userID uuid.UUID) ([]models.Merchant, error) {
	return s.repo.GetFavorites(ctx, userID)
}

func (s *restaurantService) GetMerchantCategories(ctx context.Context) ([]models.MerchantCategory, error) {
	return s.repo.GetAllMerchantCategories(ctx)
}

func (s *restaurantService) GetMerchantsByCategory(ctx context.Context, categoryID uuid.UUID, limit, offset int) ([]models.Merchant, error) {
	return s.repo.FindMerchantsByCategory(ctx, categoryID, limit, offset)
}

func (s *restaurantService) invalidateMenuCache(ctx context.Context, merchantID uuid.UUID) {
	if s.rdb != nil {
		_ = s.rdb.Del(ctx,
			fmt.Sprintf("rest:menu:%s", merchantID.String()),
			fmt.Sprintf("restaurant:menu:%s", merchantID.String()),
		).Err()
	}
}
