package admin

import (
	"time"

	"github.com/kazi/delivery-platform/internal/modules/logistics"
	"github.com/kazi/delivery-platform/internal/modules/restaurant"
)

type MetricStat struct {
	Value       string  `json:"value"`
	Label       string  `json:"label"`
	ChangeText  string  `json:"change_text"`
	IsPositive  bool    `json:"is_positive"`
	RawNumber   float64 `json:"raw_number"`
}

type CourierBannerData struct {
	Provider       string  `json:"provider"`
	AvailableBal   float64 `json:"available_bal"`
	TodayBookings  int64   `json:"today_bookings"`
	InTransit      int64   `json:"in_transit"`
	DeliveredToday int64   `json:"delivered_today"`
	NetCODAmount   float64 `json:"net_cod_amount"`
	LastSyncedAt   string  `json:"last_synced_at"`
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
	ID             uint      `json:"id"`
	OrderNumber    string    `json:"order_number"`
	CustomerName   string    `json:"customer_name"`
	CustomerPhone  string    `json:"customer_phone"`
	RestaurantName string    `json:"restaurant_name"`
	GrandTotal     float64   `json:"grand_total"`
	PaymentMethod  string    `json:"payment_method"`
	PaymentStatus  string    `json:"payment_status"`
	Status         string    `json:"status"`
	CallStatus     string    `json:"call_status"`
	OrderType      string    `json:"order_type"`
	CreatedAt      time.Time `json:"created_at"`
}

type AdminOverviewResponse struct {
	TotalRevenue       MetricStat         `json:"total_revenue"`
	PlatformCommission MetricStat         `json:"platform_commission"`
	ActiveStores       MetricStat         `json:"active_stores"`
	OnlineRiders       MetricStat         `json:"online_riders"`
	CourierBanner      CourierBannerData  `json:"courier_banner"`
	SalesTrend         []DailySalesPoint  `json:"sales_trend"`
	StatusBreakdown    []StatusCount      `json:"status_breakdown"`
	RecentOrders       []RecentOrderItem  `json:"recent_orders"`
}

type OrderListQuery struct {
	Status string `json:"status"`
	Search string `json:"search"`
	Page   int    `json:"page"`
	Limit  int    `json:"limit"`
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
	ID         uint                   `json:"id"`
	ItemName   string                 `json:"item_name"`
	Quantity   int                    `json:"quantity"`
	UnitPrice  float64                `json:"unit_price"`
	Subtotal   float64                `json:"subtotal"`
	AddonsText string                 `json:"addons_text"`
}

type CustomerFraudProfile struct {
	TotalOrders  int64   `json:"total_orders"`
	ReturnCount  int64   `json:"return_count"`
	ReturnRate   float64 `json:"return_rate"`
	RiskLevel    string  `json:"risk_level"` // "LOW", "MEDIUM", "HIGH"
	RiskColor    string  `json:"risk_color"`
	IsVIP        bool    `json:"is_vip"`
	VisitorIP    string  `json:"visitor_ip"`
	UserAgent    string  `json:"user_agent"`
}

type AdminOrderDetailResponse struct {
	ID                  uint                   `json:"id"`
	OrderNumber         string                 `json:"order_number"`
	Status              string                 `json:"status"`
	CallStatus          string                 `json:"call_status"`
	StaffNotes          string                 `json:"staff_notes"`
	HandoverPIN         string                 `json:"handover_pin"`
	DeliveryOTP         string                 `json:"delivery_otp"`
	ItemsTotal          float64                `json:"items_total"`
	DeliveryFee         float64                `json:"delivery_fee"`
	PlatformFee         float64                `json:"platform_fee"`
	DiscountAmount      float64                `json:"discount_amount"`
	RiderTip            float64                `json:"rider_tip"`
	GrandTotal          float64                `json:"grand_total"`
	PaymentMethod       string                 `json:"payment_method"`
	PaymentStatus       string                 `json:"payment_status"`
	DeliveryAddress     string                 `json:"delivery_address"`
	DeliveryNotes       string                 `json:"delivery_notes"`
	ScheduledAt         *time.Time             `json:"scheduled_at,omitempty"`
	EstimatedDeliveryAt *time.Time             `json:"estimated_delivery_at,omitempty"`
	CreatedAt           time.Time              `json:"created_at"`
	Customer            CustomerFraudProfile   `json:"customer"`
	CustomerName        string                 `json:"customer_name"`
	CustomerPhone       string                 `json:"customer_phone"`
	CustomerEmail       string                 `json:"customer_email"`
	RestaurantName      string                 `json:"restaurant_name"`
	RestaurantPhone     string                 `json:"restaurant_phone"`
	RestaurantAddress   string                 `json:"restaurant_address"`
	Items               []OrderItemDetail      `json:"items"`
	Consignment         *logistics.CourierConsignment `json:"consignment,omitempty"`
}

