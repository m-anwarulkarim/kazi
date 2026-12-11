-- 000174_enrich_catalog_taxonomy_and_products.up.sql
-- Professional Data & Media Enrichment:
-- 1) Local studio imagery & new cards for service_items
-- 2) Full EN+BN names, descriptions & local studio images for all cuisines & master categories
-- 3) Storefront attribute enrichment (unit, unit_value, unit_id, spice_level, allergens, dietary_tags, compare_at_price, modifier groups)
-- 4) Rich sample products for empty active stores (Trolley & merchant 1) + store branding for 'a merchant'

-- ============================================================================
-- 1. SERVICE_ITEMS: Backfill 6 core local images + add Convenience & Bakery cards
-- ============================================================================
UPDATE service_items
SET image_url = '/images/services/' || slug || '.jpg',
    updated_at = now()
WHERE slug IN ('food', 'rides', 'turbo-mart', 'parcel', 'pharmacy', 'kazi-pay')
  AND (image_url IS NULL OR BTRIM(image_url) = '');

INSERT INTO service_items (
    slug, title, title_bn, subtitle, subtitle_bn, icon, href, href_global,
    badge, badge_bn, accent, accent_global, image_url, sort_order,
    is_active, is_global, global_desc, global_desc_bn, section,
    allowed_countries, allowed_cities, translations, created_at, updated_at
) VALUES
(
    'convenience-store',
    'Convenience Store', 'à¦•à¦¨à¦­à¦¿à¦¨à¦¿à¦¯à¦¼à§‡à¦¨à§à¦¸ à¦¸à§à¦Ÿà§‹à¦°',
    'Daily snacks, chilled drinks & quick essentials in 20 mins',
    'à¦ªà§à¦°à¦¤à¦¿à¦¦à¦¿à¦¨à§‡à¦° à¦¸à§à¦¨à§à¦¯à¦¾à¦•à§à¦¸, à¦ à¦¾à¦¨à§à¦¡à¦¾ à¦ªà¦¾à¦¨à§€à¦¯à¦¼ à¦“ à¦œà¦°à§à¦°à¦¿ à¦ªà¦£à§à¦¯ à§¨à§¦ à¦®à¦¿à¦¨à¦¿à¦Ÿà§‡',
    'Store', '/grocery?service=convenience_store', '/grocery?mode=global',
    '24/7', 'à§¨à§ª/à§­',
    'dark:from-emerald-500/20 dark:to-teal-500/5 dark:border-emerald-500/20',
    'dark:from-cyan-500/20 dark:to-emerald-500/5 dark:border-cyan-500/20',
    '/images/services/convenience-store.jpg', 25,
    true, false,
    'Everyday snacks, cold drinks and household essentials',
    'à¦ªà§à¦°à¦¤à¦¿à¦¦à¦¿à¦¨à§‡à¦° à¦¸à§à¦¨à§à¦¯à¦¾à¦•à§à¦¸, à¦ à¦¾à¦¨à§à¦¡à¦¾ à¦ªà¦¾à¦¨à§€à¦¯à¦¼ à¦“ à¦ªà§à¦°à¦¯à¦¼à§‹à¦œà¦¨à§€à¦¯à¦¼ à¦¸à¦¾à¦®à¦—à§à¦°à§€',
    'local', '[]'::jsonb, '[]'::jsonb,
    '{"en":{"title":"Convenience Store","subtitle":"Daily snacks, chilled drinks & quick essentials in 20 mins"},"bn":{"title":"à¦•à¦¨à¦­à¦¿à¦¨à¦¿à¦¯à¦¼à§‡à¦¨à§à¦¸ à¦¸à§à¦Ÿà§‹à¦°","subtitle":"à¦ªà§à¦°à¦¤à¦¿à¦¦à¦¿à¦¨à§‡à¦° à¦¸à§à¦¨à§à¦¯à¦¾à¦•à§à¦¸, à¦ à¦¾à¦¨à§à¦¡à¦¾ à¦ªà¦¾à¦¨à§€à¦¯à¦¼ à¦“ à¦œà¦°à§à¦°à¦¿ à¦ªà¦£à§à¦¯ à§¨à§¦ à¦®à¦¿à¦¨à¦¿à¦Ÿà§‡"}}'::jsonb,
    now(), now()
),
(
    'bakery-cafe',
    'Bakery & Cafe', 'à¦¬à§‡à¦•à¦¾à¦°à¦¿ à¦“ à¦•à§à¦¯à¦¾à¦«à§‡',
    'Freshly baked pastries, artisan breads & specialty coffee',
    'à¦Ÿà¦¾à¦Ÿà¦•à¦¾ à¦ªà§‡à¦¸à§à¦Ÿà§à¦°à¦¿, à¦¬à§à¦°à§‡à¦¡ à¦“ à¦¸à§à¦ªà§‡à¦¶à¦¾à¦²à¦¿à¦Ÿà¦¿ à¦•à¦«à¦¿',
    'Coffee', '/food?service=bakery', '/food?mode=global',
    'Fresh', 'à¦Ÿà¦¾à¦Ÿà¦•à¦¾',
    'dark:from-amber-500/20 dark:to-orange-500/5 dark:border-amber-500/20',
    'dark:from-amber-500/20 dark:to-rose-500/5 dark:border-amber-500/20',
    '/images/services/bakery-cafe.jpg', 26,
    true, false,
    'Artisan bakery treats and specialty coffees',
    'à¦†à¦°à§à¦Ÿà¦¿à¦¸à¦¾à¦¨ à¦¬à§‡à¦•à¦¾à¦°à¦¿ à¦“ à¦¸à§à¦ªà§‡à¦¶à¦¾à¦²à¦¿à¦Ÿà¦¿ à¦•à¦«à¦¿',
    'local', '[]'::jsonb, '[]'::jsonb,
    '{"en":{"title":"Bakery & Cafe","subtitle":"Freshly baked pastries, artisan breads & specialty coffee"},"bn":{"title":"à¦¬à§‡à¦•à¦¾à¦°à¦¿ à¦“ à¦•à§à¦¯à¦¾à¦«à§‡","subtitle":"à¦Ÿà¦¾à¦Ÿà¦•à¦¾ à¦ªà§‡à¦¸à§à¦Ÿà§à¦°à¦¿, à¦¬à§à¦°à§‡à¦¡ à¦“ à¦¸à§à¦ªà§‡à¦¶à¦¾à¦²à¦¿à¦Ÿà¦¿ à¦•à¦«à¦¿"}}'::jsonb,
    now(), now()
)
ON CONFLICT (slug) DO UPDATE SET
    image_url = CASE WHEN service_items.image_url IS NULL OR BTRIM(service_items.image_url) = '' THEN EXCLUDED.image_url ELSE service_items.image_url END,
    title_bn = COALESCE(NULLIF(service_items.title_bn, ''), EXCLUDED.title_bn),
    subtitle_bn = COALESCE(NULLIF(service_items.subtitle_bn, ''), EXCLUDED.subtitle_bn),
    updated_at = now();

-- ============================================================================
-- 2. MERCHANT_CATEGORIES: Enrich 14 missing cuisines + insert 5 new cuisines
-- ============================================================================
UPDATE merchant_categories SET
    name_bn = COALESCE(NULLIF(merchant_categories.name_bn, ''), v.name_bn),
    description = COALESCE(NULLIF(merchant_categories.description, ''), v.description),
    description_bn = COALESCE(NULLIF(merchant_categories.description_bn, ''), v.description_bn),
    icon_url = CASE WHEN merchant_categories.icon_url IS NULL OR BTRIM(merchant_categories.icon_url) = '' THEN v.icon_url ELSE merchant_categories.icon_url END
