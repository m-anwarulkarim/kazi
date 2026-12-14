package restaurant

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/config"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/auth"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/tablebooking"
	"github.com/kazi/delivery-platform/internal/shared/validator"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type RestaurantHandler struct {
	service     RestaurantService
	cfg         *config.Config
	authService auth.AuthService
	rdb         *redis.Client
}

func (h *RestaurantHandler) SetSignupDeps(authService auth.AuthService, rdb *redis.Client) {
	h.authService = authService
	h.rdb = rdb
}

func NewRestaurantHandler(service RestaurantService, cfg ...*config.Config) *RestaurantHandler {
	h := &RestaurantHandler{service: service}
	if len(cfg) > 0 {
		h.cfg = cfg[0]
	}
	return h
}

func (h *RestaurantHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Get("/", h.GetRestaurants)
	h.RegisterMerchantSignupRoutes(r)
	r.Get("/service-areas", h.ListServiceAreas)
	r.Get("/collection/products", h.CollectionProducts)
	r.Get("/nearby", h.GetNearby)
	r.Get("/search", h.SearchMerchants)
	r.Get("/search/products", h.SearchProducts)
	r.Get("/search/trending", h.GetTrending)
	r.Post("/search/image", h.SearchByImage)
	r.Post("/search/voice", h.SearchByVoice)
	r.Get("/categories", h.GetMerchantCategories)
	r.Get("/product-categories", h.GetPublicProductCategoriesTree)
	r.Get("/cuisines", h.GetCuisinesEnhanced)
	r.Get("/cuisines/filter", h.FilterByCuisines)
	r.Get("/cuisines/{slug}", h.GetCuisineDetail)
	r.Get("/discovery/feed", h.GetDiscoveryFeed)
	r.Post("/discovery/view", h.RecordDiscoveryView)
	r.Get("/categories/{id}/merchants", h.GetMerchantsByCategory)
	r.Get("/global-products", h.GetGlobalProducts)

	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)
		protected.Get("/my", h.GetMyRestaurant)
		protected.Post("/my/cod-request", h.RequestCODChange)
		protected.Get("/favorites", h.GetFavorites)
		protected.Post("/{id}/favorite", h.AddFavorite)
		protected.Delete("/{id}/favorite", h.RemoveFavorite)
		protected.Post("/", h.CreateRestaurant)
		protected.Put("/{id}", h.UpdateRestaurant)
		protected.Put("/{id}/status", h.UpdateStatus)
		protected.With(h.requireApprovedStore).Put("/{id}/busy", h.UpdateBusy)
		protected.With(h.requireApprovedStore).Post("/{id}/products", h.CreateProduct)
		protected.With(h.requireApprovedStore).Put("/{id}/products/{productId}", h.UpdateProduct)
		protected.With(h.requireApprovedStore).Delete("/{id}/products/{productId}", h.DeleteProduct)
		protected.With(h.requireApprovedStore).Put("/{id}/products/{productId}/availability", h.UpdateItemAvailability)
	})

	r.Get("/{idOrSlug}", h.GetRestaurant)
	r.Get("/{id}/menu", h.GetMenu)
}

// MyRestaurant is the GET /restaurants/my payload: the full merchant row (status, is_featured,
// is_busy, auto_accept_orders, commission_rate are all part of it, read-only here) plus the
// caller's capacity. Staff do not receive the owner's bank/tax details.
type MyRestaurant struct {
	models.Merchant
	AccessRole       string   `json:"access_role"` // owner | manager | cashier | kitchen | pharmacist | dispense | packer | staff
	IsOwner          bool     `json:"is_owner"`
	StaffPermissions []string `json:"staff_permissions"`
	EnabledFeatures  []string `json:"enabled_features,omitempty"`
	DisabledFeatures []string `json:"disabled_features,omitempty"`
	// CountryCode is resolved from Merchant.CountryID so the frontend can lock the active
	// country context (country.select) without a second round trip.
	CountryCode string `json:"country_code,omitempty"`
	// ServiceSlugs lists every service this store offers (merchant_services), e.g. a Superstore
	// offering both "grocery" and "pharmacy"; BusinessType stays the single primary one and is
	// always included here too (see admin's identical convention in catalog_stores.go).
	// Exposed as both service_ids (legacy consumer key) and service_slugs (explicit slug key).
	ServiceIDs   []string `json:"service_ids,omitempty"`
	ServiceSlugs []string `json:"service_slugs,omitempty"`
	// EnabledSettingModules lists the union of Merchant Settings modules configured for this store's
	// Country + Services in country_services.config.settings_modules (with smart slug fallback defaults).
	EnabledSettingModules []string `json:"enabled_setting_modules"`
	// AvgPrepTimeMins re-exposes models.Merchant.AvgPrepTimeMins (tagged json:"-" there so it never
	// leaks through the customer-facing PublicMerchant embedding) for the merchant's own dashboard only.
	AvgPrepTimeMins *int `json:"avg_prep_time_mins,omitempty"`
	// Fulfillment capabilities (single authoritative source of truth for sidebar & settings).
	DineInEnabled   bool `json:"dine_in_enabled"`
	DeliveryEnabled bool `json:"delivery_enabled"`
	PickupEnabled   bool `json:"pickup_enabled"`
}

