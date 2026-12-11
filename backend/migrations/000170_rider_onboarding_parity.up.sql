-- 000170_rider_onboarding_parity.up.sql
-- Full field parity between driver_onboarding_applications and drivers + driver_id cross-link

ALTER TABLE driver_onboarding_applications
    ADD COLUMN IF NOT EXISTS driver_id         UUID REFERENCES drivers(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS country_id        UUID REFERENCES countries(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS email             VARCHAR(255),
    ADD COLUMN IF NOT EXISTS city_name         VARCHAR(100),
    ADD COLUMN IF NOT EXISTS home_zone_id      UUID REFERENCES zones(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS fleet_type        VARCHAR(20) NOT NULL DEFAULT 'kazi_system'
        CHECK (fleet_type IN ('merchant_own', 'kazi_system', 'third_party')),
    ADD COLUMN IF NOT EXISTS merchant_id       UUID REFERENCES merchants(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS max_weight_kg     NUMERIC(6,2) NOT NULL DEFAULT 10.00,
    ADD COLUMN IF NOT EXISTS vehicle_brand     VARCHAR(80),
    ADD COLUMN IF NOT EXISTS vehicle_model     VARCHAR(80),
    ADD COLUMN IF NOT EXISTS vehicle_color     VARCHAR(40),
    ADD COLUMN IF NOT EXISTS license_back_url  VARCHAR(500),
    ADD COLUMN IF NOT EXISTS avatar_url        VARCHAR(500),
    ADD COLUMN IF NOT EXISTS sos_contact_name  VARCHAR(100),
    ADD COLUMN IF NOT EXISTS sos_contact_phone VARCHAR(30),
    ADD COLUMN IF NOT EXISTS bank_account      JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS nid_verified      BOOLEAN NOT NULL DEFAULT false;

-- Backfill driver_id for already-approved applications
UPDATE driver_onboarding_applications doa
SET driver_id = d.id
FROM drivers d
WHERE d.user_id = doa.user_id
  AND d.deleted_at IS NULL
  AND doa.status = 'approved'
  AND doa.driver_id IS NULL;

CREATE INDEX IF NOT EXISTS idx_doa_driver_id
    ON driver_onboarding_applications (driver_id)
    WHERE driver_id IS NOT NULL;
