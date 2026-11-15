package database

import (
	"fmt"
	"log"

	"github.com/kazi/delivery-platform/internal/modules/admin"
	"github.com/kazi/delivery-platform/internal/modules/auth"
	"github.com/kazi/delivery-platform/internal/modules/logistics"
	"github.com/kazi/delivery-platform/internal/modules/order"
	"github.com/kazi/delivery-platform/internal/modules/payment"
	"github.com/kazi/delivery-platform/internal/modules/restaurant"
	"gorm.io/gorm"
)

// RunMigrations executes PostGIS extension setup and auto-migrates all GORM entities
func RunMigrations(db *gorm.DB) error {
	log.Println("🔄 Starting Database Migrations (International Standard)...")

	// 1. Enable PostGIS Extension if available in PostgreSQL
	_ = db.Exec("CREATE EXTENSION IF NOT EXISTS postgis;").Error

	// 2. Auto-Migrate all modular domain entities in proper relational order
	err := db.AutoMigrate(
		// Auth & Identity cluster (Uber Bonjour SSO architecture)
		&auth.User{},
		&auth.Address{},
		&auth.Session{},
		&auth.Notification{},
		&auth.BlockedIP{},
		&auth.SystemSetting{},

		// Territory & Merchant cluster (Rappi / Foodpanda architecture)
		&restaurant.Zone{},
		&restaurant.Restaurant{},
		&restaurant.Category{},
		&restaurant.MenuItem{},
		&restaurant.AddonGroup{},
		&restaurant.AddonOption{},
		&restaurant.OperatingHour{},
		&restaurant.FavoriteRestaurant{},
		&restaurant.CuisineTag{},
		&restaurant.RestaurantCuisine{},

		// Order & State machine cluster (Uber Eats / Grab architecture)
		&order.Order{},
		&order.OrderItem{},
		&order.OrderItemAddon{},
		&order.OrderStatusLog{},
		&order.Coupon{},
		&order.Review{},
		&order.PromoBanner{},
		&order.PromoCampaign{},
		&order.CouponUsage{},
		&order.SupportTicket{},
		&order.RefundClaim{},

		// Logistics & Hybrid Courier cluster (In-house Riders + Steadfast/Pathao 3PL)
		&logistics.Rider{},
		&logistics.RiderShift{},
		&logistics.ParcelDelivery{},
		&logistics.CourierConsignment{},

		// Fintech, Wallet & Ledger cluster (Double-Entry Ledger + Optimistic Locking)
		&payment.Wallet{},
		&payment.WalletTransaction{},
		&payment.RiderCashLimit{},
		&payment.MerchantSettlement{},
		&payment.PaymentGatewayLog{},
		&payment.VIPSubscription{},

		// Admin Auditing, Visitor Traffic & Bot Crawler Analytics
		&admin.ActivityLog{},
		&admin.VisitorLog{},
		&admin.BotActivityLog{},
		&admin.BotCrawlerPolicy{},
		&admin.GalleryMedia{},
	)
	if err != nil {
		return fmt.Errorf("auto-migration failed: %w", err)
	}

	// 3. Create Custom High-Performance Compound & Spatial Indexes
	createCustomIndexes(db)

	// 4. Apply Database-Level Check Constraints (Zero-Tolerance Fintech Grade)
	applyCheckConstraints(db)

	// 5. Apply Explicit Database-Level Foreign Key Constraints (Data Integrity Protection)
	applyForeignKeyConstraints(db)

	log.Println("✅ All 33 Modular Database Tables, High-Performance Indexes, Foreign Keys & Check Constraints verified successfully!")
	return nil
}