FROM (VALUES
    ('bangladeshi',   'à¦¬à¦¾à¦‚à¦²à¦¾à¦¦à§‡à¦¶à¦¿',       'Authentic Bangladeshi kacchi, tehari, bhuna & traditional homestyle dishes', 'à¦à¦¤à¦¿à¦¹à§à¦¯à¦¬à¦¾à¦¹à§€ à¦¬à¦¾à¦‚à¦²à¦¾à¦¦à§‡à¦¶à¦¿ à¦•à¦¾à¦šà§à¦šà¦¿, à¦¤à§‡à¦¹à¦¾à¦°à¦¿, à¦­à§à¦¨à¦¾ à¦“ à¦˜à¦°à§‹à¦¯à¦¼à¦¾ à¦–à¦¾à¦¬à¦¾à¦°', '/images/catalog/cuisines/bangladeshi.jpg'),
    ('indian',        'à¦­à¦¾à¦°à¦¤à§€à¦¯à¦¼',          'Rich North & South Indian curries, tandoori grills, dosa & fresh naan',       'à¦‰à¦¤à§à¦¤à¦° à¦“ à¦¦à¦•à§à¦·à¦¿à¦£ à¦­à¦¾à¦°à¦¤à§€à¦¯à¦¼ à¦•à¦¾à¦°à¦¿, à¦¤à¦¨à§à¦¦à§à¦°à¦¿, à¦¦à§‹à¦¸à¦¾ à¦“ à¦¨à¦¾à¦¨',          '/images/catalog/cuisines/indian.jpg'),
    ('mughlai',       'à¦®à§à¦˜à¦²à¦¾à¦‡',          'Royal Mughlai biryanis, rezala, kebabs & aromatic saffron polao',             'à¦°à¦¾à¦œà¦•à§€à¦¯à¦¼ à¦®à§à¦˜à¦²à¦¾à¦‡ à¦¬à¦¿à¦°à¦¿à¦¯à¦¼à¦¾à¦¨à¦¿, à¦°à§‡à¦œà¦¾à¦²à¦¾, à¦•à¦¾à¦¬à¦¾à¦¬ à¦“ à¦ªà§‹à¦²à¦¾à¦“',           '/images/catalog/cuisines/mughlai.jpg'),
    ('thai',          'à¦¥à¦¾à¦‡',             'Fragrant Thai curries, Pad Thai noodles, tom yum soup & stir-fries',          'à¦¸à§à¦—à¦¨à§à¦§à¦¿ à¦¥à¦¾à¦‡ à¦•à¦¾à¦°à¦¿, à¦ªà§à¦¯à¦¾à¦¡ à¦¥à¦¾à¦‡, à¦Ÿà¦® à¦‡à¦¯à¦¼à¦¾à¦® à¦¸à§à¦¯à§à¦ª à¦“ à¦¸à§à¦Ÿà¦¾à¦°-à¦«à§à¦°à¦¾à¦‡',  '/images/catalog/cuisines/thai.jpg'),
    ('italian',       'à¦‡à¦¤à¦¾à¦²à¦¿à¦¯à¦¼à¦¾à¦¨',        'Wood-fired Neapolitan pizzas, creamy pastas & classic Italian desserts',      'à¦‰à¦¡-à¦«à¦¾à¦¯à¦¼à¦¾à¦°à§à¦¡ à¦ªà¦¿à§Žà¦œà¦¾, à¦•à§à¦°à¦¿à¦®à¦¿ à¦ªà¦¾à¦¸à§à¦¤à¦¾ à¦“ à¦‡à¦¤à¦¾à¦²à¦¿à¦¯à¦¼à¦¾à¦¨ à¦¡à§‡à¦œà¦¾à¦°à§à¦Ÿ',        '/images/catalog/cuisines/italian.jpg'),
    ('japanese',      'à¦œà¦¾à¦ªà¦¾à¦¨à¦¿à¦œ',         'Fresh sushi rolls, sashimi, teriyaki bento boxes & rich tonkotsu ramen',      'à¦Ÿà¦¾à¦Ÿà¦•à¦¾ à¦¸à§à¦¶à¦¿, à¦¸à¦¾à¦¶à¦¿à¦®à¦¿, à¦¤à§‡à¦°à¦¿à¦¯à¦¼à¦¾à¦•à¦¿ à¦¬à§‡à¦¨à¦Ÿà§‹ à¦“ à¦°à¦¾à¦®à§‡à¦¨',                '/images/catalog/cuisines/japanese.jpg'),
    ('korean',        'à¦•à§‹à¦°à¦¿à¦¯à¦¼à¦¾à¦¨',         'Sizzling Korean BBQ, bibimbap bowls, crispy wings & spicy kimchi',            'à¦•à§‹à¦°à¦¿à¦¯à¦¼à¦¾à¦¨ à¦¬à¦¿à¦¬à¦¿à¦•à¦¿à¦‰, à¦¬à¦¿à¦¬à¦¿à¦®à¦¬à§à¦¯à¦¾à¦ª, à¦•à§à¦°à¦¿à¦¸à§à¦ªà¦¿ à¦‰à¦‡à¦‚à¦¸ à¦“ à¦•à¦¿à¦®à¦šà¦¿',         '/images/catalog/cuisines/korean.jpg'),
    ('turkish',       'à¦¤à§à¦°à§à¦•à¦¿à¦¶',         'Charcoal-grilled Adana kebabs, doner wraps, pide & pistachio baklava',        'à¦†à¦¦à¦¾à¦¨à¦¾ à¦•à¦¾à¦¬à¦¾à¦¬, à¦¡à§‹à¦¨à¦¾à¦° à¦°â€à§à¦¯à¦¾à¦ª, à¦ªà¦¿à¦¦à§‡ à¦“ à¦¬à¦¾à¦•à¦²à¦¾à¦­à¦¾',                  '/images/catalog/cuisines/turkish.jpg'),
    ('arabic',        'à¦†à¦°à¦¬à¦¿à¦•',           'Spiced Arabic mandi, kabsa, shawarma & fresh mezze platters',                 'à¦†à¦°à¦¬à¦¿à¦• à¦®à¦¾à¦¨à§à¦¦à¦¿, à¦•à¦¾à¦¬à¦¸à¦¾, à¦¶à¦¾à¦“à¦¯à¦¼à¦¾à¦°à¦®à¦¾ à¦“ à¦®à§‡à¦œà§‡ à¦ªà§à¦²à§à¦¯à¦¾à¦Ÿà¦¾à¦°',             '/images/catalog/cuisines/arabic.jpg'),
    ('mexican',       'à¦®à§‡à¦•à§à¦¸à¦¿à¦•à¦¾à¦¨',        'Loaded tacos, burritos, quesadillas, nachos & fresh guacamole',               'à¦Ÿà¦¾à¦•à§‹à¦¸, à¦¬à§à¦°à¦¿à¦Ÿà§‹, à¦•à§‡à¦¸à¦¾à¦¦à¦¿à¦¯à¦¼à¦¾ à¦“ à¦«à§à¦°à§‡à¦¶ à¦—à§‹à¦¯à¦¼à¦¾à¦•à¦¾à¦®à§‹à¦²à¦¿',              '/images/catalog/cuisines/mexican.jpg'),
    ('indo-chinese',  'à¦‡à¦¨à§à¦¦à§‹-à¦šà¦¾à¦‡à¦¨à¦¿à¦œ',    'Wok-tossed chili chicken, hakka chow mein, fried rice & manchurian',          'à¦šà¦¿à¦²à¦¿ à¦šà¦¿à¦•à§‡à¦¨, à¦¹à¦¾à¦•à§à¦•à¦¾ à¦šà¦¾à¦“à¦®à¦¿à¦¨, à¦«à§à¦°à¦¾à¦‡à¦¡ à¦°à¦¾à¦‡à¦¸ à¦“ à¦®à¦¾à¦žà§à¦šà§à¦°à¦¿à¦¯à¦¼à¦¾à¦¨',      '/images/catalog/cuisines/indo-chinese.jpg'),
    ('continental',   'à¦•à¦¨à§à¦Ÿà¦¿à¦¨à§‡à¦¨à§à¦Ÿà¦¾à¦²',     'Grilled steaks, herb roasted chicken, soups & bistro classics',               'à¦—à§à¦°à¦¿à¦²à¦¡ à¦¸à§à¦Ÿà§‡à¦•, à¦°à§‹à¦¸à§à¦Ÿà§‡à¦¡ à¦šà¦¿à¦•à§‡à¦¨ à¦“ à¦¬à¦¿à¦¸à§à¦Ÿà§à¦°à§‹ à¦•à§à¦²à¦¾à¦¸à¦¿à¦•',              '/images/catalog/cuisines/continental.jpg'),
    ('bbq-and-grill', 'à¦¬à¦¿à¦¬à¦¿à¦•à¦¿à¦‰ à¦“ à¦—à§à¦°à¦¿à¦²',  'Smoky charcoal skewers, tandoori tikka, ribs & flame-grilled platters',       'à¦¸à§à¦®à§‹à¦•à¦¿ à¦•à¦¾à¦¬à¦¾à¦¬, à¦¤à¦¨à§à¦¦à§à¦°à¦¿ à¦Ÿà¦¿à¦•à§à¦•à¦¾ à¦“ à¦«à§à¦²à§‡à¦®-à¦—à§à¦°à¦¿à¦² à¦ªà§à¦²à§à¦¯à¦¾à¦Ÿà¦¾à¦°',       '/images/catalog/cuisines/bbq-and-grill.jpg'),
    ('street-food',   'à¦¸à§à¦Ÿà§à¦°à¦¿à¦Ÿ à¦«à§à¦¡',      'Crispy fuchka, chotpoti, samosas, rolls & evening snacks',                    'à¦•à§à¦°à¦¿à¦¸à§à¦ªà¦¿ à¦«à§à¦šà¦•à¦¾, à¦šà¦Ÿà¦ªà¦Ÿà¦¿, à¦¸à¦®à§à¦šà¦¾ à¦“ à¦¸à¦¨à§à¦§à§à¦¯à¦¾à¦° à¦¨à¦¾à¦¸à§à¦¤à¦¾',              '/images/catalog/cuisines/street-food.jpg')
) AS v(slug, name_bn, description, description_bn, icon_url)
WHERE merchant_categories.slug = v.slug
  AND merchant_categories.taxonomy_type = 'cuisine';

