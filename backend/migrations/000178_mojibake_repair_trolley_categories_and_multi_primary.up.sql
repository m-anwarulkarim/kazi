-- Migration 000178:
-- 1. Safely repair double-encoded UTF-8 mojibake (à¦ / à§) in products, product_categories, merchant_categories.
-- 2. Assign Trolley's uncategorized retail products to clean retail categories.
-- 3. Support multi-primary cuisines/categories on merchant_category_map (is_primary).

CREATE OR REPLACE FUNCTION pg_temp.safe_fix_utf8_mojibake(val TEXT)
RETURNS TEXT
LANGUAGE plpgsql
AS $$
DECLARE
    cur TEXT := val;
    fixed TEXT;
    i INT;
    ch TEXT;
    cp INT;
    b INT;
    hex_buf TEXT;
    pass INT;
BEGIN
    IF cur IS NULL OR (cur NOT LIKE '%à¦%' AND cur NOT LIKE '%à§%') THEN
        RETURN cur;
    END IF;

    FOR pass IN 1..2 LOOP
        IF cur NOT LIKE '%à¦%' AND cur NOT LIKE '%à§%' THEN
            EXIT;
        END IF;

        -- Fast path 1: pure WIN1252
        BEGIN
            fixed := convert_from(convert_to(cur, 'WIN1252'), 'UTF8');
            IF fixed IS NOT NULL AND length(fixed) > 0 THEN
                cur := fixed;
                CONTINUE;
            END IF;
        EXCEPTION WHEN OTHERS THEN
            NULL;
        END;

        -- Fast path 2: pure LATIN1
        BEGIN
            fixed := convert_from(convert_to(cur, 'LATIN1'), 'UTF8');
            IF fixed IS NOT NULL AND length(fixed) > 0 THEN
                cur := fixed;
                CONTINUE;
            END IF;
        EXCEPTION WHEN OTHERS THEN
            NULL;
        END;

        -- Mixed WIN1252 + C1-LATIN1 + passthrough UTF-8 byte reconstructor
        BEGIN
            hex_buf := '';
            FOR i IN 1..char_length(cur) LOOP
                ch := substr(cur, i, 1);
                cp := ascii(ch);
                IF cp <= 255 THEN
                    hex_buf := hex_buf || lpad(to_hex(cp), 2, '0');
                ELSE
                    b := CASE cp
                        WHEN 8364 THEN 128 -- € 0x80
                        WHEN 8218 THEN 130 -- ‚ 0x82
                        WHEN 402  THEN 131 -- ƒ 0x83
                        WHEN 8222 THEN 132 -- „ 0x84
                        WHEN 8230 THEN 133 -- … 0x85
                        WHEN 8224 THEN 134 -- † 0x86
                        WHEN 8225 THEN 135 -- ‡ 0x87
                        WHEN 710  THEN 136 -- ˆ 0x88
                        WHEN 8240 THEN 137 -- ‰ 0x89
                        WHEN 352  THEN 138 -- Š 0x8A
                        WHEN 8249 THEN 139 -- ‹ 0x8B
                        WHEN 338  THEN 140 -- Œ 0x8C
                        WHEN 381  THEN 142 -- Ž 0x8E
                        WHEN 8216 THEN 145 -- ‘ 0x91
                        WHEN 8217 THEN 146 -- ’ 0x92
                        WHEN 8220 THEN 147 -- “ 0x93
                        WHEN 8221 THEN 148 -- ” 0x94
                        WHEN 8226 THEN 149 -- • 0x95
                        WHEN 8211 THEN 150 -- – 0x96
                        WHEN 8212 THEN 151 -- — 0x97
                        WHEN 732  THEN 152 -- ˜ 0x98
                        WHEN 8482 THEN 153 -- ™ 0x99
                        WHEN 353  THEN 154 -- š 0x9A
                        WHEN 8250 THEN 155 -- › 0x9B
                        WHEN 339  THEN 156 -- œ 0x9C
                        WHEN 382  THEN 158 -- ž 0x9E
                        WHEN 376  THEN 159 -- Ÿ 0x9F
                        ELSE -1
                    END;
                    IF b >= 0 THEN
                        hex_buf := hex_buf || lpad(to_hex(b), 2, '0');
                    ELSE
                        hex_buf := hex_buf || encode(convert_to(ch, 'UTF8'), 'hex');
                    END IF;
                END IF;
            END LOOP;
            fixed := convert_from(decode(hex_buf, 'hex'), 'UTF8');
            IF fixed IS NOT NULL AND length(fixed) > 0 THEN
                cur := fixed;
            END IF;
        EXCEPTION WHEN OTHERS THEN
            EXIT;
        END;
    END LOOP;

    RETURN cur;
