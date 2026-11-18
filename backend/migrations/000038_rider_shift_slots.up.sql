-- ============================================================================
-- Migration 000038: Rider Scheduled Shift Slots & Shift Bookings + Data Cleanup
-- ============================================================================

-- 1. Scheduled shift slots linked to real delivery zones
CREATE TABLE IF NOT EXISTS rider_shift_slots (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    zone_id           UUID REFERENCES zones(id) ON DELETE SET NULL,
    zone_name         VARCHAR(120) NOT NULL,
    shift_date        DATE NOT NULL,
    title             VARCHAR(100) NOT NULL,
    title_bn          VARCHAR(120) NOT NULL,
    start_time        TIME NOT NULL,
    end_time          TIME NOT NULL,
    bonus_amount      BIGINT NOT NULL DEFAULT 0, -- in paisa
    surge_multiplier  NUMERIC(3,2) NOT NULL DEFAULT 1.00,
    is_peak           BOOLEAN NOT NULL DEFAULT false,
    max_capacity      INTEGER NOT NULL DEFAULT 10 CHECK (max_capacity > 0),
    is_active         BOOLEAN NOT NULL DEFAULT true,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (zone_id, shift_date, start_time, end_time)
);

CREATE INDEX IF NOT EXISTS idx_rider_shift_slots_date ON rider_shift_slots(shift_date, is_active);
CREATE INDEX IF NOT EXISTS idx_rider_shift_slots_zone ON rider_shift_slots(zone_id);

-- 2. Driver shift bookings (atomic capacity tracking per slot)
CREATE TABLE IF NOT EXISTS rider_shift_bookings (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slot_id       UUID NOT NULL REFERENCES rider_shift_slots(id) ON DELETE CASCADE,
    driver_id     UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    status        VARCHAR(20) NOT NULL DEFAULT 'booked'
                  CHECK (status IN ('booked', 'checked_in', 'completed', 'cancelled')),
    booked_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    cancelled_at  TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_rider_shift_bookings_driver ON rider_shift_bookings(driver_id, status);
CREATE INDEX IF NOT EXISTS idx_rider_shift_bookings_slot ON rider_shift_bookings(slot_id, status);
CREATE UNIQUE INDEX IF NOT EXISTS uq_rider_shift_bookings_active
    ON rider_shift_bookings(slot_id, driver_id)
    WHERE status != 'cancelled';

-- 3. Close historical orphaned open driver_shifts (keep only the single latest open row for currently online/busy drivers)
WITH ranked AS (
    SELECT
        ds.id,
        ds.driver_id,
        ds.started_at,
        d.status AS driver_status,
        ROW_NUMBER() OVER (PARTITION BY ds.driver_id ORDER BY ds.started_at DESC) AS rn
    FROM driver_shifts ds
    JOIN drivers d ON d.id = ds.driver_id
    WHERE ds.ended_at IS NULL
)
UPDATE driver_shifts ds
SET
    ended_at = LEAST(ds.started_at + INTERVAL '60 minutes', now()),
    total_online_mins = GREATEST(1, EXTRACT(EPOCH FROM (LEAST(ds.started_at + INTERVAL '60 minutes', now()) - ds.started_at))::int / 60)
FROM ranked r
WHERE ds.id = r.id
  AND (r.rn > 1 OR r.driver_status NOT IN ('online', 'busy'));

-- 4. Fix double-encoded mojibake Bengali address on seeded orders
UPDATE orders
SET delivery_address = 'House 1, Road 7, Dhanmondi, Dhaka 1205'
WHERE delivery_address LIKE 'à¦%';
