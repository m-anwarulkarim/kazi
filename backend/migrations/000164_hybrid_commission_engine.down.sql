-- Rollback 000164_hybrid_commission_engine

DROP INDEX IF EXISTS idx_mcr_comm_merchant_status;
DROP TABLE IF EXISTS merchant_commission_requests;

ALTER TABLE merchant_commission_ledger
    DROP COLUMN IF EXISTS breakdown;

ALTER TABLE order_items
    DROP COLUMN IF EXISTS commission_amount,
    DROP COLUMN IF EXISTS commission_calc_type,
    DROP COLUMN IF EXISTS commission_rule_id;

ALTER TABLE orders
    DROP COLUMN IF EXISTS commission_breakdown,
    DROP COLUMN IF EXISTS commission_amount;

DROP INDEX IF EXISTS idx_commission_rules_merchant_scope;
DROP INDEX IF EXISTS idx_commission_rules_prod_cat;
DROP INDEX IF EXISTS idx_commission_rules_product;

ALTER TABLE commission_rules
    DROP CONSTRAINT IF EXISTS commission_rules_apply_per_check,
    DROP CONSTRAINT IF EXISTS commission_rules_flat_amount_check,
    DROP CONSTRAINT IF EXISTS commission_rules_calc_type_check,
    DROP COLUMN IF EXISTS product_category_id,
    DROP COLUMN IF EXISTS product_id,
    DROP COLUMN IF EXISTS tiers,
    DROP COLUMN IF EXISTS apply_per,
    DROP COLUMN IF EXISTS flat_amount,
    DROP COLUMN IF EXISTS calc_type;