END;
$$;

-- 1a. Repair products mojibake
UPDATE products
SET
    name = pg_temp.safe_fix_utf8_mojibake(name),
    name_bn = pg_temp.safe_fix_utf8_mojibake(name_bn),
    description = pg_temp.safe_fix_utf8_mojibake(description),
    description_bn = pg_temp.safe_fix_utf8_mojibake(description_bn),
    updated_at = now()
WHERE name LIKE '%à¦%' OR name LIKE '%à§%'
   OR name_bn LIKE '%à¦%' OR name_bn LIKE '%à§%'
   OR description LIKE '%à¦%' OR description LIKE '%à§%'
   OR description_bn LIKE '%à¦%' OR description_bn LIKE '%à§%';

-- 1b. Repair product_categories mojibake
UPDATE product_categories
SET
    name = pg_temp.safe_fix_utf8_mojibake(name),
    name_bn = pg_temp.safe_fix_utf8_mojibake(name_bn)
WHERE name LIKE '%à¦%' OR name LIKE '%à§%'
   OR name_bn LIKE '%à¦%' OR name_bn LIKE '%à§%';

-- 1c. Repair merchant_categories mojibake
UPDATE merchant_categories
SET
    name = pg_temp.safe_fix_utf8_mojibake(name),
    name_bn = pg_temp.safe_fix_utf8_mojibake(name_bn),
    description = pg_temp.safe_fix_utf8_mojibake(description),
    description_bn = pg_temp.safe_fix_utf8_mojibake(description_bn)
WHERE name LIKE '%à¦%' OR name LIKE '%à§%'
   OR name_bn LIKE '%à¦%' OR name_bn LIKE '%à§%'
   OR description LIKE '%à¦%' OR description LIKE '%à§%'
   OR description_bn LIKE '%à¦%' OR description_bn LIKE '%à§%';

-- 2. Assign Trolley's uncategorized retail products to clean retail categories
DO $$
DECLARE
    v_trolley_id UUID;
    v_cat_elec UUID;
    v_cat_home UUID;
    v_cat_bakery UUID;
    v_cat_bev UUID;
    v_cat_snacks UUID;
    v_cat_household UUID;
    v_cat_apparel UUID;
