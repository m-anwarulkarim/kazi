-- 000199_product_tiered_discounts.down.sql

DROP INDEX IF EXISTS idx_products_discount_mode;

ALTER TABLE products
    DROP COLUMN IF EXISTS discount_ends_at,
    DROP COLUMN IF EXISTS discount_starts_at,
    DROP COLUMN IF EXISTS discount_tiers,
    DROP COLUMN IF EXISTS discount_mode;

ALTER TABLE master_products
    DROP COLUMN IF EXISTS discount_ends_at,
    DROP COLUMN IF EXISTS discount_starts_at,
    DROP COLUMN IF EXISTS discount_tiers,
    DROP COLUMN IF EXISTS discount_mode;
