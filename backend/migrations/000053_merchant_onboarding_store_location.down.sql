ALTER TABLE merchant_onboarding_applications
    DROP COLUMN IF EXISTS store_phone,
    DROP COLUMN IF EXISTS full_address,
    DROP COLUMN IF EXISTS latitude,
    DROP COLUMN IF EXISTS longitude,
    DROP COLUMN IF EXISTS logo_url,
    DROP COLUMN IF EXISTS store_photo_url;
