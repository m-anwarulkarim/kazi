-- Migration 000239: Separate Homepage Non-Food "Recommended for you" from "Popular Restaurants"
-- 100% idempotent, zero CONCURRENTLY inside transaction.

-- 1. Ensure "Recommended for you" defaults to local Non-Food Product cards
UPDATE home_sections
SET config = jsonb_set(
        jsonb_set(COALESCE(config, '{}'::jsonb), '{cards}', '"products"', true),
        '{scope}', '"local"', true
    ),
    sort_order = 10,
    is_active = true
WHERE type = 'recommended'
  AND LOWER(title_en) = 'recommended for you';

-- 2. Position the local Food & Restaurants store rail directly below "Recommended for you" as "Popular Restaurants"
UPDATE home_sections
SET title_en = 'Popular Restaurants',
    config = jsonb_set(
        jsonb_set(
            jsonb_set(COALESCE(config, '{}'::jsonb), '{cards}', '"stores"', true),
            '{business_type}', '"restaurant"', true
        ),
        '{scope}', '"local"', true
    ),
    sort_order = 12,
    is_active = true
WHERE type = 'category_stores'
  AND COALESCE(config->>'business_type', '') = 'restaurant'
  AND COALESCE(config->>'scope', 'local') = 'local';

-- 3. If no local restaurant store rail exists yet, insert one idempotently
INSERT INTO home_sections (type, title_en, title_bn, config, sort_order, is_active, is_system)
SELECT 'category_stores',
       'Popular Restaurants',
       'জনপ্রিয় রেস্টুরেন্ট',
       '{"href":"/food","limit":12,"business_type":"restaurant","cards":"stores","scope":"local"}'::jsonb,
       12,
       true,
       true
WHERE NOT EXISTS (
    SELECT 1 FROM home_sections
    WHERE type = 'category_stores'
      AND COALESCE(config->>'business_type', '') = 'restaurant'
      AND COALESCE(config->>'scope', 'local') = 'local'
);
