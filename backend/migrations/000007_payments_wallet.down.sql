-- ============================================================================
-- Rollback 000007: Drop Payments & Wallet tables
-- ============================================================================

DROP TABLE IF EXISTS wallet_transactions;
DROP TABLE IF EXISTS wallets;
DROP TABLE IF EXISTS refunds;
DROP TABLE IF EXISTS payments;
