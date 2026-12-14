-- 000212_sync_merchant_application_logos.up.sql
-- 1. Sync logo_url and store_photo_url onto merchant_onboarding_applications from matching active/existing merchants
--    (matched by business_name or user_id, covering stores like Trolley and merchant 1 whose owner user_id changed).
-- 2. Backfill vertical-matched first-party studio logos & banners for any application still missing logo_url (e.g. QA Test Kitchen).

BEGIN;

-- Step 1: Sync from matching merchants via CTE (active first, then soft-deleted if any)
WITH matched AS (
    SELECT
        a.id AS app_id,
        m.logo_url AS m_logo,
        m.cover_image_url AS m_cover
    FROM merchant_onboarding_applications a
    JOIN LATERAL (
        SELECT logo_url, cover_image_url
        FROM merchants
        WHERE LOWER(BTRIM(business_name)) = LOWER(BTRIM(a.business_name))
           OR user_id = a.user_id
        ORDER BY
            (deleted_at IS NULL) DESC,
            (LOWER(BTRIM(business_name)) = LOWER(BTRIM(a.business_name))) DESC,
            (user_id = a.user_id) DESC,
            created_at DESC
        LIMIT 1
    ) m ON TRUE
)
UPDATE merchant_onboarding_applications AS a
SET
    logo_url = COALESCE(NULLIF(BTRIM(a.logo_url), ''), matched.m_logo),
    store_photo_url = COALESCE(NULLIF(BTRIM(a.store_photo_url), ''), matched.m_cover),
    updated_at = NOW()
FROM matched
WHERE a.id = matched.app_id
  AND (
      (COALESCE(BTRIM(a.logo_url), '') = '' AND COALESCE(BTRIM(matched.m_logo), '') <> '')
      OR (COALESCE(BTRIM(a.store_photo_url), '') = '' AND COALESCE(BTRIM(matched.m_cover), '') <> '')
  );

-- Step 2: Backfill vertical-matched studio logo & store photo for any application still missing logo_url
UPDATE merchant_onboarding_applications
SET
    logo_url = CASE
        WHEN LOWER(COALESCE(business_type, '')) IN ('pharmacy') THEN '/images/merchants/pharmacy-logo.jpg'
        WHEN LOWER(COALESCE(business_type, '')) IN ('grocery', 'grocery_mart', 'supermarket') THEN '/images/merchants/grocery-logo.jpg'
        WHEN LOWER(COALESCE(business_type, '')) IN ('convenience', 'corner_shop') THEN '/images/merchants/convenience-logo.jpg'
        WHEN LOWER(COALESCE(business_type, '')) IN ('retail', 'electronics', 'fashion') THEN '/images/merchants/retail-logo.jpg'
        WHEN LOWER(COALESCE(business_type, '')) IN ('bakery', 'cafe') THEN '/images/merchants/bakery-logo.jpg'
        WHEN LOWER(COALESCE(business_type, '')) IN ('cloud_kitchen', 'dark_store') OR LOWER(business_name) LIKE '%kitchen%' THEN '/images/merchants/cloud-kitchen-logo.jpg'
        ELSE '/images/merchants/restaurant-logo.jpg'
    END,
    store_photo_url = COALESCE(
        NULLIF(BTRIM(store_photo_url), ''),
        CASE
            WHEN LOWER(COALESCE(business_type, '')) IN ('pharmacy') THEN '/images/merchants/pharmacy-banner.jpg'
            WHEN LOWER(COALESCE(business_type, '')) IN ('grocery', 'grocery_mart', 'supermarket') THEN '/images/merchants/grocery-banner.jpg'
            WHEN LOWER(COALESCE(business_type, '')) IN ('convenience', 'corner_shop') THEN '/images/merchants/convenience-banner.jpg'
            WHEN LOWER(COALESCE(business_type, '')) IN ('retail', 'electronics', 'fashion') THEN '/images/merchants/retail-banner.jpg'
            WHEN LOWER(COALESCE(business_type, '')) IN ('bakery', 'cafe') THEN '/images/merchants/bakery-banner.jpg'
            WHEN LOWER(COALESCE(business_type, '')) IN ('cloud_kitchen', 'dark_store') OR LOWER(business_name) LIKE '%kitchen%' THEN '/images/merchants/cloud-kitchen-banner.jpg'
            ELSE '/images/merchants/restaurant-banner.jpg'
        END
    ),
    updated_at = NOW()
WHERE COALESCE(BTRIM(logo_url), '') = '';

COMMIT;
