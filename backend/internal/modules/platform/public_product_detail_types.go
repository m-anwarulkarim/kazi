package platform

import (
	"encoding/json"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

// sqlNotFoodRestaurantMerchant excludes cooked-food restaurant verticals from general non-food product rails.
const sqlNotFoodRestaurantMerchant = `LOWER(COALESCE(m.business_type, '')) NOT IN ('food', 'food_delivery', 'restaurant', 'restaurants', 'dine-in', 'dine_in', 'bakery-cafe', 'bakery_cafe', 'cloud_kitchen', 'cafe', 'bakery')`

// IsFoodRestaurantVertical returns true when a merchant vertical or service slug represents a cooked-food restaurant.
func IsFoodRestaurantVertical(vertical, serviceSlug string) bool {
	check := func(v string) bool {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "food", "food_delivery", "restaurant", "restaurants", "dine-in", "dine_in", "bakery-cafe", "bakery_cafe", "cloud_kitchen", "cafe", "bakery":
			return true
		default:
			return false
		}
	}
	return check(vertical) || check(serviceSlug)
}

// RelatedRailsLimits returns (moreFromStoreLimit, similarProductsLimit).
// Food items strictly isolate to the single restaurant (12 same-store dishes, 0 outside similar products).
func RelatedRailsLimits(isFood bool) (int, int) {
	if isFood {
		return 12, 0
	}
	return 8, 8
}

type PublicProductDTO struct {
	ID                   uuid.UUID       `json:"id"`
	Name                 string          `json:"name"`
	NameBn               string          `json:"name_bn,omitempty"`
	ShortName            string          `json:"short_name,omitempty"`
	SKU                  string          `json:"sku,omitempty"`
	CategoryID           *uuid.UUID      `json:"category_id,omitempty"`
	CategoryName         string          `json:"category_name,omitempty"`
	BrandName            string          `json:"brand_name,omitempty"`
	Description          string          `json:"description,omitempty"`
	DescriptionBn        string          `json:"description_bn,omitempty"`
	AIDescription        string          `json:"ai_description,omitempty"`
	PriceMinor           int64           `json:"price_minor"`
	PriceMajor           float64         `json:"price_major"`
	CompareAtPriceMinor  int64           `json:"compare_at_price_minor,omitempty"`
	DiscountPct          int             `json:"discount_pct,omitempty"`
	Currency             string          `json:"currency"`
	Unit                 string          `json:"unit,omitempty"`
	UnitValue            float64         `json:"unit_value,omitempty"`
	ImageURLs            []string        `json:"image_urls"`
	VideoURL             string          `json:"video_url,omitempty"`
	ReelID               *uuid.UUID      `json:"reel_id,omitempty"`
	IsAvailable          bool            `json:"is_available"`
	IsFeatured           bool            `json:"is_featured"`
	TrackStock           bool            `json:"track_stock"`
	StockQuantity        int             `json:"stock_quantity"`
	DietaryTags          []string        `json:"dietary_tags"`
	Allergens            []string        `json:"allergens"`
	RequiresPrescription bool            `json:"requires_prescription"`
	GenericName          string          `json:"generic_name,omitempty"`
	DosageStrength       string          `json:"dosage_strength,omitempty"`
	DiscountMode         string          `json:"discount_mode,omitempty"`
	DiscountTiers        json.RawMessage `json:"discount_tiers,omitempty"`
	DiscountStartsAt     *time.Time      `json:"discount_starts_at,omitempty"`
	DiscountEndsAt       *time.Time      `json:"discount_ends_at,omitempty"`
}

type PublicProductMerchantDTO struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Slug        string     `json:"slug"`
	LogoURL     string     `json:"logo_url,omitempty"`
	BannerURL   string     `json:"banner_url,omitempty"`
	Vertical    string     `json:"vertical"`
	Rating      float64    `json:"rating"`
	ReviewCount int64      `json:"review_count"`
	Address     string     `json:"address,omitempty"`
	City        string     `json:"city,omitempty"`
	Lat         float64    `json:"lat,omitempty"`
	Lng         float64    `json:"lng,omitempty"`
	DistanceKm  *float64   `json:"distance_km,omitempty"`
	ETALabel    string     `json:"eta_label"`
	IsOpen      bool       `json:"is_open"`
	Currency    string     `json:"currency"`
	CountryID   *uuid.UUID `json:"country_id,omitempty"`
	CountryCode string     `json:"country_code,omitempty"`
	ZoneID      *uuid.UUID `json:"zone_id,omitempty"`
}

