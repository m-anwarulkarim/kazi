DELETE FROM system_settings WHERE key IN (
    'dispatch.pre_assign_window_minutes',
    'dispatch.short_hop_max_meters',
    'dispatch.long_hop_min_meters',
    'dispatch.auto_3pl_fallback_enabled',
    'dispatch.return_trip_priority_enabled',
    'dispatch.return_trip_bonus_score',
    'dispatch.cascade_enabled'
);

DROP INDEX IF EXISTS idx_orders_pre_assigned;
ALTER TABLE orders
    DROP CONSTRAINT IF EXISTS orders_dispatch_cascade_tier_check,
    DROP COLUMN IF EXISTS pre_assigned_at,
    DROP COLUMN IF EXISTS pre_assigned_driver_id,
    DROP COLUMN IF EXISTS dispatch_cascade_tier,
    DROP COLUMN IF EXISTS dropoff_zone_id,
    DROP COLUMN IF EXISTS pickup_zone_id,
    DROP COLUMN IF EXISTS cargo_weight_kg;

ALTER TABLE products
    DROP CONSTRAINT IF EXISTS products_weight_kg_check,
    DROP COLUMN IF EXISTS weight_kg;

DROP INDEX IF EXISTS idx_drivers_eta_free;
DROP INDEX IF EXISTS idx_drivers_home_zone;
DROP INDEX IF EXISTS idx_drivers_fleet_merchant;
ALTER TABLE drivers
    DROP CONSTRAINT IF EXISTS drivers_max_weight_kg_check,
    DROP CONSTRAINT IF EXISTS drivers_fleet_type_check,
    DROP COLUMN IF EXISTS eta_free_at,
    DROP COLUMN IF EXISTS current_dropoff_zone_id,
    DROP COLUMN IF EXISTS home_zone_id,
    DROP COLUMN IF EXISTS max_weight_kg,
    DROP COLUMN IF EXISTS merchant_id,
    DROP COLUMN IF EXISTS fleet_type;
