-- 000179_enrich_merchant_and_rider_branding.down.sql
-- Non-destructive down migration: only clears seeded default branding paths if reverted.

UPDATE merchants
SET cover_image_url = NULL, updated_at = NOW()
WHERE cover_image_url LIKE '/images/merchants/%';

UPDATE merchants
SET logo_url = NULL, updated_at = NOW()
WHERE logo_url LIKE '/images/merchants/%';

UPDATE users
SET avatar_url = NULL, updated_at = NOW()
WHERE avatar_url LIKE '/images/riders/rider-avatar-%';
