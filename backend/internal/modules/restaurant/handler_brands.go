package restaurant

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/lib/pq"
)

type merchantBrandRow struct {
	ID            uuid.UUID      `json:"id" gorm:"column:id"`
	Name          string         `json:"name" gorm:"column:name"`
	Slug          string         `json:"slug" gorm:"column:slug"`
	LogoURL       *string        `json:"logo_url,omitempty" gorm:"column:logo_url"`
	IsGlobal      bool           `json:"is_global" gorm:"column:is_global"`
	CountryID     *uuid.UUID     `json:"country_id,omitempty" gorm:"column:country_id"`
	VerticalSlug  string         `json:"vertical_slug" gorm:"column:vertical_slug"`
	VerticalSlugs pq.StringArray `json:"vertical_slugs" gorm:"column:vertical_slugs;type:text[]"`
	Status        string         `json:"status" gorm:"column:status"`
	IsActive      bool           `json:"is_active" gorm:"column:is_active"`
	CreatedAt     time.Time      `json:"created_at" gorm:"column:created_at"`
}

var merchantBrandSlugRe = regexp.MustCompile(`[^a-z0-9]+`)

func slugifyMerchantBrand(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = merchantBrandSlugRe.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func normalizeMerchantBrandVertical(raw string) string {
	v := strings.ToLower(strings.TrimSpace(raw))
	v = strings.ReplaceAll(v, "-", "_")
	switch v {
	case "", "all", "global":
		return ""
	case "restaurant", "cloud_kitchen", "bakery", "cafe", "cafe_tea", "fast_food", "sweet_shop", "dining", "dine_in", "catering":
		return "food"
	case "grocery", "supermarket", "super_store", "superstore", "mart", "convenience_store", "corner_shop", "pound_store", "fresh_market", "meat_fish":
		return "grocery_mart"
	case "medicine", "healthcare":
		return "pharmacy"
	default:
		return v
	}
}

func (h *RestaurantHandler) resolveMerchantVerticalSlugs(ctx context.Context, r *http.Request) []string {
	seen := map[string]bool{}
	add := func(raw string) {
		n := normalizeMerchantBrandVertical(raw)
		if n != "" && !seen[n] {
			seen[n] = true
		}
	}

	if qv := strings.TrimSpace(r.URL.Query().Get("vertical")); qv != "" {
		add(qv)
	}

	userID := middleware.GetUserID(r)
	db := h.service.GetDB()
	if userID != uuid.Nil && db != nil {
		if access, err := h.service.ResolveMerchantAccess(ctx, userID); err == nil && access != nil && access.MerchantID != uuid.Nil {
			var btype string
			_ = db.WithContext(ctx).Table("merchants").Select("COALESCE(business_type, '')").Where("id = ?", access.MerchantID).Scan(&btype).Error
			if btype != "" {
				add(btype)
			}
			var svcSlugs []string
			_ = db.WithContext(ctx).Raw(`
				SELECT DISTINCT COALESCE(v.slug, s.slug, '')
				FROM merchant_services ms
				JOIN services s ON s.id = ms.service_id
				LEFT JOIN verticals v ON v.id = s.vertical_id
				WHERE ms.merchant_id = ?
			`, access.MerchantID).Scan(&svcSlugs).Error
			for _, s := range svcSlugs {
				add(s)
			}
		}
	}

	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	return out
}

func (h *RestaurantHandler) resolveMerchantCountryID(ctx context.Context, r *http.Request) *uuid.UUID {
	if raw := strings.TrimSpace(r.URL.Query().Get("country_id")); raw != "" {
		if cid, err := uuid.Parse(raw); err == nil {
			return &cid
		}
	}
	userID := middleware.GetUserID(r)
	db := h.service.GetDB()
	if userID != uuid.Nil && db != nil {
		if access, err := h.service.ResolveMerchantAccess(ctx, userID); err == nil && access != nil && access.MerchantID != uuid.Nil {
			var cid *uuid.UUID
			if err := db.WithContext(ctx).Table("merchants").Select("country_id").Where("id = ?", access.MerchantID).Scan(&cid).Error; err == nil && cid != nil && *cid != uuid.Nil {
				return cid
			}
		}
	}
	return nil
}

// ListMyBrands handles GET /api/v1/restaurants/my/brands?q=...&country_id=...
// Brands are open across all verticals and scoped only by Global vs Merchant Country.
func (h *RestaurantHandler) ListMyBrands(w http.ResponseWriter, r *http.Request) {
	db := h.service.GetDB()
	if db == nil {
		response.Success(w, http.StatusOK, "Brands", []merchantBrandRow{})
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	countryID := h.resolveMerchantCountryID(r.Context(), r)

	var rows []merchantBrandRow
	tx := db.WithContext(r.Context()).
		Table("brands b").
		Select("b.id, b.name, b.slug, b.logo_url, b.is_global, b.country_id, b.vertical_slug, b.vertical_slugs, b.status, b.is_active, b.created_at").
		Where("b.is_active = true AND b.status = 'active'")
	if countryID != nil {
		tx = tx.Where("(b.is_global = true OR b.country_id = ?)", *countryID)
	}
	if q != "" {
		like := "%" + q + "%"
		tx = tx.Where("b.name ILIKE ? OR b.slug ILIKE ?", like, like)
	}
	if err := tx.Order("b.name ASC").Limit(250).Find(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load brands")
		return
	}
	if rows == nil {
		rows = []merchantBrandRow{}
	}
	for i := range rows {
		if rows[i].VerticalSlugs == nil {
			rows[i].VerticalSlugs = pq.StringArray{}
		}
	}
	response.Success(w, http.StatusOK, "Brands", rows)
}

// CreateMyBrand handles POST /api/v1/restaurants/my/brands
func (h *RestaurantHandler) CreateMyBrand(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name         string  `json:"name"`
		LogoURL      *string `json:"logo_url,omitempty"`
		VerticalSlug string  `json:"vertical_slug,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	name := strings.TrimSpace(req.Name)
	if len(name) < 2 || len(name) > 120 {
		response.Error(w, http.StatusBadRequest, "Brand name must be between 2 and 120 characters")
		return
	}
	slug := slugifyMerchantBrand(name)
	if slug == "" {
		response.Error(w, http.StatusBadRequest, "Invalid brand name")
		return
	}

	countryID := h.resolveMerchantCountryID(r.Context(), r)
	isGlobal := countryID == nil

	db := h.service.GetDB()
	var existing merchantBrandRow
	if err := db.WithContext(r.Context()).
		Table("brands b").
		Select("b.id, b.name, b.slug, b.logo_url, b.is_global, b.country_id, b.vertical_slug, b.vertical_slugs, b.status, b.is_active, b.created_at").
		Where("b.slug = ?", slug).First(&existing).Error; err == nil && existing.ID != uuid.Nil {
		if existing.VerticalSlugs == nil {
			existing.VerticalSlugs = pq.StringArray{}
		}
		response.Success(w, http.StatusOK, "Brand already exists", existing)
		return
	}

	created := merchantBrandRow{
		ID:            uuid.New(),
		Name:          name,
		Slug:          slug,
		LogoURL:       req.LogoURL,
		IsGlobal:      isGlobal,
		CountryID:     countryID,
		VerticalSlug:  "",
		VerticalSlugs: pq.StringArray{"all"},
		Status:        "active",
		IsActive:      true,
		CreatedAt:     time.Now().UTC(),
	}
	if err := db.WithContext(r.Context()).Exec(`
		INSERT INTO brands (id, name, slug, logo_url, is_global, country_id, vertical_slug, vertical_slugs, status, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, '', ARRAY['all']::text[], 'active', true, now(), now())
		ON CONFLICT (slug) DO UPDATE SET
			name = EXCLUDED.name,
			is_active = true,
			status = 'active',
			updated_at = now()
	`, created.ID, created.Name, created.Slug, created.LogoURL, created.IsGlobal, created.CountryID).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create brand")
		return
	}
	_ = db.WithContext(r.Context()).
		Table("brands b").
		Select("b.id, b.name, b.slug, b.logo_url, b.is_global, b.country_id, b.vertical_slug, b.vertical_slugs, b.status, b.is_active, b.created_at").
		Where("b.slug = ?", slug).First(&created).Error
	if created.VerticalSlugs == nil {
		created.VerticalSlugs = pq.StringArray{}
	}
	response.Success(w, http.StatusCreated, "Brand created", created)
}