BEGIN
    SELECT id INTO v_trolley_id
    FROM merchants
    WHERE deleted_at IS NULL AND LOWER(business_name) = 'trolley'
    ORDER BY created_at ASC
    LIMIT 1;

    IF v_trolley_id IS NOT NULL THEN
        -- Helper upsert per category name
        SELECT id INTO v_cat_elec FROM product_categories WHERE merchant_id = v_trolley_id AND LOWER(name) = 'electronics & accessories' LIMIT 1;
        IF v_cat_elec IS NULL THEN
            v_cat_elec := gen_random_uuid();
            INSERT INTO product_categories (id, merchant_id, name, slug, sort_order, is_active, created_by_role)
            VALUES (v_cat_elec, v_trolley_id, 'Electronics & Accessories', 'electronics-accessories', 1, true, 'admin');
        END IF;

        SELECT id INTO v_cat_home FROM product_categories WHERE merchant_id = v_trolley_id AND LOWER(name) = 'home & living' LIMIT 1;
        IF v_cat_home IS NULL THEN
            v_cat_home := gen_random_uuid();
            INSERT INTO product_categories (id, merchant_id, name, slug, sort_order, is_active, created_by_role)
            VALUES (v_cat_home, v_trolley_id, 'Home & Living', 'home-living', 2, true, 'admin');
        END IF;

        SELECT id INTO v_cat_bakery FROM product_categories WHERE merchant_id = v_trolley_id AND LOWER(name) = 'fresh bakery & deli' LIMIT 1;
        IF v_cat_bakery IS NULL THEN
            v_cat_bakery := gen_random_uuid();
            INSERT INTO product_categories (id, merchant_id, name, slug, sort_order, is_active, created_by_role)
            VALUES (v_cat_bakery, v_trolley_id, 'Fresh Bakery & Deli', 'fresh-bakery-deli', 3, true, 'admin');
        END IF;

        SELECT id INTO v_cat_bev FROM product_categories WHERE merchant_id = v_trolley_id AND LOWER(name) = 'beverages' LIMIT 1;
        IF v_cat_bev IS NULL THEN
            v_cat_bev := gen_random_uuid();
            INSERT INTO product_categories (id, merchant_id, name, slug, sort_order, is_active, created_by_role)
            VALUES (v_cat_bev, v_trolley_id, 'Beverages', 'beverages', 4, true, 'admin');
        END IF;

        SELECT id INTO v_cat_snacks FROM product_categories WHERE merchant_id = v_trolley_id AND LOWER(name) = 'snacks & pantry' LIMIT 1;
        IF v_cat_snacks IS NULL THEN
            v_cat_snacks := gen_random_uuid();
            INSERT INTO product_categories (id, merchant_id, name, slug, sort_order, is_active, created_by_role)
            VALUES (v_cat_snacks, v_trolley_id, 'Snacks & Pantry', 'snacks-pantry', 5, true, 'admin');
        END IF;

        SELECT id INTO v_cat_household FROM product_categories WHERE merchant_id = v_trolley_id AND LOWER(name) = 'household essentials' LIMIT 1;
        IF v_cat_household IS NULL THEN
            v_cat_household := gen_random_uuid();
            INSERT INTO product_categories (id, merchant_id, name, slug, sort_order, is_active, created_by_role)
            VALUES (v_cat_household, v_trolley_id, 'Household Essentials', 'household-essentials', 6, true, 'admin');
        END IF;

        SELECT id INTO v_cat_apparel FROM product_categories WHERE merchant_id = v_trolley_id AND LOWER(name) = 'apparel' LIMIT 1;
        IF v_cat_apparel IS NULL THEN
            v_cat_apparel := gen_random_uuid();
            INSERT INTO product_categories (id, merchant_id, name, slug, sort_order, is_active, created_by_role)
            VALUES (v_cat_apparel, v_trolley_id, 'Apparel', 'apparel', 7, true, 'admin');
        END IF;

        UPDATE products SET category_id = v_cat_elec, updated_at = now()
        WHERE merchant_id = v_trolley_id AND category_id IS NULL AND (LOWER(name) LIKE '%usb%' OR LOWER(name) LIKE '%batter%');

        UPDATE products SET category_id = v_cat_home, updated_at = now()
        WHERE merchant_id = v_trolley_id AND category_id IS NULL AND LOWER(name) LIKE '%flask%';

        UPDATE products SET category_id = v_cat_bakery, updated_at = now()
        WHERE merchant_id = v_trolley_id AND category_id IS NULL AND LOWER(name) LIKE '%sandwich%';

        UPDATE products SET category_id = v_cat_bev, updated_at = now()
        WHERE merchant_id = v_trolley_id AND category_id IS NULL AND LOWER(name) LIKE '%coffee%';

        UPDATE products SET category_id = v_cat_snacks, updated_at = now()
        WHERE merchant_id = v_trolley_id AND category_id IS NULL AND LOWER(name) LIKE '%almond%';

        UPDATE products SET category_id = v_cat_household, updated_at = now()
        WHERE merchant_id = v_trolley_id AND category_id IS NULL AND LOWER(name) LIKE '%wipe%';

        UPDATE products SET category_id = v_cat_apparel, updated_at = now()
        WHERE merchant_id = v_trolley_id AND category_id IS NULL AND LOWER(name) LIKE '%t-shirt%';
    END IF;
END $$;

-- 3. Multi-primary support on merchant_category_map
ALTER TABLE merchant_category_map
    ADD COLUMN IF NOT EXISTS is_primary BOOLEAN NOT NULL DEFAULT false;

CREATE INDEX IF NOT EXISTS idx_merchant_category_map_primary
    ON merchant_category_map (merchant_id, is_primary)
    WHERE is_primary = true;
