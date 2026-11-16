-- ============================================================================
-- Rollback 000004: Drop Merchants & Catalog tables
-- ============================================================================

DROP TABLE IF EXISTS product_addons;
DROP TABLE IF EXISTS product_variant_options;
DROP TABLE IF EXISTS product_variants;
DROP TABLE IF EXISTS products;
DROP TABLE IF EXISTS product_categories;
DROP TABLE IF EXISTS merchant_category_map;
DROP TABLE IF EXISTS merchant_categories;
DROP TABLE IF EXISTS merchants;
