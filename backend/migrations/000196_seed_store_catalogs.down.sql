-- 000196_seed_store_catalogs.down.sql
-- Removes ONLY the products inserted by 000196_seed_store_catalogs.up.sql (identified by KAZI-SEED196-% SKU).

DELETE FROM products WHERE sku LIKE 'KAZI-SEED196-%';
