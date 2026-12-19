package admin

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

type MetricStat struct {
	Value      string  `json:"value"`
	Label      string  `json:"label"`
	ChangeText string  `json:"change_text"`
	IsPositive bool    `json:"is_positive"`
	RawNumber  float64 `json:"raw_number"`
}

type CourierBannerData struct {
	Provider        string   `json:"provider"`
	AvailableBal    float64  `json:"available_bal"`
	TodayBookings   int64    `json:"today_bookings"`
	InTransit       int64    `json:"in_transit"`
	DeliveredToday  int64    `json:"delivered_today"`
	NetCODAmount    float64  `json:"net_cod_amount"`
	LastSyncedAt    string   `json:"last_synced_at"`
	APIConnected    bool     `json:"api_connected"`
	Mode            string   `json:"mode"`
	ActiveProviders []string `json:"active_providers"`
}

type DailySalesPoint struct {
	Date   string  `json:"date"`
	Day    string  `json:"day"`
	Sales  float64 `json:"sales"`
	Orders int64   `json:"orders"`
}

type StatusCount struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
	Color  string `json:"color"`
}

type RecentOrderItem struct {
	ID             uuid.UUID  `json:"id"`
	OrderNumber    string     `json:"order_number"`
	CustomerName   string     `json:"customer_name"`
	CustomerPhone  string     `json:"customer_phone"`
	MerchantName   string     `json:"merchant_name"`
	RestaurantName string     `json:"restaurant_name,omitempty"`
	TotalAmount    float64    `json:"total_amount"`
	GrandTotal     float64    `json:"grand_total,omitempty"`
	PaymentMethod  string     `json:"payment_method"`
	PaymentStatus  string     `json:"payment_status"`
	Status         string     `json:"status"`
	OrderType      string     `json:"order_type"`
	CallStatus     string     `json:"call_status"`
	DriverID       *uuid.UUID `json:"driver_id,omitempty"`
	DriverName     string     `json:"driver_name,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`

	DeliveryLat         *float64   `json:"delivery_lat,omitempty"`
	DeliveryLng         *float64   `json:"delivery_lng,omitempty"`
	RiderLat            *float64   `json:"rider_lat,omitempty"`
	RiderLng            *float64   `json:"rider_lng,omitempty"`
	RiderLocationUpdate *time.Time `json:"rider_location_updated_at,omitempty"`

	ItemImages   []string `json:"item_images,omitempty"`
	ItemsSummary string   `json:"items_summary,omitempty"`
}

type OverviewScope struct {
	CountryID      *uuid.UUID
	CountryCode    string
	CurrencyCode   string
	CurrencySymbol string
	Timezone       string
}

type AdminOverviewResponse struct {
	CurrencyCode       string            `json:"currency_code"`
	CurrencySymbol     string            `json:"currency_symbol"`
	Timezone           string            `json:"timezone"`
	TotalRevenue       MetricStat        `json:"total_revenue"`
	PlatformCommission MetricStat        `json:"platform_commission"`
	ActiveStores       MetricStat        `json:"active_stores"`
	OnlineDrivers      MetricStat        `json:"online_drivers"`
	OnlineRiders       MetricStat        `json:"online_riders"`
	CourierBanner      CourierBannerData `json:"courier_banner"`
	SalesTrend         []DailySalesPoint `json:"sales_trend"`
	StatusBreakdown    []StatusCount     `json:"status_breakdown"`
	RecentOrders       []RecentOrderItem `json:"recent_orders"`
}

type OrderListQuery struct {
	CountryID     *uuid.UUID `json:"country_id,omitempty"`
	Status        string     `json:"status"`
	Search        string     `json:"search"`
	PaymentMethod string     `json:"payment_method"`
	PaymentStatus string     `json:"payment_status"`
	MerchantID    string     `json:"merchant_id"`
	DateFrom      string     `json:"date_from"`
	DateTo        string     `json:"date_to"`
	Page          int        `json:"page"`
	Limit         int        `json:"limit"`
	IsExport      bool       `json:"is_export"`
	// Archived: false (default) hides archived orders, true lists only archived ones.
	Archived bool `json:"archived"`
}

type OrderListResponse struct {
	Orders      []RecentOrderItem `json:"orders"`
	Total       int64             `json:"total"`
	Page        int               `json:"page"`
	Limit       int               `json:"limit"`
	TotalPages  int               `json:"total_pages"`
	CountsByTab map[string]int64  `json:"counts_by_tab"`
}

type OrderItemDetail struct {
	ID         uuid.UUID  `json:"id"`
	ProductID  *uuid.UUID `json:"product_id,omitempty"`
	ItemName   string     `json:"item_name"`
	ImageURL   string     `json:"image_url,omitempty"`
	Quantity   int        `json:"quantity"`
	UnitPrice  float64    `json:"unit_price"`
	Subtotal   float64    `json:"subtotal"`
	AddonsText string     `json:"addons_text"`
}

type DriverSummary struct {
	ID            uuid.UUID `json:"id"`
	FullName      string    `json:"full_name"`
	Phone         string    `json:"phone"`
	VehicleType   string    `json:"vehicle_type"`
	VehicleNumber string    `json:"vehicle_number"`
	Status        string    `json:"status"`
	RatingAvg     float64   `json:"rating_avg"`
}

type OrderStatusHistoryItem struct {
	ID            uuid.UUID `json:"id"`
	Status        string    `json:"status"`
	ChangedByRole string    `json:"changed_by_role"`
	Note          string    `json:"note"`
	CreatedAt     time.Time `json:"created_at"`
}

type CustomerFraudProfile struct {
	TotalOrders int64   `json:"total_orders"`
	ReturnCount int64   `json:"return_count"`
	ReturnRate  float64 `json:"return_rate"`
	RiskLevel   string  `json:"risk_level"`
	RiskColor   string  `json:"risk_color"`
	IsVIP       bool    `json:"is_vip"`
	VisitorIP   string  `json:"visitor_ip,omitempty"`
	UserAgent   string  `json:"user_agent,omitempty"`
}

