DROP INDEX IF EXISTS idx_products_service_id;
ALTER TABLE products DROP COLUMN IF EXISTS service_id;
