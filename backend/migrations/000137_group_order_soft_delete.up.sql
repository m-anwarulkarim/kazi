-- 000136_group_order_soft_delete.up.sql
-- Soft-delete support for admin group orders: deleted rows are hidden from the
-- normal list but kept (with who/why/when) so they can be restored from Trash.
BEGIN;

ALTER TABLE group_orders
  ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS deleted_by UUID REFERENCES users(id) ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS delete_reason TEXT;

CREATE INDEX IF NOT EXISTS idx_group_orders_deleted_at ON group_orders (deleted_at);

COMMIT;
