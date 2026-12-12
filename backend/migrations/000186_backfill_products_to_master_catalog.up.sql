-- 000186_backfill_products_to_master_catalog.up.sql
-- Idempotently links every active unlinked store product (master_product_id IS NULL) to a
-- matching master_products row or creates a new master_products record carrying its images,
-- master_category_id, pricing, currency, and vertical attributes.

BEGIN;

DO $$
DECLARE
    rec RECORD;
    v_vertical TEXT;
    v_master_cat_id UUID;
    v_mp_id UUID;
    v_existing_imgs VARCHAR(500)[];
BEGIN
    FOR rec IN
        SELECT
            p.id,
            p.merchant_id,
            p.category_id,
            p.name,
            p.name_bn,
            p.brand,
            p.sku,
            p.barcode,
            p.description,
            p.ai_description,
            COALESCE(p.image_urls, '{}'::varchar[]) AS image_urls,
            COALESCE(p.price, 0) AS price,
            COALESCE(NULLIF(UPPER(BTRIM(p.currency)), ''), 'BDT') AS currency,
            p.unit,
            p.unit_value,
            COALESCE(p.dietary_tags, '{}'::varchar[]) AS dietary_tags,
            COALESCE(p.allergens, '{}'::varchar[]) AS allergens,
            p.spice_level,
            p.shelf_life_days,
            COALESCE(p.requires_prescription, false) AS requires_prescription,
            p.generic_name,
            p.dosage_strength,
            p.storage_type,
            p.warranty_text,
            COALESCE(m.business_type, '') AS business_type
        FROM products p
        JOIN merchants m ON m.id = p.merchant_id
        WHERE p.master_product_id IS NULL
          AND p.deleted_at IS NULL
          AND p.archived_at IS NULL
          AND BTRIM(COALESCE(p.name, '')) <> ''
        ORDER BY p.created_at ASC
    LOOP
        v_vertical := CASE LOWER(BTRIM(rec.business_type))
            WHEN 'restaurant' THEN 'food'
            WHEN 'cafe' THEN 'food'
            WHEN 'cafe_tea' THEN 'food'
            WHEN 'bakery' THEN 'food'
            WHEN 'cloud_kitchen' THEN 'food'
            WHEN 'food' THEN 'food'
            WHEN 'dessert' THEN 'food'
            WHEN 'sweet_shop' THEN 'food'
            WHEN 'fast_food' THEN 'food'
            WHEN 'coffee' THEN 'food'
            WHEN 'pharmacy' THEN 'pharmacy'
            WHEN 'medical' THEN 'pharmacy'
            WHEN 'healthcare' THEN 'pharmacy'
            WHEN 'medicine' THEN 'pharmacy'
            WHEN 'grocery' THEN 'grocery_mart'
            WHEN 'supermarket' THEN 'grocery_mart'
            WHEN 'super_store' THEN 'grocery_mart'
            WHEN 'superstore' THEN 'grocery_mart'
            WHEN 'mart' THEN 'grocery_mart'
            WHEN 'grocery_mart' THEN 'grocery_mart'
            WHEN 'fresh_market' THEN 'grocery_mart'
            WHEN 'meat_fish' THEN 'grocery_mart'
            WHEN 'dark_store' THEN 'grocery_mart'
            WHEN 'convenience' THEN 'retail'
            WHEN 'convenience_store' THEN 'retail'
            WHEN 'corner_shop' THEN 'retail'
            WHEN 'retail' THEN 'retail'
            WHEN 'retail_shop' THEN 'retail'
            WHEN 'fashion' THEN 'fashion'
            WHEN 'apparel' THEN 'fashion'
            WHEN 'clothing' THEN 'fashion'
            WHEN 'electronics' THEN 'electronics'
            WHEN 'gadgets' THEN 'electronics'
            WHEN 'tech' THEN 'electronics'
            ELSE COALESCE(NULLIF(LOWER(BTRIM(rec.business_type)), ''), 'grocery_mart')
        END;

        -- 1. Try to match existing active master_product by (vertical, name)
        v_mp_id := NULL;
        v_existing_imgs := NULL;
        SELECT mp.id, mp.images
          INTO v_mp_id, v_existing_imgs
          FROM master_products mp
         WHERE mp.is_active = true
           AND LOWER(mp.vertical) = v_vertical
           AND LOWER(BTRIM(mp.name)) = LOWER(BTRIM(rec.name))
         ORDER BY mp.created_at ASC
         LIMIT 1;

        IF v_mp_id IS NOT NULL THEN
            -- Backfill image on matched master_product if it had none
            IF (v_existing_imgs IS NULL OR array_length(v_existing_imgs, 1) IS NULL)
               AND array_length(rec.image_urls, 1) > 0 THEN
                UPDATE master_products
                   SET images = rec.image_urls,
                       updated_at = now()
                 WHERE id = v_mp_id;
            END IF;

            UPDATE products
               SET master_product_id = v_mp_id
             WHERE id = rec.id;
            CONTINUE;
        END IF;

        -- 2. Resolve master_category_id from product_categories or merchant_categories fallback
        v_master_cat_id := NULL;
        IF rec.category_id IS NOT NULL THEN
            SELECT pc.master_category_id
              INTO v_master_cat_id
              FROM product_categories pc
             WHERE pc.id = rec.category_id
             LIMIT 1;

            IF v_master_cat_id IS NULL THEN
                SELECT mc.id
                  INTO v_master_cat_id
                  FROM product_categories pc
                  JOIN merchant_categories mc
                    ON mc.is_active = true
                   AND COALESCE(mc.taxonomy_type, 'category') = 'category'
                   AND LOWER(COALESCE(mc.vertical, '')) = v_vertical
                   AND (LOWER(mc.name) = LOWER(pc.name) OR LOWER(mc.slug) = LOWER(COALESCE(pc.slug, '')))
                 WHERE pc.id = rec.category_id
                 LIMIT 1;
            END IF;
        END IF;

        -- 3. Insert new master_product and link product
        v_mp_id := gen_random_uuid();
        INSERT INTO master_products (
            id, master_category_id, vertical, service_slug, name, name_bn,
            brand, sku, barcode, description, ai_description, images,
            default_price, currency, unit, unit_value,
            dietary_tags, allergens, spice_level, shelf_life_days,
            requires_prescription, generic_name, dosage_strength, storage_type, warranty_text,
            is_active, created_at, updated_at
        ) VALUES (
            v_mp_id, v_master_cat_id, v_vertical, NULLIF(LOWER(BTRIM(rec.business_type)), ''),
            rec.name, rec.name_bn, rec.brand, rec.sku, rec.barcode,
            rec.description, rec.ai_description, rec.image_urls,
            rec.price, rec.currency, rec.unit, rec.unit_value,
            rec.dietary_tags, rec.allergens, rec.spice_level, rec.shelf_life_days,
            rec.requires_prescription, rec.generic_name, rec.dosage_strength, rec.storage_type, rec.warranty_text,
            true, now(), now()
        );

        UPDATE products
           SET master_product_id = v_mp_id
         WHERE id = rec.id;
    END LOOP;
END $$;

COMMIT;
