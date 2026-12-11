-- 000169_separate_categories_and_cuisines.down.sql

DROP INDEX IF EXISTS idx_merchant_categories_taxonomy_vertical;

ALTER TABLE merchant_categories
    DROP CONSTRAINT IF EXISTS merchant_categories_taxonomy_type_check;

ALTER TABLE merchant_categories
    DROP COLUMN IF EXISTS taxonomy_type;
