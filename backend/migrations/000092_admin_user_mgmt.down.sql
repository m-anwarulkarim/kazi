DROP INDEX IF EXISTS idx_audit_logs_user;
DROP INDEX IF EXISTS idx_audit_logs_recent;
DROP TABLE IF EXISTS user_force_password_change;
-- Leave user_sessions in place (may have real sessions).