type AdminOrderDetailResponse struct {
	ID                uuid.UUID                `json:"id"`
	OrderNumber       string                   `json:"order_number"`
	Archived          bool                     `json:"archived"`
	Status            string                   `json:"status"`
	OrderType         string                   `json:"order_type"`
	Subtotal          float64                  `json:"subtotal"`
	ItemsTotal        float64                  `json:"items_total"`
	DeliveryFee       float64                  `json:"delivery_fee"`
	ServiceFee        float64                  `json:"service_fee"`
	PlatformFee       float64                  `json:"platform_fee"`
	TaxAmount         float64                  `json:"tax_amount"`
	Discount          float64                  `json:"discount"`
	DiscountAmount    float64                  `json:"discount_amount"`
	PromoCode         string                   `json:"promo_code,omitempty"`
	Tip               float64                  `json:"tip"`
	RiderTip          float64                  `json:"rider_tip"`
	TotalAmount       float64                  `json:"total_amount"`
	GrandTotal        float64                  `json:"grand_total"`
	PaymentMethod     string                   `json:"payment_method"`
	PaymentStatus     string                   `json:"payment_status"`
	DeliveryAddress   string                   `json:"delivery_address"`
	DeliveryNotes     string                   `json:"delivery_notes"`
	CancelReason      string                   `json:"cancel_reason,omitempty"`
	CancelledBy       string                   `json:"cancelled_by,omitempty"`
	DriverID          *uuid.UUID               `json:"driver_id,omitempty"`
	Driver            *DriverSummary           `json:"driver,omitempty"`
	CallStatus        string                   `json:"call_status"`
	StaffNotes        string                   `json:"staff_notes"`
	HandoverPIN       string                   `json:"handover_pin"`
	DeliveryOTP       string                   `json:"delivery_otp"`
	ScheduledAt       *time.Time               `json:"scheduled_at,omitempty"`
	CreatedAt         time.Time                `json:"created_at"`
	Customer          CustomerFraudProfile     `json:"customer"`
	CustomerName      string                   `json:"customer_name"`
	CustomerPhone     string                   `json:"customer_phone"`
	CustomerEmail     string                   `json:"customer_email"`
	MerchantName      string                   `json:"merchant_name"`
	RestaurantName    string                   `json:"restaurant_name"`
	MerchantPhone     string                   `json:"merchant_phone"`
	RestaurantPhone   string                   `json:"restaurant_phone"`
	MerchantAddress   string                   `json:"merchant_address"`
	RestaurantAddress string                   `json:"restaurant_address"`
	Items             []OrderItemDetail        `json:"items"`
	StatusHistory     []OrderStatusHistoryItem `json:"status_history"`
	Metadata          map[string]interface{}   `json:"metadata,omitempty"`
	Consignment       *CourierConsignment      `json:"consignment,omitempty"`
}

type UpdateOrderStatusRequest struct {
	Status       string `json:"status" validate:"required"`
	CancelReason string `json:"cancel_reason"`
	Note         string `json:"note"`
	Force        bool   `json:"force,omitempty"`
}

type UpdatePaymentStatusRequest struct {
	PaymentStatus string `json:"payment_status" validate:"required"`
	Note          string `json:"note"`
}

type UpdateCallStatusRequest struct {
	CallStatus string `json:"call_status" validate:"required"`
	StaffNotes string `json:"staff_notes"`
}

// UpdateOrderFieldRequest backs the order-detail inline double-click-to-edit UI.
// Field may be: customer_name, customer_phone, delivery_address, delivery_note,
// delivery_fee, discount_amount, total_amount, payment_method.
type UpdateOrderFieldRequest struct {
	Field string `json:"field" validate:"required"`
	Value string `json:"value"`
}

type UpdateOrderItemRequest struct {
	Quantity int `json:"quantity" validate:"required,min=1"`
}

type BookCourierRequest struct {
	CourierProvider string  `json:"courier_provider"`
	CODAmount       float64 `json:"cod_amount"`
	CourierCharge   float64 `json:"courier_charge"`
	DeliveryZone    string  `json:"delivery_zone"`
	DeliveryNotes   string  `json:"delivery_notes"`
}

type AdminVariantOptionInput struct {
	Name          string  `json:"name"`
	NameBn        string  `json:"name_bn"`
	PriceModifier float64 `json:"price_modifier"` // major currency units
	IsDefault     bool    `json:"is_default"`
	IsAvailable   bool    `json:"is_available"`
}

type AdminVariantInput struct {
	Name       string                    `json:"name"`
	NameBn     string                    `json:"name_bn"`
	IsRequired bool                      `json:"is_required"`
	MinSelect  int                       `json:"min_select"`
	MaxSelect  int                       `json:"max_select"`
	Options    []AdminVariantOptionInput `json:"options"`
}

type AdminAddonInput struct {
	Name        string  `json:"name"`
	NameBn      string  `json:"name_bn"`
	Price       float64 `json:"price"` // major currency units
	IsAvailable bool    `json:"is_available"`
}

type AdminModifierOptionInput struct {
	Name        string `json:"name"`
	NameBn      string `json:"name_bn"`
	PriceDelta  int64  `json:"price_delta"` // minor currency units
	IsDefault   bool   `json:"is_default"`
	IsAvailable *bool  `json:"is_available"`
}

type AdminModifierGroupInput struct {
	Name          string                     `json:"name"`
	NameBn        string                     `json:"name_bn"`
	IsMandatory   bool                       `json:"is_mandatory"`
	SelectionType string                     `json:"selection_type"` // "single" | "multiple"
	MinSelect     int                        `json:"min_select"`
	MaxSelect     int                        `json:"max_select"`
	Options       []AdminModifierOptionInput `json:"options"`
}

type AdminSKUVariantInput struct {
	Name           string                 `json:"name"`
	Attributes     map[string]interface{} `json:"attributes,omitempty"`
	SKU            string                 `json:"sku,omitempty"`
	Barcode        string                 `json:"barcode,omitempty"`
	Price          float64                `json:"price"`
	CompareAtPrice float64                `json:"compare_at_price,omitempty"`
	CostPrice      float64                `json:"cost_price,omitempty"`
	StockQuantity  int                    `json:"stock_quantity"`
	IsAvailable    *bool                  `json:"is_available,omitempty"`
	ImageURL       string                 `json:"image_url,omitempty"`
}

type ProductFormInput struct {
	MerchantID           uuid.UUID                    `json:"merchant_id"`
	MerchantIDs          []uuid.UUID                  `json:"merchant_ids,omitempty"`
	CategoryID           *uuid.UUID                   `json:"category_id"`
	CategoryIDs          []uuid.UUID                  `json:"category_ids,omitempty"`
	Name                 string                       `json:"name" validate:"required,min=1,max=200"`
	NameBn               string                       `json:"name_bn"`
	ShortName            string                       `json:"short_name"`
	Description          string                       `json:"description"`
	DescriptionBn        string                       `json:"description_bn"`
	AIDescription        string                       `json:"ai_description"`
	SpiceLevel           string                       `json:"spice_level"`
	UnitID               *uuid.UUID                   `json:"unit_id"`
	ImageURL             string                       `json:"image_url"`
	ImageURLs            []string                     `json:"image_urls"`
	VideoURL             *string                      `json:"video_url,omitempty"`
	ReelID               *uuid.UUID                   `json:"reel_id,omitempty"`
	BasePrice            float64                      `json:"base_price" validate:"gte=0"`
	CompareAt            float64                      `json:"compare_at_price"`
	DiscountReason       string                       `json:"discount_reason"`
	DiscountMode         string                       `json:"discount_mode"`
	DiscountTiers        []models.ProductDiscountTier `json:"discount_tiers"`
	DiscountStartsAt     *string                      `json:"discount_starts_at"`
	DiscountEndsAt       *string                      `json:"discount_ends_at"`
	CostPrice            float64                      `json:"cost_price"`
	Currency             string                       `json:"currency"`
	SKU                  string                       `json:"sku"`
	Barcode              string                       `json:"barcode"`
	Brand                string                       `json:"brand"`
	BrandID              *uuid.UUID                   `json:"brand_id"`
	Unit                 string                       `json:"unit"`
	UnitValue            *float64                     `json:"unit_value"`
	StockQty             *int                         `json:"stock_quantity"`
	TrackStock           bool                         `json:"track_stock"`
	IsAvailable          bool                         `json:"is_available"`
	IsFeatured           bool                         `json:"is_featured"`
	PrepTimeMin          *int                         `json:"prep_time_min"`
	DietaryTags          []string                     `json:"dietary_tags"`
	Allergens            []string                     `json:"allergens"`
	SortOrder            int                          `json:"sort_order"`
	IsGlobalShippable    *bool                        `json:"is_global_shippable"`
	ShippingWeightGram   *int                         `json:"shipping_weight_gram"`
	ShippingCategory     string                       `json:"shipping_category"`
	ShelfLifeDays        *int                         `json:"shelf_life_days"`
	RequiresPrescription *bool                        `json:"requires_prescription"`
	GenericName          string                       `json:"generic_name"`
	DosageStrength       string                       `json:"dosage_strength"`
	StorageType          string                       `json:"storage_type"`
	WarrantyText         string                       `json:"warranty_text"`
	CountryOfOrigin      string                       `json:"country_of_origin"`
	GlobalPrice          *float64                     `json:"global_price"`
	GlobalCurrency       string                       `json:"global_currency"`
	Variants             *[]AdminVariantInput         `json:"variants"`
	SKUVariants          *[]AdminSKUVariantInput      `json:"sku_variants"`
	Addons               *[]AdminAddonInput           `json:"addons"`
	ModifierGroups       *[]AdminModifierGroupInput   `json:"modifier_groups"`
	Translations         json.RawMessage              `json:"translations,omitempty"`
	Slug                 string                       `json:"slug,omitempty"`
	MetaTitle            string                       `json:"meta_title,omitempty"`
	MetaDescription      string                       `json:"meta_description,omitempty"`
	MetaKeywords         []string                     `json:"meta_keywords,omitempty"`
}

