-- 000182_production_catalog_cleanup_and_essentials.up.sql
-- Production-Readiness Catalog Cleanup & Launch Essentials (BD + UK):
-- 1) Merge/deactivate 6 duplicate Global Categories & re-parent Food children off cuisine parents
-- 2) Scope tableware unit group to retail, deactivate redundant unit codes, add Pharmacy & Food units
-- 3) Fix Incepta Pharma brand scope & seed essential BD + UK launch brands
-- 4) Fix master_products vertical & master_category_id assignments
-- 5) Soft-delete ONLY the 3 empty 0-product test stores, fix Kazi Care Pharmacy country_id,
--    categorize merchant 1's 6 pharmacy products, and link Bento & Box + Haq Plus cuisines.
-- 6) Seed missing launch cuisines & categories (food, grocery_mart, pharmacy).

BEGIN;

-- ============================================================================
-- 1. SEED MISSING LAUNCH CUISINES & GLOBAL CATEGORIES (needed before re-parenting)
-- ============================================================================
INSERT INTO merchant_categories (
    slug, name, name_bn, vertical, taxonomy_type, sort_order, is_active, is_featured,
    allow_merchant_subcategories, is_locked_by_admin, translations
) VALUES
    -- Missing Launch Cuisines (UK + BD)
    ('peri-peri',       'Peri-Peri & Portuguese', 'পেরি-পেরি ও পর্তুগিজ', 'food', 'cuisine', 23, true, true, true, true, '{"en":{"name":"Peri-Peri & Portuguese"},"bn":{"name":"পেরি-পেরি ও পর্তুগিজ"}}'::jsonb),
    ('desserts-shakes', 'Desserts & Shakes',      'ডেজার্ট ও শেকস',      'food', 'cuisine', 24, true, true, true, true, '{"en":{"name":"Desserts & Shakes"},"bn":{"name":"ডেজার্ট ও শেকস"}}'::jsonb),

    -- Clean Food Category Roots (for re-parenting + launch essentials)
    ('burgers-fast-food',   'Burgers & Fast Food',   'বার্গার ও ফাস্ট ফুড',  'food', 'category', 11, true, true, true, true, '{"en":{"name":"Burgers & Fast Food"},"bn":{"name":"বার্গার ও ফাস্ট ফুড"}}'::jsonb),
    ('rice-noodles',        'Rice & Noodles',        'রাইস ও নুডলস',        'food', 'category', 12, true, true, true, true, '{"en":{"name":"Rice & Noodles"},"bn":{"name":"রাইস ও নুডলস"}}'::jsonb),
    ('starters-appetizers', 'Starters & Appetizers', 'স্টার্টার ও অ্যাপিটাইজার', 'food', 'category', 13, true, true, true, true, '{"en":{"name":"Starters & Appetizers"},"bn":{"name":"স্টার্টার ও অ্যাপিটাইজার"}}'::jsonb),
    ('curries-mains',       'Curries & Mains',       'কারি ও মেইন কোর্স',    'food', 'category', 14, true, true, true, true, '{"en":{"name":"Curries & Mains"},"bn":{"name":"কারি ও মেইন কোর্স"}}'::jsonb),
    ('grilled-kebabs',      'Grilled & Kebabs',      'গ্রিল ও কাবাব',       'food', 'category', 15, true, true, true, true, '{"en":{"name":"Grilled & Kebabs"},"bn":{"name":"গ্রিল ও কাবাব"}}'::jsonb),
    ('sides-extras',        'Sides & Extras',        'সাইডস ও এক্সট্রা',    'food', 'category', 16, true, false, true, true, '{"en":{"name":"Sides & Extras"},"bn":{"name":"সাইডস ও এক্সট্রা"}}'::jsonb),

    -- Missing Grocery / Mart Launch Categories
    ('mart-meat-fish',      'Meat, Poultry & Fish', 'মাংস ও মাছ',           'grocery_mart', 'category', 15, true, true, true, true, '{"en":{"name":"Meat, Poultry & Fish"},"bn":{"name":"মাংস ও মাছ"}}'::jsonb),
    ('mart-fresh-fruits',   'Fresh Fruits',         'তাজা ফলমূল',           'grocery_mart', 'category', 16, true, true, true, true, '{"en":{"name":"Fresh Fruits"},"bn":{"name":"তাজা ফলমূল"}}'::jsonb),
    ('mart-frozen-foods',   'Frozen Foods',         'ফ্রোজেন খাবার',        'grocery_mart', 'category', 17, true, false, true, true, '{"en":{"name":"Frozen Foods"},"bn":{"name":"ফ্রোজেন খাবার"}}'::jsonb),
    ('mart-bakery-bread',   'Bakery & Bread',       'বেকারি ও পাউরুটি',     'grocery_mart', 'category', 18, true, false, true, true, '{"en":{"name":"Bakery & Bread"},"bn":{"name":"বেকারি ও পাউরুটি"}}'::jsonb),
    ('mart-baby-pet-care',  'Baby & Pet Care',      'বেবি ও পেট কেয়ার',    'grocery_mart', 'category', 19, true, false, true, true, '{"en":{"name":"Baby & Pet Care"},"bn":{"name":"বেবি ও পেট কেয়ার"}}'::jsonb),

    -- Missing Pharmacy Launch Categories
    ('pharmacy-cold-flu',      'Cold, Flu & Allergy',       'সর্দি, কাশি ও অ্যালার্জি', 'pharmacy', 'category', 10, true, true, true, true, '{"en":{"name":"Cold, Flu & Allergy"},"bn":{"name":"সর্দি, কাশি ও অ্যালার্জি"}}'::jsonb),
    ('pharmacy-digestive',     'Digestive & Stomach Care',  'গ্যাস্ট্রিক ও হজম',        'pharmacy', 'category', 11, true, true, true, true, '{"en":{"name":"Digestive & Stomach Care"},"bn":{"name":"গ্যাস্ট্রিক ও হজম"}}'::jsonb),
    ('pharmacy-skin-derma',    'Skin & Derma Care',         'ত্বক ও ডার্মা কেয়ার',     'pharmacy', 'category', 12, true, false, true, true, '{"en":{"name":"Skin & Derma Care"},"bn":{"name":"ত্বক ও ডার্মা কেয়ার"}}'::jsonb),
    ('pharmacy-baby-maternal', 'Baby & Maternal Care',      'শিশু ও মাতৃস্বাস্থ্য',     'pharmacy', 'category', 13, true, false, true, true, '{"en":{"name":"Baby & Maternal Care"},"bn":{"name":"শিশু ও মাতৃস্বাস্থ্য"}}'::jsonb)
