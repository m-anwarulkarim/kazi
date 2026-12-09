-- 000140_taxonomy_and_unified_modifiers.up.sql
-- Platform discovery taxonomy scoping + a single unified item-level modifier/option
-- model that replaces the food-only product_variants/product_addons split.
--
-- Note on scope: the spec for this migration talks about scoping "product_cuisines",
-- but in this schema cuisines are not a separate catalog — migration 000116 made
-- merchant_categories double as the master Cuisine table (product_cuisines is only
-- the product<->cuisine join table, with cuisine_id referencing merchant_categories).
-- So the vertical_id/service_id/country_id scoping columns below go on
-- merchant_categories, which already covers both platform categories and cuisines.
BEGIN;

-- ── Platform categories & cuisines (merchant_categories doubles as both) ────
ALTER TABLE merchant_categories
  ADD COLUMN IF NOT EXISTS vertical_id UUID REFERENCES verticals(id) ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS service_id  UUID REFERENCES services(id) ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS country_id  UUID REFERENCES countries(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_merchant_categories_scope
  ON merchant_categories(country_id, vertical_id, service_id, is_active, sort_order);

-- ── Store menu categories (merchant-owned; unchanged ownership model) ──────
CREATE INDEX IF NOT EXISTS idx_product_categories_merchant_active
  ON product_categories(merchant_id, parent_id, is_active, sort_order);

-- ── Unified item-level modifier / option groups ─────────────────────────────
CREATE TABLE IF NOT EXISTS product_modifier_groups (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  product_id     UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
  name           VARCHAR(120) NOT NULL,
  name_bn        VARCHAR(120),
  is_mandatory   BOOLEAN NOT NULL DEFAULT false,
  selection_type VARCHAR(16) NOT NULL DEFAULT 'single' CHECK (selection_type IN ('single', 'multiple')),
  min_select     INT NOT NULL DEFAULT 0,
  max_select     INT NOT NULL DEFAULT 1,
  sort_order     INT NOT NULL DEFAULT 0,
  is_active      BOOLEAN NOT NULL DEFAULT true,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT chk_modifier_groups_select_shape CHECK (
    (selection_type = 'single' AND max_select = 1) OR
    (selection_type = 'multiple' AND max_select >= 1)
  ),
  CONSTRAINT chk_modifier_groups_min_le_max CHECK (min_select >= 0 AND min_select <= max_select)
);

CREATE INDEX IF NOT EXISTS idx_modifier_groups_product ON product_modifier_groups(product_id, is_active, sort_order);

CREATE TABLE IF NOT EXISTS product_modifier_options (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  group_id     UUID NOT NULL REFERENCES product_modifier_groups(id) ON DELETE CASCADE,
  name         VARCHAR(120) NOT NULL,
  name_bn      VARCHAR(120),
  price_delta  BIGINT NOT NULL DEFAULT 0,
  is_default   BOOLEAN NOT NULL DEFAULT false,
  is_available BOOLEAN NOT NULL DEFAULT true,
  sort_order   INT NOT NULL DEFAULT 0,
  metadata     JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_modifier_options_group ON product_modifier_options(group_id, is_available, sort_order);

-- ── Backfill: product_variants + product_variant_options → the unified tables.
-- IDs are preserved 1:1 (group.id = variant.id, option.id = variant_option.id) so
-- any existing reference to a variant/option id (e.g. in order_items.selected_variants
-- JSON) still resolves.  Values are clamped defensively so the new CHECK constraints
-- can never reject a legacy row, however it was previously saved.
INSERT INTO product_modifier_groups
  (id, product_id, name, name_bn, is_mandatory, selection_type, min_select, max_select, sort_order, is_active, created_at, updated_at)
SELECT
  v.id,
  v.product_id,
  v.name,
  v.name_bn,
  COALESCE(v.is_required, false),
  CASE WHEN COALESCE(v.max_select, 1) <= 1 THEN 'single' ELSE 'multiple' END,
  LEAST(GREATEST(COALESCE(v.min_select, 0), 0), GREATEST(COALESCE(v.max_select, 1), 1)),
  GREATEST(COALESCE(v.max_select, 1), 1),
  COALESCE(v.sort_order, 0),
  true,
  now(),
  now()
FROM product_variants v
ON CONFLICT (id) DO NOTHING;

INSERT INTO product_modifier_options
  (id, group_id, name, name_bn, price_delta, is_default, is_available, sort_order, metadata, created_at, updated_at)
SELECT
  o.id,
  o.variant_id,
  o.name,
  o.name_bn,
  COALESCE(o.price_modifier, 0),
  COALESCE(o.is_default, false),
  COALESCE(o.is_available, true),
  COALESCE(o.sort_order, 0),
  '{}'::jsonb,
  now(),
  now()
FROM product_variant_options o
ON CONFLICT (id) DO NOTHING;

-- ── Backfill: product_addons → one optional "Add-ons" (multiple-selection) group
-- per product that has addons. max_select is the addon count for that product (so
-- every addon can still be picked, matching the old unlimited-addons behaviour),
-- with a floor of 1 to satisfy the CHECK constraint.
INSERT INTO product_modifier_groups
  (id, product_id, name, name_bn, is_mandatory, selection_type, min_select, max_select, sort_order, is_active, created_at, updated_at)
SELECT
  gen_random_uuid(),
  a.product_id,
  'Add-ons',
  'অ্যাড-অন',
  false,
  'multiple',
  0,
  GREATEST(COUNT(*), 1),
  1000,
  true,
  now(),
  now()
FROM product_addons a
WHERE NOT EXISTS (
  SELECT 1 FROM product_modifier_groups g2
  WHERE g2.product_id = a.product_id AND g2.name = 'Add-ons' AND g2.selection_type = 'multiple'
)
GROUP BY a.product_id;

INSERT INTO product_modifier_options
  (id, group_id, name, name_bn, price_delta, is_default, is_available, sort_order, metadata, created_at, updated_at)
SELECT
  a.id,
  g.id,
  a.name,
  a.name_bn,
  COALESCE(a.price, 0),
  false,
  COALESCE(a.is_available, true),
  COALESCE(a.sort_order, 0),
  '{}'::jsonb,
  now(),
  now()
FROM product_addons a
JOIN product_modifier_groups g
  ON g.product_id = a.product_id AND g.name = 'Add-ons' AND g.selection_type = 'multiple'
ON CONFLICT (id) DO NOTHING;

COMMIT;