INSERT INTO merchant_categories (
    slug, name, name_bn, description, description_bn, icon_url,
    vertical, taxonomy_type, sort_order, is_active, is_featured,
    allow_merchant_subcategories, is_locked_by_admin, translations
) VALUES
('british', 'British', 'à¦¬à§à¦°à¦¿à¦Ÿà¦¿à¦¶', 'Classic British fish & chips, Sunday roasts, pies & comfort classics', 'à¦•à§à¦²à¦¾à¦¸à¦¿à¦• à¦¬à§à¦°à¦¿à¦Ÿà¦¿à¦¶ à¦«à¦¿à¦¶ à¦…à§à¦¯à¦¾à¦¨à§à¦¡ à¦šà¦¿à¦ªà¦¸ à¦“ à¦°à§‹à¦¸à§à¦Ÿ', '/images/catalog/cuisines/british.jpg', 'food', 'cuisine', 18, true, true, true, true, '{"en":{"name":"British"},"bn":{"name":"à¦¬à§à¦°à¦¿à¦Ÿà¦¿à¦¶"}}'::jsonb),
('pakistani', 'Pakistani', 'à¦ªà¦¾à¦•à¦¿à¦¸à§à¦¤à¦¾à¦¨à¦¿', 'Authentic Pakistani karahi, nihari, chapli kebab & Sindhi biryani', 'à¦ªà¦¾à¦•à¦¿à¦¸à§à¦¤à¦¾à¦¨à¦¿ à¦•à¦¾à¦°à¦¾à¦¹à¦¿, à¦¨à¦¿à¦¹à¦¾à¦°à¦¿, à¦šà¦¾à¦ªà¦²à¦¿ à¦•à¦¾à¦¬à¦¾à¦¬ à¦“ à¦¬à¦¿à¦°à¦¿à¦¯à¦¼à¦¾à¦¨à¦¿', '/images/catalog/cuisines/pakistani.jpg', 'food', 'cuisine', 19, true, true, true, true, '{"en":{"name":"Pakistani"},"bn":{"name":"à¦ªà¦¾à¦•à¦¿à¦¸à§à¦¤à¦¾à¦¨à¦¿"}}'::jsonb),
('american', 'American', 'à¦†à¦®à§‡à¦°à¦¿à¦•à¦¾à¦¨', 'Juicy smash burgers, crispy wings, hot dogs & loaded fries', 'à¦¸à§à¦®à§à¦¯à¦¾à¦¶ à¦¬à¦¾à¦°à§à¦—à¦¾à¦°, à¦•à§à¦°à¦¿à¦¸à§à¦ªà¦¿ à¦‰à¦‡à¦‚à¦¸ à¦“ à¦²à§‹à¦¡à§‡à¦¡ à¦«à§à¦°à¦¾à¦‡à¦¸', '/images/catalog/cuisines/american.jpg', 'food', 'cuisine', 20, true, true, true, true, '{"en":{"name":"American"},"bn":{"name":"à¦†à¦®à§‡à¦°à¦¿à¦•à¦¾à¦¨"}}'::jsonb),
('mediterranean', 'Mediterranean', 'à¦®à§‡à¦¡à¦¿à¦Ÿà§‡à¦°à§‡à¦¨à¦¿à¦¯à¦¼à¦¾à¦¨', 'Wholesome falafel, hummus, grilled halloumi, olives & Greek salads', 'à¦«à¦¾à¦²à¦¾à¦«à§‡à¦², à¦¹à§à¦®à§à¦®à§à¦¸, à¦—à§à¦°à¦¿à¦²à¦¡ à¦¹à¦¾à¦²à§à¦®à¦¿ à¦“ à¦—à§à¦°à¦¿à¦• à¦¸à¦¾à¦²à¦¾à¦¦', '/images/catalog/cuisines/mediterranean.jpg', 'food', 'cuisine', 21, true, false, true, true, '{"en":{"name":"Mediterranean"},"bn":{"name":"à¦®à§‡à¦¡à¦¿à¦Ÿà§‡à¦°à§‡à¦¨à¦¿à¦¯à¦¼à¦¾à¦¨"}}'::jsonb),
('vegan-healthy', 'Vegan & Healthy', 'à¦­à§‡à¦—à¦¾à¦¨ à¦“ à¦¹à§‡à¦²à¦¦à¦¿', 'Plant-based bowls, superfood salads, cold-pressed juices & high-protein meals', 'à¦ªà§à¦²à§à¦¯à¦¾à¦¨à§à¦Ÿ-à¦¬à§‡à¦¸à¦¡ à¦¬à§‹à¦², à¦¸à§à¦ªà¦¾à¦°à¦«à§à¦¡ à¦¸à¦¾à¦²à¦¾à¦¦ à¦“ à¦¹à¦¾à¦‡-à¦ªà§à¦°à§‹à¦Ÿà¦¿à¦¨ à¦®à¦¿à¦²', '/images/catalog/cuisines/vegan-healthy.jpg', 'food', 'cuisine', 22, true, false, true, true, '{"en":{"name":"Vegan & Healthy"},"bn":{"name":"à¦­à§‡à¦—à¦¾à¦¨ à¦“ à¦¹à§‡à¦²à¦¦à¦¿"}}'::jsonb)
ON CONFLICT (slug) DO UPDATE SET
    name_bn = COALESCE(NULLIF(merchant_categories.name_bn, ''), EXCLUDED.name_bn),
    description = COALESCE(NULLIF(merchant_categories.description, ''), EXCLUDED.description),
    icon_url = CASE WHEN merchant_categories.icon_url IS NULL OR BTRIM(merchant_categories.icon_url) = '' THEN EXCLUDED.icon_url ELSE merchant_categories.icon_url END;

-- ============================================================================
-- 3. MERCHANT_CATEGORIES: Enrich 26 missing categories + add 5 Retail/Conv ones
-- ============================================================================
UPDATE merchant_categories SET
    name_bn = COALESCE(NULLIF(merchant_categories.name_bn, ''), v.name_bn),
    description = COALESCE(NULLIF(merchant_categories.description, ''), v.description),
    icon_url = CASE WHEN merchant_categories.icon_url IS NULL OR BTRIM(merchant_categories.icon_url) = '' THEN v.icon_url ELSE merchant_categories.icon_url END
