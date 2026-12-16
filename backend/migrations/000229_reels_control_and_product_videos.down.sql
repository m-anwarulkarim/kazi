-- 000229 down: Revert Reels Control & Product Videos extensions

DELETE FROM system_settings
WHERE key IN (
    'reels.public_feed_mode',
    'reels.require_admin_approval',
    'reels.store_fee_minor',
    'reels.free_store_quota'
);

DROP INDEX IF EXISTS idx_products_reel_id;
ALTER TABLE products
    DROP COLUMN IF EXISTS reel_id,
    DROP COLUMN IF EXISTS video_url;

DROP INDEX IF EXISTS idx_shoppable_reels_primary_product;
DROP INDEX IF EXISTS idx_shoppable_reels_country;
DROP INDEX IF EXISTS idx_shoppable_reels_merchant_status;
DROP INDEX IF EXISTS idx_shoppable_reels_main_feed;

ALTER TABLE shoppable_reels
    DROP CONSTRAINT IF EXISTS shoppable_reels_visibility_check,
    DROP COLUMN IF EXISTS updated_at,
    DROP COLUMN IF EXISTS click_count,
    DROP COLUMN IF EXISTS store_fee_minor,
    DROP COLUMN IF EXISTS primary_product_id,
    DROP COLUMN IF EXISTS country_id,
    DROP COLUMN IF EXISTS pin_order,
    DROP COLUMN IF EXISTS ad_campaign_id,
    DROP COLUMN IF EXISTS is_promoted,
    DROP COLUMN IF EXISTS promotion_requested,
    DROP COLUMN IF EXISTS main_feed_approved,
    DROP COLUMN IF EXISTS visibility;
