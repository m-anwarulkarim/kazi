-- =============================================================================
-- Migration 026: Phase 2 Extensions
-- Wallet auto top-up, savings pockets, group expenses,
-- ride-hailing, return shipments, subscription boxes, IoT events
-- =============================================================================

-- ---------------------------------------------------------------------------
-- 1. Wallet Auto Top-Up Rules
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS wallet_auto_topup_rules (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wallet_id       UUID NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    is_enabled      BOOLEAN NOT NULL DEFAULT true,
    min_balance     BIGINT NOT NULL,
    topup_amount    BIGINT NOT NULL,
    source_method   VARCHAR(30) NOT NULL,
    source_token    VARCHAR(500),
    max_per_day     INT NOT NULL DEFAULT 3,
    today_count     INT NOT NULL DEFAULT 0,
    last_triggered  TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_auto_topup_wallet ON wallet_auto_topup_rules(wallet_id)
    WHERE is_enabled = true;

COMMENT ON TABLE wallet_auto_topup_rules IS
    'Auto top-up rules: when wallet balance drops below min_balance, charge topup_amount from saved source';

-- ---------------------------------------------------------------------------
-- 2. Wallet Savings Pockets
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS wallet_savings_pockets (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wallet_id       UUID NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    name            VARCHAR(100) NOT NULL,
    goal_amount     BIGINT,
    balance         BIGINT NOT NULL DEFAULT 0,
    emoji           VARCHAR(10),
    is_locked       BOOLEAN NOT NULL DEFAULT false,
    target_date     DATE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_savings_pocket_wallet ON wallet_savings_pockets(wallet_id);

COMMENT ON TABLE wallet_savings_pockets IS
    'Goal-based savings within wallet — users set aside money for specific goals';

-- ---------------------------------------------------------------------------
-- 3. Group Expenses
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS group_expenses (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    creator_id      UUID NOT NULL,
    title           VARCHAR(200) NOT NULL,
    total_amount    BIGINT NOT NULL,
    currency        VARCHAR(3) NOT NULL DEFAULT 'BDT',
    split_type      VARCHAR(20) NOT NULL DEFAULT 'equal',
    order_id        UUID,
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',
    settled_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_group_expense_creator ON group_expenses(creator_id);

CREATE TABLE IF NOT EXISTS group_expense_members (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_expense_id UUID NOT NULL REFERENCES group_expenses(id) ON DELETE CASCADE,
    user_id         UUID NOT NULL,
    share_amount    BIGINT NOT NULL,
    paid_amount     BIGINT NOT NULL DEFAULT 0,
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',
    paid_at         TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_gem_group ON group_expense_members(group_expense_id);
CREATE INDEX idx_gem_user ON group_expense_members(user_id);
CREATE UNIQUE INDEX idx_gem_unique ON group_expense_members(group_expense_id, user_id);

COMMENT ON TABLE group_expenses IS
    'Bill splitting: a group of users share an expense equally or by custom amounts';

-- ---------------------------------------------------------------------------
-- 4. Ride-Hailing Trips (Module 41 — Mobility Services)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS ride_trips (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rider_id            UUID NOT NULL,
    driver_id           UUID,
    vehicle_type        VARCHAR(20) NOT NULL,
    pickup_location     GEOGRAPHY(Point, 4326) NOT NULL,
    pickup_address      TEXT,
    dropoff_location    GEOGRAPHY(Point, 4326) NOT NULL,
    dropoff_address     TEXT,
    distance_meters     INT,
    duration_seconds    INT,
    base_fare           BIGINT NOT NULL DEFAULT 0,
    surge_multiplier    NUMERIC(3,2) NOT NULL DEFAULT 1.00,
    total_fare          BIGINT NOT NULL DEFAULT 0,
    payment_method      VARCHAR(30),
    payment_id          UUID,
    status              VARCHAR(20) NOT NULL DEFAULT 'requested',
    requested_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    accepted_at         TIMESTAMPTZ,
    picked_up_at        TIMESTAMPTZ,
    completed_at        TIMESTAMPTZ,
    cancelled_at        TIMESTAMPTZ,
    cancel_reason       TEXT,
    cancelled_by        VARCHAR(10),
    rating_by_rider     SMALLINT,
    rating_by_driver    SMALLINT,
    route_polyline      TEXT,
    metadata            JSONB DEFAULT '{}',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_ride_rider ON ride_trips(rider_id);
CREATE INDEX idx_ride_driver ON ride_trips(driver_id) WHERE driver_id IS NOT NULL;
CREATE INDEX idx_ride_status ON ride_trips(status) WHERE status IN ('requested','accepted','in_progress');
CREATE INDEX idx_ride_pickup_geo ON ride_trips USING GIST(pickup_location);
CREATE INDEX idx_ride_created ON ride_trips(created_at DESC);

COMMENT ON TABLE ride_trips IS
    'Ride-hailing: bike taxi, car, shuttle bookings with real-time tracking';

-- ---------------------------------------------------------------------------
-- 5. Return Shipments (Module 40 — Reverse Logistics)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS return_shipments (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id            UUID NOT NULL,
    user_id             UUID NOT NULL,
    merchant_id         UUID NOT NULL,
    pickup_address_id   UUID,
    reason              TEXT,
    reason_category     VARCHAR(50),
    items               JSONB NOT NULL DEFAULT '[]',
    refund_amount       BIGINT NOT NULL DEFAULT 0,
    refund_method       VARCHAR(30),
    pickup_scheduled_at TIMESTAMPTZ,
    picked_up_at        TIMESTAMPTZ,
    received_at         TIMESTAMPTZ,
    inspected_at        TIMESTAMPTZ,
    inspection_result   VARCHAR(20),
    inspection_notes    TEXT,
    courier_id          UUID,
    tracking_code       VARCHAR(50),
    status              VARCHAR(20) NOT NULL DEFAULT 'requested',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_return_order ON return_shipments(order_id);
CREATE INDEX idx_return_user ON return_shipments(user_id);
CREATE INDEX idx_return_merchant ON return_shipments(merchant_id);
CREATE INDEX idx_return_status ON return_shipments(status)
    WHERE status NOT IN ('completed','rejected');

COMMENT ON TABLE return_shipments IS
    'Reverse logistics: home return pickup, inspection, and refund processing';

-- ---------------------------------------------------------------------------
-- 6. Subscription Boxes (Module 43 — Recurring Delivery)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS subscription_boxes (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID NOT NULL,
    merchant_id         UUID,
    name                VARCHAR(200) NOT NULL,
    box_type            VARCHAR(30) NOT NULL DEFAULT 'daily',
    frequency           VARCHAR(20) NOT NULL DEFAULT 'daily',
    delivery_time       TIME,
    delivery_address_id UUID,
    price_per_delivery  BIGINT NOT NULL,
    payment_method      VARCHAR(30),
    is_active           BOOLEAN NOT NULL DEFAULT true,
    next_delivery_at    TIMESTAMPTZ,
    skip_until          DATE,
    total_deliveries    INT NOT NULL DEFAULT 0,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_subbox_user ON subscription_boxes(user_id);
CREATE INDEX idx_subbox_active ON subscription_boxes(is_active, next_delivery_at)
    WHERE is_active = true;

CREATE TABLE IF NOT EXISTS subscription_box_items (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    subscription_box_id UUID NOT NULL REFERENCES subscription_boxes(id) ON DELETE CASCADE,
    product_id          UUID,
    product_name        VARCHAR(200) NOT NULL,
    quantity            INT NOT NULL DEFAULT 1,
    unit_price          BIGINT NOT NULL DEFAULT 0,
    is_swappable        BOOLEAN NOT NULL DEFAULT true,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_subbox_items_box ON subscription_box_items(subscription_box_id);

COMMENT ON TABLE subscription_boxes IS
    'Daily essentials, mystery boxes, weekly grocery — recurring delivery subscriptions';

-- ---------------------------------------------------------------------------
-- 7. IoT Device Events (Module 47 — Smart City/IoT)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS iot_device_events (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL,
    device_type     VARCHAR(30) NOT NULL,
    device_id       VARCHAR(100) NOT NULL,
    event_type      VARCHAR(30) NOT NULL,
    payload         JSONB NOT NULL DEFAULT '{}',
    action_taken    VARCHAR(30),
    order_id        UUID,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_iot_user ON iot_device_events(user_id);
CREATE INDEX idx_iot_device ON iot_device_events(device_id, device_type);
CREATE INDEX idx_iot_created ON iot_device_events(created_at DESC);

COMMENT ON TABLE iot_device_events IS
    'Smart fridge/pantry sensor, smart home, and vehicle integration events triggering auto-orders';

-- ---------------------------------------------------------------------------
-- 8. Add new wallet transaction types to CHECK constraint
-- ---------------------------------------------------------------------------
ALTER TABLE wallet_transactions DROP CONSTRAINT IF EXISTS chk_wallet_txn_type;
ALTER TABLE wallet_transactions ADD CONSTRAINT chk_wallet_txn_type
    CHECK (type IN (
        'credit','debit','refund','cashback','bonus',
        'p2p_in','p2p_out','payout','topup',
        'savings_in','savings_out','group_split'
    ));
