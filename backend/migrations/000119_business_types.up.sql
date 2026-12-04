-- Dynamic, admin-managed business types (replaces the hard-coded list in the UI).
-- base_type decides which built-in behaviour preset (menu, KDS labels, registration fields)
-- a type inherits: restaurant | pharmacy | grocery_mart | cloud_kitchen.

ALTER TABLE merchants DROP CONSTRAINT IF EXISTS merchants_business_type_check;

CREATE TABLE IF NOT EXISTS business_types (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug           VARCHAR(30)  NOT NULL UNIQUE,
    label_en       VARCHAR(80)  NOT NULL,
    label_bn       VARCHAR(80)  NOT NULL DEFAULT '',
    description_en VARCHAR(160) NOT NULL DEFAULT '',
    description_bn VARCHAR(160) NOT NULL DEFAULT '',
    icon           VARCHAR(30)  NOT NULL DEFAULT 'store',
    base_type      VARCHAR(30)  NOT NULL DEFAULT 'restaurant',
    sort_order     INT          NOT NULL DEFAULT 100,
    is_active      BOOLEAN      NOT NULL DEFAULT true,
    is_system      BOOLEAN      NOT NULL DEFAULT false,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_business_types_active ON business_types(is_active, sort_order);

-- Custom types merchants ask for while signing up ("Other" field). Admin approves or rejects.
CREATE TABLE IF NOT EXISTS business_type_requests (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          UUID        NOT NULL,
    merchant_id      UUID,
    application_id   UUID,
    requested_name   VARCHAR(80) NOT NULL,
    details          TEXT        NOT NULL DEFAULT '',
    status           VARCHAR(20) NOT NULL DEFAULT 'pending', -- pending | approved | rejected
    business_type_id UUID REFERENCES business_types(id) ON DELETE SET NULL,
    reviewer_id      UUID,
    rejection_reason TEXT,
    reviewed_at      TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_btr_status ON business_type_requests(status, created_at DESC);

INSERT INTO business_types (slug, label_en, label_bn, description_en, description_bn, icon, base_type, sort_order, is_system) VALUES
    ('restaurant',    'Restaurant & Cafe', 'রেস্তোরাঁ ও ক্যাফে', 'Dine-in, takeaway & delivery', 'খাবার ও ফাস্টফুড',         'utensils',     'restaurant',    10, true),
    ('pharmacy',      'Pharmacy',          'ফার্মেসি',            'Medicine & Health',            'ওষুধ ও হেলথকেয়ার',        'pill',         'pharmacy',      20, true),
    ('grocery_mart',  'Grocery & Mart',    'গ্রোসারি ও মার্ট',    'Groceries & FMCG',             'মুদি ও নিত্যপ্রয়োজনীয়',   'shopping-bag', 'grocery_mart',  30, true),
    ('cloud_kitchen', 'Cloud Kitchen',     'ক্লাউড কিচেন',        'Delivery-only food',           'হোমমেড ও ডেলিভারি অনলি',   'cooking-pot',  'cloud_kitchen', 40, true)
ON CONFLICT (slug) DO NOTHING;
