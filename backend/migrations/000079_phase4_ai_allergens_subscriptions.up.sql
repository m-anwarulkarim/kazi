-- Phase 4: Allergen AI Guard, AI Spending Coach & Bundles, and Subscription Boxes

-- 1. Allergen Profile & AI Monthly Spending Coach Budget Target
ALTER TABLE user_food_preferences
    ADD COLUMN IF NOT EXISTS allergen_tags JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS hard_block_allergens BOOLEAN NOT NULL DEFAULT true,
    ADD COLUMN IF NOT EXISTS monthly_budget_paisa BIGINT NOT NULL DEFAULT 1500000;

CREATE INDEX IF NOT EXISTS idx_products_allergens_gin ON products USING GIN(allergens);

-- 2. Activate Subscription Boxes & Items (000026 + Auto-Replenishment extensions)
CREATE TABLE IF NOT EXISTS subscription_boxes (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    merchant_id         UUID REFERENCES merchants(id) ON DELETE SET NULL,
    name                VARCHAR(200) NOT NULL,
    box_type            VARCHAR(30) NOT NULL DEFAULT 'daily',
    frequency           VARCHAR(20) NOT NULL DEFAULT 'daily',
    delivery_time       TIME,
    delivery_address_id UUID,
    delivery_address    TEXT,
    delivery_slot       VARCHAR(60),
    price_per_delivery  BIGINT NOT NULL DEFAULT 0,
    payment_method      VARCHAR(30) DEFAULT 'wallet',
    is_active           BOOLEAN NOT NULL DEFAULT true,
    next_delivery_at    TIMESTAMPTZ,
    skip_until          DATE,
    skipped_dates       JSONB NOT NULL DEFAULT '[]'::jsonb,
    auto_replenish_threshold INT NOT NULL DEFAULT 0,
    paused_reason       TEXT,
    total_deliveries    INT NOT NULL DEFAULT 0,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE subscription_boxes
    ADD COLUMN IF NOT EXISTS delivery_address TEXT,
    ADD COLUMN IF NOT EXISTS delivery_slot VARCHAR(60),
    ADD COLUMN IF NOT EXISTS skipped_dates JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS auto_replenish_threshold INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS paused_reason TEXT;

CREATE INDEX IF NOT EXISTS idx_subbox_user ON subscription_boxes(user_id);
CREATE INDEX IF NOT EXISTS idx_subbox_merchant ON subscription_boxes(merchant_id);
CREATE INDEX IF NOT EXISTS idx_subbox_active ON subscription_boxes(is_active, next_delivery_at) WHERE is_active = true;

CREATE TABLE IF NOT EXISTS subscription_box_items (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    subscription_box_id UUID NOT NULL REFERENCES subscription_boxes(id) ON DELETE CASCADE,
    product_id          UUID,
    product_name        VARCHAR(200) NOT NULL,
    quantity            INT NOT NULL DEFAULT 1,
    unit_price          BIGINT NOT NULL DEFAULT 0,
    is_swappable        BOOLEAN NOT NULL DEFAULT true,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_subbox_items_box ON subscription_box_items(subscription_box_id);

-- 3. AI Generative Custom Bundles & Gift Baskets
CREATE TABLE IF NOT EXISTS ai_custom_bundles (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    occasion    VARCHAR(100) NOT NULL,
    budget_paisa BIGINT NOT NULL DEFAULT 100000,
    title       VARCHAR(200) NOT NULL,
    summary     TEXT,
    items       JSONB NOT NULL DEFAULT '[]'::jsonb,
    total_paisa BIGINT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_ai_custom_bundles_user ON ai_custom_bundles(user_id, created_at DESC);
