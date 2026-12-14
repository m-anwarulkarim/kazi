-- 000209_fix_ad_cta_links.up.sql
-- Rewrites legacy /store/<slug> ad cta_link and carousel_cards[*].link values to real storefront routes:
--   grocery_mart / retail -> /turbo-mart/<merchant_id>
--   restaurant / pharmacy / others -> /restaurants/<merchant_id>

BEGIN;

-- 1. Fix cta_link on all merchant-linked ads pointing to /store/* or /stores/*
UPDATE ads a
SET cta_link = CASE
        WHEN LOWER(COALESCE(m.business_type, '')) IN ('grocery_mart', 'grocery', 'retail', 'convenience')
            THEN '/turbo-mart/' || m.id::text
        ELSE '/restaurants/' || m.id::text
    END,
    updated_at = now()
FROM merchants m
WHERE a.merchant_id = m.id
  AND (
      a.cta_link LIKE '/store/%'
      OR a.cta_link LIKE '/stores/%'
      OR COALESCE(TRIM(a.cta_link), '') IN ('', '/', '#')
  );

-- 2. Fix carousel_cards[*].link JSONB entries pointing to /store/* or /stores/*
UPDATE ads a
SET carousel_cards = (
        SELECT jsonb_agg(
            CASE
                WHEN (elem->>'link') LIKE '/store/%' OR (elem->>'link') LIKE '/stores/%' THEN
                    jsonb_set(
                        elem,
                        '{link}',
                        to_jsonb(
                            CASE
                                WHEN LOWER(COALESCE(m.business_type, '')) IN ('grocery_mart', 'grocery', 'retail', 'convenience')
                                    THEN '/turbo-mart/' || m.id::text
                                ELSE '/restaurants/' || m.id::text
                            END
                        )
                    )
                ELSE elem
            END
        )
        FROM jsonb_array_elements(a.carousel_cards) AS elem
    ),
    updated_at = now()
FROM merchants m
WHERE a.merchant_id = m.id
  AND a.carousel_cards IS NOT NULL
  AND jsonb_typeof(a.carousel_cards) = 'array'
  AND a.carousel_cards::text LIKE '%/store/%';

COMMIT;
