-- Migration 000072 Rollback
DROP INDEX IF EXISTS idx_referrals_status_payout;
DROP INDEX IF EXISTS idx_referrals_created_at;
ALTER TABLE referrals DROP COLUMN IF EXISTS payout_reference;
ALTER TABLE referrals DROP COLUMN IF EXISTS payout_notes;
ALTER TABLE referrals DROP COLUMN IF EXISTS paid_by;
