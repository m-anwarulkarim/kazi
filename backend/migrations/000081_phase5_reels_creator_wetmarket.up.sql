-- Phase 5: Shoppable Reels, Live Commerce, Creator Storefronts & Wet-Market Digitization

-- 1. Shoppable Short-Video Reels & Stories
CREATE TABLE IF NOT EXISTS shoppable_reels (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    author_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    merchant_id     UUID REFERENCES merchants(id) ON DELETE SET NULL,
    creator_id      UUID REFERENCES creator_storefronts(id) ON DELETE SET NULL,
    title           VARCHAR(200) NOT NULL,
    title_bn        VARCHAR(200) DEFAULT '',
    caption         TEXT DEFAULT '',
    video_url       VARCHAR(500) NOT NULL,
    thumbnail_url   VARCHAR(500) DEFAULT '',
    product_ids     UUID[] DEFAULT '{}',
    tags            TEXT[] DEFAULT '{}',
    is_story        BOOLEAN DEFAULT false,
    expires_at      TIMESTAMPTZ,
    view_count      INTEGER DEFAULT 0,
    like_count      INTEGER DEFAULT 0,
    share_count     INTEGER DEFAULT 0,
    cart_add_count  INTEGER DEFAULT 0,
    status          VARCHAR(20) DEFAULT 'published' CHECK (status IN ('draft','published','archived','rejected')),
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_shoppable_reels_status_created ON shoppable_reels(status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_shoppable_reels_merchant ON shoppable_reels(merchant_id);
CREATE INDEX IF NOT EXISTS idx_shoppable_reels_creator ON shoppable_reels(creator_id);

CREATE TABLE IF NOT EXISTS reel_likes (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    reel_id     UUID NOT NULL REFERENCES shoppable_reels(id) ON DELETE CASCADE,
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ DEFAULT now(),
    UNIQUE(reel_id, user_id)
);

-- 2. Live Shopping Streams & Live Chat
CREATE TABLE IF NOT EXISTS live_shopping_streams (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    host_user_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    merchant_id         UUID REFERENCES merchants(id) ON DELETE SET NULL,
    creator_id          UUID REFERENCES creator_storefronts(id) ON DELETE SET NULL,
    title               VARCHAR(200) NOT NULL,
    title_bn            VARCHAR(200) DEFAULT '',
    description         TEXT DEFAULT '',
    stream_url          VARCHAR(500) NOT NULL,
    thumbnail_url       VARCHAR(500) DEFAULT '',
    product_ids         UUID[] DEFAULT '{}',
    pinned_product_id   UUID,
    viewer_count        INTEGER DEFAULT 0,
    peak_viewers        INTEGER DEFAULT 0,
    like_count          INTEGER DEFAULT 0,
    status              VARCHAR(20) DEFAULT 'scheduled' CHECK (status IN ('scheduled','live','ended','cancelled')),
    scheduled_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    started_at          TIMESTAMPTZ,
    ended_at            TIMESTAMPTZ,
    created_at          TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_live_streams_status_sched ON live_shopping_streams(status, scheduled_at DESC);

CREATE TABLE IF NOT EXISTS live_stream_comments (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    stream_id   UUID NOT NULL REFERENCES live_shopping_streams(id) ON DELETE CASCADE,
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    user_name   VARCHAR(120) DEFAULT '',
    message     TEXT NOT NULL,
    created_at  TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_live_stream_comments_stream ON live_stream_comments(stream_id, created_at DESC);

-- 3. User-Generated Content (UGC) Submissions & Reward Points
CREATE TABLE IF NOT EXISTS ugc_submissions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    merchant_id     UUID REFERENCES merchants(id) ON DELETE SET NULL,
    product_id      UUID REFERENCES products(id) ON DELETE SET NULL,
    order_id        UUID,
    title           VARCHAR(200) NOT NULL,
    caption         TEXT DEFAULT '',
    video_url       VARCHAR(500) NOT NULL,
    thumbnail_url   VARCHAR(500) DEFAULT '',
    status          VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending','approved','rejected')),
    reward_points   INTEGER DEFAULT 0,
    reviewed_by     UUID REFERENCES users(id),
    review_note     TEXT DEFAULT '',
    created_at      TIMESTAMPTZ DEFAULT now(),
    reviewed_at     TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_ugc_submissions_status ON ugc_submissions(status, created_at DESC);

-- 4. Creator Storefronts Extensions (Curated Products, Follows & Affiliate Commission Tracking)
ALTER TABLE creator_storefronts
    ADD COLUMN IF NOT EXISTS cover_url VARCHAR(500) DEFAULT '',
    ADD COLUMN IF NOT EXISTS specialty VARCHAR(120) DEFAULT '';

CREATE TABLE IF NOT EXISTS creator_curated_products (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    creator_id  UUID NOT NULL REFERENCES creator_storefronts(id) ON DELETE CASCADE,
    product_id  UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    note        TEXT DEFAULT '',
    sort_order  INTEGER DEFAULT 0,
    created_at  TIMESTAMPTZ DEFAULT now(),
    UNIQUE(creator_id, product_id)
);

CREATE TABLE IF NOT EXISTS creator_follows (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    creator_id  UUID NOT NULL REFERENCES creator_storefronts(id) ON DELETE CASCADE,
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ DEFAULT now(),
    UNIQUE(creator_id, user_id)
);

CREATE TABLE IF NOT EXISTS creator_affiliate_events (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    creator_id          UUID NOT NULL REFERENCES creator_storefronts(id) ON DELETE CASCADE,
    product_id          UUID REFERENCES products(id) ON DELETE SET NULL,
    visitor_user_id     UUID REFERENCES users(id) ON DELETE SET NULL,
    event_type          VARCHAR(20) NOT NULL CHECK (event_type IN ('click','add_to_cart','purchase')),
    order_id            UUID,
    order_amount        BIGINT DEFAULT 0,
    commission_amount   BIGINT DEFAULT 0,
    created_at          TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_creator_affiliate_creator ON creator_affiliate_events(creator_id, created_at DESC);

-- 5. Wet-Market / Fresh Market Digitization Extensions
ALTER TABLE fresh_market_orders
    ADD COLUMN IF NOT EXISTS delivery_slot          VARCHAR(40) DEFAULT 'standard',
    ADD COLUMN IF NOT EXISTS stalls                 JSONB DEFAULT '[]',
    ADD COLUMN IF NOT EXISTS weight_adjustments     JSONB DEFAULT '[]',
    ADD COLUMN IF NOT EXISTS voice_note_url         VARCHAR(500) DEFAULT '',
    ADD COLUMN IF NOT EXISTS voice_note_transcript  TEXT DEFAULT '',
    ADD COLUMN IF NOT EXISTS customer_confirmed_at  TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS shopper_notes          TEXT DEFAULT '',
    ADD COLUMN IF NOT EXISTS updated_at             TIMESTAMPTZ DEFAULT now();

CREATE INDEX IF NOT EXISTS idx_fresh_market_status ON fresh_market_orders(status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_fresh_market_shopper ON fresh_market_orders(shopper_id);