type CategoryFormInput struct {
	MerchantID      uuid.UUID       `json:"merchant_id" validate:"required"`
	ParentID        *uuid.UUID      `json:"parent_id"`
	Name            string          `json:"name" validate:"required,min=2,max=100"`
	NameBn          string          `json:"name_bn"`
	Slug            string          `json:"slug"`
	IconURL         string          `json:"icon_url"`
	SortOrder       int             `json:"sort_order"`
	IsActive        bool            `json:"is_active"`
	IsLockedByAdmin *bool           `json:"is_locked_by_admin"`
	Translations    json.RawMessage `json:"translations,omitempty"`
	MetaTitle       string          `json:"meta_title,omitempty"`
	MetaDescription string          `json:"meta_description,omitempty"`
	MetaKeywords    []string        `json:"meta_keywords,omitempty"`
}

type StoreCategoryReorderItem struct {
	ID        uuid.UUID `json:"id" validate:"required"`
	SortOrder int       `json:"sort_order"`
}

type StoreCategoryReorderInput struct {
	Items []StoreCategoryReorderItem `json:"items" validate:"required,min=1"`
}

type BlockIPInput struct {
	IPAddress   string `json:"ip_address" validate:"required,ip"`
	PhoneNumber string `json:"phone_number"`
	BlockType   string `json:"block_type"`
	Reason      string `json:"reason" validate:"required,min=3"`
}

