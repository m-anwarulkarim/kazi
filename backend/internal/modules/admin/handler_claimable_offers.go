package admin

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// ClaimableOffersHandler is the Admin CRUD for the "Claimable Offers & Mystery
// Banners" tab on /admin/campaigns -- a small self-contained handler (same
// pattern as VerticalsTreeHandler) rather than another addition to the giant
// shared AdminHandler/AdminService.
type ClaimableOffersHandler struct {
	db *gorm.DB
}

func NewClaimableOffersHandler(db *gorm.DB) *ClaimableOffersHandler {
	return &ClaimableOffersHandler{db: db}
}

func (h *ClaimableOffersHandler) RegisterAdminRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Use(middleware.RequireRole("admin", "super_admin"))
		p.Use(middleware.RequireAdminPermission(h.db, nil, "promotions.view"))

		p.Get("/claimable-offers", h.List)
		p.With(middleware.RequireAdminPermission(h.db, nil, "promotions.create")).Post("/claimable-offers", h.Create)
		p.With(middleware.RequireAdminPermission(h.db, nil, "promotions.edit")).Put("/claimable-offers/{id}", h.Update)
		p.With(middleware.RequireAdminPermission(h.db, nil, "promotions.delete")).Delete("/claimable-offers/{id}", h.Delete)
		p.With(middleware.RequireAdminPermission(h.db, nil, "promotions.edit")).Patch("/claimable-offers/{id}/toggle", h.Toggle)
	})
}

type claimableOfferAdminOut struct {
	models.ClaimableOffer
	ClaimRate float64 `json:"claim_rate,omitempty"`
}

// adminCountryID returns the active admin country to scope this request to: the resolved
// GeoContext country, unless the caller is a super_admin viewing "all" countries.
func adminCountryID(r *http.Request) *uuid.UUID {
	gc := middleware.GetGeoContext(r)
	if gc == nil || gc.IsGlobal || gc.CountryID == uuid.Nil {
		return nil
	}
	id := gc.CountryID
	return &id
}

func (h *ClaimableOffersHandler) List(w http.ResponseWriter, r *http.Request) {
	q := h.db.WithContext(r.Context()).Model(&models.ClaimableOffer{}).
		Preload("Country").Preload("Zone").Preload("Vertical").
		Order("sort_order ASC, created_at DESC")
	if cid := adminCountryID(r); cid != nil {
		q = q.Where("country_id = ?", *cid)
	}
	var offers []models.ClaimableOffer
	if err := q.Find(&offers).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not load claimable offers")
		return
	}
	out := make([]claimableOfferAdminOut, 0, len(offers))
	for _, o := range offers {
		rate := 0.0
		if o.MaxClaimsTotal != nil && *o.MaxClaimsTotal > 0 {
			rate = float64(o.ClaimedCount) / float64(*o.MaxClaimsTotal) * 100
		}
		out = append(out, claimableOfferAdminOut{ClaimableOffer: o, ClaimRate: rate})
	}
	response.Success(w, http.StatusOK, "Claimable offers", out)
}

type claimableOfferRequest struct {
	Title            string          `json:"title"`
	Subtitle         *string         `json:"subtitle"`
	BadgeText        *string         `json:"badge_text"`
	CTALabel         string          `json:"cta_label"`
	OfferType        string          `json:"offer_type"`
	RewardCouponID   *uuid.UUID      `json:"reward_coupon_id"`
	RewardConfig     json.RawMessage `json:"reward_config"`
	BannerTheme      string          `json:"banner_theme"`
	ZoneID           *uuid.UUID      `json:"zone_id"`
	VerticalID       *uuid.UUID      `json:"vertical_id"`
	MaxClaimsTotal   *int            `json:"max_claims_total"`
	MaxClaimsPerUser int             `json:"max_claims_per_user"`
	StartsAt         *time.Time      `json:"starts_at"`
	EndsAt           time.Time       `json:"ends_at"`
	IsActive         *bool           `json:"is_active"`
	SortOrder        int             `json:"sort_order"`
}

