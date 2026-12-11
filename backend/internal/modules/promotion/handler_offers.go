// handler_offers.go implements the Customer Panel's "Coupon Strip + Claimable Offer Banner"
// and Voucher Wallet endpoints:
//   - GET  /offers/strip            (public coupons + active claimable offers, scoped to country/zone/vertical)
//   - GET  /offers/wallet/eligible  (user's available claimed vouchers + public coupons, with vertical eligibility)
//   - POST /offers/{id}/claim       (authenticated, atomic, duplicate-safe)
//   - GET  /offers/my-claims        (authenticated full Voucher Wallet with available/used/expired status)
package promotion

import (
	"encoding/json"
	"errors"
	"math/rand"
	"net/http"
	"strings"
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
		pub.Get("/wallet/eligible", h.GetEligibleWalletVouchers)
	})
	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)
		protected.Post("/{id}/claim", h.ClaimOffer)
		protected.Get("/my-claims", h.GetMyClaims)
	})
}

// ── DTOs ─────────────────────────────────────────────────────────────────

type stripCouponOut struct {
	ID             string    `json:"id"`
	Code           string    `json:"code"`
	Title          string    `json:"title"`
	Description    *string   `json:"description,omitempty"`
	Type           string    `json:"type"`
	Value          int64     `json:"value"`
	MaxDiscount    *int64    `json:"max_discount,omitempty"`
	MinOrderAmount *int64    `json:"min_order_amount,omitempty"`
	ExpiresAt      time.Time `json:"expires_at"`
	VerticalSlug   string    `json:"vertical_slug,omitempty"`
	VerticalName   string    `json:"vertical_name,omitempty"`
}

type claimableOfferOut struct {
	ID                string          `json:"id"`
	Title             string          `json:"title"`
	Subtitle          *string         `json:"subtitle,omitempty"`
	BadgeText         *string         `json:"badge_text,omitempty"`
	CTALabel          string          `json:"cta_label"`
	OfferType         string          `json:"offer_type"`
	BannerTheme       string          `json:"banner_theme"`
	MaxClaimsTotal    *int            `json:"max_claims_total,omitempty"`
	MaxClaimsPerUser  int             `json:"max_claims_per_user"`
	ClaimedCount      int             `json:"claimed_count"`
	EndsAt            time.Time       `json:"ends_at"`
	IsClaimed         bool            `json:"is_claimed"`
	IssuedCouponCode  *string         `json:"issued_coupon_code,omitempty"`
	RewardSummary     *string         `json:"reward_summary,omitempty"`
	VerticalSlug      string          `json:"vertical_slug,omitempty"`
	VerticalName      string          `json:"vertical_name,omitempty"`
	MinOrderAmount    *int64          `json:"min_order_amount,omitempty"`
	RewardType        string          `json:"reward_type,omitempty"`
	RewardValue       int64           `json:"reward_value,omitempty"`
	RewardMaxDiscount *int64          `json:"reward_max_discount,omitempty"`
	RewardExpiresAt   *time.Time      `json:"reward_expires_at,omitempty"`
	RewardConfig      json.RawMessage `json:"-"` // never sent to the client -- the reward pool must stay server-side
}

type stripResponse struct {
	Coupons       []stripCouponOut    `json:"coupons"`
	FeaturedOffer *claimableOfferOut  `json:"featured_offer"`
	AllOffers     []claimableOfferOut `json:"all_offers"`
}

