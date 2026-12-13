-- Migration 000194: Serial 1 — Separate Grocery & Retail verticals, multi-service & SEO/attributes on merchant_categories, and seed Bento & Box brand + Mashup Box cuisine.

BEGIN;

-- 1. Separate Grocery & Convenience from Retail & Shopping (preserving existing grocery_retail UUID & merchants.business_type)
UPDATE verticals
SET slug = 'grocery',
    name = 'Grocery & Convenience',
    updated_at = NOW()
WHERE slug = 'grocery_retail'
  AND NOT EXISTS (SELECT 1 FROM verticals WHERE slug = 'grocery');

INSERT INTO verticals (slug, name, is_active, sort_order)
SELECT 'retail', 'Retail & Shopping', true, 25
WHERE NOT EXISTS (SELECT 1 FROM verticals WHERE slug = 'retail');

UPDATE services
SET vertical_id = (SELECT id FROM verticals WHERE slug = 'retail' LIMIT 1),
    updated_at = NOW()
WHERE slug IN (
    'fashion',
    'electronics',
    'beauty_cosmetics',
    'hardware_tools',
    'flowers_gifts',
    'pet_supplies',
    'books_stationery'
)
  AND EXISTS (SELECT 1 FROM verticals WHERE slug = 'retail');

-- 2. Extend merchant_categories with multi-service targeting, SEO meta fields, and filter attributes
ALTER TABLE merchant_categories
    ADD COLUMN IF NOT EXISTS service_ids UUID[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS meta_title VARCHAR(160),
    ADD COLUMN IF NOT EXISTS meta_description TEXT,
    ADD COLUMN IF NOT EXISTS meta_keywords TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS filter_attributes JSONB NOT NULL DEFAULT '[]'::jsonb;

-- Backfill service_ids from existing single service_id where empty
UPDATE merchant_categories
SET service_ids = ARRAY[service_id]
WHERE service_id IS NOT NULL
  AND (service_ids IS NULL OR cardinality(service_ids) = 0);

CREATE INDEX IF NOT EXISTS idx_merchant_categories_service_ids
    ON merchant_categories USING GIN (service_ids);

-- 3. Seed Bento & Box brand (food vertical, idempotent)
INSERT INTO brands (name, slug, vertical_slug, is_active)
VALUES ('Bento & Box', 'bento-box', 'food', true)
ON CONFLICT (slug) DO NOTHING;

-- 4. Seed Mashup Box cuisine (food vertical, taxonomy_type = 'cuisine', idempotent)
INSERT INTO merchant_categories (
    name,
    name_bn,
    slug,
    vertical,
    taxonomy_type,
    is_active,
    sort_order
)
SELECT
    'Mashup Box',
    'ম্যাশআপ বক্স',
    'mashup-box',
    'food',
    'cuisine',
    true,
    95
WHERE NOT EXISTS (
    SELECT 1 FROM merchant_categories WHERE LOWER(slug) = 'mashup-box'
);

COMMIT;
