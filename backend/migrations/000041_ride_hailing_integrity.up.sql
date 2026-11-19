-- Migration 000041: Ride Hailing Integrity & Pricing Configurations

-- 1. Enforce at the DB level that a passenger can only have at most 1 active ride at any time
CREATE UNIQUE INDEX IF NOT EXISTS idx_ride_trips_one_active_per_rider
ON ride_trips(rider_id)
WHERE status IN ('requested', 'accepted', 'driver_arriving', 'in_progress');

-- 2. Seed realistic base and per-km pricing configs for all 4 ride vehicle types
INSERT INTO pricing_configs (id, name, config_type, base_fare, per_km_rate, per_min_rate, min_fare, rain_multiplier, night_multiplier, peak_multiplier, is_active, created_at, updated_at)
VALUES
('bb000000-0000-0000-0000-000000000001', 'বাইক এক্সপ্রেস রেগুলার', 'ride_bike', 3000, 1500, 100, 4000, 1.20, 1.15, 1.30, true, now(), now()),
('bb000000-0000-0000-0000-000000000002', 'কমফোর্ট এসি কার', 'ride_car', 7000, 2500, 200, 10000, 1.20, 1.15, 1.30, true, now(), now()),
('bb000000-0000-0000-0000-000000000003', 'এক্সিকিউটিভ প্রিমিয়াম সেডান', 'ride_premium', 12000, 4000, 300, 18000, 1.20, 1.15, 1.30, true, now(), now()),
('bb000000-0000-0000-0000-000000000004', 'ম্যাক্স শাটল (৬ সিট)', 'ride_shuttle', 15000, 3500, 250, 20000, 1.20, 1.15, 1.30, true, now(), now())
ON CONFLICT (id) DO UPDATE SET
    base_fare = EXCLUDED.base_fare,
    per_km_rate = EXCLUDED.per_km_rate,
    min_fare = EXCLUDED.min_fare,
    is_active = true,
    updated_at = now();
