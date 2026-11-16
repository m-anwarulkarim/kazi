-- ============================================================================
-- Migration 000024: Experiments & A/B Testing (2 tables)
-- ============================================================================

-- 1. experiments
CREATE TABLE experiments (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(200) NOT NULL,
    description     TEXT,
    type            VARCHAR(20) CHECK (type IN ('ab_test','feature_flag','geo_test')),
    variants        JSONB,
    targeting       JSONB,
    status          VARCHAR(20) DEFAULT 'draft' CHECK (status IN ('draft','running','paused','completed')),
    started_at      TIMESTAMPTZ,
    ended_at        TIMESTAMPTZ,
    created_by      UUID REFERENCES users(id),
    created_at      TIMESTAMPTZ DEFAULT now()
);

-- 2. experiment_assignments
CREATE TABLE experiment_assignments (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experiment_id   UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    user_id         UUID NOT NULL REFERENCES users(id),
    variant         VARCHAR(50) NOT NULL,
    created_at      TIMESTAMPTZ DEFAULT now(),
    UNIQUE(experiment_id, user_id)
);

CREATE INDEX idx_experiment_assignments_experiment_id ON experiment_assignments(experiment_id);
CREATE INDEX idx_experiment_assignments_user_id ON experiment_assignments(user_id);
