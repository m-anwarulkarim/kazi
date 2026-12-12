-- 000184_master_product_modifiers_and_category_trees.up.sql
-- 1) Add default_modifier_groups, default_addons, default_sku_variants JSONB columns to master_products
-- 2) Backfill valid local studio icon_url paths for all 17 categories/cuisines seeded in 000182
-- 3) Seed clean launch category trees (fashion, electronics, and essential Food/Pharmacy children)

BEGIN;

-- ============================================================================
-- 1. MASTER PRODUCTS: DEFAULT MODIFIERS, ADD-ONS & SKU VARIANTS (JSONB)
-- ============================================================================
ALTER TABLE master_products
    ADD COLUMN IF NOT EXISTS default_modifier_groups JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS default_addons          JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS default_sku_variants    JSONB NOT NULL DEFAULT '[]'::jsonb;

-- ============================================================================
-- 2. BACKFILL VALID LOCAL STUDIO ICON_URL FOR ALL 17 ITEMS FROM 000182
-- ============================================================================
UPDATE merchant_categories
SET icon_url = CASE slug
        -- 2 Cuisines
        WHEN 'peri-peri'              THEN '/images/catalog/cuisines/bbq-and-grill.jpg'
        WHEN 'desserts-shakes'        THEN '/images/catalog/categories/dessert-bakery.jpg'
        -- 6 Food Categories
        WHEN 'burgers-fast-food'      THEN '/images/catalog/cuisines/american.jpg'
        WHEN 'rice-noodles'           THEN '/images/catalog/cuisines/indo-chinese.jpg'
        WHEN 'starters-appetizers'    THEN '/images/catalog/cuisines/street-food.jpg'
        WHEN 'curries-mains'          THEN '/images/catalog/cuisines/indian.jpg'
        WHEN 'grilled-kebabs'         THEN '/images/catalog/cuisines/turkish.jpg'
        WHEN 'sides-extras'           THEN '/images/catalog/cuisines/continental.jpg'
        -- 5 Grocery / Mart Categories
        WHEN 'mart-meat-fish'         THEN '/images/catalog/categories/seafood.jpg'
        WHEN 'mart-fresh-fruits'      THEN '/images/catalog/categories/fresh-produce.jpg'
        WHEN 'mart-frozen-foods'      THEN '/images/catalog/categories/ready-meals.jpg'
        WHEN 'mart-bakery-bread'      THEN '/images/catalog/categories/dessert-bakery.jpg'
        WHEN 'mart-baby-pet-care'     THEN '/images/catalog/categories/household-essentials.jpg'
        -- 4 Pharmacy Categories
        WHEN 'pharmacy-cold-flu'      THEN '/images/catalog/categories/otc-pain-relief.jpg'
        WHEN 'pharmacy-digestive'     THEN '/images/catalog/categories/prescription-medicines.jpg'
        WHEN 'pharmacy-skin-derma'    THEN '/images/catalog/categories/personal-care-hygiene.jpg'
        WHEN 'pharmacy-baby-maternal' THEN '/images/catalog/categories/vitamins-supplements.jpg'
        ELSE icon_url
    END
WHERE COALESCE(BTRIM(icon_url), '') = ''
  AND slug IN (
      'peri-peri', 'desserts-shakes',
      'burgers-fast-food', 'rice-noodles', 'starters-appetizers', 'curries-mains', 'grilled-kebabs', 'sides-extras',
      'mart-meat-fish', 'mart-fresh-fruits', 'mart-frozen-foods', 'mart-bakery-bread', 'mart-baby-pet-care',
      'pharmacy-cold-flu', 'pharmacy-digestive', 'pharmacy-skin-derma', 'pharmacy-baby-maternal'
  );

