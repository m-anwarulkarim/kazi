-- ══════════════════════════════════════════════════════════
-- Migration 030: Merchant Commerce OS features
-- ══════════════════════════════════════════════════════════

-- 1. Merchant Onboarding Applications (KYB)
CREATE TABLE IF NOT EXISTS merchant_onboarding_applications (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id),
    business_name   VARCHAR(200) NOT NULL,
    business_type   VARCHAR(30) NOT NULL DEFAULT 'restaurant',
    trade_license   VARCHAR(100),
    tin_number      VARCHAR(100),
    nid_number      VARCHAR(50),
    bank_name       VARCHAR(100),
    bank_account    VARCHAR(50),
    bank_routing    VARCHAR(20),
    mfs_provider    VARCHAR(20),
    mfs_number      VARCHAR(20),
    documents       JSONB DEFAULT '{}',
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',
    reviewer_id     UUID REFERENCES users(id),
    rejection_reason TEXT,
    reviewed_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_merchant_onboarding_user ON merchant_onboarding_applications(user_id);
CREATE INDEX idx_merchant_onboarding_status ON merchant_onboarding_applications(status);

-- 2. Merchant Payouts / Settlements
CREATE TABLE IF NOT EXISTS merchant_payouts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id     UUID NOT NULL REFERENCES merchants(id),
    amount          BIGINT NOT NULL,
    fee             BIGINT NOT NULL DEFAULT 0,
    net_amount      BIGINT NOT NULL,
    method          VARCHAR(20) NOT NULL DEFAULT 'bank',
    account_number  VARCHAR(50),
    account_name    VARCHAR(100),
    reference_id    VARCHAR(100),
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',
    period_start    DATE,
    period_end      DATE,
    settled_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_merchant_payouts_merchant ON merchant_payouts(merchant_id);
CREATE INDEX idx_merchant_payouts_status ON merchant_payouts(status);