func (h *RestaurantHandler) GetMyRestaurant(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}

	access, err := h.service.ResolveMerchantAccess(r.Context(), userID)
	if err != nil {
		restoFixFail(w, "GetMyRestaurant", err, http.StatusInternalServerError)
		return
	}
	if access == nil {
		response.Error(w, http.StatusNotFound, "No restaurant linked to this account")
		return
	}
	merchant, err := h.service.GetRestaurantByID(r.Context(), access.MerchantID)
	if err != nil {
		restoFixFail(w, "GetMyRestaurant load", err, http.StatusInternalServerError)
		return
	}
	if merchant == nil {
		response.Error(w, http.StatusNotFound, "No restaurant linked to this account")
		return
	}
	if !access.IsOwner() {
		merchant.BankAccount = nil
		merchant.TaxID = nil
	}

	// Pharmacy stores get their vault code created on first load, so the UI never shows a placeholder.
	ensurePharmacyCode(r.Context(), h.service.GetDB(), merchant)

	enabled, disabled := resolveFeatureFlags(h.service.GetDB(), r.Context(), merchant.ID, merchant.BusinessType)
	countryCode, serviceSlugs := resolveMerchantCountryAndServices(r.Context(), h.service.GetDB(), merchant)
	settingModules := ResolveMerchantSettingModules(r.Context(), h.service.GetDB(), merchant)
	staffPerms := access.Permissions
	if access.IsOwner() {
		staffPerms = []string{"*"}
	} else if staffPerms == nil {
		staffPerms = []string{}
	}
	if len(merchant.BusinessModels) == 0 {
		merchant.BusinessModels = models.StringArr{"B2C"}
	}
	if merchant.CODStatus == "" {
		merchant.CODStatus = "disabled"
	}
	normalizeMerchantPause(merchant)
	dineInState, _ := tablebooking.ResolveMerchantDineInState(r.Context(), h.service.GetDB(), merchant.ID)
	deliveryEnabled := true
	pickupEnabled := true
	if len(merchant.Config) > 0 {
		var cfg map[string]interface{}
		if json.Unmarshal(merchant.Config, &cfg) == nil {
			if v, ok := cfg["delivery_enabled"].(bool); ok {
				deliveryEnabled = v
			}
			if v, ok := cfg["pickup_enabled"].(bool); ok {
				pickupEnabled = v
			}
		}
	}
	response.Success(w, http.StatusOK, "My restaurant", MyRestaurant{
		Merchant:              *merchant,
		AccessRole:            access.Role,
		IsOwner:               access.IsOwner(),
		StaffPermissions:      staffPerms,
		EnabledFeatures:       enabled,
		DisabledFeatures:      disabled,
		CountryCode:           countryCode,
		ServiceIDs:            serviceSlugs,
		ServiceSlugs:          serviceSlugs,
		EnabledSettingModules: settingModules,
		AvgPrepTimeMins:       merchant.AvgPrepTimeMins,
		DineInEnabled:         dineInState.Enabled,
		DeliveryEnabled:       deliveryEnabled,
		PickupEnabled:         pickupEnabled,
	})
}

func (h *RestaurantHandler) RequestCODChange(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}
	var req CODRequestInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	merchant, err := h.service.RequestCODChange(r.Context(), userID, &req)
	if err != nil {
		restoFixFail(w, "RequestCODChange", err, http.StatusBadRequest)
		return
	}
	msg := "Cash on Delivery disabled"
	if req.Enable {
		if merchant.CODEnabled && merchant.CODStatus == "approved" {
			msg = "Cash on Delivery is already approved"
		} else {
			msg = "Cash on Delivery approval requested"
		}
	}
	response.Success(w, http.StatusOK, msg, merchant)
}

