-- 000180_cleanup_stale_product_cuisines.up.sql
-- Removes legacy product_cuisines links whose target merchant_category was reclassified
-- to taxonomy_type = 'category' (or no longer exists), so editing products never fails
-- cuisine taxonomy validation due to invisible stale IDs.

DELETE FROM product_cuisines pc
WHERE NOT EXISTS (
    SELECT 1
    FROM merchant_categories mc
    WHERE mc.id = pc.cuisine_id
      AND COALESCE(mc.taxonomy_type, 'category') = 'cuisine'
);
