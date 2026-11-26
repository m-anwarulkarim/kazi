-- Phase 7: Multi-Currency FX Rates, Regional Operating Rules, Feature-Phone SMS Ordering & Accessibility Preferences

CREATE TABLE IF NOT EXISTS currency_rates (
    currency        VARCHAR(3) PRIMARY KEY,
    name            VARCHAR(60) NOT NULL,
    symbol          VARCHAR(10) NOT NULL,
    rate_from_bdt   NUMERIC(14,6) NOT NULL, -- 1 BDT = rate_from_bdt target currency
    vat_pct         NUMERIC(5,2) DEFAULT 0,
    commission_pct  NUMERIC(5,2) DEFAULT 15,
    country_code    VARCHAR(3) DEFAULT 'BD',
    is_active       BOOLEAN DEFAULT true,
    updated_at      TIMESTAMPTZ DEFAULT now()
);

INSERT INTO currency_rates (currency, name, symbol, rate_from_bdt, vat_pct, commission_pct, country_code) VALUES
    ('BDT', 'Bangladeshi Taka', '৳', 1.000000, 5.00, 15.00, 'BD'),
    ('USD', 'US Dollar', '$', 0.008400, 8.25, 18.00, 'US'),
    ('GBP', 'British Pound', '£', 0.006600, 20.00, 18.00, 'GB'),
    ('EUR', 'Euro', '€', 0.007700, 19.00, 17.50, 'EU'),
    ('AED', 'UAE Dirham', 'د.إ', 0.030800, 5.00, 16.00, 'AE'),
    ('SAR', 'Saudi Riyal', '﷼', 0.031500, 15.00, 16.00, 'SA')
ON CONFLICT (currency) DO NOTHING;

-- Feature-Phone Inbound SMS Ordering & Status Webhook Logs
CREATE TABLE IF NOT EXISTS sms_inbound_orders (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    phone           VARCHAR(30) NOT NULL,
    raw_message     TEXT NOT NULL,
    parsed_command  VARCHAR(30) DEFAULT 'ORDER',
    item_keyword    VARCHAR(120) DEFAULT '',
    quantity        INTEGER DEFAULT 1,
    area            VARCHAR(120) DEFAULT '',
    order_id        UUID,
    status          VARCHAR(20) DEFAULT 'parsed' CHECK (status IN ('parsed','ordered','status_reply','failed')),
    reply_message   TEXT DEFAULT '',
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_sms_inbound_phone ON sms_inbound_orders(phone, created_at DESC);

-- Accessibility, Low-Bandwidth & Localization User Preferences
CREATE TABLE IF NOT EXISTS user_accessibility_prefs (
    user_id             UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    low_bandwidth       BOOLEAN DEFAULT false,
    senior_mode         BOOLEAN DEFAULT false,
    high_contrast       BOOLEAN DEFAULT false,
    preferred_currency  VARCHAR(3) DEFAULT 'BDT',
    preferred_locale    VARCHAR(10) DEFAULT 'en',
    updated_at          TIMESTAMPTZ DEFAULT now()
);
