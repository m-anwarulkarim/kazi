-- 000238_recommended_products_and_detail_route.up.sql
-- Make homepage "Recommended for you" product-first by default (still 100% Admin-managed)
-- and add fast composite index for featured/sorted recommended products.

UPDATE home_sections
SET config = jsonb_set(
        jsonb_set(COALESCE(config, '{}'::jsonb), '{cards}', '"products"', true),
        '{scope}',
        COALESCE(config->'scope', '"local"'::jsonb),
        true
    ),
    subtitle_en = CASE
        WHEN LOWER(COALESCE(subtitle_en, '')) LIKE 'stores picked%' OR COALESCE(subtitle_en, '') = ''
            THEN 'Products picked from what you like and what is near you'
        ELSE subtitle_en
    END,
    updated_at = NOW()
WHERE type = 'recommended'
  AND LOWER(TRIM(title_en)) = 'recommended for you';

CREATE INDEX IF NOT EXISTS idx_products_featured_active
    ON products (is_featured DESC, sort_order ASC, created_at DESC)
    WHERE deleted_at IS NULL AND status = 'active' AND is_available = true;