ON CONFLICT (slug) DO NOTHING;

-- ============================================================================
-- 2. MERGE & DEACTIVATE 6 DUPLICATE GLOBAL CATEGORIES
-- ============================================================================
DO $$
DECLARE
    pair RECORD;
    old_id UUID;
    canon_id UUID;
BEGIN
    FOR pair IN
        SELECT * FROM (VALUES
            ('grocery-dairy-eggs',        'mart-dairy'),
            ('grocery-fresh-produce',     'mart-vegetables'),
            ('grocery-pantry-staples',    'mart-staples'),
            ('grocery-beverages-snacks',  'mart-snacks'),
            ('grocery',                   'mart-staples'),
            ('mart-pharmacy',             'first-aid-medical-devices')
        ) AS t(dup_slug, canonical_slug)
    LOOP
        SELECT id INTO old_id FROM merchant_categories WHERE slug = pair.dup_slug LIMIT 1;
        SELECT id INTO canon_id FROM merchant_categories WHERE slug = pair.canonical_slug LIMIT 1;

        IF old_id IS NOT NULL AND canon_id IS NOT NULL AND old_id <> canon_id THEN
            -- Re-point any child merchant_categories
            UPDATE merchant_categories SET parent_id = canon_id WHERE parent_id = old_id;
            -- Re-point any master_products
            UPDATE master_products SET master_category_id = canon_id WHERE master_category_id = old_id;
            -- Re-point any store product_categories that don't already have canon_id
            UPDATE product_categories pc
            SET master_category_id = canon_id
            WHERE pc.master_category_id = old_id
              AND NOT EXISTS (
                  SELECT 1 FROM product_categories pc2
                  WHERE pc2.merchant_id = pc.merchant_id AND pc2.master_category_id = canon_id
              );
            -- Deactivate duplicate global category cleanly
            UPDATE merchant_categories
            SET is_active = false, is_featured = false
            WHERE id = old_id;
        END IF;
    END LOOP;
