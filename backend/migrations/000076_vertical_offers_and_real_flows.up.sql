-- ============================================================================
-- Migration 000076: Service Offers & Real 8-Vertical Booking Flows (Phase 1)
-- ============================================================================

CREATE TABLE IF NOT EXISTS service_offers (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vertical           VARCHAR(40) NOT NULL CHECK (vertical IN ('home','beauty','laundry','telehealth','travel','transport','events','charity')),
    category           VARCHAR(60) NOT NULL DEFAULT 'general',
    title              VARCHAR(200) NOT NULL,
    title_bn           VARCHAR(200),
    description        TEXT,
    description_bn     TEXT,
    provider_name      VARCHAR(150) NOT NULL,
    provider_name_bn   VARCHAR(150),
    price_paisa        BIGINT NOT NULL DEFAULT 0 CHECK (price_paisa >= 0),
    duration_label     VARCHAR(80) NOT NULL DEFAULT '',
    duration_label_bn  VARCHAR(80),
    badge              VARCHAR(60),
    badge_bn           VARCHAR(60),
    image_url          TEXT,
    rating_avg         NUMERIC(3,2) NOT NULL DEFAULT 0.00,
    rating_count       INT NOT NULL DEFAULT 0,
    bookings_count     INT NOT NULL DEFAULT 0,
    total_capacity     INT,
    metadata           JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_featured        BOOLEAN NOT NULL DEFAULT false,
    is_active          BOOLEAN NOT NULL DEFAULT true,
    sort_order         INT NOT NULL DEFAULT 0,
    created_by         UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_service_offers_vertical_active
    ON service_offers (vertical, is_active, is_featured DESC, sort_order DESC, created_at DESC);

ALTER TABLE service_bookings
    ADD COLUMN IF NOT EXISTS offer_id UUID REFERENCES service_offers(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS domain_record_id UUID,
    ADD COLUMN IF NOT EXISTS domain_table VARCHAR(60),
    ADD COLUMN IF NOT EXISTS ticket_code VARCHAR(64),
    ADD COLUMN IF NOT EXISTS seat_labels JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS quantity INT NOT NULL DEFAULT 1,
    ADD COLUMN IF NOT EXISTS payment_status VARCHAR(20) NOT NULL DEFAULT 'pending',
    ADD COLUMN IF NOT EXISTS notes TEXT,
    ADD COLUMN IF NOT EXISTS rating SMALLINT,
    ADD COLUMN IF NOT EXISTS review_comment TEXT;

CREATE INDEX IF NOT EXISTS idx_service_bookings_offer_status
    ON service_bookings (offer_id, status);

CREATE UNIQUE INDEX IF NOT EXISTS idx_service_bookings_ticket_code
    ON service_bookings (ticket_code)
    WHERE ticket_code IS NOT NULL AND ticket_code <> '';

-- Wire existing 000022 vertical domain tables cleanly with service_offers
ALTER TABLE telehealth_sessions ALTER COLUMN doctor_id DROP NOT NULL;
ALTER TABLE telehealth_sessions
    ADD COLUMN IF NOT EXISTS offer_id UUID REFERENCES service_offers(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS doctor_name VARCHAR(150),
    ADD COLUMN IF NOT EXISTS meeting_url TEXT,
    ADD COLUMN IF NOT EXISTS prescription_notes TEXT;

ALTER TABLE event_tickets
    ADD COLUMN IF NOT EXISTS offer_id UUID REFERENCES service_offers(id) ON DELETE SET NULL;

ALTER TABLE transport_tickets
    ADD COLUMN IF NOT EXISTS offer_id UUID REFERENCES service_offers(id) ON DELETE SET NULL;

ALTER TABLE travel_bookings
    ADD COLUMN IF NOT EXISTS offer_id UUID REFERENCES service_offers(id) ON DELETE SET NULL;

ALTER TABLE home_service_bookings
    ADD COLUMN IF NOT EXISTS offer_id UUID REFERENCES service_offers(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS notes TEXT;

ALTER TABLE charity_donations
    ADD COLUMN IF NOT EXISTS offer_id UUID REFERENCES service_offers(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS donor_note TEXT;
