ALTER TABLE merchant_onboarding_applications
    DROP COLUMN IF EXISTS country_code,
    DROP COLUMN IF EXISTS postal_code,
    DROP COLUMN IF EXISTS state_code;
