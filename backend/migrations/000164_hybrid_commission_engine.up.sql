-- 000164: 3-Level Hybrid Commission Engine (Product > Category > Store > Zone > Global)
-- Supports Fixed %, Fixed Flat Amount (per order / per item), Tiered / Range-Based slabs,
-- per-order & per-item commission snapshots, and merchant rate negotiation requests.

-- 1. Extend commission_rules
ALTER TABLE commission_rules
    ADD COLUMN IF NOT EXISTS calc_type VARCHAR(20) NOT NULL DEFAULT 'percentage',
    ADD COLUMN IF NOT EXISTS flat_amount BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS apply_per VARCHAR(10) NOT NULL DEFAULT 'order',
    ADD COLUMN IF NOT EXISTS tiers JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS product_id UUID NULL REFERENCES products(id) ON DELETE CASCADE,
    ADD COLUMN IF NOT EXISTS product_category_id UUID NULL REFERENCES product_categories(id) ON DELETE CASCADE;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'commission_rules_calc_type_check'
    ) THEN
        ALTER TABLE commission_rules
            ADD CONSTRAINT commission_rules_calc_type_check
            CHECK (calc_type IN ('percentage', 'flat_amount', 'tiered'));
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'commission_rules_flat_amount_check'
    ) THEN
        ALTER TABLE commission_rules
            ADD CONSTRAINT commission_rules_flat_amount_check
            CHECK (flat_amount >= 0);
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'commission_rules_apply_per_check'
    ) THEN
        ALTER TABLE commission_rules
            ADD CONSTRAINT commission_rules_apply_per_check
            CHECK (apply_per IN ('order', 'item'));
    END IF;
END $$;

-- Allow 'product' in rule_type constraint if one exists
DO $$
DECLARE
    con_name TEXT;
BEGIN
    SELECT c.conname INTO con_name
    FROM pg_constraint c
    JOIN pg_class t ON t.oid = c.conrelid
    WHERE t.relname = 'commission_rules'
      AND c.contype = 'c'
      AND pg_get_constraintdef(c.oid) ILIKE '%rule_type%';

    IF con_name IS NOT NULL THEN
        EXECUTE format('ALTER TABLE commission_rules DROP CONSTRAINT %I', con_name);
    END IF;

    ALTER TABLE commission_rules
        ADD CONSTRAINT commission_rules_rule_type_check
        CHECK (rule_type IN ('global', 'zone', 'merchant', 'category', 'product'));
END $$;

CREATE INDEX IF NOT EXISTS idx_commission_rules_product
    ON commission_rules(product_id) WHERE product_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_commission_rules_prod_cat
    ON commission_rules(product_category_id) WHERE product_category_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_commission_rules_merchant_scope
    ON commission_rules(merchant_id, rule_type, is_active);

-- 2. Extend orders, order_items, and merchant_commission_ledger for hybrid snapshots
ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS commission_amount BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS commission_breakdown JSONB NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE order_items
    ADD COLUMN IF NOT EXISTS commission_rule_id UUID NULL REFERENCES commission_rules(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS commission_calc_type VARCHAR(20) NULL,
    ADD COLUMN IF NOT EXISTS commission_amount BIGINT NOT NULL DEFAULT 0;

ALTER TABLE merchant_commission_ledger
    ADD COLUMN IF NOT EXISTS breakdown JSONB NOT NULL DEFAULT '{}'::jsonb;

-- 3. Merchant commission negotiation requests table
CREATE TABLE IF NOT EXISTS merchant_commission_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    requested_by UUID NOT NULL REFERENCES users(id),
    scope VARCHAR(20) NOT NULL CHECK (scope IN ('merchant', 'category', 'product')),
    category_id UUID NULL,
    product_id UUID NULL,
    proposed_calc_type VARCHAR(20) NOT NULL CHECK (proposed_calc_type IN ('percentage', 'flat_amount', 'tiered')),
    proposed_pct NUMERIC(5,2) NULL,
    proposed_flat_amount BIGINT NOT NULL DEFAULT 0,
    proposed_apply_per VARCHAR(10) NOT NULL DEFAULT 'order' CHECK (proposed_apply_per IN ('order', 'item')),
    proposed_tiers JSONB NOT NULL DEFAULT '[]'::jsonb,
    reason TEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected', 'countered')),
    admin_note TEXT NULL,
    reviewed_by UUID NULL REFERENCES users(id),
    reviewed_at TIMESTAMPTZ NULL,
    applied_rule_id UUID NULL REFERENCES commission_rules(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_mcr_comm_merchant_status
    ON merchant_commission_requests(merchant_id, status, created_at DESC);
