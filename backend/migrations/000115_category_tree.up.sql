-- 000115_category_tree.up.sql
-- Add tree structure (parent_id), icon_url, and slug to product_categories
-- so store/menu categories support unlimited-depth nesting like merchant_categories.

ALTER TABLE product_categories
    ADD COLUMN IF NOT EXISTS parent_id UUID REFERENCES product_categories(id),
    ADD COLUMN IF NOT EXISTS icon_url  VARCHAR(500),
    ADD COLUMN IF NOT EXISTS slug      VARCHAR(100);

-- Index for fast child lookups
CREATE INDEX IF NOT EXISTS idx_product_categories_parent_id
    ON product_categories(parent_id) WHERE parent_id IS NOT NULL;

-- Unique slug per merchant (two categories in the same store cannot share a slug)
CREATE UNIQUE INDEX IF NOT EXISTS idx_product_categories_merchant_slug
    ON product_categories(merchant_id, slug) WHERE slug IS NOT NULL;

-- Backfill slugs for existing rows from the name column
UPDATE product_categories
SET slug = LOWER(
    TRIM(BOTH '-' FROM
        REGEXP_REPLACE(
            REGEXP_REPLACE(LOWER(TRIM(name)), '[^a-z0-9]+', '-', 'g'),
            '-+', '-', 'g'
        )
    )
)
WHERE slug IS NULL;

-- Handle collisions from the backfill by appending the first 8 chars of the UUID
UPDATE product_categories pc
SET slug = pc.slug || '-' || LEFT(pc.id::text, 8)
WHERE EXISTS (
    SELECT 1 FROM product_categories other
    WHERE other.merchant_id = pc.merchant_id
      AND other.slug = pc.slug
      AND other.id != pc.id
);