// resolveMerchantCountryAndServices looks up the merchant's country code (from Merchant.CountryID)
// and every service it offers (merchant_services, primary business_type always included first).
// Best-effort: a lookup failure just omits that field rather than failing the whole response.
func resolveMerchantCountryAndServices(ctx context.Context, db *gorm.DB, merchant *models.Merchant) (string, []string) {
	if db == nil || merchant == nil {
		return "", nil
	}
	var countryCode string
	if merchant.CountryID != nil && *merchant.CountryID != uuid.Nil {
		_ = db.WithContext(ctx).Raw(`SELECT code FROM countries WHERE id = ? AND deleted_at IS NULL`, *merchant.CountryID).Scan(&countryCode).Error
	}

	var slugs []string
	_ = db.WithContext(ctx).Raw(`
		SELECT s.slug FROM merchant_services ms
		JOIN services s ON s.id = ms.service_id
		WHERE ms.merchant_id = ?
		ORDER BY ms.is_primary DESC, s.sort_order ASC
	`, merchant.ID).Scan(&slugs).Error

	if merchant.BusinessType != nil && *merchant.BusinessType != "" {
		found := false
		for _, s := range slugs {
			if s == *merchant.BusinessType {
				found = true
				break
			}
		}
		if !found {
			slugs = append([]string{*merchant.BusinessType}, slugs...)
		}
	}
	return countryCode, slugs
}

func (h *RestaurantHandler) GetRestaurants(w http.ResponseWriter, r *http.Request) {
	var zoneID *uuid.UUID
	if zStr := r.URL.Query().Get("zone_id"); zStr != "" {
		if z, err := uuid.Parse(zStr); err == nil {
			zoneID = &z
		}
	}

	var businessType *string
	if bt := r.URL.Query().Get("business_type"); bt != "" {
		businessType = &bt
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	list, err := h.service.GetRestaurants(r.Context(), zoneID, businessType, limit, offset)
	if err != nil {
		restoFixFail(w, "GetRestaurants", err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=30, stale-while-revalidate=60")
	response.Success(w, http.StatusOK, "Restaurants retrieved", restoFixPublicList(list))
}

// withRequestCountryContext resolves the request's active country ID from an explicit
// ?country= ISO code query param (if provided) or from middleware.GeoContext, and
// attaches it to the returned context without altering service/repo signatures.
func (h *RestaurantHandler) withRequestCountryContext(r *http.Request) context.Context {
	ctx := r.Context()
	if cc := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("country"))); cc != "" && cc != "ALL" && cc != "GLOBAL" {
		if db := h.service.GetDB(); db != nil {
			var id uuid.UUID
			if err := db.WithContext(ctx).Raw(
				`SELECT id FROM countries WHERE UPPER(code) = ? AND deleted_at IS NULL LIMIT 1`, cc,
			).Scan(&id).Error; err == nil && id != uuid.Nil {
				return withNearbyCountryID(ctx, &id)
			}
		}
	}
	if gc := middleware.GetGeoContext(r); gc != nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
		id := gc.CountryID
		return withNearbyCountryID(ctx, &id)
	}
	return ctx
}

func (h *RestaurantHandler) GetNearby(w http.ResponseWriter, r *http.Request) {
	lat, err1 := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, err2 := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)

	if err1 != nil || err2 != nil {
		response.Error(w, http.StatusBadRequest, "Valid latitude (lat) and longitude (lng) are required")
		return
	}

	radiusKm, _ := strconv.ParseFloat(r.URL.Query().Get("radius_km"), 64)
	if radiusKm <= 0 {
		radiusKm = deliveryRadiusKm(h.service.GetDB())
	}

	var businessType *string
	if bt := r.URL.Query().Get("business_type"); bt != "" {
		businessType = &bt
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	ctx := h.withRequestCountryContext(r)
	nearby, err := h.service.GetNearbyRestaurants(ctx, lat, lng, radiusKm, businessType, limit)
	if err != nil {
		restoFixFail(w, "GetNearby", err, http.StatusInternalServerError)
		return
	}

	for i := range nearby {
		normalizeMerchantPause(&nearby[i].Merchant)
		nearby[i].EtaExtraMinutes = restoFixEtaExtra(nearby[i].IsBusy)
	}
	w.Header().Set("Cache-Control", "public, max-age=30, stale-while-revalidate=60")
	response.Success(w, http.StatusOK, "Nearby restaurants retrieved", nearby)
}

