-- ============================================================================
-- Migration 000011: Reviews & Ratings (1 table)
-- ============================================================================

CREATE TABLE reviews (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id),
    order_id        UUID NOT NULL,
    merchant_id     UUID REFERENCES merchants(id),
    driver_id       UUID REFERENCES drivers(id),
    target_type     VARCHAR(20) CHECK (target_type IN ('merchant','driver','product')),
    target_id       UUID NOT NULL,
    rating          NUMERIC(2,1) NOT NULL CHECK (rating >= 1 AND rating <= 5),
    comment         TEXT,
    image_urls      VARCHAR(500)[],
    sentiment       VARCHAR(10),
    is_verified     BOOLEAN DEFAULT true,
    is_flagged      BOOLEAN DEFAULT false,
    reply           TEXT,
    replied_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now(),
    deleted_at      TIMESTAMPTZ
);

CREATE INDEX idx_reviews_merchant_id ON reviews(merchant_id);
CREATE INDEX idx_reviews_driver_id ON reviews(driver_id);
CREATE INDEX idx_reviews_target ON reviews(target_type, target_id);
CREATE INDEX idx_reviews_rating ON reviews(rating);
CREATE INDEX idx_reviews_created_at ON reviews(created_at);
