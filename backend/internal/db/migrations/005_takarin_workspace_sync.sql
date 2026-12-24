-- Sync Takar.in schema with both fresh installs and existing EC2 migrations (001-004).

CREATE TABLE IF NOT EXISTS rate_cards (
    id           BIGSERIAL PRIMARY KEY,
    service_name TEXT NOT NULL UNIQUE,
    pricing_mode TEXT NOT NULL DEFAULT 'complexity_percent'
                 CHECK (pricing_mode IN ('complexity_percent', 'complexity_flat', 'effort_rate')),
    rules_json   JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_default   BOOLEAN NOT NULL DEFAULT false,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE projects ADD COLUMN IF NOT EXISTS slug TEXT;
ALTER TABLE projects ADD COLUMN IF NOT EXISTS rate_card_id BIGINT REFERENCES rate_cards(id) ON DELETE SET NULL;
ALTER TABLE projects ADD COLUMN IF NOT EXISTS pricing_mode TEXT NOT NULL DEFAULT 'complexity_percent';
ALTER TABLE projects ADD COLUMN IF NOT EXISTS rate_rules_json JSONB NOT NULL DEFAULT '{}'::jsonb;
ALTER TABLE projects ADD COLUMN IF NOT EXISTS exclusions_json JSONB NOT NULL DEFAULT '[]'::jsonb;

-- Backfill exclusions_json from 003's excluded_items_json when upgrading an existing DB.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'projects' AND column_name = 'excluded_items_json'
    ) THEN
        UPDATE projects
        SET exclusions_json = excluded_items_json
        WHERE exclusions_json = '[]'::jsonb
          AND excluded_items_json IS NOT NULL
          AND excluded_items_json <> '[]'::jsonb;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'projects_slug_key') THEN
        ALTER TABLE projects ADD CONSTRAINT projects_slug_key UNIQUE (slug);
    END IF;
END $$;

-- Align demo slugs seeded by 003 with the landing page 1-click links.
UPDATE projects SET slug = 'demo-web-developer'
WHERE slug = 'demo-web-dev'
  AND NOT EXISTS (SELECT 1 FROM projects WHERE slug = 'demo-web-developer');

UPDATE projects SET slug = 'demo-desainer-grafis'
WHERE slug = 'demo-desainer'
  AND NOT EXISTS (SELECT 1 FROM projects WHERE slug = 'demo-desainer-grafis');

ALTER TABLE change_orders ADD COLUMN IF NOT EXISTS complexity_tier TEXT NOT NULL DEFAULT 'moderate';
ALTER TABLE change_orders ADD COLUMN IF NOT EXISTS client_note TEXT;
UPDATE change_orders SET complexity_tier = 'moderate' WHERE complexity_tier IS NULL;

CREATE TABLE IF NOT EXISTS calendar_slots (
    id         BIGSERIAL PRIMARY KEY,
    title      TEXT NOT NULL,
    start_date DATE NOT NULL,
    end_date   DATE NOT NULL,
    source     TEXT NOT NULL DEFAULT 'demo_schedule',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS notifications (
    id           BIGSERIAL PRIMARY KEY,
    project_id   BIGINT REFERENCES projects(id) ON DELETE CASCADE,
    title        TEXT NOT NULL,
    body         TEXT NOT NULL,
    kind         TEXT NOT NULL DEFAULT 'info',
    action_label TEXT,
    action_href  TEXT,
    is_read      BOOLEAN NOT NULL DEFAULT false,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE notifications ADD COLUMN IF NOT EXISTS action_label TEXT;
ALTER TABLE notifications ADD COLUMN IF NOT EXISTS action_href TEXT;

-- Unify notifications.kind constraint across legacy (003) and current (alert/info/success) values.
DO $$
BEGIN
    ALTER TABLE notifications DROP CONSTRAINT IF EXISTS notifications_kind_check;
    ALTER TABLE notifications
        ADD CONSTRAINT notifications_kind_check
        CHECK (kind IN ('alert', 'info', 'success', 'client_response', 'reminder_due', 'scope_creep'));
END $$;

CREATE TABLE IF NOT EXISTS workspace_settings (
    id                        INT PRIMARY KEY CHECK (id = 1),
    full_name                 TEXT NOT NULL,
    studio_name               TEXT NOT NULL,
    email                     TEXT NOT NULL,
    whatsapp_business         TEXT NOT NULL,
    timezone                  TEXT NOT NULL DEFAULT 'WIB (Asia/Jakarta)',
    default_payment_terms     TEXT NOT NULL,
    avatar_url                TEXT NOT NULL DEFAULT '',
    avatar_key                TEXT NOT NULL DEFAULT '',
    studio_logo_url           TEXT NOT NULL DEFAULT '',
    studio_logo_key           TEXT NOT NULL DEFAULT '',
    google_calendar_connected BOOLEAN NOT NULL DEFAULT false,
    updated_at                TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE workspace_settings ADD COLUMN IF NOT EXISTS avatar_key TEXT NOT NULL DEFAULT '';
ALTER TABLE workspace_settings ADD COLUMN IF NOT EXISTS studio_logo_key TEXT NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS users (
    id            BIGSERIAL PRIMARY KEY,
    full_name     TEXT NOT NULL,
    studio_name   TEXT NOT NULL,
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    is_demo       BOOLEAN NOT NULL DEFAULT false,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_projects_slug ON projects(slug);
CREATE INDEX IF NOT EXISTS idx_notifications_read ON notifications(is_read, created_at DESC);
