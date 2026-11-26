-- Phase 3: Global Checkout Power-Ups, Loyalty Family Pooling, Dine-In Reservations & Reverse Logistics

-- 1. Activate Return Shipments (Reverse Logistics from 000026 + pickup slot & address)
CREATE TABLE IF NOT EXISTS return_shipments (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id            UUID NOT NULL,
    user_id             UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    merchant_id         UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    pickup_address_id   UUID,
    pickup_address      TEXT,
    pickup_slot         VARCHAR(60),
    reason              TEXT,
    reason_category     VARCHAR(50),
    items               JSONB NOT NULL DEFAULT '[]'::jsonb,
    refund_amount       BIGINT NOT NULL DEFAULT 0,
    refund_method       VARCHAR(30) DEFAULT 'wallet',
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

ALTER TABLE return_shipments
    ADD COLUMN IF NOT EXISTS pickup_address TEXT,
    ADD COLUMN IF NOT EXISTS pickup_slot VARCHAR(60);

CREATE INDEX IF NOT EXISTS idx_return_order ON return_shipments(order_id);
CREATE INDEX IF NOT EXISTS idx_return_user ON return_shipments(user_id);
CREATE INDEX IF NOT EXISTS idx_return_merchant ON return_shipments(merchant_id);
CREATE INDEX IF NOT EXISTS idx_return_status ON return_shipments(status);

-- 2. Dine-In Table Reservations & Curbside Pickup Bookings
CREATE TABLE IF NOT EXISTS table_reservations (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id      UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    user_id          UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    guest_name       VARCHAR(120) NOT NULL,
    guest_phone      VARCHAR(30),
    party_size       INTEGER NOT NULL DEFAULT 2,
    reservation_time TIMESTAMPTZ NOT NULL,
    table_code       VARCHAR(30),
    booking_type     VARCHAR(20) NOT NULL DEFAULT 'dine_in' CHECK (booking_type IN ('dine_in', 'curbside')),
    vehicle_info     VARCHAR(120),
    notes            TEXT,
    status           VARCHAR(25) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'confirmed', 'seated', 'completed', 'cancelled')),
    qr_token         VARCHAR(64) NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_table_res_merchant ON table_reservations(merchant_id, reservation_time DESC);
CREATE INDEX IF NOT EXISTS idx_table_res_user ON table_reservations(user_id, created_at DESC);

-- 3. Order Table/Curbside/Multi-Checkout/Quick-Edit Columns
ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS table_number VARCHAR(30),
    ADD COLUMN IF NOT EXISTS curbside_vehicle VARCHAR(120),
    ADD COLUMN IF NOT EXISTS checkout_group_id UUID,
    ADD COLUMN IF NOT EXISTS quick_edited_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_orders_checkout_group ON orders(checkout_group_id) WHERE checkout_group_id IS NOT NULL;

-- 4. Loyalty Family Pooling & Atomic Challenge Progress Uniqueness
ALTER TABLE loyalty_accounts
    ADD COLUMN IF NOT EXISTS family_pooled BOOLEAN DEFAULT false;

-- Remove any duplicate user+challenge progress before adding unique index
DELETE FROM user_challenge_progress a
USING user_challenge_progress b
WHERE a.id < b.id AND a.user_id = b.user_id AND a.challenge_id = b.challenge_id;

CREATE UNIQUE INDEX IF NOT EXISTS idx_user_challenge_unique ON user_challenge_progress(user_id, challenge_id);