func (h *RestaurantHandler) GetRestaurant(w http.ResponseWriter, r *http.Request) {
	param := chi.URLParam(r, "idOrSlug")
	if id, err := uuid.Parse(param); err == nil {
		rest, err := h.service.GetRestaurantByID(r.Context(), id)
		if err != nil || rest == nil {
			response.Error(w, http.StatusNotFound, "Restaurant not found")
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=30, stale-while-revalidate=60")
		response.Success(w, http.StatusOK, "Restaurant details", restoFixPublic(*rest))
		return
	}

	// Legacy / demo numeric ID and slug mappings
	switch param {
	case "1", "kacchi-ghor":
		param = "b0000000-0000-0000-0000-000000000001"
	case "2":
		param = "b0000000-0000-0000-0000-000000000002"
	case "3", "chillox-burger":
		param = "b0000000-0000-0000-0000-000000000005"
	case "golden-pizza":
		param = "b0000000-0000-0000-0000-000000000003"
	case "wow-momo", "madchef-fried":
		param = "b0000000-0000-0000-0000-000000000004"
	case "goat-bbq":
		param = "b0000000-0000-0000-0000-000000000007"
	}
	if id, err := uuid.Parse(param); err == nil {
		rest, err := h.service.GetRestaurantByID(r.Context(), id)
		if err == nil && rest != nil {
			w.Header().Set("Cache-Control", "public, max-age=30, stale-while-revalidate=60")
			response.Success(w, http.StatusOK, "Restaurant details", restoFixPublic(*rest))
			return
		}
	}

	rest, err := h.service.GetRestaurantBySlug(r.Context(), param)
	if err == nil && rest != nil {
		w.Header().Set("Cache-Control", "public, max-age=30, stale-while-revalidate=60")
		response.Success(w, http.StatusOK, "Restaurant details", restoFixPublic(*rest))
		return
	}

	// Graceful fallback to first active restaurant
	all, aErr := h.service.GetRestaurants(r.Context(), nil, nil, 1, 0)
	if aErr == nil && len(all) > 0 {
		response.Success(w, http.StatusOK, "Restaurant details", restoFixPublic(all[0]))
		return
	}

	response.Error(w, http.StatusNotFound, "Restaurant not found")
}

func (h *RestaurantHandler) GetMenu(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		// Legacy / demo numeric ID and slug mappings
		switch idStr {
		case "1", "kacchi-ghor":
			id = uuid.MustParse("b0000000-0000-0000-0000-000000000001")
		case "2":
			id = uuid.MustParse("b0000000-0000-0000-0000-000000000002")
		case "3", "chillox-burger":
			id = uuid.MustParse("b0000000-0000-0000-0000-000000000005")
		case "golden-pizza":
			id = uuid.MustParse("b0000000-0000-0000-0000-000000000003")
		case "wow-momo", "madchef-fried":
			id = uuid.MustParse("b0000000-0000-0000-0000-000000000004")
		case "goat-bbq":
			id = uuid.MustParse("b0000000-0000-0000-0000-000000000007")
		default:
			// Attempt resolution by slug if id is not a UUID
			rest, sErr := h.service.GetRestaurantBySlug(r.Context(), idStr)
			if sErr == nil && rest != nil {
				id = rest.ID
			} else {
				// Fallback to first active restaurant menu instead of showing error
				all, aErr := h.service.GetRestaurants(r.Context(), nil, nil, 1, 0)
				if aErr == nil && len(all) > 0 {
					id = all[0].ID
				} else {
					response.Error(w, http.StatusBadRequest, restoFixMsgInvalidStoreID)
					return
				}
			}
		}
	}

	menu, err := h.service.GetRestaurantMenu(r.Context(), id)
	if err != nil {
		restoFixFail(w, "GetMenu", err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=30, stale-while-revalidate=60")
	response.Success(w, http.StatusOK, "Menu retrieved", menu)
}

func (h *RestaurantHandler) CreateRestaurant(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}

	var req CreateRestaurantRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	rest, err := h.service.CreateRestaurant(r.Context(), userID, &req)
	if err != nil {
		restoFixFail(w, "CreateRestaurant", err, http.StatusBadRequest)
		return
	}

	response.Success(w, http.StatusCreated, "Restaurant created successfully (Pending Approval)", rest)
}

func (h *RestaurantHandler) canManageMerchant(ctx context.Context, r *http.Request, merchantID uuid.UUID) bool {
	role := middleware.GetUserRole(r)
	if role == "admin" || role == "super_admin" {
		return true
	}
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		return false
	}
	merchant, err := h.service.GetRestaurantByID(ctx, merchantID)
	if err != nil || merchant == nil {
		return false
	}
	return merchant.UserID == userID
}

// canToggleStore is canManageMerchant plus the store's ACTIVE staff: opening/closing the store and
// the rush-mode flag are daily operations the whole team performs, unlike editing the profile,
// prices or payouts, which stay owner/admin only.
func (h *RestaurantHandler) canToggleStore(ctx context.Context, r *http.Request, merchantID uuid.UUID) bool {
	if h.canManageMerchant(ctx, r, merchantID) {
		return true
	}
	userID := middleware.GetUserID(r)
	return userID != uuid.Nil && h.service.IsActiveStaff(ctx, merchantID, userID)
}

func isAdminRole(role string) bool { return role == "admin" || role == "super_admin" }

