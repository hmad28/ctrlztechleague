-- Migrasi 002: Rate Cards per Jasa & complexity_tier (idempotent).
-- Mengacu pada docs/architecture.md §4 dan docs/prd.md §7.

CREATE TABLE IF NOT EXISTS rate_cards (
    id           BIGSERIAL PRIMARY KEY,
    service_name TEXT NOT NULL UNIQUE,
    pricing_mode TEXT NOT NULL DEFAULT 'complexity_percent'
                 CHECK (pricing_mode IN ('complexity_percent', 'complexity_flat', 'effort_rate')),
    rules_json   JSONB NOT NULL DEFAULT '{}',
    is_default   BOOLEAN NOT NULL DEFAULT false,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE projects
    ADD COLUMN IF NOT EXISTS rate_card_id BIGINT REFERENCES rate_cards(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS pricing_mode TEXT NOT NULL DEFAULT 'complexity_percent',
    ADD COLUMN IF NOT EXISTS rate_rules_json JSONB NOT NULL DEFAULT '{}';

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'projects_pricing_mode_check'
    ) THEN
        ALTER TABLE projects
            ADD CONSTRAINT projects_pricing_mode_check
            CHECK (pricing_mode IN ('complexity_percent', 'complexity_flat', 'effort_rate'));
    END IF;
END $$;

ALTER TABLE change_orders
    ADD COLUMN IF NOT EXISTS complexity_tier TEXT;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'change_orders_complexity_tier_check'
    ) THEN
        ALTER TABLE change_orders
            ADD CONSTRAINT change_orders_complexity_tier_check
            CHECK (complexity_tier IN ('minor', 'moderate', 'major'));
    END IF;
END $$;

-- Smart default preset rate cards (idempotent, aman untuk mode demo 1-klik)
INSERT INTO rate_cards (service_name, pricing_mode, rules_json, is_default)
VALUES
    ('Video Editing', 'complexity_percent', '{"minor_pct": 10, "moderate_pct": 20, "major_pct": 40, "hourly_rate": 150000}', true),
    ('Web Development', 'complexity_percent', '{"minor_pct": 10, "moderate_pct": 25, "major_pct": 45, "hourly_rate": 200000}', false),
    ('Desain Grafis', 'complexity_percent', '{"minor_pct": 10, "moderate_pct": 20, "major_pct": 35, "hourly_rate": 125000}', false)
ON CONFLICT (service_name) DO NOTHING;

CREATE INDEX IF NOT EXISTS idx_projects_rate_card ON projects(rate_card_id);
