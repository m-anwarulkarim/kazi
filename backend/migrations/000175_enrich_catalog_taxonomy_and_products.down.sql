-- 000174_enrich_catalog_taxonomy_and_products.down.sql
-- Safely removes newly added seed rows without touching pre-existing production data.

DELETE FROM service_items
WHERE slug IN ('convenience-store', 'bakery-cafe');

DELETE FROM merchant_categories
WHERE slug IN (
    'british', 'pakistani', 'american', 'mediterranean', 'vegan-healthy',
    'convenience-ready-meals', 'convenience-cold-drinks',
    'retail-electronics-acc', 'retail-home-living', 'retail-fashion-basics'
);
