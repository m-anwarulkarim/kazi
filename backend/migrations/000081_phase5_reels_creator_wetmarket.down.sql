DROP TABLE IF EXISTS creator_affiliate_events;
DROP TABLE IF EXISTS creator_follows;
DROP TABLE IF EXISTS creator_curated_products;
DROP TABLE IF EXISTS ugc_submissions;
DROP TABLE IF EXISTS live_stream_comments;
DROP TABLE IF EXISTS live_shopping_streams;
DROP TABLE IF EXISTS reel_likes;
DROP TABLE IF EXISTS shoppable_reels;

ALTER TABLE fresh_market_orders
    DROP COLUMN IF EXISTS delivery_slot,
    DROP COLUMN IF EXISTS stalls,
    DROP COLUMN IF EXISTS weight_adjustments,
    DROP COLUMN IF EXISTS voice_note_url,
    DROP COLUMN IF EXISTS voice_note_transcript,
    DROP COLUMN IF EXISTS customer_confirmed_at,
    DROP COLUMN IF EXISTS shopper_notes,
    DROP COLUMN IF EXISTS updated_at;
