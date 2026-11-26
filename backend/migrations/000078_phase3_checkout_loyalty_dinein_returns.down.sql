DROP INDEX IF EXISTS idx_user_challenge_unique;
ALTER TABLE loyalty_accounts DROP COLUMN IF EXISTS family_pooled;

DROP INDEX IF EXISTS idx_orders_checkout_group;
ALTER TABLE orders
    DROP COLUMN IF EXISTS quick_edited_at,
    DROP COLUMN IF EXISTS checkout_group_id,
    DROP COLUMN IF EXISTS curbside_vehicle,
    DROP COLUMN IF EXISTS table_number;

DROP TABLE IF EXISTS table_reservations;
DROP TABLE IF EXISTS return_shipments;
