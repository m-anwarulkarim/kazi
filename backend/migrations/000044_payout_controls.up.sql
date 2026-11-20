-- Payout controls: second-approval status, idempotent requests, rider payout fee,
-- admin approval trail and first-seen tracking for new payout accounts.

-- 'awaiting_second_approval' is 24 chars; the original status columns are varchar(20).
ALTER TABLE driver_cashout_requests ALTER COLUMN status TYPE VARCHAR(30);
ALTER TABLE merchant_payouts ALTER COLUMN status TYPE VARCHAR(30);

ALTER TABLE driver_cashout_requests DROP CONSTRAINT IF EXISTS driver_cashout_requests_status_check;
ALTER TABLE driver_cashout_requests ADD CONSTRAINT driver_cashout_requests_status_check
    CHECK (status::text = ANY (ARRAY['pending','processing','awaiting_second_approval','completed','failed','cancelled']::text[]));

ALTER TABLE merchant_payouts DROP CONSTRAINT IF EXISTS merchant_payouts_status_check;
ALTER TABLE merchant_payouts ADD CONSTRAINT merchant_payouts_status_check
    CHECK (status::text = ANY (ARRAY['pending','processing','awaiting_second_approval','completed','failed','rejected','cancelled']::text[]));

ALTER TABLE driver_cashout_requests ADD COLUMN IF NOT EXISTS fee BIGINT NOT NULL DEFAULT 0;
ALTER TABLE driver_cashout_requests ADD COLUMN IF NOT EXISTS idempotency_key VARCHAR(100);
ALTER TABLE merchant_payouts        ADD COLUMN IF NOT EXISTS idempotency_key VARCHAR(100);

CREATE UNIQUE INDEX IF NOT EXISTS uq_driver_cashout_idem
    ON driver_cashout_requests (driver_id, idempotency_key) WHERE idempotency_key IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_merchant_payout_idem
    ON merchant_payouts (merchant_id, idempotency_key) WHERE idempotency_key IS NOT NULL;

CREATE TABLE IF NOT EXISTS payout_approvals (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payout_kind  VARCHAR(10) NOT NULL CHECK (payout_kind IN ('rider', 'merchant')),
    payout_id    UUID NOT NULL,
    admin_id     UUID NOT NULL,
    action       VARCHAR(10) NOT NULL CHECK (action IN ('approve', 'reject')),
    note         TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (payout_kind, payout_id, admin_id, action)
);
CREATE INDEX IF NOT EXISTS idx_payout_approvals_payout ON payout_approvals (payout_kind, payout_id);

CREATE TABLE IF NOT EXISTS payout_accounts_seen (
    owner_kind     VARCHAR(10) NOT NULL CHECK (owner_kind IN ('rider', 'merchant')),
    owner_id       UUID NOT NULL,
    method         VARCHAR(20) NOT NULL,
    account_number VARCHAR(50) NOT NULL,
    first_seen_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (owner_kind, owner_id, method, account_number)
);

INSERT INTO system_settings (key, value, setting_group)
SELECT k, v, 'finance' FROM (VALUES
    ('finance.payout_dual_approval_threshold', '2000000'),
    ('finance.payout_account_hold_hours', '24'),
    ('finance.merchant_reserve_pct', '0'),
    ('finance.settlement_cycle', 'weekly'),
    ('finance.rider_payout_fee_pct', '0')
) AS s(k, v)
WHERE NOT EXISTS (SELECT 1 FROM system_settings x WHERE x.key = s.k);
