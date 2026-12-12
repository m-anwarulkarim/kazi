-- 000183_master_product_vertical_fields.down.sql
DROP INDEX IF EXISTS idx_products_rx;
DROP INDEX IF EXISTS idx_master_products_rx;

ALTER TABLE products
    DROP COLUMN IF EXISTS warranty_text,
    DROP COLUMN IF EXISTS storage_type,
    DROP COLUMN IF EXISTS dosage_strength,
    DROP COLUMN IF EXISTS generic_name,
    DROP COLUMN IF EXISTS requires_prescription;

ALTER TABLE master_products
    DROP COLUMN IF EXISTS warranty_text,
    DROP COLUMN IF EXISTS storage_type,
    DROP COLUMN IF EXISTS dosage_strength,
    DROP COLUMN IF EXISTS generic_name,
    DROP COLUMN IF EXISTS requires_prescription,
    DROP COLUMN IF EXISTS shelf_life_days,
    DROP COLUMN IF EXISTS spice_level,
    DROP COLUMN IF EXISTS ai_description;