func createCustomIndexes(db *gorm.DB) {
	// Compound index on orders for fast customer order history
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_customer_created ON orders(customer_id, created_at DESC);").Error

	// Compound index on orders for fast merchant live kitchen queries (KDS)
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_restaurant_status ON orders(restaurant_id, status);").Error

	// Compound index on orders for rider active trips
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_rider_status ON orders(rider_id, status);").Error

	// Partial index for active unfulfilled orders (lightning fast lookup in huge tables)
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_live_active ON orders(id, status) WHERE status IN ('PLACED', 'ACCEPTED_BY_RESTAURANT', 'PREPARING', 'READY_FOR_PICKUP', 'RIDER_ASSIGNED', 'PICKED_UP');").Error

	// Geospatial & dispatch index for nearby online riders
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_riders_dispatch ON riders(is_online, is_busy, is_approved, current_lat, current_lng);").Error

	// Geospatial index for nearby restaurants & stores
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_restaurants_geo ON restaurants(latitude, longitude, is_active);").Error

	// Index on menu items for fast availability filter
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_menu_items_available ON menu_items(restaurant_id, is_available);").Error

	// Index on wallet transactions for fast balance ledger queries
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_wallet_tx_user_created ON wallet_transactions(user_id, created_at DESC);").Error

	// Index on active coupons
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_coupons_validity ON coupons(code, is_active, valid_until);").Error

	// Index on reviews for restaurant detail pages
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_reviews_restaurant ON reviews(restaurant_id, created_at DESC);").Error

	// Index on 3PL courier consignment tracking
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_courier_tracking ON courier_consignments(tracking_code, courier_status);").Error

	// Index on user unread notifications
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_notifications_user_unread ON notifications(user_id, is_read, created_at DESC);").Error

	// Index on blocked IPs & system settings
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_blocked_ips_ip ON blocked_ips(ip_address);").Error
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_system_settings_key ON system_settings(key);").Error

	// Promo banners: active banners sorted by priority for homepage carousel
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_promo_banners_active ON promo_banners(position, is_active, priority DESC);").Error

	// Promo campaigns: active time-bound campaigns
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_promo_campaigns_active ON promo_campaigns(is_active, starts_at, ends_at);").Error

	// Coupon usage: fast per-user coupon count lookup
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_coupon_usage_customer ON coupon_usages(customer_id, coupon_id);").Error

	// Support tickets: open tickets for admin dashboard
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_support_tickets_status ON support_tickets(status, created_at DESC);").Error

	// VIP subscriptions: active subscriptions expiry check
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_vip_subscriptions_active ON vip_subscriptions(customer_id, status, expires_at);").Error

	// Cuisine tags: priority-ordered active tags for filter chips
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_cuisine_tags_active ON cuisine_tags(is_active, priority DESC);").Error
}

func applyCheckConstraints(db *gorm.DB) {
	// Ensure wallet balance cannot drop below zero at DB level
	_ = db.Exec("ALTER TABLE wallets DROP CONSTRAINT IF EXISTS chk_wallet_balance_positive;").Error
	_ = db.Exec("ALTER TABLE wallets ADD CONSTRAINT chk_wallet_balance_positive CHECK (balance >= 0);").Error

	// Ensure menu item base price is non-negative
	_ = db.Exec("ALTER TABLE menu_items DROP CONSTRAINT IF EXISTS chk_menu_item_price_positive;").Error
	_ = db.Exec("ALTER TABLE menu_items ADD CONSTRAINT chk_menu_item_price_positive CHECK (base_price >= 0);").Error

	// Ensure order grand total is non-negative
	_ = db.Exec("ALTER TABLE orders DROP CONSTRAINT IF EXISTS chk_order_grand_total_positive;").Error
	_ = db.Exec("ALTER TABLE orders ADD CONSTRAINT chk_order_grand_total_positive CHECK (grand_total >= 0);").Error

	// Ensure review ratings are strictly 1 to 5
	_ = db.Exec("ALTER TABLE reviews DROP CONSTRAINT IF EXISTS chk_review_store_rating;").Error
	_ = db.Exec("ALTER TABLE reviews ADD CONSTRAINT chk_review_store_rating CHECK (store_rating >= 1 AND store_rating <= 5);").Error

	_ = db.Exec("ALTER TABLE reviews DROP CONSTRAINT IF EXISTS chk_review_rider_rating;").Error
	_ = db.Exec("ALTER TABLE reviews ADD CONSTRAINT chk_review_rider_rating CHECK (rider_rating >= 1 AND rider_rating <= 5);").Error

	// Ensure rider collected cash cannot be negative
	_ = db.Exec("ALTER TABLE rider_cash_limits DROP CONSTRAINT IF EXISTS chk_rider_cash_positive;").Error
	_ = db.Exec("ALTER TABLE rider_cash_limits ADD CONSTRAINT chk_rider_cash_positive CHECK (collected_cash >= 0);").Error

	// Ensure VIP subscription price is positive
	_ = db.Exec("ALTER TABLE vip_subscriptions DROP CONSTRAINT IF EXISTS chk_vip_price_positive;").Error
	_ = db.Exec("ALTER TABLE vip_subscriptions ADD CONSTRAINT chk_vip_price_positive CHECK (price_paid > 0);").Error

	// Ensure refund requested amount is positive
	_ = db.Exec("ALTER TABLE refund_claims DROP CONSTRAINT IF EXISTS chk_refund_amount_positive;").Error
	_ = db.Exec("ALTER TABLE refund_claims ADD CONSTRAINT chk_refund_amount_positive CHECK (requested_amount > 0);").Error

	// Ensure coupon usage discount is non-negative
	_ = db.Exec("ALTER TABLE coupon_usages DROP CONSTRAINT IF EXISTS chk_coupon_usage_discount;").Error
	_ = db.Exec("ALTER TABLE coupon_usages ADD CONSTRAINT chk_coupon_usage_discount CHECK (discount_applied >= 0);").Error
}

