// handler_offers.go implements the Customer Panel's "Coupon Strip + Claimable Offer Banner"
// public/customer endpoints: GET /offers/strip (coupons + the active claimable offer, scoped to
// the caller's country/zone/vertical), POST /offers/{id}/claim (authenticated, atomic,
// duplicate-safe), and GET /offers/my-claims (authenticated).
package promotion

import (
	"encoding/json"
	"errors"
	"math/rand"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type OffersHandler struct {
	db *gorm.DB
}

func NewOffersHandler(db *gorm.DB) *OffersHandler {
	return &OffersHandler{db: db}
}

func (h *OffersHandler) RegisterRoutes(r chi.Router, authMiddleware, optionalAuthMiddleware func(http.Handler) http.Handler) {
	r.Group(func(pub chi.Router) {
		pub.Use(optionalAuthMiddleware)
		pub.Get("/strip", h.GetStrip)
	})
	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)
		protected.Post("/{id}/claim", h.ClaimOffer)
		protected.Get("/my-claims", h.GetMyClaims)
	})
}

// ── DTOs ─────────────────────────────────────────────────────────────────

type stripCouponOut struct {
	ID             string `json:"id"`
	Code           string `json:"code"`
	Title          string `json:"title"`
	Type           string `json:"type"`
	Value          int64  `json:"value"`
	MaxDiscount    *int64 `json:"max_discount,omitempty"`
	MinOrderAmount *int64 `json:"min_order_amount,omitempty"`
}

type claimableOfferOut struct {
	ID               string          `json:"id"`
	Title            string          `json:"title"`
	Subtitle         *string         `json:"subtitle,omitempty"`
	BadgeText        *string         `json:"badge_text,omitempty"`
	CTALabel         string          `json:"cta_label"`
	OfferType        string          `json:"offer_type"`
	BannerTheme      string          `json:"banner_theme"`
	MaxClaimsTotal   *int            `json:"max_claims_total,omitempty"`
	MaxClaimsPerUser int             `json:"max_claims_per_user"`
	ClaimedCount     int             `json:"claimed_count"`
	EndsAt           time.Time       `json:"ends_at"`
	IsClaimed        bool            `json:"is_claimed"`
	IssuedCouponCode *string         `json:"issued_coupon_code,omitempty"`
	RewardSummary    *string         `json:"reward_summary,omitempty"`
	RewardConfig     json.RawMessage `json:"-"` // never sent to the client -- the reward pool must stay server-side
}

type stripResponse struct {
	Coupons       []stripCouponOut    `json:"coupons"`
	FeaturedOffer *claimableOfferOut  `json:"featured_offer"`
	AllOffers     []claimableOfferOut `json:"all_offers"`
}

// ── GET /offers/strip?vertical=<slug> ───────────────────────────────────────

