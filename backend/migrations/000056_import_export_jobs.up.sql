-- Import / export jobs: one row per uploaded import file (preview -> commit).
CREATE TABLE IF NOT EXISTS import_jobs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role            VARCHAR(20) NOT NULL,
    merchant_id     UUID REFERENCES merchants(id) ON DELETE CASCADE,
    dataset         VARCHAR(30) NOT NULL,
    file_name       VARCHAR(255) NOT NULL DEFAULT '',
    status          VARCHAR(20) NOT NULL DEFAULT 'previewed'
                    CHECK (status IN ('previewed','queued','running','done','failed')),
    total_rows      INTEGER NOT NULL DEFAULT 0,
    created_count   INTEGER NOT NULL DEFAULT 0,
    updated_count   INTEGER NOT NULL DEFAULT 0,
    skipped_count   INTEGER NOT NULL DEFAULT 0,
    failed_count    INTEGER NOT NULL DEFAULT 0,
    rows            JSONB NOT NULL DEFAULT '[]'::jsonb,
    errors          JSONB NOT NULL DEFAULT '[]'::jsonb,
    skip_invalid    BOOLEAN NOT NULL DEFAULT false,
    failure_reason  TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    finished_at     TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_import_jobs_user ON import_jobs (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_import_jobs_merchant ON import_jobs (merchant_id, created_at DESC);

-- products upsert key (merchant_id, sku): only where a SKU exists and the row is live
CREATE UNIQUE INDEX IF NOT EXISTS uq_products_merchant_sku
    ON products (merchant_id, sku) WHERE sku IS NOT NULL AND sku <> '' AND deleted_at IS NULL;
-- categories upsert key (merchant_id, lower(name))
CREATE UNIQUE INDEX IF NOT EXISTS uq_product_categories_merchant_name
    ON product_categories (merchant_id, lower(name));
