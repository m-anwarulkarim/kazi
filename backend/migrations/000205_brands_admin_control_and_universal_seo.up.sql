-- 000205_brands_admin_control_and_universal_seo.up.sql
-- Adds multi-vertical array & status lifecycle to brands, plus universal SEO columns
-- (slug, meta_title, meta_description, meta_keywords) across brands, products,
-- master_products, and product_categories (merchant_categories already has them from 000194).

BEGIN;

-- 1. Brands: multi-vertical targeting, status lifecycle & SEO
ALTER TABLE brands
    ADD COLUMN IF NOT EXISTS vertical_slugs TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS status VARCHAR(20) NOT NULL DEFAULT 'active'
        CHECK (status IN ('pending', 'active', 'inactive', 'suspended')),
    ADD COLUMN IF NOT EXISTS meta_title VARCHAR(160),
    ADD COLUMN IF NOT EXISTS meta_description TEXT,
    ADD COLUMN IF NOT EXISTS meta_keywords TEXT[] NOT NULL DEFAULT '{}';

UPDATE brands
SET vertical_slugs = CASE
        WHEN COALESCE(TRIM(vertical_slug), '') = '' THEN ARRAY['all']::TEXT[]
        ELSE ARRAY[LOWER(TRIM(vertical_slug))]::TEXT[]
    END
WHERE cardinality(vertical_slugs) = 0;

UPDATE brands
SET status = CASE WHEN is_active THEN 'active' ELSE 'inactive' END
WHERE (is_active = false AND status = 'active');

CREATE INDEX IF NOT EXISTS idx_brands_vertical_slugs ON brands USING GIN (vertical_slugs);
CREATE INDEX IF NOT EXISTS idx_brands_status ON brands (status);

-- 2. Universal SEO columns on products, master_products, and product_categories
ALTER TABLE products
    ADD COLUMN IF NOT EXISTS slug VARCHAR(220),
    ADD COLUMN IF NOT EXISTS meta_title VARCHAR(160),
    ADD COLUMN IF NOT EXISTS meta_description TEXT,
    ADD COLUMN IF NOT EXISTS meta_keywords TEXT[] NOT NULL DEFAULT '{}';

ALTER TABLE master_products
    ADD COLUMN IF NOT EXISTS slug VARCHAR(220),
    ADD COLUMN IF NOT EXISTS meta_title VARCHAR(160),
    ADD COLUMN IF NOT EXISTS meta_description TEXT,
    ADD COLUMN IF NOT EXISTS meta_keywords TEXT[] NOT NULL DEFAULT '{}';

ALTER TABLE product_categories
    ADD COLUMN IF NOT EXISTS meta_title VARCHAR(160),
    ADD COLUMN IF NOT EXISTS meta_description TEXT,
    ADD COLUMN IF NOT EXISTS meta_keywords TEXT[] NOT NULL DEFAULT '{}';

COMMIT;
