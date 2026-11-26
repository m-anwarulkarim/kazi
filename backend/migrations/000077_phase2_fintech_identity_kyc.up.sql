-- ============================================================================
-- Migration 000077: Phase 2 Fintech, Family, Passkeys, EWA, BNPL & KYC Vault
-- ============================================================================

CREATE TABLE IF NOT EXISTS wallet_auto_topup_rules (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wallet_id     UUID NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    is_enabled    BOOLEAN NOT NULL DEFAULT true,
    min_balance   BIGINT NOT NULL,
    topup_amount  BIGINT NOT NULL,
    source_method VARCHAR(30) NOT NULL,
    source_token  VARCHAR(500),
    max_per_day   INT NOT NULL DEFAULT 3,
    today_count   INT NOT NULL DEFAULT 0,
    last_triggered TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_auto_topup_wallet ON wallet_auto_topup_rules(wallet_id) WHERE is_enabled = true;

CREATE TABLE IF NOT EXISTS wallet_savings_pockets (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wallet_id   UUID NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    name        VARCHAR(100) NOT NULL,
    goal_amount BIGINT,
    balance     BIGINT NOT NULL DEFAULT 0,
    emoji       VARCHAR(10) DEFAULT '🎯',
    is_locked   BOOLEAN NOT NULL DEFAULT false,
    target_date DATE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_savings_pocket_wallet ON wallet_savings_pockets(wallet_id);

CREATE TABLE IF NOT EXISTS group_expenses (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    creator_id   UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title        VARCHAR(200) NOT NULL,
    total_amount BIGINT NOT NULL,
    currency     VARCHAR(3) NOT NULL DEFAULT 'BDT',
    split_type   VARCHAR(20) NOT NULL DEFAULT 'equal',
    order_id     UUID,
    status       VARCHAR(20) NOT NULL DEFAULT 'pending',
    settled_at   TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_group_expense_creator ON group_expenses(creator_id);

CREATE TABLE IF NOT EXISTS group_expense_members (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_expense_id UUID NOT NULL REFERENCES group_expenses(id) ON DELETE CASCADE,
    user_id          UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    member_name      VARCHAR(120),
    member_phone     VARCHAR(30),
    share_amount     BIGINT NOT NULL,
    paid_amount      BIGINT NOT NULL DEFAULT 0,
    status           VARCHAR(20) NOT NULL DEFAULT 'pending',
    paid_at          TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_gem_group ON group_expense_members(group_expense_id);
CREATE INDEX IF NOT EXISTS idx_gem_user ON group_expense_members(user_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_gem_unique ON group_expense_members(group_expense_id, user_id);

-- Wallet Round-Up Micro-Savings preferences
ALTER TABLE wallets
    ADD COLUMN IF NOT EXISTS round_up_enabled BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS round_up_pocket_id UUID REFERENCES wallet_savings_pockets(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS round_up_nearest_bdt INT NOT NULL DEFAULT 10;

-- Family member spending tracking & status
ALTER TABLE family_members
    ADD COLUMN IF NOT EXISTS spent_this_month BIGINT NOT NULL DEFAULT 0;

-- Passkey WebAuthn transport metadata
ALTER TABLE user_passkeys
    ADD COLUMN IF NOT EXISTS transports JSONB NOT NULL DEFAULT '[]'::jsonb;

-- KAZI PayLater (BNPL Credit & Installment Plans)
CREATE TABLE IF NOT EXISTS bnpl_accounts (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    credit_limit_paisa BIGINT NOT NULL DEFAULT 500000 CHECK (credit_limit_paisa >= 0),
    used_paisa         BIGINT NOT NULL DEFAULT 0 CHECK (used_paisa >= 0),
    status             VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active','frozen','overdue')),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS bnpl_installments (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    reference_label   VARCHAR(200) NOT NULL,
    principal_paisa   BIGINT NOT NULL CHECK (principal_paisa > 0),
    paid_paisa        BIGINT NOT NULL DEFAULT 0 CHECK (paid_paisa >= 0),
    installment_count INT NOT NULL DEFAULT 3 CHECK (installment_count BETWEEN 1 AND 12),
    paid_installments INT NOT NULL DEFAULT 0,
    next_due_at       TIMESTAMPTZ NOT NULL DEFAULT (now() + interval '30 days'),
    status            VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active','paid','overdue')),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_bnpl_installments_user ON bnpl_installments (user_id, created_at DESC);

-- Rider Earned Wage Access (Instant Advances before scheduled payout cycle)
CREATE TABLE IF NOT EXISTS rider_ewa_advances (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id    UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    amount_paisa BIGINT NOT NULL CHECK (amount_paisa > 0),
    fee_paisa    BIGINT NOT NULL DEFAULT 0,
    net_paisa    BIGINT NOT NULL CHECK (net_paisa > 0),
    status       VARCHAR(20) NOT NULL DEFAULT 'disbursed' CHECK (status IN ('disbursed','repaid')),
    source_note  TEXT,
    disbursed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    repaid_at    TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_rider_ewa_driver ON rider_ewa_advances (driver_id, disbursed_at DESC);