END $$;

-- Re-parent Food children currently sitting under cuisine parents ('fast-food', 'chinese')
UPDATE merchant_categories
SET parent_id = (SELECT id FROM merchant_categories WHERE slug = 'burgers-fast-food' LIMIT 1)
WHERE slug IN ('food-gourmet-burgers', 'food-fried-chicken', 'food-wraps-fries')
  AND EXISTS (SELECT 1 FROM merchant_categories WHERE slug = 'burgers-fast-food');

UPDATE merchant_categories
SET parent_id = (SELECT id FROM merchant_categories WHERE slug = 'rice-noodles' LIMIT 1)
WHERE slug IN ('noodles', 'fried-rice', 'soups-dim-sum')
  AND EXISTS (SELECT 1 FROM merchant_categories WHERE slug = 'rice-noodles');

-- ============================================================================
-- 3. UNITS: FIX SCOPES, DEACTIVATE REDUNDANT CODES, ADD PHARMACY & FOOD UNITS
-- ============================================================================
UPDATE product_unit_groups
SET vertical_slug = 'retail', updated_at = NOW()
WHERE slug = 'tableware' AND COALESCE(vertical_slug, '') = '';

UPDATE product_units
SET is_active = false, updated_at = NOW()
WHERE LOWER(code) IN ('gr', 'gm', 'ltr', 'packed_lunch', 'box_lunch');

-- Create Pharmacy & Dosage unit group
INSERT INTO product_unit_groups (id, slug, name, name_bn, vertical_slug, sort_order, is_active, created_at, updated_at)
VALUES (gen_random_uuid(), 'pharmacy-dosage', 'Pharmacy & Dosage', 'ফার্মেসি ও ডোজ', 'pharmacy', 45, true, NOW(), NOW())
ON CONFLICT (slug) DO UPDATE SET
    vertical_slug = 'pharmacy',
    is_active = true,
    updated_at = NOW();

-- Seed Pharmacy units
INSERT INTO product_units (id, group_id, code, label, label_bn, sort_order, is_active, created_at, updated_at)
SELECT gen_random_uuid(), g.id, v.code, v.label, v.label_bn, v.sort_order, true, NOW(), NOW()
FROM product_unit_groups g
CROSS JOIN (VALUES
    ('tab',     'Tablet',       'ট্যাবলেট',    1),
    ('cap',     'Capsule',      'ক্যাপসুল',    2),
    ('strip',   'Strip',        'স্ট্রিপ',     3),
    ('blister', 'Blister Pack', 'ব্লিস্টার প্যাক', 4),
    ('bottle',  'Bottle',       'বোতল',       5),
    ('tube',    'Tube',         'টিউব',       6),
    ('sachet',  'Sachet',       'স্যাশে',      7),
    ('inhaler', 'Inhaler',      'ইনহেলার',    8),
    ('box',     'Box',          'বক্স',       9)
) AS v(code, label, label_bn, sort_order)
WHERE g.slug = 'pharmacy-dosage'
  AND NOT EXISTS (
      SELECT 1 FROM product_units u WHERE u.group_id = g.id AND LOWER(u.code) = LOWER(v.code)
  );

-- Seed missing Food units under Meal & Set
INSERT INTO product_units (id, group_id, code, label, label_bn, sort_order, is_active, created_at, updated_at)
SELECT gen_random_uuid(), g.id, v.code, v.label, v.label_bn, v.sort_order, true, NOW(), NOW()
FROM product_unit_groups g
CROSS JOIN (VALUES
    ('plate', 'Plate', 'প্লেট', 20),
    ('bowl',  'Bowl',  'বাটি',  21),
    ('half',  'Half',  'হাফ',   22),
    ('full',  'Full',  'ফুল',   23),
    ('slice', 'Slice', 'স্লাইস', 24),
    ('cup',   'Cup',   'কাপ',   25)
) AS v(code, label, label_bn, sort_order)
WHERE g.slug = 'meal'
  AND NOT EXISTS (
      SELECT 1 FROM product_units u WHERE u.group_id = g.id AND LOWER(u.code) = LOWER(v.code)
  );