-- ============================================================================
-- 3. SEED FASHION & ELECTRONICS ROOT CATEGORIES (with valid local studio images)
-- ============================================================================
INSERT INTO merchant_categories (
    slug, name, name_bn, icon_url, vertical, taxonomy_type, sort_order, is_active, is_featured,
    allow_merchant_subcategories, is_locked_by_admin, translations
) VALUES
    -- Fashion (5 roots)
    ('fashion-mens-clothing',    'Men''s Clothing',      'পুরুষদের পোশাক',       '/images/catalog/categories/everyday-apparel.jpg',      'fashion',     'category', 1, true, true,  true, true, '{"en":{"name":"Men''s Clothing"},"bn":{"name":"পুরুষদের পোশাক"}}'::jsonb),
    ('fashion-womens-clothing',  'Women''s Clothing',    'নারীদের পোশাক',        '/images/catalog/categories/everyday-apparel.jpg',      'fashion',     'category', 2, true, true,  true, true, '{"en":{"name":"Women''s Clothing"},"bn":{"name":"নারীদের পোশাক"}}'::jsonb),
    ('fashion-footwear',         'Footwear',             'জুতা ও ফুটওয়্যার',    '/images/merchants/retail-banner.jpg',                  'fashion',     'category', 3, true, true,  true, true, '{"en":{"name":"Footwear"},"bn":{"name":"জুতা ও ফুটওয়্যার"}}'::jsonb),
    ('fashion-bags-accessories', 'Bags & Accessories',   'ব্যাগ ও অ্যাক্সেসরিজ', '/images/merchants/retail-banner.jpg',                  'fashion',     'category', 4, true, false, true, true, '{"en":{"name":"Bags & Accessories"},"bn":{"name":"ব্যাগ ও অ্যাক্সেসরিজ"}}'::jsonb),
    ('fashion-beauty-cosmetics', 'Beauty & Cosmetics',   'বিউটি ও কসমেটিকস',     '/images/catalog/categories/personal-care-hygiene.jpg', 'fashion',     'category', 5, true, false, true, true, '{"en":{"name":"Beauty & Cosmetics"},"bn":{"name":"বিউটি ও কসমেটিকস"}}'::jsonb),

    -- Electronics (5 roots)
    ('electronics-mobile-acc',      'Mobile & Accessories',  'মোবাইল ও অ্যাক্সেসরিজ', '/images/catalog/categories/tech-accessories.jpg', 'electronics', 'category', 1, true, true,  true, true, '{"en":{"name":"Mobile & Accessories"},"bn":{"name":"মোবাইল ও অ্যাক্সেসরিজ"}}'::jsonb),
    ('electronics-audio-earphones', 'Audio & Earphones',     'অডিও ও ইয়ারফোন',       '/images/catalog/categories/tech-accessories.jpg', 'electronics', 'category', 2, true, true,  true, true, '{"en":{"name":"Audio & Earphones"},"bn":{"name":"অডিও ও ইয়ারফোন"}}'::jsonb),
    ('electronics-cables-chargers', 'Cables & Chargers',     'ক্যাবল ও চার্জার',      '/images/catalog/products/usbc-cable.jpg',         'electronics', 'category', 3, true, false, true, true, '{"en":{"name":"Cables & Chargers"},"bn":{"name":"ক্যাবল ও চার্জার"}}'::jsonb),
    ('electronics-smart-gadgets',   'Smart Gadgets',         'স্মার্ট গ্যাজেট',       '/images/catalog/categories/tech-accessories.jpg', 'electronics', 'category', 4, true, true,  true, true, '{"en":{"name":"Smart Gadgets"},"bn":{"name":"স্মার্ট গ্যাজেট"}}'::jsonb),
    ('electronics-home-appliances', 'Small Home Appliances', 'হোম অ্যাপ্লায়েন্স',     '/images/catalog/categories/home-living.jpg',      'electronics', 'category', 5, true, false, true, true, '{"en":{"name":"Small Home Appliances"},"bn":{"name":"হোম অ্যাপ্লায়েন্স"}}'::jsonb)
ON CONFLICT (slug) DO NOTHING;

-- ============================================================================
-- 4. SEED ESSENTIAL CHILD CATEGORIES UNDER FOOD & PHARMACY ROOTS
-- ============================================================================
-- Pizza children
INSERT INTO merchant_categories (
    slug, name, name_bn, parent_id, icon_url, vertical, taxonomy_type, sort_order, is_active, is_featured,
    allow_merchant_subcategories, is_locked_by_admin, translations
)
SELECT v.slug, v.name, v.name_bn, p.id, v.icon_url, 'food', 'category', v.sort_order, true, false, true, true,
       jsonb_build_object('en', jsonb_build_object('name', v.name), 'bn', jsonb_build_object('name', v.name_bn))
