-- ============================================================================
-- Migration 000208: Non-Destructive Idempotent Seed for Rich Catalog,
-- Multi-Image Products, Tiered Discounts, Full Ad Engine Showcase & Promos
-- Covers both BD (BDT / paisa) and GB (GBP / pence).
-- ============================================================================

BEGIN;

-- ── 1. Fix Haq Plus checkerboard banner ──────────────────────────────────────
UPDATE merchants
SET cover_image_url = '/images/merchants/restaurant-banner.jpg',
    updated_at      = now()
WHERE LOWER(business_name) = 'haq plus'
  AND cover_image_url LIKE '%1796225043142258203_022072b8%';

-- ── 2. Upgrade 16+ Existing Featured Products with Gallery Images, Tiered Discounts & SEO ──
DO $$
DECLARE
    rec             RECORD;
    v_idx           INT := 0;
    v_gallery       VARCHAR(500)[];
    v_first_img     VARCHAR(500);
    v_mode          VARCHAR(24);
    v_tiers         JSONB;
    v_is_gbp        BOOLEAN;
BEGIN
    FOR rec IN
        SELECT p.id, p.name, p.currency, p.price, p.image_urls,
               m.business_name, m.business_type
        FROM products p
        JOIN merchants m ON m.id = p.merchant_id
        WHERE p.deleted_at IS NULL
          AND p.status = 'active'
          AND COALESCE(array_length(p.image_urls, 1), 0) <= 1
          AND (
              LOWER(m.business_name) IN (
                  'haq plus', 'bento & box', 'green valley grocery',
                  'kazi care pharmacy', 'trolley'
              )
              OR p.is_featured = true
              OR m.is_featured = true
          )
        ORDER BY
            CASE WHEN LOWER(m.business_name) IN (
                'haq plus', 'bento & box', 'green valley grocery',
                'kazi care pharmacy', 'trolley'
            ) THEN 0 ELSE 1 END,
            p.is_featured DESC,
            p.created_at ASC
        LIMIT 24
    LOOP
        v_idx := v_idx + 1;
        v_is_gbp := (UPPER(COALESCE(rec.currency, 'BDT')) = 'GBP');

        -- Keep existing valid first image if present and local
        IF rec.image_urls IS NOT NULL AND array_length(rec.image_urls, 1) >= 1
           AND rec.image_urls[1] LIKE '/images/%' THEN
            v_first_img := rec.image_urls[1];
        ELSE
            v_first_img := NULL;
        END IF;

        -- Pick vertical-matched verified gallery images
        IF rec.business_type IN ('pharmacy') OR LOWER(rec.business_name) LIKE '%pharmacy%' THEN
            v_gallery := ARRAY[
                COALESCE(v_first_img, '/images/catalog/products/paracetamol-500.jpg'),
                '/images/catalog/products/vitamin-d3-calcium-softgels.jpg',
                '/images/catalog/products/electrolyte-sachets.jpg'
            ];
        ELSIF rec.business_type IN ('grocery', 'grocery_mart', 'supermarket') OR LOWER(rec.business_name) LIKE '%grocery%' THEN
            v_gallery := ARRAY[
                COALESCE(v_first_img, '/images/catalog/products/aarong-dairy-milk-1l.jpg'),
                '/images/catalog/products/fresh-red-lentils-1kg.jpg',
                '/images/catalog/products/pran-chinigura-rice-1kg.jpg'
            ];
        ELSIF rec.business_type IN ('retail', 'electronics', 'fashion') OR LOWER(rec.business_name) LIKE '%trolley%' THEN
            v_gallery := ARRAY[
                COALESCE(v_first_img, '/images/catalog/products/anker-30w-gan-charger.jpg'),
                '/images/catalog/products/stainless-steel-travel-tumbler.jpg',
                '/images/catalog/products/insulated-grocery-tote-bag.jpg'
            ];
        ELSE
            IF (v_idx % 2) = 0 THEN
                v_gallery := ARRAY[
                    COALESCE(v_first_img, '/images/catalog/products/chicken-dum-biryani.jpg'),
                    '/images/catalog/products/mixed-charcoal-grill-platter.jpg',
                    '/images/catalog/products/chicken-tikka-masala-naan.jpg'
                ];
            ELSE
                v_gallery := ARRAY[
                    COALESCE(v_first_img, '/images/catalog/products/double-smash-beef-burger.jpg'),
                    '/images/catalog/products/crispy-nashville-chicken-burger.jpg',
                    '/images/catalog/products/iced-caramel-latte.jpg'
                ];
            END IF;
        END IF;

        -- Alternate between tiered_quantity and tiered_amount using exact ProductDiscountTier schema
        IF (v_idx % 3) = 0 THEN
            v_mode := 'tiered_amount';
            IF v_is_gbp THEN
                v_tiers := '[
                    {"min_value": 2000, "reward_type": "flat_off", "reward_value": 250, "label": "Spend £20+ Save £2.50"},
                    {"min_value": 4000, "reward_type": "flat_off", "reward_value": 600, "label": "Spend £40+ Save £6"}
                ]'::jsonb;
            ELSE
                v_tiers := '[
                    {"min_value": 80000, "reward_type": "flat_off", "reward_value": 8000, "label": "Spend ৳800+ Save ৳80"},
                    {"min_value": 150000, "reward_type": "flat_off", "reward_value": 20000, "label": "Spend ৳1,500+ Save ৳200"}
                ]'::jsonb;
            END IF;
        ELSE
            v_mode := 'tiered_quantity';
            v_tiers := '[
                {"min_value": 2, "reward_type": "percent_off", "reward_value": 10, "label": "Buy 2+ Save 10%"},
                {"min_value": 4, "reward_type": "percent_off", "reward_value": 18, "label": "Buy 4+ Save 18%"}
            ]'::jsonb;
        END IF;

        UPDATE products
        SET image_urls         = v_gallery,
            is_featured        = true,
            discount_mode      = CASE WHEN discount_mode = 'none' THEN v_mode ELSE discount_mode END,
            discount_tiers     = CASE WHEN discount_mode = 'none' THEN v_tiers ELSE discount_tiers END,
            discount_starts_at = COALESCE(discount_starts_at, now() - interval '1 day'),
            discount_ends_at   = COALESCE(discount_ends_at, '2027-12-31T23:59:59Z'::timestamptz),
            meta_title         = COALESCE(NULLIF(meta_title, ''), LEFT(rec.name || ' — ' || rec.business_name || ' | KAZI', 155)),
            meta_description   = COALESCE(NULLIF(meta_description, ''), 'Order ' || rec.name || ' fresh from ' || rec.business_name || ' on KAZI with fast express delivery and bundle savings.'),
            meta_keywords      = CASE WHEN cardinality(meta_keywords) = 0 THEN ARRAY[LOWER(rec.name), LOWER(rec.business_name), 'kazi delivery', 'bundle offer']::text[] ELSE meta_keywords END,
            updated_at         = now()
        WHERE id = rec.id;
    END LOOP;
END $$;

-- ── 3 & 4. Seed 5 BD Stores + 6 GB Stores, Categories & Multi-Image Products ──
DO $$
DECLARE
    v_bd_id             UUID;
    v_gb_id             UUID;
    v_bd_city_id        UUID;
    v_gb_city_id        UUID;

    v_vert_food         UUID;
    v_vert_grocery      UUID;
    v_vert_pharmacy     UUID;
    v_svc_restaurant    UUID;
    v_svc_grocery       UUID;
    v_svc_pharmacy      UUID;
    v_svc_electronics   UUID;

    v_user_id           UUID;
    v_merchant_id       UUID;
    v_cat_1             UUID;
    v_cat_2             UUID;

    v_tier_qty          JSONB := '[
        {"min_value": 2, "reward_type": "percent_off", "reward_value": 10, "label": "Buy 2+ Save 10%"},
        {"min_value": 4, "reward_type": "percent_off", "reward_value": 18, "label": "Buy 4+ Save 18%"}
    ]'::jsonb;
    v_tier_amt_bdt      JSONB := '[
        {"min_value": 100000, "reward_type": "flat_off", "reward_value": 10000, "label": "Spend ৳1,000+ Save ৳100"},
        {"min_value": 200000, "reward_type": "flat_off", "reward_value": 25000, "label": "Spend ৳2,000+ Save ৳250"}
    ]'::jsonb;
    v_tier_amt_gbp      JSONB := '[
        {"min_value": 2500, "reward_type": "flat_off", "reward_value": 300, "label": "Spend £25+ Save £3"},
        {"min_value": 5000, "reward_type": "flat_off", "reward_value": 750, "label": "Spend £50+ Save £7.50"}
    ]'::jsonb;
