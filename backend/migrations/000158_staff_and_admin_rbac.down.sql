-- 000158_staff_and_admin_rbac.down.sql

DROP TABLE IF EXISTS admin_user_access;

DROP INDEX IF EXISTS idx_merchant_staff_status;
DROP INDEX IF EXISTS idx_merchant_staff_user_id;
DROP INDEX IF EXISTS uq_merchant_staff_invite_token;
DROP INDEX IF EXISTS uq_merchant_staff_pending_email;
DROP INDEX IF EXISTS uq_merchant_staff_merchant_user;

ALTER TABLE merchant_staff
    DROP COLUMN IF EXISTS last_active_at,
    DROP COLUMN IF EXISTS accepted_at,
    DROP COLUMN IF EXISTS invite_expires_at,
    DROP COLUMN IF EXISTS invite_token,
    DROP COLUMN IF EXISTS invited_phone,
    DROP COLUMN IF EXISTS invited_email,
    DROP COLUMN IF EXISTS invited_by,
    DROP COLUMN IF EXISTS status;