FROM (VALUES
    -- Food (5)
    ('seafood',                      'à¦¸à¦¿ à¦«à§à¦¡',                    'Fresh prawns, grilled fish fillets & coastal delicacies',          '/images/catalog/categories/seafood.jpg'),
    ('dessert-bakery',               'à¦®à¦¿à¦·à§à¦Ÿà¦¿ à¦“ à¦¬à§‡à¦•à¦¾à¦°à¦¿',            'Cakes, croissants, artisanal pastries & traditional sweets',       '/images/catalog/categories/dessert-bakery.jpg'),
    ('healthy-diet',                 'à¦¹à§‡à¦²à¦¦à¦¿ à¦“ à¦¡à¦¾à¦¯à¦¼à§‡à¦Ÿ',             'Low-calorie bowls, fresh salads & balanced protein meals',         '/images/catalog/categories/healthy-diet.jpg'),
    ('beverages',                    'à¦ªà¦¾à¦¨à§€à¦¯à¦¼',                     'Cold coffees, fresh smoothies, juices & refreshing drinks',        '/images/catalog/categories/beverages.jpg'),
    ('fusion',                       'à¦«à¦¿à¦‰à¦¶à¦¨',                     'Modern Asian-Western fusion bao buns, tacos & chef specials',      '/images/catalog/categories/fusion.jpg'),
    -- Grocery / Mart (16)
    ('grocery-fresh-produce',        'à¦¤à¦¾à¦œà¦¾ à¦«à¦² à¦“ à¦¸à¦¬à¦œà¦¿',             'Farm-fresh seasonal fruits & daily vegetables',                    '/images/catalog/categories/fresh-produce.jpg'),
    ('mart-leafy',                   'à¦¶à¦¾à¦• à¦“ à¦ªà¦¾à¦¤à¦¾',                 'Fresh organic spinach, red amaranth & leafy greens',               '/images/catalog/categories/leafy-greens.jpg'),
    ('grocery-dairy-eggs',           'à¦¡à§‡à¦‡à¦°à¦¿ à¦“ à¦¡à¦¿à¦®',                'Fresh pasteurized milk, farm eggs, yogurt & cheese',               '/images/catalog/categories/dairy-eggs.jpg'),
    ('mart-milk',                    'à¦¦à§à¦§',                       'Full-cream, low-fat & organic UHT and fresh milk',                 '/images/catalog/categories/milk.jpg'),
    ('mart-eggs',                    'à¦¡à¦¿à¦®',                       'Farm-fresh brown, white & free-range eggs',                        '/images/catalog/categories/eggs.jpg'),
    ('mart-butter-cheese',           'à¦®à¦¾à¦–à¦¨ à¦“ à¦ªà¦¨à¦¿à¦°',                'Salted butter, cheddar, mozzarella & cream cheese',                '/images/catalog/categories/butter-cheese.jpg'),
    ('mart-rice',                    'à¦šà¦¾à¦²',                       'Premium Miniket, Basmati, Chinigura & aromatic rice',              '/images/catalog/categories/rice.jpg'),
    ('mart-lentils',                 'à¦¡à¦¾à¦²',                       'Red masoor, yellow moong, chana & organic lentils',                '/images/catalog/categories/lentils.jpg'),
    ('mart-oil',                     'à¦°à¦¾à¦¨à§à¦¨à¦¾à¦° à¦¤à§‡à¦²',                'Soybean, sunflower, mustard & extra-virgin olive oil',             '/images/catalog/categories/cooking-oil.jpg'),
    ('grocery-pantry-staples',       'à¦ªà§à¦¯à¦¾à¦¨à§à¦Ÿà§à¦°à¦¿ à¦“ à¦¨à¦¿à¦¤à§à¦¯à¦ªà¦£à§à¦¯',       'Flour, pasta, spices, oats, sugar & cooking essentials',           '/images/catalog/categories/pantry-staples.jpg'),
    ('mart-tea-coffee',              'à¦šà¦¾ à¦“ à¦•à¦«à¦¿',                   'Premium loose tea leaves, green tea & roasted coffee',             '/images/catalog/categories/tea-coffee.jpg'),
    ('mart-juice',                   'à¦œà§à¦¸',                       '100% pure orange, mango, apple & mixed fruit juices',              '/images/catalog/categories/juice.jpg'),
    ('mart-soft-drinks',             'à¦•à§‹à¦®à¦² à¦ªà¦¾à¦¨à§€à¦¯à¦¼',                'Chilled sodas, sparkling water & energy drinks',                   '/images/catalog/categories/soft-drinks.jpg'),
    ('grocery-beverages-snacks',     'à¦¸à§à¦¨à§à¦¯à¦¾à¦•à§à¦¸ à¦“ à¦ªà¦¾à¦¨à§€à¦¯à¦¼',          'Chips, roasted nuts, biscuits & refreshing beverages',             '/images/catalog/categories/beverages-snacks.jpg'),
    ('mart-roots',                   'à¦®à§‚à¦² à¦“ à¦•à¦¨à§à¦¦',                 'Fresh red onions, potatoes, garlic & ginger',                      '/images/catalog/categories/roots-tubers.jpg'),
    ('grocery-household-essentials', 'à¦—à§ƒà¦¹à¦¸à§à¦¥à¦¾à¦²à¦¿ à¦¸à¦¾à¦®à¦—à§à¦°à§€',           'Detergents, dishwashing liquids, tissues & cleaning supplies',     '/images/catalog/categories/household-essentials.jpg'),
    -- Pharmacy (5)
    ('rx-prescription-medicines',    'à¦ªà§à¦°à§‡à¦¸à¦•à§à¦°à¦¿à¦ªà¦¶à¦¨ à¦“à¦·à§à¦§',          'Verified pharmacist-dispensed prescription medications',           '/images/catalog/categories/prescription-medicines.jpg'),
    ('otc-pain-relief',              'à¦“à¦Ÿà¦¿à¦¸à¦¿ à¦“ à¦¬à§à¦¯à¦¥à¦¾à¦¨à¦¾à¦¶à¦•',          'Over-the-counter fever, headache & cold relief',                   '/images/catalog/categories/otc-pain-relief.jpg'),
    ('vitamins-supplements',         'à¦­à¦¿à¦Ÿà¦¾à¦®à¦¿à¦¨ à¦“ à¦¸à¦¾à¦ªà§à¦²à¦¿à¦®à§‡à¦¨à§à¦Ÿ',       'Daily multivitamins, Vitamin D3, C, Zinc & Omega-3',               '/images/catalog/categories/vitamins-supplements.jpg'),
    ('pharmacy-personal-care',       'à¦ªà¦¾à¦°à§à¦¸à§‹à¦¨à¦¾à¦² à¦•à§‡à¦¯à¦¼à¦¾à¦° à¦“ à¦¹à¦¾à¦‡à¦œà¦¿à¦¨',   'Dermatologist-approved skincare, sanitizers & hygiene',            '/images/catalog/categories/personal-care-hygiene.jpg'),
    ('first-aid-medical-devices',    'à¦«à¦¾à¦°à§à¦¸à§à¦Ÿ à¦à¦‡à¦¡ à¦“ à¦¡à¦¿à¦­à¦¾à¦‡à¦¸',       'Thermometers, BP monitors, bandages & antiseptic care',            '/images/catalog/categories/first-aid-devices.jpg')
) AS v(slug, name_bn, description, icon_url)
WHERE merchant_categories.slug = v.slug;