BEGIN
    SELECT id INTO v_bd_id FROM countries WHERE UPPER(code) = 'BD' LIMIT 1;
    SELECT id INTO v_gb_id FROM countries WHERE UPPER(code) = 'GB' LIMIT 1;

    SELECT id INTO v_bd_city_id FROM cities WHERE country_id = v_bd_id ORDER BY created_at ASC LIMIT 1;
    SELECT id INTO v_gb_city_id FROM cities WHERE country_id = v_gb_id ORDER BY created_at ASC LIMIT 1;

    SELECT id INTO v_vert_food     FROM verticals WHERE slug = 'food_delivery'   LIMIT 1;
    SELECT id INTO v_vert_grocery  FROM verticals WHERE slug = 'grocery_retail'  LIMIT 1;
    SELECT id INTO v_vert_pharmacy FROM verticals WHERE slug = 'pharmacy_health' LIMIT 1;

    SELECT id INTO v_svc_restaurant  FROM services WHERE slug = 'restaurant'  LIMIT 1;
    SELECT id INTO v_svc_grocery     FROM services WHERE slug = 'grocery'     LIMIT 1;
    SELECT id INTO v_svc_pharmacy    FROM services WHERE slug = 'pharmacy'    LIMIT 1;
    SELECT id INTO v_svc_electronics FROM services WHERE slug = 'electronics' LIMIT 1;

    -- =========================================================================
    -- BD STORE 1: Sultan's Kitchen Dhaka (restaurant)
    -- =========================================================================
    IF v_bd_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM merchants WHERE slug = 'sultans-kitchen-dhaka') THEN
        INSERT INTO users (phone, email, full_name, locale, currency, timezone, role, status, email_verified, phone_verified, country_code, country_id)
        VALUES ('+8801711900101', 'owner.sultans-kitchen@kazi-partners.bd', 'Tariqul Islam', 'en', 'BDT', 'Asia/Dhaka', 'merchant', 'active', true, true, 'BD', v_bd_id)
        ON CONFLICT (phone) DO NOTHING;
        SELECT id INTO v_user_id FROM users WHERE phone = '+8801711900101' LIMIT 1;

        INSERT INTO merchants (
            user_id, business_name, slug, business_type, description,
            logo_url, cover_image_url, phone, email,
            location, lat, lng, full_address, city_id, country_id,
            vertical_id, service_id, is_verified, is_featured, status,
            rating_avg, rating_count, prep_time_avg, config
        ) VALUES (
            v_user_id, 'Sultan''s Kitchen Dhaka', 'sultans-kitchen-dhaka', 'restaurant',
            'Authentic Old Dhaka Kacchi Biryani, charcoal kebabs, and royal Mughlai platters prepared fresh daily in Gulshan.',
            '/images/merchants/restaurant-logo.jpg', '/images/merchants/restaurant-banner.jpg',
            '+8801711900101', 'owner.sultans-kitchen@kazi-partners.bd',
            ST_SetSRID(ST_MakePoint(90.4078, 23.7925), 4326)::geography, 23.7925, 90.4078,
            'Road 45, Gulshan 2, Dhaka 1212, Bangladesh', v_bd_city_id, v_bd_id,
            v_vert_food, v_svc_restaurant, true, true, 'active',
            4.85, 412, 28, '{"dine_in_enabled": true, "table_booking": true}'::jsonb
        ) RETURNING id INTO v_merchant_id;

        IF v_svc_restaurant IS NOT NULL THEN
            INSERT INTO merchant_services (merchant_id, service_id, is_primary) VALUES (v_merchant_id, v_svc_restaurant, true) ON CONFLICT DO NOTHING;
        END IF;

        INSERT INTO product_categories (merchant_id, name, name_bn, sort_order, is_active)
        VALUES (v_merchant_id, 'Royal Biryani & Tehari', 'রয়্যাল বিরিয়ানি ও তেহারি', 1, true) RETURNING id INTO v_cat_1;
        INSERT INTO product_categories (merchant_id, name, name_bn, sort_order, is_active)
        VALUES (v_merchant_id, 'Charcoal Grill & Curries', 'চারকোল গ্রিল ও কারি', 2, true) RETURNING id INTO v_cat_2;

        INSERT INTO products (
            merchant_id, category_id, name, description, sku, price, compare_at_price, currency,
            image_urls, unit, is_available, is_featured, prep_time_min, sort_order, status,
            discount_mode, discount_tiers, discount_starts_at, discount_ends_at,
            slug, meta_title, meta_description, meta_keywords, service_id
        ) VALUES
        (v_merchant_id, v_cat_1, 'Old Dhaka Mutton Kacchi Biryani',
         'Slow-cooked saffron basmati rice layered with marinated tender mutton, spiced potatoes, and aromatic ghee.',
         'SKD-001', 48000, 54000, 'BDT',
         ARRAY['/images/catalog/products/old-dhaka-mutton-kacchi-biryani.jpg','/images/catalog/products/chicken-dum-biryani.jpg','/images/catalog/products/mixed-charcoal-grill-platter.jpg'],
         'plate', true, true, 25, 1, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'skd-old-dhaka-mutton-kacchi', 'Old Dhaka Mutton Kacchi Biryani | Sultan''s Kitchen Dhaka', 'Authentic slow-cooked Old Dhaka Mutton Kacchi Biryani delivered hot in Dhaka.', ARRAY['kacchi','biryani','dhaka','mutton'], v_svc_restaurant),
        (v_merchant_id, v_cat_1, 'Hyderabadi Chicken Dum Biryani',
         'Fragrant chinigura and basmati rice dum-cooked with succulent spiced chicken and fried shallots.',
         'SKD-002', 36000, 40000, 'BDT',
         ARRAY['/images/catalog/products/chicken-dum-biryani.jpg','/images/catalog/products/old-dhaka-mutton-kacchi-biryani.jpg'],
         'plate', true, true, 22, 2, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'skd-chicken-dum-biryani', 'Chicken Dum Biryani | Sultan''s Kitchen Dhaka', 'Order fragrant Chicken Dum Biryani from Sultan''s Kitchen Dhaka.', ARRAY['chicken biryani','dum biryani','dhaka'], v_svc_restaurant),
        (v_merchant_id, v_cat_1, 'Classic Old Dhaka Beef Tehari',
         'Mustard-oil infused chinigura rice simmered with tender spiced beef cubes and green chillies.',
         'SKD-003', 32000, NULL, 'BDT',
         ARRAY['/images/catalog/products/classic-beef-tehari.jpg','/images/catalog/products/old-dhaka-mutton-kacchi-biryani.jpg'],
         'plate', true, true, 20, 3, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'skd-classic-beef-tehari', 'Classic Beef Tehari | Sultan''s Kitchen Dhaka', 'Traditional Old Dhaka mustard-oil beef tehari.', ARRAY['beef tehari','old dhaka','rice'], v_svc_restaurant),
        (v_merchant_id, v_cat_2, 'Mixed Charcoal Grill Platter',
         'Assorted reshmi kebab, chicken tikka, lamb seekh, and butter naan with mint chutney.',
         'SKD-004', 95000, 110000, 'BDT',
         ARRAY['/images/catalog/products/mixed-charcoal-grill-platter.jpg','/images/catalog/products/chicken-tikka-masala-naan.jpg','/images/catalog/products/old-dhaka-mutton-kacchi-biryani.jpg'],
         'platter', true, true, 30, 4, 'active',
         'tiered_amount', v_tier_amt_bdt, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'skd-mixed-charcoal-grill-platter', 'Mixed Charcoal Grill Platter | Sultan''s Kitchen Dhaka', 'Sharing charcoal kebab and tikka grill platter in Dhaka.', ARRAY['grill platter','kebab','tikka'], v_svc_restaurant),
        (v_merchant_id, v_cat_2, 'Chicken Tikka Masala & Garlic Naan',
         'Char-grilled chicken tikka folded into creamy spiced tomato gravy, served with two buttered garlic naans.',
         'SKD-005', 42000, NULL, 'BDT',
         ARRAY['/images/catalog/products/chicken-tikka-masala-naan.jpg','/images/catalog/products/mixed-charcoal-grill-platter.jpg'],
         'set', true, false, 20, 5, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'skd-chicken-tikka-masala-naan', 'Chicken Tikka Masala & Naan | Sultan''s Kitchen Dhaka', 'Rich chicken tikka masala paired with tandoor garlic naan.', ARRAY['tikka masala','naan','curry'], v_svc_restaurant),
        (v_merchant_id, v_cat_2, 'Wok-Tossed Chicken Chow Mein',
         'Smoky street-style Hakka noodles tossed with julienned chicken, capsicum, and dark soy glaze.',
         'SKD-006', 29000, 33000, 'BDT',
         ARRAY['/images/catalog/products/wok-tossed-chicken-chow-mein.jpg','/images/catalog/products/chicken-tikka-masala-naan.jpg'],
         'bowl', true, false, 18, 6, 'active',
         'single', '[]'::jsonb, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'skd-wok-chicken-chow-mein', 'Wok-Tossed Chicken Chow Mein | Sultan''s Kitchen Dhaka', 'Smoky wok-tossed chicken chow mein delivered hot.', ARRAY['chow mein','noodles','chicken'], v_svc_restaurant),
        (v_merchant_id, v_cat_2, 'Crispy Nashville Chicken Burger',
         'Double-dredged buttermilk crispy chicken fillet with house slaw and smoked chilli mayo in brioche bun.',
         'SKD-007', 34000, NULL, 'BDT',
         ARRAY['/images/catalog/products/crispy-nashville-chicken-burger.jpg','/images/catalog/products/double-smash-beef-burger.jpg'],
         'pc', true, false, 16, 7, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'skd-crispy-chicken-burger', 'Crispy Nashville Chicken Burger | Sultan''s Kitchen Dhaka', 'Crunchy buttermilk chicken burger with smoky mayo.', ARRAY['chicken burger','crispy','dhaka'], v_svc_restaurant);
    END IF;

    -- =========================================================================
    -- BD STORE 2: Dhaka Brew & Bakery (restaurant)
    -- =========================================================================
    IF v_bd_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM merchants WHERE slug = 'dhaka-brew-bakery') THEN
        INSERT INTO users (phone, email, full_name, locale, currency, timezone, role, status, email_verified, phone_verified, country_code, country_id)
        VALUES ('+8801711900102', 'owner.dhaka-brew@kazi-partners.bd', 'Nusrat Jahan', 'en', 'BDT', 'Asia/Dhaka', 'merchant', 'active', true, true, 'BD', v_bd_id)
        ON CONFLICT (phone) DO NOTHING;
        SELECT id INTO v_user_id FROM users WHERE phone = '+8801711900102' LIMIT 1;

        INSERT INTO merchants (
            user_id, business_name, slug, business_type, description,
            logo_url, cover_image_url, phone, email,
            location, lat, lng, full_address, city_id, country_id,
            vertical_id, service_id, is_verified, is_featured, status,
            rating_avg, rating_count, prep_time_avg, config
        ) VALUES (
            v_user_id, 'Dhaka Brew & Bakery', 'dhaka-brew-bakery', 'restaurant',
            'Artisan cold brews, specialty iced lattes, gourmet club sandwiches, and wood-fired flatbreads in Dhanmondi.',
            '/images/merchants/bakery-logo.jpg', '/images/merchants/bakery-banner.jpg',
            '+8801711900102', 'owner.dhaka-brew@kazi-partners.bd',
            ST_SetSRID(ST_MakePoint(90.3760, 23.7465), 4326)::geography, 23.7465, 90.3760,
            'Satmasjid Road, Dhanmondi 27, Dhaka 1209, Bangladesh', v_bd_city_id, v_bd_id,
            v_vert_food, v_svc_restaurant, true, true, 'active',
            4.78, 286, 18, '{"dine_in_enabled": true, "table_booking": true}'::jsonb
        ) RETURNING id INTO v_merchant_id;

        IF v_svc_restaurant IS NOT NULL THEN
            INSERT INTO merchant_services (merchant_id, service_id, is_primary) VALUES (v_merchant_id, v_svc_restaurant, true) ON CONFLICT DO NOTHING;
        END IF;

        INSERT INTO product_categories (merchant_id, name, name_bn, sort_order, is_active)
        VALUES (v_merchant_id, 'Specialty Coffee & Cold Brew', 'স্পেশালিটি কফি ও কোল্ড ব্রু', 1, true) RETURNING id INTO v_cat_1;
        INSERT INTO product_categories (merchant_id, name, name_bn, sort_order, is_active)
        VALUES (v_merchant_id, 'Sandwiches & Wood-Fired Pizza', 'স্যান্ডউইচ ও পিৎজা', 2, true) RETURNING id INTO v_cat_2;

        INSERT INTO products (
            merchant_id, category_id, name, description, sku, price, compare_at_price, currency,
            image_urls, unit, is_available, is_featured, prep_time_min, sort_order, status,
            discount_mode, discount_tiers, discount_starts_at, discount_ends_at,
            slug, meta_title, meta_description, meta_keywords, service_id
        ) VALUES
        (v_merchant_id, v_cat_1, 'Iced Caramel Macchiato Latte',
         'Double-shot Arabica espresso poured over chilled milk, vanilla syrup, and salted caramel drizzle.',
         'DBB-001', 28000, 32000, 'BDT',
         ARRAY['/images/catalog/products/iced-caramel-latte.jpg','/images/catalog/products/cold-brew-can.jpg'],
         'cup', true, true, 10, 1, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'dbb-iced-caramel-latte', 'Iced Caramel Latte | Dhaka Brew & Bakery', 'Signature iced caramel espresso latte delivered chilled in Dhaka.', ARRAY['iced latte','caramel coffee','dhaka cafe'], v_svc_restaurant),
        (v_merchant_id, v_cat_1, 'Nitro Cold Brew Coffee Can',
         '18-hour slow-steeped single-origin cold brew sealed fresh for smooth, low-acid energy.',
         'DBB-002', 24000, NULL, 'BDT',
         ARRAY['/images/catalog/products/cold-brew-can.jpg','/images/catalog/products/iced-caramel-latte.jpg'],
         'can', true, true, 5, 2, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'dbb-nitro-cold-brew', 'Nitro Cold Brew Coffee | Dhaka Brew & Bakery', 'Smooth 18-hour steeped cold brew coffee can.', ARRAY['cold brew','coffee','energy'], v_svc_restaurant),
        (v_merchant_id, v_cat_2, 'Chicken & Avocado Club Sandwich',
         'Toasted sourdough triple-decker stacked with grilled chicken breast, smashed avocado, egg, and herb aioli.',
         'DBB-003', 38000, 42000, 'BDT',
         ARRAY['/images/catalog/products/chicken-avocado-club-sandwich.jpg','/images/catalog/products/club-sandwich.jpg'],
         'set', true, true, 15, 3, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'dbb-chicken-avocado-club', 'Chicken & Avocado Club Sandwich | Dhaka Brew & Bakery', 'Gourmet triple-decker chicken avocado club sandwich.', ARRAY['club sandwich','avocado','bakery'], v_svc_restaurant),
        (v_merchant_id, v_cat_2, 'Classic Bakery Club Sandwich',
         'Freshly baked milk-bread club with roasted chicken, cheddar, crisp lettuce, and seasoned fries.',
         'DBB-004', 32000, NULL, 'BDT',
         ARRAY['/images/catalog/products/club-sandwich.jpg','/images/catalog/products/chicken-avocado-club-sandwich.jpg'],
         'set', true, false, 14, 4, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'dbb-classic-club-sandwich', 'Classic Club Sandwich | Dhaka Brew & Bakery', 'Toasted bakery club sandwich with cheddar and fries.', ARRAY['sandwich','cafe','dhanmondi'], v_svc_restaurant),
        (v_merchant_id, v_cat_2, 'Classic Margherita Wood-Fired Pizza',
         'Hand-stretched sourdough crust topped with San Marzano tomato sauce, fior di latte mozzarella, and basil.',
         'DBB-005', 65000, 72000, 'BDT',
         ARRAY['/images/catalog/products/classic-margherita-pizza.jpg','/images/catalog/products/bbq-chicken-pepperoni-pizza.jpg'],
         '10-inch', true, true, 22, 5, 'active',
         'tiered_amount', v_tier_amt_bdt, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'dbb-margherita-pizza', 'Classic Margherita Pizza | Dhaka Brew & Bakery', 'Wood-fired sourdough Margherita pizza with fresh basil.', ARRAY['margherita pizza','wood fired','bakery'], v_svc_restaurant),
        (v_merchant_id, v_cat_2, 'BBQ Chicken & Pepperoni Pizza',
         'Smoky barbecue glaze, grilled chicken chunks, beef pepperoni, and melted mozzarella on crisp dough.',
         'DBB-006', 78000, NULL, 'BDT',
         ARRAY['/images/catalog/products/bbq-chicken-pepperoni-pizza.jpg','/images/catalog/products/classic-margherita-pizza.jpg'],
         '12-inch', true, false, 24, 6, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'dbb-bbq-pepperoni-pizza', 'BBQ Chicken & Pepperoni Pizza | Dhaka Brew & Bakery', 'Loaded BBQ chicken and beef pepperoni pizza.', ARRAY['bbq pizza','pepperoni','dhaka'], v_svc_restaurant);
    END IF;

    -- =========================================================================
    -- BD STORE 3: Shwapno Fresh Express (grocery_mart)
    -- =========================================================================
    IF v_bd_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM merchants WHERE slug = 'shwapno-fresh-express') THEN
        INSERT INTO users (phone, email, full_name, locale, currency, timezone, role, status, email_verified, phone_verified, country_code, country_id)
        VALUES ('+8801711900103', 'owner.shwapno-express@kazi-partners.bd', 'Kamrul Hasan', 'en', 'BDT', 'Asia/Dhaka', 'merchant', 'active', true, true, 'BD', v_bd_id)
        ON CONFLICT (phone) DO NOTHING;
        SELECT id INTO v_user_id FROM users WHERE phone = '+8801711900103' LIMIT 1;

        INSERT INTO merchants (
            user_id, business_name, slug, business_type, description,
            logo_url, cover_image_url, phone, email,
            location, lat, lng, full_address, city_id, country_id,
            vertical_id, service_id, is_verified, is_featured, status,
            rating_avg, rating_count, prep_time_avg, config
        ) VALUES (
            v_user_id, 'Shwapno Fresh Express', 'shwapno-fresh-express', 'grocery_mart',
            '20-minute Dhaka grocery delivery for rice, cooking oil, dairy, tea, lentils, and daily household essentials.',
            '/images/merchants/grocery-logo.jpg', '/images/merchants/grocery-banner.jpg',
            '+8801711900103', 'owner.shwapno-express@kazi-partners.bd',
            ST_SetSRID(ST_MakePoint(90.4066, 23.7937), 4326)::geography, 23.7937, 90.4066,
            'Kemal Ataturk Avenue, Banani, Dhaka 1213, Bangladesh', v_bd_city_id, v_bd_id,
            v_vert_grocery, v_svc_grocery, true, true, 'active',
            4.82, 530, 15, '{"express_delivery": true}'::jsonb
        ) RETURNING id INTO v_merchant_id;

        IF v_svc_grocery IS NOT NULL THEN
            INSERT INTO merchant_services (merchant_id, service_id, is_primary) VALUES (v_merchant_id, v_svc_grocery, true) ON CONFLICT DO NOTHING;
        END IF;

        INSERT INTO product_categories (merchant_id, name, name_bn, sort_order, is_active)
        VALUES (v_merchant_id, 'Pantry Staples & Rice', 'চাল ও নিত্যপণ্য', 1, true) RETURNING id INTO v_cat_1;
        INSERT INTO product_categories (merchant_id, name, name_bn, sort_order, is_active)
        VALUES (v_merchant_id, 'Dairy, Tea & Household', 'দুধ, চা ও গৃহস্থালি', 2, true) RETURNING id INTO v_cat_2;

        INSERT INTO products (
            merchant_id, category_id, name, description, sku, price, compare_at_price, currency,
            image_urls, unit, is_available, is_featured, stock_quantity, track_stock, sort_order, status,
            discount_mode, discount_tiers, discount_starts_at, discount_ends_at,
            slug, meta_title, meta_description, meta_keywords, service_id
        ) VALUES
        (v_merchant_id, v_cat_1, 'Teer Miniket Rice 5kg',
         'Premium long-grain polished Miniket rice, clean-sorted for fluffy everyday meals.',
         'SFE-001', 41500, 44500, 'BDT',
         ARRAY['/images/catalog/products/teer-miniket-rice-5kg.jpg','/images/catalog/products/pran-chinigura-rice-1kg.jpg'],
         'bag', true, true, 120, true, 1, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'sfe-teer-miniket-rice-5kg', 'Teer Miniket Rice 5kg | Shwapno Fresh Express', 'Buy Teer Miniket Rice 5kg online with fast Dhaka delivery.', ARRAY['miniket rice','teer','grocery bd'], v_svc_grocery),
        (v_merchant_id, v_cat_1, 'PRAN Aromatic Chinigura Rice 1kg',
         'Naturally fragrant fine-grain Chinigura rice ideal for polao, kacchi, and festive dishes.',
         'SFE-002', 16500, NULL, 'BDT',
         ARRAY['/images/catalog/products/pran-chinigura-rice-1kg.jpg','/images/catalog/products/teer-miniket-rice-5kg.jpg'],
         'pack', true, true, 150, true, 2, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'sfe-pran-chinigura-rice-1kg', 'PRAN Chinigura Rice 1kg | Shwapno Fresh Express', 'Aromatic PRAN Chinigura rice for polao and biryani.', ARRAY['chinigura','pran','polao rice'], v_svc_grocery),
        (v_merchant_id, v_cat_1, 'Rupchanda Fortified Soybean Oil 2L',
         'Vitamin A & D fortified pure refined soybean cooking oil in easy-pour 2-litre bottle.',
         'SFE-003', 35500, 37500, 'BDT',
         ARRAY['/images/catalog/products/rupchanda-soybean-oil-2l.jpg','/images/catalog/products/fresh-red-lentils-1kg.jpg'],
         'bottle', true, true, 90, true, 3, 'active',
         'tiered_amount', v_tier_amt_bdt, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'sfe-rupchanda-soybean-oil-2l', 'Rupchanda Soybean Oil 2L | Shwapno Fresh Express', 'Fortified Rupchanda 2L soybean cooking oil.', ARRAY['soybean oil','rupchanda','cooking oil'], v_svc_grocery),
        (v_merchant_id, v_cat_1, 'Fresh Red Lentils (Deshi Moshur Dal) 1kg',
         'Stone-free, protein-rich red lentils quick to cook for classic Bangladeshi dal.',
         'SFE-004', 14800, NULL, 'BDT',
         ARRAY['/images/catalog/products/fresh-red-lentils-1kg.jpg','/images/catalog/products/pran-chinigura-rice-1kg.jpg'],
         'pack', true, false, 110, true, 4, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'sfe-fresh-red-lentils-1kg', 'Fresh Red Lentils 1kg | Shwapno Fresh Express', 'Clean deshi red lentils delivered to your doorstep.', ARRAY['red lentils','moshur dal','grocery'], v_svc_grocery),
        (v_merchant_id, v_cat_2, 'Aarong Dairy Pasteurized Milk 1L',
         'Farm-fresh chilled pasteurized liquid milk rich in calcium and natural creaminess.',
         'SFE-005', 10500, NULL, 'BDT',
         ARRAY['/images/catalog/products/aarong-dairy-milk-1l.jpg','/images/catalog/products/almond-snack.jpg'],
         'pack', true, true, 80, true, 5, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'sfe-aarong-dairy-milk-1l', 'Aarong Dairy Milk 1L | Shwapno Fresh Express', 'Chilled Aarong Dairy pasteurized milk 1L.', ARRAY['aarong milk','dairy','fresh milk'], v_svc_grocery),
        (v_merchant_id, v_cat_2, 'Ispahani Mirzapore Best Leaf Tea 400g',
         'Rich Sylhet garden black tea blend crafted for strong colour and brisk aroma.',
         'SFE-006', 23500, 25000, 'BDT',
         ARRAY['/images/catalog/products/ispahani-mirzapore-tea-400g.jpg','/images/catalog/products/nescafe-classic-coffee-100g.jpg'],
         'pack', true, false, 95, true, 6, 'active',
         'single', '[]'::jsonb, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'sfe-ispahani-tea-400g', 'Ispahani Mirzapore Tea 400g | Shwapno Fresh Express', 'Authentic Ispahani Mirzapore black leaf tea.', ARRAY['ispahani tea','sylhet tea','beverages'], v_svc_grocery),
        (v_merchant_id, v_cat_2, 'Unilever Dishwash Liquid Lemon 500ml',
         'Grease-cutting concentrated lemon dishwashing liquid gentle on hands.',
         'SFE-007', 16000, NULL, 'BDT',
         ARRAY['/images/catalog/products/unilever-dishwash-liquid-500ml.jpg','/images/catalog/products/disinfectant-wipes.jpg'],
         'bottle', true, false, 70, true, 7, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'sfe-dishwash-liquid-500ml', 'Unilever Dishwash Liquid 500ml | Shwapno Fresh Express', 'Lemon grease-cutting dishwashing liquid 500ml.', ARRAY['dishwash','cleaning','household'], v_svc_grocery);
    END IF;

    -- =========================================================================
    -- BD STORE 4: HealthPlus Pharmacy BD (pharmacy)
    -- =========================================================================
    IF v_bd_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM merchants WHERE slug = 'healthplus-pharmacy-bd') THEN
        INSERT INTO users (phone, email, full_name, locale, currency, timezone, role, status, email_verified, phone_verified, country_code, country_id)
        VALUES ('+8801711900104', 'owner.healthplus-bd@kazi-partners.bd', 'Dr. Farhana Rahman', 'en', 'BDT', 'Asia/Dhaka', 'merchant', 'active', true, true, 'BD', v_bd_id)
        ON CONFLICT (phone) DO NOTHING;
        SELECT id INTO v_user_id FROM users WHERE phone = '+8801711900104' LIMIT 1;

        INSERT INTO merchants (
            user_id, business_name, slug, business_type, description,
            logo_url, cover_image_url, phone, email,
            location, lat, lng, full_address, city_id, country_id,
            vertical_id, service_id, is_verified, is_featured, status,
            rating_avg, rating_count, prep_time_avg, config
        ) VALUES (
            v_user_id, 'HealthPlus Pharmacy BD', 'healthplus-pharmacy-bd', 'pharmacy',
            'Licensed 24/7 Dhaka pharmacy supplying authentic OTC medicines, daily vitamins, and medical monitoring devices.',
            '/images/merchants/pharmacy-logo.jpg', '/images/merchants/pharmacy-banner.jpg',
            '+8801711900104', 'owner.healthplus-bd@kazi-partners.bd',
            ST_SetSRID(ST_MakePoint(90.3935, 23.7509), 4326)::geography, 23.7509, 90.3935,
            'Panthapath Square, Dhaka 1205, Bangladesh', v_bd_city_id, v_bd_id,
            v_vert_pharmacy, v_svc_pharmacy, true, true, 'active',
            4.91, 345, 14, '{"licensed_pharmacy": true}'::jsonb
        ) RETURNING id INTO v_merchant_id;

        IF v_svc_pharmacy IS NOT NULL THEN
            INSERT INTO merchant_services (merchant_id, service_id, is_primary) VALUES (v_merchant_id, v_svc_pharmacy, true) ON CONFLICT DO NOTHING;
        END IF;

        INSERT INTO product_categories (merchant_id, name, name_bn, sort_order, is_active)
        VALUES (v_merchant_id, 'OTC Relief & Essentials', 'ওটিসি ও জরুরি ওষুধ', 1, true) RETURNING id INTO v_cat_1;
        INSERT INTO product_categories (merchant_id, name, name_bn, sort_order, is_active)
        VALUES (v_merchant_id, 'Vitamins & Health Devices', 'ভিটামিন ও হেলথ ডিভাইস', 2, true) RETURNING id INTO v_cat_2;

        INSERT INTO products (
            merchant_id, category_id, name, description, sku, price, compare_at_price, currency,
            image_urls, unit, is_available, is_featured, stock_quantity, track_stock, sort_order, status,
            discount_mode, discount_tiers, discount_starts_at, discount_ends_at,
            slug, meta_title, meta_description, meta_keywords, service_id
        ) VALUES
        (v_merchant_id, v_cat_1, 'Napa Extra 500mg/65mg Tablets (Strip of 12)',
         'Fast-acting paracetamol with caffeine for effective relief from headaches, migraine, and fever.',
         'HPB-001', 3500, NULL, 'BDT',
         ARRAY['/images/catalog/products/napa-extra-tablets.jpg','/images/catalog/products/paracetamol-500.jpg'],
         'strip', true, true, 300, true, 1, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'hpb-napa-extra-tablets', 'Napa Extra Tablets | HealthPlus Pharmacy BD', 'Authentic Beximco Napa Extra tablets delivered fast.', ARRAY['napa extra','paracetamol','pharmacy bd'], v_svc_pharmacy),
        (v_merchant_id, v_cat_1, 'Seclo 20mg Capsules (Strip of 10)',
         'Omeprazole 20mg gastro-resistant capsules for heartburn and acid reflux relief.',
         'HPB-002', 6000, NULL, 'BDT',
         ARRAY['/images/catalog/products/seclo-20mg-capsules.jpg','/images/catalog/products/fexo-120mg-tablets.jpg'],
         'strip', true, true, 240, true, 2, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'hpb-seclo-20mg', 'Seclo 20mg Capsules | HealthPlus Pharmacy BD', 'Genuine Seclo 20mg capsules from licensed pharmacy.', ARRAY['seclo','omeprazole','gastric'], v_svc_pharmacy),
        (v_merchant_id, v_cat_1, 'Fexo 120mg Antihistamine Tablets (Strip of 10)',
         'Non-drowsy fexofenadine 120mg relief for seasonal allergies, sneezing, and hives.',
         'HPB-003', 9000, NULL, 'BDT',
         ARRAY['/images/catalog/products/fexo-120mg-tablets.jpg','/images/catalog/products/napa-extra-tablets.jpg'],
         'strip', true, false, 180, true, 3, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'hpb-fexo-120mg', 'Fexo 120mg Tablets | HealthPlus Pharmacy BD', 'Non-drowsy allergy relief Fexo 120mg tablets.', ARRAY['fexo','allergy','antihistamine'], v_svc_pharmacy),
        (v_merchant_id, v_cat_1, 'Oral Rehydration Electrolyte Sachets (Box of 20)',
         'WHO-formula ORS electrolyte sachets for rapid hydration and summer fatigue recovery.',
         'HPB-004', 14000, 16000, 'BDT',
         ARRAY['/images/catalog/products/electrolyte-sachets.jpg','/images/catalog/products/antiseptic-cream.jpg'],
         'box', true, true, 140, true, 4, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'hpb-electrolyte-sachets', 'Electrolyte ORS Sachets | HealthPlus Pharmacy BD', 'Hydrating ORS electrolyte sachets box of 20.', ARRAY['ors','electrolyte','hydration'], v_svc_pharmacy),
        (v_merchant_id, v_cat_2, 'Vitamin D3 + Calcium Softgels (60 Count)',
         'High-absorption bone and immunity support softgels for daily adult wellness.',
         'HPB-005', 65000, 75000, 'BDT',
         ARRAY['/images/catalog/products/vitamin-d3-calcium-softgels.jpg','/images/catalog/products/vitamin-d3.jpg'],
         'bottle', true, true, 85, true, 5, 'active',
         'tiered_amount', v_tier_amt_bdt, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'hpb-vitamin-d3-calcium', 'Vitamin D3 + Calcium Softgels | HealthPlus Pharmacy BD', 'Daily Vitamin D3 and Calcium softgels for bone health.', ARRAY['vitamin d3','calcium','supplements'], v_svc_pharmacy),
        (v_merchant_id, v_cat_2, 'Digital Upper-Arm Blood Pressure Monitor',
         'Clinically accurate automatic BP monitor with large backlit LCD and 90-reading memory.',
         'HPB-006', 320000, 360000, 'BDT',
         ARRAY['/images/catalog/products/bp-monitor.jpg','/images/catalog/products/infrared-forehead-thermometer.jpg'],
         'unit', true, true, 30, true, 6, 'active',
         'single', '[]'::jsonb, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'hpb-digital-bp-monitor', 'Digital BP Monitor | HealthPlus Pharmacy BD', 'Clinically validated upper-arm blood pressure monitor.', ARRAY['bp monitor','blood pressure','medical device'], v_svc_pharmacy),
        (v_merchant_id, v_cat_2, 'Contactless Infrared Forehead Thermometer',
         '1-second fever screening thermometer with colour-coded temperature alert for family care.',
         'HPB-007', 145000, NULL, 'BDT',
         ARRAY['/images/catalog/products/infrared-forehead-thermometer.jpg','/images/catalog/products/bp-monitor.jpg'],
         'unit', true, false, 45, true, 7, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'hpb-infrared-thermometer', 'Infrared Forehead Thermometer | HealthPlus Pharmacy BD', 'Fast contactless forehead thermometer for home care.', ARRAY['thermometer','fever','health device'], v_svc_pharmacy);
    END IF;

    -- =========================================================================
    -- BD STORE 5: TechHub & Lifestyle BD (retail)
    -- =========================================================================
    IF v_bd_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM merchants WHERE slug = 'techhub-lifestyle-bd') THEN
        INSERT INTO users (phone, email, full_name, locale, currency, timezone, role, status, email_verified, phone_verified, country_code, country_id)
        VALUES ('+8801711900105', 'owner.techhub-bd@kazi-partners.bd', 'Shafiqul Alam', 'en', 'BDT', 'Asia/Dhaka', 'merchant', 'active', true, true, 'BD', v_bd_id)
        ON CONFLICT (phone) DO NOTHING;
        SELECT id INTO v_user_id FROM users WHERE phone = '+8801711900105' LIMIT 1;

        INSERT INTO merchants (
            user_id, business_name, slug, business_type, description,
            logo_url, cover_image_url, phone, email,
            location, lat, lng, full_address, city_id, country_id,
            vertical_id, service_id, is_verified, is_featured, status,
            rating_avg, rating_count, prep_time_avg, config
        ) VALUES (
            v_user_id, 'TechHub & Lifestyle BD', 'techhub-lifestyle-bd', 'retail',
            'Authentic Anker chargers, audio gear, smart wearables, and modern home & lifestyle essentials delivered same-day in Dhaka.',
            '/images/merchants/retail-logo.jpg', '/images/merchants/retail-banner.jpg',
            '+8801711900105', 'owner.techhub-bd@kazi-partners.bd',
            ST_SetSRID(ST_MakePoint(90.4193, 23.7806), 4326)::geography, 23.7806, 90.4193,
            'Police Plaza Concord, Gulshan 1, Dhaka 1212, Bangladesh', v_bd_city_id, v_bd_id,
            v_vert_grocery, COALESCE(v_svc_electronics, v_svc_grocery), true, true, 'active',
            4.86, 219, 25, '{"same_day_delivery": true}'::jsonb
        ) RETURNING id INTO v_merchant_id;

        IF COALESCE(v_svc_electronics, v_svc_grocery) IS NOT NULL THEN
            INSERT INTO merchant_services (merchant_id, service_id, is_primary) VALUES (v_merchant_id, COALESCE(v_svc_electronics, v_svc_grocery), true) ON CONFLICT DO NOTHING;
        END IF;

        INSERT INTO product_categories (merchant_id, name, name_bn, sort_order, is_active)
        VALUES (v_merchant_id, 'Fast Charging & Audio', 'চার্জিং ও অডিও', 1, true) RETURNING id INTO v_cat_1;
        INSERT INTO product_categories (merchant_id, name, name_bn, sort_order, is_active)
        VALUES (v_merchant_id, 'Everyday Lifestyle & Gear', 'লাইফস্টাইল ও গ্যাজেট', 2, true) RETURNING id INTO v_cat_2;

        INSERT INTO products (
            merchant_id, category_id, name, description, sku, price, compare_at_price, currency,
            image_urls, unit, is_available, is_featured, stock_quantity, track_stock, sort_order, status,
            discount_mode, discount_tiers, discount_starts_at, discount_ends_at,
            slug, meta_title, meta_description, meta_keywords, service_id
        ) VALUES
        (v_merchant_id, v_cat_1, 'Anker Nano 30W GaN USB-C Charger',
         'Ultra-compact GaN fast charger powering phones, tablets, and MacBook Air with ActiveShield safety.',
         'THB-001', 185000, 210000, 'BDT',
         ARRAY['/images/catalog/products/anker-30w-gan-charger.jpg','/images/catalog/products/anker-powerline-usbc-cable.jpg','/images/catalog/products/anker-powercore-10000.jpg'],
         'unit', true, true, 65, true, 1, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'thb-anker-30w-gan-charger', 'Anker 30W GaN Charger | TechHub & Lifestyle BD', 'Compact Anker 30W GaN fast charger with warranty in BD.', ARRAY['anker','gan charger','usb-c'], COALESCE(v_svc_electronics, v_svc_grocery)),
        (v_merchant_id, v_cat_1, 'Anker PowerCore 10000mAh Power Bank',
         'Pocket-sized high-speed 10000mAh power bank with PowerIQ fast charging.',
         'THB-002', 245000, 275000, 'BDT',
         ARRAY['/images/catalog/products/anker-powercore-10000.jpg','/images/catalog/products/anker-30w-gan-charger.jpg'],
         'unit', true, true, 50, true, 2, 'active',
         'tiered_amount', v_tier_amt_bdt, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'thb-anker-powercore-10000', 'Anker PowerCore 10000 | TechHub & Lifestyle BD', 'Slim 10000mAh Anker PowerCore power bank.', ARRAY['power bank','anker','10000mah'], COALESCE(v_svc_electronics, v_svc_grocery)),
        (v_merchant_id, v_cat_1, 'Anker Soundcore Mini Bluetooth Speaker',
         'Rich 360-degree bass portable Bluetooth speaker with 15-hour continuous playtime.',
         'THB-003', 289000, NULL, 'BDT',
         ARRAY['/images/catalog/products/anker-soundcore-mini-speaker.jpg','/images/catalog/products/apple-airpods-usbc.jpg'],
         'unit', true, true, 40, true, 3, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'thb-soundcore-mini-speaker', 'Anker Soundcore Mini Speaker | TechHub & Lifestyle BD', 'Portable Soundcore Mini Bluetooth speaker.', ARRAY['bluetooth speaker','soundcore','audio'], COALESCE(v_svc_electronics, v_svc_grocery)),
        (v_merchant_id, v_cat_1, 'AMOLED Smart Fitness Tracker Band',
         'Vibrant AMOLED display with 24/7 heart rate, SpO2 tracking, and 14-day battery life.',
         'THB-004', 345000, 390000, 'BDT',
         ARRAY['/images/catalog/products/amoled-fitness-tracker.jpg','/images/catalog/products/magnetic-desk-phone-stand.jpg'],
         'unit', true, true, 35, true, 4, 'active',
         'single', '[]'::jsonb, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'thb-amoled-fitness-tracker', 'AMOLED Fitness Tracker | TechHub & Lifestyle BD', 'Smart AMOLED health and fitness band.', ARRAY['fitness tracker','smartwatch','amoled'], COALESCE(v_svc_electronics, v_svc_grocery)),
        (v_merchant_id, v_cat_2, 'Commuter 16-Inch Laptop Backpack',
         'Water-repellent urban backpack with padded laptop compartment and hidden passport pocket.',
         'THB-005', 295000, 340000, 'BDT',
         ARRAY['/images/catalog/products/commuter-laptop-backpack.jpg','/images/catalog/products/crossbody-everyday-tote-bag.jpg'],
         'pc', true, true, 45, true, 5, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'thb-commuter-laptop-backpack', 'Commuter Laptop Backpack | TechHub & Lifestyle BD', 'Water-resistant 16-inch commuter laptop backpack.', ARRAY['laptop backpack','bag','commuter'], COALESCE(v_svc_electronics, v_svc_grocery)),
        (v_merchant_id, v_cat_2, 'Rechargeable LED Architect Desk Lamp',
         'Stepless dimming eye-care LED desk lamp with USB-C recharge and 3 colour temperatures.',
         'THB-006', 165000, NULL, 'BDT',
         ARRAY['/images/catalog/products/rechargeable-led-desk-lamp.jpg','/images/catalog/products/magnetic-desk-phone-stand.jpg'],
         'unit', true, false, 55, true, 6, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'thb-led-desk-lamp', 'Rechargeable LED Desk Lamp | TechHub & Lifestyle BD', 'Minimalist rechargeable LED study and desk lamp.', ARRAY['desk lamp','led','study'], COALESCE(v_svc_electronics, v_svc_grocery)),
        (v_merchant_id, v_cat_2, 'Insulated Stainless Travel Tumbler 900ml',
         'Double-wall vacuum insulated tumbler keeping drinks icy cold for 24h or piping hot for 12h.',
         'THB-007', 125000, 145000, 'BDT',
         ARRAY['/images/catalog/products/stainless-steel-travel-tumbler.jpg','/images/catalog/products/steel-flask.jpg'],
         'pc', true, false, 70, true, 7, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'thb-stainless-travel-tumbler', 'Stainless Travel Tumbler | TechHub & Lifestyle BD', 'Double-wall insulated stainless steel travel tumbler.', ARRAY['tumbler','flask','lifestyle'], COALESCE(v_svc_electronics, v_svc_grocery));
    END IF;

    -- =========================================================================
    -- GB STORE 1: Dishoom Street Kitchen (restaurant)
    -- =========================================================================
    IF v_gb_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM merchants WHERE slug = 'dishoom-street-kitchen') THEN
        INSERT INTO users (phone, email, full_name, locale, currency, timezone, role, status, email_verified, phone_verified, country_code, country_id)
        VALUES ('+447700900201', 'owner.dishoom-kitchen@kazi-partners.co.uk', 'Aarav Patel', 'en', 'GBP', 'Europe/London', 'merchant', 'active', true, true, 'GB', v_gb_id)
        ON CONFLICT (phone) DO NOTHING;
        SELECT id INTO v_user_id FROM users WHERE phone = '+447700900201' LIMIT 1;

        INSERT INTO merchants (
            user_id, business_name, slug, business_type, description,
            logo_url, cover_image_url, phone, email,
            location, lat, lng, full_address, city_id, country_id,
            vertical_id, service_id, is_verified, is_featured, status,
            rating_avg, rating_count, prep_time_avg, config
        ) VALUES (
            v_user_id, 'Dishoom Street Kitchen', 'dishoom-street-kitchen', 'restaurant',
            'Covent Garden Bombay-inspired street plates, slow-simmered biryanis, charcoal grills, and tandoor breads.',
            '/images/merchants/restaurant-logo.jpg', '/images/merchants/restaurant-banner.jpg',
            '+447700900201', 'owner.dishoom-kitchen@kazi-partners.co.uk',
            ST_SetSRID(ST_MakePoint(-0.1269, 51.5128), 4326)::geography, 51.5128, -0.1269,
            '12 Upper St Martin''s Lane, Covent Garden, London WC2H 9FB, UK', v_gb_city_id, v_gb_id,
            v_vert_food, v_svc_restaurant, true, true, 'active',
            4.89, 640, 26, '{"dine_in_enabled": true, "table_booking": true}'::jsonb
        ) RETURNING id INTO v_merchant_id;

        IF v_svc_restaurant IS NOT NULL THEN
            INSERT INTO merchant_services (merchant_id, service_id, is_primary) VALUES (v_merchant_id, v_svc_restaurant, true) ON CONFLICT DO NOTHING;
        END IF;

        INSERT INTO product_categories (merchant_id, name, sort_order, is_active)
        VALUES (v_merchant_id, 'Signature Biryanis & Curries', 1, true) RETURNING id INTO v_cat_1;
        INSERT INTO product_categories (merchant_id, name, sort_order, is_active)
        VALUES (v_merchant_id, 'Charcoal Grills & Street Plates', 2, true) RETURNING id INTO v_cat_2;

        INSERT INTO products (
            merchant_id, category_id, name, description, sku, price, compare_at_price, currency,
            image_urls, unit, is_available, is_featured, prep_time_min, sort_order, status,
            discount_mode, discount_tiers, discount_starts_at, discount_ends_at,
            slug, meta_title, meta_description, meta_keywords, service_id
        ) VALUES
        (v_merchant_id, v_cat_1, 'Ruby Chicken Tikka Masala & Garlic Naan',
         'Silky spiced makhani sauce with char-grilled chicken thighs and freshly blistered garlic naan.',
         'DSK-001', 1495, 1695, 'GBP',
         ARRAY['/images/catalog/products/chicken-tikka-masala-naan.jpg','/images/catalog/products/mixed-charcoal-grill-platter.jpg','/images/catalog/products/chicken-dum-biryani.jpg'],
         'plate', true, true, 22, 1, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'dsk-chicken-tikka-masala', 'Chicken Tikka Masala & Naan | Dishoom Street Kitchen', 'Signature London Chicken Tikka Masala with garlic naan.', ARRAY['tikka masala','indian food london','naan'], v_svc_restaurant),
        (v_merchant_id, v_cat_1, 'Awadhi Chicken Dum Biryani',
         'Fragrant aged basmati rice steamed under pastry crust with saffron, caramelised onions, and raita.',
         'DSK-002', 1395, NULL, 'GBP',
         ARRAY['/images/catalog/products/chicken-dum-biryani.jpg','/images/catalog/products/old-dhaka-mutton-kacchi-biryani.jpg'],
         'bowl', true, true, 24, 2, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'dsk-chicken-dum-biryani', 'Awadhi Chicken Dum Biryani | Dishoom Street Kitchen', 'Aromatic saffron chicken dum biryani in Covent Garden.', ARRAY['chicken biryani','london','indian'], v_svc_restaurant),
        (v_merchant_id, v_cat_1, 'Royal Lamb Kacchi Biryani',
         'Slow-braised British lamb shoulder layered with fragrant basmati, whole spices, and crispy shallots.',
         'DSK-003', 1650, 1850, 'GBP',
         ARRAY['/images/catalog/products/old-dhaka-mutton-kacchi-biryani.jpg','/images/catalog/products/chicken-dum-biryani.jpg'],
         'bowl', true, true, 26, 3, 'active',
         'tiered_amount', v_tier_amt_gbp, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'dsk-royal-lamb-biryani', 'Royal Lamb Kacchi Biryani | Dishoom Street Kitchen', 'Slow-cooked British lamb kacchi biryani delivered hot.', ARRAY['lamb biryani','kacchi','london'], v_svc_restaurant),
        (v_merchant_id, v_cat_2, 'Covent Garden Charcoal Grill Feast',
         'Sharing platter of lamb seekh, chicken malai tikka, charred peppers, and tamarind dip.',
         'DSK-004', 2495, 2850, 'GBP',
         ARRAY['/images/catalog/products/mixed-charcoal-grill-platter.jpg','/images/catalog/products/chicken-tikka-masala-naan.jpg','/images/catalog/products/old-dhaka-mutton-kacchi-biryani.jpg'],
         'platter', true, true, 28, 4, 'active',
         'tiered_amount', v_tier_amt_gbp, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'dsk-charcoal-grill-feast', 'Charcoal Grill Feast | Dishoom Street Kitchen', 'Sharing charcoal grill platter in Central London.', ARRAY['charcoal grill','kebab platter','london'], v_svc_restaurant),
        (v_merchant_id, v_cat_2, 'Spiced Beef Tehari Bowl',
         'Fragrant short-grain spiced rice with slow-cooked beef brisket and green chilli chutney.',
         'DSK-005', 1295, NULL, 'GBP',
         ARRAY['/images/catalog/products/classic-beef-tehari.jpg','/images/catalog/products/chicken-dum-biryani.jpg'],
         'bowl', true, false, 20, 5, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'dsk-spiced-beef-tehari', 'Spiced Beef Tehari | Dishoom Street Kitchen', 'Warming spiced beef tehari rice bowl.', ARRAY['beef tehari','rice bowl','london'], v_svc_restaurant),
        (v_merchant_id, v_cat_2, 'Indo-Chinese Wok Chicken Chow Mein',
         'Bombay street-style wok noodles tossed with smoky soy, spring onion, and crispy chicken.',
         'DSK-006', 1195, NULL, 'GBP',
         ARRAY['/images/catalog/products/wok-tossed-chicken-chow-mein.jpg','/images/catalog/products/mixed-charcoal-grill-platter.jpg'],
         'bowl', true, false, 18, 6, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'dsk-wok-chicken-chow-mein', 'Wok Chicken Chow Mein | Dishoom Street Kitchen', 'Smoky Indo-Chinese wok-tossed chicken chow mein.', ARRAY['chow mein','indo chinese','noodles'], v_svc_restaurant),
        (v_merchant_id, v_cat_2, 'House Iced Spiced Caramel Latte',
         'Chilled espresso shaken with cardamom caramel and velvety oat or dairy milk.',
         'DSK-007', 495, NULL, 'GBP',
         ARRAY['/images/catalog/products/iced-caramel-latte.jpg','/images/catalog/products/cold-brew-can.jpg'],
         'cup', true, false, 8, 7, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'dsk-iced-spiced-latte', 'Iced Spiced Caramel Latte | Dishoom Street Kitchen', 'Chilled cardamom caramel espresso latte.', ARRAY['iced latte','spiced coffee','london'], v_svc_restaurant);
    END IF;

    -- =========================================================================
    -- GB STORE 2: Soho Smash & Grill (restaurant)
    -- =========================================================================
    IF v_gb_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM merchants WHERE slug = 'soho-smash-grill') THEN
        INSERT INTO users (phone, email, full_name, locale, currency, timezone, role, status, email_verified, phone_verified, country_code, country_id)
        VALUES ('+447700900202', 'owner.soho-smash@kazi-partners.co.uk', 'Oliver Bennett', 'en', 'GBP', 'Europe/London', 'merchant', 'active', true, true, 'GB', v_gb_id)
        ON CONFLICT (phone) DO NOTHING;
        SELECT id INTO v_user_id FROM users WHERE phone = '+447700900202' LIMIT 1;

        INSERT INTO merchants (
            user_id, business_name, slug, business_type, description,
            logo_url, cover_image_url, phone, email,
            location, lat, lng, full_address, city_id, country_id,
            vertical_id, service_id, is_verified, is_featured, status,
            rating_avg, rating_count, prep_time_avg, config
        ) VALUES (
            v_user_id, 'Soho Smash & Grill', 'soho-smash-grill', 'restaurant',
            'Dry-aged double smash burgers, Nashville crispy chicken, and hand-stretched sourdough pizzas in the heart of Soho.',
            '/images/merchants/cloud-kitchen-logo.jpg', '/images/merchants/cloud-kitchen-banner.jpg',
            '+447700900202', 'owner.soho-smash@kazi-partners.co.uk',
            ST_SetSRID(ST_MakePoint(-0.1365, 51.5136), 4326)::geography, 51.5136, -0.1365,
            '48 Old Compton Street, Soho, London W1D 4UA, UK', v_gb_city_id, v_gb_id,
            v_vert_food, v_svc_restaurant, true, true, 'active',
            4.84, 518, 20, '{"dine_in_enabled": true, "table_booking": true}'::jsonb
        ) RETURNING id INTO v_merchant_id;

        IF v_svc_restaurant IS NOT NULL THEN
            INSERT INTO merchant_services (merchant_id, service_id, is_primary) VALUES (v_merchant_id, v_svc_restaurant, true) ON CONFLICT DO NOTHING;
        END IF;

        INSERT INTO product_categories (merchant_id, name, sort_order, is_active)
        VALUES (v_merchant_id, 'Smash Burgers', 1, true) RETURNING id INTO v_cat_1;
        INSERT INTO product_categories (merchant_id, name, sort_order, is_active)
        VALUES (v_merchant_id, 'Sourdough Pizzas & Grill', 2, true) RETURNING id INTO v_cat_2;

        INSERT INTO products (
            merchant_id, category_id, name, description, sku, price, compare_at_price, currency,
            image_urls, unit, is_available, is_featured, prep_time_min, sort_order, status,
            discount_mode, discount_tiers, discount_starts_at, discount_ends_at,
            slug, meta_title, meta_description, meta_keywords, service_id
        ) VALUES
        (v_merchant_id, v_cat_1, 'Double Smash Aged Beef Burger',
         'Two lacy-edged Hereford beef patties, double American cheese, house pickles, and Soho burger sauce on potato bun.',
         'SSG-001', 1299, 1499, 'GBP',
         ARRAY['/images/catalog/products/double-smash-beef-burger.jpg','/images/catalog/products/crispy-nashville-chicken-burger.jpg'],
         'burger', true, true, 16, 1, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'ssg-double-smash-beef', 'Double Smash Beef Burger | Soho Smash & Grill', 'Dry-aged double smash burger delivered hot in Soho.', ARRAY['smash burger','soho','beef burger'], v_svc_restaurant),
        (v_merchant_id, v_cat_1, 'Crispy Nashville Hot Chicken Burger',
         'Buttermilk-brined free-range chicken dipped in cayenne glaze with dill pickles and ranch slaw.',
         'SSG-002', 1199, 1349, 'GBP',
         ARRAY['/images/catalog/products/crispy-nashville-chicken-burger.jpg','/images/catalog/products/double-smash-beef-burger.jpg'],
         'burger', true, true, 16, 2, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'ssg-nashville-chicken-burger', 'Crispy Nashville Chicken Burger | Soho Smash & Grill', 'Spicy Nashville hot chicken burger in Soho London.', ARRAY['nashville chicken','chicken burger','soho'], v_svc_restaurant),
        (v_merchant_id, v_cat_2, 'Soho BBQ Chicken & Pepperoni Pizza',
         '48-hour fermented sourdough base with smoked BBQ glaze, charred chicken, and crispy pepperoni cups.',
         'SSG-003', 1550, 1750, 'GBP',
         ARRAY['/images/catalog/products/bbq-chicken-pepperoni-pizza.jpg','/images/catalog/products/classic-margherita-pizza.jpg'],
         '12-inch', true, true, 20, 3, 'active',
         'tiered_amount', v_tier_amt_gbp, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'ssg-bbq-pepperoni-pizza', 'BBQ Chicken & Pepperoni Pizza | Soho Smash & Grill', 'Sourdough BBQ chicken and pepperoni pizza in Soho.', ARRAY['pizza','pepperoni','soho'], v_svc_restaurant),
        (v_merchant_id, v_cat_2, 'Neapolitan Margherita Sourdough Pizza',
         'Blistered wood-fired crust with San Marzano tomatoes, fior di latte, extra-virgin olive oil, and basil.',
         'SSG-004', 1295, NULL, 'GBP',
         ARRAY['/images/catalog/products/classic-margherita-pizza.jpg','/images/catalog/products/bbq-chicken-pepperoni-pizza.jpg'],
         '12-inch', true, false, 18, 4, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'ssg-margherita-pizza', 'Margherita Sourdough Pizza | Soho Smash & Grill', 'Classic Neapolitan Margherita sourdough pizza.', ARRAY['margherita','sourdough pizza','london'], v_svc_restaurant),
        (v_merchant_id, v_cat_2, 'Smokehouse Charcoal Grill Sharing Box',
         'Flame-grilled skewers, marinated chicken wings, and house dipping sauces built for two.',
         'SSG-005', 2250, NULL, 'GBP',
         ARRAY['/images/catalog/products/mixed-charcoal-grill-platter.jpg','/images/catalog/products/double-smash-beef-burger.jpg'],
         'box', true, false, 24, 5, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'ssg-charcoal-grill-box', 'Smokehouse Grill Box | Soho Smash & Grill', 'Flame-grilled smokehouse sharing box in Soho.', ARRAY['grill box','bbq','soho'], v_svc_restaurant),
        (v_merchant_id, v_cat_2, 'Chilled Nitro Cold Brew Can',
         'Velvety nitrogen-infused single-origin cold brew coffee to pair with your burger.',
         'SSG-006', 395, NULL, 'GBP',
         ARRAY['/images/catalog/products/cold-brew-can.jpg','/images/catalog/products/iced-caramel-latte.jpg'],
         'can', true, false, 5, 6, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'ssg-cold-brew-can', 'Nitro Cold Brew Can | Soho Smash & Grill', 'Chilled single-origin cold brew can.', ARRAY['cold brew','drink','soho'], v_svc_restaurant);
    END IF;

    -- =========================================================================
    -- GB STORE 3: Camden Coffee & Bakes (restaurant)
    -- =========================================================================
    IF v_gb_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM merchants WHERE slug = 'camden-coffee-bakes') THEN
        INSERT INTO users (phone, email, full_name, locale, currency, timezone, role, status, email_verified, phone_verified, country_code, country_id)
        VALUES ('+447700900203', 'owner.camden-coffee@kazi-partners.co.uk', 'Hannah Clarke', 'en', 'GBP', 'Europe/London', 'merchant', 'active', true, true, 'GB', v_gb_id)
        ON CONFLICT (phone) DO NOTHING;
        SELECT id INTO v_user_id FROM users WHERE phone = '+447700900203' LIMIT 1;

        INSERT INTO merchants (
            user_id, business_name, slug, business_type, description,
            logo_url, cover_image_url, phone, email,
            location, lat, lng, full_address, city_id, country_id,
            vertical_id, service_id, is_verified, is_featured, status,
            rating_avg, rating_count, prep_time_avg, config
        ) VALUES (
            v_user_id, 'Camden Coffee & Bakes', 'camden-coffee-bakes', 'restaurant',
            'Small-batch London roastery serving iced lattes, cold brew cans, sourdough club sandwiches, and artisan bakes.',
            '/images/merchants/bakery-logo.jpg', '/images/merchants/bakery-banner.jpg',
            '+447700900203', 'owner.camden-coffee@kazi-partners.co.uk',
            ST_SetSRID(ST_MakePoint(-0.1426, 51.5390), 4326)::geography, 51.5390, -0.1426,
            '82 Camden High Street, Camden Town, London NW1 0LT, UK', v_gb_city_id, v_gb_id,
            v_vert_food, v_svc_restaurant, true, true, 'active',
            4.87, 394, 15, '{"dine_in_enabled": true, "table_booking": true}'::jsonb
        ) RETURNING id INTO v_merchant_id;

        IF v_svc_restaurant IS NOT NULL THEN
            INSERT INTO merchant_services (merchant_id, service_id, is_primary) VALUES (v_merchant_id, v_svc_restaurant, true) ON CONFLICT DO NOTHING;
        END IF;

        INSERT INTO product_categories (merchant_id, name, sort_order, is_active)
        VALUES (v_merchant_id, 'Roastery Coffee & Cold Brew', 1, true) RETURNING id INTO v_cat_1;
        INSERT INTO product_categories (merchant_id, name, sort_order, is_active)
        VALUES (v_merchant_id, 'Sourdough Sandwiches & Snacks', 2, true) RETURNING id INTO v_cat_2;

        INSERT INTO products (
            merchant_id, category_id, name, description, sku, price, compare_at_price, currency,
            image_urls, unit, is_available, is_featured, prep_time_min, sort_order, status,
            discount_mode, discount_tiers, discount_starts_at, discount_ends_at,
            slug, meta_title, meta_description, meta_keywords, service_id
        ) VALUES
        (v_merchant_id, v_cat_1, 'Salted Caramel Iced Oat Latte',
         'House-roasted Camden espresso over barista oat milk and artisanal sea-salted caramel.',
         'CCB-001', 465, 525, 'GBP',
         ARRAY['/images/catalog/products/iced-caramel-latte.jpg','/images/catalog/products/cold-brew-can.jpg'],
         'cup', true, true, 8, 1, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'ccb-salted-caramel-latte', 'Salted Caramel Iced Latte | Camden Coffee & Bakes', 'Small-batch Camden salted caramel iced oat latte.', ARRAY['iced latte','camden coffee','oat latte'], v_svc_restaurant),
        (v_merchant_id, v_cat_1, 'Camden Single-Origin Cold Brew Can',
         'Crisp Ethiopian single-origin cold brew with notes of dark chocolate and bergamot.',
         'CCB-002', 395, NULL, 'GBP',
         ARRAY['/images/catalog/products/cold-brew-can.jpg','/images/catalog/products/iced-caramel-latte.jpg'],
         'can', true, true, 5, 2, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'ccb-cold-brew-can', 'Single-Origin Cold Brew | Camden Coffee & Bakes', 'Chilled Ethiopian single-origin cold brew coffee.', ARRAY['cold brew','specialty coffee','camden'], v_svc_restaurant),
        (v_merchant_id, v_cat_2, 'Avocado & Free-Range Chicken Club',
         'Toasted country sourdough layered with roast chicken, smashed avocado, vine tomato, and lemon mayo.',
         'CCB-003', 995, 1125, 'GBP',
         ARRAY['/images/catalog/products/chicken-avocado-club-sandwich.jpg','/images/catalog/products/club-sandwich.jpg'],
         'sandwich', true, true, 12, 3, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'ccb-avocado-chicken-club', 'Avocado Chicken Club | Camden Coffee & Bakes', 'Artisan sourdough chicken and avocado club sandwich.', ARRAY['avocado club','sourdough sandwich','camden'], v_svc_restaurant),
        (v_merchant_id, v_cat_2, 'Classic Camden Triple-Decker Club',
         'Triple-toasted bakery bloomer with smoked chicken, mature cheddar, egg, and crisp baby gem.',
         'CCB-004', 895, NULL, 'GBP',
         ARRAY['/images/catalog/products/club-sandwich.jpg','/images/catalog/products/chicken-avocado-club-sandwich.jpg'],
         'sandwich', true, false, 12, 4, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'ccb-triple-decker-club', 'Triple-Decker Club Sandwich | Camden Coffee & Bakes', 'Classic London triple-decker club sandwich.', ARRAY['club sandwich','bakery','london'], v_svc_restaurant),
        (v_merchant_id, v_cat_2, 'Roasted Sea-Salt Almond Snack Pack',
         'Lightly roasted California almonds dusted with Cornish sea salt for clean afternoon energy.',
         'CCB-005', 345, NULL, 'GBP',
         ARRAY['/images/catalog/products/almond-snack.jpg','/images/catalog/products/cold-brew-can.jpg'],
         'pack', true, false, 5, 5, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'ccb-sea-salt-almonds', 'Roasted Almond Snack | Camden Coffee & Bakes', 'Healthy sea-salt roasted almonds pack.', ARRAY['almonds','healthy snack','bakery'], v_svc_restaurant),
        (v_merchant_id, v_cat_2, 'Artisan Margherita Flatbread Pizza',
         'Stone-baked flatbread topped with organic tomato passata, mozzarella, and fresh garden basil.',
         'CCB-006', 1095, 1250, 'GBP',
         ARRAY['/images/catalog/products/classic-margherita-pizza.jpg','/images/catalog/products/chicken-avocado-club-sandwich.jpg'],
         'flatbread', true, true, 15, 6, 'active',
         'single', '[]'::jsonb, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'ccb-margherita-flatbread', 'Margherita Flatbread | Camden Coffee & Bakes', 'Stone-baked mozzarella and basil flatbread.', ARRAY['flatbread','margherita','camden'], v_svc_restaurant);
    END IF;

    -- =========================================================================
    -- GB STORE 4: London Fresh Mart (grocery_mart)
    -- =========================================================================
    IF v_gb_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM merchants WHERE slug = 'london-fresh-mart') THEN
        INSERT INTO users (phone, email, full_name, locale, currency, timezone, role, status, email_verified, phone_verified, country_code, country_id)
        VALUES ('+447700900204', 'owner.london-fresh@kazi-partners.co.uk', 'James Whitfield', 'en', 'GBP', 'Europe/London', 'merchant', 'active', true, true, 'GB', v_gb_id)
        ON CONFLICT (phone) DO NOTHING;
        SELECT id INTO v_user_id FROM users WHERE phone = '+447700900204' LIMIT 1;

        INSERT INTO merchants (
            user_id, business_name, slug, business_type, description,
            logo_url, cover_image_url, phone, email,
            location, lat, lng, full_address, city_id, country_id,
            vertical_id, service_id, is_verified, is_featured, status,
            rating_avg, rating_count, prep_time_avg, config
        ) VALUES (
            v_user_id, 'London Fresh Mart', 'london-fresh-mart', 'grocery_mart',
            'Rapid Central London grocery delivery for pantry staples, British dairy, coffee, snacks, and household essentials.',
            '/images/merchants/grocery-logo.jpg', '/images/merchants/grocery-banner.jpg',
            '+447700900204', 'owner.london-fresh@kazi-partners.co.uk',
            ST_SetSRID(ST_MakePoint(-0.1357, 51.5095), 4326)::geography, 51.5095, -0.1357,
            '24 Piccadilly Circus, London W1J 9HP, UK', v_gb_city_id, v_gb_id,
            v_vert_grocery, v_svc_grocery, true, true, 'active',
            4.83, 472, 15, '{"express_delivery": true}'::jsonb
        ) RETURNING id INTO v_merchant_id;

        IF v_svc_grocery IS NOT NULL THEN
            INSERT INTO merchant_services (merchant_id, service_id, is_primary) VALUES (v_merchant_id, v_svc_grocery, true) ON CONFLICT DO NOTHING;
        END IF;

        INSERT INTO product_categories (merchant_id, name, sort_order, is_active)
        VALUES (v_merchant_id, 'British Pantry & Beverages', 1, true) RETURNING id INTO v_cat_1;
        INSERT INTO product_categories (merchant_id, name, sort_order, is_active)
        VALUES (v_merchant_id, 'Everyday Household & Kitchen', 2, true) RETURNING id INTO v_cat_2;

        INSERT INTO products (
            merchant_id, category_id, name, description, sku, price, compare_at_price, currency,
            image_urls, unit, is_available, is_featured, stock_quantity, track_stock, sort_order, status,
            discount_mode, discount_tiers, discount_starts_at, discount_ends_at,
            slug, meta_title, meta_description, meta_keywords, service_id
        ) VALUES
        (v_merchant_id, v_cat_1, 'Heinz Baked Beanz in Tomato Sauce 415g',
         'Iconic rich tomato sauce baked beans, high in fibre and a British pantry essential.',
         'LFM-001', 145, 165, 'GBP',
         ARRAY['/images/catalog/products/heinz-baked-beanz-415g.jpg','/images/catalog/products/fresh-red-lentils-1kg.jpg'],
         'tin', true, true, 200, true, 1, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'lfm-heinz-baked-beanz', 'Heinz Baked Beanz 415g | London Fresh Mart', 'Classic Heinz Baked Beanz 415g delivered in London.', ARRAY['heinz beanz','baked beans','uk grocery'], v_svc_grocery),
        (v_merchant_id, v_cat_1, 'Nescafe Classic Instant Coffee 100g',
         'Medium-dark roasted Arabica and Robusta coffee granules for rich morning aroma.',
         'LFM-002', 495, 550, 'GBP',
         ARRAY['/images/catalog/products/nescafe-classic-coffee-100g.jpg','/images/catalog/products/ispahani-mirzapore-tea-400g.jpg'],
         'jar', true, true, 110, true, 2, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'lfm-nescafe-classic-100g', 'Nescafe Classic 100g | London Fresh Mart', 'Rich Nescafe Classic instant coffee 100g jar.', ARRAY['nescafe','coffee','london grocery'], v_svc_grocery),
        (v_merchant_id, v_cat_1, 'Organic Red Split Lentils 1kg',
         'Wholesome quick-cooking red lentils packed with plant protein for soups and curries.',
         'LFM-003', 325, NULL, 'GBP',
         ARRAY['/images/catalog/products/fresh-red-lentils-1kg.jpg','/images/catalog/products/pran-chinigura-rice-1kg.jpg'],
         'bag', true, false, 95, true, 3, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'lfm-organic-red-lentils', 'Organic Red Lentils 1kg | London Fresh Mart', 'High-protein organic red split lentils 1kg.', ARRAY['red lentils','organic','pantry'], v_svc_grocery),
        (v_merchant_id, v_cat_1, 'Roasted Almond & Trail Snack 250g',
         'Crunchy roasted almonds sealed for desk snacking and on-the-go nutrition.',
         'LFM-004', 425, NULL, 'GBP',
         ARRAY['/images/catalog/products/almond-snack.jpg','/images/catalog/products/heinz-baked-beanz-415g.jpg'],
         'pack', true, true, 130, true, 4, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'lfm-roasted-almond-snack', 'Roasted Almond Snack | London Fresh Mart', 'Crunchy roasted almonds delivered fast.', ARRAY['almonds','nuts','snacks'], v_svc_grocery),
        (v_merchant_id, v_cat_2, 'Antibacterial Surface Disinfectant Wipes (80 Pack)',
         'Kills 99.9% of household bacteria with fresh citrus scent for kitchen and bath surfaces.',
         'LFM-005', 295, 345, 'GBP',
         ARRAY['/images/catalog/products/disinfectant-wipes.jpg','/images/catalog/products/unilever-dishwash-liquid-500ml.jpg'],
         'pack', true, false, 140, true, 5, 'active',
         'single', '[]'::jsonb, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'lfm-disinfectant-wipes', 'Disinfectant Wipes 80 Pack | London Fresh Mart', 'Antibacterial household cleaning wipes.', ARRAY['wipes','disinfectant','cleaning'], v_svc_grocery),
        (v_merchant_id, v_cat_2, 'Borosilicate Glass Meal Prep Containers (Set of 4)',
         'Oven-safe, leak-proof borosilicate glass containers with snap-lock silicone lids.',
         'LFM-006', 1899, 2299, 'GBP',
         ARRAY['/images/catalog/products/borosilicate-glass-containers.jpg','/images/catalog/products/nonstick-forged-frying-pan.jpg'],
         'set', true, true, 45, true, 6, 'active',
         'tiered_amount', v_tier_amt_gbp, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'lfm-glass-containers', 'Glass Meal Prep Containers | London Fresh Mart', 'Leak-proof borosilicate glass food containers.', ARRAY['glass containers','meal prep','kitchen'], v_svc_grocery),
        (v_merchant_id, v_cat_2, 'Heavy-Duty Insulated Grocery Tote Bag',
         'Thermal-lined reusable tote bag keeping frozen and chilled groceries fresh.',
         'LFM-007', 699, NULL, 'GBP',
         ARRAY['/images/catalog/products/insulated-grocery-tote-bag.jpg','/images/catalog/products/borosilicate-glass-containers.jpg'],
         'bag', true, false, 80, true, 7, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'lfm-insulated-tote-bag', 'Insulated Grocery Tote | London Fresh Mart', 'Reusable thermal insulated grocery tote bag.', ARRAY['tote bag','insulated','grocery'], v_svc_grocery);
    END IF;

    -- =========================================================================
    -- GB STORE 5: Mayfair Care Pharmacy (pharmacy)
    -- =========================================================================
    IF v_gb_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM merchants WHERE slug = 'mayfair-care-pharmacy') THEN
        INSERT INTO users (phone, email, full_name, locale, currency, timezone, role, status, email_verified, phone_verified, country_code, country_id)
        VALUES ('+447700900205', 'owner.mayfair-pharmacy@kazi-partners.co.uk', 'Dr. Emily Carter', 'en', 'GBP', 'Europe/London', 'merchant', 'active', true, true, 'GB', v_gb_id)
        ON CONFLICT (phone) DO NOTHING;
        SELECT id INTO v_user_id FROM users WHERE phone = '+447700900205' LIMIT 1;

        INSERT INTO merchants (
            user_id, business_name, slug, business_type, description,
            logo_url, cover_image_url, phone, email,
            location, lat, lng, full_address, city_id, country_id,
            vertical_id, service_id, is_verified, is_featured, status,
            rating_avg, rating_count, prep_time_avg, config
        ) VALUES (
            v_user_id, 'Mayfair Care Pharmacy', 'mayfair-care-pharmacy', 'pharmacy',
            'GPhC-registered Mayfair pharmacy delivering trusted UK pain relief, skincare, vitamins, and clinical health devices.',
            '/images/merchants/pharmacy-logo.jpg', '/images/merchants/pharmacy-banner.jpg',
            '+447700900205', 'owner.mayfair-pharmacy@kazi-partners.co.uk',
            ST_SetSRID(ST_MakePoint(-0.1477, 51.5099), 4326)::geography, 51.5099, -0.1477,
            '31 Mount Street, Mayfair, London W1K 2RN, UK', v_gb_city_id, v_gb_id,
            v_vert_pharmacy, v_svc_pharmacy, true, true, 'active',
            4.93, 298, 15, '{"licensed_pharmacy": true}'::jsonb
        ) RETURNING id INTO v_merchant_id;

        IF v_svc_pharmacy IS NOT NULL THEN
            INSERT INTO merchant_services (merchant_id, service_id, is_primary) VALUES (v_merchant_id, v_svc_pharmacy, true) ON CONFLICT DO NOTHING;
        END IF;

        INSERT INTO product_categories (merchant_id, name, sort_order, is_active)
        VALUES (v_merchant_id, 'UK Pain Relief & First Aid', 1, true) RETURNING id INTO v_cat_1;
        INSERT INTO product_categories (merchant_id, name, sort_order, is_active)
        VALUES (v_merchant_id, 'Vitamins, Skincare & Diagnostics', 2, true) RETURNING id INTO v_cat_2;

        INSERT INTO products (
            merchant_id, category_id, name, description, sku, price, compare_at_price, currency,
            image_urls, unit, is_available, is_featured, stock_quantity, track_stock, sort_order, status,
            discount_mode, discount_tiers, discount_starts_at, discount_ends_at,
            slug, meta_title, meta_description, meta_keywords, service_id
        ) VALUES
        (v_merchant_id, v_cat_1, 'Nurofen Express 200mg Liquid Capsules (16 Pack)',
         'Fast-absorbing ibuprofen sodium liquid capsules targeting headaches, backache, and muscular pain.',
         'MCP-001', 495, 560, 'GBP',
         ARRAY['/images/catalog/products/nurofen-express-200mg.jpg','/images/catalog/products/paracetamol-500.jpg'],
         'box', true, true, 180, true, 1, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'mcp-nurofen-express-200mg', 'Nurofen Express 200mg | Mayfair Care Pharmacy', 'Fast-acting Nurofen Express 200mg liquid capsules.', ARRAY['nurofen','ibuprofen','uk pharmacy'], v_svc_pharmacy),
        (v_merchant_id, v_cat_1, 'Paracetamol 500mg Caplets (16 Pack)',
         'Everyday trusted UK pain and fever relief caplets suitable for adults and children over 12.',
         'MCP-002', 195, NULL, 'GBP',
         ARRAY['/images/catalog/products/paracetamol-500.jpg','/images/catalog/products/nurofen-express-200mg.jpg'],
         'box', true, true, 250, true, 2, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'mcp-paracetamol-500mg', 'Paracetamol 500mg Caplets | Mayfair Care Pharmacy', 'Essential Paracetamol 500mg caplets delivered fast.', ARRAY['paracetamol','pain relief','mayfair'], v_svc_pharmacy),
        (v_merchant_id, v_cat_1, 'Soothing Antiseptic Healing Cream 50g',
         'Gentle antibacterial cream protecting minor cuts, grazes, and skin irritation.',
         'MCP-003', 395, NULL, 'GBP',
         ARRAY['/images/catalog/products/antiseptic-cream.jpg','/images/catalog/products/ice-heat-pack.jpg'],
         'tube', true, false, 110, true, 3, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'mcp-antiseptic-cream', 'Antiseptic Healing Cream | Mayfair Care Pharmacy', 'Protective antiseptic cream for minor cuts and grazes.', ARRAY['antiseptic','first aid','cream'], v_svc_pharmacy),
        (v_merchant_id, v_cat_1, 'Reusable Hot & Cold Gel Therapy Pack',
         'Dual-action microwaveable or freezable compress for sports sprains and muscle recovery.',
         'MCP-004', 895, 1050, 'GBP',
         ARRAY['/images/catalog/products/ice-heat-pack.jpg','/images/catalog/products/antiseptic-cream.jpg'],
         'pack', true, false, 70, true, 4, 'active',
         'single', '[]'::jsonb, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'mcp-ice-heat-pack', 'Hot & Cold Gel Pack | Mayfair Care Pharmacy', 'Reusable thermal gel pack for muscle and joint relief.', ARRAY['ice pack','heat therapy','recovery'], v_svc_pharmacy),
        (v_merchant_id, v_cat_2, 'Vitamin C 15% Brightening Facial Serum 30ml',
         'Dermatologist-tested antioxidant serum with hyaluronic acid for radiant, even-toned skin.',
         'MCP-005', 1850, 2200, 'GBP',
         ARRAY['/images/catalog/products/vitamin-c-facial-serum.jpg','/images/catalog/products/vitamin-d3.jpg'],
         'bottle', true, true, 65, true, 5, 'active',
         'tiered_amount', v_tier_amt_gbp, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'mcp-vitamin-c-serum', 'Vitamin C Facial Serum | Mayfair Care Pharmacy', 'Brightening 15% Vitamin C antioxidant serum.', ARRAY['vitamin c','skincare','serum'], v_svc_pharmacy),
        (v_merchant_id, v_cat_2, 'High-Strength Vitamin D3 1000 IU (90 Tablets)',
         'Essential UK winter sunshine vitamin supporting immune function and healthy bones.',
         'MCP-006', 995, NULL, 'GBP',
         ARRAY['/images/catalog/products/vitamin-d3.jpg','/images/catalog/products/vitamin-d3-calcium-softgels.jpg'],
         'bottle', true, true, 120, true, 6, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'mcp-vitamin-d3-1000iu', 'Vitamin D3 1000 IU | Mayfair Care Pharmacy', 'Daily high-strength Vitamin D3 tablets.', ARRAY['vitamin d3','immunity','supplements'], v_svc_pharmacy),
        (v_merchant_id, v_cat_2, 'Clinical Digital Blood Pressure Monitor',
         'NHS-grade upper-arm digital BP monitor with irregular heartbeat detection.',
         'MCP-007', 3499, 3999, 'GBP',
         ARRAY['/images/catalog/products/bp-monitor.jpg','/images/catalog/products/infrared-forehead-thermometer.jpg'],
         'unit', true, true, 25, true, 7, 'active',
         'single', '[]'::jsonb, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'mcp-clinical-bp-monitor', 'Clinical BP Monitor | Mayfair Care Pharmacy', 'Accurate upper-arm blood pressure monitor in London.', ARRAY['bp monitor','diagnostics','health'], v_svc_pharmacy);
    END IF;

    -- =========================================================================
    -- GB STORE 6: Oxford Tech & Gadgets (retail)
    -- =========================================================================
    IF v_gb_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM merchants WHERE slug = 'oxford-tech-gadgets') THEN
        INSERT INTO users (phone, email, full_name, locale, currency, timezone, role, status, email_verified, phone_verified, country_code, country_id)
        VALUES ('+447700900206', 'owner.oxford-tech@kazi-partners.co.uk', 'Daniel Brooks', 'en', 'GBP', 'Europe/London', 'merchant', 'active', true, true, 'GB', v_gb_id)
        ON CONFLICT (phone) DO NOTHING;
        SELECT id INTO v_user_id FROM users WHERE phone = '+447700900206' LIMIT 1;

        INSERT INTO merchants (
            user_id, business_name, slug, business_type, description,
            logo_url, cover_image_url, phone, email,
            location, lat, lng, full_address, city_id, country_id,
            vertical_id, service_id, is_verified, is_featured, status,
            rating_avg, rating_count, prep_time_avg, config
        ) VALUES (
            v_user_id, 'Oxford Tech & Gadgets', 'oxford-tech-gadgets', 'retail',
            'Express London delivery on Apple accessories, Anker GaN chargers, MagSafe cases, smart trackers, and desk gear.',
            '/images/merchants/retail-logo.jpg', '/images/merchants/retail-banner.jpg',
            '+447700900206', 'owner.oxford-tech@kazi-partners.co.uk',
            ST_SetSRID(ST_MakePoint(-0.1419, 51.5154), 4326)::geography, 51.5154, -0.1419,
            '214 Oxford Street, London W1C 1DA, UK', v_gb_city_id, v_gb_id,
            v_vert_grocery, COALESCE(v_svc_electronics, v_svc_grocery), true, true, 'active',
            4.88, 361, 20, '{"same_day_delivery": true}'::jsonb
        ) RETURNING id INTO v_merchant_id;

        IF COALESCE(v_svc_electronics, v_svc_grocery) IS NOT NULL THEN
            INSERT INTO merchant_services (merchant_id, service_id, is_primary) VALUES (v_merchant_id, COALESCE(v_svc_electronics, v_svc_grocery), true) ON CONFLICT DO NOTHING;
        END IF;

        INSERT INTO product_categories (merchant_id, name, sort_order, is_active)
        VALUES (v_merchant_id, 'Apple, Audio & Fast Charging', 1, true) RETURNING id INTO v_cat_1;
        INSERT INTO product_categories (merchant_id, name, sort_order, is_active)
        VALUES (v_merchant_id, 'Cases, Desk & Travel Tech', 2, true) RETURNING id INTO v_cat_2;

        INSERT INTO products (
            merchant_id, category_id, name, description, sku, price, compare_at_price, currency,
            image_urls, unit, is_available, is_featured, stock_quantity, track_stock, sort_order, status,
            discount_mode, discount_tiers, discount_starts_at, discount_ends_at,
            slug, meta_title, meta_description, meta_keywords, service_id
        ) VALUES
        (v_merchant_id, v_cat_1, 'Apple AirPods (USB-C) Wireless Earbuds',
         'Spatial Audio wireless earbuds with MagSafe USB-C charging case and effortless Apple switching.',
         'OTG-001', 12900, 13900, 'GBP',
         ARRAY['/images/catalog/products/apple-airpods-usbc.jpg','/images/catalog/products/apple-20w-usbc-adapter.jpg','/images/catalog/products/magsafe-silicone-case.jpg'],
         'unit', true, true, 40, true, 1, 'active',
         'tiered_amount', v_tier_amt_gbp, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'otg-apple-airpods-usbc', 'Apple AirPods USB-C | Oxford Tech & Gadgets', 'Genuine Apple AirPods USB-C delivered in London.', ARRAY['airpods','apple','wireless earbuds'], COALESCE(v_svc_electronics, v_svc_grocery)),
        (v_merchant_id, v_cat_1, 'Apple 20W USB-C UK Fast Power Adapter',
         'Official UK 3-pin 20W USB-C power adapter for rapid iPhone and iPad charging.',
         'OTG-002', 1900, NULL, 'GBP',
         ARRAY['/images/catalog/products/apple-20w-usbc-adapter.jpg','/images/catalog/products/anker-powerline-usbc-cable.jpg'],
         'unit', true, true, 90, true, 2, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'otg-apple-20w-adapter', 'Apple 20W USB-C Adapter | Oxford Tech & Gadgets', 'Official UK 20W USB-C fast charging plug.', ARRAY['apple charger','20w usb-c','uk plug'], COALESCE(v_svc_electronics, v_svc_grocery)),
        (v_merchant_id, v_cat_1, 'Samsung 25W Super Fast Wall Charger',
         'Compact UK 25W PPS Super Fast Charging adapter compatible with Galaxy and USB-C devices.',
         'OTG-003', 1799, 2199, 'GBP',
         ARRAY['/images/catalog/products/samsung-25w-wall-charger.jpg','/images/catalog/products/usbc-cable.jpg'],
         'unit', true, false, 75, true, 3, 'active',
         'single', '[]'::jsonb, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'otg-samsung-25w-charger', 'Samsung 25W Wall Charger | Oxford Tech & Gadgets', 'Samsung 25W Super Fast USB-C UK charger.', ARRAY['samsung charger','25w','fast charge'], COALESCE(v_svc_electronics, v_svc_grocery)),
        (v_merchant_id, v_cat_1, 'Anker Nano 30W GaN Compact Charger',
         'Pocket-sized 30W GaN charger with thermal protection for phones and ultrabooks.',
         'OTG-004', 2199, 2599, 'GBP',
         ARRAY['/images/catalog/products/anker-30w-gan-charger.jpg','/images/catalog/products/anker-powercore-10000.jpg'],
         'unit', true, true, 60, true, 4, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'otg-anker-30w-gan', 'Anker 30W GaN Charger | Oxford Tech & Gadgets', 'Ultra-compact Anker 30W GaN USB-C charger.', ARRAY['anker','gan','fast charger'], COALESCE(v_svc_electronics, v_svc_grocery)),
        (v_merchant_id, v_cat_2, 'MagSafe Soft-Touch Silicone Case',
         'Silky soft-touch silicone case with aligned MagSafe magnets and microfibre lining.',
         'OTG-005', 2499, 2999, 'GBP',
         ARRAY['/images/catalog/products/magsafe-silicone-case.jpg','/images/catalog/products/privacy-screen-protector.jpg'],
         'pc', true, true, 85, true, 5, 'active',
         'tiered_quantity', v_tier_qty, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'otg-magsafe-silicone-case', 'MagSafe Silicone Case | Oxford Tech & Gadgets', 'Protective MagSafe silicone phone case.', ARRAY['magsafe','phone case','accessories'], COALESCE(v_svc_electronics, v_svc_grocery)),
        (v_merchant_id, v_cat_2, 'Magnetic Aluminium Desk Phone Stand',
         'Foldable weighted aluminium MagSafe desk stand for video calls and StandBy mode.',
         'OTG-006', 1999, NULL, 'GBP',
         ARRAY['/images/catalog/products/magnetic-desk-phone-stand.jpg','/images/catalog/products/rechargeable-led-desk-lamp.jpg'],
         'unit', true, false, 50, true, 6, 'active',
         'none', '[]'::jsonb, NULL, NULL,
         'otg-magnetic-desk-stand', 'Magnetic Desk Phone Stand | Oxford Tech & Gadgets', 'Weighted aluminium MagSafe desk stand.', ARRAY['desk stand','magsafe','home office'], COALESCE(v_svc_electronics, v_svc_grocery)),
        (v_merchant_id, v_cat_2, '6-Way Surge Protector Extension Lead (2m)',
         'UK 6-socket surge-protected extension strip with dual USB-C fast charging ports.',
         'OTG-007', 2299, 2699, 'GBP',
         ARRAY['/images/catalog/products/surge-protector-extension-lead.jpg','/images/catalog/products/aa-batteries.jpg'],
         'unit', true, false, 55, true, 7, 'active',
         'single', '[]'::jsonb, now() - interval '1 day', '2027-12-31T23:59:59Z',
         'otg-surge-protector-lead', '6-Way Surge Protector Lead | Oxford Tech & Gadgets', 'UK surge-protected 6-way extension lead with USB.', ARRAY['extension lead','surge protector','uk tech'], COALESCE(v_svc_electronics, v_svc_grocery));
    END IF;
