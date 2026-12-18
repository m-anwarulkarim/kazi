-- 000238_recommended_products_and_detail_route.down.sql

DROP INDEX IF EXISTS idx_products_featured_active;

UPDATE home_sections
SET config = config - 'cards',
    updated_at = NOW()
WHERE type = 'recommended'
  AND LOWER(TRIM(title_en)) = 'recommended for you';
