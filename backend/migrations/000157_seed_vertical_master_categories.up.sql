-- 000157_seed_vertical_master_categories.up.sql
-- Seed starter Master Categories for Pharmacy & Grocery/Retail verticals so
-- SyncMasterCategoriesForMerchant automatically populates categories on all
-- existing and newly registered non-food stores.
BEGIN;

-- Pharmacy & Health Master Categories
INSERT INTO merchant_categories (
	name, name_bn, slug, vertical, vertical_id, service_id, country_id,
	color_hex, sort_order, is_active, is_featured,
	allow_merchant_subcategories, is_locked_by_admin, translations
)
SELECT
	seed.name, '', seed.slug, 'pharmacy', v.id, NULL, NULL,
	seed.color_hex, seed.sort_order, true, seed.is_featured,
	true, true, '{}'::jsonb
FROM verticals v
CROSS JOIN (VALUES
	('Prescription Medicines', 'rx-prescription-medicines', '#059669', 1, true),
	('OTC & Pain Relief', 'otc-pain-relief', '#0284C7', 2, true),
	('Vitamins & Supplements', 'vitamins-supplements', '#7C3AED', 3, true),
	('Personal Care & Hygiene', 'pharmacy-personal-care', '#EC4899', 4, false),
	('First Aid & Medical Devices', 'first-aid-medical-devices', '#EA580C', 5, false)
) AS seed(name, slug, color_hex, sort_order, is_featured)
WHERE v.slug = 'pharmacy_health'
ON CONFLICT (slug) DO UPDATE SET
	vertical_id = COALESCE(merchant_categories.vertical_id, EXCLUDED.vertical_id),
	is_active = true;

-- Grocery & Retail Master Categories
INSERT INTO merchant_categories (
	name, name_bn, slug, vertical, vertical_id, service_id, country_id,
	color_hex, sort_order, is_active, is_featured,
	allow_merchant_subcategories, is_locked_by_admin, translations
)
SELECT
	seed.name, '', seed.slug, 'grocery_mart', v.id, NULL, NULL,
	seed.color_hex, seed.sort_order, true, seed.is_featured,
	true, true, '{}'::jsonb
FROM verticals v
CROSS JOIN (VALUES
	('Fresh Produce', 'grocery-fresh-produce', '#16A34A', 1, true),
	('Dairy & Eggs', 'grocery-dairy-eggs', '#2563EB', 2, true),
	('Pantry & Staples', 'grocery-pantry-staples', '#D97706', 3, true),
	('Beverages & Snacks', 'grocery-beverages-snacks', '#0891B2', 4, false),
	('Household Essentials', 'grocery-household-essentials', '#4F46E5', 5, false)
) AS seed(name, slug, color_hex, sort_order, is_featured)
WHERE v.slug = 'grocery_retail'
ON CONFLICT (slug) DO UPDATE SET
	vertical_id = COALESCE(merchant_categories.vertical_id, EXCLUDED.vertical_id),
	is_active = true;

COMMIT;
