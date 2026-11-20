-- Indexes for the unified /admin/bookings feed (orders + ride_trips + parcel_orders).
-- orders already has idx_orders_created_id_desc (000048); ride_trips has idx_ride_created.
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE INDEX IF NOT EXISTS idx_parcel_orders_created_id_desc ON parcel_orders (created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_ride_trips_created_id_desc ON ride_trips (created_at DESC, id DESC);

-- "needs a rider" lookups (headline card + Awaiting Rider filter)
CREATE INDEX IF NOT EXISTS idx_parcel_orders_unassigned ON parcel_orders (created_at DESC)
    WHERE driver_id IS NULL AND status NOT IN ('delivered', 'cancelled');
CREATE INDEX IF NOT EXISTS idx_ride_trips_unassigned ON ride_trips (created_at DESC)
    WHERE driver_id IS NULL AND status NOT IN ('completed', 'cancelled');

-- ILIKE '%term%' search on the fields admins actually type
CREATE INDEX IF NOT EXISTS idx_parcel_orders_tracking_trgm ON parcel_orders USING gin (tracking_code gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_parcel_orders_sender_phone_trgm ON parcel_orders USING gin (sender_phone gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_parcel_orders_sender_name_trgm ON parcel_orders USING gin (sender_name gin_trgm_ops);