type UpdateCallStatusRequest struct {
	CallStatus string `json:"call_status" validate:"required"`
	StaffNotes string `json:"staff_notes"`
}

type BookCourierRequest struct {
	CourierProvider string  `json:"courier_provider"` // "STEADFAST"
	CODAmount       float64 `json:"cod_amount"`
	DeliveryNotes   string  `json:"delivery_notes"`
}

type ProductFormInput struct {
	RestaurantID  uint                `json:"restaurant_id" validate:"required"`
	CategoryID    uint                `json:"category_id" validate:"required"`
	Name          string              `json:"name" validate:"required,min=2,max=150"`
	Description   string              `json:"description"`
	ImageURL      string              `json:"image_url"`
	BasePrice     float64             `json:"base_price" validate:"required,gt=0"`
	DiscountPrice float64             `json:"discount_price"`
	CostPrice     float64             `json:"cost_price"`
	SKU           string              `json:"sku"`
	StockQuantity int                 `json:"stock_quantity"`
	TrackStock    bool                `json:"track_stock"`
	IsAvailable   bool                `json:"is_available"`
	FoodType      restaurant.FoodType `json:"food_type"`
	SpicyLevel    string              `json:"spicy_level"`
	Priority      int                 `json:"priority"`
}

type CategoryFormInput struct {
	RestaurantID uint   `json:"restaurant_id" validate:"required"`
	Name         string `json:"name" validate:"required,min=2,max=100"`
	Slug         string `json:"slug"`
	Priority     int    `json:"priority"`
	IsActive     bool   `json:"is_active"`
}

type BlockIPInput struct {
	IPAddress   string `json:"ip_address" validate:"required,ip"`
	PhoneNumber string `json:"phone_number"`
	BlockType   string `json:"block_type"`
	Reason      string `json:"reason" validate:"required,min=3"`
}

type BlockedIPItem struct {
	ID            uint      `json:"id"`
	IPAddress     string    `json:"ip_address"`
	PhoneNumber   string    `json:"phone_number"`
	BlockType     string    `json:"block_type"`
	Reason        string    `json:"reason"`
	BlockedByID   *uint     `json:"blocked_by_id,omitempty"`
	BlockedByName string    `json:"blocked_by_name"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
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
	IPAddress        string          `json:"ip_address"`
	IsBlocked        bool            `json:"is_blocked"`
	InRedisCache     bool            `json:"in_redis_cache"`
	BlockedRecord    *BlockedIPItem  `json:"blocked_record,omitempty"`
	VisitorHitsCount int64           `json:"visitor_hits_count"`
	BotHitsCount     int64           `json:"bot_hits_count"`
	Location         string          `json:"location"`
	RiskScore        int             `json:"risk_score"`
	RiskLevel        string          `json:"risk_level"` // "LOW", "MEDIUM", "HIGH", "CRITICAL"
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
	SteadfastAPIKey    string `json:"steadfast_api_key"`
	SteadfastSecretKey string `json:"steadfast_secret_key"`
	SteadfastBaseURL   string `json:"steadfast_base_url"`
	DefaultNote        string `json:"default_note"`
}

// ==============================================================================
// Admin Activity, Visitor Analytics & Bot Activity DTOs & Models
// ==============================================================================

type ActivityLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     *uint     `gorm:"index" json:"user_id,omitempty"`
	UserName   string    `gorm:"size:100;not null" json:"user_name"`
	UserRole   string    `gorm:"size:50;not null;default:'ADMIN'" json:"user_role"`
	Action     string    `gorm:"size:255;not null" json:"action"`
	Details    string    `gorm:"type:text;not null" json:"details"`
	EntityType string    `gorm:"size:50" json:"entity_type"`
	EntityID   string    `gorm:"size:100" json:"entity_id"`
	Badge      string    `gorm:"size:50" json:"badge"`
	BadgeColor string    `gorm:"size:100" json:"badge_color"`
	IPAddress  string    `gorm:"size:50" json:"ip_address"`
	CreatedAt  time.Time `gorm:"index" json:"created_at"`
}

func (ActivityLog) TableName() string {
	return "activity_logs"
}

type ActivityTimelinePoint struct {
	Date        string `json:"date"`
	Count       int64  `json:"count"`
	IsHighlight bool   `json:"is_highlight"`
	Amount      string `json:"amount,omitempty"`
}

type ActivityResponse struct {
	Activities []ActivityLog           `json:"activities"`
	Timeline   []ActivityTimelinePoint `json:"timeline"`
	Total      int64                   `json:"total"`
}

type VisitorLog struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	SessionID     string    `gorm:"size:100;index" json:"session_id"`
	IPAddress     string    `gorm:"size:50;index" json:"ip_address"`
	PathName      string    `gorm:"size:100" json:"path_name"`
	PathURL       string    `gorm:"size:255" json:"path_url"`
	TrafficSource string    `gorm:"size:50;default:'Direct'" json:"traffic_source"`
	DeviceType    string    `gorm:"size:50;default:'Desktop'" json:"device_type"`
	Browser       string    `gorm:"size:100" json:"browser"`
	OS            string    `gorm:"size:100" json:"os"`
	Location      string    `gorm:"size:100;default:'Dhaka'" json:"location"`
	Country       string    `gorm:"size:100;default:'Bangladesh'" json:"country"`
	IsBD          bool      `gorm:"default:true" json:"is_bd"`
	IsBot         bool      `gorm:"default:false;index" json:"is_bot"`
	IsBlocked     bool      `gorm:"default:false;index" json:"is_blocked"`
	DurationSec   int       `gorm:"default:45" json:"duration_sec"`
	CreatedAt     time.Time `gorm:"index" json:"created_at"`
}

func (VisitorLog) TableName() string {
	return "visitor_logs"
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
	LiveOnlineCount int64               `json:"live_online_count"`
	UniqueVisitors  string              `json:"unique_visitors"`
	Pageviews       string              `json:"pageviews"`
	ConversionRate  string              `json:"conversion_rate"`
	Funnel          FunnelStats         `json:"funnel"`
	TrafficSources  []TrafficSourceStat `json:"traffic_sources"`
	PopularPages    []PopularPageStat   `json:"popular_pages"`
	GeoLocations    []GeoLocationStat   `json:"geo_locations"`
}

type BotActivityLog struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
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

func (BotActivityLog) TableName() string {
	return "bot_activity_logs"
}

type BotCrawlerPolicy struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	BotKey          string    `gorm:"size:50;uniqueIndex;not null" json:"bot_key"`
	BotName         string    `gorm:"size:100;not null" json:"bot_name"`
	IsAllowed       bool      `gorm:"default:false" json:"is_allowed"`
	RateLimitPerMin int       `gorm:"default:60" json:"rate_limit_per_min"`
	Description     string    `gorm:"size:255" json:"description"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (BotCrawlerPolicy) TableName() string {
	return "bot_crawler_policies"
}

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
	Bandwidth     string          `json:"bandwidth"`
	DailyChart    []BotDailyPoint `json:"daily_chart"`
}

