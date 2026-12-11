-- 000175_master_catalog_and_sku_variants.down.sql

ALTER TABLE order_items
    DROP COLUMN IF EXISTS variant_name,
    DROP COLUMN IF EXISTS variant_id;

DROP INDEX IF EXISTS idx_product_sku_variants_barcode;
DROP INDEX IF EXISTS idx_product_sku_variants_product_id;
DROP TABLE IF EXISTS product_sku_variants;

DROP INDEX IF EXISTS idx_products_merchant_master_unique;
ALTER TABLE products
    DROP COLUMN IF EXISTS master_product_id;

DROP INDEX IF EXISTS idx_master_products_barcode;
DROP INDEX IF EXISTS idx_master_products_vertical_active;
DROP TABLE IF EXISTS master_products;
