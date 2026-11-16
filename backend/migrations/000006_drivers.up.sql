-- ============================================================================
-- Migration 000006: Drivers / Couriers (4 tables)
-- ============================================================================

-- 1. drivers
CREATE TABLE drivers (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id                 UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    vehicle_type            VARCHAR(20) CHECK (vehicle_type IN ('bicycle','motorcycle','car','van','truck','ev_bike','ev_car')),
    vehicle_number          VARCHAR(50),
    license_number          VARCHAR(100),
    license_expiry          DATE,
    nid_number              VARCHAR(50),
    nid_verified            BOOLEAN DEFAULT false,
    documents               JSONB,
    city_id                 UUID REFERENCES cities(id),
    zone_id                 UUID REFERENCES zones(id),
    status                  VARCHAR(20) DEFAULT 'offline'
                            CHECK (status IN ('online','offline','busy','suspended')),
    is_verified             BOOLEAN DEFAULT false,
    rating_avg              NUMERIC(3,2) DEFAULT 0,
    rating_count            INTEGER DEFAULT 0,
    total_deliveries        INTEGER DEFAULT 0,
    total_earnings          BIGINT DEFAULT 0,
    current_location        GEOGRAPHY(Point, 4326),
    last_location_update    TIMESTAMPTZ,
    sos_contact_name        VARCHAR(100),
    sos_contact_phone       VARCHAR(20),
    bank_account            JSONB,
    created_at              TIMESTAMPTZ DEFAULT now(),
    updated_at              TIMESTAMPTZ DEFAULT now(),
    deleted_at              TIMESTAMPTZ
);

CREATE INDEX idx_drivers_user_id ON drivers(user_id);
CREATE INDEX idx_drivers_city_id ON drivers(city_id);
CREATE INDEX idx_drivers_status ON drivers(status);
CREATE INDEX idx_drivers_current_location ON drivers USING GIST(current_location);
CREATE INDEX idx_drivers_vehicle_type ON drivers(vehicle_type);

-- Add FK from orders.driver_id to drivers now that drivers table exists
ALTER TABLE orders ADD CONSTRAINT fk_orders_driver FOREIGN KEY (driver_id) REFERENCES drivers(id);

-- 2. driver_earnings (partitioned by month)
CREATE TABLE driver_earnings (
    id              UUID NOT NULL DEFAULT gen_random_uuid(),
    driver_id       UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    order_id        UUID,
    type            VARCHAR(20) CHECK (type IN ('delivery','tip','surge_bonus','peak_bonus','referral','incentive','adjustment')),
    amount          BIGINT NOT NULL,
    currency        VARCHAR(3) DEFAULT 'BDT',
    description     TEXT,
    period_date     DATE NOT NULL,
    created_at      TIMESTAMPTZ DEFAULT now(),

    PRIMARY KEY (id, period_date)
) PARTITION BY RANGE (period_date);

CREATE TABLE driver_earnings_y2026m11 PARTITION OF driver_earnings
    FOR VALUES FROM ('2026-11-01') TO ('2026-12-01');
CREATE TABLE driver_earnings_y2026m12 PARTITION OF driver_earnings
    FOR VALUES FROM ('2026-12-01') TO ('2027-01-01');
CREATE TABLE driver_earnings_y2027m01 PARTITION OF driver_earnings
    FOR VALUES FROM ('2027-01-01') TO ('2027-02-01');

CREATE INDEX idx_driver_earnings_driver_id ON driver_earnings(driver_id);
CREATE INDEX idx_driver_earnings_period_date ON driver_earnings(period_date);
CREATE INDEX idx_driver_earnings_type ON driver_earnings(type);

-- 3. driver_payouts
CREATE TABLE driver_payouts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id       UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    amount          BIGINT NOT NULL,
    method          VARCHAR(20) CHECK (method IN ('bank','bkash','nagad','wallet')),
    status          VARCHAR(20) CHECK (status IN ('pending','processing','completed','failed')),
    reference_id    VARCHAR(100),
    period_start    DATE,
    period_end      DATE,
    processed_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_driver_payouts_driver_id ON driver_payouts(driver_id);

-- 4. driver_shifts
CREATE TABLE driver_shifts (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id           UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    zone_id             UUID REFERENCES zones(id),
    started_at          TIMESTAMPTZ NOT NULL,
    ended_at            TIMESTAMPTZ,
    total_online_mins   INTEGER,
    total_deliveries    INTEGER DEFAULT 0,
    total_earned        BIGINT DEFAULT 0
);

CREATE INDEX idx_driver_shifts_driver_id ON driver_shifts(driver_id);
CREATE INDEX idx_driver_shifts_started_at ON driver_shifts(started_at);
