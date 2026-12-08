-- Skema inti, mengikuti docs/architecture.md §4.
-- PDF change order dirender on-demand dari data ini (tidak disimpan ke disk).

CREATE TABLE IF NOT EXISTS projects (
    id                BIGSERIAL PRIMARY KEY,
    title             TEXT NOT NULL,
    client_name       TEXT NOT NULL,
    client_whatsapp   TEXT,
    category          TEXT,
    raw_brief         TEXT NOT NULL,
    deliverables_json JSONB NOT NULL DEFAULT '[]',
    revision_quota    INT NOT NULL DEFAULT 0,
    revisions_used    INT NOT NULL DEFAULT 0,
    hourly_rate       BIGINT NOT NULL DEFAULT 0, -- rupiah
    initial_deadline  DATE,
    contract_value    BIGINT NOT NULL DEFAULT 0, -- rupiah
    status            TEXT NOT NULL DEFAULT 'active',
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS client_messages (
    id              BIGSERIAL PRIMARY KEY,
    project_id      BIGINT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    sender          TEXT NOT NULL CHECK (sender IN ('client', 'freelancer')),
    channel         TEXT NOT NULL CHECK (channel IN ('web_demo', 'wa_paste', 'wa_cloud_api')),
    content         TEXT NOT NULL,
    classification  TEXT CHECK (classification IN ('IN_SCOPE', 'GRAY_AREA', 'OUT_OF_SCOPE')),
    reasoning       TEXT,
    external_msg_id TEXT UNIQUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS change_orders (
    id                  BIGSERIAL PRIMARY KEY,
    project_id          BIGINT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    source_message_id   BIGINT REFERENCES client_messages(id) ON DELETE SET NULL,
    document_number     TEXT UNIQUE,
    summary             TEXT NOT NULL,
    estimated_hours     NUMERIC(6,2),
    additional_fee      BIGINT, -- rupiah
    proposed_deadline   DATE,
    tone                TEXT CHECK (tone IN ('warm', 'neutral', 'firm')),
    drafted_message     TEXT,
    gate_decision       TEXT NOT NULL DEFAULT 'pending'
                        CHECK (gate_decision IN ('pending', 'approved_to_bill', 'waived_goodwill', 'clarify')),
    approval_token      TEXT UNIQUE,
    client_status       TEXT NOT NULL DEFAULT 'waiting'
                        CHECK (client_status IN ('waiting', 'accepted', 'declined')),
    client_responded_at TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS agent_traces (
    id          BIGSERIAL PRIMARY KEY,
    project_id  BIGINT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    message_id  BIGINT REFERENCES client_messages(id) ON DELETE CASCADE,
    step_order  INT NOT NULL,
    tool_name   TEXT NOT NULL,
    input_json  JSONB,
    output_json JSONB,
    status      TEXT NOT NULL,
    duration_ms INT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS reminders (
    id              BIGSERIAL PRIMARY KEY,
    change_order_id BIGINT NOT NULL REFERENCES change_orders(id) ON DELETE CASCADE,
    scheduled_for   TIMESTAMPTZ NOT NULL,
    draft_message   TEXT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'scheduled'
                    CHECK (status IN ('scheduled', 'sent_approved', 'cancelled'))
);

CREATE INDEX IF NOT EXISTS idx_client_messages_project ON client_messages(project_id);
CREATE INDEX IF NOT EXISTS idx_change_orders_project ON change_orders(project_id);
CREATE INDEX IF NOT EXISTS idx_agent_traces_message ON agent_traces(message_id, step_order);
