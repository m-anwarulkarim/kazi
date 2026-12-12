-- 000185_seed_production_master_catalog.down.sql
-- Removes only the deterministic KAZI-MC-* production Master Catalog seed rows.

BEGIN;

DELETE FROM master_products
WHERE sku LIKE 'KAZI-MC-%';

COMMIT;