INSERT INTO merchant_categories (
    slug, name, name_bn, description, description_bn, icon_url,
    vertical, taxonomy_type, sort_order, is_active, is_featured,
    allow_merchant_subcategories, is_locked_by_admin, translations
) VALUES
('convenience-ready-meals', 'Ready-to-Eat & Sandwiches', 'à¦°à§‡à¦¡à¦¿-à¦Ÿà§-à¦‡à¦Ÿ à¦“ à¦¸à§à¦¯à¦¾à¦¨à§à¦¡à¦‰à¦‡à¦š', 'Fresh grab-and-go sandwiches, wraps & chilled meal boxes', 'à¦Ÿà¦¾à¦Ÿà¦•à¦¾ à¦¸à§à¦¯à¦¾à¦¨à§à¦¡à¦‰à¦‡à¦š, à¦°â€à§à¦¯à¦¾à¦ª à¦“ à¦°à§‡à¦¡à¦¿ à¦®à¦¿à¦² à¦¬à¦•à§à¦¸', '/images/catalog/categories/ready-meals.jpg', 'grocery_mart', 'category', 60, true, true, true, true, '{"en":{"name":"Ready-to-Eat & Sandwiches"},"bn":{"name":"à¦°à§‡à¦¡à¦¿-à¦Ÿà§-à¦‡à¦Ÿ à¦“ à¦¸à§à¦¯à¦¾à¦¨à§à¦¡à¦‰à¦‡à¦š"}}'::jsonb),
('convenience-cold-drinks', 'Chilled Drinks & Energy', 'à¦ à¦¾à¦¨à§à¦¡à¦¾ à¦ªà¦¾à¦¨à§€à¦¯à¦¼ à¦“ à¦à¦¨à¦¾à¦°à§à¦œà¦¿ à¦¡à§à¦°à¦¿à¦‚à¦•', 'Iced cold-brew coffee, sparkling drinks & hydration cans', 'à¦•à§‹à¦²à§à¦¡ à¦¬à§à¦°à¦¿à¦‰ à¦•à¦«à¦¿, à¦¸à§à¦ªà¦¾à¦°à§à¦•à¦²à¦¿à¦‚ à¦“ à¦à¦¨à¦¾à¦°à§à¦œà¦¿ à¦¡à§à¦°à¦¿à¦‚à¦•', '/images/catalog/categories/chilled-drinks.jpg', 'grocery_mart', 'category', 61, true, false, true, true, '{"en":{"name":"Chilled Drinks & Energy"},"bn":{"name":"à¦ à¦¾à¦¨à§à¦¡à¦¾ à¦ªà¦¾à¦¨à§€à¦¯à¦¼ à¦“ à¦à¦¨à¦¾à¦°à§à¦œà¦¿ à¦¡à§à¦°à¦¿à¦‚à¦•"}}'::jsonb),
('retail-electronics-acc', 'Phone & Tech Accessories', 'à¦«à§‹à¦¨ à¦“ à¦Ÿà§‡à¦• à¦à¦•à§à¦¸à§‡à¦¸à¦°à¦¿à¦œ', 'Fast USB-C cables, power banks, earbuds & batteries', 'à¦«à¦¾à¦¸à§à¦Ÿ à¦šà¦¾à¦°à§à¦œà¦¿à¦‚ à¦•à§à¦¯à¦¾à¦¬à¦², à¦ªà¦¾à¦“à¦¯à¦¼à¦¾à¦° à¦¬à§à¦¯à¦¾à¦‚à¦• à¦“ à¦¬à§à¦¯à¦¾à¦Ÿà¦¾à¦°à¦¿', '/images/catalog/categories/tech-accessories.jpg', 'retail', 'category', 62, true, true, true, true, '{"en":{"name":"Phone & Tech Accessories"},"bn":{"name":"à¦«à§‹à¦¨ à¦“ à¦Ÿà§‡à¦• à¦à¦•à§à¦¸à§‡à¦¸à¦°à¦¿à¦œ"}}'::jsonb),
('retail-home-living', 'Home & Kitchen Essentials', 'à¦¹à§‹à¦® à¦“ à¦•à¦¿à¦šà§‡à¦¨ à¦¸à¦¾à¦®à¦—à§à¦°à§€', 'Insulated flasks, mugs, organizers & kitchenware', 'à¦‡à¦¨à¦¸à§à¦²à§‡à¦Ÿà§‡à¦¡ à¦«à§à¦²à¦¾à¦¸à§à¦•, à¦®à¦— à¦“ à¦•à¦¿à¦šà§‡à¦¨ à¦¸à¦¾à¦®à¦—à§à¦°à§€', '/images/catalog/categories/home-living.jpg', 'retail', 'category', 63, true, false, true, true, '{"en":{"name":"Home & Kitchen Essentials"},"bn":{"name":"à¦¹à§‹à¦® à¦“ à¦•à¦¿à¦šà§‡à¦¨ à¦¸à¦¾à¦®à¦—à§à¦°à§€"}}'::jsonb),
('retail-fashion-basics', 'Everyday Apparel', 'à¦¦à§ˆà¦¨à¦¨à§à¦¦à¦¿à¦¨ à¦ªà§‹à¦¶à¦¾à¦•', 'Breathable cotton tees, socks & everyday wardrobe basics', 'à¦•à¦Ÿà¦¨ à¦Ÿà¦¿-à¦¶à¦¾à¦°à§à¦Ÿ à¦“ à¦ªà§à¦°à¦¤à¦¿à¦¦à¦¿à¦¨à§‡à¦° à¦ªà§‹à¦¶à¦¾à¦•', '/images/catalog/categories/everyday-apparel.jpg', 'retail', 'category', 64, true, false, true, true, '{"en":{"name":"Everyday Apparel"},"bn":{"name":"à¦¦à§ˆà¦¨à¦¨à§à¦¦à¦¿à¦¨ à¦ªà§‹à¦¶à¦¾à¦•"}}'::jsonb)
ON CONFLICT (slug) DO UPDATE SET
    name_bn = COALESCE(NULLIF(merchant_categories.name_bn, ''), EXCLUDED.name_bn),
    icon_url = CASE WHEN merchant_categories.icon_url IS NULL OR BTRIM(merchant_categories.icon_url) = '' THEN EXCLUDED.icon_url ELSE merchant_categories.icon_url END;

-- ============================================================================
-- 4. MERCHANTS: Backfill NULL logo/cover on 'a merchant'
-- ============================================================================
UPDATE merchants
SET logo_url = COALESCE(NULLIF(logo_url, ''), '/images/catalog/products/cloud-kitchen-logo.jpg'),
    cover_image_url = COALESCE(NULLIF(cover_image_url, ''), '/images/catalog/products/cloud-kitchen-cover.jpg'),
    updated_at = now()
WHERE LOWER(business_name) = 'a merchant'
  AND deleted_at IS NULL
  AND (logo_url IS NULL OR logo_url = '' OR cover_image_url IS NULL OR cover_image_url = '');

-- ============================================================================
-- 5. ENRICH EXISTING 33 PRODUCTS (units, spice_level, allergens, tags, compare_at_price)
-- ============================================================================
-- 5a. Default units by vertical where blank
UPDATE products p
SET unit = CASE
        WHEN p.name ILIKE '%5 kg%' THEN 'kg'
        WHEN p.name ILIKE '%1 kg%' THEN 'kg'
        WHEN p.name ILIKE '%2 Litre%' OR p.name ILIKE '%1 Litre%' THEN 'L'
        WHEN p.name ILIKE '%250ml%' THEN 'ml'
        WHEN p.name ILIKE '%Strip%' THEN 'strip'
        WHEN p.name ILIKE '%12 pcs%' OR p.name ILIKE '%30 pcs%' THEN 'pcs'
        WHEN p.name ILIKE '%10 Packs%' THEN 'pack'
        WHEN m.business_type IN ('restaurant', 'cloud_kitchen', 'bakery', 'cafe') THEN 'POR'
        ELSE 'pcs'
    END,
    unit_value = COALESCE(p.unit_value, CASE
        WHEN p.name ILIKE '%5 kg%' THEN 5
        WHEN p.name ILIKE '%2 Litre%' THEN 2
        WHEN p.name ILIKE '%250ml%' THEN 250
        WHEN p.name ILIKE '%12 pcs%' THEN 12
        WHEN p.name ILIKE '%30 pcs%' THEN 30
        WHEN p.name ILIKE '%10 Packs%' THEN 10
        ELSE 1
    END),
    updated_at = now()
FROM merchants m
WHERE p.merchant_id = m.id
  AND p.deleted_at IS NULL
  AND (p.unit IS NULL OR BTRIM(p.unit) = '');

-- Sync unit_id from product_units where matching code exists
UPDATE products p
SET unit_id = pu.id
FROM product_units pu
WHERE p.unit_id IS NULL
  AND p.unit IS NOT NULL
  AND UPPER(BTRIM(p.unit)) = UPPER(BTRIM(pu.code))
  AND pu.is_active = true;

-- 5b. Populate spice_level & allergens on restaurant/food products where empty
UPDATE products p
SET spice_level = CASE
        WHEN p.name ILIKE '%chili%' OR p.name ILIKE '%kacchi%' OR p.name ILIKE '%tehari%' OR p.name ILIKE '%biryani%' THEN 'medium'
        WHEN p.name ILIKE '%bbq%' OR p.name ILIKE '%ramen%' OR p.name ILIKE '%chow mein%' OR p.name ILIKE '%thai%' THEN 'mild'
        WHEN p.name ILIKE '%rasmalai%' OR p.name ILIKE '%baklava%' OR p.name ILIKE '%borhani%' THEN 'none'
        ELSE 'mild'
    END,
    allergens = CASE
        WHEN p.name ILIKE '%rasmalai%' OR p.name ILIKE '%borhani%' THEN ARRAY['dairy']::varchar[]
        WHEN p.name ILIKE '%baklava%' THEN ARRAY['nuts', 'gluten', 'dairy']::varchar[]
        WHEN p.name ILIKE '%burger%' OR p.name ILIKE '%fried chicken%' THEN ARRAY['gluten', 'egg', 'dairy']::varchar[]
        WHEN p.name ILIKE '%chow mein%' OR p.name ILIKE '%ramen%' OR p.name ILIKE '%fried rice%' THEN ARRAY['gluten', 'soy', 'egg']::varchar[]
        WHEN p.name ILIKE '%salmon%' THEN ARRAY['fish', 'soy']::varchar[]
        WHEN p.name ILIKE '%biryani%' OR p.name ILIKE '%kacchi%' OR p.name ILIKE '%roast%' OR p.name ILIKE '%tehari%' THEN ARRAY['dairy', 'nuts']::varchar[]
        ELSE ARRAY['gluten']::varchar[]
    END,
    dietary_tags = CASE
        WHEN p.dietary_tags IS NULL OR array_length(p.dietary_tags, 1) IS NULL THEN
            CASE
                WHEN p.name ILIKE '%rasmalai%' OR p.name ILIKE '%baklava%' THEN ARRAY['vegetarian', 'halal']::varchar[]
                ELSE ARRAY['halal', 'bestseller']::varchar[]
            END
        ELSE p.dietary_tags
    END,
    compare_at_price = COALESCE(p.compare_at_price, CASE WHEN p.price > 0 THEN ROUND(p.price * 1.15)::bigint ELSE NULL END),
    updated_at = now()
FROM merchants m
WHERE p.merchant_id = m.id
  AND m.business_type IN ('restaurant', 'cloud_kitchen', 'bakery', 'cafe')
  AND p.deleted_at IS NULL
  AND (p.spice_level IS NULL OR BTRIM(p.spice_level) = '');