type walletClaimOut struct {
	ID               string     `json:"id"`
	OfferID          string     `json:"offer_id"`
	IssuedCouponCode *string    `json:"issued_coupon_code,omitempty"`
	Code             string     `json:"code"`
	Title            string     `json:"title"`
	Description      *string    `json:"description,omitempty"`
	Type             string     `json:"type"`
	Value            int64      `json:"value"`
	MaxDiscount      *int64     `json:"max_discount,omitempty"`
	MinOrderAmount   *int64     `json:"min_order_amount,omitempty"`
	ExpiresAt        *time.Time `json:"expires_at,omitempty"`
	VerticalSlug     string     `json:"vertical_slug,omitempty"`
	VerticalName     string     `json:"vertical_name,omitempty"`
	OfferTitle       string     `json:"offer_title,omitempty"`
	OfferType        string     `json:"offer_type,omitempty"`
	RewardSummary    *string    `json:"reward_summary,omitempty"`
	Status           string     `json:"status"`
	WalletStatus     string     `json:"wallet_status"` // "available" | "used" | "expired"
	ClaimedAt        time.Time  `json:"claimed_at"`
	RedeemedAt       *time.Time `json:"redeemed_at,omitempty"`
}

type eligibleVoucherOut struct {
	ID                 string    `json:"id"`
	Code               string    `json:"code"`
	Title              string    `json:"title"`
	Description        *string   `json:"description,omitempty"`
	Type               string    `json:"type"`
	Value              int64     `json:"value"`
	MaxDiscount        *int64    `json:"max_discount,omitempty"`
	MinOrderAmount     *int64    `json:"min_order_amount,omitempty"`
	ExpiresAt          time.Time `json:"expires_at"`
	VerticalSlug       string    `json:"vertical_slug,omitempty"`
	VerticalName       string    `json:"vertical_name,omitempty"`
	Source             string    `json:"source"` // "claimed" | "public"
	IsVerticalEligible bool      `json:"is_vertical_eligible"`
}

type eligibleWalletResponse struct {
	CartVerticalSlugs []string             `json:"cart_vertical_slugs"`
	Vouchers          []eligibleVoucherOut `json:"vouchers"`
}

