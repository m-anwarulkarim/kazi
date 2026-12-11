-- 000167_rider_app_landmark.up.sql
ALTER TABLE driver_onboarding_applications
    ADD COLUMN IF NOT EXISTS landmark VARCHAR(255) NULL;