-- 5c. Populate dietary_tags & compare_at_price on Pharmacy & Grocery items where empty
UPDATE products p
SET dietary_tags = CASE
        WHEN m.business_type = 'pharmacy' THEN ARRAY['otc', 'verified']::varchar[]
        ELSE ARRAY['fresh', 'daily_essential']::varchar[]
    END,
    compare_at_price = COALESCE(p.compare_at_price, CASE WHEN p.price > 0 THEN ROUND(p.price * 1.10)::bigint ELSE NULL END),
    updated_at = now()
FROM merchants m
WHERE p.merchant_id = m.id
  AND m.business_type IN ('pharmacy', 'grocery_mart', 'supermarket')
  AND p.deleted_at IS NULL
  AND (p.dietary_tags IS NULL OR array_length(p.dietary_tags, 1) IS NULL);

-- ============================================================================
-- 6. SEED MODIFIER GROUPS FOR FLAGSHIP FOOD PRODUCTS (where none exist yet)
-- ============================================================================
DO $$
DECLARE
    rec RECORD;
    g_portion UUID;
    g_spice UUID;
    g_addons UUID;
BEGIN
    FOR rec IN
        SELECT p.id, p.name
        FROM products p
        JOIN merchants m ON m.id = p.merchant_id
        WHERE m.business_type IN ('restaurant', 'cloud_kitchen')
          AND p.deleted_at IS NULL
          AND NOT EXISTS (SELECT 1 FROM product_modifier_groups pm WHERE pm.product_id = p.id)
          AND (
              p.name ILIKE '%biryani%' OR p.name ILIKE '%kacchi%' OR p.name ILIKE '%tehari%'
              OR p.name ILIKE '%bento%' OR p.name ILIKE '%burger%' OR p.name ILIKE '%chow mein%'
              OR p.name ILIKE '%fried rice%' OR p.name ILIKE '%roast%'
          )
    LOOP
        -- 1. Portion Size (Mandatory, Single)
        g_portion := gen_random_uuid();
        INSERT INTO product_modifier_groups (id, product_id, name, name_bn, is_mandatory, selection_type, min_select, max_select, sort_order, is_active)
        VALUES (g_portion, rec.id, 'Portion Size', 'à¦ªà¦°à¦¿à¦®à¦¾à¦£', true, 'single', 1, 1, 1, true);

        INSERT INTO product_modifier_options (id, group_id, name, name_bn, price_delta, is_default, is_available, sort_order) VALUES
        (gen_random_uuid(), g_portion, 'Regular (1 Person)', 'à¦°à§‡à¦—à§à¦²à¦¾à¦° (à§§ à¦œà¦¨)', 0, true, true, 1),
        (gen_random_uuid(), g_portion, 'Large (Extra Generous)', 'à¦²à¦¾à¦°à§à¦œ (à¦¬à¦¡à¦¼ à¦ªà¦°à¦¿à¦¬à§‡à¦¶à¦¨)', 8000, false, true, 2),
        (gen_random_uuid(), g_portion, 'Family Pack (Serves 3)', 'à¦«à§à¦¯à¦¾à¦®à¦¿à¦²à¦¿ à¦ªà§à¦¯à¦¾à¦• (à§© à¦œà¦¨)', 22000, false, true, 3);

        -- 2. Spice Preference (Mandatory, Single)
        g_spice := gen_random_uuid();
        INSERT INTO product_modifier_groups (id, product_id, name, name_bn, is_mandatory, selection_type, min_select, max_select, sort_order, is_active)
        VALUES (g_spice, rec.id, 'Spice Level', 'à¦à¦¾à¦²à§‡à¦° à¦®à¦¾à¦¤à§à¦°à¦¾', true, 'single', 1, 1, 2, true);

        INSERT INTO product_modifier_options (id, group_id, name, name_bn, price_delta, is_default, is_available, sort_order) VALUES
        (gen_random_uuid(), g_spice, 'Mild', 'à¦¹à¦¾à¦²à¦•à¦¾ à¦à¦¾à¦²', 0, false, true, 1),
        (gen_random_uuid(), g_spice, 'Medium (Chef Recommended)', 'à¦®à¦¾à¦à¦¾à¦°à¦¿ (à¦¶à§‡à¦«à§‡à¦° à¦ªà¦›à¦¨à§à¦¦)', 0, true, true, 2),
        (gen_random_uuid(), g_spice, 'Spicy', 'à¦¬à§‡à¦¶à¦¿ à¦à¦¾à¦²', 0, false, true, 3);

        -- 3. Popular Add-ons (Optional, Multiple)
        g_addons := gen_random_uuid();
        INSERT INTO product_modifier_groups (id, product_id, name, name_bn, is_mandatory, selection_type, min_select, max_select, sort_order, is_active)
        VALUES (g_addons, rec.id, 'Popular Add-ons', 'à¦œà¦¨à¦ªà§à¦°à¦¿à¦¯à¦¼ à¦…à§à¦¯à¦¾à¦¡-à¦…à¦¨', false, 'multiple', 0, 4, 3, true);

        INSERT INTO product_modifier_options (id, group_id, name, name_bn, price_delta, is_default, is_available, sort_order) VALUES
        (gen_random_uuid(), g_addons, 'Extra Boiled Egg', 'à¦…à¦¤à¦¿à¦°à¦¿à¦•à§à¦¤ à¦¸à¦¿à¦¦à§à¦§ à¦¡à¦¿à¦®', 3000, false, true, 1),
        (gen_random_uuid(), g_addons, 'Chilled Shahi Borhani (250ml)', 'à¦ à¦¾à¦¨à§à¦¡à¦¾ à¦¶à¦¾à¦¹à§€ à¦¬à§‹à¦°à¦¹à¦¾à¦¨à¦¿', 6500, false, true, 2),
        (gen_random_uuid(), g_addons, 'Mint Raita & Fresh Salad', 'à¦ªà§à¦¦à¦¿à¦¨à¦¾ à¦°à¦¾à¦¯à¦¼à¦¤à¦¾ à¦“ à¦¸à¦¾à¦²à¦¾à¦¦', 4000, false, true, 3),
        (gen_random_uuid(), g_addons, 'Extra Melted Cheese', 'à¦à¦•à§à¦¸à¦Ÿà§à¦°à¦¾ à¦šà¦¿à¦œ', 5000, false, true, 4);
    END LOOP;
END $$;

-- ============================================================================
-- 7. SEED REALISTIC SAMPLE PRODUCTS FOR EMPTY ACTIVE STORES ('Trolley' & 'merchant 1')
-- ============================================================================
DO $$
DECLARE
    trolley_id UUID;
    trolley_cur VARCHAR(3);
    pharma1_id UUID;
    pharma1_cur VARCHAR(3);
    u_pcs UUID;
    u_por UUID;
    u_ml UUID;
    u_g UUID;
    u_pack UUID;
    u_strip UUID;