func (h *RestaurantHandler) UpdateRestaurant(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidStoreID)
		return
	}
	if !h.canManageMerchant(r.Context(), r, id) {
		response.Error(w, http.StatusForbidden, restoFixMsgAccessDenied)
		return
	}

	var req UpdateRestaurantRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidBody)
		return
	}

	isAdmin := isAdminRole(middleware.GetUserRole(r))
	if req.IsFeatured != nil && !isAdmin {
		restoFixCoded(w, http.StatusForbidden, "admin_only_field",
			"Only the platform admin can feature a store. Please contact support.",
			map[string]interface{}{"field": "is_featured"})
		return
	}

	if !isAdmin {
		settingModules := ResolveMerchantSettingModulesByID(r.Context(), h.service.GetDB(), id)
		if (req.DrugLicenseNumber != nil || req.IsInstantPharmacy != nil) && !HasSettingModule(settingModules, SettingModulePharmacyCompliance) {
			response.Error(w, http.StatusForbidden, "Pharmacy compliance settings are not enabled for this store")
			return
		}
		if req.DineInEnabled != nil && !HasSettingModule(settingModules, SettingModuleDineIn) {
			response.Error(w, http.StatusForbidden, "Dine-in settings are not enabled for this store")
			return
		}
		if (req.ReturnWindowDays != nil || req.WarrantyPolicy != nil) && !HasSettingModule(settingModules, SettingModuleRetailPolicies) {
			response.Error(w, http.StatusForbidden, "Retail policy settings are not enabled for this store")
			return
		}
	}

	var rest *models.Merchant
	if isAdmin {
		rest, err = h.service.UpdateRestaurantAsAdmin(r.Context(), id, &req)
	} else {
		rest, err = h.service.UpdateRestaurant(r.Context(), id, &req)
	}
	if err != nil {
		restoFixFail(w, "UpdateRestaurant", err, http.StatusBadRequest)
		return
	}
	if req.VATRateOverride.Set {
		h.logVATOverrideAudit(r, "merchant", id, req.VATRateOverride.Value)
	}

	response.Success(w, http.StatusOK, "Restaurant updated", rest)
}

const (
	restoFixMsgStatusInvalid = "Status must be 'active' or 'closed'"
	restoFixMsgStatusPending = "Your store is awaiting approval. You can open or close it once an admin approves it."
	restoFixMsgStatusSuspend = "Your store is suspended. Please contact support to reactivate it."
	restoFixMsgStatusLocked  = "The store status cannot be changed right now"
)

// restoFixStatusLocked answers 403 status_locked with a message matching the store's state.
func restoFixStatusLocked(w http.ResponseWriter, current string) {
	msg := restoFixMsgStatusLocked
	switch strings.ToLower(current) {
	case StoreStatusPending:
		msg = restoFixMsgStatusPending
	case StoreStatusSuspended:
		msg = restoFixMsgStatusSuspend
	}
	restoFixCoded(w, http.StatusForbidden, "status_locked", msg, map[string]interface{}{"status": strings.ToLower(current)})
}

// UpdateStatus changes a store status.
//   - Admins: any of pending | active | suspended | closed.
//   - Owner / active staff: only active <-> closed, and only while the store is currently active or
//     closed (a pending or suspended store is locked: 403 status_locked). Any other target is
//     400 invalid_status. Validation happens before any write and the write itself is guarded
//     (status IN active,closed) so an admin suspend racing this call is never overwritten.
func (h *RestaurantHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidStoreID)
		return
	}
	if !h.canToggleStore(r.Context(), r, id) {
		response.Error(w, http.StatusForbidden, restoFixMsgAccessDenied)
		return
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidBody)
		return
	}
	target := strings.ToLower(strings.TrimSpace(req.Status))

	if isAdminRole(middleware.GetUserRole(r)) {
		switch target {
		case StoreStatusPending, StoreStatusActive, StoreStatusSuspended, StoreStatusClosed:
		default:
			restoFixCoded(w, http.StatusBadRequest, "invalid_status",
				"Status must be one of pending, active, suspended, closed", nil)
			return
		}
		if err := h.service.UpdateStatus(r.Context(), id, target); err != nil {
			restoFixFail(w, "UpdateStatus", err, http.StatusBadRequest)
			return
		}
		response.Success(w, http.StatusOK, "Restaurant status updated", map[string]string{"status": target})
		return
	}

	if target != StoreStatusActive && target != StoreStatusClosed {
		restoFixCoded(w, http.StatusBadRequest, "invalid_status", restoFixMsgStatusInvalid, nil)
		return
	}
	existing, err := h.service.GetRestaurantByID(r.Context(), id)
	if err != nil {
		restoFixFail(w, "UpdateStatus load", err, http.StatusInternalServerError)
		return
	}
	if existing == nil {
		response.Error(w, http.StatusNotFound, "Restaurant not found")
		return
	}
	if cur := strings.ToLower(existing.Status); cur != StoreStatusActive && cur != StoreStatusClosed {
		restoFixStatusLocked(w, cur)
		return
	}
	changed, err := h.service.UpdateStatusIf(r.Context(), id, target, []string{StoreStatusActive, StoreStatusClosed})
	if err != nil {
		restoFixFail(w, "UpdateStatus", err, http.StatusInternalServerError)
		return
	}
	if !changed {
		// Lost a race with an admin action between the read and the guarded write.
		current := ""
		if again, gErr := h.service.GetRestaurantByID(r.Context(), id); gErr == nil && again != nil {
			current = again.Status
		}
		restoFixStatusLocked(w, current)
		return
	}

	response.Success(w, http.StatusOK, "Restaurant status updated", map[string]string{"status": target})
}

