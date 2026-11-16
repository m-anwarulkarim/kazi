-- ============================================================================
-- Migration 000022: Super-App Verticals (8 tables)
-- ============================================================================

-- 1. p2p_transfers
CREATE TABLE p2p_transfers (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sender_id       UUID NOT NULL REFERENCES users(id),
    receiver_id     UUID NOT NULL REFERENCES users(id),
    amount          BIGINT NOT NULL,
    currency        VARCHAR(3) DEFAULT 'BDT',
    note            TEXT,
    status          VARCHAR(20) CHECK (status IN ('pending','completed','failed','reversed')),
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_p2p_sender_id ON p2p_transfers(sender_id);
CREATE INDEX idx_p2p_receiver_id ON p2p_transfers(receiver_id);

-- 2. charity_donations
CREATE TABLE charity_donations (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id),
    order_id        UUID,
    charity_name    VARCHAR(200),
    amount          BIGINT NOT NULL,
    type            VARCHAR(20) CHECK (type IN ('roundup','fixed','voluntary')),
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_charity_donations_user_id ON charity_donations(user_id);

-- 3. travel_bookings
CREATE TABLE travel_bookings (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id),
    booking_type    VARCHAR(20) CHECK (booking_type IN ('hotel','flight','tour_package')),
    provider        VARCHAR(100),
    provider_ref    VARCHAR(200),
    details         JSONB,
    amount          BIGINT,
    status          VARCHAR(20) CHECK (status IN ('pending','confirmed','cancelled','completed')),
    booked_at       TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_travel_bookings_user_id ON travel_bookings(user_id);

-- 4. home_service_bookings
CREATE TABLE home_service_bookings (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id),
    service_type    VARCHAR(30) CHECK (service_type IN ('cleaning','plumbing','electrical','ac_repair','beauty','massage','laundry')),
    provider_id     UUID REFERENCES users(id),
    address_id      UUID REFERENCES user_addresses(id),
    scheduled_at    TIMESTAMPTZ NOT NULL,
    duration_mins   INTEGER,
    amount          BIGINT,
    status          VARCHAR(20) CHECK (status IN ('pending','confirmed','in_progress','completed','cancelled')),
    rating          NUMERIC(2,1),
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_home_service_user_id ON home_service_bookings(user_id);

-- 5. telehealth_sessions
CREATE TABLE telehealth_sessions (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    patient_id              UUID NOT NULL REFERENCES users(id),
    doctor_id               UUID NOT NULL REFERENCES users(id),
    type                    VARCHAR(20) CHECK (type IN ('video','chat','audio')),
    symptoms                TEXT,
    diagnosis               TEXT,
    prescription            JSONB,
    prescription_pdf_url    VARCHAR(500),
    scheduled_at            TIMESTAMPTZ,
    started_at              TIMESTAMPTZ,
    ended_at                TIMESTAMPTZ,
    duration_mins           INTEGER,
    amount                  BIGINT,
    status                  VARCHAR(20) CHECK (status IN ('scheduled','in_progress','completed','cancelled','no_show')),
    created_at              TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_telehealth_patient_id ON telehealth_sessions(patient_id);
CREATE INDEX idx_telehealth_doctor_id ON telehealth_sessions(doctor_id);

-- 6. event_tickets
CREATE TABLE event_tickets (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id),
    event_name      VARCHAR(200),
    event_type      VARCHAR(20) CHECK (event_type IN ('movie','concert','theatre','sports','conference')),
    venue           VARCHAR(200),
    event_date      TIMESTAMPTZ,
    seat_info       JSONB,
    quantity        INTEGER DEFAULT 1,
    amount          BIGINT,
    ticket_code     VARCHAR(50) UNIQUE,
    status          VARCHAR(20) CHECK (status IN ('booked','confirmed','used','cancelled','expired')),
    provider        VARCHAR(100),
    provider_ref    VARCHAR(200),
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_event_tickets_user_id ON event_tickets(user_id);

-- 7. transport_tickets
CREATE TABLE transport_tickets (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id),
    type            VARCHAR(20) CHECK (type IN ('bus','train','metro','ferry')),
    route           VARCHAR(200),
    from_station    VARCHAR(100),
    to_station      VARCHAR(100),
    departure_at    TIMESTAMPTZ,
    seat_info       VARCHAR(50),
    amount          BIGINT,
    ticket_code     VARCHAR(50) UNIQUE,
    status          VARCHAR(20) CHECK (status IN ('booked','confirmed','used','cancelled','expired')),
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_transport_tickets_user_id ON transport_tickets(user_id);

-- 8. fresh_market_orders
CREATE TABLE fresh_market_orders (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id                 UUID NOT NULL REFERENCES users(id),
    shopper_id              UUID REFERENCES users(id),
    market_name             VARCHAR(200),
    items                   JSONB,
    estimated_total         BIGINT,
    actual_total            BIGINT,
    status                  VARCHAR(20) CHECK (status IN ('pending','shopping','review','confirmed','delivering','delivered','cancelled')),
    delivery_address_id     UUID REFERENCES user_addresses(id),
    created_at              TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_fresh_market_user_id ON fresh_market_orders(user_id);

-- 9. mini_game_scores
CREATE TABLE mini_game_scores (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id),
    game_slug       VARCHAR(50) NOT NULL,
    score           INTEGER NOT NULL,
    reward_points   INTEGER DEFAULT 0,
    played_at       TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_mini_game_scores_user_id ON mini_game_scores(user_id);
CREATE INDEX idx_mini_game_scores_game_slug ON mini_game_scores(game_slug);
