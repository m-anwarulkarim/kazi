-- Migration 000043: central double-entry settlement journal (append-only, always balanced)
-- Amounts are BIGINT paisa. One journal entry per money event; idempotency_key makes settlement replay-safe.

CREATE TABLE IF NOT EXISTS fin_journal_entries (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entry_type        VARCHAR(30)  NOT NULL,
    idempotency_key   VARCHAR(120) NOT NULL,
    order_id          UUID,
    ride_id           UUID,
    reverses_entry_id UUID REFERENCES fin_journal_entries(id),
    currency          CHAR(3)      NOT NULL DEFAULT 'BDT',
    memo              TEXT,
    metadata          JSONB        NOT NULL DEFAULT '{}'::jsonb,
    total_amount      BIGINT       NOT NULL CHECK (total_amount >= 0),
    period_date       DATE         NOT NULL,
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT uq_fin_journal_idempotency UNIQUE (idempotency_key)
);
CREATE INDEX IF NOT EXISTS idx_fin_journal_entries_order ON fin_journal_entries(order_id) WHERE order_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_fin_journal_entries_ride ON fin_journal_entries(ride_id) WHERE ride_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_fin_journal_entries_period ON fin_journal_entries(period_date);
CREATE UNIQUE INDEX IF NOT EXISTS uq_fin_journal_reversal ON fin_journal_entries(reverses_entry_id) WHERE reverses_entry_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS fin_journal_lines (
    id          UUID        NOT NULL DEFAULT gen_random_uuid(),
    entry_id    UUID        NOT NULL REFERENCES fin_journal_entries(id),
    account     VARCHAR(40) NOT NULL CHECK (account IN (
                    'customer_payments_clearing','cod_receivable','rider_cash_liability',
                    'merchant_payable','rider_payable','tax_payable','tip_payable',
                    'platform_revenue_commission','platform_revenue_fees','platform_revenue_payout_fees',
                    'platform_subsidy','platform_promo_expense','refunds','payouts_clearing','platform_cash')),
    owner_id    UUID,
    direction   CHAR(1)     NOT NULL CHECK (direction IN ('D','C')),
    amount      BIGINT      NOT NULL CHECK (amount > 0),
    line_type   VARCHAR(30) NOT NULL DEFAULT '',
    order_id    UUID,
    ride_id     UUID,
    period_date DATE        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (id, period_date)
) PARTITION BY RANGE (period_date);

CREATE TABLE IF NOT EXISTS fin_journal_lines_default PARTITION OF fin_journal_lines DEFAULT;
CREATE TABLE IF NOT EXISTS fin_journal_lines_y2026m11 PARTITION OF fin_journal_lines FOR VALUES FROM ('2026-11-01') TO ('2026-12-01');
CREATE TABLE IF NOT EXISTS fin_journal_lines_y2026m12 PARTITION OF fin_journal_lines FOR VALUES FROM ('2026-12-01') TO ('2027-01-01');
CREATE TABLE IF NOT EXISTS fin_journal_lines_y2027m01 PARTITION OF fin_journal_lines FOR VALUES FROM ('2027-01-01') TO ('2027-02-01');
CREATE TABLE IF NOT EXISTS fin_journal_lines_y2027m02 PARTITION OF fin_journal_lines FOR VALUES FROM ('2027-02-01') TO ('2027-03-01');
CREATE TABLE IF NOT EXISTS fin_journal_lines_y2027m03 PARTITION OF fin_journal_lines FOR VALUES FROM ('2027-03-01') TO ('2027-04-01');
CREATE TABLE IF NOT EXISTS fin_journal_lines_y2027m04 PARTITION OF fin_journal_lines FOR VALUES FROM ('2027-04-01') TO ('2027-05-01');
CREATE TABLE IF NOT EXISTS fin_journal_lines_y2027m05 PARTITION OF fin_journal_lines FOR VALUES FROM ('2027-05-01') TO ('2027-06-01');
CREATE TABLE IF NOT EXISTS fin_journal_lines_y2027m06 PARTITION OF fin_journal_lines FOR VALUES FROM ('2027-06-01') TO ('2027-07-01');
CREATE TABLE IF NOT EXISTS fin_journal_lines_y2027m07 PARTITION OF fin_journal_lines FOR VALUES FROM ('2027-07-01') TO ('2027-08-01');
CREATE TABLE IF NOT EXISTS fin_journal_lines_y2027m08 PARTITION OF fin_journal_lines FOR VALUES FROM ('2027-08-01') TO ('2027-09-01');
CREATE TABLE IF NOT EXISTS fin_journal_lines_y2027m09 PARTITION OF fin_journal_lines FOR VALUES FROM ('2027-09-01') TO ('2027-10-01');
CREATE TABLE IF NOT EXISTS fin_journal_lines_y2027m10 PARTITION OF fin_journal_lines FOR VALUES FROM ('2027-10-01') TO ('2027-11-01');
CREATE TABLE IF NOT EXISTS fin_journal_lines_y2027m11 PARTITION OF fin_journal_lines FOR VALUES FROM ('2027-11-01') TO ('2027-12-01');
CREATE TABLE IF NOT EXISTS fin_journal_lines_y2027m12 PARTITION OF fin_journal_lines FOR VALUES FROM ('2027-12-01') TO ('2028-01-01');

