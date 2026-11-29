-- Customer-facing dine-in booking enhancements:
-- notify-me waitlist, pre-orders with booking, group orders,
-- bill split, QR session ordering, booking reviews.

-- ═══════════ 1. Notify-Me Waitlist ═══════════
-- When all slots are full, customers can join a waitlist to be notified
-- when a cancellation opens a slot (inspired by Resy Priority Notify).
CREATE TABLE IF NOT EXISTS dinein_notify_requests (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id   UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    user_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    party_size    INTEGER NOT NULL CHECK (party_size BETWEEN 1 AND 80),
    preferred_date DATE NOT NULL,
    time_from     TIME,          -- optional: earliest acceptable time
    time_to       TIME,          -- optional: latest acceptable time
    area_id       UUID REFERENCES floor_areas(id) ON DELETE SET NULL,
    preference    VARCHAR(20),   -- seating preference: window, outdoor, etc.
    status        VARCHAR(16) NOT NULL DEFAULT 'waiting'
                  CHECK (status IN ('waiting', 'notified', 'booked', 'expired', 'cancelled')),
    notified_at   TIMESTAMPTZ,
    expires_at    TIMESTAMPTZ,   -- auto-expire after 24h if not acted upon
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_dinein_notify_merchant_date
    ON dinein_notify_requests(merchant_id, preferred_date, status);
CREATE INDEX IF NOT EXISTS idx_dinein_notify_user
    ON dinein_notify_requests(user_id, status);

-- ═══════════ 2. Pre-Order with Booking ═══════════
-- Link advance food orders to table reservations so kitchen can prepare.
CREATE TABLE IF NOT EXISTS dinein_preorders (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    reservation_id  UUID NOT NULL REFERENCES table_reservations(id) ON DELETE CASCADE,
    merchant_id     UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    items           JSONB NOT NULL DEFAULT '[]',
    -- items: [{product_id, variant_id?, name, name_bn, qty, unit_price, notes}]
    subtotal        NUMERIC(12,2) NOT NULL DEFAULT 0,
    special_requests TEXT,
    status          VARCHAR(16) NOT NULL DEFAULT 'pending'
                    CHECK (status IN ('pending', 'confirmed', 'preparing', 'ready', 'served', 'cancelled')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_dinein_preorder_reservation
    ON dinein_preorders(reservation_id);
CREATE INDEX IF NOT EXISTS idx_dinein_preorders_merchant
    ON dinein_preorders(merchant_id, status);

-- ═══════════ 3. Group Orders ═══════════
-- Master order linked to a reservation; members join via shared link.
CREATE TABLE IF NOT EXISTS dinein_group_orders (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    reservation_id  UUID NOT NULL REFERENCES table_reservations(id) ON DELETE CASCADE,
    merchant_id     UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    host_user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    share_code      VARCHAR(12) NOT NULL,
    status          VARCHAR(16) NOT NULL DEFAULT 'open'
                    CHECK (status IN ('open', 'locked', 'submitted', 'cancelled')),
    deadline        TIMESTAMPTZ,  -- host sets when members must finish selecting
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_group_order_share_code ON dinein_group_orders(share_code);
CREATE INDEX IF NOT EXISTS idx_group_orders_reservation ON dinein_group_orders(reservation_id);

CREATE TABLE IF NOT EXISTS dinein_group_members (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_order_id  UUID NOT NULL REFERENCES dinein_group_orders(id) ON DELETE CASCADE,
    user_id         UUID REFERENCES users(id) ON DELETE SET NULL,
    guest_name      VARCHAR(100),
    guest_phone     VARCHAR(20),
    items           JSONB NOT NULL DEFAULT '[]',
    -- [{product_id, variant_id?, name, name_bn, qty, unit_price, notes}]
    subtotal        NUMERIC(12,2) NOT NULL DEFAULT 0,
    joined_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_group_members_order ON dinein_group_members(group_order_id);
CREATE INDEX IF NOT EXISTS idx_group_members_user ON dinein_group_members(user_id);

-- ═══════════ 4. Bill Split Preferences ═══════════
-- Stored once per reservation; payment options chosen at booking time.
ALTER TABLE table_reservations ADD COLUMN IF NOT EXISTS bill_split_mode VARCHAR(16)
    DEFAULT 'single' CHECK (bill_split_mode IN ('single', 'equal', 'per_item', 'custom'));
ALTER TABLE table_reservations ADD COLUMN IF NOT EXISTS preorder_id UUID REFERENCES dinein_preorders(id) ON DELETE SET NULL;
ALTER TABLE table_reservations ADD COLUMN IF NOT EXISTS group_order_id UUID REFERENCES dinein_group_orders(id) ON DELETE SET NULL;
ALTER TABLE table_reservations ADD COLUMN IF NOT EXISTS special_requests TEXT;
ALTER TABLE table_reservations ADD COLUMN IF NOT EXISTS reminder_sent BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE table_reservations ADD COLUMN IF NOT EXISTS review_requested BOOLEAN NOT NULL DEFAULT FALSE;

-- ═══════════ 5. QR Session Ordering (in-restaurant) ═══════════
-- Track live ordering sessions started by scanning table QR code.
CREATE TABLE IF NOT EXISTS dinein_qr_sessions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id     UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    table_id        UUID NOT NULL REFERENCES dining_tables(id) ON DELETE CASCADE,
    reservation_id  UUID REFERENCES table_reservations(id) ON DELETE SET NULL,
    user_id         UUID REFERENCES users(id) ON DELETE SET NULL,
    session_token   VARCHAR(32) NOT NULL,
    status          VARCHAR(16) NOT NULL DEFAULT 'active'
                    CHECK (status IN ('active', 'bill_requested', 'paid', 'closed')),
    started_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    closed_at       TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_qr_session_token ON dinein_qr_sessions(session_token);
CREATE INDEX IF NOT EXISTS idx_qr_sessions_table ON dinein_qr_sessions(table_id, status);

-- Order rounds within a QR session (continuous ordering: drinks, starters, more drinks...)
CREATE TABLE IF NOT EXISTS dinein_qr_rounds (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      UUID NOT NULL REFERENCES dinein_qr_sessions(id) ON DELETE CASCADE,
    round_number    INTEGER NOT NULL DEFAULT 1,
    items           JSONB NOT NULL DEFAULT '[]',
    -- [{product_id, variant_id?, name, name_bn, qty, unit_price, notes}]
    subtotal        NUMERIC(12,2) NOT NULL DEFAULT 0,
    status          VARCHAR(16) NOT NULL DEFAULT 'pending'
                    CHECK (status IN ('pending', 'sent', 'preparing', 'served', 'locked')),
    locked_by       VARCHAR(40),     -- waiter name/code who locked this round
    locked_at       TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_qr_rounds_session ON dinein_qr_rounds(session_id, round_number);

-- ═══════════ 6. Waiter PIN Codes ═══════════
-- Staff PINs for unlocking served items (boss requirement).
CREATE TABLE IF NOT EXISTS dinein_staff_pins (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id   UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    staff_name    VARCHAR(60) NOT NULL,
    pin_code      VARCHAR(6) NOT NULL,
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_staff_pin_merchant
    ON dinein_staff_pins(merchant_id, pin_code);

-- ═══════════ 7. Booking Reviews ═══════════
CREATE TABLE IF NOT EXISTS dinein_reviews (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    reservation_id  UUID NOT NULL REFERENCES table_reservations(id) ON DELETE CASCADE,
    merchant_id     UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    rating          SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    food_rating     SMALLINT CHECK (food_rating BETWEEN 1 AND 5),
    service_rating  SMALLINT CHECK (service_rating BETWEEN 1 AND 5),
    ambience_rating SMALLINT CHECK (ambience_rating BETWEEN 1 AND 5),
    comment         TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_dinein_review_reservation
    ON dinein_reviews(reservation_id);
CREATE INDEX IF NOT EXISTS idx_dinein_reviews_merchant
    ON dinein_reviews(merchant_id, rating);

-- ═══════════ 8. Enhanced Booking Settings ═══════════
ALTER TABLE merchant_booking_settings ADD COLUMN IF NOT EXISTS allow_preorder BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE merchant_booking_settings ADD COLUMN IF NOT EXISTS allow_group_order BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE merchant_booking_settings ADD COLUMN IF NOT EXISTS qr_ordering_enabled BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE merchant_booking_settings ADD COLUMN IF NOT EXISTS allow_bill_split BOOLEAN NOT NULL DEFAULT TRUE;
ALTER TABLE merchant_booking_settings ADD COLUMN IF NOT EXISTS cancellation_policy TEXT DEFAULT 'Free cancellation up to 2 hours before';
ALTER TABLE merchant_booking_settings ADD COLUMN IF NOT EXISTS cancellation_policy_bn TEXT DEFAULT 'বুকিংয়ের ২ ঘণ্টা আগ পর্যন্ত বিনামূল্যে বাতিল করা যায়';
ALTER TABLE merchant_booking_settings ADD COLUMN IF NOT EXISTS deposit_amount NUMERIC(12,2) DEFAULT 0;
ALTER TABLE merchant_booking_settings ADD COLUMN IF NOT EXISTS min_slots_per_day INTEGER NOT NULL DEFAULT 3;
ALTER TABLE merchant_booking_settings ADD COLUMN IF NOT EXISTS notification_sound BOOLEAN NOT NULL DEFAULT TRUE;
