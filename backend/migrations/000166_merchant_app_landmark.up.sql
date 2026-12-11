-- 000166_merchant_app_landmark.up.sql
ALTER TABLE merchant_onboarding_applications
    ADD COLUMN IF NOT EXISTS landmark VARCHAR(255) NULL;