type BlockedIPItem struct {
	ID            uuid.UUID  `json:"id"`
	IPAddress     string     `json:"ip_address"`
	PhoneNumber   string     `json:"phone_number"`
	BlockType     string     `json:"block_type"`
	Reason        string     `json:"reason"`
	BlockedByID   *uuid.UUID `json:"blocked_by_id,omitempty"`
	BlockedByName string     `json:"blocked_by_name"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type SecurityStatsResponse struct {
	TotalBlockedIPs     int64      `json:"total_blocked_ips"`
	PermanentBlocks     int64      `json:"permanent_blocks"`
	AutoFraudBlocks     int64      `json:"auto_fraud_blocks"`
	ManualAdminBlocks   int64      `json:"manual_admin_blocks"`
	ThreatsBlockedToday int64      `json:"threats_blocked_today"`
	RedisWAFStatus      string     `json:"redis_waf_status"`
	LatestBlockedIP     string     `json:"latest_blocked_ip"`
	LatestBlockedAt     *time.Time `json:"latest_blocked_at"`
	TotalInspectedHits  int64      `json:"total_inspected_hits"`
}

type IPCheckResponse struct {
	IPAddress        string         `json:"ip_address"`
	IsBlocked        bool           `json:"is_blocked"`
	InRedisCache     bool           `json:"in_redis_cache"`
	BlockedRecord    *BlockedIPItem `json:"blocked_record,omitempty"`
	VisitorHitsCount int64          `json:"visitor_hits_count"`
	BotHitsCount     int64          `json:"bot_hits_count"`
	Location         string         `json:"location"`
	RiskScore        int            `json:"risk_score"`
	RiskLevel        string         `json:"risk_level"`
}

type SuspiciousIPCandidate struct {
	IPAddress  string    `json:"ip_address"`
	Location   string    `json:"location"`
	UserAgent  string    `json:"user_agent"`
	HitsCount  int64     `json:"hits_count"`
	IsBlocked  bool      `json:"is_blocked"`
	ReasonHint string    `json:"reason_hint"`
	LastSeenAt time.Time `json:"last_seen_at"`
}

type CourierSettingsInput struct {
	SteadfastAPIKey    string  `json:"steadfast_api_key"`
	SteadfastSecretKey string  `json:"steadfast_secret_key"`
	SteadfastBaseURL   string  `json:"steadfast_base_url"`
	DefaultNote        string  `json:"default_note"`
	DhakaCharge        float64 `json:"dhaka_charge"`
	OutsideDhakaCharge float64 `json:"outside_dhaka_charge"`
	WebhookSecret      string  `json:"webhook_secret"`
	Mode               string  `json:"mode,omitempty"`
	APIConnected       bool    `json:"api_connected"`
	WebhookURL         string  `json:"webhook_url,omitempty"`
}

// Activity, Visitor Analytics & Bot Activity DTOs & local models

type ActivityLog struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID     *uuid.UUID `gorm:"type:uuid;index" json:"user_id,omitempty"`
	UserName   string     `gorm:"size:100;not null" json:"user_name"`
	UserRole   string     `gorm:"size:50;not null;default:'admin'" json:"user_role"`
	Action     string     `gorm:"size:255;not null" json:"action"`
	Details    string     `gorm:"type:text;not null" json:"details"`
	EntityType string     `gorm:"size:50" json:"entity_type"`
	EntityID   string     `gorm:"size:100" json:"entity_id"`
	Badge      string     `gorm:"size:50" json:"badge"`
	BadgeColor string     `gorm:"size:100" json:"badge_color"`
	IPAddress  string     `gorm:"size:50" json:"ip_address"`
	CreatedAt  time.Time  `gorm:"index" json:"created_at"`
}

func (ActivityLog) TableName() string { return "activity_logs" }

type ActivityTimelinePoint struct {
	ISO         string  `json:"iso"` // YYYY-MM-DD, locale-neutral; clients format it themselves
	Date        string  `json:"date"`
	Count       int64   `json:"count"`
	Orders      int64   `json:"orders"`
	Activities  int64   `json:"activities"`
	Revenue     float64 `json:"revenue"`
	IsHighlight bool    `json:"is_highlight"`
	Amount      string  `json:"amount,omitempty"`
}

type ActivitySummary struct {
	OrdersCreated   int64   `json:"orders_created"`
	OrdersConfirmed int64   `json:"orders_confirmed"`
	OrdersDelivered int64   `json:"orders_delivered"`
	OrdersCancelled int64   `json:"orders_cancelled"`
	OrdersReturned  int64   `json:"orders_returned"`
	CallsVerified   int64   `json:"calls_verified"`
	TotalRevenue    float64 `json:"total_revenue"`
	TotalActivities int64   `json:"total_activities"`
}

type ActivityResponse struct {
	Activities []ActivityLog           `json:"activities"`
	Timeline   []ActivityTimelinePoint `json:"timeline"`
	Summary    ActivitySummary         `json:"summary"`
	Total      int64                   `json:"total"`

	// Additive fields (older clients ignore them).
	Previous *ActivitySummary    `json:"previous,omitempty"` // same-length period immediately before the range
	ByType   []ActivityTypeCount `json:"by_type"`
	Heatmap  [7][24]int          `json:"heatmap"` // [weekday Mon=0][hour] activity counts
	Actors   []ActivityActor     `json:"actors"`  // storewide scope only; feeds the actor filter
	Page     int                 `json:"page"`
	Limit    int                 `json:"limit"`
	HasMore  bool                `json:"has_more"`
	From     string              `json:"from"` // resolved range, RFC3339
	To       string              `json:"to"`
	Scope    string              `json:"scope"`
}

type ActivityTypeCount struct {
	Type  string `json:"type"`
	Count int64  `json:"count"`
}

type ActivityActor struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Role  string `json:"role"`
	Count int64  `json:"count"`
}

// ActivityQuery carries every filter of GET /admin/activities. Handlers validate it; the
// repository additionally treats every field as untrusted.
type ActivityQuery struct {
	Range      string // today | yesterday | 7days | 30days | this_month | custom
	From, To   string // YYYY-MM-DD, used when Range == "custom"
	Scope      string // "my" | "storewide"
	UserID     uuid.UUID
	Actor      string // optional user id filter (storewide only)
	EntityType string // optional, e.g. ORDER
	Search     string
	Page       int
	Limit      int
}

type VisitorLog struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	SessionID     string    `gorm:"size:100;index" json:"session_id"`
	IPAddress     string    `gorm:"size:50;index" json:"ip_address"`
	PathName      string    `gorm:"size:100" json:"path_name"`
	PathURL       string    `gorm:"size:255" json:"path_url"`
	EventType     string    `gorm:"size:50;default:'PAGEVIEW';index" json:"event_type"`
	Referrer      string    `gorm:"size:500;default:''" json:"referrer"`
	TrafficSource string    `gorm:"size:50;default:'Direct'" json:"traffic_source"`
	DeviceType    string    `gorm:"size:50;default:'Desktop'" json:"device_type"`
	Browser       string    `gorm:"size:100" json:"browser"`
	OS            string    `gorm:"size:100" json:"os"`
	Location      string    `gorm:"size:100;default:'Unknown'" json:"location"`
	Country       string    `gorm:"size:100;default:'Unknown'" json:"country"`
	IsBD          bool      `gorm:"default:false" json:"is_bd"`
	IsBot         bool      `gorm:"default:false;index" json:"is_bot"`
	IsBlocked     bool      `gorm:"default:false;index" json:"is_blocked"`
	DurationSec   int       `gorm:"default:0" json:"duration_sec"`
	CreatedAt     time.Time `gorm:"index" json:"created_at"`
}

func (VisitorLog) TableName() string { return "visitor_logs" }

type TrackAnalyticsRequest struct {
	SessionID     string `json:"session_id"`
	PathURL       string `json:"path_url"`
	PathName      string `json:"path_name"`
	EventType     string `json:"event_type"`
	Referrer      string `json:"referrer"`
	TrafficSource string `json:"traffic_source"`
	DurationSec   int    `json:"duration_sec"`
}

type DeviceBreakdownStat struct {
	Desktop    int64 `json:"desktop"`
	Mobile     int64 `json:"mobile"`
	Tablet     int64 `json:"tablet"`
	DesktopPct int   `json:"desktop_pct"`
	MobilePct  int   `json:"mobile_pct"`
	TabletPct  int   `json:"tablet_pct"`
}

type TrafficSourceStat struct {
	Name       string `json:"name"`
	Count      int64  `json:"count"`
	Percentage int    `json:"percentage"`
	Color      string `json:"color"`
}

type PopularPageStat struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	Views int64  `json:"views"`
}

type GeoLocationStat struct {
	Name       string `json:"name"`
	Country    string `json:"country"`
	Visitors   int64  `json:"visitors"`
	Percentage int    `json:"percentage"`
}

type FunnelStats struct {
	PVRaw       int64 `json:"pv_raw"`
	ContentRaw  int64 `json:"content_raw"`
	CartRaw     int64 `json:"cart_raw"`
	CheckoutRaw int64 `json:"checkout_raw"`
	OrderRaw    int64 `json:"order_raw"`
}

type VisitorStatsResponse struct {
	LiveOnlineCount     int64               `json:"live_online_count"`
	UniqueVisitorsCount int64               `json:"unique_visitors_count"`
	PageviewsCount      int64               `json:"pageviews_count"`
	ConversionRatePct   float64             `json:"conversion_rate_pct"`
	UniqueVisitors      string              `json:"unique_visitors"`
	Pageviews           string              `json:"pageviews"`
	ConversionRate      string              `json:"conversion_rate"`
	DeviceBreakdown     DeviceBreakdownStat `json:"device_breakdown"`
	Funnel              FunnelStats         `json:"funnel"` // Deprecated: use session_funnel
	TrafficSources      []TrafficSourceStat `json:"traffic_sources"`
	PopularPages        []PopularPageStat   `json:"popular_pages"`
	GeoLocations        []GeoLocationStat   `json:"geo_locations"`

	// Additive fields (older clients ignore them).
	SessionFunnel SessionFunnel       `json:"session_funnel"`
	OrdersPlaced  int64               `json:"orders_placed"`
	Previous      *VisitorPrevious    `json:"previous,omitempty"`
	Trend         []VisitorTrendPoint `json:"trend"`
	Engagement    VisitorEngagement   `json:"engagement"`
	Browsers      []NameShare         `json:"browsers"`
	OSList        []NameShare         `json:"os_list"`
	EntryPages    []EntryPageStat     `json:"entry_pages"`
	LiveNow       []LiveVisitor       `json:"live_now"`
	RangeFrom     string              `json:"range_from"`
	RangeTo       string              `json:"range_to"`
}

type BotActivityLog struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	BotName        string    `gorm:"size:100;index" json:"bot_name"`
	BotType        string    `gorm:"size:50;index" json:"bot_type"`
	IPAddress      string    `gorm:"size:50;index" json:"ip_address"`
	UserAgent      string    `gorm:"type:text" json:"user_agent"`
	PathURL        string    `gorm:"size:255" json:"path_url"`
	StatusCode     int       `gorm:"default:200" json:"status_code"`
	ResponseTimeMS int       `gorm:"default:45" json:"response_time_ms"`
	BandwidthKB    float64   `gorm:"type:numeric(10,2);default:12.4" json:"bandwidth_kb"`
	ActionTaken    string    `gorm:"size:50;default:'ALLOWED'" json:"action_taken"`
	CreatedAt      time.Time `gorm:"index" json:"created_at"`
}

func (BotActivityLog) TableName() string { return "bot_activity_logs" }

type BotCrawlerPolicy struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	BotKey          string    `gorm:"size:50;uniqueIndex;not null" json:"bot_key"`
	BotName         string    `gorm:"size:100;not null" json:"bot_name"`
	IsAllowed       bool      `gorm:"default:false" json:"is_allowed"`
	RateLimitPerMin int       `gorm:"default:60" json:"rate_limit_per_min"`
	Description     string    `gorm:"size:255" json:"description"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (BotCrawlerPolicy) TableName() string { return "bot_crawler_policies" }

type BotDailyPoint struct {
	Date      string `json:"date"`
	Visits    int64  `json:"visits"`
	HeightPct int    `json:"height_pct"`
}

type BotMetricsResponse struct {
	TotalVisits   int64           `json:"total_visits"`
	UniqueBots    int64           `json:"unique_bots"`
	SearchEngines int64           `json:"search_engines"`
	AICrawlers    int64           `json:"ai_crawlers"`
	Scrapers      int64           `json:"scrapers"`
	BlockedVisits int64           `json:"blocked_visits"`
	AllowedVisits int64           `json:"allowed_visits"`
	BandwidthKB   float64         `json:"bandwidth_kb"`
	Bandwidth     string          `json:"bandwidth"`
	DailyChart    []BotDailyPoint `json:"daily_chart"`
}

type UpdatePolicyInput struct {
	IsAllowed bool `json:"is_allowed"`
}

// Media Gallery & Duplicate Detection

type GalleryMedia struct {
	ID                uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Title             string     `gorm:"size:200;not null" json:"title"`
	FileName          string     `gorm:"size:255;not null" json:"file_name"`
	FileURL           string     `gorm:"size:500;not null" json:"file_url"`
	FileSizeBytes     int64      `gorm:"not null" json:"file_size_bytes"`
	FileSizeFormatted string     `gorm:"size:50" json:"file_size_formatted"`
	FileHash          string     `gorm:"size:64;index" json:"file_hash"`
	MimeType          string     `gorm:"size:100" json:"mime_type"`
	Dimensions        string     `gorm:"size:50" json:"dimensions"`
	SourceType        string     `gorm:"size:50;index;default:'MANUAL_UPLOAD'" json:"source_type"`
	SourceName        string     `gorm:"size:200" json:"source_name"`
	SourceID          *uuid.UUID `gorm:"type:uuid;index" json:"source_id,omitempty"`
	IsDuplicate       bool       `gorm:"default:false;index" json:"is_duplicate"`
	DuplicateOfID     *uuid.UUID `gorm:"type:uuid;index" json:"duplicate_of_id,omitempty"`
	DuplicateCount    int        `gorm:"default:0" json:"duplicate_count"`
	UploadedByID      *uuid.UUID `gorm:"type:uuid;index" json:"uploaded_by_id,omitempty"`
	UploadedByName    string     `gorm:"size:100" json:"uploaded_by_name"`
	CreatedAt         time.Time  `gorm:"index" json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

func (GalleryMedia) TableName() string { return "gallery_media" }

type GalleryStatsResponse struct {
	TotalImages        int64          `json:"total_images"`
	DuplicateCount     int64          `json:"duplicate_count"`
	TotalSizeBytes     int64          `json:"total_size_bytes"`
	TotalSizeFormatted string         `json:"total_size_formatted"`
	ProductCount       int64          `json:"product_count"`
	StoreCount         int64          `json:"store_count"`
	CategoryCount      int64          `json:"category_count"`
	BannerCount        int64          `json:"banner_count"`
	RecentDuplicates   []GalleryMedia `json:"recent_duplicates"`
}

type GalleryListQuery struct {
	Search        string     `json:"search"`
	SourceType    string     `json:"source_type"`
	DuplicateOnly bool       `json:"duplicate_only"`
	UploadedByID  *uuid.UUID `json:"-"`
	MerchantUserID *uuid.UUID `json:"-"`
	Page          int        `json:"page"`
	Limit         int        `json:"limit"`
}

type GalleryListResponse struct {
	Items      []GalleryMedia `json:"items"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	Limit      int            `json:"limit"`
	TotalPages int            `json:"total_pages"`
}

type UploadImageInput struct {
	Title             string     `json:"title"`
	FileName          string     `json:"file_name"`
	FileURL           string     `json:"file_url"`
	FileHash          string     `json:"file_hash"`
	FileSizeBytes     int64      `json:"file_size_bytes"`
	FileSizeFormatted string     `json:"file_size_formatted"`
	MimeType          string     `json:"mime_type"`
	Dimensions        string     `json:"dimensions"`
	SourceType        string     `json:"source_type"`
	SourceName        string     `json:"source_name"`
	SourceID          *uuid.UUID `json:"source_id"`
	Base64Data        string     `json:"base64_data"`
}

// Admin Stores CRUD & Global Categories DTOs

type AdminStoreZone struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type AdminStoreItem struct {
	ID                   uuid.UUID       `json:"id"`
	UserID               uuid.UUID       `json:"user_id"`
	BusinessName         string          `json:"business_name"`
	Slug                 string          `json:"slug"`
	BusinessType         *string         `json:"business_type,omitempty"`
	Description          *string         `json:"description,omitempty"`
	LogoURL              *string         `json:"logo_url,omitempty"`
	CoverImageURL        *string         `json:"cover_image_url,omitempty"`
	Phone                *string         `json:"phone,omitempty"`
	Email                *string         `json:"email,omitempty"`
	OwnerName            *string         `json:"owner_name,omitempty"`
	OwnerRole            *string         `json:"owner_role,omitempty"`
	OwnerPhone           *string         `json:"owner_phone,omitempty"`
	OwnerEmail           *string         `json:"owner_email,omitempty"`
	TaxID                *string         `json:"tax_id,omitempty"`
	VATRateOverride      *float64        `json:"vat_rate_override,omitempty"`
	FullAddress          *string         `json:"full_address,omitempty"`
	Postcode             *string         `json:"postcode,omitempty"`
	Latitude             *float64        `json:"latitude,omitempty"`
	Longitude            *float64        `json:"longitude,omitempty"`
	CityID               *uuid.UUID      `json:"city_id,omitempty"`
	ZoneID               *uuid.UUID      `json:"zone_id,omitempty"`
	CountryID            *uuid.UUID      `json:"country_id,omitempty"`
	Currency             string          `json:"currency"`
	CommissionRate       float64         `json:"commission_rate"`
	FreeDeliveryRadius   float64         `json:"free_delivery_radius"`
	FreeDeliveryMinOrder int64           `json:"free_delivery_min_order"`
	ExtraPerMileCharge   int64           `json:"extra_per_mile_charge"`
	MaxDeliveryRadius    *float64        `json:"max_delivery_radius,omitempty"`
	BankAccount          models.JSON     `json:"bank_account,omitempty"`
	IsVerified           bool            `json:"is_verified"`
	IsFeatured           bool            `json:"is_featured"`
	IsBusy               bool            `json:"is_busy"`
	Status               string          `json:"status"`
	RatingAvg            float64         `json:"rating_avg"`
	RatingCount          int             `json:"rating_count"`
	PrepTimeAvg          *int            `json:"prep_time_avg,omitempty"`
	AutoAcceptOrders     bool            `json:"auto_accept_orders"`
	KDSEnabled           bool            `json:"kds_enabled"`
	CreatedAt            time.Time       `json:"created_at"`
	UpdatedAt            time.Time       `json:"updated_at"`
	Zone                 *AdminStoreZone `json:"zone,omitempty"`
	ZoneName             string          `json:"zone_name"`
	CityName             string          `json:"city_name"`
	CategoryCount        int64           `json:"category_count"`
	ProductCount         int64           `json:"product_count"`
	OrderCount           int64           `json:"order_count"`
	AcceptanceRate       float64         `json:"acceptance_rate"`
	CancellationRate     float64         `json:"cancellation_rate"`
	CompletedOrders      int64           `json:"completed_orders"`
	GlobalCategoryIDs    []string        `json:"global_category_ids"`
	ServiceZoneIDs       []string        `json:"service_zone_ids"`
	// ServiceSlugs lists every service this store offers (merchant_services), e.g. a Superstore
	// offering both "grocery" and "pharmacy". BusinessType always stays the single primary one.
	ServiceSlugs        []string   `json:"service_ids"`
	PrimaryServiceIDs   []string   `json:"primary_service_ids,omitempty"`
	DrugLicenseNumber   *string    `json:"drug_license_number,omitempty"`
	BusinessModels      []string   `json:"business_models"`
	Landmark            *string    `json:"landmark,omitempty"`
	CODEnabled          bool       `json:"cod_enabled"`
	CODStatus           string     `json:"cod_status"`
	DineInEnabled       bool       `json:"dine_in_enabled"`
	DeliveryEnabled     bool       `json:"delivery_enabled"`
	PickupEnabled       bool       `json:"pickup_enabled"`
	BrandID             *uuid.UUID `json:"brand_id,omitempty"`
	BrandName           *string    `json:"brand_name,omitempty"`
	MetaTitle           *string    `json:"meta_title,omitempty"`
	MetaDescription     *string    `json:"meta_description,omitempty"`
	MetaKeywords        []string   `json:"meta_keywords"`
	PendingDocsFollowup bool       `json:"pending_docs_followup"`
}

type AdminStoreFormInput struct {
	BusinessName      string      `json:"business_name" validate:"required,min=2,max=200"`
	Slug              string      `json:"slug,omitempty"`
	BusinessType      string      `json:"business_type" validate:"required,min=2,max=64"`
	CountryID         *uuid.UUID  `json:"country_id,omitempty"`
	Currency          string      `json:"currency,omitempty"`
	Description       string      `json:"description"`
	Phone             string      `json:"phone"`
	Email             string      `json:"email"`
	OwnerName         string      `json:"owner_name"`
	OwnerEmail        string      `json:"owner_email,omitempty"`
	OwnerPhone        string      `json:"owner_phone,omitempty"`
	OwnerPassword     string      `json:"owner_password,omitempty"`
	TaxID             string      `json:"tax_id"`
	VATRateOverride   *float64    `json:"vat_rate_override,omitempty"`
	FullAddress       string      `json:"full_address"`
	Postcode          string      `json:"postcode"`
	CityName          string      `json:"city_name"`
	Latitude          *float64    `json:"latitude,omitempty"`
	Longitude         *float64    `json:"longitude,omitempty"`
	ZoneID            *uuid.UUID  `json:"zone_id"`
	CommissionRate    float64     `json:"commission_rate" validate:"gte=0,lte=60"`
	PrepTimeAvg       int         `json:"prep_time_avg" validate:"gte=1,lte=180"`
	Status            string      `json:"status" validate:"omitempty,oneof=pending active suspended closed"`
	IsVerified        *bool       `json:"is_verified"`
	IsFeatured        *bool       `json:"is_featured"`
	IsBusy            *bool       `json:"is_busy"`
	LogoURL           string      `json:"logo_url"`
	CoverImageURL     string      `json:"cover_image_url"`
	GlobalCategoryIDs []uuid.UUID `json:"global_category_ids"`
	ServiceZoneIDs    []uuid.UUID `json:"service_zone_ids"`
	// ServiceSlugs (wire name "service_ids" for parity with the frontend's getStoreFormSchema)
	// are service slugs such as "grocery"/"pharmacy", not UUIDs - resolved server-side against
	// the services table. nil means "leave merchant_services untouched" on update; a non-nil
	// (possibly empty) slice replaces the full set, same semantics as GlobalCategoryIDs.
	ServiceSlugs         []string               `json:"service_ids"`
	PrimaryServiceIDs    []string               `json:"primary_service_ids,omitempty"`
	DrugLicenseNumber    string                 `json:"drug_license_number"`
	BusinessModels       []string               `json:"business_models,omitempty"`
	Landmark             string                 `json:"landmark"`
	CODEnabled           *bool                  `json:"cod_enabled,omitempty"`
	CODStatus            string                 `json:"cod_status,omitempty" validate:"omitempty,oneof=disabled pending_approval approved rejected"`
	DineInEnabled        *bool                  `json:"dine_in_enabled,omitempty"`
	DeliveryEnabled      *bool                  `json:"delivery_enabled,omitempty"`
	PickupEnabled        *bool                  `json:"pickup_enabled,omitempty"`
	BrandID              *string                `json:"brand_id,omitempty"`
	FreeDeliveryRadius   *float64               `json:"free_delivery_radius,omitempty"`
	FreeDeliveryMinOrder *int64                 `json:"free_delivery_min_order,omitempty"`
	ExtraPerMileCharge   *int64                 `json:"extra_per_mile_charge,omitempty"`
	MaxDeliveryRadius    *float64               `json:"max_delivery_radius,omitempty"`
	BankAccount          map[string]interface{} `json:"bank_account,omitempty"`
	MetaTitle            string                 `json:"meta_title,omitempty"`
	MetaDescription      string                 `json:"meta_description,omitempty"`
	MetaKeywords         []string               `json:"meta_keywords,omitempty"`
	PendingDocsFollowup  *bool                  `json:"pending_docs_followup,omitempty"`
}

type AdminStoreZoneInput struct {
	ZoneID uuid.UUID `json:"zone_id" validate:"required"`
	Lat    *float64  `json:"lat,omitempty"`
	Lng    *float64  `json:"lng,omitempty"`
}

type AdminStoreStatusInput struct {
	Status string `json:"status" validate:"required,oneof=pending active suspended closed"`
}

type CuisineSuggestionInput struct {
	CategoryName   string `json:"category_name"`
	CategoryNameBn string `json:"category_name_bn"`
	SortOrder      int    `json:"sort_order"`
}

type AdminCuisineReorderItem struct {
	ID        uuid.UUID `json:"id" validate:"required"`
	SortOrder int       `json:"sort_order"`
	// SetParent=true re-parents the node (ParentID nil = move to top level); used by drag & drop.
	SetParent bool       `json:"set_parent,omitempty"`
	ParentID  *uuid.UUID `json:"parent_id,omitempty"`
}

type AdminCuisineReorderInput struct {
	Items []AdminCuisineReorderItem `json:"items" validate:"required,min=1"`
}

type GlobalCategoryItem struct {
	ID            uuid.UUID  `json:"id"`
	ParentID      *uuid.UUID `json:"parent_id,omitempty"`
	Name          string     `json:"name"`
	NameBn        string     `json:"name_bn"`
	Slug          string     `json:"slug"`
	IconURL       string     `json:"icon_url"`
	CoverURL      string     `json:"cover_url"`
	Description   string     `json:"description"`
	DescriptionBn string     `json:"description_bn"`
	ColorHex      string     `json:"color_hex"`
	SortOrder     int        `json:"sort_order"`
	IsActive      bool       `json:"is_active"`
	IsFeatured    bool       `json:"is_featured"`
	Vertical      string     `json:"vertical"`
	TaxonomyType  string     `json:"taxonomy_type"`
	// CountryID scopes a platform category/cuisine to one country; nil means Global (visible everywhere).
	CountryID                  *uuid.UUID               `json:"country_id,omitempty"`
	CountryCode                string                   `json:"country_code,omitempty"`
	VerticalID                 *uuid.UUID               `json:"vertical_id,omitempty"`
	VerticalName               string                   `json:"vertical_name,omitempty"`
	ServiceID                  *uuid.UUID               `json:"service_id,omitempty"`
	ServiceIDs                 json.RawMessage          `json:"service_ids,omitempty"`
	ServiceName                string                   `json:"service_name,omitempty"`
	AllowMerchantSubcategories bool                     `json:"allow_merchant_subcategories"`
	IsLockedByAdmin            bool                     `json:"is_locked_by_admin"`
	MetaTitle                  string                   `json:"meta_title,omitempty"`
	MetaDescription            string                   `json:"meta_description,omitempty"`
	MetaKeywords               json.RawMessage          `json:"meta_keywords,omitempty"`
	FilterAttributes           json.RawMessage          `json:"filter_attributes,omitempty"`
	StoreCount                 int64                    `json:"store_count"`
	Translations               json.RawMessage          `json:"translations,omitempty"`
	SuggestedCategories        []CuisineSuggestionInput `gorm:"-" json:"suggested_categories,omitempty"`
	Children                   []GlobalCategoryItem     `gorm:"-" json:"children,omitempty"`
}

type GlobalCategoryFormInput struct {
	ParentID      *uuid.UUID `json:"parent_id,omitempty"`
	Name          string     `json:"name" validate:"required,min=2,max=100"`
	NameBn        string     `json:"name_bn"`
	Slug          string     `json:"slug"`
	IconURL       string     `json:"icon_url"`
	CoverURL      string     `json:"cover_url"`
	Description   string     `json:"description"`
	DescriptionBn string     `json:"description_bn"`
	ColorHex      string     `json:"color_hex"`
	SortOrder     int        `json:"sort_order"`
	IsActive      bool       `json:"is_active"`
	IsFeatured    bool       `json:"is_featured"`
	Vertical      string     `json:"vertical"`
	TaxonomyType  string     `json:"taxonomy_type"`
	// Scope is "global" (visible in every country) or "country" (CountryID required). Omitted
	// defaults to "global" for backward compatibility with older clients.
	Scope                      string                   `json:"scope" validate:"omitempty,oneof=global country"`
	CountryID                  *uuid.UUID               `json:"country_id,omitempty"`
	VerticalID                 *uuid.UUID               `json:"vertical_id,omitempty"`
	ServiceID                  *uuid.UUID               `json:"service_id,omitempty"`
	ServiceIDs                 []uuid.UUID              `json:"service_ids,omitempty"`
	AllowMerchantSubcategories *bool                    `json:"allow_merchant_subcategories,omitempty"`
	IsLockedByAdmin            *bool                    `json:"is_locked_by_admin,omitempty"`
	MetaTitle                  string                   `json:"meta_title,omitempty"`
	MetaDescription            string                   `json:"meta_description,omitempty"`
	MetaKeywords               []string                 `json:"meta_keywords,omitempty"`
	FilterAttributes           []string                 `json:"filter_attributes,omitempty"`
	SuggestedCategories        []CuisineSuggestionInput `json:"suggested_categories,omitempty"`
	Translations               json.RawMessage          `json:"translations,omitempty"`
}

type GlobalCategoryFilter struct {
	TaxonomyType string // "category" | "cuisine" | "" (all)
	Vertical     string // optional vertical slug
	ServiceSlug  string // optional service slug
}

func ToPaisa(f float64) int64   { return int64(f * 100) }
func FromPaisa(p int64) float64 { return float64(p) / 100.0 }

type ReleaseDriverResult struct {
	DriverID          uuid.UUID `json:"driver_id"`
	DriverName        string    `json:"driver_name"`
	Status            string    `json:"status"`
	UnassignedOrders  int       `json:"unassigned_orders"`
	UnassignedParcels int       `json:"unassigned_parcels"`
	UnassignedRides   int       `json:"unassigned_rides"`
}

type UpdateDriverStatusInput struct {
	Status string `json:"status" validate:"required,oneof=online offline busy active inactive suspended"`
}

type DriverZoneRef struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	City      string    `json:"city,omitempty"`
	IsPrimary bool      `json:"is_primary"`
}