CREATE INDEX IF NOT EXISTS idx_fin_lines_entry ON fin_journal_lines(entry_id);
CREATE INDEX IF NOT EXISTS idx_fin_lines_account_owner ON fin_journal_lines(account, owner_id);
CREATE INDEX IF NOT EXISTS idx_fin_lines_order ON fin_journal_lines(order_id) WHERE order_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_fin_lines_period ON fin_journal_lines(period_date);

-- Append-only: journal rows can never be changed or removed (corrections are reversal entries).
CREATE OR REPLACE FUNCTION fin_journal_immutable() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'fin_journal is append-only (% on %)', TG_OP, TG_TABLE_NAME;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_fin_entries_immutable ON fin_journal_entries;
CREATE TRIGGER trg_fin_entries_immutable BEFORE UPDATE OR DELETE ON fin_journal_entries
    FOR EACH ROW EXECUTE FUNCTION fin_journal_immutable();

DROP TRIGGER IF EXISTS trg_fin_lines_immutable ON fin_journal_lines;
CREATE TRIGGER trg_fin_lines_immutable BEFORE UPDATE OR DELETE ON fin_journal_lines
    FOR EACH ROW EXECUTE FUNCTION fin_journal_immutable();

-- Every entry must balance (sum debits = sum credits = entry total) at commit time.
CREATE OR REPLACE FUNCTION fin_journal_check_balanced() RETURNS trigger AS $$
DECLARE
    d BIGINT;
    c BIGINT;
    t BIGINT;
BEGIN
    SELECT COALESCE(SUM(amount) FILTER (WHERE direction = 'D'), 0),
           COALESCE(SUM(amount) FILTER (WHERE direction = 'C'), 0)
      INTO d, c FROM fin_journal_lines WHERE entry_id = NEW.entry_id;
    SELECT total_amount INTO t FROM fin_journal_entries WHERE id = NEW.entry_id;
    IF d <> c OR d <> t THEN
        RAISE EXCEPTION 'unbalanced journal entry %: debits=% credits=% total=%', NEW.entry_id, d, c, t;
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_fin_lines_balanced ON fin_journal_lines;
CREATE CONSTRAINT TRIGGER trg_fin_lines_balanced AFTER INSERT ON fin_journal_lines
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION fin_journal_check_balanced();

-- Configurable finance rates (paisa / percent); change in admin settings without a deploy.
INSERT INTO system_settings (key, value, description, setting_group) VALUES
    ('finance.default_commission_pct',  '15',       'Fallback merchant commission % on food subtotal when no commission rule matches', 'finance'),
    ('finance.ride_commission_pct',     '15',       'Platform commission % on ride fares', 'finance'),
    ('finance.rider_min_delivery_pay',  '8000',     'Guaranteed minimum rider pay per delivery in paisa (shortfall booked as platform subsidy)', 'finance'),
    ('finance.rider_delivery_share_pct','100',      'Percent of the customer delivery fee paid to the rider', 'finance'),
    ('finance.discount_funded_by',      'platform', 'Who funds coupon discounts: platform or merchant', 'finance')
ON CONFLICT (key) DO NOTHING;
