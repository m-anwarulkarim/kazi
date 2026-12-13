-- Migration 000191: Link merchant-imported external products to sourcing cache & Admin approval queue

ALTER TABLE products
    ADD COLUMN IF NOT EXISTS sourcing_cache_id UUID NULL REFERENCES external_product_cache(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS sourcing_source_url TEXT NULL,
    ADD COLUMN IF NOT EXISTS sourcing_source_domain VARCHAR(255) NULL,
    ADD COLUMN IF NOT EXISTS sourcing_source_cost_minor BIGINT NULL,
    ADD COLUMN IF NOT EXISTS sourcing_markup_pct NUMERIC(5,2) NULL,
    ADD COLUMN IF NOT EXISTS sourcing_approval_status VARCHAR(24) NULL
        CHECK (sourcing_approval_status IN ('pending_review', 'approved', 'rejected')),
    ADD COLUMN IF NOT EXISTS sourcing_rejection_reason TEXT NULL,
    ADD COLUMN IF NOT EXISTS sourcing_reviewed_by UUID NULL,
    ADD COLUMN IF NOT EXISTS sourcing_reviewed_at TIMESTAMPTZ NULL;

CREATE INDEX IF NOT EXISTS idx_products_sourcing_approval_status
    ON products (sourcing_approval_status, created_at DESC)
    WHERE sourcing_approval_status IS NOT NULL AND deleted_at IS NULL;
