-- Migrasi lanjutan untuk Takar.in: Rate Cards, Exclusions, Calendar Slots, Notifications, Workspace Settings, dan Users.
-- Seluruh perintah idempotent agar aman dijalankan ulang saat server start.

CREATE TABLE IF NOT EXISTS rate_cards (
    id           BIGSERIAL PRIMARY KEY,
    service_name TEXT NOT NULL,
    pricing_mode TEXT NOT NULL DEFAULT 'complexity_percent'
                 CHECK (pricing_mode IN ('complexity_percent', 'complexity_flat', 'effort_rate')),
    rules_json   JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_default   BOOLEAN NOT NULL DEFAULT false,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE projects ADD COLUMN IF NOT EXISTS slug TEXT UNIQUE;
ALTER TABLE projects ADD COLUMN IF NOT EXISTS rate_card_id BIGINT REFERENCES rate_cards(id) ON DELETE SET NULL;
ALTER TABLE projects ADD COLUMN IF NOT EXISTS pricing_mode TEXT NOT NULL DEFAULT 'complexity_percent';
ALTER TABLE projects ADD COLUMN IF NOT EXISTS rate_rules_json JSONB NOT NULL DEFAULT '{}'::jsonb;
ALTER TABLE projects ADD COLUMN IF NOT EXISTS exclusions_json JSONB NOT NULL DEFAULT '[]'::jsonb;

ALTER TABLE change_orders ADD COLUMN IF NOT EXISTS complexity_tier TEXT NOT NULL DEFAULT 'moderate';
ALTER TABLE change_orders ADD COLUMN IF NOT EXISTS client_note TEXT;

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
    kind         TEXT NOT NULL DEFAULT 'info' CHECK (kind IN ('alert', 'info', 'success')),
    action_label TEXT,
    action_href  TEXT,
    is_read      BOOLEAN NOT NULL DEFAULT false,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS workspace_settings (
    id                        INT PRIMARY KEY CHECK (id = 1),
    full_name                 TEXT NOT NULL,
    studio_name               TEXT NOT NULL,
    email                     TEXT NOT NULL,
    whatsapp_business         TEXT NOT NULL,
    timezone                  TEXT NOT NULL DEFAULT 'WIB (Asia/Jakarta)',
    default_payment_terms     TEXT NOT NULL,
    avatar_url                TEXT NOT NULL DEFAULT '',
    studio_logo_url           TEXT NOT NULL DEFAULT '',
    google_calendar_connected BOOLEAN NOT NULL DEFAULT false,
    updated_at                TIMESTAMPTZ NOT NULL DEFAULT now()
);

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
