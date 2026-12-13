DROP INDEX IF EXISTS idx_products_sourcing_approval_status;

ALTER TABLE products
    DROP COLUMN IF EXISTS sourcing_reviewed_at,
    DROP COLUMN IF EXISTS sourcing_reviewed_by,
    DROP COLUMN IF EXISTS sourcing_rejection_reason,
    DROP COLUMN IF EXISTS sourcing_approval_status,
    DROP COLUMN IF EXISTS sourcing_markup_pct,
    DROP COLUMN IF EXISTS sourcing_source_cost_minor,
    DROP COLUMN IF EXISTS sourcing_source_domain,
    DROP COLUMN IF EXISTS sourcing_source_url,
    DROP COLUMN IF EXISTS sourcing_cache_id;
