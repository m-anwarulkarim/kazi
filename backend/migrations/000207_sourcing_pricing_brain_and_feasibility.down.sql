-- 000207_sourcing_pricing_brain_and_feasibility.down.sql

BEGIN;

ALTER TABLE products
    DROP COLUMN IF EXISTS sourcing_delivery_charge_minor,
    DROP COLUMN IF EXISTS sourcing_eta_label,
    DROP COLUMN IF EXISTS sourcing_delivery_method,
    DROP COLUMN IF EXISTS sourcing_origin_country;

ALTER TABLE external_sourcing_orders
    DROP COLUMN IF EXISTS requires_admin_quote,
    DROP COLUMN IF EXISTS advance_pct,
    DROP COLUMN IF EXISTS delivery_charge_minor,
    DROP COLUMN IF EXISTS commission_minor,
    DROP COLUMN IF EXISTS eta_label,
    DROP COLUMN IF EXISTS delivery_method,
    DROP COLUMN IF EXISTS origin_country;

ALTER TABLE sourcing_settings
    DROP COLUMN IF EXISTS default_eta_days_max,
    DROP COLUMN IF EXISTS default_eta_days_min,
    DROP COLUMN IF EXISTS default_delivery_method,
    DROP COLUMN IF EXISTS blocked_origin_countries,
    DROP COLUMN IF EXISTS deliverable_origin_countries,
    DROP COLUMN IF EXISTS advance_tiers,
    DROP COLUMN IF EXISTS advance_tiers_enabled,
    DROP COLUMN IF EXISTS gap_min_margin_pct,
    DROP COLUMN IF EXISTS gap_buyer_fixed_minor,
    DROP COLUMN IF EXISTS gap_buyer_share_pct,
    DROP COLUMN IF EXISTS gap_share_mode,
    DROP COLUMN IF EXISTS gap_sharing_enabled,
    DROP COLUMN IF EXISTS auto_approve_limit_minor;

COMMIT;
