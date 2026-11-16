-- ============================================================================
-- Migration 000017: Finance & Ledger (3 tables)
-- ============================================================================

-- 1. ledger_entries (partitioned by month)
CREATE TABLE ledger_entries (
    id              UUID NOT NULL DEFAULT gen_random_uuid(),
    entity_type     VARCHAR(20) NOT NULL CHECK (entity_type IN ('platform','merchant','driver','customer')),
    entity_id       UUID NOT NULL,
    type            VARCHAR(30) NOT NULL,
    debit           BIGINT DEFAULT 0,
    credit          BIGINT DEFAULT 0,
    balance_after   BIGINT NOT NULL,
    currency        VARCHAR(3) DEFAULT 'BDT',
    reference_type  VARCHAR(30),
    reference_id    UUID,
    description     TEXT,
    period_date     DATE NOT NULL,
    created_at      TIMESTAMPTZ DEFAULT now(),

    PRIMARY KEY (id, period_date)
) PARTITION BY RANGE (period_date);

CREATE TABLE ledger_entries_y2026m11 PARTITION OF ledger_entries
    FOR VALUES FROM ('2026-11-01') TO ('2026-12-01');
CREATE TABLE ledger_entries_y2026m12 PARTITION OF ledger_entries
    FOR VALUES FROM ('2026-12-01') TO ('2027-01-01');
CREATE TABLE ledger_entries_y2027m01 PARTITION OF ledger_entries
    FOR VALUES FROM ('2027-01-01') TO ('2027-02-01');

CREATE INDEX idx_ledger_entity ON ledger_entries(entity_type, entity_id);
CREATE INDEX idx_ledger_type ON ledger_entries(type);
CREATE INDEX idx_ledger_reference_id ON ledger_entries(reference_id);
CREATE INDEX idx_ledger_period_date ON ledger_entries(period_date);

-- 2. merchant_settlements
CREATE TABLE merchant_settlements (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id         UUID NOT NULL REFERENCES merchants(id),
    amount              BIGINT NOT NULL,
    commission_amount   BIGINT,
    tax_amount          BIGINT,
    net_amount          BIGINT NOT NULL,
    order_count         INTEGER,
    period_start        DATE,
    period_end          DATE,
    status              VARCHAR(20) CHECK (status IN ('pending','processing','completed','failed')),
    bank_reference      VARCHAR(100),
    processed_at        TIMESTAMPTZ,
    created_at          TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_merchant_settlements_merchant_id ON merchant_settlements(merchant_id);

-- 3. invoices
CREATE TABLE invoices (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_number  VARCHAR(30) UNIQUE NOT NULL,
    entity_type     VARCHAR(20) CHECK (entity_type IN ('merchant','driver','corporate')),
    entity_id       UUID NOT NULL,
    type            VARCHAR(20) CHECK (type IN ('commission','service','subscription','settlement')),
    subtotal        BIGINT,
    tax_amount      BIGINT,
    total_amount    BIGINT,
    currency        VARCHAR(3) DEFAULT 'BDT',
    status          VARCHAR(20) DEFAULT 'draft' CHECK (status IN ('draft','issued','paid','overdue','void')),
    issued_at       TIMESTAMPTZ,
    due_at          TIMESTAMPTZ,
    paid_at         TIMESTAMPTZ,
    pdf_url         VARCHAR(500),
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_invoices_entity ON invoices(entity_type, entity_id);
CREATE INDEX idx_invoices_status ON invoices(status);
