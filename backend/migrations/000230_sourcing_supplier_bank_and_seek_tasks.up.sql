-- 000230: Sourcing Supplier Bank Scrutiny & Merchant "Seek Product" Automation
-- Strictly transactional (no CONCURRENTLY) and 100% idempotent.

-- 1. Supplier Website Bank (Quick-Add + Manager Scrutiny + Auto-Lapse History)
CREATE TABLE IF NOT EXISTS sourcing_supplier_websites (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    domain                  VARCHAR(255) UNIQUE NOT NULL,
    display_name            VARCHAR(160) NOT NULL DEFAULT '',
    country_id              UUID REFERENCES countries(id) ON DELETE SET NULL,
    country_code            VARCHAR(8) NOT NULL DEFAULT '',
    priority                INTEGER NOT NULL DEFAULT 10,
    status                  VARCHAR(24) NOT NULL DEFAULT 'temporary_active'
                            CHECK (status IN ('active','temporary_active','lapsed_inactive','rejected')),
    added_by                UUID REFERENCES users(id) ON DELETE SET NULL,
    added_by_role           VARCHAR(32) NOT NULL DEFAULT 'admin',
    confirmed_by            UUID REFERENCES users(id) ON DELETE SET NULL,
    confirmed_at            TIMESTAMPTZ,
    expires_unconfirmed_at  TIMESTAMPTZ,
    lapsed_at               TIMESTAMPTZ,
    notes                   TEXT NOT NULL DEFAULT '',
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_sourcing_suppliers_status_country_prio
    ON sourcing_supplier_websites (status, country_code, priority DESC);

CREATE INDEX IF NOT EXISTS idx_sourcing_suppliers_lapse_due
    ON sourcing_supplier_websites (status, expires_unconfirmed_at)
    WHERE status = 'temporary_active';

-- Seed starter verified active supplier domains
INSERT INTO sourcing_supplier_websites (domain, display_name, country_code, priority, status, added_by_role, confirmed_at, notes)
VALUES
    ('amazon.co.uk', 'Amazon UK', 'GB', 100, 'active', 'system', now(), 'Starter verified UK supplier'),
    ('argos.co.uk', 'Argos UK', 'GB', 95, 'active', 'system', now(), 'Starter verified UK supplier'),
    ('therange.co.uk', 'The Range UK', 'GB', 90, 'active', 'system', now(), 'Starter verified UK supplier'),
    ('temu.com', 'Temu Global', '', 95, 'active', 'system', now(), 'Starter verified global supplier'),
    ('shein.co.uk', 'SHEIN UK', 'GB', 85, 'active', 'system', now(), 'Starter verified UK supplier'),
    ('ebay.co.uk', 'eBay UK', 'GB', 85, 'active', 'system', now(), 'Starter verified UK supplier'),
    ('amazon.com', 'Amazon US', 'US', 100, 'active', 'system', now(), 'Starter verified US supplier'),
    ('daraz.com.bd', 'Daraz Bangladesh', 'BD', 95, 'active', 'system', now(), 'Starter verified BD supplier')
ON CONFLICT (domain) DO NOTHING;

-- Backfill country_id from countries table where country_code matches
UPDATE sourcing_supplier_websites s
SET country_id = c.id
FROM countries c
WHERE s.country_id IS NULL
  AND s.country_code <> ''
  AND UPPER(c.code) = UPPER(s.country_code);

-- 2. Merchant "Seek Product" (SEEK) Multi-Item Background Watchdog Tasks
CREATE TABLE IF NOT EXISTS merchant_seek_tasks (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id     UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    country_id      UUID REFERENCES countries(id) ON DELETE SET NULL,
    query           VARCHAR(240) NOT NULL,
    is_bulk         BOOLEAN NOT NULL DEFAULT false,
    bulk_qty        INTEGER NOT NULL DEFAULT 0,
    status          VARCHAR(24) NOT NULL DEFAULT 'seeking'
                    CHECK (status IN ('seeking','matched','ended','expired')),
    attempt_count   INTEGER NOT NULL DEFAULT 0,
    max_attempts    INTEGER NOT NULL DEFAULT 24,
    next_retry_at   TIMESTAMPTZ,
    last_run_at     TIMESTAMPTZ,
    matched_count   INTEGER NOT NULL DEFAULT 0,
    results_json    JSONB NOT NULL DEFAULT '[]'::jsonb,
    notified_at     TIMESTAMPTZ,
    ended_at        TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_merchant_seek_tasks_merchant
    ON merchant_seek_tasks (merchant_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_merchant_seek_tasks_due
    ON merchant_seek_tasks (status, next_retry_at)
    WHERE status = 'seeking';

-- 3. Admin-Controlled Sourcing Automation & Scrutiny Settings
INSERT INTO system_settings (key, value, description, setting_group)
VALUES
    ('sourcing.supplier_scrutiny_days', '3', 'Days before an unconfirmed temporary_active supplier website auto-lapses to lapsed_inactive (1..30)', 'sourcing'),
    ('sourcing.allow_user_supplier_submit', 'false', 'Allow merchants/customers to suggest a www... supplier domain into temporary scrutiny', 'sourcing'),
    ('sourcing.search_cache_ttl_minutes', '30', 'Smart Redis cache TTL in minutes for external sourcing search results', 'sourcing'),
    ('sourcing.seek_retry_interval_minutes', '15', 'Background retry interval in minutes for Merchant Seek Product watchdog tasks', 'sourcing'),
    ('sourcing.seek_max_attempts', '24', 'Maximum retry attempts per Merchant Seek Product task before expiring', 'sourcing')
ON CONFLICT (key) DO NOTHING;
