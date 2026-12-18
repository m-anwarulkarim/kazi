-- Rollback 000239: restore local restaurant rail title/order to previous default
UPDATE home_sections
SET title_en = 'Food near you',
    sort_order = 40
WHERE type = 'category_stores'
  AND COALESCE(config->>'business_type', '') = 'restaurant'
  AND COALESCE(config->>'scope', 'local') = 'local';
