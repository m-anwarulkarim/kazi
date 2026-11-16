-- ============================================================================
-- Migration 000007: Payments & Wallet (4 tables)
-- ============================================================================

-- 1. payments (partitioned by month)
CREATE TABLE payments (
    id                  UUID NOT NULL DEFAULT gen_random_uuid(),
    order_id            UUID,
    user_id             UUID NOT NULL REFERENCES users(id),
    amount              BIGINT NOT NULL,
    currency            VARCHAR(3) DEFAULT 'BDT',
    method              VARCHAR(30) NOT NULL
                        CHECK (method IN (
                            'card','wallet','bkash','nagad','cod','bnpl','bank_transfer',
                            'stripe','paypal','apple_pay','google_pay','razorpay','wise','crypto'
                        )),
    gateway             VARCHAR(30),
    gateway_txn_id      VARCHAR(200),
    gateway_response    JSONB,
    status              VARCHAR(20) DEFAULT 'pending'
                        CHECK (status IN ('pending','processing','completed','failed','refunded','partially_refunded')),
    paid_at             TIMESTAMPTZ,
    failed_at           TIMESTAMPTZ,
    failure_reason      TEXT,
    metadata            JSONB,
    created_at          TIMESTAMPTZ DEFAULT now(),
    updated_at          TIMESTAMPTZ DEFAULT now(),

    PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at);

CREATE TABLE payments_y2026m11 PARTITION OF payments
    FOR VALUES FROM ('2026-11-01') TO ('2026-12-01');
CREATE TABLE payments_y2026m12 PARTITION OF payments
    FOR VALUES FROM ('2026-12-01') TO ('2027-01-01');
CREATE TABLE payments_y2027m01 PARTITION OF payments
    FOR VALUES FROM ('2027-01-01') TO ('2027-02-01');

CREATE INDEX idx_payments_order_id ON payments(order_id);
CREATE INDEX idx_payments_user_id ON payments(user_id);
CREATE INDEX idx_payments_status ON payments(status);
CREATE INDEX idx_payments_gateway_txn_id ON payments(gateway_txn_id);
CREATE INDEX idx_payments_created_at ON payments USING BRIN(created_at);

-- 2. refunds
CREATE TABLE refunds (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payment_id          UUID NOT NULL,
    order_id            UUID,
    user_id             UUID NOT NULL REFERENCES users(id),
    amount              BIGINT NOT NULL,
    reason              TEXT,
    status              VARCHAR(20) DEFAULT 'pending'
                        CHECK (status IN ('pending','approved','processing','completed','rejected')),
    approved_by         UUID REFERENCES users(id),
    gateway_refund_id   VARCHAR(200),
    refund_to           VARCHAR(20) CHECK (refund_to IN ('original','wallet')),
    processed_at        TIMESTAMPTZ,
    created_at          TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_refunds_payment_id ON refunds(payment_id);
CREATE INDEX idx_refunds_user_id ON refunds(user_id);

-- 3. wallets
CREATE TABLE wallets (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    balance         BIGINT DEFAULT 0 NOT NULL CHECK (balance >= 0),
    currency        VARCHAR(3) DEFAULT 'BDT',
    is_active       BOOLEAN DEFAULT true,
    pin_hash        VARCHAR(255),
    daily_limit     BIGINT DEFAULT 50000000,
    monthly_limit   BIGINT,
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_wallets_user_id ON wallets(user_id);

-- 4. wallet_transactions (partitioned by month)
CREATE TABLE wallet_transactions (
    id              UUID NOT NULL DEFAULT gen_random_uuid(),
    wallet_id       UUID NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    type            VARCHAR(20) NOT NULL
                    CHECK (type IN ('credit','debit','refund','cashback','bonus','p2p_in','p2p_out','payout','topup')),
    amount          BIGINT NOT NULL,
    balance_after   BIGINT NOT NULL,
    reference_type  VARCHAR(30),
    reference_id    UUID,
    description     TEXT,
    created_at      TIMESTAMPTZ DEFAULT now(),

    PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at);

CREATE TABLE wallet_transactions_y2026m11 PARTITION OF wallet_transactions
    FOR VALUES FROM ('2026-11-01') TO ('2026-12-01');
CREATE TABLE wallet_transactions_y2026m12 PARTITION OF wallet_transactions
    FOR VALUES FROM ('2026-12-01') TO ('2027-01-01');
CREATE TABLE wallet_transactions_y2027m01 PARTITION OF wallet_transactions
    FOR VALUES FROM ('2027-01-01') TO ('2027-02-01');

CREATE INDEX idx_wallet_tx_wallet_id ON wallet_transactions(wallet_id);
CREATE INDEX idx_wallet_tx_type ON wallet_transactions(type);
CREATE INDEX idx_wallet_tx_reference_id ON wallet_transactions(reference_id);
CREATE INDEX idx_wallet_tx_created_at ON wallet_transactions USING BRIN(created_at);
