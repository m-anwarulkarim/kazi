-- 000136_group_order_soft_delete.down.sql
BEGIN;
DROP INDEX IF EXISTS idx_group_orders_deleted_at;
ALTER TABLE group_orders
  DROP COLUMN IF EXISTS deleted_at,
  DROP COLUMN IF EXISTS deleted_by,
  DROP COLUMN IF EXISTS delete_reason;
COMMIT;