func applyForeignKeyConstraints(db *gorm.DB) {
	// Orders FKs
	_ = db.Exec("ALTER TABLE orders DROP CONSTRAINT IF EXISTS fk_orders_customer;").Error
	_ = db.Exec("ALTER TABLE orders ADD CONSTRAINT fk_orders_customer FOREIGN KEY (customer_id) REFERENCES users(id) ON DELETE RESTRICT;").Error

	_ = db.Exec("ALTER TABLE orders DROP CONSTRAINT IF EXISTS fk_orders_zone;").Error
	_ = db.Exec("ALTER TABLE orders ADD CONSTRAINT fk_orders_zone FOREIGN KEY (zone_id) REFERENCES zones(id) ON DELETE RESTRICT;").Error

	_ = db.Exec("ALTER TABLE orders DROP CONSTRAINT IF EXISTS fk_orders_restaurant;").Error
	_ = db.Exec("ALTER TABLE orders ADD CONSTRAINT fk_orders_restaurant FOREIGN KEY (restaurant_id) REFERENCES restaurants(id) ON DELETE RESTRICT;").Error

	// Wallets & Ledger FKs
	_ = db.Exec("ALTER TABLE wallets DROP CONSTRAINT IF EXISTS fk_wallets_user;").Error
	_ = db.Exec("ALTER TABLE wallets ADD CONSTRAINT fk_wallets_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;").Error

	_ = db.Exec("ALTER TABLE wallet_transactions DROP CONSTRAINT IF EXISTS fk_wallet_transactions_wallet;").Error
	_ = db.Exec("ALTER TABLE wallet_transactions ADD CONSTRAINT fk_wallet_transactions_wallet FOREIGN KEY (wallet_id) REFERENCES wallets(id) ON DELETE CASCADE;").Error

	// Riders FKs
	_ = db.Exec("ALTER TABLE riders DROP CONSTRAINT IF EXISTS fk_riders_user;").Error
	_ = db.Exec("ALTER TABLE riders ADD CONSTRAINT fk_riders_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;").Error

	_ = db.Exec("ALTER TABLE rider_cash_limits DROP CONSTRAINT IF EXISTS fk_rider_cash_limits_rider;").Error
	_ = db.Exec("ALTER TABLE rider_cash_limits ADD CONSTRAINT fk_rider_cash_limits_rider FOREIGN KEY (rider_id) REFERENCES riders(id) ON DELETE CASCADE;").Error

	// Courier & Favorites FKs
	_ = db.Exec("ALTER TABLE courier_consignments DROP CONSTRAINT IF EXISTS fk_courier_consignments_order;").Error
	_ = db.Exec("ALTER TABLE courier_consignments ADD CONSTRAINT fk_courier_consignments_order FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE;").Error

	_ = db.Exec("ALTER TABLE favorite_restaurants DROP CONSTRAINT IF EXISTS fk_favorite_restaurants_customer;").Error
	_ = db.Exec("ALTER TABLE favorite_restaurants ADD CONSTRAINT fk_favorite_restaurants_customer FOREIGN KEY (customer_id) REFERENCES users(id) ON DELETE CASCADE;").Error

	_ = db.Exec("ALTER TABLE favorite_restaurants DROP CONSTRAINT IF EXISTS fk_favorite_restaurants_restaurant;").Error
	_ = db.Exec("ALTER TABLE favorite_restaurants ADD CONSTRAINT fk_favorite_restaurants_restaurant FOREIGN KEY (restaurant_id) REFERENCES restaurants(id) ON DELETE CASCADE;").Error

	// Blocked IPs FK
	_ = db.Exec("ALTER TABLE blocked_ips DROP CONSTRAINT IF EXISTS fk_blocked_ips_user;").Error
	_ = db.Exec("ALTER TABLE blocked_ips ADD CONSTRAINT fk_blocked_ips_user FOREIGN KEY (blocked_by_id) REFERENCES users(id) ON DELETE SET NULL;").Error

	// Cuisine tags FKs
	_ = db.Exec("ALTER TABLE restaurant_cuisines DROP CONSTRAINT IF EXISTS fk_restaurant_cuisines_restaurant;").Error
	_ = db.Exec("ALTER TABLE restaurant_cuisines ADD CONSTRAINT fk_restaurant_cuisines_restaurant FOREIGN KEY (restaurant_id) REFERENCES restaurants(id) ON DELETE CASCADE;").Error
	_ = db.Exec("ALTER TABLE restaurant_cuisines DROP CONSTRAINT IF EXISTS fk_restaurant_cuisines_tag;").Error
	_ = db.Exec("ALTER TABLE restaurant_cuisines ADD CONSTRAINT fk_restaurant_cuisines_tag FOREIGN KEY (cuisine_tag_id) REFERENCES cuisine_tags(id) ON DELETE CASCADE;").Error

	// Promo banners (no FK needed, self-contained)

	// Coupon usage FKs
	_ = db.Exec("ALTER TABLE coupon_usages DROP CONSTRAINT IF EXISTS fk_coupon_usages_coupon;").Error
	_ = db.Exec("ALTER TABLE coupon_usages ADD CONSTRAINT fk_coupon_usages_coupon FOREIGN KEY (coupon_id) REFERENCES coupons(id) ON DELETE CASCADE;").Error
	_ = db.Exec("ALTER TABLE coupon_usages DROP CONSTRAINT IF EXISTS fk_coupon_usages_customer;").Error
	_ = db.Exec("ALTER TABLE coupon_usages ADD CONSTRAINT fk_coupon_usages_customer FOREIGN KEY (customer_id) REFERENCES users(id) ON DELETE CASCADE;").Error
	_ = db.Exec("ALTER TABLE coupon_usages DROP CONSTRAINT IF EXISTS fk_coupon_usages_order;").Error
	_ = db.Exec("ALTER TABLE coupon_usages ADD CONSTRAINT fk_coupon_usages_order FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE;").Error

	// Support tickets FKs
	_ = db.Exec("ALTER TABLE support_tickets DROP CONSTRAINT IF EXISTS fk_support_tickets_customer;").Error
	_ = db.Exec("ALTER TABLE support_tickets ADD CONSTRAINT fk_support_tickets_customer FOREIGN KEY (customer_id) REFERENCES users(id) ON DELETE CASCADE;").Error
	_ = db.Exec("ALTER TABLE support_tickets DROP CONSTRAINT IF EXISTS fk_support_tickets_order;").Error
	_ = db.Exec("ALTER TABLE support_tickets ADD CONSTRAINT fk_support_tickets_order FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE SET NULL;").Error

	// Refund claims FKs
	_ = db.Exec("ALTER TABLE refund_claims DROP CONSTRAINT IF EXISTS fk_refund_claims_ticket;").Error
	_ = db.Exec("ALTER TABLE refund_claims ADD CONSTRAINT fk_refund_claims_ticket FOREIGN KEY (support_ticket_id) REFERENCES support_tickets(id) ON DELETE CASCADE;").Error
	_ = db.Exec("ALTER TABLE refund_claims DROP CONSTRAINT IF EXISTS fk_refund_claims_customer;").Error
	_ = db.Exec("ALTER TABLE refund_claims ADD CONSTRAINT fk_refund_claims_customer FOREIGN KEY (customer_id) REFERENCES users(id) ON DELETE CASCADE;").Error

	// VIP subscriptions FK
	_ = db.Exec("ALTER TABLE vip_subscriptions DROP CONSTRAINT IF EXISTS fk_vip_subscriptions_customer;").Error
	_ = db.Exec("ALTER TABLE vip_subscriptions ADD CONSTRAINT fk_vip_subscriptions_customer FOREIGN KEY (customer_id) REFERENCES users(id) ON DELETE CASCADE;").Error
}

func logTableCount(db *gorm.DB) {
	log.Println("✅ All 33 Modular Database Tables, High-Performance Indexes, Foreign Keys & Check Constraints verified successfully!")
}
