-- Rollback 000223

DELETE FROM commission_rules WHERE rule_type IN ('country', 'city');

ALTER TABLE commission_rules
    DROP CONSTRAINT IF EXISTS commission_rules_rule_type_check;

ALTER TABLE commission_rules
    ADD CONSTRAINT commission_rules_rule_type_check
    CHECK (rule_type IN ('global', 'zone', 'merchant', 'category', 'product'));

DROP INDEX IF EXISTS idx_commission_rules_city_scope;
DROP INDEX IF EXISTS idx_commission_rules_country_scope;

ALTER TABLE commission_rules
    DROP COLUMN IF EXISTS city_name,
    DROP COLUMN IF EXISTS country_id;

ALTER TABLE merchant_category_policies
    DROP COLUMN IF EXISTS admin_root_protection;

DROP TABLE IF EXISTS country_category_policies;
