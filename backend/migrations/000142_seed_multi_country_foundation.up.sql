-- 000142_seed_multi_country_foundation.up.sql
-- Idempotent seed: BD + GB country config, the verticals -> services tree, and
-- per-country service enablement. Safe to run more than once (every insert is
-- ON CONFLICT DO UPDATE / DO NOTHING) and safe on a database that already has
-- BD/GB rows in `countries` (upserts by the existing unique `code`, never inserts
-- a duplicate).
BEGIN;

-- ── 1. Countries ─────────────────────────────────────────────────────────────
INSERT INTO countries (code, name, currency, currency_code, currency_symbol, phone_code, distance_unit, tax_rules, default_lat, default_lng, is_active)
VALUES
  ('BD', 'Bangladesh',     'BDT', 'BDT', '৳', '+880', 'km',    '{"vat_pct":5,"tax_inclusive":true}'::jsonb,  23.8103, 90.4125, true),
  ('GB', 'United Kingdom', 'GBP', 'GBP', '£', '+44',  'miles', '{"vat_pct":20,"tax_inclusive":true}'::jsonb, 51.5074, -0.1278, true)
ON CONFLICT (code) DO UPDATE SET
  currency_code  = EXCLUDED.currency_code,
  currency_symbol = EXCLUDED.currency_symbol,
  phone_code     = EXCLUDED.phone_code,
  distance_unit  = EXCLUDED.distance_unit,
  tax_rules      = countries.tax_rules || EXCLUDED.tax_rules,
  default_lat    = COALESCE(countries.default_lat, EXCLUDED.default_lat),
  default_lng    = COALESCE(countries.default_lng, EXCLUDED.default_lng),
  is_active      = true,
  updated_at     = now();

-- ── 2. Verticals -> Services tree ────────────────────────────────────────────
INSERT INTO verticals (slug, name, name_bn, icon, sort_order) VALUES
  ('food_delivery',  'Food Delivery',     'খাবার ডেলিভারি',     'utensils',     10),
  ('grocery_retail', 'Grocery & Retail',  'গ্রোসারি ও রিটেইল',   'shopping-bag', 20),
  ('pharmacy_health','Pharmacy & Health', 'ফার্মেসি ও স্বাস্থ্য', 'pill',         30),
  ('rides_mobility', 'Rides & Mobility',  'রাইড ও যাতায়াত',      'car',          40),
  ('parcel_courier', 'Parcel & Courier',  'পার্সেল ও কুরিয়ার',   'package',      50),
  ('home_services',  'Home Services',     'হোম সার্ভিস',         'wrench',       60)
ON CONFLICT (slug) DO UPDATE SET
  name = EXCLUDED.name, name_bn = EXCLUDED.name_bn, icon = EXCLUDED.icon,
  sort_order = EXCLUDED.sort_order, is_active = true, updated_at = now();

INSERT INTO services (vertical_id, slug, name, name_bn, icon, sort_order)
SELECT v.id, x.slug, x.name, x.name_bn, x.icon, x.sort_order
FROM (VALUES
  ('food_delivery',  'restaurant',    'Restaurant',     'রেস্তোরাঁ',        'utensils',      10),
  ('food_delivery',  'cloud_kitchen', 'Cloud Kitchen',  'ক্লাউড কিচেন',     'cooking-pot',   20),
  ('food_delivery',  'bakery',        'Bakery',         'বেকারি',           'croissant',     30),
  ('grocery_retail', 'grocery',       'Grocery',        'মুদি দোকান',       'shopping-cart', 10),
  ('grocery_retail', 'supermarket',   'Supermarket',    'সুপারমার্কেট',      'shopping-bag',  20),
  ('grocery_retail', 'fashion',       'Fashion',        'ফ্যাশন',           'shirt',         30),
  ('grocery_retail', 'electronics',   'Electronics',    'ইলেকট্রনিক্স',      'cpu',           40),
  ('pharmacy_health','pharmacy',      'Pharmacy',       'ফার্মেসি',          'pill',          10),
  ('rides_mobility', 'ride',          'Ride',           'রাইড',             'car',           10),
  ('parcel_courier', 'parcel',       'Parcel',         'পার্সেল',           'package',       10),
  ('home_services',  'home_service',  'Home Service',   'হোম সার্ভিস',       'wrench',        10)
) AS x(vertical_slug, slug, name, name_bn, icon, sort_order)
JOIN verticals v ON v.slug = x.vertical_slug
ON CONFLICT (slug) DO UPDATE SET
  vertical_id = EXCLUDED.vertical_id, name = EXCLUDED.name, name_bn = EXCLUDED.name_bn,
  icon = EXCLUDED.icon, sort_order = EXCLUDED.sort_order, is_active = true, updated_at = now();

-- Enable every seeded service for both BD and GB.
INSERT INTO country_services (country_id, service_id, is_active, sort_order)
SELECT c.id, s.id, true, s.sort_order
FROM countries c
CROSS JOIN services s
WHERE c.code IN ('BD', 'GB')
ON CONFLICT (country_id, service_id) DO UPDATE SET is_active = true, updated_at = now();

-- ── 3. Reconciliation pass ───────────────────────────────────────────────────
-- 000141 ran its vertical_id/service_id backfills before this seed existed, so
-- they mostly no-op'd. Re-run them now (all guarded by IS NULL, so safe even if
-- this migration is re-applied) so merchants/orders/etc. actually end up scoped.
UPDATE merchants m
SET service_id = s.id, vertical_id = s.vertical_id
FROM services s
WHERE s.slug = m.business_type AND m.service_id IS NULL;

UPDATE merchants m
SET service_id = s.id, vertical_id = s.vertical_id
FROM services s
WHERE m.service_id IS NULL
  AND s.slug = 'grocery'
  AND m.business_type IN ('grocery_mart', 'retail', 'super_store', 'pound_store', 'corner_shop');

INSERT INTO merchant_services (merchant_id, service_id, is_primary)
SELECT m.id, m.service_id, true
FROM merchants m
WHERE m.service_id IS NOT NULL
ON CONFLICT (merchant_id, service_id) DO NOTHING;

UPDATE orders o
SET vertical_id = m.vertical_id, service_id = m.service_id
FROM merchants m
WHERE o.merchant_id = m.id AND o.vertical_id IS NULL AND m.vertical_id IS NOT NULL;

UPDATE merchant_promotions mp
SET vertical_id = m.vertical_id
FROM merchants m
WHERE mp.merchant_id = m.id AND mp.vertical_id IS NULL AND m.vertical_id IS NOT NULL;

-- business_types <-> services cross-link, by matching slug (same mapping as merchants above).
UPDATE business_types bt
SET service_id = s.id, vertical_id = s.vertical_id
FROM services s
WHERE s.slug = bt.slug AND bt.service_id IS NULL;

UPDATE business_types bt
SET service_id = s.id, vertical_id = s.vertical_id
FROM services s
WHERE bt.service_id IS NULL
  AND s.slug = 'grocery'
  AND bt.slug IN ('grocery_mart', 'retail', 'super_store', 'pound_store', 'corner_shop');

-- ── 4. Sample modifier-group verification data ──────────────────────────────
-- Intentionally skipped: product_modifier_groups.product_id is NOT NULL and FKs
-- to a real products row, so demonstrating this would mean fabricating a fake
-- product into a merchant's live catalogue. Verification instead checks the
-- tables/constraints directly (see the Part 4 verification queries) rather than
-- seeding synthetic sample data into production.

COMMIT;