-- 3. Merchant Commission Ledger
CREATE TABLE IF NOT EXISTS merchant_commission_ledger (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id     UUID NOT NULL REFERENCES merchants(id),
    order_id        UUID NOT NULL,
    order_total     BIGINT NOT NULL,
    commission_rate NUMERIC(5,2) NOT NULL,
    commission_amt  BIGINT NOT NULL,
    tax_on_commission BIGINT NOT NULL DEFAULT 0,
    net_to_merchant BIGINT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_commission_ledger_merchant ON merchant_commission_ledger(merchant_id);
CREATE INDEX idx_commission_ledger_order ON merchant_commission_ledger(order_id);

-- 4. Merchant Tax Invoices
CREATE TABLE IF NOT EXISTS merchant_tax_invoices (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id     UUID NOT NULL REFERENCES merchants(id),
    invoice_number  VARCHAR(50) NOT NULL UNIQUE,
    period_start    DATE NOT NULL,
    period_end      DATE NOT NULL,
    total_orders    INT NOT NULL DEFAULT 0,
    gross_sales     BIGINT NOT NULL DEFAULT 0,
    total_commission BIGINT NOT NULL DEFAULT 0,
    total_tax       BIGINT NOT NULL DEFAULT 0,
    net_payable     BIGINT NOT NULL DEFAULT 0,
    pdf_url         VARCHAR(500),
    status          VARCHAR(20) NOT NULL DEFAULT 'generated',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_tax_invoices_merchant ON merchant_tax_invoices(merchant_id);

-- 5. Inventory / Stock Logs
CREATE TABLE IF NOT EXISTS merchant_stock_logs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id      UUID NOT NULL REFERENCES products(id),
    merchant_id     UUID NOT NULL REFERENCES merchants(id),
    change_qty      INT NOT NULL,
    reason          VARCHAR(30) NOT NULL DEFAULT 'manual',
    reference_id    VARCHAR(100),
    notes           TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_stock_logs_product ON merchant_stock_logs(product_id);
CREATE INDEX idx_stock_logs_merchant ON merchant_stock_logs(merchant_id, created_at DESC);

-- 6. Merchant Staff / Roles
CREATE TABLE IF NOT EXISTS merchant_staff (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id     UUID NOT NULL REFERENCES merchants(id),
    user_id         UUID NOT NULL REFERENCES users(id),
    role            VARCHAR(30) NOT NULL DEFAULT 'staff',
    permissions     JSONB DEFAULT '[]',
    is_active       BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(merchant_id, user_id)
);
CREATE INDEX idx_merchant_staff_merchant ON merchant_staff(merchant_id);

-- 7. Merchant Promotions (self-serve)
CREATE TABLE IF NOT EXISTS merchant_promotions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id     UUID NOT NULL REFERENCES merchants(id),
    title           VARCHAR(200) NOT NULL,
    promo_type      VARCHAR(30) NOT NULL DEFAULT 'percentage',
    discount_value  INT NOT NULL,
    min_order       BIGINT DEFAULT 0,
    max_discount    BIGINT,
    usage_limit     INT,
    used_count      INT NOT NULL DEFAULT 0,
    applies_to      VARCHAR(20) NOT NULL DEFAULT 'all',
    product_ids     UUID[],
    category_ids    UUID[],
    starts_at       TIMESTAMPTZ NOT NULL,
    ends_at         TIMESTAMPTZ NOT NULL,
    is_active       BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_merchant_promos_merchant ON merchant_promotions(merchant_id);
CREATE INDEX idx_merchant_promos_active ON merchant_promotions(is_active, starts_at, ends_at);

-- 8. Merchant Review Responses
CREATE TABLE IF NOT EXISTS merchant_review_responses (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    review_id       UUID NOT NULL REFERENCES reviews(id),
    merchant_id     UUID NOT NULL REFERENCES merchants(id),
    response_text   TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(review_id)
);

-- 9. Merchant Analytics Snapshots (daily aggregation)
CREATE TABLE IF NOT EXISTS merchant_analytics_daily (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id     UUID NOT NULL REFERENCES merchants(id),
    snapshot_date   DATE NOT NULL,
    total_orders    INT NOT NULL DEFAULT 0,
    completed_orders INT NOT NULL DEFAULT 0,
    cancelled_orders INT NOT NULL DEFAULT 0,
    gross_revenue   BIGINT NOT NULL DEFAULT 0,
    net_revenue     BIGINT NOT NULL DEFAULT 0,
    commission_paid BIGINT NOT NULL DEFAULT 0,
    avg_order_value BIGINT NOT NULL DEFAULT 0,
    avg_prep_time   INT NOT NULL DEFAULT 0,
    new_customers   INT NOT NULL DEFAULT 0,
    repeat_customers INT NOT NULL DEFAULT 0,
    top_items       JSONB DEFAULT '[]',
    peak_hours      JSONB DEFAULT '[]',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(merchant_id, snapshot_date)
);
CREATE INDEX idx_analytics_daily_merchant ON merchant_analytics_daily(merchant_id, snapshot_date DESC);

-- 10. Add columns to merchants table for extended config
ALTER TABLE merchants ADD COLUMN IF NOT EXISTS auto_accept_orders BOOLEAN DEFAULT false;
ALTER TABLE merchants ADD COLUMN IF NOT EXISTS kds_enabled BOOLEAN DEFAULT false;
ALTER TABLE merchants ADD COLUMN IF NOT EXISTS low_stock_threshold INT DEFAULT 5;
ALTER TABLE merchants ADD COLUMN IF NOT EXISTS payout_method VARCHAR(20) DEFAULT 'bank';
ALTER TABLE merchants ADD COLUMN IF NOT EXISTS payout_schedule VARCHAR(20) DEFAULT 'weekly';
ALTER TABLE merchants ADD COLUMN IF NOT EXISTS holidays JSONB DEFAULT '[]';

-- 11. Add low_stock_alert to products
ALTER TABLE products ADD COLUMN IF NOT EXISTS low_stock_alert BOOLEAN DEFAULT false;
ALTER TABLE products ADD COLUMN IF NOT EXISTS barcode VARCHAR(50);