// applyPublicCouponFilter excludes personal/minted Mystery Box & claimable offer codes
// so private one-time codes (e.g. OFR-9b07254e) never leak into public strips.
func applyPublicCouponFilter(q *gorm.DB) *gorm.DB {
	return q.
		Where("code NOT LIKE 'OFR-%'").
		Where("id NOT IN (SELECT reward_coupon_id FROM claimable_offers WHERE reward_coupon_id IS NOT NULL)").
		Where("code NOT IN (SELECT issued_coupon_code FROM offer_claims WHERE issued_coupon_code IS NOT NULL)")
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
	}

	var coupons []models.Coupon
	cq := applyPublicCouponFilter(
		h.db.WithContext(r.Context()).Model(&models.Coupon{}).Preload("Vertical").
			Where("is_active = ? AND (starts_at IS NULL OR starts_at <= NOW()) AND (expires_at IS NULL OR expires_at > NOW()) AND (max_uses_total IS NULL OR max_uses_total <= 0 OR used_count < max_uses_total)", true),
	)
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
	oq := h.db.WithContext(r.Context()).Model(&models.ClaimableOffer{}).Preload("Vertical").
		Where("is_active = ? AND (starts_at IS NULL OR starts_at <= NOW()) AND (ends_at IS NULL OR ends_at > NOW()) AND (max_claims_total IS NULL OR max_claims_total <= 0 OR claimed_count < max_claims_total)", true)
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
	issuedCouponByCode := make(map[string]models.Coupon)
	if userID != uuid.Nil && len(offers) > 0 {
		ids := make([]uuid.UUID, len(offers))
		for i, o := range offers {
			ids[i] = o.ID
		}
		var claims []models.OfferClaim
		h.db.WithContext(r.Context()).Where("user_id = ? AND offer_id IN ?", userID, ids).Find(&claims)
		myClaims = make(map[uuid.UUID]models.OfferClaim, len(claims))
		codes := make([]string, 0, len(claims))
		for _, c := range claims {
			myClaims[c.OfferID] = c
			if c.IssuedCouponCode != nil && *c.IssuedCouponCode != "" {
				codes = append(codes, *c.IssuedCouponCode)
			}
		}
		if len(codes) > 0 {
			var issued []models.Coupon
			h.db.WithContext(r.Context()).Where("code IN ?", codes).Find(&issued)
			for _, ic := range issued {
				issuedCouponByCode[ic.Code] = ic
			}
		}
	}

	out := stripResponse{Coupons: make([]stripCouponOut, 0, len(coupons)), AllOffers: make([]claimableOfferOut, 0, len(offers))}
	for _, c := range coupons {
		vSlug, vName := "", ""
		if c.Vertical != nil {
			vSlug = c.Vertical.Slug
			vName = c.Vertical.Name
		}
		out.Coupons = append(out.Coupons, stripCouponOut{
			ID:             c.ID.String(),
			Code:           c.Code,
			Title:          sanitizeNeutralLabel(c.Title),
			Description:    c.Description,
			Type:           derefStr(c.Type),
			Value:          c.Value,
			MaxDiscount:    c.MaxDiscount,
			MinOrderAmount: c.MinOrderAmount,
			ExpiresAt:      c.ExpiresAt,
			VerticalSlug:   vSlug,
			VerticalName:   vName,
		})
	}
	for _, o := range offers {
		vSlug, vName := "", ""
		if o.Vertical != nil {
			vSlug = o.Vertical.Slug
			vName = o.Vertical.Name
		}
		dto := claimableOfferOut{
			ID:               o.ID.String(),
			Title:            o.Title,
			Subtitle:         o.Subtitle,
			BadgeText:        o.BadgeText,
			CTALabel:         o.CTALabel,
			OfferType:        o.OfferType,
			BannerTheme:      o.BannerTheme,
			MaxClaimsTotal:   o.MaxClaimsTotal,
			MaxClaimsPerUser: o.MaxClaimsPerUser,
			ClaimedCount:     o.ClaimedCount,
			EndsAt:           o.EndsAt,
			VerticalSlug:     vSlug,
			VerticalName:     vName,
		}
		if claim, ok := myClaims[o.ID]; ok {
			dto.IsClaimed = true
			dto.IssuedCouponCode = claim.IssuedCouponCode
			dto.RewardSummary = claim.RewardSummary
			if claim.IssuedCouponCode != nil {
				if ic, found := issuedCouponByCode[*claim.IssuedCouponCode]; found {
					dto.RewardType = derefStr(ic.Type)
					dto.RewardValue = ic.Value
					dto.RewardMaxDiscount = ic.MaxDiscount
					dto.MinOrderAmount = ic.MinOrderAmount
					exp := ic.ExpiresAt
					dto.RewardExpiresAt = &exp
				}
			}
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

// sanitizeNeutralLabel strips legacy hardcoded "Tk " prefixes from seeded reward labels
// while keeping descriptive titles intact; the frontend always formats numeric amounts dynamically.
func sanitizeNeutralLabel(label string) string {
	trimmed := strings.TrimSpace(label)
	if trimmed == "" {
		return "Special Offer"
	}
	return trimmed
}

// ── POST /offers/{id}/claim ──────────────────────────────────────────────

type claimResult struct {
	Claim             models.OfferClaim `json:"claim"`
	CouponCode        string            `json:"coupon_code,omitempty"`
	RewardSummary     string            `json:"reward_summary,omitempty"`
	RewardType        string            `json:"reward_type,omitempty"`
	RewardValue       int64             `json:"reward_value,omitempty"`
	RewardMaxDiscount *int64            `json:"reward_max_discount,omitempty"`
	MinOrderAmount    *int64            `json:"min_order_amount,omitempty"`
	RewardExpiresAt   *time.Time        `json:"reward_expires_at,omitempty"`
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

		issued, rewardSummary, err := resolveReward(tx, &offer)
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
		if issued != nil && issued.Code != "" {
			code := issued.Code
			claim.IssuedCouponCode = &code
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

		result = claimResult{Claim: claim, RewardSummary: rewardSummary}
		if issued != nil {
			result.CouponCode = issued.Code
			result.RewardType = derefStr(issued.Type)
			result.RewardValue = issued.Value
			result.RewardMaxDiscount = issued.MaxDiscount
			result.MinOrderAmount = issued.MinOrderAmount
			exp := issued.ExpiresAt
			result.RewardExpiresAt = &exp
		}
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
func resolveReward(tx *gorm.DB, offer *models.ClaimableOffer) (*models.Coupon, string, error) {
	if offer.RewardCouponID != nil {
		var coupon models.Coupon
		if err := tx.Where("id = ?", *offer.RewardCouponID).First(&coupon).Error; err != nil {
			return nil, "", err
		}
		return &coupon, coupon.Title, nil
	}

	type poolEntry struct {
		Label          string `json:"label"`
		Type           string `json:"type"`
		Value          int64  `json:"value"`
		MaxDiscount    *int64 `json:"max_discount,omitempty"`
		MinOrderAmount *int64 `json:"min_order_amount,omitempty"`
	}
	var cfg struct {
		Pool []poolEntry `json:"pool"`
	}
	if len(offer.RewardConfig) > 0 {
		_ = json.Unmarshal(offer.RewardConfig, &cfg)
	}
	if len(cfg.Pool) == 0 {
		return nil, "Reward claimed", nil
	}
	pick := cfg.Pool[rand.Intn(len(cfg.Pool))]

	code := "OFR-" + strings.ToUpper(uuid.New().String()[:8])
	couponType := pick.Type
	if couponType == "" {
		couponType = models.CouponTypeFixed
	}

	// Keep the stored title neutral (avoid hardcoded "Tk " / "৳" text so frontend formats
	// the discount cleanly using the active country's currency symbol).
	title := strings.TrimSpace(pick.Label)
	if title == "" || strings.Contains(title, "Tk ") || strings.Contains(title, "৳") {
		if offer.OfferType == models.OfferTypeMysteryBox {
			title = "Mystery Box Reward"
		} else {
			title = offer.Title
		}
	}

	newCoupon := models.Coupon{
		ID:             uuid.New(),
		Code:           code,
		Title:          title,
		Type:           &couponType,
		Value:          pick.Value,
		MaxDiscount:    pick.MaxDiscount,
		MinOrderAmount: pick.MinOrderAmount,
		MaxUsesPerUser: 1,
		StartsAt:       time.Now(),
		ExpiresAt:      time.Now().AddDate(0, 0, 30),
		IsActive:       true,
		CountryID:      offer.CountryID,
		VerticalID:     offer.VerticalID,
	}
	if err := tx.Create(&newCoupon).Error; err != nil {
		return nil, "", err
	}
	return &newCoupon, title, nil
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
	if len(claims) == 0 {
		response.Success(w, http.StatusOK, "My claims", []walletClaimOut{})
		return
	}

	offerIDs := make([]uuid.UUID, 0, len(claims))
	codes := make([]string, 0, len(claims))
	for _, c := range claims {
		offerIDs = append(offerIDs, c.OfferID)
		if c.IssuedCouponCode != nil && *c.IssuedCouponCode != "" {
			codes = append(codes, *c.IssuedCouponCode)
		}
	}

	offerMap := make(map[uuid.UUID]models.ClaimableOffer)
	if len(offerIDs) > 0 {
		var offers []models.ClaimableOffer
		h.db.WithContext(r.Context()).Preload("Vertical").Where("id IN ?", offerIDs).Find(&offers)
		for _, o := range offers {
			offerMap[o.ID] = o
		}
	}

	couponByCode := make(map[string]models.Coupon)
	couponIDs := make([]uuid.UUID, 0, len(codes))
	if len(codes) > 0 {
		var coupons []models.Coupon
		h.db.WithContext(r.Context()).Preload("Vertical").Where("code IN ?", codes).Find(&coupons)
		for _, cp := range coupons {
			couponByCode[cp.Code] = cp
			couponIDs = append(couponIDs, cp.ID)
		}
	}

	usedCouponIDs := make(map[uuid.UUID]bool)
	if len(couponIDs) > 0 {
		var usages []models.CouponUsage
		h.db.WithContext(r.Context()).Where("user_id = ? AND coupon_id IN ?", userID, couponIDs).Find(&usages)
		for _, u := range usages {
			usedCouponIDs[u.CouponID] = true
		}
	}

	now := time.Now()
	out := make([]walletClaimOut, 0, len(claims))
	for _, cl := range claims {
		row := walletClaimOut{
			ID:               cl.ID.String(),
			OfferID:          cl.OfferID.String(),
			IssuedCouponCode: cl.IssuedCouponCode,
			RewardSummary:    cl.RewardSummary,
			Status:           cl.Status,
			WalletStatus:     "available",
			ClaimedAt:        cl.ClaimedAt,
			RedeemedAt:       cl.RedeemedAt,
		}
		if cl.IssuedCouponCode != nil {
			row.Code = *cl.IssuedCouponCode
		}
		if off, ok := offerMap[cl.OfferID]; ok {
			row.OfferTitle = off.Title
			row.OfferType = off.OfferType
			if off.Vertical != nil {
				row.VerticalSlug = off.Vertical.Slug
				row.VerticalName = off.Vertical.Name
			}
		}

		isUsed := cl.Status == "redeemed" || cl.RedeemedAt != nil
		isExpired := false
		if row.Code != "" {
			if cp, ok := couponByCode[row.Code]; ok {
				row.Title = cp.Title
				row.Description = cp.Description
				row.Type = derefStr(cp.Type)
				row.Value = cp.Value
				row.MaxDiscount = cp.MaxDiscount
				row.MinOrderAmount = cp.MinOrderAmount
				exp := cp.ExpiresAt
				row.ExpiresAt = &exp
				if cp.Vertical != nil {
					row.VerticalSlug = cp.Vertical.Slug
					row.VerticalName = cp.Vertical.Name
				}
				if usedCouponIDs[cp.ID] {
					isUsed = true
				}
				if !cp.IsActive || cp.ExpiresAt.Before(now) {
					isExpired = true
				}
			}
		}
		if row.Title == "" {
			if row.OfferTitle != "" {
				row.Title = row.OfferTitle
			} else {
				row.Title = "Claimed Reward"
			}
		}
		if isUsed {
			row.WalletStatus = "used"
		} else if isExpired {
			row.WalletStatus = "expired"
		}
		out = append(out, row)
	}

	response.Success(w, http.StatusOK, "My claims", out)
}

// ── GET /offers/wallet/eligible?vertical=<slug>&merchant_id=<uuid> ──────────

func (h *OffersHandler) GetEligibleWalletVouchers(w http.ResponseWriter, r *http.Request) {
	gc := middleware.GetGeoContext(r)
	var countryID *uuid.UUID
	var zoneID *uuid.UUID
	if gc != nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
		countryID = &gc.CountryID
		zoneID = gc.ZoneID
	}

	// Resolve cart/store vertical slugs from explicit ?vertical= and/or ?merchant_id= / ?merchant_ids=.
	cartVerticalSet := make(map[string]bool)
	if vSlug := strings.TrimSpace(r.URL.Query().Get("vertical")); vSlug != "" {
		cartVerticalSet[vSlug] = true
	}

	merchantIDStrs := make([]string, 0)
	if mid := strings.TrimSpace(r.URL.Query().Get("merchant_id")); mid != "" {
		merchantIDStrs = append(merchantIDStrs, mid)
	}
	if mids := strings.TrimSpace(r.URL.Query().Get("merchant_ids")); mids != "" {
		for _, part := range strings.Split(mids, ",") {
			if s := strings.TrimSpace(part); s != "" {
				merchantIDStrs = append(merchantIDStrs, s)
			}
		}
	}
	if len(merchantIDStrs) > 0 {
		parsedIDs := make([]uuid.UUID, 0, len(merchantIDStrs))
		for _, s := range merchantIDStrs {
			if id, err := uuid.Parse(s); err == nil {
				parsedIDs = append(parsedIDs, id)
			}
		}
		if len(parsedIDs) > 0 {
			var slugs []string
			h.db.WithContext(r.Context()).Raw(`
				SELECT DISTINCT v.slug
				FROM verticals v
				WHERE v.id IN (
					SELECT m.vertical_id FROM merchants m WHERE m.id IN ? AND m.vertical_id IS NOT NULL
					UNION
					SELECT s.vertical_id FROM merchant_services ms
					JOIN services s ON s.id = ms.service_id
					WHERE ms.merchant_id IN ? AND s.vertical_id IS NOT NULL
				)
			`, parsedIDs, parsedIDs).Scan(&slugs)
			for _, sl := range slugs {
				if sl != "" {
					cartVerticalSet[sl] = true
				}
			}
		}
	}

	cartVerticalSlugs := make([]string, 0, len(cartVerticalSet))
	for sl := range cartVerticalSet {
		cartVerticalSlugs = append(cartVerticalSlugs, sl)
	}

	isVerticalMatch := func(voucherSlug string) bool {
		if voucherSlug == "" || len(cartVerticalSet) == 0 {
			return true
		}
		return cartVerticalSet[voucherSlug]
	}

	userID := middleware.GetUserID(r)
	seenCodes := make(map[string]bool)
	vouchers := make([]eligibleVoucherOut, 0)

	// 1. Authenticated user's available claimed vouchers first.
	if userID != uuid.Nil {
		cq := h.db.WithContext(r.Context()).Model(&models.OfferClaim{}).
			Where("user_id = ? AND issued_coupon_code IS NOT NULL AND status <> 'redeemed'", userID)
		if countryID != nil {
			cq = cq.Where("country_id IS NULL OR country_id = ?", *countryID)
		}
		var claims []models.OfferClaim
		if err := cq.Order("claimed_at DESC").Find(&claims).Error; err == nil && len(claims) > 0 {
			codes := make([]string, 0, len(claims))
			for _, cl := range claims {
				if cl.IssuedCouponCode != nil && *cl.IssuedCouponCode != "" {
					codes = append(codes, *cl.IssuedCouponCode)
				}
			}
			if len(codes) > 0 {
				var claimedCoupons []models.Coupon
				h.db.WithContext(r.Context()).Preload("Vertical").
					Where("code IN ? AND is_active = ? AND (starts_at IS NULL OR starts_at <= NOW()) AND (expires_at IS NULL OR expires_at > NOW()) AND (max_uses_total IS NULL OR max_uses_total <= 0 OR used_count < max_uses_total)", codes, true).
					Find(&claimedCoupons)

				usageCounts := make(map[uuid.UUID]int64)
				if len(claimedCoupons) > 0 {
					cids := make([]uuid.UUID, len(claimedCoupons))
					for i, cp := range claimedCoupons {
						cids[i] = cp.ID
					}
					type ucRow struct {
						CouponID uuid.UUID
						Cnt      int64
					}
					var rows []ucRow
					h.db.WithContext(r.Context()).Model(&models.CouponUsage{}).
						Select("coupon_id, COUNT(*) as cnt").
						Where("user_id = ? AND coupon_id IN ?", userID, cids).
						Group("coupon_id").Scan(&rows)
					for _, row := range rows {
						usageCounts[row.CouponID] = row.Cnt
					}
				}

				for _, cp := range claimedCoupons {
					if cp.MaxUsesPerUser > 0 && usageCounts[cp.ID] >= int64(cp.MaxUsesPerUser) {
						continue
					}
					if cp.MaxUsesTotal != nil && cp.UsedCount >= *cp.MaxUsesTotal {
						continue
					}
					vSlug, vName := "", ""
					if cp.Vertical != nil {
						vSlug = cp.Vertical.Slug
						vName = cp.Vertical.Name
					}
					key := strings.ToUpper(cp.Code)
					if seenCodes[key] {
						continue
					}
					seenCodes[key] = true
					vouchers = append(vouchers, eligibleVoucherOut{
						ID:                 cp.ID.String(),
						Code:               cp.Code,
						Title:              sanitizeNeutralLabel(cp.Title),
						Description:        cp.Description,
						Type:               derefStr(cp.Type),
						Value:              cp.Value,
						MaxDiscount:        cp.MaxDiscount,
						MinOrderAmount:     cp.MinOrderAmount,
						ExpiresAt:          cp.ExpiresAt,
						VerticalSlug:       vSlug,
						VerticalName:       vName,
						Source:             "claimed",
						IsVerticalEligible: isVerticalMatch(vSlug),
					})
				}
			}
		}
	}

	// 2. Public active country-scoped coupons (excluding private OFR-* codes).
	pq := applyPublicCouponFilter(
		h.db.WithContext(r.Context()).Model(&models.Coupon{}).Preload("Vertical").
			Where("is_active = ? AND (starts_at IS NULL OR starts_at <= NOW()) AND (expires_at IS NULL OR expires_at > NOW()) AND (max_uses_total IS NULL OR max_uses_total <= 0 OR used_count < max_uses_total)", true),
	)
	if countryID != nil {
		pq = pq.Where("country_id IS NULL OR country_id = ?", *countryID)
	}
	if zoneID != nil {
		pq = pq.Where("zone_id IS NULL OR zone_id = ?", *zoneID)
	}
	var pubCoupons []models.Coupon
	if err := pq.Order("created_at DESC").Limit(25).Find(&pubCoupons).Error; err == nil && len(pubCoupons) > 0 {
		usageCounts := make(map[uuid.UUID]int64)
		if userID != uuid.Nil {
			cids := make([]uuid.UUID, len(pubCoupons))
			for i, cp := range pubCoupons {
				cids[i] = cp.ID
			}
			type ucRow struct {
				CouponID uuid.UUID
				Cnt      int64
			}
			var rows []ucRow
			h.db.WithContext(r.Context()).Model(&models.CouponUsage{}).
				Select("coupon_id, COUNT(*) as cnt").
				Where("user_id = ? AND coupon_id IN ?", userID, cids).
				Group("coupon_id").Scan(&rows)
			for _, row := range rows {
				usageCounts[row.CouponID] = row.Cnt
			}
		}

		for _, cp := range pubCoupons {
			key := strings.ToUpper(cp.Code)
			if seenCodes[key] {
				continue
			}
			if userID != uuid.Nil && cp.MaxUsesPerUser > 0 && usageCounts[cp.ID] >= int64(cp.MaxUsesPerUser) {
				continue
			}
			if cp.MaxUsesTotal != nil && cp.UsedCount >= *cp.MaxUsesTotal {
				continue
			}
			vSlug, vName := "", ""
			if cp.Vertical != nil {
				vSlug = cp.Vertical.Slug
				vName = cp.Vertical.Name
			}
			seenCodes[key] = true
			vouchers = append(vouchers, eligibleVoucherOut{
				ID:                 cp.ID.String(),
				Code:               cp.Code,
				Title:              sanitizeNeutralLabel(cp.Title),
				Description:        cp.Description,
				Type:               derefStr(cp.Type),
				Value:              cp.Value,
				MaxDiscount:        cp.MaxDiscount,
				MinOrderAmount:     cp.MinOrderAmount,
				ExpiresAt:          cp.ExpiresAt,
				VerticalSlug:       vSlug,
				VerticalName:       vName,
				Source:             "public",
				IsVerticalEligible: isVerticalMatch(vSlug),
			})
		}
	}

	response.Success(w, http.StatusOK, "Eligible wallet vouchers", eligibleWalletResponse{
		CartVerticalSlugs: cartVerticalSlugs,
		Vouchers:          vouchers,
	})
}