type PublicModifierOptionDTO struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	NameBn          string    `json:"name_bn,omitempty"`
	PriceDeltaMinor int64     `json:"price_delta_minor"`
	PriceDeltaMajor float64   `json:"price_delta_major"`
	IsDefault       bool      `json:"is_default"`
	IsAvailable     bool      `json:"is_available"`
}

type PublicModifierGroupDTO struct {
	ID            uuid.UUID                 `json:"id"`
	Name          string                    `json:"name"`
	NameBn        string                    `json:"name_bn,omitempty"`
	IsRequired    bool                      `json:"is_required"`
	SelectionType string                    `json:"selection_type"`
	MinSelect     int                       `json:"min_select"`
	MaxSelect     int                       `json:"max_select"`
	Options       []PublicModifierOptionDTO `json:"options"`
}

type PublicAddonDTO struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	NameBn     string    `json:"name_bn,omitempty"`
	PriceMinor int64     `json:"price_minor"`
	PriceMajor float64   `json:"price_major"`
	ImageURL   string    `json:"image_url,omitempty"`
}

type PublicVariantDTO struct {
	ID                  uuid.UUID       `json:"id"`
	Name                string          `json:"name"`
	SKU                 string          `json:"sku,omitempty"`
	Attributes          json.RawMessage `json:"attributes,omitempty"`
	PriceMinor          int64           `json:"price_minor"`
	PriceMajor          float64         `json:"price_major"`
	CompareAtPriceMinor int64           `json:"compare_at_price_minor,omitempty"`
	StockQuantity       int             `json:"stock_quantity"`
	IsAvailable         bool            `json:"is_available"`
	ImageURL            string          `json:"image_url,omitempty"`
}

// MinorToMajor safely converts minor integer currency units to 2-decimal major units.
func MinorToMajor(minor int64) float64 {
	return math.Round(float64(minor)) / 100.0
}

// ComputeDiscountPct computes the integer discount percentage when compare_at_price > price.
func ComputeDiscountPct(priceMinor, compareAtMinor int64) int {
	if compareAtMinor <= priceMinor || compareAtMinor <= 0 || priceMinor < 0 {
		return 0
	}
	pct := int(math.Round(float64(compareAtMinor-priceMinor) * 100.0 / float64(compareAtMinor)))
	if pct < 1 {
		return 0
	}
	if pct > 99 {
		return 99
	}
	return pct
}

// ApplyPinnedAndFeaturedPriority orders pinned product IDs first (in exact pinned order),
// followed by featured products (by sort_order ASC), preserving relative order of remaining items.
func ApplyPinnedAndFeaturedPriority(cands []homeProduct, pinnedIDs []uuid.UUID, featuredOrder map[uuid.UUID]int) []homeProduct {
	if len(cands) <= 1 {
		return cands
	}
	pinRank := make(map[uuid.UUID]int, len(pinnedIDs))
	for i, id := range pinnedIDs {
		if id != uuid.Nil {
			if _, exists := pinRank[id]; !exists {
				pinRank[id] = i
			}
		}
	}
	out := make([]homeProduct, len(cands))
	copy(out, cands)
	sort.SliceStable(out, func(i, j int) bool {
		pi, okPi := pinRank[out[i].ID]
		pj, okPj := pinRank[out[j].ID]
		if okPi || okPj {
			if okPi && okPj {
				return pi < pj
			}
			return okPi
		}
		fi, okFi := featuredOrder[out[i].ID]
		fj, okFj := featuredOrder[out[j].ID]
		if okFi || okFj {
			if okFi && okFj && fi != fj {
				return fi < fj
			}
			if okFi != okFj {
				return okFi
			}
		}
		return false
	})
	return out
}
