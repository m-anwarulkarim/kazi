-- 000179_enrich_merchant_and_rider_branding.up.sql
-- Enrich all existing merchants and riders with professional, first-party local
-- studio banners, logos, and rider avatars whenever their current URL is NULL,
-- empty, broken, or pointing to a low-quality placeholder/external stock host.
-- Safe & idempotent: never overwrites valid merchant-uploaded `/media/...` assets.

-- ============================================================================
-- 1. MERCHANTS: Named & Vertical-Matched Studio Banners (`cover_image_url`)
-- ============================================================================
UPDATE merchants
SET cover_image_url = CASE
        WHEN LOWER(COALESCE(business_name, '') || ' ' || COALESCE(slug, '')) LIKE '%bento%'
            THEN '/images/merchants/bento-banner.jpg'
        WHEN LOWER(COALESCE(business_type, '')) IN ('cloud_kitchen')
            THEN '/images/merchants/cloud-kitchen-banner.jpg'
        WHEN LOWER(COALESCE(business_type, '')) IN ('pharmacy', 'healthcare', 'medicine')
          OR LOWER(COALESCE(business_name, '')) LIKE '%pharma%'
            THEN '/images/merchants/pharmacy-banner.jpg'
        WHEN LOWER(COALESCE(business_type, '')) IN ('bakery', 'cafe', 'cafe_tea', 'coffee', 'dessert', 'sweet_shop')
            THEN '/images/merchants/bakery-banner.jpg'
        WHEN LOWER(COALESCE(business_type, '')) IN ('convenience_store', 'corner_shop')
            THEN '/images/merchants/convenience-banner.jpg'
        WHEN LOWER(COALESCE(business_type, '')) IN ('grocery', 'grocery_mart', 'super_store', 'superstore', 'mart', 'fresh_market', 'meat_fish')
          OR LOWER(COALESCE(business_name, '')) LIKE '%trolley%'
            THEN '/images/merchants/grocery-banner.jpg'
        WHEN LOWER(COALESCE(business_type, '')) IN ('fashion', 'electronics', 'retail', 'lifestyle', 'pet_shop', 'flowers_gifts')
            THEN '/images/merchants/retail-banner.jpg'
        ELSE '/images/merchants/restaurant-banner.jpg'
    END,
    updated_at = NOW()
WHERE cover_image_url IS NULL
   OR BTRIM(cover_image_url) = ''
   OR LOWER(cover_image_url) LIKE 'data:image/svg%'
   OR LOWER(cover_image_url) LIKE '%placeholder%'
   OR LOWER(cover_image_url) LIKE '%example.com%'
   OR LOWER(cover_image_url) LIKE '%picsum.photos%'
   OR LOWER(cover_image_url) LIKE '%unsplash.com%';

-- ============================================================================
-- 2. MERCHANTS: Named & Vertical-Matched Studio Logos (`logo_url`)
-- ============================================================================
UPDATE merchants
SET logo_url = CASE
        WHEN LOWER(COALESCE(business_name, '') || ' ' || COALESCE(slug, '')) LIKE '%bento%'
            THEN '/images/merchants/bento-logo.jpg'
        WHEN LOWER(COALESCE(business_type, '')) IN ('cloud_kitchen')
            THEN '/images/merchants/cloud-kitchen-logo.jpg'
        WHEN LOWER(COALESCE(business_type, '')) IN ('pharmacy', 'healthcare', 'medicine')
          OR LOWER(COALESCE(business_name, '')) LIKE '%pharma%'
            THEN '/images/merchants/pharmacy-logo.jpg'
        WHEN LOWER(COALESCE(business_type, '')) IN ('bakery', 'cafe', 'cafe_tea', 'coffee', 'dessert', 'sweet_shop')
            THEN '/images/merchants/bakery-logo.jpg'
        WHEN LOWER(COALESCE(business_type, '')) IN ('convenience_store', 'corner_shop')
            THEN '/images/merchants/convenience-logo.jpg'
        WHEN LOWER(COALESCE(business_type, '')) IN ('grocery', 'grocery_mart', 'super_store', 'superstore', 'mart', 'fresh_market', 'meat_fish')
          OR LOWER(COALESCE(business_name, '')) LIKE '%trolley%'
            THEN '/images/merchants/grocery-logo.jpg'
        WHEN LOWER(COALESCE(business_type, '')) IN ('fashion', 'electronics', 'retail', 'lifestyle', 'pet_shop', 'flowers_gifts')
            THEN '/images/merchants/retail-logo.jpg'
        ELSE '/images/merchants/restaurant-logo.jpg'
    END,
    updated_at = NOW()
WHERE logo_url IS NULL
   OR BTRIM(logo_url) = ''
   OR LOWER(logo_url) LIKE 'data:image/svg%'
   OR LOWER(logo_url) LIKE '%placeholder%'
   OR LOWER(logo_url) LIKE '%example.com%'
   OR LOWER(logo_url) LIKE '%picsum.photos%'
   OR LOWER(logo_url) LIKE '%unsplash.com%';

-- ============================================================================
-- 3. RIDERS: Deterministic Professional Avatars (`users.avatar_url`)
-- ============================================================================
UPDATE users u
SET avatar_url = CASE (ABS(HASHTEXT(d.id::text)) % 3)
        WHEN 0 THEN '/images/riders/rider-avatar-1.jpg'
        WHEN 1 THEN '/images/riders/rider-avatar-2.jpg'
        ELSE '/images/riders/rider-avatar-3.jpg'
    END,
    updated_at = NOW()
FROM drivers d
WHERE d.user_id = u.id
  AND (
      u.avatar_url IS NULL
      OR BTRIM(u.avatar_url) = ''
      OR LOWER(u.avatar_url) LIKE 'data:image/svg%'
      OR LOWER(u.avatar_url) LIKE '%placeholder%'
      OR LOWER(u.avatar_url) LIKE '%example.com%'
      OR LOWER(u.avatar_url) LIKE '%picsum.photos%'
      OR LOWER(u.avatar_url) LIKE '%unsplash.com%'
  );
