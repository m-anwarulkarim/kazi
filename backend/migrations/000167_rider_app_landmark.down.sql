-- 000167_rider_app_landmark.down.sql
ALTER TABLE driver_onboarding_applications
    DROP COLUMN IF EXISTS landmark;
