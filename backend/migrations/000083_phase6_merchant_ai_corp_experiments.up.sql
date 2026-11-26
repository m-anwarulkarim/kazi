-- Phase 6: Merchant AI Dynamic Pricing & Waste Reduction, Corporate B2B & Real A/B Experiments

-- 1. Merchant AI Dynamic Pricing & Expiry Waste Reduction
ALTER TABLE products
    ADD COLUMN IF NOT EXISTS expires_at            TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS stock_qty             INTEGER DEFAULT 100,
    ADD COLUMN IF NOT EXISTS auto_surplus_enabled  BOOLEAN DEFAULT false,
    ADD COLUMN IF NOT EXISTS surplus_discount_pct  INTEGER DEFAULT 40;

CREATE TABLE IF NOT EXISTS merchant_dynamic_pricing_rules (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id     UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    product_id      UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    current_price   BIGINT NOT NULL,
    suggested_price BIGINT NOT NULL,
    reason          TEXT NOT NULL,
    demand_score    NUMERIC(5,2) DEFAULT 1.0,
    weather_factor  VARCHAR(40) DEFAULT 'clear',
    status          VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending','applied','dismissed')),
    created_at      TIMESTAMPTZ DEFAULT now(),
    applied_at      TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_merch_dyn_pricing_merchant ON merchant_dynamic_pricing_rules(merchant_id, created_at DESC);

-- 2. Corporate B2B Employees, Allowance Transactions & Monthly Invoices
ALTER TABLE corporate_employees
    ADD COLUMN IF NOT EXISTS email           VARCHAR(255) DEFAULT '',
    ADD COLUMN IF NOT EXISTS full_name       VARCHAR(150) DEFAULT '',
    ADD COLUMN IF NOT EXISTS spent_today     BIGINT DEFAULT 0,
    ADD COLUMN IF NOT EXISTS last_spend_date DATE;

CREATE TABLE IF NOT EXISTS corporate_allowance_txns (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    corporate_id    UUID NOT NULL REFERENCES corporate_accounts(id) ON DELETE CASCADE,
    employee_id     UUID NOT NULL REFERENCES corporate_employees(id) ON DELETE CASCADE,
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    order_id        UUID,
    amount          BIGINT NOT NULL,
    department      VARCHAR(100) DEFAULT '',
    cost_center     VARCHAR(50) DEFAULT '',
    note            TEXT DEFAULT '',
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_corp_allowance_txns_corp ON corporate_allowance_txns(corporate_id, created_at DESC);

CREATE TABLE IF NOT EXISTS corporate_invoices (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    corporate_id    UUID NOT NULL REFERENCES corporate_accounts(id) ON DELETE CASCADE,
    billing_month   VARCHAR(7) NOT NULL, -- YYYY-MM
    total_amount    BIGINT DEFAULT 0,
    status          VARCHAR(20) DEFAULT 'issued' CHECK (status IN ('draft','issued','paid')),
    due_date        TIMESTAMPTZ DEFAULT (now() + interval '30 days'),
    created_at      TIMESTAMPTZ DEFAULT now(),
    UNIQUE(corporate_id, billing_month)
);

-- 3. Real A/B Experiment Bucketing & Conversion Events
ALTER TABLE experiments
    ADD COLUMN IF NOT EXISTS traffic_pct INTEGER DEFAULT 100;

CREATE TABLE IF NOT EXISTS experiment_events (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experiment_id   UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    user_id         UUID REFERENCES users(id) ON DELETE SET NULL,
    variant         VARCHAR(50) NOT NULL,
    event_type      VARCHAR(20) NOT NULL CHECK (event_type IN ('impression','conversion')),
    geo_zone        VARCHAR(100) DEFAULT '',
    revenue         BIGINT DEFAULT 0,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_experiment_events_exp ON experiment_events(experiment_id, variant, event_type);