END $$;

-- ── 5. Seed Complete Ad Engine Showcase (BD + GB): ALL 4 Placements, ALL 4 Formats, ALL 6 Style Presets + Realistic Metrics ──
DO $$
DECLARE
    v_bd_id             UUID;
    v_gb_id             UUID;
    v_m_sultan          UUID;
    v_m_dhaka_brew      UUID;
    v_m_shwapno         UUID;
    v_m_healthplus      UUID;
    v_m_techhub         UUID;
    v_m_dishoom         UUID;
    v_m_soho            UUID;
    v_m_camden          UUID;
    v_m_london_fresh    UUID;
    v_m_mayfair         UUID;
    v_m_oxford          UUID;

    v_targeting         JSONB := '{"cities":[],"zones":[],"time_slots":[],"days_of_week":[],"device_types":["web","mobile"]}'::jsonb;

    v_camp_id           UUID;
    v_set_id            UUID;
    v_ad_id             UUID;
    v_imp_id            UUID;

    rec                 RECORD;
    i                   INT;
    v_clicked           BOOLEAN;
    v_converted         BOOLEAN;
    v_imp_cost          BIGINT;
    v_rev               BIGINT;
    v_day_offset        INT;
BEGIN
    SELECT id INTO v_bd_id FROM countries WHERE UPPER(code) = 'BD' LIMIT 1;
    SELECT id INTO v_gb_id FROM countries WHERE UPPER(code) = 'GB' LIMIT 1;

    SELECT id INTO v_m_sultan       FROM merchants WHERE slug = 'sultans-kitchen-dhaka' LIMIT 1;
    SELECT id INTO v_m_dhaka_brew   FROM merchants WHERE slug = 'dhaka-brew-bakery'     LIMIT 1;
    SELECT id INTO v_m_shwapno      FROM merchants WHERE slug = 'shwapno-fresh-express' LIMIT 1;
    SELECT id INTO v_m_healthplus   FROM merchants WHERE slug = 'healthplus-pharmacy-bd' LIMIT 1;
    SELECT id INTO v_m_techhub      FROM merchants WHERE slug = 'techhub-lifestyle-bd'  LIMIT 1;

    SELECT id INTO v_m_dishoom      FROM merchants WHERE slug = 'dishoom-street-kitchen' LIMIT 1;
    SELECT id INTO v_m_soho         FROM merchants WHERE slug = 'soho-smash-grill'       LIMIT 1;
    SELECT id INTO v_m_camden       FROM merchants WHERE slug = 'camden-coffee-bakes'    LIMIT 1;
    SELECT id INTO v_m_london_fresh FROM merchants WHERE slug = 'london-fresh-mart'      LIMIT 1;
    SELECT id INTO v_m_mayfair      FROM merchants WHERE slug = 'mayfair-care-pharmacy'  LIMIT 1;
    SELECT id INTO v_m_oxford       FROM merchants WHERE slug = 'oxford-tech-gadgets'    LIMIT 1;

    -- Helper loop over 16 rich showcase ads (8 BD + 8 GB)
    FOR rec IN
        SELECT * FROM (VALUES
            -- ==================== BD (BDT) ====================
            ('BD Flash Feast: Sultan''s Kacchi Countdown', 'banner', '["banner"]'::jsonb, 'single_image', 'flash_urgency', 'food', v_m_sultan, v_bd_id, 'BDT',
             5000000::bigint, 250000::bigint, 485000::bigint, 850::bigint, true,
             'Flash 20% Off Old Dhaka Kacchi!', 'Order authentic saffron Mutton Kacchi Biryani & charcoal platters delivered hot across Dhaka.',
             '/images/catalog/products/old-dhaka-mutton-kacchi-biryani.jpg', '[]'::jsonb, 'Order Kacchi', '/store/sultans-kitchen-dhaka'),

            ('BD Craving Carousel: Dhaka Brew & Bakery', 'banner', '["banner"]'::jsonb, 'carousel', 'craving_story', 'food', v_m_dhaka_brew, v_bd_id, 'BDT',
             4000000::bigint, 200000::bigint, 390000::bigint, 780::bigint, false,
             'Freshly Brewed & Wood-Fired in Dhanmondi', 'Swipe through iced caramel lattes, sourdough club sandwiches, and blistered wood-fired pizzas.',
             '/images/catalog/products/iced-caramel-latte.jpg',
             '[
               {"title":"Iced Caramel Macchiato","subtitle":"From ৳280 · Buy 2+ Save 10%","image_url":"/images/catalog/products/iced-caramel-latte.jpg","link":"/store/dhaka-brew-bakery"},
               {"title":"Chicken & Avocado Club","subtitle":"Triple-decker sourdough · ৳380","image_url":"/images/catalog/products/chicken-avocado-club-sandwich.jpg","link":"/store/dhaka-brew-bakery"},
               {"title":"Wood-Fired Margherita","subtitle":"Hand-stretched crust · ৳650","image_url":"/images/catalog/products/classic-margherita-pizza.jpg","link":"/store/dhaka-brew-bakery"}
             ]'::jsonb, 'Explore Bakery', '/store/dhaka-brew-bakery'),

            ('BD Video Spotlight: KAZI SuperApp Express', 'banner', '["banner"]'::jsonb, 'video', 'bold_spotlight', NULL, NULL::uuid, v_bd_id, 'BDT',
             8000000::bigint, 400000::bigint, 720000::bigint, 920::bigint, false,
             'Everything Dhaka Needs in 25 Minutes', 'Food, groceries, pharmacy, and tech — watch how KAZI delivers your whole city in one tap.',
             '/videos/hero.mp4', '[]'::jsonb, 'Shop Now', '/offers'),

            ('BD Minimal Care: HealthPlus 24/7 Pharmacy', 'banner', '["banner"]'::jsonb, 'text_banner', 'minimal_premium', 'pharmacy', v_m_healthplus, v_bd_id, 'BDT',
             3000000::bigint, 150000::bigint, 240000::bigint, 640::bigint, false,
             'Licensed 24/7 Pharmacy Delivery in Dhaka', '100% authentic OTC relief, daily Vitamin D3, and clinical BP monitors dispatched in 15 mins.',
             '/images/merchants/pharmacy-banner.jpg', '[]'::jsonb, 'Visit Pharmacy', '/store/healthplus-pharmacy-bd'),

            ('BD Featured Value: Shwapno Fresh Bundles', 'featured', '["featured"]'::jsonb, 'single_image', 'value_combo', 'grocery', v_m_shwapno, v_bd_id, 'BDT',
             4500000::bigint, 220000::bigint, 410000::bigint, 760::bigint, false,
             'Save Up to ৳250 on Monthly Grocery Bundles', 'Miniket rice, Rupchanda oil, Aarong milk & Ispahani tea delivered in 20 minutes.',
             '/images/catalog/products/teer-miniket-rice-5kg.jpg', '[]'::jsonb, 'Shop Groceries', '/store/shwapno-fresh-express'),

            ('BD Featured Tech: TechHub & Lifestyle Carousel', 'featured', '["featured"]'::jsonb, 'carousel', 'social_proof', 'retail', v_m_techhub, v_bd_id, 'BDT',
             4200000::bigint, 200000::bigint, 360000::bigint, 740::bigint, false,
             'Top-Rated Tech & Everyday Gear (4.9★)', 'Genuine Anker GaN chargers, Soundcore audio, and AMOLED fitness bands with same-day delivery.',
             '/images/catalog/products/anker-30w-gan-charger.jpg',
             '[
               {"title":"Anker 30W GaN Charger","subtitle":"৳1,850 · Fast USB-C","image_url":"/images/catalog/products/anker-30w-gan-charger.jpg","link":"/store/techhub-lifestyle-bd"},
               {"title":"PowerCore 10000mAh","subtitle":"৳2,450 · Pocket Fast Charge","image_url":"/images/catalog/products/anker-powercore-10000.jpg","link":"/store/techhub-lifestyle-bd"},
               {"title":"AMOLED Fitness Band","subtitle":"৳3,450 · 14-Day Battery","image_url":"/images/catalog/products/amoled-fitness-tracker.jpg","link":"/store/techhub-lifestyle-bd"}
             ]'::jsonb, 'Browse TechHub', '/store/techhub-lifestyle-bd'),

            ('BD Sponsored Search: Sultan''s Kitchen Top Pick', 'sponsored_search', '["sponsored_search"]'::jsonb, 'single_image', 'social_proof', 'food', v_m_sultan, v_bd_id, 'BDT',
             3500000::bigint, 180000::bigint, 310000::bigint, 810::bigint, false,
             '4.9★ Rated Old Dhaka Biryani & Kebabs', 'Over 400 five-star reviews in Gulshan. Hot charcoal platters & Kacchi ready in 25 mins.',
             '/images/catalog/products/mixed-charcoal-grill-platter.jpg', '[]'::jsonb, 'View Menu', '/store/sultans-kitchen-dhaka'),

            ('BD Checkout Upsell: KAZI Free Delivery Club', 'checkout', '["checkout"]'::jsonb, 'single_image', 'value_combo', NULL, NULL::uuid, v_bd_id, 'BDT',
             2500000::bigint, 120000::bigint, 195000::bigint, 590::bigint, false,
             'Use Code DHAKAFREE on Your Next Order', 'Unlock zero delivery fee & stack tiered bundle savings across food, grocery, and pharmacy.',
             '/images/catalog/products/aarong-dairy-milk-1l.jpg', '[]'::jsonb, 'Claim Offer', '/offers'),

            -- ==================== GB (GBP) ====================
            ('GB Flash Feast: Dishoom Covent Garden Countdown', 'banner', '["banner"]'::jsonb, 'single_image', 'flash_urgency', 'food', v_m_dishoom, v_gb_id, 'GBP',
             250000::bigint, 15000::bigint, 28500::bigint, 48::bigint, true,
             'Flash £3 Off Covent Garden Grill Feasts!', 'Limited-time Bombay street plates, Ruby Chicken Tikka Masala, and saffron lamb biryani.',
             '/images/catalog/products/chicken-tikka-masala-naan.jpg', '[]'::jsonb, 'Order Dishoom', '/store/dishoom-street-kitchen'),

            ('GB Craving Carousel: Soho Smash & Grill', 'banner', '["banner"]'::jsonb, 'carousel', 'craving_story', 'food', v_m_soho, v_gb_id, 'GBP',
             220000::bigint, 12000::bigint, 24000::bigint, 44::bigint, false,
             'Dry-Aged Smash Burgers & Sourdough Pizzas', 'Swipe Soho''s favourite Hereford beef burgers, Nashville hot chicken, and 48h sourdough pies.',
             '/images/catalog/products/double-smash-beef-burger.jpg',
             '[
               {"title":"Double Smash Beef Burger","subtitle":"£12.99 · Buy 2+ Save 10%","image_url":"/images/catalog/products/double-smash-beef-burger.jpg","link":"/store/soho-smash-grill"},
               {"title":"Nashville Hot Chicken","subtitle":"£11.99 · Buttermilk Crispy","image_url":"/images/catalog/products/crispy-nashville-chicken-burger.jpg","link":"/store/soho-smash-grill"},
               {"title":"BBQ & Pepperoni Sourdough","subtitle":"£15.50 · 48h Fermented","image_url":"/images/catalog/products/bbq-chicken-pepperoni-pizza.jpg","link":"/store/soho-smash-grill"}
             ]'::jsonb, 'Order Soho', '/store/soho-smash-grill'),

            ('GB Video Spotlight: KAZI London SuperApp', 'banner', '["banner"]'::jsonb, 'video', 'bold_spotlight', NULL, NULL::uuid, v_gb_id, 'GBP',
             350000::bigint, 20000::bigint, 41000::bigint, 52::bigint, false,
             'London''s Best Delivered in 25 Minutes', 'From Soho smash burgers to Mayfair pharmacy and Oxford Street tech — all in one app.',
             '/videos/hero.mp4', '[]'::jsonb, 'Explore Offers', '/offers'),

            ('GB Minimal Care: Mayfair Care Pharmacy', 'banner', '["banner"]'::jsonb, 'text_banner', 'minimal_premium', 'pharmacy', v_m_mayfair, v_gb_id, 'GBP',
             180000::bigint, 10000::bigint, 16500::bigint, 38::bigint, false,
             'GPhC-Registered Mayfair Pharmacy — 15 Min Dispatch', 'Nurofen Express, high-strength Vitamin D3, dermatologist serums & NHS-grade BP monitors.',
             '/images/merchants/pharmacy-banner.jpg', '[]'::jsonb, 'Shop Pharmacy', '/store/mayfair-care-pharmacy'),

            ('GB Featured Value: London Fresh Mart Bundles', 'featured', '["featured"]'::jsonb, 'single_image', 'value_combo', 'grocery', v_m_london_fresh, v_gb_id, 'GBP',
             240000::bigint, 14000::bigint, 26000::bigint, 42::bigint, false,
             'Save £7.50 on London Pantry & Kitchen Bundles', 'Heinz Beanz, Nescafe Classic, glass meal-prep containers & essentials at your door in 15 mins.',
             '/images/catalog/products/heinz-baked-beanz-415g.jpg', '[]'::jsonb, 'Shop Groceries', '/store/london-fresh-mart'),

            ('GB Featured Tech: Oxford Tech & Gadgets Carousel', 'featured', '["featured"]'::jsonb, 'carousel', 'social_proof', 'retail', v_m_oxford, v_gb_id, 'GBP',
             280000::bigint, 15000::bigint, 31000::bigint, 46::bigint, false,
             'Oxford Street Tech Express (4.9★ Rated)', 'Apple AirPods USB-C, 20W UK adapters, MagSafe cases & Anker GaN chargers delivered same-day.',
             '/images/catalog/products/apple-airpods-usbc.jpg',
             '[
               {"title":"Apple AirPods (USB-C)","subtitle":"£129.00 · Spatial Audio","image_url":"/images/catalog/products/apple-airpods-usbc.jpg","link":"/store/oxford-tech-gadgets"},
               {"title":"Anker 30W GaN Charger","subtitle":"£21.99 · UK Fast Charge","image_url":"/images/catalog/products/anker-30w-gan-charger.jpg","link":"/store/oxford-tech-gadgets"},
               {"title":"MagSafe Silicone Case","subtitle":"£24.99 · Buy 2+ Save 10%","image_url":"/images/catalog/products/magsafe-silicone-case.jpg","link":"/store/oxford-tech-gadgets"}
             ]'::jsonb, 'Shop Tech', '/store/oxford-tech-gadgets'),

            ('GB Sponsored Search: Camden Coffee & Bakes', 'sponsored_search', '["sponsored_search"]'::jsonb, 'single_image', 'social_proof', 'food', v_m_camden, v_gb_id, 'GBP',
             190000::bigint, 11000::bigint, 18500::bigint, 40::bigint, false,
             '4.9★ Camden Small-Batch Coffee & Sourdough Clubs', 'Salted caramel iced oat lattes & avocado chicken club sandwiches delivered chilled & crisp.',
             '/images/catalog/products/chicken-avocado-club-sandwich.jpg', '[]'::jsonb, 'Order Camden', '/store/camden-coffee-bakes'),

            ('GB Checkout Upsell: KAZI London Free Delivery', 'checkout', '["checkout"]'::jsonb, 'single_image', 'value_combo', NULL, NULL::uuid, v_gb_id, 'GBP',
             150000::bigint, 9000::bigint, 14000::bigint, 35::bigint, false,
             'Apply LONDONFREE for Zero Delivery Fee', 'Stack multi-buy tiered discounts with London-wide promo codes at checkout.',
             '/images/catalog/products/cold-brew-can.jpg', '[]'::jsonb, 'View Promos', '/offers')
        ) AS t(
            camp_name, camp_type, placements, ad_format, style_preset, svc_slug, m_id, c_id, curr,
            budget_tot, budget_day, spent_tot, bid_amt, is_flash,
            headline, body, media_url, carousel_cards, cta_text, cta_link
        )
    LOOP
        IF rec.c_id IS NULL THEN
            CONTINUE;
        END IF;

        SELECT id INTO v_camp_id FROM ad_campaigns WHERE name = rec.camp_name LIMIT 1;

        IF v_camp_id IS NULL THEN
            INSERT INTO ad_campaigns (
                merchant_id, country_id, currency_code, service_slug, name, type,
                objective, buying_type, budget_type, budget_total, budget_daily, spent_total, bid_amount,
                targeting, status, approval_status, locked_budget,
                starts_at, ends_at
            ) VALUES (
                rec.m_id, rec.c_id, rec.curr, rec.svc_slug, rec.camp_name, rec.camp_type,
                'conversions', 'auction', 'adset', rec.budget_tot, rec.budget_day, rec.spent_tot, rec.bid_amt,
                v_targeting, 'active', 'approved', rec.budget_tot,
                now() - interval '7 days',
                CASE WHEN rec.is_flash THEN now() + interval '5 days' ELSE '2027-12-31T23:59:59Z'::timestamptz END
            ) RETURNING id INTO v_camp_id;

            INSERT INTO ad_sets (
                campaign_id, merchant_id, country_id, currency_code, service_slug,
                name, status, bid_model, bid_amount, budget_type, budget, spent,
                placements, audience_type, targeting, starts_at, ends_at
            ) VALUES (
                v_camp_id, rec.m_id, rec.c_id, rec.curr, rec.svc_slug,
                rec.camp_name || ' — Primary Set', 'active', 'cpc', rec.bid_amt, 'daily', rec.budget_day, LEAST(rec.spent_tot, rec.budget_day / 2),
                rec.placements, 'core', v_targeting,
                now() - interval '7 days',
                CASE WHEN rec.is_flash THEN now() + interval '5 days' ELSE '2027-12-31T23:59:59Z'::timestamptz END
            ) RETURNING id INTO v_set_id;

            INSERT INTO ads (
                campaign_id, ad_set_id, merchant_id, name, status, format,
                headline, body, media_url, carousel_cards, cta_text, cta_link, style_preset
            ) VALUES (
                v_camp_id, v_set_id, rec.m_id, rec.camp_name || ' — Creative', 'active', rec.ad_format,
                rec.headline, rec.body, rec.media_url, rec.carousel_cards, rec.cta_text, rec.cta_link, rec.style_preset
            ) RETURNING id INTO v_ad_id;

            -- Seed 6 realistic impressions per campaign (96 total across 16 campaigns)
            FOR i IN 1..6 LOOP
                v_clicked   := (i <= 3);
                v_converted := (i <= 2);
                v_imp_cost  := CASE WHEN v_clicked THEN rec.bid_amt ELSE GREATEST(rec.bid_amt / 10, 5) END;
                v_imp_id    := gen_random_uuid();

                INSERT INTO ad_impressions (
                    id, campaign_id, ad_set_id, ad_id, placement, clicked, converted, cost, created_at
                ) VALUES (
                    v_imp_id, v_camp_id, v_set_id, v_ad_id, rec.camp_type, v_clicked, v_converted, v_imp_cost,
                    now() - ((i * 8) || ' hours')::interval
                );

                IF v_converted THEN
                    v_rev := CASE
                        WHEN rec.curr = 'GBP' THEN (2200 + i * 650)
                        ELSE (115000 + i * 35000)
                    END;
                    INSERT INTO ad_conversions (
                        campaign_id, ad_set_id, ad_id, impression_id, order_id,
                        merchant_id, attributed_revenue, currency_code, created_at
                    ) VALUES (
                        v_camp_id, v_set_id, v_ad_id, v_imp_id, gen_random_uuid(),
                        rec.m_id, v_rev, rec.curr,
                        now() - ((i * 7) || ' hours')::interval
                    );
                END IF;
            END LOOP;

            -- Seed 4 days of ad_daily_spend (today well below daily budget so ads continue serving!)
            FOR v_day_offset IN 0..3 LOOP
                INSERT INTO ad_daily_spend (ad_set_id, spend_date, spent, updated_at)
                VALUES (
                    v_set_id,
                    CURRENT_DATE - v_day_offset,
                    CASE WHEN v_day_offset = 0 THEN GREATEST(rec.budget_day / 5, 100) ELSE GREATEST(rec.budget_day / 3, 200) END,
                    now()
                )
                ON CONFLICT (ad_set_id, spend_date) DO NOTHING;
            END LOOP;
        END IF;
    END LOOP;
