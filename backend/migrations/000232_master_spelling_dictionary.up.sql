-- 000232_master_spelling_dictionary.up.sql
-- Universal Zero-Waste AI Spelling Guard & Master Item/SKU Dictionary

CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- 1. Enhance master_products with short_name (kitchen/store code) and fast fuzzy trigram index
ALTER TABLE master_products ADD COLUMN IF NOT EXISTS short_name VARCHAR(60);

CREATE INDEX IF NOT EXISTS idx_master_products_name_trgm
    ON master_products USING gin (name gin_trgm_ops);

CREATE INDEX IF NOT EXISTS idx_master_products_lower_name
    ON master_products (LOWER(TRIM(name)));

-- 2. Permanent spelling cache so any phrase verified once never burns AI tokens twice
CREATE TABLE IF NOT EXISTS catalog_spelling_cache (
    normalized_input TEXT PRIMARY KEY,
    raw_sample TEXT NOT NULL,
    canonical_name TEXT NOT NULL,
    canonical_name_bn TEXT,
    suggested_short_name VARCHAR(60),
    vertical VARCHAR(64),
    is_typo BOOLEAN NOT NULL DEFAULT false,
    confidence NUMERIC(4,3) NOT NULL DEFAULT 1.000,
    master_product_id UUID REFERENCES master_products(id) ON DELETE SET NULL,
    source VARCHAR(32) NOT NULL DEFAULT 'master_trgm',
    hit_count INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_catalog_spelling_cache_canonical_trgm
    ON catalog_spelling_cache USING gin (canonical_name gin_trgm_ops);

-- 3. Backfill master_products from active verified store products (deduplicated by LOWER(TRIM(name)))
-- so live restaurants & stores immediately get 0-token pg_trgm spelling matches out of the box.
INSERT INTO master_products (
    id, vertical, name, name_bn, short_name, description, images,
    default_price, currency, unit, unit_value, is_active, created_at, updated_at
)
SELECT
    gen_random_uuid(),
    COALESCE(NULLIF(LOWER(m.business_type), ''), 'restaurant'),
    TRIM(p.name),
    NULLIF(TRIM(COALESCE(p.name_bn, '')), ''),
    COALESCE(
        NULLIF(TRIM(COALESCE(p.short_name, '')), ''),
        LEFT(UPPER(REGEXP_REPLACE(
            (SELECT string_agg(LEFT(w, 1), '') FROM unnest(regexp_split_to_array(TRIM(p.name), '\s+')) AS w WHERE w ~ '^[A-Za-z0-9]'),
            '[^A-Z0-9]', '', 'g'
        )), 6)
    ),
    NULLIF(TRIM(COALESCE(p.description, '')), ''),
    COALESCE(p.image_urls, '{}'::varchar(500)[]),
    COALESCE(p.price, 0),
    COALESCE(NULLIF(p.currency, ''), 'GBP'),
    p.unit,
    p.unit_value,
    true,
    NOW(),
    NOW()
FROM (
    SELECT DISTINCT ON (LOWER(TRIM(name))) *
    FROM products
    WHERE deleted_at IS NULL
      AND status = 'active'
      AND LENGTH(TRIM(name)) >= 3
    ORDER BY LOWER(TRIM(name)), is_featured DESC, created_at ASC
) p
JOIN merchants m ON m.id = p.merchant_id AND m.deleted_at IS NULL AND m.status = 'active'
WHERE NOT EXISTS (
    SELECT 1 FROM master_products mp
    WHERE LOWER(TRIM(mp.name)) = LOWER(TRIM(p.name))
);

-- 4. Backfill short_name on existing master_products where NULL or blank
UPDATE master_products
SET short_name = LEFT(UPPER(REGEXP_REPLACE(
    COALESCE(
        (SELECT string_agg(LEFT(w, 1), '') FROM unnest(regexp_split_to_array(TRIM(name), '\s+')) AS w WHERE w ~ '^[A-Za-z0-9]'),
        LEFT(name, 3)
    ),
    '[^A-Z0-9]', '', 'g'
)), 6)
WHERE short_name IS NULL OR TRIM(short_name) = '';

-- 5. Seed Admin-configurable spelling guard settings
INSERT INTO system_settings (id, key, value, setting_group, description, created_at, updated_at)
VALUES
    (gen_random_uuid(), 'catalog.spelling_ai_mode', '"on_demand"', 'catalog', 'AI spelling mode: on_demand | auto_on_save_unknown | local_only', NOW(), NOW()),
    (gen_random_uuid(), 'catalog.auto_register_canonical_master', 'true', 'catalog', 'Auto-register verified canonical product names into Master Catalog', NOW(), NOW())
ON CONFLICT (key) DO NOTHING;