func (h *RestaurantHandler) UpdateBusy(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidStoreID)
		return
	}
	if !h.canToggleStore(r.Context(), r, id) {
		response.Error(w, http.StatusForbidden, restoFixMsgAccessDenied)
		return
	}

	var req struct {
		IsBusy        bool `json:"is_busy"`
		PauseMinutes  *int `json:"pause_minutes"`
		PauseUntilEOD bool `json:"pause_until_eod"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidBody)
		return
	}

	pausedUntil, err := h.service.UpdateBusy(r.Context(), id, req.IsBusy, req.PauseMinutes, req.PauseUntilEOD)
	if err != nil {
		restoFixFail(w, "UpdateBusy", err, http.StatusInternalServerError)
		return
	}

	effectiveBusy := req.IsBusy || (req.PauseMinutes != nil && *req.PauseMinutes > 0) || req.PauseUntilEOD
	response.Success(w, http.StatusOK, "Busy status updated", map[string]interface{}{
		"is_busy":      effectiveBusy,
		"paused_until": pausedUntil,
	})
}

func (h *RestaurantHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	merchantID, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidStoreID)
		return
	}
	if !h.canManageMerchant(r.Context(), r, merchantID) {
		response.Error(w, http.StatusForbidden, restoFixMsgAccessDenied)
		return
	}

	var req CreateProductRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	req.MerchantID = merchantID

	product, err := h.service.CreateProduct(r.Context(), &req)
	if err != nil {
		restoFixFail(w, "CreateProduct", err, http.StatusBadRequest)
		return
	}

	response.Success(w, http.StatusCreated, "Product created successfully", product)
}

func (h *RestaurantHandler) UpdateItemAvailability(w http.ResponseWriter, r *http.Request) {
	merchantID, err1 := uuid.Parse(chi.URLParam(r, "id"))
	productID, err2 := uuid.Parse(chi.URLParam(r, "productId"))

	if err1 != nil || err2 != nil {
		response.Error(w, http.StatusBadRequest, "Invalid restaurant or product ID")
		return
	}
	if !h.canManageMerchant(r.Context(), r, merchantID) {
		response.Error(w, http.StatusForbidden, restoFixMsgAccessDenied)
		return
	}

	var req UpdateItemAvailabilityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidBody)
		return
	}

	if err := h.service.UpdateItemAvailability(r.Context(), merchantID, productID, req.IsAvailable); err != nil {
		restoFixFail(w, "UpdateItemAvailability", err, http.StatusBadRequest)
		return
	}

	response.Success(w, http.StatusOK, "Item availability updated", map[string]bool{"is_available": req.IsAvailable})
}

func (h *RestaurantHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	merchantID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidStoreID)
		return
	}
	productID, err := uuid.Parse(chi.URLParam(r, "productId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidProductID)
		return
	}
	if !h.canManageMerchant(r.Context(), r, merchantID) {
		response.Error(w, http.StatusForbidden, restoFixMsgAccessDenied)
		return
	}

	var req UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidBody)
		return
	}

	product, err := h.service.UpdateProduct(r.Context(), merchantID, productID, &req)
	if err != nil {
		restoFixFail(w, "UpdateProduct", err, http.StatusBadRequest)
		return
	}
	if req.VATRateOverride.Set {
		h.logVATOverrideAudit(r, "product", productID, req.VATRateOverride.Value)
	}

	response.Success(w, http.StatusOK, "Product updated successfully", product)
}

func (h *RestaurantHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	merchantID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidStoreID)
		return
	}
	productID, err := uuid.Parse(chi.URLParam(r, "productId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidProductID)
		return
	}
	if !h.canManageMerchant(r.Context(), r, merchantID) {
		response.Error(w, http.StatusForbidden, restoFixMsgAccessDenied)
		return
	}

	if err := h.service.DeleteProduct(r.Context(), merchantID, productID); err != nil {
		restoFixFail(w, "DeleteProduct", err, http.StatusBadRequest)
		return
	}

	response.Success(w, http.StatusOK, "Product deleted successfully", nil)
}

func (h *RestaurantHandler) GetFavorites(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}

	favorites, err := h.service.GetFavorites(r.Context(), userID)
	if err != nil {
		restoFixFail(w, "GetFavorites", err, http.StatusInternalServerError)
		return
	}

	response.Success(w, http.StatusOK, "Favorite restaurants", restoFixPublicList(favorites))
}

func (h *RestaurantHandler) AddFavorite(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}

	rawID := chi.URLParam(r, "id")
	id, err := uuid.Parse(rawID)
	if err != nil {
		// Attempt resolving by slug
		rest, sErr := h.service.GetRestaurantBySlug(r.Context(), rawID)
		if sErr == nil && rest != nil && rest.ID != uuid.Nil {
			id = rest.ID
		} else {
			response.Error(w, http.StatusBadRequest, restoFixMsgInvalidStoreID)
			return
		}
	}

	if err := h.service.ToggleFavorite(r.Context(), userID, id, true); err != nil {
		restoFixFail(w, "AddFavorite", err, http.StatusBadRequest)
		return
	}

	response.Success(w, http.StatusOK, "Added to favorites", nil)
}

func (h *RestaurantHandler) RemoveFavorite(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}

	rawID := chi.URLParam(r, "id")
	id, err := uuid.Parse(rawID)
	if err != nil {
		// Attempt resolving by slug
		rest, sErr := h.service.GetRestaurantBySlug(r.Context(), rawID)
		if sErr == nil && rest != nil && rest.ID != uuid.Nil {
			id = rest.ID
		} else {
			response.Error(w, http.StatusBadRequest, restoFixMsgInvalidStoreID)
			return
		}
	}

	if err := h.service.ToggleFavorite(r.Context(), userID, id, false); err != nil {
		restoFixFail(w, "RemoveFavorite", err, http.StatusBadRequest)
		return
	}

	response.Success(w, http.StatusOK, "Removed from favorites", nil)
}

func (h *RestaurantHandler) GetMerchantCategories(w http.ResponseWriter, r *http.Request) {
	vertical := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("vertical")))
	serviceSlug := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("service_slug")))
	if vertical != "" || serviceSlug != "" {
		db := h.service.GetDB()
		var tags []models.MerchantCategory
		q := db.WithContext(r.Context()).
			Model(&models.MerchantCategory{}).
			Where("merchant_categories.is_active = true AND COALESCE(merchant_categories.taxonomy_type, 'category') = 'category'")
		if vertical != "" {
			q = q.Where("LOWER(merchant_categories.vertical) = ?", vertical)
		}
		if serviceSlug != "" {
			q = q.Joins("LEFT JOIN services sv ON sv.id = merchant_categories.service_id").
				Where("LOWER(COALESCE(sv.slug, '')) = ?", serviceSlug)
		}
		if err := q.Order("merchant_categories.sort_order ASC").Find(&tags).Error; err != nil {
			restoFixFail(w, "GetMerchantCategories", err, http.StatusInternalServerError)
			return
		}
		response.Success(w, http.StatusOK, "Categories retrieved", tags)
		return
	}

	tags, err := h.service.GetMerchantCategories(r.Context())
	if err != nil {
		restoFixFail(w, "GetMerchantCategories", err, http.StatusInternalServerError)
		return
	}

	response.Success(w, http.StatusOK, "Categories retrieved", tags)
}

func (h *RestaurantHandler) GetMerchantsByCategory(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	list, err := h.service.GetMerchantsByCategory(r.Context(), id, limit, offset)
	if err != nil {
		restoFixFail(w, "GetMerchantsByCategory", err, http.StatusInternalServerError)
		return
	}

	response.Success(w, http.StatusOK, "Merchants by category", restoFixPublicList(list))
}

func (h *RestaurantHandler) SearchMerchants(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" {
		response.Error(w, http.StatusBadRequest, "Query parameter 'q' is required")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 {
		limit = 20
	}
	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)

	result, err := h.service.SearchMerchants(withSearchGeo(r.Context(), r), q, limit, offset, lat, lng)
	if err != nil {
		restoFixFail(w, "SearchMerchants", err, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=15, stale-while-revalidate=30")
	response.Success(w, http.StatusOK, "Search results", result)
}

func (h *RestaurantHandler) SearchProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" {
		response.Error(w, http.StatusBadRequest, "Query parameter 'q' is required")
		return
	}
	var merchantID *uuid.UUID
	if mStr := r.URL.Query().Get("merchant_id"); mStr != "" {
		if m, err := uuid.Parse(mStr); err == nil {
			merchantID = &m
		}
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 {
		limit = 20
	}
	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)

	result, err := h.service.SearchProducts(withSearchGeo(r.Context(), r), q, merchantID, limit, offset, lat, lng)
	if err != nil {
		restoFixFail(w, "SearchProducts", err, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=15, stale-while-revalidate=30")
	response.Success(w, http.StatusOK, "Product search results", result)
}

// GetTrending returns the most-ordered dishes and the most-ordered nearby merchants.
// Query: lat, lng (required), radius_km, days, limit.
func (h *RestaurantHandler) GetTrending(w http.ResponseWriter, r *http.Request) {
	lat, err1 := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, err2 := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	if err1 != nil || err2 != nil {
		response.Error(w, http.StatusBadRequest, "Valid latitude (lat) and longitude (lng) are required")
		return
	}
	radiusKm, _ := strconv.ParseFloat(r.URL.Query().Get("radius_km"), 64)
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	svc, ok := h.service.(interface {
		Trending(ctx context.Context, lat, lng, radiusKm float64, days, limit int) (*TrendingResult, error)
	})
	if !ok {
		response.Error(w, http.StatusNotImplemented, "Trending is not available")
		return
	}
	result, err := svc.Trending(withSearchGeo(r.Context(), r), lat, lng, radiusKm, days, limit)
	if err != nil {
		restoFixFail(w, "GetTrending", err, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=60")
	response.Success(w, http.StatusOK, "Trending", result)
}

// SearchByImage accepts a multipart image upload, identifies food using Claude AI,
// then searches Meilisearch with the detected food names.
func (h *RestaurantHandler) SearchByImage(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil { // 10 MB max
		response.Error(w, http.StatusBadRequest, "Failed to parse form (max 10MB)")
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Field 'image' is required")
		return
	}
	defer file.Close()

	imgBytes, err := io.ReadAll(file)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to read image")
		return
	}

	mimeType := header.Header.Get("Content-Type")
	if idx := strings.Index(mimeType, ";"); idx > 0 {
		mimeType = strings.TrimSpace(mimeType[:idx])
	}
	if mimeType == "" || mimeType == "application/octet-stream" || !strings.HasPrefix(mimeType, "image/") {
		detected := http.DetectContentType(imgBytes)
		if strings.HasPrefix(detected, "image/") {
			mimeType = detected
		} else {
			mimeType = "image/jpeg"
		}
	}

	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	if lat == 0 && lng == 0 {
		lat, _ = strconv.ParseFloat(r.FormValue("lat"), 64)
		lng, _ = strconv.ParseFloat(r.FormValue("lng"), 64)
	}

	apiKey := ""
	if h.cfg != nil {
		apiKey = h.cfg.GeminiAPIKey
	}

	imageBase64 := base64.StdEncoding.EncodeToString(imgBytes)
	result, err := h.service.SearchByImage(withSearchGeo(r.Context(), r), imageBase64, mimeType, apiKey, lat, lng)
	if err != nil {
		restoFixFail(w, "SearchByImage", err, http.StatusInternalServerError)
		return
	}

	response.Success(w, http.StatusOK, "AI image search results", result)
}

// SearchByVoice accepts a short multipart audio clip and transcribes spoken
// Bangla or English search keywords via Gemini as a universal fallback when the
// browser Web Speech API is unavailable or blocked.
func (h *RestaurantHandler) SearchByVoice(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(6 << 20); err != nil { // 6 MB max
		response.Error(w, http.StatusBadRequest, "Failed to parse audio form (max 6MB)")
		return
	}

	file, header, err := r.FormFile("audio")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Field 'audio' is required")
		return
	}
	defer file.Close()

	audioBytes, err := io.ReadAll(file)
	if err != nil || len(audioBytes) == 0 {
		response.Error(w, http.StatusBadRequest, "Failed to read audio clip")
		return
	}

	mimeType := header.Header.Get("Content-Type")
	if idx := strings.Index(mimeType, ";"); idx > 0 {
		mimeType = strings.TrimSpace(mimeType[:idx])
	}
	if strings.HasPrefix(mimeType, "video/webm") {
		mimeType = "audio/webm"
	}
	if mimeType == "" || mimeType == "application/octet-stream" {
		detected := http.DetectContentType(audioBytes)
		if strings.HasPrefix(detected, "audio/") {
			mimeType = detected
		} else {
			mimeType = "audio/webm"
		}
	}

	lang := strings.TrimSpace(r.FormValue("lang"))
	if lang == "" {
		lang = strings.TrimSpace(r.URL.Query().Get("lang"))
	}

	apiKey := ""
	if h.cfg != nil {
		apiKey = h.cfg.GeminiAPIKey
	}

	audioBase64 := base64.StdEncoding.EncodeToString(audioBytes)
	text, err := h.service.TranscribeVoice(r.Context(), audioBase64, mimeType, lang, apiKey)
	if err != nil {
		restoFixFail(w, "SearchByVoice", err, http.StatusServiceUnavailable)
		return
	}

	response.Success(w, http.StatusOK, "Voice transcription", map[string]string{
		"text": text,
		"lang": lang,
	})
}
