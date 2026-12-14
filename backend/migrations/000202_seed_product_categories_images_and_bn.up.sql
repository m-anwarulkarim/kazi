-- 000202_seed_product_categories_images_and_bn.up.sql
-- 1. Backfill missing icon_url on all 64 store product_categories (from linked master_category or local /images/catalog/... assets).
-- 2. Fix 9 corrupted '???' name_bn rows in product_categories.

BEGIN;

-- Step A: Inherit icon_url from linked merchant_categories when available
UPDATE product_categories AS pc
SET icon_url = mc.icon_url
FROM merchant_categories AS mc
WHERE pc.master_category_id = mc.id
  AND (pc.icon_url IS NULL OR TRIM(pc.icon_url) = '')
  AND mc.icon_url IS NOT NULL
  AND TRIM(mc.icon_url) <> '';

-- Step B: Populate remaining store product_categories by slug with local /images/catalog/... images
UPDATE product_categories AS pc
SET icon_url = v.url
FROM (VALUES
    ('mashup-box',                  '/images/catalog/cuisines/mashup-box.jpg'),
    ('signature-bento-boxes',       '/images/catalog/brands/bento-box.jpg'),
    ('global-gourmet-packs',        '/images/catalog/cuisines/fusion.jpg'),
    ('starter',                     '/images/catalog/cuisines/street-food.jpg'),
    ('starters-and-snacks',         '/images/catalog/cuisines/street-food.jpg'),
    ('main-dish',                   '/images/catalog/products/chicken-dum-biryani.jpg'),
    ('main-course-and-rice',        '/images/catalog/products/chicken-dum-biryani.jpg'),
    ('side-dish',                   '/images/catalog/cuisines/indo-chinese.jpg'),
    ('popular-and-bestsellers',     '/images/catalog/products/mixed-charcoal-grill-platter.jpg'),
    ('combos-and-family-deals',     '/images/catalog/products/bbq-chicken-pepperoni-pizza.jpg'),
    ('desserts-and-sweets',         '/images/catalog/categories/dessert-bakery.jpg'),
    ('drinks-and-beverages',        '/images/catalog/categories/beverages.jpg'),
    ('beverages',                   '/images/catalog/categories/beverages.jpg'),
    ('fresh-vegetables-and-fruits', '/images/catalog/categories/fresh-produce.jpg'),
    ('dairy-eggs-and-bakery',       '/images/catalog/categories/dairy-eggs.jpg'),
    ('rice-oil-and-staples',        '/images/catalog/categories/pantry-staples.jpg'),
    ('meat-poultry-fish',           '/images/catalog/categories/seafood.jpg'),
    ('beverages-tea',               '/images/catalog/categories/tea-coffee.jpg'),
    ('snacks-chips',                '/images/catalog/categories/beverages-snacks.jpg'),
    ('snacks-pantry',               '/images/catalog/categories/beverages-snacks.jpg'),
    ('cleaning-household',          '/images/catalog/categories/cleaning-household.jpg'),
    ('personal-care',               '/images/catalog/categories/personal-care-hygiene.jpg'),
    ('hygiene',                     '/images/catalog/categories/personal-care-hygiene.jpg'),
    ('skin-derma-care',             '/images/catalog/categories/personal-care-hygiene.jpg'),
    ('gastric',                     '/images/catalog/products/seclo-20mg-capsules.jpg'),
    ('fever-pain',                  '/images/catalog/categories/otc-pain-relief.jpg'),
    ('cold-flu-allergy',            '/images/catalog/categories/otc-pain-relief.jpg'),
    ('vitamins',                    '/images/catalog/categories/vitamins-supplements.jpg'),
    ('first-aid-medical-devices',   '/images/catalog/categories/first-aid-devices.jpg'),
    ('diabetes-blood-pressure',     '/images/catalog/products/bp-monitor.jpg'),
    ('electronics-accessories',     '/images/catalog/categories/tech-accessories.jpg'),
    ('home-living',                 '/images/catalog/categories/home-living.jpg'),
    ('fresh-bakery-deli',           '/images/catalog/categories/dessert-bakery.jpg'),
    ('household-essentials',        '/images/catalog/categories/household-essentials.jpg'),
    ('apparel',                     '/images/catalog/categories/everyday-apparel.jpg')
) AS v(slug, url)
WHERE pc.slug = v.slug
  AND (pc.icon_url IS NULL OR TRIM(pc.icon_url) = '');

-- Step C: Fix 9 corrupted UTF-8 '???' name_bn rows in product_categories
UPDATE product_categories AS pc
SET name_bn = v.bn
FROM (VALUES
    ('signature-bento-boxes',       'সিগনেচার বেন্টো বক্স'),
    ('global-gourmet-packs',        'গ্লোবাল গুরমেট প্যাক'),
    ('fresh-vegetables-and-fruits', 'তাজা শাকসবজি ও ফলমূল'),
    ('dairy-eggs-and-bakery',       'ডেইরি, ডিম ও বেকারি'),
    ('rice-oil-and-staples',        'চাল, তেল ও নিত্যপণ্য'),
    ('gastric',                     'গ্যাস্ট্রিক ও অ্যাসিডিটি'),
    ('fever-pain',                  'জ্বর ও ব্যথানাশক'),
    ('vitamins',                    'ভিটামিন ও সাপ্লিমেন্ট'),
    ('hygiene',                     'হাইজিন ও সুরক্ষা')
) AS v(slug, bn)
WHERE pc.slug = v.slug
  AND pc.name_bn LIKE '%???%';

COMMIT;
