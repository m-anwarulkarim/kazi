-- ============================================================================
-- Migration 000018: Corporate & B2B (2 tables)
-- ============================================================================

-- 1. corporate_accounts
CREATE TABLE corporate_accounts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_name    VARCHAR(200) NOT NULL,
    contact_user_id UUID REFERENCES users(id),
    tax_id          VARCHAR(100),
    billing_email   VARCHAR(255),
    monthly_budget  BIGINT,
    payment_terms   INTEGER DEFAULT 30,
    status          VARCHAR(20) DEFAULT 'active',
    config          JSONB,
    created_at      TIMESTAMPTZ DEFAULT now()
);

-- 2. corporate_employees
CREATE TABLE corporate_employees (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    corporate_id        UUID NOT NULL REFERENCES corporate_accounts(id) ON DELETE CASCADE,
    user_id             UUID NOT NULL REFERENCES users(id),
    department          VARCHAR(100),
    cost_center         VARCHAR(50),
    daily_allowance     BIGINT,
    monthly_allowance   BIGINT,
    spent_this_month    BIGINT DEFAULT 0,
    is_active           BOOLEAN DEFAULT true,
    created_at          TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_corporate_employees_corporate_id ON corporate_employees(corporate_id);
CREATE INDEX idx_corporate_employees_user_id ON corporate_employees(user_id);
