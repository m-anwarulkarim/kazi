ALTER TABLE merchant_commission_requests
    DROP CONSTRAINT IF EXISTS merchant_commission_requests_tier_basis_check,
    DROP COLUMN IF EXISTS proposed_tier_basis;

ALTER TABLE commission_rules
    DROP CONSTRAINT IF EXISTS commission_rules_tier_basis_check,
    DROP COLUMN IF EXISTS tier_basis;