type DriverWaypointRef struct {
	ID            uuid.UUID  `json:"id"`
	ZoneID        *uuid.UUID `json:"zone_id,omitempty"`
	Label         string     `json:"label"`
	Note          string     `json:"note,omitempty"`
	Lat           float64    `json:"lat"`
	Lng           float64    `json:"lng"`
	SequenceOrder int        `json:"sequence_order"`
	Status        string     `json:"status"`
}

type LiveJobItem struct {
	Name          string `json:"name"`
	Quantity      int    `json:"quantity"`
	VariantOrUnit string `json:"variant_or_unit,omitempty"`
}

type LiveDriverActiveJob struct {
	ID             uuid.UUID     `json:"id"`
	Kind           string        `json:"kind"`     // "order" | "ride" | "parcel"
	JobType        string        `json:"job_type"` // "delivery" | "parcel" | "ride"
	Vertical       string        `json:"vertical"` // "food" | "grocery_mart" | "pharmacy" | "retail" | "parcel" | "ride"
	Ref            string        `json:"ref"`
	OrderNumber    string        `json:"order_number"`
	Status         string        `json:"status"`
	RouteSequence  int           `json:"route_sequence"`
	MerchantID     *uuid.UUID    `json:"merchant_id,omitempty"`
	MerchantName   string        `json:"merchant_name,omitempty"`
	PickupLabel    string        `json:"pickup_label"`
	PickupAddress  string        `json:"pickup_address,omitempty"`
	CustomerName   string        `json:"customer_name,omitempty"`
	CustomerPhone  string        `json:"customer_phone,omitempty"`
	DropoffLabel   string        `json:"dropoff_label"`
	DropoffAddress string        `json:"dropoff_address,omitempty"`
	PickupLat      *float64      `json:"pickup_lat,omitempty"`
	PickupLng      *float64      `json:"pickup_lng,omitempty"`
	DropoffLat     *float64      `json:"dropoff_lat,omitempty"`
	DropoffLng     *float64      `json:"dropoff_lng,omitempty"`
	TotalAmount    int64         `json:"total_amount"`
	Currency       string        `json:"currency"`
	PaymentMethod  string        `json:"payment_method,omitempty"`
	PaymentStatus  string        `json:"payment_status,omitempty"`
	ItemCount      int           `json:"item_count"`
	Items          []LiveJobItem `json:"items"`
	Href           string        `json:"href"`
}

