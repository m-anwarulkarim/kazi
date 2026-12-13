-- Rollback 000194: Serial 1 verticals, category SEO/multi-service columns, and seeded items.

BEGIN;

DELETE FROM merchant_categories WHERE LOWER(slug) = 'mashup-box' AND taxonomy_type = 'cuisine';
DELETE FROM brands WHERE slug = 'bento-box';

DROP INDEX IF EXISTS idx_merchant_categories_service_ids;

ALTER TABLE merchant_categories
    DROP COLUMN IF EXISTS filter_attributes,
    DROP COLUMN IF EXISTS meta_keywords,
    DROP COLUMN IF EXISTS meta_description,
    DROP COLUMN IF EXISTS meta_title,
    DROP COLUMN IF EXISTS service_ids;

UPDATE services
SET vertical_id = (SELECT id FROM verticals WHERE slug = 'grocery' LIMIT 1),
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
  AND EXISTS (SELECT 1 FROM verticals WHERE slug = 'grocery');

UPDATE verticals
SET slug = 'grocery_retail',
    name = 'Grocery & Retail',
    updated_at = NOW()
WHERE slug = 'grocery'
  AND NOT EXISTS (SELECT 1 FROM verticals WHERE slug = 'grocery_retail');

DELETE FROM verticals WHERE slug = 'retail';

COMMIT;
