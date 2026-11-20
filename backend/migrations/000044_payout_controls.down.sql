DELETE FROM system_settings WHERE key IN (
    'finance.payout_dual_approval_threshold', 'finance.payout_account_hold_hours',
    'finance.merchant_reserve_pct', 'finance.settlement_cycle', 'finance.rider_payout_fee_pct');

DROP TABLE IF EXISTS payout_accounts_seen;
DROP TABLE IF EXISTS payout_approvals;

DROP INDEX IF EXISTS uq_merchant_payout_idem;
DROP INDEX IF EXISTS uq_driver_cashout_idem;
ALTER TABLE merchant_payouts        DROP COLUMN IF EXISTS idempotency_key;
ALTER TABLE driver_cashout_requests DROP COLUMN IF EXISTS idempotency_key;
ALTER TABLE driver_cashout_requests DROP COLUMN IF EXISTS fee;

UPDATE driver_cashout_requests SET status = 'processing' WHERE status = 'awaiting_second_approval';
UPDATE merchant_payouts SET status = 'processing' WHERE status = 'awaiting_second_approval';

ALTER TABLE merchant_payouts DROP CONSTRAINT IF EXISTS merchant_payouts_status_check;
ALTER TABLE merchant_payouts ADD CONSTRAINT merchant_payouts_status_check
    CHECK (status::text = ANY (ARRAY['pending','processing','completed','failed','rejected','cancelled']::text[]));
ALTER TABLE driver_cashout_requests DROP CONSTRAINT IF EXISTS driver_cashout_requests_status_check;
ALTER TABLE driver_cashout_requests ADD CONSTRAINT driver_cashout_requests_status_check
    CHECK (status::text = ANY (ARRAY['pending','processing','completed','failed','cancelled']::text[]));
ALTER TABLE merchant_payouts ALTER COLUMN status TYPE VARCHAR(20);
ALTER TABLE driver_cashout_requests ALTER COLUMN status TYPE VARCHAR(20);
