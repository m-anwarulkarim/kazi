DROP TABLE IF EXISTS ai_custom_bundles;
DROP TABLE IF EXISTS subscription_box_items;
DROP TABLE IF EXISTS subscription_boxes;
DROP INDEX IF EXISTS idx_products_allergens_gin;
ALTER TABLE user_food_preferences
    DROP COLUMN IF EXISTS monthly_budget_paisa,
    DROP COLUMN IF EXISTS hard_block_allergens,
    DROP COLUMN IF EXISTS allergen_tags;
