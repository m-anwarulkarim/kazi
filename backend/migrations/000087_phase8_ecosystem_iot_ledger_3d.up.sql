-- Phase 8: Developer API & Mini-Apps, Smart Lockers, EV/Cold-Chain/Dark-Store IoT, B2B Wholesale, SHA-256 Ledger & 3D/AR

-- 1. Developer API & Mini-App Ecosystem Extensions
ALTER TABLE api_keys
    ADD COLUMN IF NOT EXISTS user_id UUID REFERENCES users(id);

ALTER TABLE mini_apps
    ADD COLUMN IF NOT EXISTS category VARCHAR(60) DEFAULT 'utility',
    ADD COLUMN IF NOT EXISTS version  VARCHAR(20) DEFAULT '1.0.0';

CREATE TABLE IF NOT EXISTS webhook_delivery_logs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    webhook_id      UUID NOT NULL REFERENCES webhooks(id) ON DELETE CASCADE,
    event_type      VARCHAR(80) NOT NULL,
    payload         JSONB NOT NULL DEFAULT '{}',
    response_status INTEGER DEFAULT 200,
    response_body   TEXT DEFAULT '',
    delivered_at    TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE IF NOT EXISTS mini_app_installs (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    mini_app_id UUID NOT NULL REFERENCES mini_apps(id) ON DELETE CASCADE,
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ DEFAULT now(),
    UNIQUE(mini_app_id, user_id)
);

-- 2. Contactless Smart Parcel Lockers
CREATE TABLE IF NOT EXISTS smart_lockers (
    id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    locker_code            VARCHAR(40) UNIQUE NOT NULL,
    location_name          VARCHAR(150) NOT NULL,
    zone_name              VARCHAR(100) NOT NULL,
    lat                    NUMERIC(10,6) DEFAULT 23.8103,
    lng                    NUMERIC(10,6) DEFAULT 90.4125,
    total_compartments     INTEGER DEFAULT 24,
    available_compartments INTEGER DEFAULT 18,
    status                 VARCHAR(20) DEFAULT 'online' CHECK (status IN ('online','maintenance','offline')),
    created_at             TIMESTAMPTZ DEFAULT now()
);

INSERT INTO smart_lockers (locker_code, location_name, zone_name, lat, lng, total_compartments, available_compartments) VALUES
    ('KAZI-LCK-GUL01', 'Gulshan-2 DCC Hub Locker', 'Gulshan', 23.7948, 90.4144, 32, 24),
    ('KAZI-LCK-DMD02', 'Dhanmondi 27 Metro Point', 'Dhanmondi', 23.7516, 90.3765, 24, 19),
    ('KAZI-LCK-UTT03', 'Uttara Sector-7 Plaza Locker', 'Uttara', 23.8682, 90.3980, 28, 22)
ON CONFLICT (locker_code) DO NOTHING;

CREATE TABLE IF NOT EXISTS locker_bookings (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    locker_id   UUID NOT NULL REFERENCES smart_lockers(id) ON DELETE CASCADE,
    order_id    UUID,
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    pickup_pin  VARCHAR(10) NOT NULL,
    status      VARCHAR(20) DEFAULT 'assigned' CHECK (status IN ('assigned','deposited','picked_up','expired')),
    deposited_at TIMESTAMPTZ,
    picked_up_at TIMESTAMPTZ,
    created_at  TIMESTAMPTZ DEFAULT now()
);

-- 3. EV Battery Swap Stations & Dark Store Telemetry
CREATE TABLE IF NOT EXISTS ev_swap_stations (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    station_name         VARCHAR(150) NOT NULL,
    area                 VARCHAR(100) NOT NULL,
    lat                  NUMERIC(10,6) DEFAULT 23.7805,
    lng                  NUMERIC(10,6) DEFAULT 90.4067,
    available_batteries  INTEGER DEFAULT 12,
    total_slots          INTEGER DEFAULT 16,
    price_per_swap_paisa BIGINT DEFAULT 8000,
    is_active            BOOLEAN DEFAULT true,
    created_at           TIMESTAMPTZ DEFAULT now()
);

