-- 000181_vertical_scoped_brands_and_units.up.sql
-- Adds vertical scoping to `brands` and tags existing vertical-specific brands & unit groups
-- so Restaurants only see Food + shared brands/units, Pharmacies only see Pharmacy + shared, etc.

ALTER TABLE brands
    ADD COLUMN IF NOT EXISTS vertical_slug VARCHAR(60) NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_brands_vertical_slug
    ON brands (vertical_slug, is_active, name);

-- Tag seeded starter brands into their primary verticals (only when still unscoped '')
UPDATE brands
SET vertical_slug = 'pharmacy', updated_at = NOW()
WHERE vertical_slug = ''
  AND LOWER(slug) IN ('square', 'square-pharma', 'beximco', 'beximco-pharma', 'incepta', 'acme', 'renata', 'gsk', 'pfizer', 'novartis', 'sanofi', 'healthcare-pharma');

UPDATE brands
SET vertical_slug = 'grocery_mart', updated_at = NOW()
WHERE vertical_slug = ''
  AND LOWER(slug) IN ('pran', 'aarong', 'aci', 'fresh', 'teer', 'rupchanda', 'radhuni', 'unilever', 'nestle', 'coca-cola', 'pepsi', 'ispahani', 'olympic', 'danish', 'kraft', 'heinz', 'trolley');

UPDATE brands
SET vertical_slug = 'electronics', updated_at = NOW()
WHERE vertical_slug = ''
  AND LOWER(slug) IN ('apple', 'samsung', 'sony', 'xiaomi', 'anker', 'walton', 'baseus', 'logitech');

UPDATE brands
SET vertical_slug = 'fashion', updated_at = NOW()
WHERE vertical_slug = ''
  AND LOWER(slug) IN ('nike', 'adidas', 'zara', 'hm', 'uniqlo', 'yellow', 'ecstasy', 'apex', 'bata');

-- Ensure vertical-specific product_unit_groups have vertical_slug set (keeping weight/volume/count global '')
UPDATE product_unit_groups
SET vertical_slug = 'pharmacy', updated_at = NOW()
WHERE vertical_slug = ''
  AND (
      LOWER(slug) LIKE '%pharma%'
      OR LOWER(slug) LIKE '%medicine%'
      OR LOWER(slug) LIKE '%dosage%'
      OR LOWER(name) LIKE '%pharma%'
      OR LOWER(name) LIKE '%medicine%'
      OR LOWER(name) LIKE '%dosage%'
  );

UPDATE product_unit_groups
SET vertical_slug = 'food', updated_at = NOW()
WHERE vertical_slug = ''
  AND (
      LOWER(slug) LIKE '%portion%'
      OR LOWER(slug) LIKE '%serving%'
      OR LOWER(slug) LIKE '%meal%'
      OR LOWER(slug) LIKE '%dish%'
      OR LOWER(name) LIKE '%portion%'
      OR LOWER(name) LIKE '%serving%'
  );
