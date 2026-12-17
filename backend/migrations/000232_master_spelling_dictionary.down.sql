-- 000232_master_spelling_dictionary.down.sql
DELETE FROM system_settings WHERE key IN ('catalog.spelling_ai_mode', 'catalog.auto_register_canonical_master');
DROP INDEX IF EXISTS idx_catalog_spelling_cache_canonical_trgm;
DROP TABLE IF EXISTS catalog_spelling_cache;
DROP INDEX IF EXISTS idx_master_products_lower_name;
DROP INDEX IF EXISTS idx_master_products_name_trgm;
ALTER TABLE master_products DROP COLUMN IF EXISTS short_name;
