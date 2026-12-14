-- 000218_performance_hot_indexes.down.sql
DROP INDEX IF EXISTS idx_call_sessions_status_started;
DROP INDEX IF EXISTS idx_call_sessions_target_user_status;
DROP INDEX IF EXISTS idx_offer_claims_offer_user;
DROP INDEX IF EXISTS idx_offer_claims_user_claimed;
DROP INDEX IF EXISTS idx_merchants_user_active;
DROP INDEX IF EXISTS idx_merchants_vertical_service;
DROP INDEX IF EXISTS idx_merchants_status_created;
DROP INDEX IF EXISTS idx_products_master_product_id;
DROP INDEX IF EXISTS idx_products_status_created;
DROP INDEX IF EXISTS idx_product_categories_master_cat;
DROP INDEX IF EXISTS idx_orders_zone_id;
DROP INDEX IF EXISTS idx_orders_vertical_service;
DROP INDEX IF EXISTS idx_visitor_logs_created_at;
DROP INDEX IF EXISTS idx_products_name_trgm;
