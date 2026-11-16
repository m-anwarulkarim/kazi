-- ============================================================================
-- Migration 000020: Sustainability (2 tables)
-- ============================================================================

-- 1. carbon_tracking
CREATE TABLE carbon_tracking (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id        UUID NOT NULL,
    distance_km     NUMERIC(8,2),
    vehicle_type    VARCHAR(20),
    carbon_grams    INTEGER,
    offset_amount   BIGINT,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_carbon_tracking_order_id ON carbon_tracking(order_id);

-- 2. surplus_food_listings
CREATE TABLE surplus_food_listings (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id         UUID NOT NULL REFERENCES merchants(id),
    product_id          UUID REFERENCES products(id),
    original_price      BIGINT,
    discounted_price    BIGINT,
    quantity            INTEGER,
    available_until     TIMESTAMPTZ,
    status              VARCHAR(20) DEFAULT 'available' CHECK (status IN ('available','claimed','expired')),
    created_at          TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_surplus_food_merchant_id ON surplus_food_listings(merchant_id);
CREATE INDEX idx_surplus_food_status ON surplus_food_listings(status);
