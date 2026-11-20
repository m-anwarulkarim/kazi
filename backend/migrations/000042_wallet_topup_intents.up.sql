-- Migration 000042: wallet top-up intents (money is credited only after verified confirmation)
CREATE TABLE IF NOT EXISTS wallet_topup_intents (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    amount         BIGINT NOT NULL CHECK (amount > 0),
    method         VARCHAR(30) NOT NULL,
    status         VARCHAR(20) NOT NULL DEFAULT 'pending'
                   CHECK (status IN ('pending','completed','failed','cancelled')),
    payment_ref    VARCHAR(100) NOT NULL UNIQUE,
    gateway_txn_id VARCHAR(100),
    confirmed_by   VARCHAR(60),
    failure_reason TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at     TIMESTAMPTZ NOT NULL,
    completed_at   TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_wallet_topup_gateway_txn
    ON wallet_topup_intents(gateway_txn_id) WHERE gateway_txn_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_wallet_topup_user_status ON wallet_topup_intents(user_id, status);
