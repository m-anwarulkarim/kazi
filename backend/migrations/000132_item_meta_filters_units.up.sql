-- 000132_item_meta_filters_units.up.sql
-- Adds:
--   1. Product short_name (for KOT kitchen print), spice_level (6 levels), ai_description, unit_id
--   2. Merchant offers_delivery flag (false => Collection Only badge)
--   3. OrderItem short_name snapshot for kitchen printing
--   4. Admin-managed dynamic catalog_filters (Halal, Kosher, Vegetarian, Highest Rated, Hot Selling, etc.)
--   5. Admin-managed hierarchical product_unit_groups & product_units (Weight, Volume, Count, Meal/Set)
--   6. Backfill product base currency from merchant's country currency when mismatched

BEGIN;

-- 1. Products metadata columns
ALTER TABLE products
  ADD COLUMN IF NOT EXISTS short_name VARCHAR(60),
  ADD COLUMN IF NOT EXISTS spice_level VARCHAR(20),
  ADD COLUMN IF NOT EXISTS ai_description TEXT,
  ADD COLUMN IF NOT EXISTS ai_description_bn TEXT,
  ADD COLUMN IF NOT EXISTS unit_id UUID;

CREATE INDEX IF NOT EXISTS idx_products_spice_level ON products (spice_level) WHERE spice_level IS NOT NULL;

-- 2. Merchants delivery flag (delivery is default; false => Collection Only)
ALTER TABLE merchants
  ADD COLUMN IF NOT EXISTS offers_delivery BOOLEAN NOT NULL DEFAULT TRUE;

-- 3. Order items short_name snapshot for KOT kitchen tickets
ALTER TABLE order_items
  ADD COLUMN IF NOT EXISTS short_name VARCHAR(60);

-- 4. Admin-managed dynamic catalog filters (never hardcoded)
CREATE TABLE IF NOT EXISTS catalog_filters (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  slug VARCHAR(60) NOT NULL UNIQUE,
  label VARCHAR(100) NOT NULL,
  label_bn VARCHAR(100),
  filter_type VARCHAR(30) NOT NULL DEFAULT 'dietary', -- dietary | attribute | sort
  tag_value VARCHAR(80) NOT NULL,
  icon_name VARCHAR(50) NOT NULL DEFAULT 'sparkles',
  sort_order INT NOT NULL DEFAULT 0,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_catalog_filters_active_sort ON catalog_filters (is_active, sort_order);

INSERT INTO catalog_filters (slug, label, label_bn, filter_type, tag_value, icon_name, sort_order, is_active)
VALUES
  ('halal', 'Halal', 'হালাল', 'dietary', 'halal', 'shield-check', 10, TRUE),
  ('kosher', 'Kosher', 'কোশার', 'dietary', 'kosher', 'check-circle', 20, TRUE),
  ('non-kosher', 'Non-Kosher', 'নন-কোশার', 'dietary', 'non_kosher', 'utensils', 30, TRUE),
  ('vegetarian', 'Vegetarian', 'নিরামিষ', 'dietary', 'vegetarian', 'leaf', 40, TRUE),
  ('non-vegetarian', 'Non-Vegetarian', 'আমিষ', 'dietary', 'non_vegetarian', 'flame', 50, TRUE),
  ('highest-rated', 'Highest Rated', 'সর্বোচ্চ রেটিং', 'sort', 'rating', 'star', 60, TRUE),
  ('hot-selling', 'Hot Selling', 'বেস্ট সেলার', 'sort', 'popular', 'trending-up', 70, TRUE)
ON CONFLICT (slug) DO NOTHING;

-- 5. Admin-managed hierarchical unit groups & units
CREATE TABLE IF NOT EXISTS product_unit_groups (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  slug VARCHAR(60) NOT NULL UNIQUE,
  name VARCHAR(100) NOT NULL,
  name_bn VARCHAR(100),
  sort_order INT NOT NULL DEFAULT 0,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS product_units (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  group_id UUID NOT NULL REFERENCES product_unit_groups(id) ON DELETE CASCADE,
  code VARCHAR(30) NOT NULL,
  label VARCHAR(80) NOT NULL,
  label_bn VARCHAR(80),
  sort_order INT NOT NULL DEFAULT 0,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (group_id, code)
);

CREATE INDEX IF NOT EXISTS idx_product_units_group_sort ON product_units (group_id, sort_order);

INSERT INTO product_unit_groups (slug, name, name_bn, sort_order, is_active)
VALUES
  ('weight', 'Weight', 'ওজন', 10, TRUE),
  ('volume', 'Volume & Drinks', 'তরল ও পানীয়', 20, TRUE),
  ('count', 'Piece & Pack', 'পিস ও প্যাক', 30, TRUE),
  ('meal', 'Meal & Set', 'মিল ও সেট', 40, TRUE)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO product_units (group_id, code, label, label_bn, sort_order, is_active)
SELECT g.id, v.code, v.label, v.label_bn, v.sort_order, TRUE
FROM product_unit_groups g
JOIN (VALUES
  ('weight', 'g', 'Gram (g)', 'গ্রাম', 10),
  ('weight', 'kg', 'Kilogram (kg)', 'কেজি', 20),
  ('weight', 'lb', 'Pound (lb)', 'পাউন্ড', 30),
  ('weight', 'oz', 'Ounce (oz)', 'আউন্স', 40),
  ('volume', 'ml', 'Milliliter (ml)', 'মিলি', 10),
  ('volume', 'L', 'Liter (L)', 'লিটার', 20),
  ('count', 'pcs', 'Piece (pcs)', 'পিস', 10),
  ('count', 'pack', 'Pack', 'প্যাক', 20),
  ('count', 'dozen', 'Dozen (12 pcs)', 'ডজন', 30),
  ('meal', 'set_meal', 'Set Meal', 'সেট মিল', 10),
  ('meal', 'meal_box', 'Meal Box', 'মিল বক্স', 20),
  ('meal', 'lunch_box', 'Lunch Box', 'লাঞ্চ বক্স', 30),
  ('meal', 'dinner_set', 'Dinner Set', 'ডিনার সেট', 40),
  ('meal', 'platter', 'Platter', 'প্ল্যাটার', 50)
) AS v(group_slug, code, label, label_bn, sort_order)
  ON g.slug = v.group_slug
ON CONFLICT (group_id, code) DO NOTHING;

-- 6. Backfill product base currency from merchant's country currency when product defaulted to BDT
UPDATE products p
SET currency = c.currency
FROM merchants m
JOIN countries c ON c.id = m.country_id
WHERE p.merchant_id = m.id
  AND c.currency IS NOT NULL
  AND c.currency <> ''
  AND (p.currency IS NULL OR p.currency = '' OR (p.currency = 'BDT' AND c.currency <> 'BDT'));

COMMIT;
