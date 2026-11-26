-- Phase 4b: autonomous subscription runs, retries and smart replenishment rules.
ALTER TABLE subscription_boxes
    ADD COLUMN IF NOT EXISTS failed_attempts INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS last_error TEXT,
    ADD COLUMN IF NOT EXISTS last_order_id UUID,
    ADD COLUMN IF NOT EXISTS last_run_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_subbox_due ON subscription_boxes(next_delivery_at)
    WHERE is_active = true AND merchant_id IS NOT NULL;

-- One row per automation outcome, for churn/failure analytics and support.
CREATE TABLE IF NOT EXISTS subscription_runs (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    box_id      UUID NOT NULL REFERENCES subscription_boxes(id) ON DELETE CASCADE,
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status      VARCHAR(20) NOT NULL CHECK (status IN ('ordered','skipped','failed','paused')),
    order_id    UUID,
    error       TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_subruns_box ON subscription_runs(box_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_subruns_status ON subscription_runs(status, created_at DESC);

-- Smart low-stock replenishment: "reorder this every N days".
CREATE TABLE IF NOT EXISTS replenish_rules (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    merchant_id    UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    product_id     UUID NOT NULL,
    product_name   VARCHAR(200) NOT NULL,
    quantity       INT NOT NULL DEFAULT 1 CHECK (quantity BETWEEN 1 AND 20),
    interval_days  INT NOT NULL DEFAULT 7 CHECK (interval_days BETWEEN 1 AND 90),
    auto_order     BOOLEAN NOT NULL DEFAULT false, -- false: only remind; true: user pre-approved auto order
    is_active      BOOLEAN NOT NULL DEFAULT true,
    next_due_at    TIMESTAMPTZ NOT NULL DEFAULT now() + interval '7 days',
    last_ordered_at TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, product_id)
);
CREATE INDEX IF NOT EXISTS idx_replenish_due ON replenish_rules(next_due_at) WHERE is_active = true;
