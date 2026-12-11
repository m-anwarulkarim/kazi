-- 000169_separate_categories_and_cuisines.up.sql
-- Cleanly separates Master Categories (taxonomy_type = 'category') from Food Cuisines (taxonomy_type = 'cuisine')
-- without breaking any existing product, merchant, or commission foreign keys.

-- ============================================================
-- 1. Formalize runtime-only category governance DDL in SQL
-- ============================================================
ALTER TABLE product_categories
    ADD COLUMN IF NOT EXISTS created_by_role    VARCHAR(20) NOT NULL DEFAULT 'merchant',
    ADD COLUMN IF NOT EXISTS is_locked_by_admin BOOLEAN NOT NULL DEFAULT false;

CREATE TABLE IF NOT EXISTS merchant_category_policies (
    merchant_id UUID PRIMARY KEY REFERENCES merchants(id) ON DELETE CASCADE,
    mode        VARCHAR(30) NOT NULL DEFAULT 'inherit',
    note        TEXT,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ============================================================
-- 2. Add taxonomy_type discriminator on merchant_categories
-- ============================================================
ALTER TABLE merchant_categories
    ADD COLUMN IF NOT EXISTS taxonomy_type VARCHAR(20) NOT NULL DEFAULT 'category';

ALTER TABLE merchant_categories
    DROP CONSTRAINT IF EXISTS merchant_categories_taxonomy_type_check;

ALTER TABLE merchant_categories
    ADD CONSTRAINT merchant_categories_taxonomy_type_check
    CHECK (taxonomy_type IN ('category', 'cuisine'));

CREATE INDEX IF NOT EXISTS idx_merchant_categories_taxonomy_vertical
    ON merchant_categories (taxonomy_type, vertical, is_active, sort_order);

-- ============================================================
-- 3. Deterministically classify all existing rows
-- ============================================================

-- 3a. True regional / culinary Cuisines (always food vertical)
UPDATE merchant_categories
SET taxonomy_type = 'cuisine',
    vertical      = 'food'
WHERE lower(slug) IN (
    'bangladeshi', 'bengali', 'mughlai', 'chinese', 'indian', 'thai',
    'italian', 'japanese', 'korean', 'turkish', 'arabic', 'mexican',
    'indo-chinese', 'continental', 'middle-eastern',
    'fast-food', 'street-food', 'bbq-and-grill'
);

-- 3b. True Food Product / Dish Categories
UPDATE merchant_categories
SET taxonomy_type = 'category',
    vertical      = 'food'
WHERE lower(slug) IN (
    'pizza', 'burger', 'biryani', 'sweets', 'dessert-bakery',
    'seafood', 'beverages', 'cafe-tea', 'healthy', 'healthy-diet'
);

-- 3c. Grocery / Mart Product Categories
UPDATE merchant_categories
SET taxonomy_type = 'category',
    vertical      = 'grocery_mart'
WHERE lower(slug) IN ('grocery', 'turbo-mart', 'organic-fresh')
   OR lower(slug) LIKE 'grocery-%'
   OR (lower(slug) LIKE 'mart-%' AND lower(slug) <> 'mart-pharmacy');

-- 3d. Pharmacy Product Categories
UPDATE merchant_categories
SET taxonomy_type = 'category',
    vertical      = 'pharmacy'
WHERE lower(slug) IN ('pharmacy', 'mart-pharmacy')
   OR lower(slug) LIKE 'rx-%'
   OR lower(slug) LIKE 'otc-%'
   OR lower(slug) LIKE 'vitamins-%'
   OR lower(slug) LIKE 'pharmacy-%'
   OR lower(slug) LIKE 'first-aid-%';

-- 3e. Any other non-food row stays a category
UPDATE merchant_categories
SET taxonomy_type = 'category'
WHERE lower(COALESCE(vertical, 'food')) <> 'food';

-- ============================================================
-- 4. Conflict-safe merge of duplicate slugs (bengali -> bangladeshi, healthy -> healthy-diet)
-- ============================================================
DO $$
DECLARE
    v_old_id UUID;
    v_new_id UUID;
BEGIN
    -- Merge duplicate cuisine: bengali -> bangladeshi
    SELECT id INTO v_old_id FROM merchant_categories WHERE lower(slug) = 'bengali' LIMIT 1;
    SELECT id INTO v_new_id FROM merchant_categories WHERE lower(slug) = 'bangladeshi' LIMIT 1;
    IF v_old_id IS NOT NULL AND v_new_id IS NOT NULL AND v_old_id <> v_new_id THEN
        INSERT INTO merchant_category_map (merchant_id, category_id)
        SELECT merchant_id, v_new_id FROM merchant_category_map WHERE category_id = v_old_id
        ON CONFLICT DO NOTHING;
        DELETE FROM merchant_category_map WHERE category_id = v_old_id;

        INSERT INTO product_cuisines (product_id, cuisine_id)
        SELECT product_id, v_new_id FROM product_cuisines WHERE cuisine_id = v_old_id
        ON CONFLICT DO NOTHING;
        DELETE FROM product_cuisines WHERE cuisine_id = v_old_id;

        INSERT INTO cuisine_category_suggestions (cuisine_id, category_name, category_name_bn, sort_order)
        SELECT v_new_id, category_name, category_name_bn, sort_order
        FROM cuisine_category_suggestions WHERE cuisine_id = v_old_id
        ON CONFLICT DO NOTHING;
        DELETE FROM cuisine_category_suggestions WHERE cuisine_id = v_old_id;

        UPDATE merchants SET category_id = v_new_id WHERE category_id = v_old_id;
        UPDATE commission_rules SET category_id = v_new_id WHERE category_id = v_old_id;
        UPDATE product_categories SET master_category_id = v_new_id WHERE master_category_id = v_old_id;
        UPDATE merchant_categories SET parent_id = v_new_id WHERE parent_id = v_old_id;

        DELETE FROM merchant_categories WHERE id = v_old_id;
    END IF;

    -- Merge duplicate food category: healthy -> healthy-diet
    v_old_id := NULL;
    v_new_id := NULL;
    SELECT id INTO v_old_id FROM merchant_categories WHERE lower(slug) = 'healthy' LIMIT 1;
    SELECT id INTO v_new_id FROM merchant_categories WHERE lower(slug) = 'healthy-diet' LIMIT 1;
    IF v_old_id IS NOT NULL AND v_new_id IS NOT NULL AND v_old_id <> v_new_id THEN
        INSERT INTO merchant_category_map (merchant_id, category_id)
        SELECT merchant_id, v_new_id FROM merchant_category_map WHERE category_id = v_old_id
        ON CONFLICT DO NOTHING;
        DELETE FROM merchant_category_map WHERE category_id = v_old_id;

        INSERT INTO product_cuisines (product_id, cuisine_id)
        SELECT product_id, v_new_id FROM product_cuisines WHERE cuisine_id = v_old_id
        ON CONFLICT DO NOTHING;
        DELETE FROM product_cuisines WHERE cuisine_id = v_old_id;

        INSERT INTO cuisine_category_suggestions (cuisine_id, category_name, category_name_bn, sort_order)
        SELECT v_new_id, category_name, category_name_bn, sort_order
        FROM cuisine_category_suggestions WHERE cuisine_id = v_old_id
        ON CONFLICT DO NOTHING;
        DELETE FROM cuisine_category_suggestions WHERE cuisine_id = v_old_id;

        UPDATE merchants SET category_id = v_new_id WHERE category_id = v_old_id;
        UPDATE commission_rules SET category_id = v_new_id WHERE category_id = v_old_id;
        UPDATE product_categories SET master_category_id = v_new_id WHERE master_category_id = v_old_id;
        UPDATE merchant_categories SET parent_id = v_new_id WHERE parent_id = v_old_id;

        DELETE FROM merchant_categories WHERE id = v_old_id;
    END IF;
END $$;

-- ============================================================
-- 5. Clean up any product_categories mistakenly synced from a Cuisine
-- ============================================================
-- 5a. Preserve product -> cuisine association before detaching/cleaning
INSERT INTO product_cuisines (product_id, cuisine_id)
SELECT p.id, pc.master_category_id
FROM products p
JOIN product_categories pc ON pc.id = p.category_id
JOIN merchant_categories mc ON mc.id = pc.master_category_id
WHERE mc.taxonomy_type = 'cuisine'
ON CONFLICT DO NOTHING;

INSERT INTO product_cuisines (product_id, cuisine_id)
SELECT pcl.product_id, pc.master_category_id
FROM product_category_links pcl
JOIN product_categories pc ON pc.id = pcl.category_id
JOIN merchant_categories mc ON mc.id = pc.master_category_id
WHERE mc.taxonomy_type = 'cuisine'
ON CONFLICT DO NOTHING;

-- 5b. Delete empty misplaced product_categories synced from a cuisine
DELETE FROM product_categories pc
WHERE pc.master_category_id IN (
    SELECT id FROM merchant_categories WHERE taxonomy_type = 'cuisine'
)
AND NOT EXISTS (SELECT 1 FROM products p WHERE p.category_id = pc.id)
AND NOT EXISTS (SELECT 1 FROM product_category_links pcl WHERE pcl.category_id = pc.id)
AND NOT EXISTS (SELECT 1 FROM product_categories child WHERE child.parent_id = pc.id);

-- 5c. Detach remaining non-empty rows so zero product FKs break
UPDATE product_categories
SET master_category_id = NULL
WHERE master_category_id IN (
    SELECT id FROM merchant_categories WHERE taxonomy_type = 'cuisine'
);
