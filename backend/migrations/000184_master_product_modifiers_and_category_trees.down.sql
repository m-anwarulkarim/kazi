-- 000184_master_product_modifiers_and_category_trees.down.sql
ALTER TABLE master_products
    DROP COLUMN IF EXISTS default_sku_variants,
    DROP COLUMN IF EXISTS default_addons,
    DROP COLUMN IF EXISTS default_modifier_groups;
