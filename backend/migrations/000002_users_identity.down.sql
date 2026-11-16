-- ============================================================================
-- Rollback 000002: Drop Users & Identity tables
-- ============================================================================

DROP TABLE IF EXISTS user_passkeys;
DROP TABLE IF EXISTS family_members;
DROP TABLE IF EXISTS family_accounts;
DROP TABLE IF EXISTS user_sessions;
DROP TABLE IF EXISTS user_addresses;
DROP TABLE IF EXISTS user_profiles;
DROP TABLE IF EXISTS users;
