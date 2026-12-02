-- ============================================================================
-- Migration 000114 DOWN: Drop Delivery Group Orders
-- ============================================================================

DROP TRIGGER IF EXISTS trg_group_order_items_updated_at ON group_order_items;
DROP TRIGGER IF EXISTS trg_group_orders_updated_at ON group_orders;
DROP FUNCTION IF EXISTS update_group_orders_updated_at();

DROP TABLE IF EXISTS group_order_payments CASCADE;
DROP TABLE IF EXISTS group_order_items CASCADE;
DROP TABLE IF EXISTS group_order_members CASCADE;
DROP TABLE IF EXISTS group_orders CASCADE;
