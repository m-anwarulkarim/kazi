-- 000233_background_seek_cache_and_unconfirmed_shipping.down.sql
DELETE FROM system_settings WHERE key IN (
    'sourcing.max_merchant_markup_pct',
    'sourcing.excessive_markup_terms_clause',
    'sourcing.enable_local_cache_first'
);
ALTER TABLE merchants DROP COLUMN IF EXISTS is_platform_affiliate;
DROP INDEX IF EXISTS idx_merchant_seek_tasks_user_role;
DROP INDEX IF EXISTS idx_merchant_seek_tasks_session;
ALTER TABLE merchant_seek_tasks
    DROP COLUMN IF EXISTS session_key,
    DROP COLUMN IF EXISTS image_url,
    DROP COLUMN IF EXISTS search_scope,
    DROP COLUMN IF EXISTS seeker_role;
ALTER TABLE external_product_cache DROP COLUMN IF EXISTS delivery_price_unconfirmed;
DROP INDEX IF EXISTS idx_external_product_cache_title_trgm;