func (h *OffersHandler) GetStrip(w http.ResponseWriter, r *http.Request) {
	gc := middleware.GetGeoContext(r)
	var countryID *uuid.UUID
	var zoneID *uuid.UUID
	if gc != nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
		countryID = &gc.CountryID
		zoneID = gc.ZoneID
	}

	var verticalID *uuid.UUID
	if slug := r.URL.Query().Get("vertical"); slug != "" {
		var v models.Vertical
		if err := h.db.WithContext(r.Context()).Where("slug = ?", slug).First(&v).Error; err == nil {
			verticalID = &v.ID
		}
		// An unknown slug just means no vertical filter beyond country/zone -- never an error,
		// since the Home strip passes no vertical at all.
	}

	now := time.Now()

	var coupons []models.Coupon
	cq := h.db.WithContext(r.Context()).Model(&models.Coupon{}).
		Where("is_active = ? AND starts_at <= ? AND expires_at >= ?", true, now, now)
	if countryID != nil {
		cq = cq.Where("country_id IS NULL OR country_id = ?", *countryID)
	}
	if zoneID != nil {
		cq = cq.Where("zone_id IS NULL OR zone_id = ?", *zoneID)
	}
	if verticalID != nil {
		cq = cq.Where("vertical_id IS NULL OR vertical_id = ?", *verticalID)
	}
	if err := cq.Order("created_at DESC").Limit(20).Find(&coupons).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not load coupons")
		return
	}

	var offers []models.ClaimableOffer
	oq := h.db.WithContext(r.Context()).Model(&models.ClaimableOffer{}).
		Where("is_active = ? AND starts_at <= ? AND ends_at >= ?", true, now, now)
	if countryID != nil {
		oq = oq.Where("country_id IS NULL OR country_id = ?", *countryID)
	}
	if zoneID != nil {
		oq = oq.Where("zone_id IS NULL OR zone_id = ?", *zoneID)
	}
	if verticalID != nil {
		oq = oq.Where("vertical_id IS NULL OR vertical_id = ?", *verticalID)
	}
	if err := oq.Order("sort_order ASC, created_at DESC").Limit(10).Find(&offers).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not load offers")
		return
	}

	userID := middleware.GetUserID(r)
	var myClaims map[uuid.UUID]models.OfferClaim
	if userID != uuid.Nil && len(offers) > 0 {
		ids := make([]uuid.UUID, len(offers))
		for i, o := range offers {
			ids[i] = o.ID
		}
		var claims []models.OfferClaim
		h.db.WithContext(r.Context()).Where("user_id = ? AND offer_id IN ?", userID, ids).Find(&claims)
		myClaims = make(map[uuid.UUID]models.OfferClaim, len(claims))
		for _, c := range claims {
			myClaims[c.OfferID] = c
		}
	}

	out := stripResponse{Coupons: make([]stripCouponOut, 0, len(coupons)), AllOffers: make([]claimableOfferOut, 0, len(offers))}
	for _, c := range coupons {
		out.Coupons = append(out.Coupons, stripCouponOut{
			ID: c.ID.String(), Code: c.Code, Title: c.Title,
			Type:           derefStr(c.Type),
			Value:          c.Value,
			MaxDiscount:    c.MaxDiscount,
			MinOrderAmount: c.MinOrderAmount,
		})
	}
	for _, o := range offers {
		dto := claimableOfferOut{
			ID: o.ID.String(), Title: o.Title, Subtitle: o.Subtitle, BadgeText: o.BadgeText,
			CTALabel: o.CTALabel, OfferType: o.OfferType, BannerTheme: o.BannerTheme,
			MaxClaimsTotal: o.MaxClaimsTotal, MaxClaimsPerUser: o.MaxClaimsPerUser,
			ClaimedCount: o.ClaimedCount, EndsAt: o.EndsAt,
		}
		if claim, ok := myClaims[o.ID]; ok {
			dto.IsClaimed = true
			dto.IssuedCouponCode = claim.IssuedCouponCode
			dto.RewardSummary = claim.RewardSummary
		}
		out.AllOffers = append(out.AllOffers, dto)
	}
	if len(out.AllOffers) > 0 {
		f := out.AllOffers[0]
		out.FeaturedOffer = &f
	}

	response.Success(w, http.StatusOK, "Offer strip", out)
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// ── POST /offers/{id}/claim ──────────────────────────────────────────────

type claimResult struct {
	Claim         models.OfferClaim `json:"claim"`
	CouponCode    string            `json:"coupon_code,omitempty"`
	RewardSummary string            `json:"reward_summary,omitempty"`
}

