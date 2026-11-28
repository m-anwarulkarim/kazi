-- ============================================================
-- Ride Auto-Assign: offer tracking + driver penalty system
-- ============================================================

-- 1. Add offer-tracking columns to ride_trips
ALTER TABLE ride_trips
  ADD COLUMN IF NOT EXISTS offered_driver_id UUID REFERENCES drivers(id),
  ADD COLUMN IF NOT EXISTS offer_expires_at  TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS offer_attempt     INT NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_ride_trips_offer_pending
  ON ride_trips(offer_expires_at)
  WHERE status = 'requested' AND offered_driver_id IS NOT NULL AND offer_expires_at IS NOT NULL;

-- 2. Ride offer log (audit trail of every offer sent)
CREATE TABLE IF NOT EXISTS ride_offer_logs (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ride_id       UUID NOT NULL REFERENCES ride_trips(id),
    driver_id     UUID NOT NULL REFERENCES drivers(id),
    status        VARCHAR(20) NOT NULL DEFAULT 'pending',  -- pending, accepted, declined, expired
    distance_km   DOUBLE PRECISION NOT NULL DEFAULT 0,
    attempt       INT NOT NULL DEFAULT 1,
    decline_reason VARCHAR(100),
    offered_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at    TIMESTAMPTZ NOT NULL,
    responded_at  TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ride_offer_logs_ride   ON ride_offer_logs(ride_id);
CREATE INDEX IF NOT EXISTS idx_ride_offer_logs_driver ON ride_offer_logs(driver_id);
CREATE INDEX IF NOT EXISTS idx_ride_offer_logs_pending ON ride_offer_logs(status) WHERE status = 'pending';

-- 3. Driver penalties
CREATE TABLE IF NOT EXISTS driver_penalties (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id   UUID NOT NULL REFERENCES drivers(id),
    ride_id     UUID REFERENCES ride_trips(id),
    type        VARCHAR(30) NOT NULL,  -- offer_timeout, offer_declined, ride_cancelled
    amount      BIGINT NOT NULL DEFAULT 0,  -- penalty amount in paisa (0 = warning only)
    reason      VARCHAR(255),
    is_warning  BOOLEAN NOT NULL DEFAULT false,
    deducted    BOOLEAN NOT NULL DEFAULT false,  -- true if deducted from wallet
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_driver_penalties_driver ON driver_penalties(driver_id);
CREATE INDEX IF NOT EXISTS idx_driver_penalties_daily  ON driver_penalties(driver_id, created_at);

-- 4. Configurable penalty settings (admin panel)
INSERT INTO system_settings (key, value) VALUES
  ('ride-penalty.timeout_warning_limit', '2'),
  ('ride-penalty.timeout_fine_bdt', '20'),
  ('ride-penalty.cancel_fine_bdt', '50'),
  ('ride-penalty.daily_reset', 'true'),
  ('ride-penalty.offer_timeout_seconds', '60'),
  ('ride-penalty.max_offer_attempts', '5')
ON CONFLICT (key) DO NOTHING;

-- Auto-assign global toggle + per-type toggles
INSERT INTO system_settings (key, value, description, created_at, updated_at) VALUES
  ('auto-assign.enabled', 'false', 'Master switch: enable auto-assign for riders', NOW(), NOW()),
  ('auto-assign.rides_enabled', 'true', 'Auto-assign for ride-hailing bookings', NOW(), NOW()),
  ('auto-assign.food_enabled', 'true', 'Auto-assign rider when food order is accepted by merchant', NOW(), NOW())
ON CONFLICT (key) DO NOTHING;