type LiveDriverItem struct {
	models.Driver
	AvatarURL        string                `json:"avatar_url,omitempty"`
	WorkingZones     []DriverZoneRef       `json:"working_zones"`
	PlannedWaypoints []DriverWaypointRef   `json:"planned_waypoints"`
	ActiveTotal      int                   `json:"active_total"`
	MaxCapacity      int                   `json:"max_capacity"`
	LiveStatus       string                `json:"live_status"`
	IsReturningHome  bool                  `json:"is_returning_home"`
	ActiveJobs       []LiveDriverActiveJob `json:"active_jobs"`
}

type AdminUpdateDriverInput struct {
	FullName            *string                `json:"full_name,omitempty"`
	Phone               *string                `json:"phone,omitempty"`
	Email               *string                `json:"email,omitempty"`
	AvatarURL           *string                `json:"avatar_url,omitempty"`
	Address             *string                `json:"address,omitempty"`
	Postcode            *string                `json:"postcode,omitempty"`
	CityName            *string                `json:"city_name,omitempty"`
	Landmark            *string                `json:"landmark,omitempty"`
	CountryID           *string                `json:"country_id,omitempty"`
	CountryCode         *string                `json:"country_code,omitempty"`
	CityID              *string                `json:"city_id,omitempty"`
	ZoneID              *string                `json:"zone_id,omitempty"`
	BaseLat             *float64               `json:"base_lat,omitempty"`
	BaseLng             *float64               `json:"base_lng,omitempty"`
	BaseRadiusM         *int                   `json:"base_radius_m,omitempty"`
	BaseZoneName        *string                `json:"base_zone_name,omitempty"`
	LocationMode        *string                `json:"location_mode,omitempty"`
	MaxConcurrentOrders *int                   `json:"max_concurrent_orders,omitempty"`
	VehicleType         *string                `json:"vehicle_type,omitempty"`
	VehicleNumber       *string                `json:"vehicle_number,omitempty"`
	VehicleBrand        *string                `json:"vehicle_brand,omitempty"`
	VehicleModel        *string                `json:"vehicle_model,omitempty"`
	VehicleColor        *string                `json:"vehicle_color,omitempty"`
	LicenseNumber       *string                `json:"license_number,omitempty"`
	LicenseExpiry       *string                `json:"license_expiry,omitempty"`
	NIDNumber           *string                `json:"nid_number,omitempty"`
	NIDVerified         *bool                  `json:"nid_verified,omitempty"`
	EmergencyName       *string                `json:"emergency_name,omitempty"`
	EmergencyPhone      *string                `json:"emergency_phone,omitempty"`
	SOSContactName      *string                `json:"sos_contact_name,omitempty"`
	SOSContactPhone     *string                `json:"sos_contact_phone,omitempty"`
	BankAccount         map[string]interface{} `json:"bank_account,omitempty"`
	Documents           map[string]interface{} `json:"documents,omitempty"`
	Status              *string                `json:"status,omitempty"`
	IsVerified          *bool                  `json:"is_verified,omitempty"`
	FleetType           *string                `json:"fleet_type,omitempty"`
	MerchantID          *string                `json:"merchant_id,omitempty"`
	MaxWeightKg         *float64               `json:"max_weight_kg,omitempty"`
	HomeZoneID          *string                `json:"home_zone_id,omitempty"`
}

