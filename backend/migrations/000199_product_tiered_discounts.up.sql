-- 000199_product_tiered_discounts.up.sql
-- Adds Multi-Mode Tiered Product Discounts (Single Offer, By Quantity / Unit, By Order Amount)
-- plus optional schedule window to both products and master_products (non-destructive).

ALTER TABLE products
    ADD COLUMN IF NOT EXISTS discount_mode VARCHAR(24) NOT NULL DEFAULT 'none'
        CHECK (discount_mode IN ('none', 'single', 'tiered_quantity', 'tiered_amount')),
    ADD COLUMN IF NOT EXISTS discount_tiers JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS discount_starts_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS discount_ends_at TIMESTAMPTZ;

UPDATE products
SET discount_mode = 'single'
WHERE compare_at_price IS NOT NULL
  AND compare_at_price > price
  AND discount_mode = 'none';

CREATE INDEX IF NOT EXISTS idx_products_discount_mode
    ON products (discount_mode)
    WHERE discount_mode <> 'none';

ALTER TABLE master_products
    ADD COLUMN IF NOT EXISTS discount_mode VARCHAR(24) NOT NULL DEFAULT 'none'
        CHECK (discount_mode IN ('none', 'single', 'tiered_quantity', 'tiered_amount')),
    ADD COLUMN IF NOT EXISTS discount_tiers JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS discount_starts_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS discount_ends_at TIMESTAMPTZ;