-- ============================================================================
-- 4. BRANDS: FIX INCEPTA PHARMA SCOPE & SEED LAUNCH BRANDS (BD + UK)
-- ============================================================================
UPDATE brands
SET vertical_slug = 'pharmacy', updated_at = NOW()
WHERE slug = 'incepta-pharma';

INSERT INTO brands (id, name, slug, vertical_slug, is_active, created_at, updated_at) VALUES
    (gen_random_uuid(), 'Renata',     'renata',     'pharmacy',     true, NOW(), NOW()),
    (gen_random_uuid(), 'ACI Pharma', 'aci-pharma', 'pharmacy',     true, NOW(), NOW()),
    (gen_random_uuid(), 'GSK',        'gsk',        'pharmacy',     true, NOW(), NOW()),
    (gen_random_uuid(), 'Panadol',    'panadol',    'pharmacy',     true, NOW(), NOW()),
    (gen_random_uuid(), 'Nurofen',    'nurofen',    'pharmacy',     true, NOW(), NOW()),
    (gen_random_uuid(), 'Pepsi',      'pepsi',      'grocery_mart', true, NOW(), NOW()),
    (gen_random_uuid(), 'Fresh',      'fresh',      'grocery_mart', true, NOW(), NOW()),
    (gen_random_uuid(), 'Teer',       'teer',       'grocery_mart', true, NOW(), NOW()),
    (gen_random_uuid(), 'Ispahani',   'ispahani',   'grocery_mart', true, NOW(), NOW()),
    (gen_random_uuid(), 'Heinz',      'heinz',      'grocery_mart', true, NOW(), NOW()),
    (gen_random_uuid(), 'Apple',      'apple',      'electronics',  true, NOW(), NOW()),
    (gen_random_uuid(), 'Samsung',    'samsung',    'electronics',  true, NOW(), NOW()),
    (gen_random_uuid(), 'Anker',      'anker',      'electronics',  true, NOW(), NOW())
ON CONFLICT (slug) DO UPDATE SET
    vertical_slug = CASE WHEN brands.vertical_slug = '' THEN EXCLUDED.vertical_slug ELSE brands.vertical_slug END,
    is_active = true,
    updated_at = NOW();

-- ============================================================================
-- 5. MASTER PRODUCTS: FIX WRONG VERTICALS & NULL master_category_id
-- ============================================================================
UPDATE master_products
SET vertical = 'grocery_mart',
    master_category_id = COALESCE(master_category_id, (SELECT id FROM merchant_categories WHERE slug = 'mart-vegetables' LIMIT 1)),
    updated_at = NOW()
WHERE LOWER(name) LIKE '%deshi red onion%';

UPDATE master_products
SET vertical = 'pharmacy',
    master_category_id = COALESCE(master_category_id, (SELECT id FROM merchant_categories WHERE slug = 'otc-pain-relief' LIMIT 1)),
    updated_at = NOW()
WHERE LOWER(name) LIKE '%seclo 20mg%';

UPDATE master_products
SET master_category_id = COALESCE(master_category_id, (SELECT id FROM merchant_categories WHERE slug = 'dessert-bakery' LIMIT 1)),
    updated_at = NOW()
WHERE LOWER(name) LIKE '%baklava%';

UPDATE master_products
SET master_category_id = COALESCE(master_category_id, (SELECT id FROM merchant_categories WHERE slug = 'ramen' LIMIT 1)),
    updated_at = NOW()
WHERE LOWER(name) LIKE '%ramen%';

UPDATE master_products
SET master_category_id = COALESCE(master_category_id, (SELECT id FROM merchant_categories WHERE slug = 'fusion' LIMIT 1)),
    updated_at = NOW()
WHERE LOWER(name) LIKE '%teriyaki salmon bento%';

-- Catch-all fallback for any remaining master_products with NULL master_category_id
UPDATE master_products mp
SET master_category_id = (
    SELECT mc.id FROM merchant_categories mc
    WHERE COALESCE(mc.taxonomy_type, 'category') = 'category'
      AND mc.is_active = true
      AND mc.vertical = mp.vertical
    ORDER BY (mc.parent_id IS NOT NULL), mc.sort_order
    LIMIT 1
),
updated_at = NOW()
WHERE mp.master_category_id IS NULL;