END $$;

-- ── 6. Seed ALL 4 Promo Themes & Offers + Country-Scoped Coupons (BD + GB) ───
DO $$
DECLARE
    v_bd_id UUID;
    v_gb_id UUID;
BEGIN
    SELECT id INTO v_bd_id FROM countries WHERE UPPER(code) = 'BD' LIMIT 1;
    SELECT id INTO v_gb_id FROM countries WHERE UPPER(code) = 'GB' LIMIT 1;

    -- ── BD Coupons ───────────────────────────────────────────────────────────
    IF v_bd_id IS NOT NULL THEN
        INSERT INTO coupons (code, title, title_bn, description, type, value, max_discount, min_order_amount, max_uses_total, max_uses_per_user, applicable_to, starts_at, expires_at, is_active, country_id)
        VALUES
        ('KAZIBD15', '15% Off Any Dhaka Order', 'ঢাকার যেকোনো অর্ডারে ১৫% ছাড়', 'Enjoy 15% off across restaurants, groceries, and retail orders over ৳500.', 'percentage', 15, 25000, 50000, 5000, 3, 'all', now() - interval '1 day', '2027-12-31T23:59:59Z', true, v_bd_id),
        ('DHAKAFREE', 'Free Express Delivery in Dhaka', 'ঢাকায় ফ্রি এক্সপ্রেস ডেলিভারি', 'Zero delivery fee on food and mart orders above ৳350.', 'free_delivery', 6000, 6000, 35000, 5000, 5, 'food', now() - interval '1 day', '2027-12-31T23:59:59Z', true, v_bd_id),
        ('GROCERYBD200', '৳200 Off Fresh Groceries', 'গ্রোসারিতে ২০০ টাকা ছাড়', 'Instant ৳200 savings on Shwapno Fresh Express and daily essentials over ৳1,500.', 'fixed', 20000, 20000, 150000, 3000, 2, 'grocery', now() - interval '1 day', '2027-12-31T23:59:59Z', true, v_bd_id),
        ('PHARMABD10', '10% Cashback on Pharmacy Orders', 'ফার্মেসি অর্ডারে ১০% ক্যাশব্যাক', 'Earn 10% KAZI Wallet cashback on medicines, vitamins, and health devices.', 'cashback', 10, 15000, 40000, 3000, 3, 'pharmacy', now() - interval '1 day', '2027-12-31T23:59:59Z', true, v_bd_id),
        ('BUNDLEDHAKA', 'Buy 1 Get 1 Feast Deal', 'বাই ১ গেট ১ ফিস্ট ডিল', 'Special BOGO savings on featured Dhaka restaurant combos.', 'bogo', 100, 30000, 70000, 2000, 2, 'food', now() - interval '1 day', '2027-12-31T23:59:59Z', true, v_bd_id)
        ON CONFLICT (code) DO NOTHING;

        -- ── BD Claimable Offers (ALL 4 banner_themes + ALL 5 offer_types) ───
        INSERT INTO claimable_offers (title, subtitle, badge_text, cta_label, offer_type, reward_config, banner_theme, country_id, max_claims_total, max_claims_per_user, starts_at, ends_at, is_active, sort_order)
        SELECT x.title, x.subtitle, x.badge_text, x.cta_label, x.offer_type, x.reward_config, x.banner_theme, v_bd_id, 5000, 1, now() - interval '1 day', '2027-12-31T23:59:59Z', true, x.sort_order
        FROM (VALUES
            ('Dhaka Flash Voucher — ৳150 Off', 'Instant voucher for biryani, burgers & bakery orders over ৳600', 'EMERALD DEAL', 'CLAIM VOUCHER', 'coupon',
             '{"code":"KAZIBD15","type":"fixed","value":15000,"min_order":60000}'::jsonb, 'emerald', 10),
            ('Golden Mystery Feast Box', 'Tap to unlock up to ৳250 off or free express delivery today', 'MYSTERY BOX', 'OPEN BOX', 'mystery_box',
             '{"pool":[{"label":"৳50 Off","type":"fixed","value":5000},{"label":"৳120 Off","type":"fixed","value":12000},{"label":"Free Delivery","type":"free_delivery","value":6000}]}'::jsonb, 'amber', 20),
            ('Unlimited Free Delivery Pass (7 Days)', 'Zero delivery fees across Gulshan, Banani & Dhanmondi', 'FREE DELIVERY', 'ACTIVATE PASS', 'free_delivery',
             '{"code":"DHAKAFREE","value":6000,"days":7}'::jsonb, 'violet', 30),
            ('10% Instant Wallet Cashback', 'Get up to ৳150 back into your KAZI Wallet on pharmacy & mart orders', 'CASHBACK', 'CLAIM 10%', 'cashback',
             '{"code":"PHARMABD10","pct":10,"max_cashback":15000}'::jsonb, 'rose', 40),
            ('SuperApp Mega Bundle Saver', 'Combine food + grocery orders this week for ৳200 bonus credit', 'BUNDLE PERK', 'UNLOCK BUNDLE', 'bundle',
             '{"code":"GROCERYBD200","bonus_credit":20000,"min_orders":2}'::jsonb, 'emerald', 50)
        ) AS x(title, subtitle, badge_text, cta_label, offer_type, reward_config, banner_theme, sort_order)
        WHERE NOT EXISTS (
            SELECT 1 FROM claimable_offers co WHERE co.country_id = v_bd_id AND co.title = x.title
        );
    END IF;

    -- ── GB Coupons ───────────────────────────────────────────────────────────
    IF v_gb_id IS NOT NULL THEN
        INSERT INTO coupons (code, title, description, type, value, max_discount, min_order_amount, max_uses_total, max_uses_per_user, applicable_to, starts_at, expires_at, is_active, country_id)
        VALUES
        ('KAZIUK15', '15% Off London Orders', 'Save 15% across Soho, Covent Garden, Camden & Mayfair orders over £20.', 'percentage', 15, 1000, 2000, 5000, 3, 'all', now() - interval '1 day', '2027-12-31T23:59:59Z', true, v_gb_id),
        ('LONDONFREE', 'Free London Express Delivery', 'Zero delivery fee on restaurant & coffee orders over £15.', 'free_delivery', 350, 350, 1500, 5000, 5, 'food', now() - interval '1 day', '2027-12-31T23:59:59Z', true, v_gb_id),
        ('GROCERYUK5', '£5 Off London Fresh Mart', 'Instant £5 discount on groceries and kitchen essentials over £30.', 'fixed', 500, 500, 3000, 3000, 2, 'grocery', now() - interval '1 day', '2027-12-31T23:59:59Z', true, v_gb_id),
        ('PHARMAUK10', '10% Cashback at Mayfair Pharmacy', 'Earn 10% KAZI Wallet cashback on UK pharmacy, skincare & wellness.', 'cashback', 10, 800, 1500, 3000, 3, 'pharmacy', now() - interval '1 day', '2027-12-31T23:59:59Z', true, v_gb_id),
        ('BUNDLELDN', 'Buy 1 Get 1 Soho Feast', 'Exclusive BOGO perk on selected London burger and grill combos.', 'bogo', 100, 1200, 2500, 2000, 2, 'food', now() - interval '1 day', '2027-12-31T23:59:59Z', true, v_gb_id)
        ON CONFLICT (code) DO NOTHING;

        -- ── GB Claimable Offers (ALL 4 banner_themes + ALL 5 offer_types) ───
        INSERT INTO claimable_offers (title, subtitle, badge_text, cta_label, offer_type, reward_config, banner_theme, country_id, max_claims_total, max_claims_per_user, starts_at, ends_at, is_active, sort_order)
        SELECT x.title, x.subtitle, x.badge_text, x.cta_label, x.offer_type, x.reward_config, x.banner_theme, v_gb_id, 5000, 1, now() - interval '1 day', '2027-12-31T23:59:59Z', true, x.sort_order
        FROM (VALUES
            ('London Welcome Voucher — £5 Off', 'Redeem instantly on Dishoom, Soho Smash & Camden Coffee over £20', 'EMERALD DEAL', 'CLAIM £5', 'coupon',
             '{"code":"KAZIUK15","type":"fixed","value":500,"min_order":2000}'::jsonb, 'emerald', 10),
            ('Mayfair Golden Mystery Box', 'Reveal a surprise £2–£8 voucher or free London express delivery', 'MYSTERY BOX', 'OPEN BOX', 'mystery_box',
             '{"pool":[{"label":"£2 Off","type":"fixed","value":200},{"label":"£5 Off","type":"fixed","value":500},{"label":"Free Delivery","type":"free_delivery","value":350}]}'::jsonb, 'amber', 20),
            ('7-Day Free London Delivery Pass', 'Unlimited £0 delivery across Central London restaurants & marts', 'FREE DELIVERY', 'ACTIVATE PASS', 'free_delivery',
             '{"code":"LONDONFREE","value":350,"days":7}'::jsonb, 'violet', 30),
            ('10% Instant UK Wallet Cashback', 'Up to £8 cashback on Mayfair Pharmacy & Oxford Tech orders', 'CASHBACK', 'CLAIM 10%', 'cashback',
             '{"code":"PHARMAUK10","pct":10,"max_cashback":800}'::jsonb, 'rose', 40),
            ('London SuperApp Combo Bundle', 'Order from 2 verticals this week and unlock £6 bonus wallet credit', 'BUNDLE PERK', 'UNLOCK £6', 'bundle',
             '{"code":"GROCERYUK5","bonus_credit":600,"min_orders":2}'::jsonb, 'violet', 50)
        ) AS x(title, subtitle, badge_text, cta_label, offer_type, reward_config, banner_theme, sort_order)
        WHERE NOT EXISTS (
            SELECT 1 FROM claimable_offers co WHERE co.country_id = v_gb_id AND co.title = x.title
        );
    END IF;
END $$;

COMMIT;
