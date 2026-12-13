-- 000196_seed_store_catalogs.up.sql
-- Safe, non-destructive, idempotent catalog seeding across all 6 active merchants.
-- Zero existing products or product_categories are deleted or overwritten
-- (only backfills 2 missing image_urls on Haq Plus where image_urls is NULL/empty).

DO $$
DECLARE
    m_bento   UUID := '4850f06a-099d-475b-9d02-77c1010690bf'; -- Bento & Box (GB / GBP)
    m_haq     UUID := '119d0f54-f48a-47e3-a3a2-84e9b37d51b9'; -- Haq Plus (BD / BDT)
    m_green   UUID := 'd94e774a-2af0-4b6d-ba7a-397c80f964ed'; -- Green Valley Grocery (BD / BDT)
    m_kazi    UUID := 'fec06dab-eb65-4876-b2e9-3e87eecaa7ad'; -- Kazi Care Pharmacy (BD / BDT)
    m_trolley UUID := 'acc15ebc-ca07-47c6-9415-d0ce9e949ffd'; -- Trolley (GB / GBP)
    m_m1      UUID := 'c4115aa8-1419-4133-a072-2a4e56b6c545'; -- merchant 1 (BD / BDT)
    v_cat     UUID;
BEGIN
    -- Helper function (temp) to find or create a store product_category idempotently
    CREATE OR REPLACE FUNCTION pg_temp.ensure_store_cat(p_mid UUID, p_name TEXT, p_sort INT) RETURNS UUID AS $fn$
    DECLARE
        v_id UUID;
        v_slug TEXT;
    BEGIN
        SELECT id INTO v_id
        FROM product_categories
        WHERE merchant_id = p_mid AND LOWER(BTRIM(name)) = LOWER(BTRIM(p_name))
        LIMIT 1;
        IF v_id IS NOT NULL THEN
            RETURN v_id;
        END IF;
        v_slug := regexp_replace(lower(trim(p_name)), '[^a-z0-9]+', '-', 'g');
        v_slug := trim(both '-' from v_slug);
        INSERT INTO product_categories (merchant_id, name, slug, sort_order, is_active, translations, created_at, updated_at)
        VALUES (p_mid, p_name, v_slug, p_sort, true, '{}'::jsonb, now(), now())
        RETURNING id INTO v_id;
        RETURN v_id;
    END;
    $fn$ LANGUAGE plpgsql;

    -- Helper function (temp) to insert a product idempotently by (merchant_id, LOWER(name))
    CREATE OR REPLACE FUNCTION pg_temp.seed_store_product(
        p_mid UUID,
        p_cat UUID,
        p_sku TEXT,
        p_name TEXT,
        p_name_bn TEXT,
        p_desc TEXT,
        p_price BIGINT,
        p_compare BIGINT,
        p_cur TEXT,
        p_img TEXT,
        p_brand TEXT DEFAULT NULL,
        p_unit TEXT DEFAULT 'pcs',
        p_unit_val NUMERIC DEFAULT 1,
        p_generic TEXT DEFAULT NULL,
        p_dosage TEXT DEFAULT NULL,
        p_rx BOOLEAN DEFAULT false
    ) RETURNS VOID AS $fn$
    BEGIN
        IF NOT EXISTS (SELECT 1 FROM merchants WHERE id = p_mid AND deleted_at IS NULL) THEN
            RETURN;
        END IF;
        IF EXISTS (
            SELECT 1 FROM products
            WHERE merchant_id = p_mid
              AND LOWER(BTRIM(name)) = LOWER(BTRIM(p_name))
              AND deleted_at IS NULL
        ) THEN
            RETURN;
        END IF;
        INSERT INTO products (
            merchant_id, category_id, sku, name, name_bn, description,
            price, compare_at_price, currency, image_urls,
            brand, unit, unit_value, stock_quantity,
            is_available, status, translations,
            generic_name, dosage_strength, requires_prescription,
            created_at, updated_at
        ) VALUES (
            p_mid, p_cat, p_sku, p_name, NULLIF(p_name_bn, ''), p_desc,
            p_price, NULLIF(p_compare, 0), p_cur, ARRAY[p_img],
            NULLIF(p_brand, ''), p_unit, p_unit_val, 50,
            true, 'active', '{}'::jsonb,
            NULLIF(p_generic, ''), NULLIF(p_dosage, ''), p_rx,
            now(), now()
        );
    END;
    $fn$ LANGUAGE plpgsql;

    -- =========================================================================
    -- 0. Backfill 2 missing product images on Haq Plus (non-destructive)
    -- =========================================================================
    UPDATE products
    SET image_urls = ARRAY['https://images.unsplash.com/photo-1565299624946-b28f40a0ae38?w=800&fit=crop'],
        updated_at = now()
    WHERE merchant_id = m_haq
      AND deleted_at IS NULL
      AND archived_at IS NULL
      AND (image_urls IS NULL OR array_length(image_urls, 1) IS NULL OR image_urls[1] = '');

    -- =========================================================================
    -- 1. Bento & Box (GB / GBP) — +10 items across 4 empty categories
    -- =========================================================================
    IF EXISTS (SELECT 1 FROM merchants WHERE id = m_bento AND deleted_at IS NULL) THEN
        v_cat := pg_temp.ensure_store_cat(m_bento, 'Starters & Snacks', 2);
        PERFORM pg_temp.seed_store_product(m_bento, v_cat, 'KAZI-SEED196-BB-01', 'Chicken Gyoza Dumplings (6 pcs)', '', 'Pan-seared Japanese chicken dumplings served with sesame soy dipping sauce.', 550, 650, 'GBP', 'https://images.unsplash.com/photo-1547592166-23ac45744acd?w=800&auto=format&fit=crop&q=80', 'Bento & Box', 'pack', 6);
        PERFORM pg_temp.seed_store_product(m_bento, v_cat, 'KAZI-SEED196-BB-02', 'Crispy Vegetable Spring Rolls (4 pcs)', '', 'Golden filo pastry rolls stuffed with julienned vegetables and sweet chilli dip.', 450, 0, 'GBP', 'https://images.unsplash.com/photo-1617093727343-374698b1b08d?w=800&auto=format&fit=crop&q=80', 'Bento & Box', 'pack', 4);
        PERFORM pg_temp.seed_store_product(m_bento, v_cat, 'KAZI-SEED196-BB-03', 'Spicy Sea-Salt Edamame Pods', '', 'Steamed young soybean pods tossed in flaky Maldon sea salt and chilli flakes.', 395, 0, 'GBP', 'https://images.unsplash.com/photo-1603133872878-684f208fb84b?w=800&auto=format&fit=crop&q=80', 'Bento & Box', 'portion', 1);

        v_cat := pg_temp.ensure_store_cat(m_bento, 'Drinks & Beverages', 5);
        PERFORM pg_temp.seed_store_product(m_bento, v_cat, 'KAZI-SEED196-BB-04', 'Chilled Alphonso Mango Lassi (330ml)', '', 'Creamy yoghurt smoothie blended with sweet Alphonso mango puree and cardamom.', 350, 0, 'GBP', 'https://images.unsplash.com/photo-1513558161293-cdaf765ed2fd?w=800&fit=crop', 'Bento & Box', 'bottle', 330);
        PERFORM pg_temp.seed_store_product(m_bento, v_cat, 'KAZI-SEED196-BB-05', 'Artisan Cold Brew Coffee Can (250ml)', '', 'Smooth single-origin cold brew coffee chilled and ready to drink.', 295, 0, 'GBP', '/images/catalog/products/cold-brew-can.jpg', 'Bento & Box', 'can', 250);
        PERFORM pg_temp.seed_store_product(m_bento, v_cat, 'KAZI-SEED196-BB-06', 'Yuzu & Mint Sparkling Lemonade', '', 'Zesty Japanese yuzu citrus infused with fresh garden mint and sparkling water.', 250, 0, 'GBP', 'https://images.unsplash.com/photo-1513558161293-cdaf765ed2fd?w=800&fit=crop', 'Bento & Box', 'bottle', 330);

        v_cat := pg_temp.ensure_store_cat(m_bento, 'Desserts & Sweets', 6);
        PERFORM pg_temp.seed_store_product(m_bento, v_cat, 'KAZI-SEED196-BB-07', 'Matcha Mochi Ice Cream (3 pcs)', '', 'Soft pounded rice cakes filled with ceremonial Uji matcha gelato.', 495, 0, 'GBP', 'https://images.unsplash.com/photo-1541832676-9b763b0239ab?w=800&fit=crop', 'Bento & Box', 'pack', 3);
        PERFORM pg_temp.seed_store_product(m_bento, v_cat, 'KAZI-SEED196-BB-08', 'Warm Gulab Jamun with Pistachio', '', 'Melt-in-the-mouth milk dumplings soaked in rose-cardamom syrup.', 425, 0, 'GBP', 'https://images.unsplash.com/photo-1541832676-9b763b0239ab?w=800&fit=crop', 'Bento & Box', 'portion', 2);

        v_cat := pg_temp.ensure_store_cat(m_bento, 'Combos & Family Deals', 7);
        PERFORM pg_temp.seed_store_product(m_bento, v_cat, 'KAZI-SEED196-BB-09', 'Bento Duo Feast for Two', '', 'Any two signature bento boxes, 6 chicken gyoza, and two chilled drinks.', 2199, 2550, 'GBP', 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?auto=format&fit=crop&w=700&q=80', 'Bento & Box', 'combo', 1);
        PERFORM pg_temp.seed_store_product(m_bento, v_cat, 'KAZI-SEED196-BB-10', 'Family Asian Fusion Sharing Box', '', 'Three full mains, vegetable spring rolls, edamame, and three drinks.', 2499, 2999, 'GBP', 'https://images.unsplash.com/photo-1589302168068-964664d93dc0?w=800&fit=crop', 'Bento & Box', 'combo', 1);
    END IF;

    -- =========================================================================
    -- 2. Haq Plus (BD / BDT) — +10 items across 4 empty categories
    -- =========================================================================
    IF EXISTS (SELECT 1 FROM merchants WHERE id = m_haq AND deleted_at IS NULL) THEN
        v_cat := pg_temp.ensure_store_cat(m_haq, 'Fried Chicken & Wings', 4);
        PERFORM pg_temp.seed_store_product(m_haq, v_cat, 'KAZI-SEED196-HQ-01', 'Crispy Broast Chicken (2 pcs)', 'ক্রিস্পি ব্রোস্ট চিকেন (২ পিস)', 'Double-marinated golden crispy chicken served with garlic mayo and bun.', 28000, 32000, 'BDT', 'https://images.unsplash.com/photo-1626082927389-6cd097cdc6ec?w=800&fit=crop', 'Haq Plus', 'pcs', 2);
        PERFORM pg_temp.seed_store_product(m_haq, v_cat, 'KAZI-SEED196-HQ-02', 'Smoky BBQ Chicken Wings (6 pcs)', 'স্মোকি বিবিকিউ চিকেন উইংস (৬ পিস)', 'Tender chicken wings glazed in hickory BBQ sauce with sesame seeds.', 32000, 0, 'BDT', 'https://images.unsplash.com/photo-1626082927389-6cd097cdc6ec?w=800&fit=crop', 'Haq Plus', 'pcs', 6);
        PERFORM pg_temp.seed_store_product(m_haq, v_cat, 'KAZI-SEED196-HQ-03', 'Naga Fiery Hot Wings (6 pcs)', 'নাগা হট উইংস (৬ পিস)', 'Extra spicy Sylheti Naga chilli tossed wings for heat lovers.', 34000, 0, 'BDT', 'https://images.unsplash.com/photo-1626082927389-6cd097cdc6ec?w=800&fit=crop', 'Haq Plus', 'pcs', 6);

        v_cat := pg_temp.ensure_store_cat(m_haq, 'Loaded Fries & Wraps', 5);
        PERFORM pg_temp.seed_store_product(m_haq, v_cat, 'KAZI-SEED196-HQ-04', 'Cheesy Loaded Masala Fries', 'চিজি লোডেড মাসালা ফ্রাইস', 'Crispy potato fries topped with melted cheddar, diced chicken, and jalapenos.', 22000, 0, 'BDT', 'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=800&fit=crop', 'Haq Plus', 'box', 1);
        PERFORM pg_temp.seed_store_product(m_haq, v_cat, 'KAZI-SEED196-HQ-05', 'Grilled Chicken Shawarma Wrap', 'গ্রিল্ড চিকেন শর্মা র‍্যাপ', 'Char-grilled spiced chicken strips wrapped in warm pita with garlic toum.', 24000, 0, 'BDT', '/images/catalog/products/club-sandwich.jpg', 'Haq Plus', 'pcs', 1);
        PERFORM pg_temp.seed_store_product(m_haq, v_cat, 'KAZI-SEED196-HQ-06', 'Spicy Beef Doner Wrap', 'স্পাইসি বিফ ডোনার র‍্যাপ', 'Slow-roasted spiced beef slices with pickles, lettuce, and house sauce.', 29000, 0, 'BDT', '/images/catalog/products/club-sandwich.jpg', 'Haq Plus', 'pcs', 1);

        v_cat := pg_temp.ensure_store_cat(m_haq, 'Cold Drinks & Shakes', 6);
        PERFORM pg_temp.seed_store_product(m_haq, v_cat, 'KAZI-SEED196-HQ-07', 'Chilled Mint Lemon Cooler', 'চিলড মিন্ট লেমন কুলার', 'Freshly squeezed kagzi lemon with crushed mint leaves and chilled soda.', 11000, 0, 'BDT', 'https://images.unsplash.com/photo-1513558161293-cdaf765ed2fd?w=800&fit=crop', 'Haq Plus', 'glass', 350);
        PERFORM pg_temp.seed_store_product(m_haq, v_cat, 'KAZI-SEED196-HQ-08', 'Belgian Chocolate Thick Shake', 'বেলজিয়ান চকলেট থিক শেক', 'Rich dark chocolate ice cream blended with chilled milk and cocoa drizzle.', 24000, 0, 'BDT', '/images/catalog/products/cold-brew-can.jpg', 'Haq Plus', 'glass', 350);

        v_cat := pg_temp.ensure_store_cat(m_haq, 'Traditional Sweets', 7);
        PERFORM pg_temp.seed_store_product(m_haq, v_cat, 'KAZI-SEED196-HQ-09', 'Shahi Firni Clay Pot', 'শাহী ফিরনি (মাটির হাঁড়ি)', 'Slow-cooked aromatic rice pudding garnished with saffron and pistachios.', 14000, 0, 'BDT', 'https://images.unsplash.com/photo-1541832676-9b763b0239ab?w=800&fit=crop', 'Haq Plus', 'pot', 1);
        PERFORM pg_temp.seed_store_product(m_haq, v_cat, 'KAZI-SEED196-HQ-10', 'Warm Roshmalai Cup', 'রসমালাই কাপ', 'Soft cottage-cheese dumplings steeped in thick saffron-infused malai.', 19000, 0, 'BDT', 'https://images.unsplash.com/photo-1541832676-9b763b0239ab?w=800&fit=crop', 'Haq Plus', 'cup', 1);
    END IF;

    -- =========================================================================
    -- 3. Green Valley Grocery (BD / BDT) — +5 categories + 14 BD staples
    -- =========================================================================
    IF EXISTS (SELECT 1 FROM merchants WHERE id = m_green AND deleted_at IS NULL) THEN
        v_cat := pg_temp.ensure_store_cat(m_green, 'Meat, Poultry & Fish', 4);
        PERFORM pg_temp.seed_store_product(m_green, v_cat, 'KAZI-SEED196-GV-01', 'Fresh Broiler Chicken (Skinless, 1 kg)', 'ব্রয়লার মুরগি (স্কিনলেস, ১ কেজি)', 'Hygienically cleaned, farm-fresh skinless broiler chicken curry cut.', 26000, 28000, 'BDT', 'https://images.unsplash.com/photo-1626082927389-6cd097cdc6ec?w=800&fit=crop', 'Green Valley', 'kg', 1);
        PERFORM pg_temp.seed_store_product(m_green, v_cat, 'KAZI-SEED196-GV-02', 'Fresh Rui Fish Cut Pieces (1 kg)', 'তাজা রুই মাছ কাটা (১ কেজি)', 'Cleaned and portioned river Rui fish steaks ready for cooking.', 42000, 0, 'BDT', 'https://images.unsplash.com/photo-1547592166-23ac45744acd?w=800&auto=format&fit=crop&q=80', 'Green Valley', 'kg', 1);
        PERFORM pg_temp.seed_store_product(m_green, v_cat, 'KAZI-SEED196-GV-03', 'Fresh Beef Regular Cut (1 kg)', 'গরুর মাংস রেগুলার কাট (১ কেজি)', '100% Halal fresh bone-in beef curry cut packed daily.', 78000, 0, 'BDT', 'https://images.unsplash.com/photo-1589302168068-964664d93dc0?w=800&fit=crop', 'Green Valley', 'kg', 1);

        v_cat := pg_temp.ensure_store_cat(m_green, 'Beverages & Tea', 5);
        PERFORM pg_temp.seed_store_product(m_green, v_cat, 'KAZI-SEED196-GV-04', 'Ispahani Mirzapore Best Leaf Tea (400g)', 'ইস্পাহানি মির্জাপুর চা পাতা (৪০০ গ্রাম)', 'Premium Sylhet black tea blend for rich colour and refreshing aroma.', 24500, 0, 'BDT', 'https://images.unsplash.com/photo-1596040033229-a9821ebd058d?auto=format&fit=crop&w=700&q=80', 'Ispahani', 'g', 400);
        PERFORM pg_temp.seed_store_product(m_green, v_cat, 'KAZI-SEED196-GV-05', 'Pran Mango Fruit Drink (1 Litre)', 'প্রাণ ম্যাঙ্গো ফ্রুট ড্রিংক (১ লিটার)', 'Chilled mango fruit beverage packed in a convenient family carton.', 11500, 0, 'BDT', 'https://images.unsplash.com/photo-1513558161293-cdaf765ed2fd?w=800&fit=crop', 'Pran', 'l', 1);
        PERFORM pg_temp.seed_store_product(m_green, v_cat, 'KAZI-SEED196-GV-06', 'Fresh Orange Juice Pack (1 Litre)', 'ফ্রেশ অরেঞ্জ জুস (১ লিটার)', '100% vitamin-C rich orange juice with no added preservatives.', 22000, 0, 'BDT', 'https://images.unsplash.com/photo-1513558161293-cdaf765ed2fd?w=800&fit=crop', 'Green Valley', 'l', 1);

        v_cat := pg_temp.ensure_store_cat(m_green, 'Snacks & Chips', 6);
        PERFORM pg_temp.seed_store_product(m_green, v_cat, 'KAZI-SEED196-GV-07', 'Roasted Salted California Almonds (200g)', 'রোস্টেড সল্টেড কাঠবাদাম (২০০ গ্রাম)', 'Crunchy oven-roasted almonds lightly dusted with sea salt.', 45000, 49000, 'BDT', '/images/catalog/products/almond-snack.jpg', 'Green Valley', 'g', 200);
        PERFORM pg_temp.seed_store_product(m_green, v_cat, 'KAZI-SEED196-GV-08', 'Bombay Sweets Potato Crackers (Family Pack)', 'বোম্বে সুইটস পটেটো ক্র্যাকার্স', 'Classic crispy Bangladeshi potato crackers ideal for tea-time snacking.', 9500, 0, 'BDT', '/images/catalog/products/almond-snack.jpg', 'Bombay Sweets', 'pack', 1);
        PERFORM pg_temp.seed_store_product(m_green, v_cat, 'KAZI-SEED196-GV-09', 'Danish Dry Cake Biscuits (350g)', 'ড্যানিশ ড্রাই কেক বিস্কুট (৩৫০ গ্রাম)', 'Light, golden baked dry cake rusks perfect with morning tea.', 16500, 0, 'BDT', '/images/catalog/products/club-sandwich.jpg', 'Danish', 'g', 350);

        v_cat := pg_temp.ensure_store_cat(m_green, 'Cleaning & Household', 7);
        PERFORM pg_temp.seed_store_product(m_green, v_cat, 'KAZI-SEED196-GV-10', 'Vim Dishwashing Liquid Lemon (500ml)', 'ভিম ডিশওয়াশিং লিকুইড (৫০০ মিলি)', 'Concentrated lemon power removes tough grease from utensils effortlessly.', 15500, 0, 'BDT', '/images/catalog/products/disinfectant-wipes.jpg', 'Vim', 'ml', 500);
        PERFORM pg_temp.seed_store_product(m_green, v_cat, 'KAZI-SEED196-GV-11', 'Surf Excel Matic Detergent Powder (1 kg)', 'সার্ফ এক্সেল ডিটারজেন্ট (১ কেজি)', 'Deep stain-removal laundry detergent suitable for machine and hand wash.', 29500, 0, 'BDT', '/images/catalog/products/disinfectant-wipes.jpg', 'Surf Excel', 'kg', 1);
        PERFORM pg_temp.seed_store_product(m_green, v_cat, 'KAZI-SEED196-GV-12', 'Multi-Surface Disinfectant Wipes (80 Sheets)', 'ডিসইনফেক্ট্যান্ট ওয়াইপস (৮০ শীট)', 'Kills 99.9% of household germs on kitchen counters and dining tables.', 24000, 0, 'BDT', '/images/catalog/products/disinfectant-wipes.jpg', 'Green Valley', 'pack', 80);

        v_cat := pg_temp.ensure_store_cat(m_green, 'Personal Care', 8);
        PERFORM pg_temp.seed_store_product(m_green, v_cat, 'KAZI-SEED196-GV-13', 'Dettol Original Antiseptic Soap (3-Pack)', 'ডেটল অরিজিনাল সাবান (৩ প্যাক)', 'Trusted daily germ-protection bathing bar pack of three.', 18500, 0, 'BDT', 'https://images.unsplash.com/photo-1584483766114-2cea6facdf57?auto=format&fit=crop&w=600&q=80', 'Dettol', 'pack', 3);
        PERFORM pg_temp.seed_store_product(m_green, v_cat, 'KAZI-SEED196-GV-14', 'Lifebuoy Total Handwash Refill (500ml)', 'লাইফবয় হ্যান্ডওয়াশ রিফিল (৫০০ মিলি)', 'Activ Silver formula liquid handwash for 10-second germ protection.', 17500, 0, 'BDT', 'https://images.unsplash.com/photo-1584483766114-2cea6facdf57?auto=format&fit=crop&w=600&q=80', 'Lifebuoy', 'ml', 500);
    END IF;

    -- =========================================================================
    -- 4. Kazi Care Pharmacy (BD / BDT) — +4 categories + 11 BD OTC/Rx items
    -- =========================================================================
    IF EXISTS (SELECT 1 FROM merchants WHERE id = m_kazi AND deleted_at IS NULL) THEN
        v_cat := pg_temp.ensure_store_cat(m_kazi, 'Cold, Flu & Allergy', 5);
        PERFORM pg_temp.seed_store_product(m_kazi, v_cat, 'KAZI-SEED196-KC-01', 'Napa Extra 500mg+65mg (1 Strip)', 'নাপা এক্সট্রা (১ পাতা)', 'Fast-acting paracetamol + caffeine tablets for fever, migraine, and body ache.', 2500, 0, 'BDT', '/images/catalog/products/paracetamol-500.jpg', 'Beximco Pharma', 'strip', 10, 'Paracetamol + Caffeine', '500mg+65mg', false);
        PERFORM pg_temp.seed_store_product(m_kazi, v_cat, 'KAZI-SEED196-KC-02', 'Fexo 120mg Tablet (1 Strip)', 'ফেক্সো ১২০ মি.গ্রা. (১ পাতা)', 'Non-drowsy antihistamine for seasonal allergic rhinitis and sneezing.', 9000, 0, 'BDT', 'https://images.unsplash.com/photo-1584308666744-24d5c474f2ae?auto=format&fit=crop&w=600&q=80', 'Square Pharma', 'strip', 10, 'Fexofenadine HCl', '120mg', false);
        PERFORM pg_temp.seed_store_product(m_kazi, v_cat, 'KAZI-SEED196-KC-03', 'Monas 10mg Tablet (1 Strip)', 'মোনাস ১০ মি.গ্রা. (১ পাতা)', 'Once-daily leukotriene receptor antagonist for asthma & allergy prophylaxis.', 16000, 0, 'BDT', 'https://images.unsplash.com/photo-1584308666744-24d5c474f2ae?auto=format&fit=crop&w=600&q=80', 'ACME Pharma', 'strip', 10, 'Montelukast', '10mg', true);

        v_cat := pg_temp.ensure_store_cat(m_kazi, 'First Aid & Medical Devices', 6);
        PERFORM pg_temp.seed_store_product(m_kazi, v_cat, 'KAZI-SEED196-KC-04', 'Savlon Antiseptic Liquid (250ml)', 'স্যাভলন অ্যান্টিসেপটিক লিকুইড (২৫০ মিলি)', 'Gentle first-aid antiseptic solution for cuts, grazes, and personal hygiene.', 14500, 0, 'BDT', '/images/catalog/products/antiseptic-cream.jpg', 'ACI Pharma', 'ml', 250, 'Chlorhexidine + Cetrimide', '250ml', false);
        PERFORM pg_temp.seed_store_product(m_kazi, v_cat, 'KAZI-SEED196-KC-05', 'Automatic Upper-Arm Digital BP Monitor', 'ডিজিটাল ব্লাড প্রেসার মেশিন', 'Clinically validated oscillometric blood pressure monitor with memory log.', 285000, 320000, 'BDT', '/images/catalog/products/bp-monitor.jpg', 'Omron', 'unit', 1, 'Digital BP Monitor', 'Standard Cuff', false);
        PERFORM pg_temp.seed_store_product(m_kazi, v_cat, 'KAZI-SEED196-KC-06', 'Antiseptic First-Aid Healing Cream (50g)', 'অ্যান্টিসেপটিক হিলিং ক্রিম (৫০ গ্রাম)', 'Soothing antibacterial cream for minor burns, cuts, and skin abrasions.', 12000, 0, 'BDT', '/images/catalog/products/antiseptic-cream.jpg', 'ACI Pharma', 'g', 50, 'Cetrimide + Chlorhexidine', '50g', false);
        PERFORM pg_temp.seed_store_product(m_kazi, v_cat, 'KAZI-SEED196-KC-07', 'Reusable Hot & Cold Gel Therapy Pack', 'হট অ্যান্ড কোল্ড জেল প্যাক', 'Dual-purpose microwave/freezer gel pack for muscle strain and swelling relief.', 35000, 0, 'BDT', '/images/catalog/products/ice-heat-pack.jpg', 'Kazi Care', 'pcs', 1, 'Thermal Gel Pack', 'Reusable', false);

        v_cat := pg_temp.ensure_store_cat(m_kazi, 'Diabetes & Blood Pressure', 7);
        PERFORM pg_temp.seed_store_product(m_kazi, v_cat, 'KAZI-SEED196-KC-08', 'Accu-Chek Active Test Strips (25 pcs)', 'অ্যাকু-চেক ডায়াবেটিস স্ট্রিপস (২৫ পিস)', 'Accurate capillary blood glucose test strips for Accu-Chek Active meters.', 68000, 0, 'BDT', 'https://images.unsplash.com/photo-1583947215259-38e31be8751f?auto=format&fit=crop&w=600&q=80', 'Roche', 'box', 25, 'Blood Glucose Strips', '25 Strips', false);
        PERFORM pg_temp.seed_store_product(m_kazi, v_cat, 'KAZI-SEED196-KC-09', 'Comet 500mg Tablet (1 Strip)', 'কমেট ৫০০ মি.গ্রা. (১ পাতা)', 'Prescription oral antidiabetic medication for Type 2 diabetes management.', 4500, 0, 'BDT', 'https://images.unsplash.com/photo-1584308666744-24d5c474f2ae?auto=format&fit=crop&w=600&q=80', 'Square Pharma', 'strip', 10, 'Metformin HCl', '500mg', true);

        v_cat := pg_temp.ensure_store_cat(m_kazi, 'Skin & Derma Care', 8);
        PERFORM pg_temp.seed_store_product(m_kazi, v_cat, 'KAZI-SEED196-KC-10', 'CeraVe Daily Moisturising Lotion (236ml)', 'সেরাভি ময়েশ্চারাইজিং লোশন (২৩৬ মিলি)', 'Lightweight fragrance-free lotion with 3 essential ceramides & hyaluronic acid.', 165000, 185000, 'BDT', 'https://images.unsplash.com/photo-1584483766114-2cea6facdf57?auto=format&fit=crop&w=600&q=80', 'CeraVe', 'ml', 236, 'Ceramides + Hyaluronic Acid', '236ml', false);
        PERFORM pg_temp.seed_store_product(m_kazi, v_cat, 'KAZI-SEED196-KC-11', 'Calamine Soothing Skin Lotion (100ml)', 'ক্যালামাইন স্কিন লোশন (১০০ মিলি)', 'Cooling topical lotion to relieve prickly heat, sunburn, and mild itching.', 9500, 0, 'BDT', '/images/catalog/products/antiseptic-cream.jpg', 'Square Pharma', 'ml', 100, 'Calamine + Zinc Oxide', '100ml', false);
    END IF;

    -- =========================================================================
    -- 5. Trolley (GB / GBP) — +13 UK convenience & retail products
    -- =========================================================================
    IF EXISTS (SELECT 1 FROM merchants WHERE id = m_trolley AND deleted_at IS NULL) THEN
        v_cat := pg_temp.ensure_store_cat(m_trolley, 'Electronics & Accessories', 1);
        PERFORM pg_temp.seed_store_product(m_trolley, v_cat, 'KAZI-SEED196-TR-01', '20W USB-C PD Fast UK Wall Charger', '', 'Compact 3-pin UK Power Delivery fast plug compatible with iPhone & Android.', 1299, 1599, 'GBP', '/images/catalog/products/usbc-cable.jpg', 'Anker', 'pcs', 1);
        PERFORM pg_temp.seed_store_product(m_trolley, v_cat, 'KAZI-SEED196-TR-02', 'True Wireless Bluetooth Earbuds', '', 'Compact charging case earbuds with 24-hour battery life and clear mic.', 2499, 2999, 'GBP', '/images/catalog/products/aa-batteries.jpg', 'Trolley Tech', 'pair', 1);

        v_cat := pg_temp.ensure_store_cat(m_trolley, 'Fresh Bakery & Deli', 2);
        PERFORM pg_temp.seed_store_product(m_trolley, v_cat, 'KAZI-SEED196-TR-03', 'Artisan Country Sourdough Loaf (800g)', '', 'Slow-fermented crusty white sourdough baked fresh every morning.', 340, 0, 'GBP', '/images/catalog/products/club-sandwich.jpg', 'Trolley Bakery', 'g', 800);
        PERFORM pg_temp.seed_store_product(m_trolley, v_cat, 'KAZI-SEED196-TR-04', 'All-Butter French Croissants (4-Pack)', '', 'Flaky golden laminated croissants crafted with French Normandy butter.', 275, 0, 'GBP', '/images/catalog/products/club-sandwich.jpg', 'Trolley Bakery', 'pack', 4);

        v_cat := pg_temp.ensure_store_cat(m_trolley, 'Beverages', 3);
        PERFORM pg_temp.seed_store_product(m_trolley, v_cat, 'KAZI-SEED196-TR-05', 'Barista Edition Oat Drink (1 Litre)', '', 'Creamy plant-based oat milk formulated to foam cleanly for lattes and tea.', 210, 0, 'GBP', 'https://images.unsplash.com/photo-1563636619-e9143da7973b?w=600&q=80', 'Oatly', 'l', 1);
        PERFORM pg_temp.seed_store_product(m_trolley, v_cat, 'KAZI-SEED196-TR-06', 'British Sparkling Spring Water (6 x 500ml)', '', 'Crisp lightly carbonated natural spring water bottled in the UK.', 350, 0, 'GBP', '/images/catalog/products/steel-flask.jpg', 'Highland Spring', 'pack', 6);

        v_cat := pg_temp.ensure_store_cat(m_trolley, 'Snacks & Pantry', 4);
        PERFORM pg_temp.seed_store_product(m_trolley, v_cat, 'KAZI-SEED196-TR-07', 'Sea Salt & Cider Vinegar Hand-Cooked Crisps (150g)', '', 'Thick-cut British potatoes batch-cooked for an extra crunch.', 225, 0, 'GBP', '/images/catalog/products/almond-snack.jpg', 'Tyrrells', 'g', 150);
        PERFORM pg_temp.seed_store_product(m_trolley, v_cat, 'KAZI-SEED196-TR-08', 'Dark Chocolate Digestive Biscuits (266g)', '', 'Golden wheatmeal biscuits half-coated in rich 45% dark chocolate.', 195, 0, 'GBP', '/images/catalog/products/almond-snack.jpg', 'McVitie''s', 'g', 266);

        v_cat := pg_temp.ensure_store_cat(m_trolley, 'Household Essentials', 5);
        PERFORM pg_temp.seed_store_product(m_trolley, v_cat, 'KAZI-SEED196-TR-09', 'Eco Bio Laundry Capsules (24 Washes)', '', 'Plant-derived stain-busting washing pods effective even at 30°C.', 650, 750, 'GBP', '/images/catalog/products/disinfectant-wipes.jpg', 'Ecover', 'pack', 24);
        PERFORM pg_temp.seed_store_product(m_trolley, v_cat, 'KAZI-SEED196-TR-10', 'Super Absorbent Kitchen Towel (4-Pack)', '', 'Strong 2-ply embossed kitchen rolls for everyday spills and cleaning.', 420, 0, 'GBP', '/images/catalog/products/disinfectant-wipes.jpg', 'Plenty', 'pack', 4);

        v_cat := pg_temp.ensure_store_cat(m_trolley, 'Home & Living', 6);
        PERFORM pg_temp.seed_store_product(m_trolley, v_cat, 'KAZI-SEED196-TR-11', 'Matte Stoneware Coffee Mug (350ml)', '', 'Minimalist dishwasher-safe ceramic mug in warm charcoal finish.', 799, 0, 'GBP', '/images/catalog/products/steel-flask.jpg', 'Trolley Home', 'pcs', 1);

        v_cat := pg_temp.ensure_store_cat(m_trolley, 'Fresh Produce', 7);
        PERFORM pg_temp.seed_store_product(m_trolley, v_cat, 'KAZI-SEED196-TR-12', 'Organic Fairtrade Bananas (6-Pack)', '', 'Naturally sweet ripe organic bananas packed fresh daily.', 150, 0, 'GBP', 'https://images.unsplash.com/photo-1592924357228-91a4daadcfea?w=600&q=80', 'Trolley Fresh', 'pack', 6);
        PERFORM pg_temp.seed_store_product(m_trolley, v_cat, 'KAZI-SEED196-TR-13', 'Vine-Ripened Cherry Tomatoes (300g)', '', 'Juicy sweet British-grown cherry tomatoes on the vine.', 220, 0, 'GBP', 'https://images.unsplash.com/photo-1592924357228-91a4daadcfea?w=600&q=80', 'Trolley Fresh', 'g', 300);
    END IF;

    -- =========================================================================
    -- 6. merchant 1 (BD / BDT) — +11 BD pharmacy items across all 7 empty cats
    -- =========================================================================
    IF EXISTS (SELECT 1 FROM merchants WHERE id = m_m1 AND deleted_at IS NULL) THEN
        v_cat := pg_temp.ensure_store_cat(m_m1, 'Fever & Pain', 4);
        PERFORM pg_temp.seed_store_product(m_m1, v_cat, 'KAZI-SEED196-M1-01', 'Napa 500mg Tablet (1 Strip)', 'নাপা ৫০০ মি.গ্রা. (১ পাতা)', 'Trusted paracetamol 500mg tablets for fever and mild-to-moderate pain.', 1200, 0, 'BDT', '/images/catalog/products/paracetamol-500.jpg', 'Beximco Pharma', 'strip', 10, 'Paracetamol', '500mg', false);
        PERFORM pg_temp.seed_store_product(m_m1, v_cat, 'KAZI-SEED196-M1-02', 'Napa Extra 500mg+65mg (1 Strip)', 'নাপা এক্সট্রা (১ পাতা)', 'Paracetamol with caffeine for fast headache, fever, and migraine relief.', 2500, 0, 'BDT', '/images/catalog/products/paracetamol-500.jpg', 'Beximco Pharma', 'strip', 10, 'Paracetamol + Caffeine', '500mg+65mg', false);

        v_cat := pg_temp.ensure_store_cat(m_m1, 'Cold & Allergy', 5);
        PERFORM pg_temp.seed_store_product(m_m1, v_cat, 'KAZI-SEED196-M1-03', 'Alatrol 10mg Tablet (1 Strip)', 'অ্যালাট্রল ১০ মি.গ্রা. (১ পাতা)', 'Effective antihistamine relief for runny nose, watery eyes, and hives.', 3000, 0, 'BDT', 'https://images.unsplash.com/photo-1584308666744-24d5c474f2ae?auto=format&fit=crop&w=600&q=80', 'Square Pharma', 'strip', 10, 'Cetirizine HCl', '10mg', false);
        PERFORM pg_temp.seed_store_product(m_m1, v_cat, 'KAZI-SEED196-M1-04', 'Fexo 120mg Tablet (1 Strip)', 'ফেক্সো ১২০ মি.গ্রা. (১ পাতা)', 'Non-sedating allergy relief tablet for daily sneezing and nasal congestion.', 9000, 0, 'BDT', 'https://images.unsplash.com/photo-1584308666744-24d5c474f2ae?auto=format&fit=crop&w=600&q=80', 'Square Pharma', 'strip', 10, 'Fexofenadine HCl', '120mg', false);

        v_cat := pg_temp.ensure_store_cat(m_m1, 'Digestive & Acidity', 6);
        PERFORM pg_temp.seed_store_product(m_m1, v_cat, 'KAZI-SEED196-M1-05', 'Seclo 20mg Capsule (1 Strip)', 'সেকলো ২০ মি.গ্রা. (১ পাতা)', 'Proton pump inhibitor for gastric acidity, heartburn, and reflux relief.', 6000, 0, 'BDT', 'https://images.unsplash.com/photo-1584308666744-24d5c474f2ae?auto=format&fit=crop&w=600&q=80', 'Square Pharma', 'strip', 10, 'Omeprazole', '20mg', false);
        PERFORM pg_temp.seed_store_product(m_m1, v_cat, 'KAZI-SEED196-M1-06', 'Sergel 20mg Capsule (1 Strip)', 'সার্জেল ২০ মি.গ্রা. (১ পাতা)', 'Esomeprazole delayed-release capsules for acid reflux and GERD.', 7000, 0, 'BDT', 'https://images.unsplash.com/photo-1584308666744-24d5c474f2ae?auto=format&fit=crop&w=600&q=80', 'Healthcare Pharma', 'strip', 10, 'Esomeprazole', '20mg', false);

        v_cat := pg_temp.ensure_store_cat(m_m1, 'Diabetes & Blood Pressure', 7);
        PERFORM pg_temp.seed_store_product(m_m1, v_cat, 'KAZI-SEED196-M1-07', 'Comet 500mg Tablet (1 Strip)', 'কমেট ৫০০ মি.গ্রা. (১ পাতা)', 'Prescription oral glucose-lowering medicine for Type 2 diabetes.', 4500, 0, 'BDT', 'https://images.unsplash.com/photo-1584308666744-24d5c474f2ae?auto=format&fit=crop&w=600&q=80', 'Square Pharma', 'strip', 10, 'Metformin HCl', '500mg', true);
        PERFORM pg_temp.seed_store_product(m_m1, v_cat, 'KAZI-SEED196-M1-08', 'Osartil 50mg Tablet (1 Strip)', 'ওসার্টিল ৫০ মি.গ্রা. (১ পাতা)', 'Prescription ARB antihypertensive for blood pressure management.', 10000, 0, 'BDT', 'https://images.unsplash.com/photo-1584308666744-24d5c474f2ae?auto=format&fit=crop&w=600&q=80', 'Incepta Pharma', 'strip', 10, 'Losartan Potassium', '50mg', true);

        v_cat := pg_temp.ensure_store_cat(m_m1, 'Antibiotics & Infection', 8);
        PERFORM pg_temp.seed_store_product(m_m1, v_cat, 'KAZI-SEED196-M1-09', 'Zimax 500mg Tablet (6 pcs)', 'জিম্যাক্স ৫০০ মি.গ্রা. (৬ পিস)', 'Prescription macrolide antibiotic; valid doctor prescription required.', 24000, 0, 'BDT', 'https://images.unsplash.com/photo-1584308666744-24d5c474f2ae?auto=format&fit=crop&w=600&q=80', 'Square Pharma', 'pack', 6, 'Azithromycin', '500mg', true);

        v_cat := pg_temp.ensure_store_cat(m_m1, 'Heart & Cholesterol', 9);
        PERFORM pg_temp.seed_store_product(m_m1, v_cat, 'KAZI-SEED196-M1-10', 'Atova 10mg Tablet (1 Strip)', 'অ্যাটোভা ১০ মি.গ্রা. (১ পাতা)', 'Prescription statin therapy for cholesterol and cardiovascular care.', 12000, 0, 'BDT', 'https://images.unsplash.com/photo-1584308666744-24d5c474f2ae?auto=format&fit=crop&w=600&q=80', 'Beximco Pharma', 'strip', 10, 'Atorvastatin', '10mg', true);

        v_cat := pg_temp.ensure_store_cat(m_m1, 'Prescription Medicines', 10);
        PERFORM pg_temp.seed_store_product(m_m1, v_cat, 'KAZI-SEED196-M1-11', 'Monas 10mg Tablet (1 Strip)', 'মোনাস ১০ মি.গ্রা. (১ পাতা)', 'Prescription leukotriene modifier for asthma & chronic allergy control.', 16000, 0, 'BDT', 'https://images.unsplash.com/photo-1584308666744-24d5c474f2ae?auto=format&fit=crop&w=600&q=80', 'ACME Pharma', 'strip', 10, 'Montelukast', '10mg', true);
    END IF;
END $$;
