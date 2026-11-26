-- ============================================================================
-- Migration 000071: Rider Cash Deposit Intents (Instant Gateway Deposit)
-- The existing `rider_cash_deposit_requests` table is a manual "I'll hand this
-- cash to an admin" declaration that an admin must verify and confirm by hand.
-- This adds a parallel, gateway-verified path: a rider pays their COD cash debt
-- directly via bKash/SSLCommerz, and the gateway's own confirmation (not an
-- admin) is the source of truth, mirroring wallet_topup_intents' proven
-- intent-then-confirm shape (see internal/modules/wallet/topup.go).
-- ============================================================================

CREATE TABLE rider_cash_deposit_intents (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id       UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    amount          BIGINT NOT NULL, -- paisa
    method          VARCHAR(30) NOT NULL, -- 'bkash' | 'sslcommerz'
    status          VARCHAR(20) NOT NULL DEFAULT 'pending', -- pending | completed | failed | cancelled
    payment_ref     VARCHAR(100) NOT NULL UNIQUE, -- 'CASHDEP-' + uuid
    gateway_txn_id  VARCHAR(100),
    confirmed_by    VARCHAR(60),
    failure_reason  TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at      TIMESTAMPTZ NOT NULL,
    completed_at    TIMESTAMPTZ
);

CREATE INDEX idx_rider_cash_deposit_intents_driver_id ON rider_cash_deposit_intents(driver_id);
CREATE INDEX idx_rider_cash_deposit_intents_status ON rider_cash_deposit_intents(status);
