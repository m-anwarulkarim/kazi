-- ============================================================================
-- Migration 000005: Orders (4 tables) — orders is PARTITIONED by created_at
-- ============================================================================

-- 1. orders (partitioned by month)
CREATE TABLE orders (
    id                      UUID NOT NULL DEFAULT gen_random_uuid(),
    order_number            VARCHAR(20) NOT NULL,
    user_id                 UUID NOT NULL REFERENCES users(id),
    merchant_id             UUID NOT NULL REFERENCES merchants(id),
    driver_id               UUID,
    address_id              UUID REFERENCES user_addresses(id),

    status                  VARCHAR(30) NOT NULL DEFAULT 'pending'
                            CHECK (status IN ('pending','confirmed','preparing','ready','picked_up','on_the_way','delivered','cancelled','refunded')),
    order_type              VARCHAR(20) DEFAULT 'delivery'
                            CHECK (order_type IN ('delivery','pickup','dine_in','scheduled')),
    payment_status          VARCHAR(20) DEFAULT 'pending'
                            CHECK (payment_status IN ('pending','paid','failed','refunded','partially_refunded')),
    payment_method          VARCHAR(20)
                            CHECK (payment_method IN ('card','wallet','bkash','nagad','cod','bnpl')),

    delivery_location       GEOGRAPHY(Point, 4326),
    delivery_address        TEXT,
    delivery_note           TEXT,
    delivery_photo_url      VARCHAR(500),

    subtotal                BIGINT NOT NULL,
    delivery_fee            BIGINT DEFAULT 0,
    service_fee             BIGINT DEFAULT 0,
    tax_amount              BIGINT DEFAULT 0,
    discount_amount         BIGINT DEFAULT 0,
    tip_amount              BIGINT DEFAULT 0,
    total_amount            BIGINT NOT NULL,

    coupon_id               UUID,
    promo_code              VARCHAR(50),

    estimated_prep_time     INTEGER,
    estimated_delivery_time INTEGER,
    actual_delivery_time    INTEGER,

    scheduled_at            TIMESTAMPTZ,
    confirmed_at            TIMESTAMPTZ,
    preparing_at            TIMESTAMPTZ,
    ready_at                TIMESTAMPTZ,
    picked_up_at            TIMESTAMPTZ,
    delivered_at            TIMESTAMPTZ,
    cancelled_at            TIMESTAMPTZ,
    cancel_reason           TEXT,
    cancelled_by            VARCHAR(20),

    rating_customer         NUMERIC(2,1),
    rating_driver           NUMERIC(2,1),
    rating_merchant         NUMERIC(2,1),

    metadata                JSONB,

    created_at              TIMESTAMPTZ DEFAULT now(),
    updated_at              TIMESTAMPTZ DEFAULT now(),

    PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at);

-- Create partitions for current and next 3 months
CREATE TABLE orders_y2026m11 PARTITION OF orders
    FOR VALUES FROM ('2026-11-01') TO ('2026-12-01');
CREATE TABLE orders_y2026m12 PARTITION OF orders
    FOR VALUES FROM ('2026-12-01') TO ('2027-01-01');
CREATE TABLE orders_y2027m01 PARTITION OF orders
    FOR VALUES FROM ('2027-01-01') TO ('2027-02-01');
CREATE TABLE orders_y2027m02 PARTITION OF orders
    FOR VALUES FROM ('2027-02-01') TO ('2027-03-01');

CREATE INDEX idx_orders_user_id ON orders(user_id);
CREATE INDEX idx_orders_merchant_id ON orders(merchant_id);
CREATE INDEX idx_orders_driver_id ON orders(driver_id);
CREATE INDEX idx_orders_status ON orders(status);
-- Partitioned tables require the partition key in unique constraints
CREATE UNIQUE INDEX idx_orders_order_number ON orders(order_number, created_at);
CREATE INDEX idx_orders_created_at ON orders USING BRIN(created_at);
CREATE INDEX idx_orders_delivery_location ON orders USING GIST(delivery_location);

-- 2. order_items
CREATE TABLE order_items (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id                UUID NOT NULL,
    product_id              UUID NOT NULL REFERENCES products(id),
    product_name            VARCHAR(200) NOT NULL,
    quantity                INTEGER NOT NULL DEFAULT 1,
    unit_price              BIGINT NOT NULL,
    total_price             BIGINT NOT NULL,
    special_instructions    TEXT,
    selected_variants       JSONB,
    selected_addons         JSONB,
    status                  VARCHAR(20) DEFAULT 'pending'
                            CHECK (status IN ('pending','preparing','ready','unavailable','substituted')),
    substitution_note       TEXT,
    created_at              TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_order_items_order_id ON order_items(order_id);
CREATE INDEX idx_order_items_product_id ON order_items(product_id);

-- 3. order_status_history
CREATE TABLE order_status_history (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id        UUID NOT NULL,
    status          VARCHAR(30) NOT NULL,
    changed_by      UUID,
    changed_by_role VARCHAR(20),
    note            TEXT,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_order_status_history_order_id ON order_status_history(order_id);
CREATE INDEX idx_order_status_history_created_at ON order_status_history(created_at);

-- 4. order_tracking (partitioned by day — high volume)
CREATE TABLE order_tracking (
    id              UUID NOT NULL DEFAULT gen_random_uuid(),
    order_id        UUID NOT NULL,
    driver_id       UUID,
    location        GEOGRAPHY(Point, 4326) NOT NULL,
    speed_kmh       NUMERIC(5,1),
    heading         NUMERIC(5,1),
    recorded_at     TIMESTAMPTZ DEFAULT now(),

    PRIMARY KEY (id, recorded_at)
) PARTITION BY RANGE (recorded_at);

-- Create daily partitions for current month
CREATE TABLE order_tracking_y2026m11_d01_15 PARTITION OF order_tracking
    FOR VALUES FROM ('2026-11-01') TO ('2026-11-16');
CREATE TABLE order_tracking_y2026m11_d16_30 PARTITION OF order_tracking
    FOR VALUES FROM ('2026-11-16') TO ('2026-12-01');
CREATE TABLE order_tracking_y2026m12_d01_15 PARTITION OF order_tracking
    FOR VALUES FROM ('2026-12-01') TO ('2026-12-16');
CREATE TABLE order_tracking_y2026m12_d16_31 PARTITION OF order_tracking
    FOR VALUES FROM ('2026-12-16') TO ('2027-01-01');

CREATE INDEX idx_order_tracking_order_id ON order_tracking(order_id);
CREATE INDEX idx_order_tracking_driver_id ON order_tracking(driver_id);
CREATE INDEX idx_order_tracking_recorded_at ON order_tracking USING BRIN(recorded_at);
