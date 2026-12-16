-- 000230 down: Revert Sourcing Supplier Bank & Merchant Seek Tasks

DELETE FROM system_settings
WHERE key IN (
    'sourcing.supplier_scrutiny_days',
    'sourcing.allow_user_supplier_submit',
    'sourcing.search_cache_ttl_minutes',
    'sourcing.seek_retry_interval_minutes',
    'sourcing.seek_max_attempts'
);

DROP INDEX IF EXISTS idx_merchant_seek_tasks_due;
DROP INDEX IF EXISTS idx_merchant_seek_tasks_merchant;
DROP TABLE IF EXISTS merchant_seek_tasks;

DROP INDEX IF EXISTS idx_sourcing_suppliers_lapse_due;
DROP INDEX IF EXISTS idx_sourcing_suppliers_status_country_prio;
DROP TABLE IF EXISTS sourcing_supplier_websites;
