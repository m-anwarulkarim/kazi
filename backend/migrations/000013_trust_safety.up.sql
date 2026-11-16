-- ============================================================================
-- Migration 000013: Trust, Safety & Fraud (3 tables)
-- ============================================================================

-- 1. fraud_events
CREATE TABLE fraud_events (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID REFERENCES users(id),
    event_type      VARCHAR(30) CHECK (event_type IN ('fake_account','payment_fraud','promo_abuse','fake_review','gps_spoofing','account_takeover','bot_activity')),
    severity        VARCHAR(10) CHECK (severity IN ('low','medium','high','critical')),
    details         JSONB,
    action_taken    VARCHAR(20) CHECK (action_taken IN ('flagged','warned','suspended','banned','none')),
    reviewed_by     UUID REFERENCES users(id),
    reviewed_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_fraud_events_user_id ON fraud_events(user_id);
CREATE INDEX idx_fraud_events_event_type ON fraud_events(event_type);
CREATE INDEX idx_fraud_events_severity ON fraud_events(severity);

-- 2. user_reports
CREATE TABLE user_reports (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    reporter_id         UUID NOT NULL REFERENCES users(id),
    reported_user_id    UUID REFERENCES users(id),
    reported_order_id   UUID,
    reason              VARCHAR(50),
    description         TEXT,
    evidence_urls       VARCHAR(500)[],
    status              VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending','investigating','resolved','dismissed')),
    created_at          TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_user_reports_reporter_id ON user_reports(reporter_id);
CREATE INDEX idx_user_reports_reported_user_id ON user_reports(reported_user_id);

-- 3. kyc_verifications
CREATE TABLE kyc_verifications (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID NOT NULL REFERENCES users(id),
    document_type       VARCHAR(30) CHECK (document_type IN ('nid','passport','driving_license','trade_license','tin')),
    document_number     VARCHAR(100),
    document_url        VARCHAR(500),
    selfie_url          VARCHAR(500),
    status              VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending','verified','rejected','expired')),
    verified_by         UUID REFERENCES users(id),
    rejection_reason    TEXT,
    verified_at         TIMESTAMPTZ,
    expires_at          TIMESTAMPTZ,
    created_at          TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_kyc_user_id ON kyc_verifications(user_id);
CREATE INDEX idx_kyc_status ON kyc_verifications(status);