FROM merchant_categories p
CROSS JOIN (VALUES
    ('food-pizza-gourmet',  'Gourmet & Specialty',      'গুরমেট ও স্পেশালিটি',  '/images/catalog/cuisines/italian.jpg', 10),
    ('food-pizza-calzones', 'Calzones & Garlic Bread',  'ক্যালজোন ও গার্লিক ব্রেড', '/images/catalog/cuisines/italian.jpg', 11)
) AS v(slug, name, name_bn, icon_url, sort_order)
WHERE p.slug = 'pizza'
ON CONFLICT (slug) DO NOTHING;

-- Dessert & Bakery children
INSERT INTO merchant_categories (
    slug, name, name_bn, parent_id, icon_url, vertical, taxonomy_type, sort_order, is_active, is_featured,
    allow_merchant_subcategories, is_locked_by_admin, translations
)
SELECT v.slug, v.name, v.name_bn, p.id, v.icon_url, 'food', 'category', v.sort_order, true, false, true, true,
       jsonb_build_object('en', jsonb_build_object('name', v.name), 'bn', jsonb_build_object('name', v.name_bn))
FROM merchant_categories p
CROSS JOIN (VALUES
    ('food-cakes-pastries',     'Cakes & Pastries',   'কেক ও পেস্ট্রি',    '/images/catalog/categories/dessert-bakery.jpg', 1),
    ('food-traditional-sweets', 'Traditional Sweets', 'ঐতিহ্যবাহী মিষ্টি', '/images/catalog/categories/dessert-bakery.jpg', 2),
    ('food-ice-cream-shakes',   'Ice Cream & Shakes', 'আইসক্রিম ও শেকস',   '/images/catalog/categories/beverages.jpg',      3)
) AS v(slug, name, name_bn, icon_url, sort_order)
WHERE p.slug = 'dessert-bakery'
ON CONFLICT (slug) DO NOTHING;

-- Prescription Medicines children
INSERT INTO merchant_categories (
    slug, name, name_bn, parent_id, icon_url, vertical, taxonomy_type, sort_order, is_active, is_featured,
    allow_merchant_subcategories, is_locked_by_admin, translations
)
SELECT v.slug, v.name, v.name_bn, p.id, v.icon_url, 'pharmacy', 'category', v.sort_order, true, false, true, true,
       jsonb_build_object('en', jsonb_build_object('name', v.name), 'bn', jsonb_build_object('name', v.name_bn))
FROM merchant_categories p
CROSS JOIN (VALUES
    ('rx-antibiotics',       'Antibiotics & Infection',   'অ্যান্টিবায়োটিক',          '/images/catalog/categories/prescription-medicines.jpg', 1),
    ('rx-diabetes-bp',       'Diabetes & Blood Pressure', 'ডায়াবেটিস ও রক্তচাপ',     '/images/catalog/products/bp-monitor.jpg',               2),
    ('rx-heart-cholesterol', 'Heart & Cholesterol',       'হার্ট ও কোলেস্টেরল',       '/images/catalog/categories/prescription-medicines.jpg', 3)
) AS v(slug, name, name_bn, icon_url, sort_order)
WHERE p.slug = 'rx-prescription-medicines'
ON CONFLICT (slug) DO NOTHING;

-- OTC & Pain Relief children
INSERT INTO merchant_categories (
    slug, name, name_bn, parent_id, icon_url, vertical, taxonomy_type, sort_order, is_active, is_featured,
    allow_merchant_subcategories, is_locked_by_admin, translations
)
SELECT v.slug, v.name, v.name_bn, p.id, v.icon_url, 'pharmacy', 'category', v.sort_order, true, false, true, true,
       jsonb_build_object('en', jsonb_build_object('name', v.name), 'bn', jsonb_build_object('name', v.name_bn))
FROM merchant_categories p
CROSS JOIN (VALUES
    ('otc-fever-pain',        'Fever & Pain',        'জ্বর ও ব্যথা',      '/images/catalog/products/paracetamol-500.jpg',      1),
    ('otc-cold-allergy',      'Cold & Allergy',      'সর্দি ও অ্যালার্জি', '/images/catalog/categories/otc-pain-relief.jpg',    2),
    ('otc-digestive-acidity', 'Digestive & Acidity', 'গ্যাস্ট্রিক ও হজম',  '/images/catalog/categories/otc-pain-relief.jpg',    3)
) AS v(slug, name, name_bn, icon_url, sort_order)
WHERE p.slug = 'otc-pain-relief'
ON CONFLICT (slug) DO NOTHING;

COMMIT;
