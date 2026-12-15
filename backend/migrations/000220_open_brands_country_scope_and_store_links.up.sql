-- 000220: Open Vertical-Free Brands (Global vs Local Country Scope),
-- Store-Level Brand Assignment (merchants.brand_id), Master Product brand_id,
-- and backfill of products.brand_id, master_products.brand_id, and merchants.brand_id.

-- 1. Add Global vs Local Country scope to brands
ALTER TABLE brands
    ADD COLUMN IF NOT EXISTS is_global BOOLEAN NOT NULL DEFAULT true,
    ADD COLUMN IF NOT EXISTS country_id UUID REFERENCES countries(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_brands_scope
    ON brands (is_global, country_id, is_active, status, name);

-- Mark all existing brands as open across all verticals (vertical_slugs = '{all}')
UPDATE brands
SET vertical_slug = '',
    vertical_slugs = ARRAY['all']::text[]
WHERE vertical_slugs IS NULL OR vertical_slugs <> ARRAY['all']::text[];

-- Use Bento & Box's real uploaded logo if available on merchants
UPDATE brands b
SET logo_url = m.logo_url,
    updated_at = now()
FROM merchants m
WHERE b.slug = 'bento-box'
  AND m.business_name ILIKE 'Bento & Box%'
  AND m.deleted_at IS NULL
  AND COALESCE(TRIM(m.logo_url), '') <> ''
  AND m.logo_url LIKE '%/media/%';

-- 2. Add brand_id to merchants (Store-Level Brand Assignment)
ALTER TABLE merchants
    ADD COLUMN IF NOT EXISTS brand_id UUID REFERENCES brands(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_merchants_brand_id
    ON merchants (brand_id) WHERE brand_id IS NOT NULL;

-- Backfill merchants.brand_id where business_name matches an existing brand name or slug
UPDATE merchants m
SET brand_id = b.id
FROM brands b
WHERE m.brand_id IS NULL
  AND m.deleted_at IS NULL
  AND (
      LOWER(TRIM(m.business_name)) = LOWER(TRIM(b.name))
      OR LOWER(TRIM(COALESCE(m.slug, ''))) = LOWER(TRIM(b.slug))
  );

-- 3. Add brand_id to master_products
ALTER TABLE master_products
    ADD COLUMN IF NOT EXISTS brand_id UUID REFERENCES brands(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_master_products_brand_id
    ON master_products (brand_id) WHERE brand_id IS NOT NULL;

-- 4. Backfill products.brand_id from existing products.brand text so Linked Products count is accurate
UPDATE products p
SET brand_id = b.id
FROM brands b
WHERE p.brand_id IS NULL
  AND p.deleted_at IS NULL
  AND COALESCE(TRIM(p.brand), '') <> ''
  AND (
      LOWER(TRIM(p.brand)) = LOWER(TRIM(b.name))
      OR LOWER(TRIM(p.brand)) = LOWER(TRIM(b.slug))
  );

-- 5. Backfill master_products.brand_id from existing master_products.brand text
UPDATE master_products mp
SET brand_id = b.id
FROM brands b
WHERE mp.brand_id IS NULL
  AND COALESCE(TRIM(mp.brand), '') <> ''
  AND (
      LOWER(TRIM(mp.brand)) = LOWER(TRIM(b.name))
      OR LOWER(TRIM(mp.brand)) = LOWER(TRIM(b.slug))
  );
