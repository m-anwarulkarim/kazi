-- 000170_rider_onboarding_parity.down.sql

DROP INDEX IF EXISTS idx_doa_driver_id;

ALTER TABLE driver_onboarding_applications
    DROP COLUMN IF EXISTS nid_verified,
    DROP COLUMN IF EXISTS bank_account,
    DROP COLUMN IF EXISTS sos_contact_phone,
    DROP COLUMN IF EXISTS sos_contact_name,
    DROP COLUMN IF EXISTS avatar_url,
    DROP COLUMN IF EXISTS license_back_url,
    DROP COLUMN IF EXISTS vehicle_color,
    DROP COLUMN IF EXISTS vehicle_model,
    DROP COLUMN IF EXISTS vehicle_brand,
    DROP COLUMN IF EXISTS max_weight_kg,
    DROP COLUMN IF EXISTS merchant_id,
    DROP COLUMN IF EXISTS fleet_type,
    DROP COLUMN IF EXISTS home_zone_id,
    DROP COLUMN IF EXISTS city_name,
    DROP COLUMN IF EXISTS email,
    DROP COLUMN IF EXISTS country_id,
    DROP COLUMN IF EXISTS driver_id;
