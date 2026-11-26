ALTER TABLE merchant_onboarding_applications
    ADD COLUMN IF NOT EXISTS country_code VARCHAR(3) NOT NULL DEFAULT 'BD',
    ADD COLUMN IF NOT EXISTS postal_code  VARCHAR(30) DEFAULT '',
    ADD COLUMN IF NOT EXISTS state_code   VARCHAR(50) DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_merchants_country_id ON merchants(country_id);