INSERT INTO ev_swap_stations (station_name, area, lat, lng, available_batteries, total_slots, price_per_swap_paisa) VALUES
    ('KAZI EV Swap Hub — Banani', 'Banani', 23.7937, 90.4066, 14, 16, 8000),
    ('KAZI EV Swap Hub — Mirpur-10', 'Mirpur', 23.8069, 90.3687, 11, 16, 7500),
    ('KAZI EV Swap Hub — Motijheel', 'Motijheel', 23.7330, 90.4172, 9, 12, 8000)
ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS dark_store_picks (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id         UUID REFERENCES merchants(id) ON DELETE SET NULL,
    order_id            UUID,
    picker_name         VARCHAR(120) DEFAULT 'Auto Picker',
    item_count          INTEGER DEFAULT 1,
    pick_duration_sec   INTEGER DEFAULT 120,
    shrinkage_units     INTEGER DEFAULT 0,
    stockout_risk_score NUMERIC(4,2) DEFAULT 0.15,
    created_at          TIMESTAMPTZ DEFAULT now()
);

-- 4. B2B Producer-to-Retailer Wholesale Marketplace
CREATE TABLE IF NOT EXISTS b2b_wholesale_offers (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    producer_name    VARCHAR(150) NOT NULL,
    category         VARCHAR(60) NOT NULL,
    product_name     VARCHAR(150) NOT NULL,
    product_name_bn  VARCHAR(150) DEFAULT '',
    min_order_kg     INTEGER DEFAULT 20,
    unit_price_paisa BIGINT NOT NULL,
    available_kg     INTEGER DEFAULT 500,
    origin_region    VARCHAR(100) DEFAULT 'Bogura',
    is_active        BOOLEAN DEFAULT true,
    created_at       TIMESTAMPTZ DEFAULT now()
);

INSERT INTO b2b_wholesale_offers (producer_name, category, product_name, product_name_bn, min_order_kg, unit_price_paisa, available_kg, origin_region) VALUES
    ('Padma Agro Cooperative', 'Rice & Grains', 'Dinajpur Miniket Rice (Wholesale)', 'দিনাজপুর মিনিকেট চাল (হোলসেল)', 50, 6800, 2000, 'Dinajpur'),
    ('Bogra Fresh Farms', 'Vegetables', 'Grade-A Red Potato (Sack)', 'বগুড়ার লাল আলু (বস্তা)', 40, 3800, 1500, 'Bogura'),
    ('Cox Coastal Fisheries', 'Fish & Seafood', 'Fresh Frozen Bagda Shrimp', 'তাজা বাগদা চিংড়ি (হোলসেল)', 20, 65000, 400, 'Cox''s Bazar')
ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS b2b_wholesale_orders (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    offer_id           UUID NOT NULL REFERENCES b2b_wholesale_offers(id) ON DELETE CASCADE,
    buyer_user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    buyer_merchant_id  UUID REFERENCES merchants(id) ON DELETE SET NULL,
    quantity_kg        INTEGER NOT NULL,
    total_amount_paisa BIGINT NOT NULL,
    status             VARCHAR(20) DEFAULT 'confirmed' CHECK (status IN ('pending','confirmed','dispatched','delivered')),
    created_at         TIMESTAMPTZ DEFAULT now()
);

-- 5. Tamper-Evident Cryptographic SHA-256 Supply-Chain & Delivery Proof Ledger
CREATE TABLE IF NOT EXISTS supply_chain_ledger (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    verification_code VARCHAR(40) UNIQUE NOT NULL,
    entity_type       VARCHAR(30) NOT NULL CHECK (entity_type IN ('delivery_proof','farm_batch','cold_chain')),
    order_id          UUID,
    batch_lot         VARCHAR(80) DEFAULT '',
    origin_farm       VARCHAR(150) DEFAULT '',
    product_name      VARCHAR(150) DEFAULT '',
    temperature_c     NUMERIC(5,2),
    payload           JSONB NOT NULL DEFAULT '{}',
    prev_hash         VARCHAR(64) NOT NULL,
    block_hash        VARCHAR(64) NOT NULL,
    created_at        TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_supply_ledger_code ON supply_chain_ledger(verification_code);

-- 6. 3D / AR Product Preview Support
ALTER TABLE products
    ADD COLUMN IF NOT EXISTS model_3d_url VARCHAR(500) DEFAULT '',
    ADD COLUMN IF NOT EXISTS ar_scale     VARCHAR(40) DEFAULT '1 1 1';
