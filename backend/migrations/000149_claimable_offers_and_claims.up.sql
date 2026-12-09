-- ============================================================================
-- Migration 000149: Claimable Offers & Offer Claims (Coupon Strip + Mystery Box)
-- ============================================================================

CREATE TABLE claimable_offers (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title               VARCHAR(200) NOT NULL,
    subtitle            VARCHAR(300),
    badge_text          VARCHAR(60),
    cta_label           VARCHAR(40) NOT NULL DEFAULT 'CLAIM NOW',
    offer_type          VARCHAR(30) NOT NULL DEFAULT 'mystery_box'
                        CHECK (offer_type IN ('coupon','mystery_box','free_delivery','cashback','bundle')),
    reward_coupon_id    UUID REFERENCES coupons(id) ON DELETE SET NULL,
    reward_config       JSONB NOT NULL DEFAULT '{}'::jsonb,
    banner_theme        VARCHAR(30) NOT NULL DEFAULT 'emerald'
                        CHECK (banner_theme IN ('emerald','amber','violet','rose')),
    country_id          UUID REFERENCES countries(id) ON DELETE CASCADE,
    zone_id             UUID REFERENCES zones(id) ON DELETE SET NULL,
    vertical_id         UUID REFERENCES verticals(id) ON DELETE SET NULL,
    max_claims_total    INTEGER,
    max_claims_per_user INTEGER NOT NULL DEFAULT 1,
    claimed_count       INTEGER NOT NULL DEFAULT 0,
    starts_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    ends_at             TIMESTAMPTZ NOT NULL,
    is_active           BOOLEAN NOT NULL DEFAULT true,
    sort_order          INTEGER NOT NULL DEFAULT 0,
    created_by          UUID REFERENCES users(id),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_claimable_offers_scope
    ON claimable_offers(is_active, country_id, vertical_id, zone_id, starts_at, ends_at, sort_order);

CREATE TABLE offer_claims (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    offer_id            UUID NOT NULL REFERENCES claimable_offers(id) ON DELETE CASCADE,
    user_id             UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    country_id          UUID REFERENCES countries(id),
    issued_coupon_code  VARCHAR(50),
    reward_summary      VARCHAR(200),
    status              VARCHAR(20) NOT NULL DEFAULT 'claimed'
                        CHECK (status IN ('claimed','redeemed','expired')),
    claimed_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    redeemed_at         TIMESTAMPTZ,
    UNIQUE (offer_id, user_id)
);

CREATE INDEX idx_offer_claims_user ON offer_claims(user_id, status, claimed_at DESC);

-- ── Starter data: idempotent, safe to re-run ───────────────────────────────

-- Ensure an active starter coupon exists for BD and for GB, so the strip has
-- something to show immediately in both markets.
INSERT INTO coupons (code, title, type, value, min_order_amount, max_uses_per_user, applicable_to, starts_at, expires_at, is_active, country_id)
SELECT 'WELCOME100', 'Tk 100 off your first order', 'fixed', 10000, 50000, 1, 'all', now(), now() + interval '1 year', true, c.id
FROM countries c
WHERE c.code = 'BD'
  AND NOT EXISTS (SELECT 1 FROM coupons WHERE code = 'WELCOME100');

INSERT INTO coupons (code, title, type, value, min_order_amount, max_uses_per_user, applicable_to, starts_at, expires_at, is_active, country_id)
SELECT 'WELCOME5GBP', '£5 off your first order', 'fixed', 500, 2000, 1, 'all', now(), now() + interval '1 year', true, c.id
FROM countries c
WHERE c.code = 'GB'
  AND NOT EXISTS (SELECT 1 FROM coupons WHERE code = 'WELCOME5GBP');

-- One starter claimable offer per market (store-wide, every vertical: vertical_id left NULL).
INSERT INTO claimable_offers (title, subtitle, badge_text, cta_label, offer_type, reward_config, banner_theme, country_id, max_claims_per_user, starts_at, ends_at, is_active, sort_order)
SELECT 'Mystery Reward Box', 'Open it to reveal a surprise discount', 'MYSTERY GIFT', 'CLAIM NOW', 'mystery_box',
       '{"pool":[{"label":"Tk 20 off","type":"fixed","value":2000},{"label":"Tk 50 off","type":"fixed","value":5000},{"label":"Free delivery","type":"free_delivery","value":3000}]}'::jsonb,
       'emerald', c.id, 1, now(), now() + interval '90 days', true, 0
FROM countries c
WHERE c.code = 'BD'
  AND NOT EXISTS (
      SELECT 1 FROM claimable_offers o WHERE o.country_id = c.id AND o.title = 'Mystery Reward Box'
  );

INSERT INTO claimable_offers (title, subtitle, badge_text, cta_label, offer_type, reward_config, banner_theme, country_id, max_claims_per_user, starts_at, ends_at, is_active, sort_order)
SELECT 'Mystery Reward Box', 'Open it to reveal a surprise discount', 'MYSTERY GIFT', 'CLAIM NOW', 'mystery_box',
       '{"pool":[{"label":"£1 off","type":"fixed","value":100},{"label":"£3 off","type":"fixed","value":300},{"label":"Free delivery","type":"free_delivery","value":250}]}'::jsonb,
       'violet', c.id, 1, now(), now() + interval '90 days', true, 0
FROM countries c
WHERE c.code = 'GB'
  AND NOT EXISTS (
      SELECT 1 FROM claimable_offers o WHERE o.country_id = c.id AND o.title = 'Mystery Reward Box'
  );
