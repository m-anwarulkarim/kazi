-- 000175_brands_and_metadata_defaults.up.sql
-- 1) Guarantees safe JSONB metadata defaults & product helper tables so product saves never fail
-- 2) Creates selectable master `brands` table + `products.brand_id` / `brand` / `barcode`

-- Ensure product_category_links exists (idempotent guard)
CREATE TABLE IF NOT EXISTS product_category_links (
    product_id  UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    category_id UUID NOT NULL REFERENCES merchant_categories(id) ON DELETE CASCADE,
    is_primary  BOOLEAN NOT NULL DEFAULT false,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (product_id, category_id)
);
CREATE INDEX IF NOT EXISTS idx_pcl_category ON product_category_links (category_id);
CREATE INDEX IF NOT EXISTS idx_pcl_product  ON product_category_links (product_id);

-- Ensure safe JSONB metadata defaults on product_modifier_options and core tables
UPDATE product_modifier_options SET metadata = '{}'::jsonb WHERE metadata IS NULL;
ALTER TABLE product_modifier_options ALTER COLUMN metadata SET DEFAULT '{}'::jsonb;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'orders' AND column_name = 'metadata') THEN
        UPDATE orders SET metadata = '{}'::jsonb WHERE metadata IS NULL;
        ALTER TABLE orders ALTER COLUMN metadata SET DEFAULT '{}'::jsonb;
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'ai_audit_logs' AND column_name = 'metadata') THEN
        UPDATE ai_audit_logs SET metadata = '{}'::jsonb WHERE metadata IS NULL;
        ALTER TABLE ai_audit_logs ALTER COLUMN metadata SET DEFAULT '{}'::jsonb;
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'activity_logs' AND column_name = 'metadata') THEN
        UPDATE activity_logs SET metadata = '{}'::jsonb WHERE metadata IS NULL;
        ALTER TABLE activity_logs ALTER COLUMN metadata SET DEFAULT '{}'::jsonb;
    END IF;
END $$;

-- Master selectable brands table
CREATE TABLE IF NOT EXISTS brands (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       VARCHAR(120) NOT NULL,
    slug       VARCHAR(140) NOT NULL UNIQUE,
    logo_url   VARCHAR(500),
    is_active  BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_brands_active_name ON brands (is_active, name);

-- Ensure products has brand, brand_id, barcode, spice_level, dietary_tags, allergens
ALTER TABLE products
    ADD COLUMN IF NOT EXISTS brand       VARCHAR(120),
    ADD COLUMN IF NOT EXISTS brand_id    UUID REFERENCES brands(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS barcode     VARCHAR(64),
    ADD COLUMN IF NOT EXISTS spice_level VARCHAR(20);

CREATE INDEX IF NOT EXISTS idx_products_brand_id ON products (brand_id) WHERE brand_id IS NOT NULL;

-- Backfill existing products.brand strings into brands
INSERT INTO brands (name, slug, is_active)
SELECT DISTINCT BTRIM(brand),
       LOWER(REGEXP_REPLACE(BTRIM(brand), '[^a-zA-Z0-9]+', '-', 'g')),
       true
FROM products
WHERE brand IS NOT NULL AND BTRIM(brand) <> ''
ON CONFLICT (slug) DO NOTHING;

UPDATE products p
SET brand_id = b.id
FROM brands b
WHERE p.brand_id IS NULL
  AND p.brand IS NOT NULL
  AND BTRIM(p.brand) <> ''
  AND b.slug = LOWER(REGEXP_REPLACE(BTRIM(p.brand), '[^a-zA-Z0-9]+', '-', 'g'));

-- Seed popular starter brands across Food, Grocery, Pharmacy & Retail
INSERT INTO brands (name, slug, is_active) VALUES
    ('Aarong',            'aarong',            true),
    ('PRAN',              'pran',              true),
    ('Rupchanda',         'rupchanda',         true),
    ('Square Pharma',     'square-pharma',     true),
    ('Beximco Pharma',    'beximco-pharma',    true),
    ('Incepta Pharma',    'incepta-pharma',    true),
    ('Nestle',            'nestle',            true),
    ('Unilever',          'unilever',          true),
    ('Coca-Cola',         'coca-cola',         true),
    ('Kazi Signature',    'kazi-signature',    true),
    ('House / Unbranded', 'house-unbranded',   true)
ON CONFLICT (slug) DO NOTHING;
