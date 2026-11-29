ALTER TABLE dinein_reviews DROP COLUMN IF EXISTS updated_at;
ALTER TABLE dinein_reviews DROP COLUMN IF EXISTS replied_at;
ALTER TABLE dinein_reviews DROP COLUMN IF EXISTS merchant_reply;
ALTER TABLE dinein_reviews RENAME COLUMN overall_rating TO rating;
