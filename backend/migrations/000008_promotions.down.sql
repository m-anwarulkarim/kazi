-- ============================================================================
-- Rollback 000008: Drop Promotions tables
-- ============================================================================

DROP TABLE IF EXISTS flash_sales;
DROP TABLE IF EXISTS coupon_usages;
ALTER TABLE orders DROP CONSTRAINT IF EXISTS fk_orders_coupon;
DROP TABLE IF EXISTS coupons;