type AdminCreateDriverInput struct {
	FullName        string                 `json:"full_name" validate:"required,min=2,max=100"`
	Phone           string                 `json:"phone" validate:"required"`
	Email           string                 `json:"email"`
	Password        string                 `json:"password"`
	AvatarURL       string                 `json:"avatar_url"`
	CountryID       string                 `json:"country_id"`
	CountryCode     string                 `json:"country_code"`
	CityID          string                 `json:"city_id"`
	CityName        string                 `json:"city_name"`
	Address         string                 `json:"address"`
	Landmark        string                 `json:"landmark"`
	Postcode        string                 `json:"postcode"`
	ZoneID          string                 `json:"zone_id"`
	HomeZoneID      string                 `json:"home_zone_id"`
	BaseLat         *float64               `json:"base_lat,omitempty"`
	BaseLng         *float64               `json:"base_lng,omitempty"`
	BaseRadiusM     *int                   `json:"base_radius_m,omitempty"`
	FleetType       string                 `json:"fleet_type"`
	MerchantID      string                 `json:"merchant_id"`
	MaxWeightKg     *float64               `json:"max_weight_kg,omitempty"`
	VehicleType     string                 `json:"vehicle_type" validate:"required"`
	VehicleNumber   string                 `json:"vehicle_number"`
	VehicleBrand    string                 `json:"vehicle_brand"`
	VehicleModel    string                 `json:"vehicle_model"`
	VehicleColor    string                 `json:"vehicle_color"`
	LicenseNumber   string                 `json:"license_number"`
	LicenseExpiry   string                 `json:"license_expiry"`
	NIDNumber       string                 `json:"nid_number"`
	NIDVerified     bool                   `json:"nid_verified"`
	SOSContactName  string                 `json:"sos_contact_name"`
	SOSContactPhone string                 `json:"sos_contact_phone"`
	BankAccount     map[string]interface{} `json:"bank_account,omitempty"`
	Documents       map[string]interface{} `json:"documents,omitempty"`
	Status          string                 `json:"status"`
	IsVerified      *bool                  `json:"is_verified,omitempty"`
}

type AdminCreateDriverResult struct {
	Driver            *models.Driver `json:"driver"`
	TemporaryPassword string         `json:"temporary_password,omitempty"`
}

// ── Leaderboard ─────────────────────────────────────────────────────

// LeaderboardEntry represents one admin/moderator in the leaderboard.
type LeaderboardEntry struct {
	UserID     string  `json:"user_id"`
	FullName   string  `json:"full_name"`
	AvatarURL  *string `json:"avatar_url,omitempty"`
	Role       string  `json:"role"`
	Confirmed  int     `json:"confirmed"`
	Delivered  int     `json:"delivered"`
	Cancelled  int     `json:"cancelled"`
	ReturnRate float64 `json:"return_rate"`
}

// LeaderboardResponse is the response for GET /admin/leaderboard.
type LeaderboardResponse struct {
	Entries []LeaderboardEntry `json:"entries"`
	Period  string             `json:"period"` // today, week, month, lifetime
}
