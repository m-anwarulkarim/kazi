-- Scope the admin-managed category tree (merchant_categories) by vertical so the food page,
-- Turbo Mart, pharmacy etc. each read their own real, nested categories instead of hardcoded lists.
ALTER TABLE merchant_categories
    ADD COLUMN IF NOT EXISTS vertical VARCHAR(30) NOT NULL DEFAULT 'food';
CREATE INDEX IF NOT EXISTS idx_mc_vertical_parent ON merchant_categories (vertical, parent_id, sort_order);
