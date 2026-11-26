-- Phase BD+UK foundation: per-country config, order/user country + currency, UK allergen catalogue.
-- Additive and idempotent: existing BD rows keep working (all new columns default to BD/BDT).

ALTER TABLE users  ADD COLUMN IF NOT EXISTS country_code VARCHAR(2) NOT NULL DEFAULT 'BD';
ALTER TABLE orders ADD COLUMN IF NOT EXISTS country_code VARCHAR(2) NOT NULL DEFAULT 'BD';
ALTER TABLE orders ADD COLUMN IF NOT EXISTS currency     VARCHAR(3) NOT NULL DEFAULT 'BDT';
CREATE INDEX IF NOT EXISTS idx_users_country_code ON users(country_code);

-- Public, non-secret country configuration served to the apps (GET /api/v1/config/countries).
UPDATE countries SET config = COALESCE(config, '{}'::jsonb) || jsonb_build_object(
    'minor_unit_name', 'paisa', 'minor_units_per_major', 100,
    'phone_prefix', '+880', 'phone_example', '01712345678',
    'distance_unit', 'km', 'address_style', 'bd_area_thana',
    'postcode_required', false, 'prices_include_tax', false, 'tax_label', 'VAT',
    -- BD: no payment_methods list on purpose = every method enabled in admin settings stays available (incl. bnpl).
    'allergen_standard', 'bd_basic', 'legal_region', 'BD'
) WHERE code = 'BD';

UPDATE countries SET config = COALESCE(config, '{}'::jsonb) || jsonb_build_object(
    'minor_unit_name', 'pence', 'minor_units_per_major', 100,
    'phone_prefix', '+44', 'phone_example', '07123456789',
    'distance_unit', 'mi', 'address_style', 'uk_postcode',
    'postcode_required', true, 'prices_include_tax', true, 'tax_label', 'VAT', 'vat_percent', 20,
    'payment_methods', jsonb_build_array('card','apple_pay','google_pay','wallet'),
    'allergen_standard', 'uk_14', 'legal_region', 'GB'
) WHERE code = 'GB';

-- Allergen catalogue: the 14 UK major allergens plus the legacy ids already used by the app.
CREATE TABLE IF NOT EXISTS allergen_catalog (
    code        VARCHAR(40) PRIMARY KEY,
    name_en     VARCHAR(100) NOT NULL,
    name_bn     VARCHAR(100) NOT NULL,
    uk_major    BOOLEAN NOT NULL DEFAULT false,
    sort_order  INT NOT NULL DEFAULT 100
);
INSERT INTO allergen_catalog (code, name_en, name_bn, uk_major, sort_order) VALUES
    ('celery',      'Celery',                    'সেলারি',            true, 10),
    ('gluten',      'Cereals containing gluten', 'গ্লুটেন / গম',        true, 20),
    ('crustaceans', 'Crustaceans',               'চিংড়ি / কাঁকড়া',     true, 30),
    ('egg',         'Eggs',                      'ডিম',              true, 40),
    ('fish',        'Fish',                      'মাছ',              true, 50),
    ('lupin',       'Lupin',                     'লুপিন',            true, 60),
    ('dairy',       'Milk',                      'দুধ ও দুগ্ধজাত',     true, 70),
    ('molluscs',    'Molluscs',                  'ঝিনুক / শামুকজাত',   true, 80),
    ('mustard',     'Mustard',                   'সরিষা',            true, 90),
    ('tree_nuts',   'Tree nuts',                 'কাঠবাদাম/কাজু',     true, 100),
    ('peanuts',     'Peanuts',                   'চিনাবাদাম',         true, 110),
    ('sesame',      'Sesame',                    'তিল',              true, 120),
    ('soy',         'Soya',                      'সয়া',              true, 130),
    ('sulphites',   'Sulphur dioxide / sulphites','সালফাইট',          true, 140),
    ('shellfish',   'Shellfish (legacy)',        'শেলফিশ (পুরনো)',     false, 200)
ON CONFLICT (code) DO NOTHING;
