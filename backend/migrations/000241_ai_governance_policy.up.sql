-- Persisted AI governance settings used by the AI service and admin panel.
CREATE TABLE IF NOT EXISTS ai_governance_policies (
    id INTEGER PRIMARY KEY,
    daily_budget INTEGER NOT NULL DEFAULT 1500,
    content_filter_mode VARCHAR(32) NOT NULL DEFAULT 'standard',
    human_override_alert BOOLEAN NOT NULL DEFAULT true,
    feature_flags JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_by UUID NULL REFERENCES users(id) ON DELETE SET NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO ai_governance_policies (id, daily_budget, content_filter_mode, human_override_alert, feature_flags)
VALUES (1, 1500, 'standard', true, '{}'::jsonb)
ON CONFLICT (id) DO NOTHING;
