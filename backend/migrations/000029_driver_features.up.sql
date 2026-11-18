-- ============================================================================
-- Migration 000029: Driver Advanced Features
-- Onboarding, SOS, Incentives, Batch Orders, Heatmaps, Ride-hailing
-- ============================================================================

-- 1. driver_onboarding_applications
CREATE TABLE IF NOT EXISTS driver_onboarding_applications (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    full_name       VARCHAR(100) NOT NULL,
    phone           VARCHAR(20) NOT NULL,
    city_id         UUID REFERENCES cities(id),
    vehicle_type    VARCHAR(20) CHECK (vehicle_type IN ('bicycle','motorcycle','car','van','truck','ev_bike','ev_car')),
    vehicle_number  VARCHAR(50),
    license_number  VARCHAR(100),
    license_expiry  DATE,
    nid_number      VARCHAR(50),
    nid_front_url   TEXT,
    nid_back_url    TEXT,
    license_url     TEXT,
    vehicle_photo_url TEXT,
    selfie_url      TEXT,
    status          VARCHAR(20) DEFAULT 'pending'
                    CHECK (status IN ('pending','documents_uploaded','under_review','approved','rejected')),
    rejection_reason TEXT,
    reviewed_by     UUID REFERENCES users(id),
    reviewed_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_onboarding_user_id ON driver_onboarding_applications(user_id);
CREATE INDEX IF NOT EXISTS idx_onboarding_status ON driver_onboarding_applications(status);

-- 2. driver_sos_events
CREATE TABLE IF NOT EXISTS driver_sos_events (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id       UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    order_id        UUID,
    latitude        DOUBLE PRECISION NOT NULL,
    longitude       DOUBLE PRECISION NOT NULL,
    location        GEOGRAPHY(Point, 4326),
    sos_type        VARCHAR(30) DEFAULT 'emergency'
                    CHECK (sos_type IN ('emergency','accident','harassment','vehicle_breakdown','other')),
    description     TEXT,
    status          VARCHAR(20) DEFAULT 'active'
                    CHECK (status IN ('active','acknowledged','resolved','false_alarm')),
    acknowledged_by UUID REFERENCES users(id),
    acknowledged_at TIMESTAMPTZ,
    resolved_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_sos_driver_id ON driver_sos_events(driver_id);
CREATE INDEX IF NOT EXISTS idx_sos_status ON driver_sos_events(status);
CREATE INDEX IF NOT EXISTS idx_sos_created_at ON driver_sos_events(created_at);

-- 3. driver_incentive_rules
CREATE TABLE IF NOT EXISTS driver_incentive_rules (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name                VARCHAR(100) NOT NULL,
    description         TEXT,
    city_id             UUID REFERENCES cities(id),
    incentive_type      VARCHAR(30) NOT NULL
                        CHECK (incentive_type IN ('delivery_count','earnings_target','streak','peak_hour','referral','rating_bonus','zone_bonus')),
    target_value        INTEGER NOT NULL,
    bonus_amount        BIGINT NOT NULL,
    currency            VARCHAR(3) DEFAULT 'BDT',
    period              VARCHAR(20) DEFAULT 'daily'
                        CHECK (period IN ('daily','weekly','monthly')),
    peak_start_hour     SMALLINT,
    peak_end_hour       SMALLINT,
    min_rating          NUMERIC(3,2),
    zone_id             UUID REFERENCES zones(id),
    is_active           BOOLEAN DEFAULT true,
    starts_at           TIMESTAMPTZ,
    ends_at             TIMESTAMPTZ,
    created_at          TIMESTAMPTZ DEFAULT now(),
    updated_at          TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_incentive_rules_active ON driver_incentive_rules(is_active);
CREATE INDEX IF NOT EXISTS idx_incentive_rules_type ON driver_incentive_rules(incentive_type);

-- 4. driver_incentive_progress
CREATE TABLE IF NOT EXISTS driver_incentive_progress (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id       UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    rule_id         UUID NOT NULL REFERENCES driver_incentive_rules(id) ON DELETE CASCADE,
    period_date     DATE NOT NULL,
    current_value   INTEGER DEFAULT 0,
    target_value    INTEGER NOT NULL,
    is_completed    BOOLEAN DEFAULT false,
    bonus_paid      BOOLEAN DEFAULT false,
    completed_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT now(),

    UNIQUE (driver_id, rule_id, period_date)
);

CREATE INDEX IF NOT EXISTS idx_incentive_progress_driver ON driver_incentive_progress(driver_id);
CREATE INDEX IF NOT EXISTS idx_incentive_progress_period ON driver_incentive_progress(period_date);

-- 5. driver_cashout_requests
CREATE TABLE IF NOT EXISTS driver_cashout_requests (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id       UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    amount          BIGINT NOT NULL,
    method          VARCHAR(20) NOT NULL CHECK (method IN ('bkash','nagad','bank','wallet')),
    account_number  VARCHAR(50) NOT NULL,
    account_name    VARCHAR(100),
    status          VARCHAR(20) DEFAULT 'pending'
                    CHECK (status IN ('pending','processing','completed','failed')),
    reference_id    VARCHAR(100),
    failure_reason  TEXT,
    processed_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_cashout_driver_id ON driver_cashout_requests(driver_id);
CREATE INDEX IF NOT EXISTS idx_cashout_status ON driver_cashout_requests(status);

-- 6. batch_delivery_groups (for stacked/batch orders)
CREATE TABLE IF NOT EXISTS batch_delivery_groups (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id       UUID NOT NULL REFERENCES drivers(id),
    status          VARCHAR(20) DEFAULT 'active'
                    CHECK (status IN ('active','completed','cancelled')),
    total_orders    INTEGER DEFAULT 0,
    total_distance  INTEGER DEFAULT 0,
    optimized_route JSONB,
    created_at      TIMESTAMPTZ DEFAULT now(),
    completed_at    TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_batch_driver_id ON batch_delivery_groups(driver_id);

-- 7. batch_delivery_items
CREATE TABLE IF NOT EXISTS batch_delivery_items (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    batch_id        UUID NOT NULL REFERENCES batch_delivery_groups(id) ON DELETE CASCADE,
    order_id        UUID NOT NULL,
    sequence_number INTEGER NOT NULL,
    pickup_lat      DOUBLE PRECISION,
    pickup_lng      DOUBLE PRECISION,
    dropoff_lat     DOUBLE PRECISION,
    dropoff_lng     DOUBLE PRECISION,
    status          VARCHAR(20) DEFAULT 'pending'
                    CHECK (status IN ('pending','picked_up','delivered','skipped')),
    picked_up_at    TIMESTAMPTZ,
    delivered_at    TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_batch_items_batch_id ON batch_delivery_items(batch_id);
CREATE INDEX IF NOT EXISTS idx_batch_items_order_id ON batch_delivery_items(order_id);

-- 8. demand_heatmap_snapshots (periodic AI-generated)
CREATE TABLE IF NOT EXISTS demand_heatmap_snapshots (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    city_id         UUID REFERENCES cities(id),
    zone_id         UUID REFERENCES zones(id),
    latitude        DOUBLE PRECISION NOT NULL,
    longitude       DOUBLE PRECISION NOT NULL,
    demand_score    NUMERIC(5,2) NOT NULL,
    active_orders   INTEGER DEFAULT 0,
    active_drivers  INTEGER DEFAULT 0,
    surge_multiplier NUMERIC(3,1) DEFAULT 1.0,
    recorded_at     TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_heatmap_city ON demand_heatmap_snapshots(city_id);
CREATE INDEX IF NOT EXISTS idx_heatmap_recorded ON demand_heatmap_snapshots(recorded_at);

-- 9. ride_trips — add missing columns if table exists, create if not
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'ride_trips') THEN
        CREATE TABLE ride_trips (
            id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
            rider_id            UUID NOT NULL REFERENCES users(id),
            driver_id           UUID REFERENCES drivers(id),
            vehicle_type        VARCHAR(20) NOT NULL CHECK (vehicle_type IN ('bike','car','shuttle','premium')),
            pickup_location     GEOGRAPHY(Point, 4326) NOT NULL,
            pickup_address      TEXT,
            dropoff_location    GEOGRAPHY(Point, 4326) NOT NULL,
            dropoff_address     TEXT,
            distance_meters     INTEGER,
            duration_seconds    INTEGER,
            base_fare           BIGINT DEFAULT 0,
            surge_multiplier    NUMERIC(3,2) DEFAULT 1.00,
            total_fare          BIGINT DEFAULT 0,
            payment_method      VARCHAR(30),
            payment_id          UUID,
            status              VARCHAR(20) DEFAULT 'requested'
                                CHECK (status IN ('requested','accepted','driver_arriving','in_progress','completed','cancelled')),
            requested_at        TIMESTAMPTZ DEFAULT now(),
            accepted_at         TIMESTAMPTZ,
            picked_up_at        TIMESTAMPTZ,
            completed_at        TIMESTAMPTZ,
            cancelled_at        TIMESTAMPTZ,
            cancel_reason       TEXT,
            cancelled_by        VARCHAR(10) CHECK (cancelled_by IN ('rider','driver','system')),
            rating_by_rider     SMALLINT CHECK (rating_by_rider BETWEEN 1 AND 5),
            rating_by_driver    SMALLINT CHECK (rating_by_driver BETWEEN 1 AND 5),
            route_polyline      TEXT,
            metadata            JSONB,
            created_at          TIMESTAMPTZ DEFAULT now()
        );

        CREATE INDEX idx_ride_trips_rider ON ride_trips(rider_id);
        CREATE INDEX idx_ride_trips_driver ON ride_trips(driver_id);
        CREATE INDEX idx_ride_trips_status ON ride_trips(status);
        CREATE INDEX idx_ride_trips_requested ON ride_trips(requested_at);
    END IF;
END $$;

-- 10. Add surge_bonus column to driver_earnings if missing
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'driver_earnings' AND column_name = 'surge_bonus'
    ) THEN
        ALTER TABLE driver_earnings ADD COLUMN surge_bonus BIGINT DEFAULT 0;
    END IF;
END $$;
