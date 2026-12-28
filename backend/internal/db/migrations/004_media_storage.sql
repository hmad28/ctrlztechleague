-- Migrasi 004: Integrasi Cloudflare R2 Object Storage untuk avatar, logo studio, dokumen brief, dan lampiran chat (idempotent).

ALTER TABLE studio_profiles
    ADD COLUMN IF NOT EXISTS avatar_url TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS avatar_key TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS logo_url TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS logo_key TEXT NOT NULL DEFAULT '';

ALTER TABLE projects
    ADD COLUMN IF NOT EXISTS brief_file_url TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS brief_file_key TEXT NOT NULL DEFAULT '';

ALTER TABLE client_messages
    ADD COLUMN IF NOT EXISTS attachment_url TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS attachment_key TEXT NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS media_assets (
    id            BIGSERIAL PRIMARY KEY,
    bucket        TEXT NOT NULL,
    object_key    TEXT NOT NULL UNIQUE,
    public_url    TEXT NOT NULL,
    folder        TEXT NOT NULL,
    original_name TEXT NOT NULL,
    content_type  TEXT NOT NULL,
    size_bytes    BIGINT NOT NULL DEFAULT 0,
    project_id    BIGINT REFERENCES projects(id) ON DELETE SET NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_media_assets_project ON media_assets(project_id, folder);