-- ============================================================================
-- 6. CLEAN UP 3 EMPTY TEST STORES, FIX KAZI CARE PHARMACY, MERCHANT 1 & CUISINES
-- ============================================================================
-- Soft-delete ONLY the 3 empty 0-product test stores
UPDATE merchants
SET deleted_at = NOW(), status = 'suspended', updated_at = NOW()
WHERE deleted_at IS NULL
  AND LOWER(business_name) IN ('test kitchen bd', 'test store', 'a merchant')
  AND NOT EXISTS (
      SELECT 1 FROM products p WHERE p.merchant_id = merchants.id AND p.deleted_at IS NULL
  );

-- Fix Kazi Care Pharmacy missing country_id based on its products' currency
UPDATE merchants m
SET country_id = (
    SELECT c.id FROM countries c
    WHERE c.code = CASE
        WHEN EXISTS (SELECT 1 FROM products p WHERE p.merchant_id = m.id AND UPPER(COALESCE(p.currency, '')) = 'GBP')
        THEN 'GB'
        ELSE 'BD'
    END
    LIMIT 1
),
updated_at = NOW()
WHERE m.deleted_at IS NULL
  AND LOWER(m.business_name) = 'kazi care pharmacy'
  AND m.country_id IS NULL;

-- Ensure merchant 1 has Pharmacy product_categories and assign its 6 uncategorized products
DO $$
DECLARE
    m1_id UUID;
    cat_otc UUID;
    cat_vit UUID;
    cat_fa  UUID;
BEGIN
    SELECT id INTO m1_id FROM merchants WHERE deleted_at IS NULL AND LOWER(business_name) = 'merchant 1' LIMIT 1;
    IF m1_id IS NOT NULL THEN
        -- Ensure 3 core store pharmacy categories exist for merchant 1
        INSERT INTO product_categories (id, merchant_id, master_category_id, name, name_bn, slug, sort_order, is_active)
        SELECT gen_random_uuid(), m1_id, mc.id, mc.name, mc.name_bn, mc.slug, mc.sort_order, true
        FROM merchant_categories mc
        WHERE mc.slug IN ('otc-pain-relief', 'vitamins-supplements', 'first-aid-medical-devices')
          AND NOT EXISTS (
              SELECT 1 FROM product_categories pc WHERE pc.merchant_id = m1_id AND pc.master_category_id = mc.id
          );

        SELECT pc.id INTO cat_otc FROM product_categories pc JOIN merchant_categories mc ON mc.id = pc.master_category_id WHERE pc.merchant_id = m1_id AND mc.slug = 'otc-pain-relief' LIMIT 1;
        SELECT pc.id INTO cat_vit FROM product_categories pc JOIN merchant_categories mc ON mc.id = pc.master_category_id WHERE pc.merchant_id = m1_id AND mc.slug = 'vitamins-supplements' LIMIT 1;
        SELECT pc.id INTO cat_fa  FROM product_categories pc JOIN merchant_categories mc ON mc.id = pc.master_category_id WHERE pc.merchant_id = m1_id AND mc.slug = 'first-aid-medical-devices' LIMIT 1;

        UPDATE products SET category_id = cat_otc, updated_at = NOW()
        WHERE merchant_id = m1_id AND category_id IS NULL AND LOWER(name) LIKE '%paracetamol%';

        UPDATE products SET category_id = cat_vit, updated_at = NOW()
        WHERE merchant_id = m1_id AND category_id IS NULL AND (LOWER(name) LIKE '%vitamin%' OR LOWER(name) LIKE '%electrolyte%');

        UPDATE products SET category_id = COALESCE(cat_fa, cat_otc), updated_at = NOW()
        WHERE merchant_id = m1_id AND category_id IS NULL;
    END IF;
END $$;

-- Link Cuisines to Bento & Box (Japanese) and Haq Plus (Bangladeshi & Mughlai)
INSERT INTO merchant_category_map (merchant_id, category_id)
SELECT m.id, mc.id
FROM merchants m
JOIN merchant_categories mc ON mc.taxonomy_type = 'cuisine'
WHERE m.deleted_at IS NULL
  AND (
      (LOWER(m.business_name) = 'bento & box' AND mc.slug = 'japanese')
      OR (LOWER(m.business_name) = 'haq plus' AND mc.slug IN ('bangladeshi', 'mughlai'))
  )
ON CONFLICT DO NOTHING;

COMMIT;