func (h *OffersHandler) ClaimOffer(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	offerID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid offer id")
		return
	}
	gc := middleware.GetGeoContext(r)
	var callerCountryID *uuid.UUID
	if gc != nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
		callerCountryID = &gc.CountryID
	}

	var result claimResult
	err = h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var offer models.ClaimableOffer
		// SELECT ... FOR UPDATE: serializes concurrent claims against the same offer so
		// claimed_count/max_claims_total is never over-counted under a race.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", offerID).First(&offer).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("offer not found")
			}
			return err
		}
		now := time.Now()
		if !offer.IsActive || now.Before(offer.StartsAt) || now.After(offer.EndsAt) {
			return errors.New("this offer is no longer available")
		}
		if offer.CountryID != nil && callerCountryID != nil && *offer.CountryID != *callerCountryID {
			return errors.New("this offer is not available in your country")
		}
		if offer.MaxClaimsTotal != nil && offer.ClaimedCount >= *offer.MaxClaimsTotal {
			return errors.New("this offer has reached its claim limit")
		}

		var existing models.OfferClaim
		err := tx.Where("offer_id = ? AND user_id = ?", offerID, userID).First(&existing).Error
		if err == nil {
			return errAlreadyClaimed
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		couponCode, rewardSummary, err := resolveReward(tx, &offer)
		if err != nil {
			return err
		}

		claim := models.OfferClaim{
			ID:        uuid.New(),
			OfferID:   offerID,
			UserID:    userID,
			CountryID: callerCountryID,
			Status:    "claimed",
			ClaimedAt: now,
		}
		if couponCode != "" {
			claim.IssuedCouponCode = &couponCode
		}
		if rewardSummary != "" {
			claim.RewardSummary = &rewardSummary
		}
		if err := tx.Create(&claim).Error; err != nil {
			return err
		}
		if err := tx.Model(&models.ClaimableOffer{}).Where("id = ?", offerID).
			UpdateColumn("claimed_count", gorm.Expr("claimed_count + 1")).Error; err != nil {
			return err
		}

		result = claimResult{Claim: claim, CouponCode: couponCode, RewardSummary: rewardSummary}
		return nil
	})

	if err != nil {
		if errors.Is(err, errAlreadyClaimed) {
			response.Error(w, http.StatusConflict, "You have already claimed this offer")
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Offer claimed", result)
}

var errAlreadyClaimed = errors.New("already claimed")

// resolveReward decides what the claim actually grants: the offer's own linked coupon if set,
// otherwise (for mystery_box) a reward drawn from reward_config.pool, issued as a fresh one-time
// coupon code so the customer has something concrete to redeem at checkout.
func resolveReward(tx *gorm.DB, offer *models.ClaimableOffer) (couponCode string, rewardSummary string, err error) {
	if offer.RewardCouponID != nil {
		var coupon models.Coupon
		if err := tx.Where("id = ?", *offer.RewardCouponID).First(&coupon).Error; err != nil {
			return "", "", err
		}
		return coupon.Code, coupon.Title, nil
	}

	type poolEntry struct {
		Label string `json:"label"`
		Type  string `json:"type"`
		Value int64  `json:"value"`
	}
	var cfg struct {
		Pool []poolEntry `json:"pool"`
	}
	if len(offer.RewardConfig) > 0 {
		_ = json.Unmarshal(offer.RewardConfig, &cfg)
	}
	if len(cfg.Pool) == 0 {
		// No pool and no linked coupon configured -- nothing to issue, but the claim itself
		// (tracked in offer_claims) still succeeds so the customer sees "claimed".
		return "", "Reward claimed", nil
	}
	pick := cfg.Pool[rand.Intn(len(cfg.Pool))]

	code := "OFR-" + uuid.New().String()[:8]
	couponType := pick.Type
	if couponType == "" {
		couponType = models.CouponTypeFixed
	}
	newCoupon := models.Coupon{
		ID:             uuid.New(),
		Code:           code,
		Title:          pick.Label,
		Type:           &couponType,
		Value:          pick.Value,
		MaxUsesPerUser: 1,
		StartsAt:       time.Now(),
		ExpiresAt:      time.Now().AddDate(0, 0, 30),
		IsActive:       true,
		CountryID:      offer.CountryID,
	}
	if err := tx.Create(&newCoupon).Error; err != nil {
		return "", "", err
	}
	return code, pick.Label, nil
}

// ── GET /offers/my-claims ────────────────────────────────────────────────

func (h *OffersHandler) GetMyClaims(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	gc := middleware.GetGeoContext(r)
	q := h.db.WithContext(r.Context()).Model(&models.OfferClaim{}).Where("user_id = ?", userID)
	if gc != nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
		q = q.Where("country_id IS NULL OR country_id = ?", gc.CountryID)
	}
	var claims []models.OfferClaim
	if err := q.Order("claimed_at DESC").Find(&claims).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not load claims")
		return
	}
	response.Success(w, http.StatusOK, "My claims", claims)
}
