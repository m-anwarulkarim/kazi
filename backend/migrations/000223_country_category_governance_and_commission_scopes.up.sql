-- Migration 000223: Country-scoped category governance, granular admin root edit/delete locks,
-- and Country & City scopes on commission_rules.

-- 1. Country-level Category Governance Policies (Merchant Override > Country Policy > Global Default)
CREATE TABLE IF NOT EXISTS country_category_policies (
    country_id UUID PRIMARY KEY REFERENCES countries(id) ON DELETE CASCADE,
    default_merchant_mode VARCHAR(32) NOT NULL DEFAULT 'full_access'
        CHECK (default_merchant_mode IN ('full_access', 'subcategories_only', 'read_only')),
    admin_root_protection VARCHAR(24) NOT NULL DEFAULT 'lock_both'
        CHECK (admin_root_protection IN ('lock_both', 'lock_delete_only', 'unlocked')),
    protect_admin_roots BOOLEAN NOT NULL DEFAULT true,
    allow_merchant_reorder BOOLEAN NOT NULL DEFAULT true,
    allow_merchant_icon_upload BOOLEAN NOT NULL DEFAULT true,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Optional granular root protection override on merchant_category_policies (when table exists)
CREATE TABLE IF NOT EXISTS merchant_category_policies (
    merchant_id UUID PRIMARY KEY REFERENCES merchants(id) ON DELETE CASCADE,
    mode VARCHAR(30) NOT NULL DEFAULT 'inherit',
    note TEXT,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE merchant_category_policies
    ADD COLUMN IF NOT EXISTS admin_root_protection VARCHAR(24);

-- 2. Country & City Scopes on commission_rules
ALTER TABLE commission_rules
    ADD COLUMN IF NOT EXISTS country_id UUID REFERENCES countries(id) ON DELETE CASCADE,
    ADD COLUMN IF NOT EXISTS city_name VARCHAR(120);

CREATE INDEX IF NOT EXISTS idx_commission_rules_country_scope
    ON commission_rules (rule_type, country_id)
    WHERE country_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_commission_rules_city_scope
    ON commission_rules (rule_type, LOWER(city_name))
    WHERE city_name IS NOT NULL AND city_name <> '';

ALTER TABLE commission_rules
    DROP CONSTRAINT IF EXISTS commission_rules_rule_type_check;

ALTER TABLE commission_rules
    ADD CONSTRAINT commission_rules_rule_type_check
    CHECK (rule_type IN ('global', 'country', 'city', 'zone', 'merchant', 'category', 'product'));