func (h *ClaimableOffersHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req claimableOfferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if req.Title == "" || req.EndsAt.IsZero() {
		response.Error(w, http.StatusBadRequest, "title and ends_at are required")
		return
	}
	cid := adminCountryID(r)
	if cid == nil {
		response.Error(w, http.StatusBadRequest, "Select a country before creating an offer")
		return
	}
	userID := middleware.GetUserID(r)
	ctaLabel := req.CTALabel
	if ctaLabel == "" {
		ctaLabel = "CLAIM NOW"
	}
	theme := req.BannerTheme
	if theme == "" {
		theme = "emerald"
	}
	offerType := req.OfferType
	if offerType == "" {
		offerType = models.OfferTypeMysteryBox
	}
	startsAt := time.Now()
	if req.StartsAt != nil {
		startsAt = *req.StartsAt
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	maxPerUser := req.MaxClaimsPerUser
	if maxPerUser <= 0 {
		maxPerUser = 1
	}
	rewardConfig := req.RewardConfig
	if len(rewardConfig) == 0 {
		rewardConfig = json.RawMessage("{}")
	}

	offer := models.ClaimableOffer{
		ID: uuid.New(), Title: req.Title, Subtitle: req.Subtitle, BadgeText: req.BadgeText,
		CTALabel: ctaLabel, OfferType: offerType, RewardCouponID: req.RewardCouponID,
		RewardConfig: models.JSON(rewardConfig), BannerTheme: theme,
		CountryID: cid, ZoneID: req.ZoneID, VerticalID: req.VerticalID,
		MaxClaimsTotal: req.MaxClaimsTotal, MaxClaimsPerUser: maxPerUser,
		StartsAt: startsAt, EndsAt: req.EndsAt, IsActive: isActive, SortOrder: req.SortOrder,
		CreatedBy: &userID,
	}
	if err := h.db.WithContext(r.Context()).Create(&offer).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not create offer")
		return
	}
	response.Success(w, http.StatusCreated, "Offer created", offer)
}

func (h *ClaimableOffersHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid offer id")
		return
	}
	var offer models.ClaimableOffer
	q := h.db.WithContext(r.Context()).Where("id = ?", id)
	if cid := adminCountryID(r); cid != nil {
		q = q.Where("country_id = ?", *cid)
	}
	if err := q.First(&offer).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Offer not found")
		return
	}

	var req claimableOfferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if req.Title != "" {
		offer.Title = req.Title
	}
	offer.Subtitle = req.Subtitle
	offer.BadgeText = req.BadgeText
	if req.CTALabel != "" {
		offer.CTALabel = req.CTALabel
	}
	if req.OfferType != "" {
		offer.OfferType = req.OfferType
	}
	offer.RewardCouponID = req.RewardCouponID
	if len(req.RewardConfig) > 0 {
		offer.RewardConfig = models.JSON(req.RewardConfig)
	}
	if req.BannerTheme != "" {
		offer.BannerTheme = req.BannerTheme
	}
	offer.ZoneID = req.ZoneID
	offer.VerticalID = req.VerticalID
	offer.MaxClaimsTotal = req.MaxClaimsTotal
	if req.MaxClaimsPerUser > 0 {
		offer.MaxClaimsPerUser = req.MaxClaimsPerUser
	}
	if req.StartsAt != nil {
		offer.StartsAt = *req.StartsAt
	}
	if !req.EndsAt.IsZero() {
		offer.EndsAt = req.EndsAt
	}
	if req.IsActive != nil {
		offer.IsActive = *req.IsActive
	}
	offer.SortOrder = req.SortOrder

	if err := h.db.WithContext(r.Context()).Save(&offer).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not update offer")
		return
	}
	response.Success(w, http.StatusOK, "Offer updated", offer)
}

func (h *ClaimableOffersHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid offer id")
		return
	}
	q := h.db.WithContext(r.Context()).Where("id = ?", id)
	if cid := adminCountryID(r); cid != nil {
		q = q.Where("country_id = ?", *cid)
	}
	if err := q.Delete(&models.ClaimableOffer{}).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not delete offer")
		return
	}
	response.Success(w, http.StatusOK, "Offer deleted", nil)
}

func (h *ClaimableOffersHandler) Toggle(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid offer id")
		return
	}
	var offer models.ClaimableOffer
	q := h.db.WithContext(r.Context()).Where("id = ?", id)
	if cid := adminCountryID(r); cid != nil {
		q = q.Where("country_id = ?", *cid)
	}
	if err := q.First(&offer).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Offer not found")
		return
	}
	offer.IsActive = !offer.IsActive
	if err := h.db.WithContext(r.Context()).Model(&offer).Update("is_active", offer.IsActive).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not toggle offer")
		return
	}
	response.Success(w, http.StatusOK, "Offer toggled", offer)
}
