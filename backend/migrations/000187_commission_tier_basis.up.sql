-- 000187: Add tier_basis ('amount' | 'quantity') to commission_rules and merchant_commission_requests
-- Enables tiered commission slabs by either Order/Item Price (amount) or Item Quantity (quantity).

ALTER TABLE commission_rules
    ADD COLUMN IF NOT EXISTS tier_basis VARCHAR(16) NOT NULL DEFAULT 'amount';

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'commission_rules_tier_basis_check'
    ) THEN
        ALTER TABLE commission_rules
            ADD CONSTRAINT commission_rules_tier_basis_check
            CHECK (tier_basis IN ('amount', 'quantity'));
    END IF;
END $$;

ALTER TABLE merchant_commission_requests
    ADD COLUMN IF NOT EXISTS proposed_tier_basis VARCHAR(16) NOT NULL DEFAULT 'amount';

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'merchant_commission_requests_tier_basis_check'
    ) THEN
        ALTER TABLE merchant_commission_requests
            ADD CONSTRAINT merchant_commission_requests_tier_basis_check
            CHECK (proposed_tier_basis IN ('amount', 'quantity'));
    END IF;
END $$;