type UpdatePolicyInput struct {
	IsAllowed bool `json:"is_allowed"`
}

// ==============================================================================
// Admin Media Gallery & Intelligent Duplicate Detection
// ==============================================================================

type GalleryMedia struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	Title             string    `gorm:"size:200;not null" json:"title"`
	FileName          string    `gorm:"size:255;not null" json:"file_name"`
	FileURL           string    `gorm:"size:500;not null" json:"file_url"`
	FileSizeBytes     int64     `gorm:"not null" json:"file_size_bytes"`
	FileSizeFormatted string    `gorm:"size:50" json:"file_size_formatted"`
	FileHash          string    `gorm:"size:64;index" json:"file_hash"` // SHA-256 for exact bit-for-bit duplicate matching
	MimeType          string    `gorm:"size:100" json:"mime_type"`
	Dimensions        string    `gorm:"size:50" json:"dimensions"`
	SourceType        string    `gorm:"size:50;index;default:'MANUAL_UPLOAD'" json:"source_type"` // PRODUCT, STORE, CATEGORY, BANNER, MANUAL_UPLOAD
	SourceName        string    `gorm:"size:200" json:"source_name"`
	SourceID          *uint     `gorm:"index" json:"source_id,omitempty"`
	IsDuplicate       bool      `gorm:"default:false;index" json:"is_duplicate"`
	DuplicateOfID     *uint     `gorm:"index" json:"duplicate_of_id,omitempty"`
	DuplicateCount    int       `gorm:"default:0" json:"duplicate_count"`
	UploadedByID      *uint     `gorm:"index" json:"uploaded_by_id,omitempty"`
	UploadedByName    string    `gorm:"size:100" json:"uploaded_by_name"`
	CreatedAt         time.Time `gorm:"index" json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func (GalleryMedia) TableName() string {
	return "gallery_media"
}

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
	Search        string `json:"search"`
	SourceType    string `json:"source_type"`
	DuplicateOnly bool   `json:"duplicate_only"`
	Page          int    `json:"page"`
	Limit         int    `json:"limit"`
}

type GalleryListResponse struct {
	Items      []GalleryMedia `json:"items"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	Limit      int            `json:"limit"`
	TotalPages int            `json:"total_pages"`
}

type UploadImageInput struct {
	Title             string `json:"title"`
	FileName          string `json:"file_name"`
	FileURL           string `json:"file_url"`
	FileHash          string `json:"file_hash"`
	FileSizeBytes     int64  `json:"file_size_bytes"`
	FileSizeFormatted string `json:"file_size_formatted"`
	MimeType          string `json:"mime_type"`
	Dimensions        string `json:"dimensions"`
	SourceType        string `json:"source_type"`
	SourceName        string `json:"source_name"`
	SourceID          *uint  `json:"source_id"`
	Base64Data        string `json:"base64_data"`
}
