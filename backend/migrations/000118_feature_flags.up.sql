-- Normalize existing "grocery" to "grocery_mart"
UPDATE merchants SET business_type = 'grocery_mart' WHERE business_type = 'grocery';

-- Business-type-level feature flags (admin controls which features each type can access)
CREATE TABLE IF NOT EXISTS business_type_feature_flags (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    business_type VARCHAR(30) NOT NULL,
    feature_key VARCHAR(50) NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(business_type, feature_key)
);
CREATE INDEX idx_btff_business_type ON business_type_feature_flags(business_type);

-- Per-merchant feature overrides (admin overrides type-level defaults for a specific merchant)
CREATE TABLE IF NOT EXISTS merchant_feature_overrides (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    feature_key VARCHAR(50) NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(merchant_id, feature_key)
);
CREATE INDEX idx_mfo_merchant_id ON merchant_feature_overrides(merchant_id);

-- Seed default disabled features for pharmacy and grocery_mart
INSERT INTO business_type_feature_flags (business_type, feature_key, enabled) VALUES
    ('pharmacy', 'dine_in', false),
    ('pharmacy', 'floor_live', false),
    ('pharmacy', 'floor_plan', false),
    ('pharmacy', 'subscriptions', false),
    ('grocery_mart', 'dine_in', false),
    ('grocery_mart', 'floor_live', false),
    ('grocery_mart', 'floor_plan', false),
    ('grocery_mart', 'subscriptions', false)
ON CONFLICT DO NOTHING;