BEGIN
    SELECT id INTO u_pcs   FROM product_units WHERE UPPER(code) = 'PCS'   AND is_active = true LIMIT 1;
    SELECT id INTO u_por   FROM product_units WHERE UPPER(code) = 'POR'   AND is_active = true LIMIT 1;
    SELECT id INTO u_ml    FROM product_units WHERE UPPER(code) = 'ML'    AND is_active = true LIMIT 1;
    SELECT id INTO u_g     FROM product_units WHERE UPPER(code) = 'G'     AND is_active = true LIMIT 1;
    SELECT id INTO u_pack  FROM product_units WHERE UPPER(code) = 'PACK'  AND is_active = true LIMIT 1;
    SELECT id INTO u_strip FROM product_units WHERE UPPER(code) = 'STRIP' AND is_active = true LIMIT 1;

    -- 7a. Trolley (Retail / Convenience Store)
    SELECT m.id, COALESCE(c.currency_code, 'GBP')
    INTO trolley_id, trolley_cur
    FROM merchants m
    LEFT JOIN countries c ON c.id = m.country_id
    WHERE LOWER(m.business_name) = 'trolley' AND m.deleted_at IS NULL
    LIMIT 1;

    IF trolley_id IS NOT NULL THEN
        INSERT INTO products (
            merchant_id, name, name_bn, description, description_bn,
            price, compare_at_price, currency, image_urls, unit, unit_value, unit_id,
            stock_quantity, track_stock, is_available, is_featured, dietary_tags, status, sort_order
        )
        SELECT trolley_id, v.name, v.name_bn, v.descr, v.descr_bn,
               v.price, v.compare_price, trolley_cur, ARRAY[v.img]::varchar(500)[],
               v.unit, v.uval, v.uid, 40, true, true, v.featured, v.tags, 'active', v.ord
        FROM (VALUES
            ('Braided USB-C Fast Charging Cable (2m)', 'à¦¬à§à¦°à§‡à¦‡à¦¡à§‡à¦¡ à¦‡à¦‰à¦à¦¸à¦¬à¦¿-à¦¸à¦¿ à¦«à¦¾à¦¸à§à¦Ÿ à¦šà¦¾à¦°à§à¦œà¦¿à¦‚ à¦•à§à¦¯à¦¾à¦¬à¦²', 'Durable 60W nylon-braided USB-C to USB-C fast charging and data transfer cable.', 'à§¬à§¦à¦“à¦¯à¦¼à¦¾à¦Ÿ à¦Ÿà§‡à¦•à¦¸à¦‡ à¦«à¦¾à¦¸à§à¦Ÿ à¦šà¦¾à¦°à§à¦œà¦¿à¦‚ à¦•à§à¦¯à¦¾à¦¬à¦²à¥¤', 1299, 1599, '/images/catalog/products/usbc-cable.jpg', 'pcs', 1.0, u_pcs, true, ARRAY['bestseller','tech']::varchar[], 1),
            ('Insulated Stainless Steel Flask (750ml)', 'à¦‡à¦¨à¦¸à§à¦²à§‡à¦Ÿà§‡à¦¡ à¦¸à§à¦Ÿà§‡à¦‡à¦¨à¦²à§‡à¦¸ à¦¸à§à¦Ÿà¦¿à¦² à¦«à§à¦²à¦¾à¦¸à§à¦•', 'Double-wall vacuum insulated flask keeping drinks ice-cold for 24h or piping hot for 12h.', 'à§¨à§ª à¦˜à¦£à§à¦Ÿà¦¾ à¦ à¦¾à¦¨à§à¦¡à¦¾ à¦“ à§§à§¨ à¦˜à¦£à§à¦Ÿà¦¾ à¦—à¦°à¦® à¦°à¦¾à¦–à¦¾à¦° à¦­à§à¦¯à¦¾à¦•à§à¦¯à¦¼à¦¾à¦® à¦«à§à¦²à¦¾à¦¸à§à¦•à¥¤', 1850, 2200, '/images/catalog/products/steel-flask.jpg', 'pcs', 1.0, u_pcs, true, ARRAY['eco_friendly','home']::varchar[], 2),
            ('Freshly Made Chicken Club Sandwich', 'à¦«à§à¦°à§‡à¦¶ à¦šà¦¿à¦•à§‡à¦¨ à¦•à§à¦²à¦¾à¦¬ à¦¸à§à¦¯à¦¾à¦¨à§à¦¡à¦‰à¦‡à¦š', 'Triple-decker toasted bloomer filled with roasted chicken, crisp lettuce, tomato & herb mayo.', 'à¦—à§à¦°à¦¿à¦²à¦¡ à¦šà¦¿à¦•à§‡à¦¨, à¦²à§‡à¦Ÿà§à¦¸ à¦“ à¦Ÿà¦®à§‡à¦Ÿà§‹à¦¸à¦¹ à¦Ÿà¦¾à¦Ÿà¦•à¦¾ à¦•à§à¦²à¦¾à¦¬ à¦¸à§à¦¯à¦¾à¦¨à§à¦¡à¦‰à¦‡à¦šà¥¤', 495, 550, '/images/catalog/products/club-sandwich.jpg', 'POR', 1.0, u_por, true, ARRAY['fresh','halal','ready_to_eat']::varchar[], 3),
            ('Artisan Cold Brew Coffee Can (250ml)', 'à¦†à¦°à§à¦Ÿà¦¿à¦¸à¦¾à¦¨ à¦•à§‹à¦²à§à¦¡ à¦¬à§à¦°à¦¿à¦‰ à¦•à¦«à¦¿ à¦•à§à¦¯à¦¾à¦¨', 'Smooth single-origin Arabica cold brew steeped for 18 hours â€” zero added sugar.', 'à§§à§® à¦˜à¦£à§à¦Ÿà¦¾ à¦¬à§à¦°à¦¿à¦‰ à¦•à¦°à¦¾ à¦šà¦¿à¦¨à¦¿-à¦®à§à¦•à§à¦¤ à¦…à§à¦¯à¦¾à¦°à¦¾à¦¬à¦¿à¦•à¦¾ à¦•à§‹à¦²à§à¦¡ à¦•à¦«à¦¿à¥¤', 275, 320, '/images/catalog/products/cold-brew-can.jpg', 'ml', 250.0, u_ml, false, ARRAY['vegan','sugar_free']::varchar[], 4),
            ('Roasted Salted California Almonds (200g)', 'à¦°à§‹à¦¸à§à¦Ÿà§‡à¦¡ à¦¸à¦²à§à¦Ÿà§‡à¦¡ à¦•à¦¾à¦ à¦¬à¦¾à¦¦à¦¾à¦®', 'Crunchy lightly sea-salted whole roasted almonds packed with protein and vitamin E.', 'à¦ªà§à¦°à§‹à¦Ÿà¦¿à¦¨à¦¸à¦®à§ƒà¦¦à§à¦§ à¦¹à¦¾à¦²à¦•à¦¾ à¦²à¦¬à¦£à¦¾à¦•à§à¦¤ à¦°à§‹à¦¸à§à¦Ÿà§‡à¦¡ à¦•à¦¾à¦ à¦¬à¦¾à¦¦à¦¾à¦®à¥¤', 550, 650, '/images/catalog/products/almond-snack.jpg', 'g', 200.0, u_g, false, ARRAY['vegan','high_protein']::varchar[], 5),
            ('Multi-Surface Disinfectant Wipes (80 Sheets)', 'à¦®à¦¾à¦²à§à¦Ÿà¦¿-à¦¸à¦¾à¦°à¦«à§‡à¦¸ à¦œà§€à¦¬à¦¾à¦£à§à¦¨à¦¾à¦¶à¦• à¦“à¦¯à¦¼à¦¾à¦‡à¦ªà¦¸', 'Kills 99.9% of bacteria and viruses with a fresh citrus scent â€” safe for kitchen & desk.', 'à§¯à§¯.à§¯% à¦œà§€à¦¬à¦¾à¦£à§ à¦§à§à¦¬à¦‚à¦¸à¦•à¦¾à¦°à§€ à¦²à§‡à¦¬à§ à¦¸à§à¦—à¦¨à§à¦§à¦¯à§à¦•à§à¦¤ à¦“à¦¯à¦¼à¦¾à¦‡à¦ªà¦¸à¥¤', 399, 450, '/images/catalog/products/disinfectant-wipes.jpg', 'pack', 80.0, u_pack, false, ARRAY['household','essential']::varchar[], 6),
            ('Heavy-Duty AA Alkaline Batteries (8-Pack)', 'à¦¹à§‡à¦­à¦¿-à¦¡à¦¿à¦‰à¦Ÿà¦¿ à¦à¦ à¦…à§à¦¯à¦¾à¦²à¦•à¦¾à¦²à¦¾à¦‡à¦¨ à¦¬à§à¦¯à¦¾à¦Ÿà¦¾à¦°à¦¿', 'Long-lasting leak-resistant AA batteries for remotes, toys, and smart devices.', 'à¦¦à§€à¦°à§à¦˜à¦¸à§à¦¥à¦¾à¦¯à¦¼à§€ à¦“ à¦²à¦¿à¦•-à¦ªà§à¦°à§à¦« à§® à¦ªà¦¿à¦¸à§‡à¦° à¦¬à§à¦¯à¦¾à¦Ÿà¦¾à¦°à¦¿ à¦ªà§à¦¯à¦¾à¦•à¥¤', 649, 799, '/images/catalog/products/aa-batteries.jpg', 'pack', 8.0, u_pack, false, ARRAY['essential','tech']::varchar[], 7),
            ('Premium 100% Cotton Crew T-Shirt (Charcoal)', 'à¦ªà§à¦°à¦¿à¦®à¦¿à¦¯à¦¼à¦¾à¦® à§§à§¦à§¦% à¦•à¦Ÿà¦¨ à¦Ÿà¦¿-à¦¶à¦¾à¦°à§à¦Ÿ', 'Breathable combed ring-spun cotton everyday crew-neck tee with a tailored modern fit.', 'à¦†à¦°à¦¾à¦®à¦¦à¦¾à¦¯à¦¼à¦• à§§à§¦à§¦% à¦¸à§à¦¤à¦¿ à¦¦à§ˆà¦¨à¦¨à§à¦¦à¦¿à¦¨ à¦Ÿà¦¿-à¦¶à¦¾à¦°à§à¦Ÿà¥¤', 1499, 1899, '/images/catalog/products/cotton-tshirt.jpg', 'pcs', 1.0, u_pcs, false, ARRAY['apparel','cotton']::varchar[], 8)
        ) AS v(name, name_bn, descr, descr_bn, price, compare_price, img, unit, uval, uid, featured, tags, ord)
        WHERE NOT EXISTS (
            SELECT 1 FROM products p
            WHERE p.merchant_id = trolley_id AND p.name = v.name AND p.deleted_at IS NULL
        );
    END IF;

    -- 7b. merchant 1 (Active Pharmacy with 0 products)
    SELECT m.id, COALESCE(c.currency_code, 'GBP')
    INTO pharma1_id, pharma1_cur
    FROM merchants m
    LEFT JOIN countries c ON c.id = m.country_id
    WHERE LOWER(m.business_name) = 'merchant 1' AND m.deleted_at IS NULL
    LIMIT 1;

    IF pharma1_id IS NOT NULL THEN
        INSERT INTO products (
            merchant_id, name, name_bn, description, description_bn,
            price, compare_at_price, currency, image_urls, unit, unit_value, unit_id,
            stock_quantity, track_stock, is_available, is_featured, dietary_tags, status, sort_order
        )
        SELECT pharma1_id, v.name, v.name_bn, v.descr, v.descr_bn,
               v.price, v.compare_price, pharma1_cur, ARRAY[v.img]::varchar(500)[],
               v.unit, v.uval, v.uid, 60, true, true, v.featured, v.tags, 'active', v.ord
        FROM (VALUES
            ('Paracetamol 500mg Caplets (16 Pack)', 'à¦ªà§à¦¯à¦¾à¦°à¦¾à¦¸à¦¿à¦Ÿà¦¾à¦®à¦² à§«à§¦à§¦à¦®à¦¿à¦—à§à¦°à¦¾ à¦Ÿà§à¦¯à¦¾à¦¬à¦²à§‡à¦Ÿ', 'Gentle, effective over-the-counter relief for headaches, fever, and mild aches.', 'à¦œà§à¦¬à¦°, à¦®à¦¾à¦¥à¦¾à¦¬à§à¦¯à¦¥à¦¾ à¦“ à¦¶à¦°à§€à¦° à¦¬à§à¦¯à¦¥à¦¾à¦° à¦•à¦¾à¦°à§à¦¯à¦•à¦° à¦“à¦Ÿà¦¿à¦¸à¦¿ à¦“à¦·à§à¦§à¥¤', 199, 249, '/images/catalog/products/paracetamol-500.jpg', 'strip', 16.0, u_strip, true, ARRAY['otc','pain_relief']::varchar[], 1),
            ('Vitamin D3 1000IU Softgels (90 Capsules)', 'à¦­à¦¿à¦Ÿà¦¾à¦®à¦¿à¦¨ à¦¡à¦¿à§© à§§à§¦à§¦à§¦ à¦†à¦‡à¦‡à¦‰ à¦•à§à¦¯à¦¾à¦ªà¦¸à§à¦²', 'Daily sunshine vitamin supporting healthy bones, teeth, and immune defense.', 'à¦¹à¦¾à¦¡à¦¼ à¦“ à¦°à§‹à¦— à¦ªà§à¦°à¦¤à¦¿à¦°à§‹à¦§ à¦•à§à¦·à¦®à¦¤à¦¾ à¦¬à§ƒà¦¦à§à¦§à¦¿à¦¤à§‡ à¦¦à§ˆà¦¨à¦¿à¦• à¦­à¦¿à¦Ÿà¦¾à¦®à¦¿à¦¨ à¦¡à¦¿à§©à¥¤', 899, 1099, '/images/catalog/products/vitamin-d3.jpg', 'pcs', 90.0, u_pcs, true, ARRAY['otc','supplements']::varchar[], 2),
            ('Antiseptic First-Aid Healing Cream (50g)', 'à¦…à§à¦¯à¦¾à¦¨à§à¦Ÿà¦¿à¦¸à§‡à¦ªà¦Ÿà¦¿à¦• à¦«à¦¾à¦°à§à¦¸à§à¦Ÿ-à¦à¦‡à¦¡ à¦•à§à¦°à¦¿à¦®', 'Soothing antiseptic cream to cleanse and protect minor cuts, scrapes, and burns.', 'à¦›à§‹à¦Ÿ à¦•à¦¾à¦Ÿà¦¾à¦›à§‡à¦à¦¡à¦¼à¦¾ à¦“ à¦ªà§‹à¦¡à¦¼à¦¾à¦¯à¦¼ à¦¸à§à¦°à¦•à§à¦·à¦¾à¦•à¦¾à¦°à§€ à¦…à§à¦¯à¦¾à¦¨à§à¦Ÿà¦¿à¦¸à§‡à¦ªà¦Ÿà¦¿à¦• à¦•à§à¦°à¦¿à¦®à¥¤', 450, 520, '/images/catalog/products/antiseptic-cream.jpg', 'g', 50.0, u_g, false, ARRAY['otc','first_aid']::varchar[], 3),
            ('Automatic Upper-Arm Digital BP Monitor', 'à¦¡à¦¿à¦œà¦¿à¦Ÿà¦¾à¦² à¦¬à§à¦²à¦¾à¦¡ à¦ªà§à¦°à§‡à¦¸à¦¾à¦° à¦®à¦¨à¦¿à¦Ÿà¦°', 'Clinically validated digital blood pressure monitor with irregular heartbeat indicator.', 'à¦¨à¦¿à¦°à§à¦­à§à¦² à¦¡à¦¿à¦œà¦¿à¦Ÿà¦¾à¦² à¦°à¦•à§à¦¤à¦šà¦¾à¦ª à¦ªà¦°à¦¿à¦®à¦¾à¦ªà¦• à¦¯à¦¨à§à¦¤à§à¦°à¥¤', 3499, 4199, '/images/catalog/products/bp-monitor.jpg', 'pcs', 1.0, u_pcs, true, ARRAY['medical_device','verified']::varchar[], 4),
            ('Reusable Hot & Cold Gel Therapy Pack', 'à¦°à¦¿à¦‡à¦‰à¦œà§‡à¦¬à¦² à¦¹à¦Ÿ à¦“ à¦•à§‹à¦²à§à¦¡ à¦œà§‡à¦² à¦ªà§à¦¯à¦¾à¦•', 'Flexible gel compress for soothing sports sprains, swelling, or muscle tension.', 'à¦¬à§à¦¯à¦¥à¦¾ à¦“ à¦«à§‹à¦²à¦¾ à¦•à¦®à¦¾à¦¤à§‡ à¦—à¦°à¦® à¦“ à¦ à¦¾à¦¨à§à¦¡à¦¾ à¦¥à§‡à¦°à¦¾à¦ªà¦¿ à¦œà§‡à¦² à¦ªà§à¦¯à¦¾à¦•à¥¤', 799, 950, '/images/catalog/products/ice-heat-pack.jpg', 'pcs', 1.0, u_pcs, false, ARRAY['first_aid','otc']::varchar[], 5),
            ('Citrus Hydration Electrolyte Sachets (12 Pack)', 'à¦‡à¦²à§‡à¦•à§à¦Ÿà§à¦°à§‹à¦²à¦¾à¦‡à¦Ÿ à¦¹à¦¾à¦‡à¦¡à§à¦°à§‡à¦¶à¦¨ à¦¸à§à¦¯à¦¾à¦¶à§‡à¦Ÿ', 'Rapid oral rehydration mineral blend with natural orange flavor for active recovery.', 'à¦¦à§à¦°à§à¦¤ à¦ªà¦¾à¦¨à¦¿à¦¶à§‚à¦¨à§à¦¯à¦¤à¦¾ à¦¦à§‚à¦° à¦•à¦°à¦¤à§‡ à¦ªà§à¦°à¦¾à¦•à§ƒà¦¤à¦¿à¦• à¦•à¦®à¦²à¦¾ à¦¸à§à¦¬à¦¾à¦¦à§‡à¦° à¦¸à§à¦¯à¦¾à¦²à¦¾à¦‡à¦¨à¥¤', 549, 650, '/images/catalog/products/electrolyte-sachets.jpg', 'pack', 12.0, u_pack, false, ARRAY['otc','hydration']::varchar[], 6)
        ) AS v(name, name_bn, descr, descr_bn, price, compare_price, img, unit, uval, uid, featured, tags, ord)
        WHERE NOT EXISTS (
            SELECT 1 FROM products p
            WHERE p.merchant_id = pharma1_id AND p.name = v.name AND p.deleted_at IS NULL
        );
    END IF;
END $$;
