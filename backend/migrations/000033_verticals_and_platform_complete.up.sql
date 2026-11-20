-- 000033: Fraud Alerts, Parcel Orders, Service Bookings, Corporate, Sustainability & Games

CREATE TABLE IF NOT EXISTS fraud_alerts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID REFERENCES users(id) ON DELETE SET NULL,
    order_id        UUID,
    alert_type      VARCHAR(60) NOT NULL, -- velocity, geo_mismatch, promo_abuse, high_value, device_farm
    risk_score      INT NOT NULL DEFAULT 50,
    details         JSONB NOT NULL DEFAULT '{}'::jsonb,
    status          VARCHAR(20) NOT NULL DEFAULT 'open', -- open, investigating, resolved, dismissed
    resolved_by     UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_fraud_alerts_status ON fraud_alerts(status, created_at DESC);

CREATE TABLE IF NOT EXISTS parcel_orders (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tracking_code   VARCHAR(24) NOT NULL UNIQUE,
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    sender_name     VARCHAR(120) NOT NULL,
    sender_phone    VARCHAR(30) NOT NULL,
    pickup_address  TEXT NOT NULL,
    pickup_lat      DOUBLE PRECISION DEFAULT 23.7465,
    pickup_lng      DOUBLE PRECISION DEFAULT 90.3742,
    receiver_name   VARCHAR(120) NOT NULL,
    receiver_phone  VARCHAR(30) NOT NULL,
    dropoff_address TEXT NOT NULL,
    dropoff_lat     DOUBLE PRECISION DEFAULT 23.7925,
    dropoff_lng     DOUBLE PRECISION DEFAULT 90.4078,
    parcel_category VARCHAR(50) NOT NULL DEFAULT 'document', -- document, electronics, food, fragile, clothing, medicine
    weight_kg       NUMERIC(6,2) NOT NULL DEFAULT 1.0,
    is_fragile      BOOLEAN NOT NULL DEFAULT false,
    delivery_fee    BIGINT NOT NULL DEFAULT 6000, -- paisa
    payment_method  VARCHAR(30) NOT NULL DEFAULT 'cod',
    status          VARCHAR(30) NOT NULL DEFAULT 'placed', -- placed, rider_assigned, picked_up, in_transit, delivered, cancelled
    notes           TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_parcel_orders_user ON parcel_orders(user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS service_bookings (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_number  VARCHAR(24) NOT NULL UNIQUE,
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    vertical        VARCHAR(40) NOT NULL, -- home, beauty, laundry, telehealth, travel, transport, events, charity
    service_title   VARCHAR(200) NOT NULL,
    provider_name   VARCHAR(150),
    scheduled_at    TIMESTAMPTZ,
    address         TEXT,
    amount_paisa    BIGINT NOT NULL DEFAULT 0,
    payment_method  VARCHAR(30) NOT NULL DEFAULT 'cod',
    status          VARCHAR(30) NOT NULL DEFAULT 'confirmed', -- confirmed, in_progress, completed, cancelled
    metadata        JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_service_bookings_user ON service_bookings(user_id, vertical, created_at DESC);

CREATE TABLE IF NOT EXISTS corporate_accounts (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_user_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    company_name        VARCHAR(200) NOT NULL,
    company_email       VARCHAR(150) NOT NULL,
    trade_license       VARCHAR(100),
    monthly_budget      BIGINT NOT NULL DEFAULT 5000000, -- paisa (50,000 BDT)
    spent_this_month    BIGINT NOT NULL DEFAULT 0,
    employee_count      INT NOT NULL DEFAULT 10,
    per_employee_limit  BIGINT NOT NULL DEFAULT 50000, -- 500 BDT/day
    cost_center_code    VARCHAR(50),
    status              VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS surplus_food_offers (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id     UUID REFERENCES merchants(id) ON DELETE CASCADE,
    merchant_name   VARCHAR(150) NOT NULL,
    title           VARCHAR(200) NOT NULL,
    original_price  BIGINT NOT NULL, -- paisa
    rescue_price    BIGINT NOT NULL, -- paisa
    quantity_left   INT NOT NULL DEFAULT 5,
    pickup_window   VARCHAR(80) NOT NULL DEFAULT '০৯:০০ PM – ১১:০০ PM',
    co2_saved_kg    NUMERIC(5,2) NOT NULL DEFAULT 1.8,
    is_active       BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS game_rewards (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    game_type       VARCHAR(40) NOT NULL, -- daily_streak, spin_wheel, mystery_box
    reward_label    VARCHAR(150) NOT NULL,
    points_awarded  INT NOT NULL DEFAULT 0,
    coupon_code     VARCHAR(40),
    claimed_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_game_rewards_user ON game_rewards(user_id, claimed_at DESC);

-- Seed sample surplus food rescue offers & initial fraud alert so pages have rich real data immediately
INSERT INTO surplus_food_offers (merchant_id, merchant_name, title, original_price, rescue_price, quantity_left, pickup_window, co2_saved_kg)
SELECT 'b0000000-0000-0000-0000-000000000099', 'Kazi Master Kitchen', 'মাস্টার বিরিয়ানি সারপ্রাইজ বক্স (২ জনের)', 65000, 29000, 6, '০৯:৩০ PM – ১১:০০ PM', 2.4
WHERE EXISTS (SELECT 1 FROM merchants WHERE id = 'b0000000-0000-0000-0000-000000000099')
  AND NOT EXISTS (SELECT 1 FROM surplus_food_offers LIMIT 1);

INSERT INTO surplus_food_offers (merchant_id, merchant_name, title, original_price, rescue_price, quantity_left, pickup_window, co2_saved_kg)
SELECT 'b0000000-0000-0000-0000-000000000099', 'Kazi Master Kitchen', 'বেকারি ও পেস্ট্রি রেসকিউ ব্যাগ', 48000, 19900, 4, '০৮:৩০ PM – ১০:৩০ PM', 1.6
WHERE EXISTS (SELECT 1 FROM merchants WHERE id = 'b0000000-0000-0000-0000-000000000099')
  AND (SELECT count(*) FROM surplus_food_offers) < 2;

INSERT INTO fraud_alerts (alert_type, risk_score, details, status)
SELECT 'promo_abuse', 78, '{"rule":"multiple_coupons_same_ip","attempts":6,"ip":"103.42.19.88"}'::jsonb, 'open'
WHERE NOT EXISTS (SELECT 1 FROM fraud_alerts LIMIT 1);

INSERT INTO fraud_alerts (alert_type, risk_score, details, status)
SELECT 'velocity', 64, '{"rule":"rapid_high_value_cod","orders_10m":4,"amount_bdt":8400}'::jsonb, 'investigating'
WHERE (SELECT count(*) FROM fraud_alerts) < 2;
