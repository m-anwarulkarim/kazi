DROP INDEX IF EXISTS idx_rider_ewa_driver;
DROP TABLE IF EXISTS rider_ewa_advances;

DROP INDEX IF EXISTS idx_bnpl_installments_user;
DROP TABLE IF EXISTS bnpl_installments;
DROP TABLE IF EXISTS bnpl_accounts;

ALTER TABLE user_passkeys DROP COLUMN IF EXISTS transports;
ALTER TABLE family_members DROP COLUMN IF EXISTS spent_this_month;
ALTER TABLE wallets
    DROP COLUMN IF EXISTS round_up_nearest_bdt,
    DROP COLUMN IF EXISTS round_up_pocket_id,
    DROP COLUMN IF EXISTS round_up_enabled;

DROP TABLE IF EXISTS group_expense_members;
DROP TABLE IF EXISTS group_expenses;
DROP TABLE IF EXISTS wallet_savings_pockets;
DROP TABLE IF EXISTS wallet_auto_topup_rules;
