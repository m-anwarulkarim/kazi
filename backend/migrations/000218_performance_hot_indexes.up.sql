-- 000218: Performance hot indexes from live DB audit
-- Covers high-scan-count tables: call_sessions, offer_claims, merchants, products, product_categories, orders, visitor_logs
-- Every column verified against live delivery_db schema.

CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE INDEX IF NOT EXISTS idx_call_sessions_status_started
    ON call_sessions (status, started_at DESC);

CREATE INDEX IF NOT EXISTS idx_call_sessions_target_user_status
    ON call_sessions (target_user_id, status)
    WHERE target_user_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_offer_claims_offer_user
    ON offer_claims (offer_id, user_id);

CREATE INDEX IF NOT EXISTS idx_offer_claims_user_claimed
    ON offer_claims (user_id, claimed_at DESC);

CREATE INDEX IF NOT EXISTS idx_merchants_user_active
    ON merchants (user_id)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_merchants_vertical_service
    ON merchants (vertical_id, service_id)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_merchants_status_created
    ON merchants (status, created_at DESC)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_products_master_product_id
    ON products (master_product_id)
    WHERE deleted_at IS NULL AND master_product_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_products_status_created
    ON products (status, created_at DESC)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_product_categories_master_cat
    ON product_categories (master_category_id)
    WHERE master_category_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_orders_zone_id
    ON orders (zone_id);

CREATE INDEX IF NOT EXISTS idx_orders_vertical_service
    ON orders (vertical_id, service_id);

CREATE INDEX IF NOT EXISTS idx_visitor_logs_created_at
    ON visitor_logs (created_at DESC);

CREATE INDEX IF NOT EXISTS idx_merchants_business_name_trgm
    ON merchants USING gin (business_name gin_trgm_ops);

CREATE INDEX IF NOT EXISTS idx_products_name_trgm
    ON products USING gin (name gin_trgm_ops);
