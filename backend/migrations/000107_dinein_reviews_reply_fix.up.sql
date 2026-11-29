-- The dine-in merchant review handlers (MerchantListDineInReviews, MerchantReplyReview,
-- MerchantReservationDetail) were written against a review schema that never shipped:
-- they read/write dinein_reviews.overall_rating, merchant_reply, replied_at and updated_at,
-- none of which existed on the table created in 000105_customer_dinein_booking.up.sql.
-- Every one of those queries has been failing silently (the Go code never checked the
-- error), so merchants could never see or reply to dine-in reviews. This migration brings
-- the table up to what the handlers actually expect.

ALTER TABLE dinein_reviews RENAME COLUMN rating TO overall_rating;
ALTER TABLE dinein_reviews ADD COLUMN IF NOT EXISTS merchant_reply TEXT;
ALTER TABLE dinein_reviews ADD COLUMN IF NOT EXISTS replied_at TIMESTAMPTZ;
ALTER TABLE dinein_reviews ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();
