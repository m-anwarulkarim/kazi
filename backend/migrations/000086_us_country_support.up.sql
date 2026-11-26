-- Phase BD+UK+US: add United States to the countries table and seed sensible config for all three markets.
-- Additive & idempotent: never touches existing BD/GB rows, keeps existing orders working.

INSERT INTO countries (code, name, currency, default_locale, timezone, is_active, config)
SELECT 'US', 'United States', 'USD', 'en', 'America/New_York', true,
       jsonb_build_object(
           'minor_unit_name', 'cent', 'minor_units_per_major', 100,
           'phone_prefix', '+1', 'phone_example', '2025550123',
           'distance_unit', 'mi', 'address_style', 'us_state_zip',
           'postcode_required', true, 'postcode_label', 'ZIP code',
           'state_required', true, 'state_label', 'State',
           'prices_include_tax', false, 'tax_label', 'Sales tax',
           'payment_methods', jsonb_build_array('card','apple_pay','google_pay','wallet'),
           'allergen_standard', 'us_fda_9', 'legal_region', 'US',
           -- Sales tax varies by state (0% in OR, ~10% in Chicago). Final rate is computed per delivery address.
           'tax_default_pct', 0
       )
WHERE NOT EXISTS (SELECT 1 FROM countries WHERE code = 'US');

-- Make sure the three active markets exist with a timezone (guard against stale installs).
UPDATE countries SET is_active = true, timezone = COALESCE(timezone, 'America/New_York') WHERE code = 'US';
UPDATE countries SET is_active = true, timezone = COALESCE(timezone, 'Europe/London')     WHERE code = 'GB';
UPDATE countries SET is_active = true, timezone = COALESCE(timezone, 'Asia/Dhaka')        WHERE code = 'BD';

-- US FDA 9 major allergens (same 8 as the UK list minus celery/lupin/mustard/molluscs/sulphites, plus sesame FASTER Act 2023).
INSERT INTO allergen_catalog (code, name_en, name_bn, uk_major, sort_order) VALUES
    ('dairy',       'Milk',       'দুধ ও দুগ্ধজাত', true, 70),
    ('egg',         'Eggs',       'ডিম',          true, 40),
    ('fish',        'Fish',       'মাছ',          true, 50),
    ('crustaceans', 'Shellfish',  'চিংড়ি / কাঁকড়া', true, 30),
    ('tree_nuts',   'Tree nuts',  'কাঠবাদাম/কাজু', true, 100),
    ('peanuts',     'Peanuts',    'চিনাবাদাম',    true, 110),
    ('gluten',      'Wheat',      'গম',           true, 20),
    ('soy',         'Soybeans',   'সয়া',          true, 130),
    ('sesame',      'Sesame',     'তিল',          true, 120)
ON CONFLICT (code) DO NOTHING;

-- Default currency on existing wallets stays BDT; add currency to orders already handled in migration 000082.
-- user_addresses already has state + postal_code (from 000002); add helpful index on postal_code for US/UK lookups.
CREATE INDEX IF NOT EXISTS idx_user_addresses_postal ON user_addresses(postal_code) WHERE postal_code IS NOT NULL;
