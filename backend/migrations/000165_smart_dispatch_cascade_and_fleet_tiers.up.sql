-- 000165_smart_dispatch_cascade_and_fleet_tiers.up.sql
-- Batch 4: 3-Color Rider Live Maps & Smart Dispatch Cascade Engine

-- 1. Extend drivers
ALTER TABLE drivers
    ADD COLUMN IF NOT EXISTS fleet_type VARCHAR(20) NOT NULL DEFAULT 'kazi_system',
    ADD COLUMN IF NOT EXISTS merchant_id UUID REFERENCES merchants(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS max_weight_kg NUMERIC(6,2) NOT NULL DEFAULT 10.00,
    ADD COLUMN IF NOT EXISTS home_zone_id UUID REFERENCES zones(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS current_dropoff_zone_id UUID REFERENCES zones(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS eta_free_at TIMESTAMPTZ;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'drivers_fleet_type_check') THEN
        ALTER TABLE drivers
            ADD CONSTRAINT drivers_fleet_type_check
            CHECK (fleet_type IN ('merchant_own', 'kazi_system', 'third_party'));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'drivers_max_weight_kg_check') THEN
        ALTER TABLE drivers
            ADD CONSTRAINT drivers_max_weight_kg_check
            CHECK (max_weight_kg > 0);
    END IF;
END $$;

-- Backfill max_weight_kg by vehicle_type
UPDATE drivers
SET max_weight_kg = CASE LOWER(COALESCE(vehicle_type, ''))
    WHEN 'bicycle' THEN 5.00
    WHEN 'ev_bike' THEN 8.00
    WHEN 'motorcycle' THEN 10.00
    WHEN 'car' THEN 35.00
    WHEN 'ev_car' THEN 35.00
    WHEN 'van' THEN 150.00
    WHEN 'truck' THEN 500.00
    ELSE 10.00
END
WHERE max_weight_kg = 10.00;

-- Backfill home_zone_id from zone_id
UPDATE drivers
SET home_zone_id = COALESCE(home_zone_id, zone_id)
WHERE home_zone_id IS NULL AND zone_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_drivers_fleet_merchant ON drivers(fleet_type, merchant_id, status);
CREATE INDEX IF NOT EXISTS idx_drivers_home_zone ON drivers(home_zone_id) WHERE home_zone_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_drivers_eta_free ON drivers(eta_free_at) WHERE eta_free_at IS NOT NULL;

-- 2. Extend products & orders
ALTER TABLE products
    ADD COLUMN IF NOT EXISTS weight_kg NUMERIC(6,2) NOT NULL DEFAULT 0.50;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'products_weight_kg_check') THEN
        ALTER TABLE products
            ADD CONSTRAINT products_weight_kg_check
            CHECK (weight_kg >= 0);
    END IF;
END $$;

ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS cargo_weight_kg NUMERIC(6,2) NOT NULL DEFAULT 1.00,
    ADD COLUMN IF NOT EXISTS pickup_zone_id UUID REFERENCES zones(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS dropoff_zone_id UUID REFERENCES zones(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS dispatch_cascade_tier VARCHAR(24) NOT NULL DEFAULT 'kazi_system',
    ADD COLUMN IF NOT EXISTS pre_assigned_driver_id UUID REFERENCES drivers(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS pre_assigned_at TIMESTAMPTZ;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'orders_dispatch_cascade_tier_check') THEN
        ALTER TABLE orders
            ADD CONSTRAINT orders_dispatch_cascade_tier_check
            CHECK (dispatch_cascade_tier IN ('merchant_own', 'kazi_system', 'third_party', 'admin_fallback'));
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_orders_pre_assigned ON orders(pre_assigned_driver_id) WHERE pre_assigned_driver_id IS NOT NULL;

-- 3. Seed Smart Dispatch settings in system_settings (group 'dispatch')
INSERT INTO system_settings (id, key, value, setting_group, description, created_at, updated_at) VALUES
(gen_random_uuid(), 'dispatch.pre_assign_window_minutes', '7', 'dispatch', 'Minutes before active dropoff ETA when a busy rider becomes eligible for pre-assignment (5-10 min)', now(), now()),
(gen_random_uuid(), 'dispatch.short_hop_max_meters', '200', 'dispatch', 'Maximum route distance in meters for short-hop bicycle/ev_bike preference (150-200m)', now(), now()),
(gen_random_uuid(), 'dispatch.long_hop_min_meters', '3000', 'dispatch', 'Minimum route distance in meters for long-hop car/motorcycle preference', now(), now()),
(gen_random_uuid(), 'dispatch.auto_3pl_fallback_enabled', 'true', 'dispatch', 'Enable automatic Tier 3 (3PL/API) fallback when Merchant Own and KAZI riders are unavailable', now(), now()),
(gen_random_uuid(), 'dispatch.return_trip_priority_enabled', 'true', 'dispatch', 'Prioritize cross-zone riders heading back toward their home zone', now(), now()),
(gen_random_uuid(), 'dispatch.return_trip_bonus_score', '35', 'dispatch', 'Score bonus granted to riders taking a return-home trip across zones', now(), now()),
(gen_random_uuid(), 'dispatch.cascade_enabled', 'true', 'dispatch', 'Enable 4-tier Smart Dispatch Cascade (Merchant Own -> KAZI System -> 3PL -> Admin Fallback)', now(), now())
ON CONFLICT (key) DO NOTHING;
