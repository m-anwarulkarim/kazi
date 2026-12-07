package restaurant

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"github.com/kazi/delivery-platform/internal/search"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// ImageSearchResponse is returned by the AI image search endpoint.
type ImageSearchResponse struct {
	DetectedFoods []string             `json:"detected_foods"`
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
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) error
	// UpdateStatusIf sets the status only while the CURRENT status is one of from (atomic guard
	// against a concurrent admin suspend). It reports whether a row was changed.
	UpdateStatusIf(ctx context.Context, id uuid.UUID, status string, from []string) (bool, error)
	UpdateBusy(ctx context.Context, id uuid.UUID, isBusy bool) error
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
	AddStaff(ctx context.Context, merchantID uuid.UUID, req *AddStaffRequest) (*models.MerchantStaff, error)
	GetStaff(ctx context.Context, merchantID uuid.UUID) ([]models.MerchantStaff, error)
	UpdateStaffMember(ctx context.Context, staffID uuid.UUID, req *UpdateStaffRequest) error
	RemoveStaff(ctx context.Context, staffID uuid.UUID) error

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
	cacheKey := fmt.Sprintf("rest:nearby:%.3f:%.3f:%.0f:%s:%d", lat, lng, radiusKm, bt, limit)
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
	if addr := restoFixTrimmed(req.FullAddress); addr != nil {
		if len(*addr) > 1000 {
			return nil, restoFixBadField("invalid_address", "Address is too long")
		}
		u["full_address"] = restoFixNullable(*addr)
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
	if req.MinOrderAmount != nil {
		v := *req.MinOrderAmount
		if !restoFixValidBDT(v) {
			return nil, restoFixBadField("invalid_min_order", "Minimum order amount is not valid")
		}
		if v == 0 {
			// Reset: drop both keys atomically in SQL.
			u["config"] = gorm.Expr(`COALESCE(config, '{}'::jsonb) - 'min_order_paisa' - 'min_order_amount'`)
		} else {
			frag, _ := json.Marshal(restoFixMinOrderConfig(v))
			u["config"] = gorm.Expr(`COALESCE(config, '{}'::jsonb) || ?::jsonb`, string(frag))
		}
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

func (s *restaurantService) UpdateBusy(ctx context.Context, id uuid.UUID, isBusy bool) error {
	return s.db.WithContext(ctx).Model(&models.Merchant{}).Where("id = ?", id).Update("is_busy", isBusy).Error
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

	product := &models.Product{
		MerchantID:  req.MerchantID,
		CategoryID:  req.CategoryID,
		Name:        req.Name,
		Price:       pricePaisa,
		Currency:    currency,
		TrackStock:  req.TrackStock,
		IsAvailable: true,
		Status:      "active",
		SortOrder:   req.SortOrder,
	}
	if req.Description != "" {
		product.Description = &req.Description
	}
	if sn := strings.TrimSpace(req.ShortName); sn != "" {
		product.ShortName = &sn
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
	}
	if len(req.Allergens) > 0 {
		product.Allergens = models.StringArr(req.Allergens)
	}
	if req.ImageURL != "" {
		product.ImageURLs = models.StringArr{req.ImageURL}
	}
	if req.SKU != "" {
		product.SKU = &req.SKU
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
	if req.Name != nil && *req.Name != "" {
		product.Name = *req.Name
	}
	if req.NameBn != nil {
		product.NameBn = req.NameBn
	}
	if req.Description != nil {
		product.Description = req.Description
	}
	if req.DescriptionBn != nil {
		product.DescriptionBn = req.DescriptionBn
	}
	if req.ImageURL != nil && *req.ImageURL != "" {
		product.ImageURLs = models.StringArr{*req.ImageURL}
	}
	if req.Price != nil && restoFixValidBDT(*req.Price) {
		product.Price = restoFixToPaisa(*req.Price)
	}
	if req.CompareAt != nil && restoFixValidBDT(*req.CompareAt) {
		if *req.CompareAt > 0 {
			ca := restoFixToPaisa(*req.CompareAt)
			product.CompareAtPrice = &ca
		} else {
			product.CompareAtPrice = nil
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

	s.invalidateMenuCache(ctx, merchantID)
	go s.indexProduct(&product)
	return &product, nil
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

func (s *restaurantService) searchMerchantsTerm(ctx context.Context, query string, limit, offset int, coords ...float64) (*search.SearchResult, error) {
	if limit <= 0 {
		limit = 10
	}
	lat, lng := 23.7461, 90.3742
	if len(coords) >= 2 && (coords[0] != 0 || coords[1] != 0) {
		lat = coords[0]
		lng = coords[1]
	}

	// Read admin-configured delivery radius for location filtering
	var radiusKm float64 = 15.0
	{
		var raw string
		if err := s.db.WithContext(ctx).Raw(
			"SELECT value FROM system_settings WHERE key = 'delivery-charge.max_delivery_radius_km'",
		).Scan(&raw).Error; err == nil && raw != "" {
			if v, e := strconv.ParseFloat(strings.Trim(raw, "\""), 64); e == nil && v > 0 {
				radiusKm = v
			}
		}
	}

	var hits []NearbyMerchant
	cleanQ := strings.TrimSpace(query)
	q := "%" + cleanQ + "%"
	qNoApos := "%" + strings.ReplaceAll(cleanQ, "'", "") + "%"
	if err := s.db.WithContext(ctx).Raw(`
		SELECT *,
			CASE WHEN location IS NOT NULL THEN
				ROUND((ST_Distance(location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1)
			ELSE 2.5 END AS distance_km
		FROM merchants m
		WHERE m.status = 'active' AND m.deleted_at IS NULL
			AND m.location IS NOT NULL
			AND ST_DWithin(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ? * 1000)
			AND (
				m.business_name ILIKE ? OR REPLACE(m.business_name, '''', '') ILIKE ?
				OR m.description ILIKE ? OR m.full_address ILIKE ?
				OR EXISTS (
					SELECT 1 FROM products p
					WHERE p.merchant_id = m.id AND p.is_available = true AND p.deleted_at IS NULL AND p.archived_at IS NULL
						AND (p.name ILIKE ? OR p.name_bn ILIKE ? OR p.description ILIKE ?)
				)
			)
		ORDER BY distance_km ASC, rating_avg DESC
		LIMIT ? OFFSET ?
	`, lng, lat, lng, lat, radiusKm, q, qNoApos, q, q, q, q, q, limit, offset).Scan(&hits).Error; err != nil {
		log.Printf("SearchMerchants query failed for %q: %v", query, err)
	}

	return &search.SearchResult{
		Hits:      hits,
		TotalHits: int64(len(hits)),
		Query:     query,
	}, nil
}

type productSearchHit struct {
	ID              uuid.UUID `json:"id" gorm:"column:id"`
	MerchantID      uuid.UUID `json:"merchant_id" gorm:"column:merchant_id"`
	MerchantName    string    `json:"merchant_name" gorm:"column:merchant_name"`
	MerchantAddress string    `json:"merchant_address,omitempty" gorm:"column:merchant_address"`
	PrepTimeAvg     int       `json:"prep_time_avg" gorm:"column:prep_time_avg"`
	DistanceKm      float64   `json:"distance_km" gorm:"column:distance_km"`
	Name            string    `json:"name" gorm:"column:name"`
	NameBn          string    `json:"name_bn,omitempty" gorm:"column:name_bn"`
	Description     string    `json:"description,omitempty" gorm:"column:description"`
	ShortName       string    `json:"short_name,omitempty" gorm:"column:short_name"`
	SpiceLevel      string    `json:"spice_level,omitempty" gorm:"column:spice_level"`
	Price           int64     `json:"price" gorm:"column:price"`
	Currency        string    `json:"currency" gorm:"column:currency"`
	CompareAtPrice  int64     `json:"compare_at_price,omitempty" gorm:"column:compare_at_price"`
	ImageURL        string    `json:"image_url,omitempty" gorm:"column:image_url"`
	IsAvailable     bool      `json:"is_available" gorm:"column:is_available"`
}

func (s *restaurantService) searchProductsTerm(ctx context.Context, query string, merchantID *uuid.UUID, limit, offset int, coords ...float64) (*search.SearchResult, error) {
	if limit <= 0 {
		limit = 20
	}
	lat, lng := 23.7461, 90.3742
	if len(coords) >= 2 && (coords[0] != 0 || coords[1] != 0) {
		lat = coords[0]
		lng = coords[1]
	}

	var hits []productSearchHit
	sqlQuery := `
		SELECT p.id, p.merchant_id, COALESCE(m.business_name, '') as merchant_name,
			COALESCE(m.full_address, '') as merchant_address,
			COALESCE(m.prep_time_avg, 25) as prep_time_avg,
			CASE WHEN m.location IS NOT NULL THEN
				ROUND((ST_Distance(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1)
			ELSE 2.5 END as distance_km,
			p.name, COALESCE(p.name_bn, '') as name_bn,
			COALESCE(NULLIF(p.ai_description, ''), p.description, '') as description,
			COALESCE(p.short_name, '') as short_name,
			COALESCE(p.spice_level, '') as spice_level,
			p.price,
			COALESCE(NULLIF(p.currency, ''), NULLIF(c.currency, ''), 'BDT') as currency,
			COALESCE(p.compare_at_price, 0) as compare_at_price,
			COALESCE(p.image_urls[1], '') as image_url,
			p.is_available
		FROM products p
		LEFT JOIN merchants m ON m.id = p.merchant_id
		LEFT JOIN countries c ON c.id = m.country_id
		WHERE p.is_available = true AND p.deleted_at IS NULL AND p.archived_at IS NULL
	`
	// Read admin-configured delivery radius for location filtering
	var radiusKm float64 = 15.0
	{
		var raw string
		if err := s.db.WithContext(ctx).Raw(
			"SELECT value FROM system_settings WHERE key = 'delivery-charge.max_delivery_radius_km'",
		).Scan(&raw).Error; err == nil && raw != "" {
			if v, e := strconv.ParseFloat(strings.Trim(raw, "\""), 64); e == nil && v > 0 {
				radiusKm = v
			}
		}
	}
	sqlQuery += " AND m.location IS NOT NULL AND ST_DWithin(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ? * 1000)"
	args := []interface{}{lng, lat, lng, lat, radiusKm}
	if merchantID != nil {
		sqlQuery += " AND p.merchant_id = ?"
		args = append(args, *merchantID)
	}
	if strings.TrimSpace(query) != "" {
		cleanQ := strings.TrimSpace(query)
		prefixQ := cleanQ + "%"
		q := "%" + cleanQ + "%"
		qNoApos := "%" + strings.ReplaceAll(cleanQ, "'", "") + "%"
		if len([]rune(cleanQ)) <= 4 {
			// Short prefix queries (e.g. "ben") match product/store names strictly, not descriptions
			sqlQuery += " AND (p.name ILIKE ? OR REPLACE(p.name, '''', '') ILIKE ? OR p.name_bn ILIKE ? OR m.business_name ILIKE ? OR REPLACE(m.business_name, '''', '') ILIKE ?)"
			args = append(args, q, qNoApos, q, q, qNoApos)
		} else {
			sqlQuery += " AND (p.name ILIKE ? OR REPLACE(p.name, '''', '') ILIKE ? OR p.name_bn ILIKE ? OR p.description ILIKE ? OR m.business_name ILIKE ? OR REPLACE(m.business_name, '''', '') ILIKE ?)"
			args = append(args, q, qNoApos, q, q, q, qNoApos)
		}
		sqlQuery += " ORDER BY CASE WHEN p.name ILIKE ? OR m.business_name ILIKE ? THEN 0 WHEN p.name ILIKE ? OR m.business_name ILIKE ? THEN 1 ELSE 2 END, distance_km ASC, p.price ASC LIMIT ? OFFSET ?"
		args = append(args, prefixQ, prefixQ, q, q, limit, offset)
	} else {
		sqlQuery += " ORDER BY distance_km ASC, p.price ASC LIMIT ? OFFSET ?"
		args = append(args, limit, offset)
	}

	if err := s.db.WithContext(ctx).Raw(sqlQuery, args...).Scan(&hits).Error; err != nil {
		log.Printf("SearchProducts query failed for %q: %v", query, err)
	}

	return &search.SearchResult{
		Hits:      hits,
		TotalHits: int64(len(hits)),
		Query:     query,
	}, nil
}

// searchStopWords are filler words people say in voice search ("I want a burger",
// "আমি বিরিয়ানি খাব") that never match a product or store name.
var searchStopWords = map[string]bool{
	"i": true, "want": true, "a": true, "an": true, "the": true, "some": true, "me": true,
	"show": true, "find": true, "search": true, "for": true, "order": true, "please": true,
	"get": true, "give": true, "need": true, "to": true, "eat": true, "buy": true, "near": true,
	"আমি": true, "আমার": true, "চাই": true, "খাব": true, "খাবো": true, "দাও": true, "দেখাও": true,
	"অর্ডার": true, "করো": true, "করুন": true, "একটা": true, "একটি": true, "কিছু": true, "প্লিজ": true,
}

// cleanSearchQuery trims the punctuation speech recognition adds ("Burger.", "বিরিয়ানি।").
func cleanSearchQuery(q string) string {
	q = strings.TrimSpace(q)
	q = strings.Trim(q, " .,!?;:।\"'`")
	return strings.Join(strings.Fields(q), " ")
}

// searchFallbackTerms returns the meaningful words of a multi-word query, longest first,
// so "I want kacchi biryani" can still find "Kacchi" when the whole phrase matches nothing.
func searchFallbackTerms(q string) []string {
	words := strings.Fields(q)
	if len(words) < 2 {
		return nil
	}
	var terms []string
	seen := map[string]bool{}
	for _, w := range words {
		w = strings.Trim(w, " .,!?;:।\"'`")
		lw := strings.ToLower(w)
		if len([]rune(w)) < 2 || searchStopWords[lw] || seen[lw] {
			continue
		}
		seen[lw] = true
		terms = append(terms, w)
	}
	sort.SliceStable(terms, func(i, j int) bool { return len([]rune(terms[i])) > len([]rune(terms[j])) })
	return terms
}

// dishSynonyms maps a normalized (lowercase, trimmed) Bangla/English dish-name alias to the
// other known spellings/scripts for the same dish. Bangla voice search transcribes dish names
// with spelling variants (e.g. "বিরানি" vs "বিরিয়ানি") that Meilisearch's typo tolerance doesn't
// reliably catch. This is a small, hand-picked starting set for common Bangladeshi food-delivery
// dishes, not an exhaustive dictionary - extend it as real-world misses are reported.
var dishSynonyms = map[string][]string{
	"biryani": {"biriyani", "বিরিয়ানি", "বিরানি"}, "biriyani": {"biryani", "বিরিয়ানি", "বিরানি"},
	"বিরিয়ানি": {"biryani", "biriyani", "বিরানি"}, "বিরানি": {"biryani", "biriyani", "বিরিয়ানি"},
	"kacchi": {"কাচ্চি", "কাচ্ছি"}, "কাচ্চি": {"kacchi", "কাচ্ছি"}, "কাচ্ছি": {"kacchi", "কাচ্চি"},
	"porota": {"parata", "পরোটা", "পরাটা"}, "parata": {"porota", "পরোটা", "পরাটা"},
	"পরোটা": {"porota", "parata", "পরাটা"}, "পরাটা": {"porota", "parata", "পরোটা"},
	"chicken": {"murgi", "মুরগি"}, "murgi": {"chicken", "মুরগি"}, "মুরগি": {"chicken", "murgi"},
	"egg": {"dim", "ডিম", "আন্ডা"}, "dim": {"egg", "ডিম", "আন্ডা"},
	"ডিম": {"egg", "dim", "আন্ডা"}, "আন্ডা": {"egg", "dim", "ডিম"},
	"mutton": {"khasi", "খাসি"}, "khasi": {"mutton", "খাসি"}, "খাসি": {"mutton", "khasi"},
	"fish": {"mach", "মাছ"}, "mach": {"fish", "মাছ"}, "মাছ": {"fish", "mach"},
	"rice": {"bhat", "ভাত"}, "bhat": {"rice", "ভাত"}, "ভাত": {"rice", "bhat"},
	"tea": {"cha", "চা"}, "cha": {"tea", "চা"}, "চা": {"tea", "cha"},
	"roll": {"রোল"}, "রোল": {"roll"},
	"burger": {"বার্গার"}, "বার্গার": {"burger"},
	"pizza": {"pija", "পিজা", "পিৎজা"}, "পিজা": {"pizza", "পিৎজা"}, "পিৎজা": {"pizza", "পিজা"},
	"shawarma": {"শর্মা"}, "শর্মা": {"shawarma"},
	"juice": {"জুস"}, "জুস": {"juice"},
}

// synonymFallbackTerms checks every word of the cleaned query against dishSynonyms and returns
// the other known spellings/scripts for any dish it recognizes, deduplicated and excluding the
// original word itself. Used as an early search fallback before the generic word-splitting one.
func synonymFallbackTerms(q string) []string {
	var terms []string
	seen := map[string]bool{}
	for _, w := range strings.Fields(q) {
		w = strings.Trim(w, " .,!?;:।\"'`")
		lw := strings.ToLower(w)
		for _, syn := range dishSynonyms[lw] {
			lsyn := strings.ToLower(syn)
			if lsyn == lw || seen[lsyn] {
				continue
			}
			seen[lsyn] = true
			terms = append(terms, syn)
		}
	}
	return terms
}

// dedupTerms concatenates one or more term lists, preserving order and dropping
// case-insensitive duplicates, so the synonym and generic fallback candidates can be
// tried together as a single ordered list (synonyms first, since they are more likely
// to match a real dish name than a single generic word from the query).
func dedupTerms(lists ...[]string) []string {
	var out []string
	seen := map[string]bool{}
	for _, list := range lists {
		for _, t := range list {
			lt := strings.ToLower(t)
			if seen[lt] {
				continue
			}
			seen[lt] = true
			out = append(out, t)
		}
	}
	return out
}

// SearchMerchants searches active stores by the whole query, then by known dish-name
// synonyms (so Bangla voice-search spelling variants still match), then word by word.
func (s *restaurantService) SearchMerchants(ctx context.Context, query string, limit, offset int, coords ...float64) (*search.SearchResult, error) {
	clean := cleanSearchQuery(query)
	res, err := s.searchMerchantsTerm(ctx, clean, limit, offset, coords...)
	if err != nil || (res != nil && res.TotalHits > 0) || offset > 0 {
		return res, err
	}
	for _, term := range dedupTerms(synonymFallbackTerms(clean), searchFallbackTerms(clean)) {
		if r, e := s.searchMerchantsTerm(ctx, term, limit, offset, coords...); e == nil && r != nil && r.TotalHits > 0 {
			r.Query = query
			return r, nil
		}
	}
	return res, nil
}

// SearchProducts searches products by the whole query, then by known dish-name synonyms
// (so Bangla voice-search spelling variants still match), then word by word.
func (s *restaurantService) SearchProducts(ctx context.Context, query string, merchantID *uuid.UUID, limit, offset int, coords ...float64) (*search.SearchResult, error) {
	res, err := s.searchProductsWithFallback(ctx, query, merchantID, limit, offset, coords...)
	if err == nil {
		s.attachProductCurrency(ctx, res)
	}
	return res, err
}

// attachProductCurrency adds a "currency" field to every product hit: the store's own currency, so the app can show
// the price in the viewer's currency instead of assuming one. The search index itself stores no currency.
func (s *restaurantService) attachProductCurrency(ctx context.Context, res *search.SearchResult) {
	hits := res.HitMaps()
	if len(hits) == 0 {
		return
	}
	ids := make([]string, 0, len(hits))
	for _, h := range hits {
		var id string
		if json.Unmarshal(h["id"], &id) == nil && id != "" {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return
	}
	var rows []struct {
		ID       string `gorm:"column:id"`
		Currency string `gorm:"column:currency"`
	}
	if err := s.db.WithContext(ctx).Raw(`
		SELECT p.id::text AS id, COALESCE(NULLIF(mc.currency, ''), NULLIF(p.currency, ''), 'BDT') AS currency
		FROM products p JOIN merchants m ON m.id = p.merchant_id LEFT JOIN countries mc ON mc.id = m.country_id
		WHERE p.id::text IN ?`, ids).Scan(&rows).Error; err != nil {
		return // prices still render, in the default currency
	}
	byID := make(map[string]string, len(rows))
	for _, r := range rows {
		byID[r.ID] = r.Currency
	}
	for _, h := range hits {
		var id string
		if json.Unmarshal(h["id"], &id) != nil {
			continue
		}
		if cur, ok := byID[id]; ok {
			if raw, err := json.Marshal(cur); err == nil {
				h["currency"] = raw
			}
		}
	}
}

func (s *restaurantService) searchProductsWithFallback(ctx context.Context, query string, merchantID *uuid.UUID, limit, offset int, coords ...float64) (*search.SearchResult, error) {
	clean := cleanSearchQuery(query)
	res, err := s.searchProductsTerm(ctx, clean, merchantID, limit, offset, coords...)
	if err != nil || (res != nil && res.TotalHits > 0) || offset > 0 || clean == "" {
		return res, err
	}
	for _, term := range dedupTerms(synonymFallbackTerms(clean), searchFallbackTerms(clean)) {
		if r, e := s.searchProductsTerm(ctx, term, merchantID, limit, offset, coords...); e == nil && r != nil && r.TotalHits > 0 {
			r.Query = query
			return r, nil
		}
	}
	return res, nil
}

// TrendingDish is a product ranked by how many units were really ordered recently.
type TrendingDish struct {
	ProductID    uuid.UUID `json:"product_id" gorm:"column:product_id"`
	Name         string    `json:"name" gorm:"column:name"`
	NameBn       string    `json:"name_bn,omitempty" gorm:"column:name_bn"`
	MerchantID   uuid.UUID `json:"merchant_id" gorm:"column:merchant_id"`
	MerchantName string    `json:"merchant_name" gorm:"column:merchant_name"`
	MerchantSlug string    `json:"merchant_slug" gorm:"column:merchant_slug"`
	ImageURL     string    `json:"image_url,omitempty" gorm:"column:image_url"`
	Price        int64     `json:"price" gorm:"column:price"`
	Currency     string    `json:"currency" gorm:"column:currency"`
	OrderCount   int64     `json:"order_count" gorm:"column:order_count"`
}

// PopularMerchant is a nearby active merchant with its real recent order count.
type PopularMerchant struct {
	ID          uuid.UUID `json:"id" gorm:"column:id"`
	Name        string    `json:"business_name" gorm:"column:business_name"`
	Slug        string    `json:"slug" gorm:"column:slug"`
	LogoURL     string    `json:"logo_url,omitempty" gorm:"column:logo_url"`
	CoverURL    string    `json:"cover_image_url,omitempty" gorm:"column:cover_image_url"`
	RatingAvg   float64   `json:"rating_avg" gorm:"column:rating_avg"`
	RatingCount int       `json:"rating_count" gorm:"column:rating_count"`
	DistanceKm  float64   `json:"distance_km" gorm:"column:distance_km"`
	OrderCount  int64     `json:"order_count" gorm:"column:order_count"`
}

// TrendingResult is what the search screen shows before the customer types anything.
type TrendingResult struct {
	Dishes    []TrendingDish    `json:"dishes"`
	Merchants []PopularMerchant `json:"merchants"`
	Days      int               `json:"days"`
	RadiusKm  float64           `json:"radius_km"`
}

// Trending returns the most-ordered dishes of the last `days` days and the nearby merchants
// ranked by real order count, both limited to merchants within radiusKm of the customer.
// Nothing is invented: with no orders the dish list is empty.
func (s *restaurantService) Trending(ctx context.Context, lat, lng, radiusKm float64, days, limit int) (*TrendingResult, error) {
	if days <= 0 || days > 90 {
		days = 30
	}
	if limit <= 0 || limit > 20 {
		limit = 8
	}
	if radiusKm <= 0 || radiusKm > 50 {
		radiusKm = 15
	}
	res := &TrendingResult{Dishes: []TrendingDish{}, Merchants: []PopularMerchant{}, Days: days, RadiusKm: radiusKm}

	if err := s.db.WithContext(ctx).Raw(`
		SELECT p.id AS product_id, p.name, COALESCE(p.name_bn, '') AS name_bn,
			m.id AS merchant_id, m.business_name AS merchant_name, m.slug AS merchant_slug,
			COALESCE(p.image_urls[1], '') AS image_url, p.price,
			COALESCE(NULLIF(mc.currency, ''), NULLIF(p.currency, ''), 'BDT') AS currency,
			SUM(oi.quantity)::bigint AS order_count
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		JOIN products p ON p.id = oi.product_id
		JOIN merchants m ON m.id = p.merchant_id
		LEFT JOIN countries mc ON mc.id = m.country_id
		WHERE o.created_at >= now() - (? * interval '1 day')
			AND o.status NOT IN ('cancelled', 'refunded')
			AND p.deleted_at IS NULL AND p.is_available = true
			AND m.status = 'active' AND m.deleted_at IS NULL
			AND ST_DWithin(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ? * 1000)
		GROUP BY p.id, p.name, p.name_bn, m.id, m.business_name, m.slug, p.image_urls, p.price, mc.currency, p.currency
		ORDER BY order_count DESC
		LIMIT ?
	`, days, lng, lat, radiusKm, limit).Scan(&res.Dishes).Error; err != nil {
		return nil, fmt.Errorf("trending dishes: %w", err)
	}

	if err := s.db.WithContext(ctx).Raw(`
		SELECT m.id, m.business_name, m.slug,
			COALESCE(m.logo_url, '') AS logo_url, COALESCE(m.cover_image_url, '') AS cover_image_url,
			COALESCE(m.rating_avg, 0) AS rating_avg, COALESCE(m.rating_count, 0) AS rating_count,
			ROUND((ST_Distance(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1) AS distance_km,
			COALESCE(oc.cnt, 0) AS order_count
		FROM merchants m
		LEFT JOIN (
			SELECT merchant_id, COUNT(*)::bigint AS cnt FROM orders
			WHERE created_at >= now() - (? * interval '1 day') AND status NOT IN ('cancelled', 'refunded')
			GROUP BY merchant_id
		) oc ON oc.merchant_id = m.id
		WHERE m.status = 'active' AND m.deleted_at IS NULL
			AND ST_DWithin(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ? * 1000)
		ORDER BY order_count DESC, m.rating_avg DESC NULLS LAST, distance_km ASC
		LIMIT ?
	`, lng, lat, days, lng, lat, radiusKm, limit).Scan(&res.Merchants).Error; err != nil {
		return nil, fmt.Errorf("popular merchants: %w", err)
	}
	return res, nil
}

func (s *restaurantService) indexMerchant(m *models.Merchant) {
	if s.searchClient == nil {
		return
	}
	desc := ""
	if m.Description != nil {
		desc = *m.Description
	}
	addr := ""
	if m.FullAddress != nil {
		addr = *m.FullAddress
	}
	storeType := ""
	if m.BusinessType != nil {
		storeType = *m.BusinessType
	}
	_ = s.searchClient.IndexMerchant(&search.MerchantDoc{
		ID:           m.ID.String(),
		BusinessName: m.BusinessName,
		Slug:         m.Slug,
		Description:  desc,
		FullAddress:  addr,
		StoreType:    storeType,
		Status:       m.Status,
		RatingAvg:    m.RatingAvg,
		Latitude:     m.Location.Lat,
		Longitude:    m.Location.Lng,
		IsActive:     m.Status == "active",
		CreatedAt:    m.CreatedAt.Format(time.RFC3339),
	})
}

func (s *restaurantService) indexProduct(p *models.Product) {
	if s.searchClient == nil {
		return
	}
	desc := ""
	if p.Description != nil {
		desc = *p.Description
	}
	sku := ""
	if p.SKU != nil {
		sku = *p.SKU
	}
	catID := ""
	if p.CategoryID != nil {
		catID = p.CategoryID.String()
	}
	_ = s.searchClient.IndexProduct(&search.ProductDoc{
		ID:          p.ID.String(),
		MerchantID:  p.MerchantID.String(),
		CategoryID:  catID,
		Name:        p.Name,
		Description: desc,
		SKU:         sku,
		Price:       p.Price,
		DietaryTags: p.DietaryTags,
		Status:      p.Status,
		IsAvailable: p.IsAvailable,
		SortOrder:   p.SortOrder,
		CreatedAt:   p.CreatedAt.Format(time.RFC3339),
	})
}

func generateSlug(name string) string {
	slug := strings.ToLower(strings.TrimSpace(name))
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "&", "and")
	randomSuffix := rand.Intn(9000) + 1000
	return fmt.Sprintf("%s-%d", slug, randomSuffix)
}

// SearchByImage calls Gemini to identify food in an image,
// then aggregates unique product & merchant matches across detected keywords.
func (s *restaurantService) SearchByImage(ctx context.Context, imageBase64, mimeType, geminiKey string, coords ...float64) (*ImageSearchResponse, error) {
	var detectedFoods []string
	var err error

	if geminiKey != "" {
		detectedFoods, err = identifyFoodWithGemini(ctx, geminiKey, imageBase64, mimeType)
	}

	isFallback := false
	switch {
	case geminiKey == "":
		log.Printf("SearchByImage: CONFIG_ERROR GEMINI_API_KEY is not set — image search will always return 'could not identify'")
	case err != nil:
		log.Printf("SearchByImage: GEMINI_API_ERROR food detection call failed: %v", err)
	case len(detectedFoods) == 0:
		log.Printf("SearchByImage: Gemini detected no food items in the uploaded image")
	}
	if err != nil || len(detectedFoods) == 0 {
		// Never invent foods: return an empty, flagged result so the app can say
		// "could not identify" instead of showing unrelated results.
		return &ImageSearchResponse{DetectedFoods: []string{}, IsFallback: true}, nil
	}

	bestQuery := ""
	var allProducts []productSearchHit
	var allMerchants []NearbyMerchant
	seenProd := make(map[uuid.UUID]bool)
	seenMerch := make(map[uuid.UUID]bool)

	// Search across all detected keywords and aggregate unique product/merchant matches
	for _, food := range detectedFoods {
		food = strings.TrimSpace(food)
		if food == "" {
			continue
		}
		if len(allProducts) < 20 {
			if prods, pErr := s.SearchProducts(ctx, food, nil, 10, 0, coords...); pErr == nil && prods != nil {
				if hits, ok := prods.Hits.([]productSearchHit); ok && len(hits) > 0 {
					if bestQuery == "" {
						bestQuery = food
					}
					for _, h := range hits {
						if !seenProd[h.ID] {
							seenProd[h.ID] = true
							allProducts = append(allProducts, h)
							if len(allProducts) >= 20 {
								break
							}
						}
					}
				}
			}
		}
		if len(allMerchants) < 10 {
			if merchs, mErr := s.SearchMerchants(ctx, food, 6, 0, coords...); mErr == nil && merchs != nil {
				if hits, ok := merchs.Hits.([]NearbyMerchant); ok && len(hits) > 0 {
					if bestQuery == "" {
						bestQuery = food
					}
					for _, m := range hits {
						if !seenMerch[m.ID] {
							seenMerch[m.ID] = true
							allMerchants = append(allMerchants, m)
							if len(allMerchants) >= 10 {
								break
							}
						}
					}
				}
			}
		}
	}

	// If whole AI phrases had zero direct hits, retry with individual fallback words
	if len(allProducts) == 0 {
		for _, food := range detectedFoods {
			for _, term := range searchFallbackTerms(food) {
				if prods, pErr := s.SearchProducts(ctx, term, nil, 10, 0, coords...); pErr == nil && prods != nil {
					if hits, ok := prods.Hits.([]productSearchHit); ok && len(hits) > 0 {
						if bestQuery == "" {
							bestQuery = term
						}
						for _, h := range hits {
							if !seenProd[h.ID] {
								seenProd[h.ID] = true
								allProducts = append(allProducts, h)
								if len(allProducts) >= 20 {
									break
								}
							}
						}
					}
				}
			}
			if len(allProducts) >= 20 {
				break
			}
		}
	}

	// Drop results that do not actually contain a specific detected dish name (generic words like
	// "food" or "comfort" otherwise pull in unrelated items), and prefer a specific search phrase.
	terms := imageSpecificTerms(detectedFoods)
	allProducts = rankProductsForImage(allProducts, terms)
	allMerchants = rankMerchantsForImage(allMerchants, terms)
	for _, food := range detectedFoods {
		if len(imageSpecificTerms([]string{food})) > 0 {
			bestQuery = strings.TrimSpace(food)
			break
		}
	}

	if bestQuery == "" && len(detectedFoods) > 0 {
		bestQuery = detectedFoods[0]
	}

	resp := &ImageSearchResponse{
		DetectedFoods: detectedFoods,
		QueryUsed:     bestQuery,
		IsFallback:    isFallback,
		Products: &search.SearchResult{
			Hits:      allProducts,
			TotalHits: int64(len(allProducts)),
			Query:     bestQuery,
		},
		Merchants: &search.SearchResult{
			Hits:      allMerchants,
			TotalHits: int64(len(allMerchants)),
			Query:     bestQuery,
		},
	}

	return resp, nil
}

// TranscribeVoice converts a spoken audio clip (Bangla or English) into clean search text via Gemini.
func (s *restaurantService) TranscribeVoice(ctx context.Context, audioBase64, mimeType, lang, geminiKey string) (string, error) {
	if geminiKey == "" {
		return "", fmt.Errorf("GEMINI_API_KEY is not configured")
	}
	if strings.TrimSpace(audioBase64) == "" {
		return "", fmt.Errorf("audio payload is empty")
	}
	if mimeType == "" {
		mimeType = "audio/webm"
	}

	langHint := "Bengali or English"
	if strings.HasPrefix(strings.ToLower(lang), "bn") {
		langHint = "Bengali (Bangla script preferred)"
	} else if strings.HasPrefix(strings.ToLower(lang), "en") {
		langHint = "English (or Bengali food names)"
	}

	prompt := fmt.Sprintf(
		"Transcribe the exact words spoken in this audio clip (likely a food, grocery, dish, or restaurant search in %s). "+
			"Return ONLY the clean spoken search words (e.g. chicken biryani or কাচ্চি বিরিয়ানি) with no quotes, punctuation wrapper, markdown, or explanation. "+
			"If only silence or unintelligible background noise is heard, return exact token: NONE",
		langHint,
	)

	payload := geminiRequest{
		Contents: []geminiContent{
			{
				Parts: []geminiPart{
					{
						InlineData: &geminiInline{
							MimeType: mimeType,
							Data:     audioBase64,
						},
					},
					{
						Text: prompt,
					},
				},
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	models := []string{"gemini-flash-lite-latest", "gemini-3.5-flash-lite", "gemini-3.5-transcribe", "gemini-flash-latest"}
	httpClient := &http.Client{Timeout: 15 * time.Second}
	var lastErr error

	for _, model := range models {
		url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, geminiKey)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			return "", err
		}
		req.Header.Set("Content-Type", "application/json")

		res, err := httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		if res.StatusCode != http.StatusOK {
			rawBody, _ := io.ReadAll(res.Body)
			res.Body.Close()
			lastErr = fmt.Errorf("gemini API error (%s) %d: %s", model, res.StatusCode, string(rawBody))
			continue
		}

		var apiResp geminiResponse
		if err := json.NewDecoder(res.Body).Decode(&apiResp); err != nil {
			res.Body.Close()
			lastErr = err
			continue
		}
		res.Body.Close()

		var sb strings.Builder
		if len(apiResp.Candidates) > 0 {
			for _, p := range apiResp.Candidates[0].Content.Parts {
				sb.WriteString(p.Text)
			}
		}
		txt := cleanSearchQuery(sb.String())
		if strings.EqualFold(txt, "NONE") || strings.Contains(strings.ToLower(txt), "no intelligible") {
			txt = ""
		}
		return txt, nil
	}

	return "", lastErr
}

// geminiRequest mirrors the Gemini generateContent API request shape.
type geminiRequest struct {
	Contents []geminiContent `json:"contents"`
}

type geminiContent struct {
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text       string        `json:"text,omitempty"`
	InlineData *geminiInline `json:"inlineData,omitempty"`
}

type geminiInline struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

func identifyFoodWithGemini(ctx context.Context, apiKey, imageBase64, mimeType string) ([]string, error) {
	payload := geminiRequest{
		Contents: []geminiContent{
			{
				Parts: []geminiPart{
					{
						InlineData: &geminiInline{
							MimeType: mimeType,
							Data:     imageBase64,
						},
					},
					{
						Text: `Identify the food dish(es), drinks, snacks, or grocery item(s) in this photo. Return a JSON array of up to 6 search keywords: the specific dish or product names actually visible, in both English and Bengali (e.g., ["kacchi", "কাচ্চি", "biryani", "বিরিয়ানি", "mutton"]). Do NOT include generic words such as food, dish, meal, cuisine, comfort, snack or a nationality; if you cannot name a specific item return []. Return ONLY the JSON array, no markdown fences or explanation.`,
					},
				},
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	// Use active fast Gemini aliases (gemini-2.5-flash is retired/404 for new keys).
	models := []string{"gemini-flash-lite-latest", "gemini-3.5-flash-lite", "gemini-flash-latest"}
	var lastErr error

	httpClient := &http.Client{
		Timeout: 15 * time.Second,
	}

	for _, model := range models {
		url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, apiKey)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")

		res, err := httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		if res.StatusCode != http.StatusOK {
			rawBody, _ := io.ReadAll(res.Body)
			res.Body.Close()
			lastErr = fmt.Errorf("gemini API error (%s) %d: %s", model, res.StatusCode, string(rawBody))
			continue
		}

		var apiResp geminiResponse
		if err := json.NewDecoder(res.Body).Decode(&apiResp); err != nil {
			res.Body.Close()
			lastErr = err
			continue
		}
		res.Body.Close()

		if len(apiResp.Candidates) == 0 || len(apiResp.Candidates[0].Content.Parts) == 0 {
			return []string{}, nil
		}

		var sb strings.Builder
		for _, p := range apiResp.Candidates[0].Content.Parts {
			sb.WriteString(p.Text)
		}
		text := strings.TrimSpace(sb.String())
		// Extract JSON array from the response text (handling possible markdown or prose wrapper).
		start := strings.Index(text, "[")
		end := strings.LastIndex(text, "]")
		if start == -1 || end == -1 || end <= start {
			// Fallback: treat the whole text as a comma-separated list.
			parts := strings.Split(text, ",")
			var foods []string
			for _, p := range parts {
				p = strings.Trim(p, " \t\r\n\"'`[]")
				if p != "" {
					foods = append(foods, p)
				}
			}
			return foods, nil
		}

		var foods []string
		if err := json.Unmarshal([]byte(text[start:end+1]), &foods); err == nil && len(foods) > 0 {
			return foods, nil
		}
		return []string{}, nil
	}

	return nil, lastErr
}

// GetDB returns the raw DB handle.
func (s *restaurantService) GetDB() *gorm.DB {
	return s.db
}
