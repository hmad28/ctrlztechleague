-- Migrasi 003: Studio profiles, notifikasi, kolom slug/exclusions proyek, dan seed demo sintetis (idempotent).

CREATE TABLE IF NOT EXISTS studio_profiles (
    id                 BIGSERIAL PRIMARY KEY,
    slug               TEXT NOT NULL UNIQUE,
    studio_name        TEXT NOT NULL,
    owner_name         TEXT NOT NULL,
    email              TEXT NOT NULL,
    whatsapp           TEXT NOT NULL DEFAULT '',
    timezone           TEXT NOT NULL DEFAULT 'WIB',
    payment_terms      TEXT NOT NULL DEFAULT 'Pelunasan maksimal H+3 setelah Change Order disetujui',
    calendar_connected BOOLEAN NOT NULL DEFAULT false,
    busy_slots_json    JSONB NOT NULL DEFAULT '[]',
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE projects
    ADD COLUMN IF NOT EXISTS slug TEXT,
    ADD COLUMN IF NOT EXISTS is_demo BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS excluded_items_json JSONB NOT NULL DEFAULT '[]';

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'projects_slug_key'
    ) THEN
        ALTER TABLE projects ADD CONSTRAINT projects_slug_key UNIQUE (slug);
    END IF;
END $$;

ALTER TABLE change_orders
    ADD COLUMN IF NOT EXISTS client_note TEXT;

CREATE TABLE IF NOT EXISTS notifications (
    id              BIGSERIAL PRIMARY KEY,
    project_id      BIGINT REFERENCES projects(id) ON DELETE CASCADE,
    change_order_id BIGINT REFERENCES change_orders(id) ON DELETE CASCADE,
    kind            TEXT NOT NULL CHECK (kind IN ('client_response', 'reminder_due', 'scope_creep')),
    title           TEXT NOT NULL,
    body            TEXT NOT NULL,
    is_read         BOOLEAN NOT NULL DEFAULT false,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_notifications_unread ON notifications(is_read, created_at DESC);

-- Seed studio profile default (sintetis)
INSERT INTO studio_profiles (
    slug, studio_name, owner_name, email, whatsapp, timezone, payment_terms, calendar_connected, busy_slots_json
)
VALUES (
    'default-demo',
    'Studio Takar Demo',
    'Raka Pratama',
    'demo@takarin.app',
    '6281200000001',
    'WIB',
    'DP 50% setelah Change Order disetujui, pelunasan maksimal H+3 setelah file final dikirim.',
    false,
    '[
      {"date": "2026-12-23", "label": "Syuting & Editing Klien A (Full Day)", "hours_busy": 8},
      {"date": "2026-12-24", "label": "Sprint Review Web Klien B", "hours_busy": 6},
      {"date": "2026-12-26", "label": "Finalisasi Motion Graphics Klien C", "hours_busy": 7}
    ]'::jsonb
)
ON CONFLICT (slug) DO NOTHING;

-- Seed 3 proyek demo sintetis sesuai docs/ui-pages.md & docs/prd.md
INSERT INTO projects (
    slug, is_demo, rate_card_id, title, client_name, client_whatsapp, category, raw_brief,
    deliverables_json, excluded_items_json, revision_quota, revisions_used,
    pricing_mode, rate_rules_json, hourly_rate, initial_deadline, contract_value, status
)
SELECT
    'demo-video-editor',
    true,
    (SELECT id FROM rate_cards WHERE service_name = 'Video Editing' LIMIT 1),
    'Video Company Profile (60 Detik)',
    'PT Nusantara (Fiktif)',
    '6281200000002',
    'Video Editing',
    'Deal paket Rp3.000.000 untuk 1 video company profile durasi maksimal 60 detik format landscape 16:9, color grading standar, musik bebas royalti, maksimal 2x revisi minor. Di luar kesepakatan: syuting ulang, penambahan scene baru, format vertikal Reels/TikTok.',
    '["1 Video Company Profile 60 detik (16:9)", "Color grading & audio mixing standar", "Musik latar bebas royalti"]'::jsonb,
    '["Penambahan scene baru", "Adaptasi format vertikal (Reels/TikTok)", "Voice over profesional tambahan"]'::jsonb,
    2,
    2,
    'complexity_percent',
    '{"minor_pct": 10, "moderate_pct": 20, "major_pct": 40, "hourly_rate": 150000}'::jsonb,
    150000,
    CURRENT_DATE + 3,
    3000000,
    'active'
WHERE NOT EXISTS (SELECT 1 FROM projects WHERE slug = 'demo-video-editor');

INSERT INTO projects (
    slug, is_demo, rate_card_id, title, client_name, client_whatsapp, category, raw_brief,
    deliverables_json, excluded_items_json, revision_quota, revisions_used,
    pricing_mode, rate_rules_json, hourly_rate, initial_deadline, contract_value, status
)
SELECT
    'demo-web-dev',
    true,
    (SELECT id FROM rate_cards WHERE service_name = 'Web Development' LIMIT 1),
    'Landing Page 5 Section UMKM Kopi',
    'Kopi Senja (Fiktif)',
    '6281200000003',
    'Web Development',
    'Pembuatan landing page statis 5 section (Hero, Menu, Tentang, Testimoni, Kontak WhatsApp) nilai kontrak Rp5.000.000. Termasuk desain responsif mobile & deploy awal. Kuota 2x revisi copywriting/warna. Tidak termasuk halaman admin/CMS, sistem login, atau payment gateway.',
    '["Landing page responsif 5 section", "Integrasi tombol order WhatsApp", "Deploy awal ke hosting"]'::jsonb,
    '["Dashboard admin / CMS", "Sistem login & database user", "Integrasi payment gateway"]'::jsonb,
    2,
    1,
    'complexity_percent',
    '{"minor_pct": 10, "moderate_pct": 25, "major_pct": 45, "hourly_rate": 200000}'::jsonb,
    200000,
    CURRENT_DATE + 5,
    5000000,
    'active'
WHERE NOT EXISTS (SELECT 1 FROM projects WHERE slug = 'demo-web-dev');

INSERT INTO projects (
    slug, is_demo, rate_card_id, title, client_name, client_whatsapp, category, raw_brief,
    deliverables_json, excluded_items_json, revision_quota, revisions_used,
    pricing_mode, rate_rules_json, hourly_rate, initial_deadline, contract_value, status
)
SELECT
    'demo-desainer',
    true,
    (SELECT id FROM rate_cards WHERE service_name = 'Desain Grafis' LIMIT 1),
    '3 Konsep Feed Instagram Kampanye',
    'Bakmi Karya (Fiktif)',
    '6281200000004',
    'Desain Grafis',
    'Desain 3 konten feed Instagram (carousel maks 5 slide) untuk promo akhir tahun, nilai kontrak Rp1.500.000. Termasuk 2x revisi minor (ganti teks, geser layout, penyesuaian warna). Tidak termasuk ubah konsep total atau bikin aset foto produk baru.',
    '["3 Desain feed IG (carousel maks 5 slide)", "File siap upload PNG & link sumber Canva/Figma"]'::jsonb,
    '["Ubah konsep visual total setelah approve sketsa", "Pemotretan produk baru", "Adaptasi cetak banner fisik"]'::jsonb,
    2,
    2,
    'complexity_percent',
    '{"minor_pct": 10, "moderate_pct": 20, "major_pct": 35, "hourly_rate": 125000}'::jsonb,
    125000,
    CURRENT_DATE + 2,
    1500000,
    'active'
WHERE NOT EXISTS (SELECT 1 FROM projects WHERE slug = 'demo-desainer');

-- Seed riwayat chat awal agar kuota revisi terpakai terasa nyata saat demo dibuka
INSERT INTO client_messages (project_id, sender, channel, content, classification, reasoning)
SELECT p.id, 'client', 'web_demo',
       'Mas, teks pembuka di detik 0:05 tolong diganti jadi "Solusi Manufaktur Terpercaya" dan volume musik diturunin dikit ya.',
       'IN_SCOPE',
       'Revisi ke-1 dari kuota 2x revisi minor (penyesuaian teks & audio mixing standar sesuai kesepakatan).'
FROM projects p
WHERE p.slug = 'demo-video-editor'
  AND NOT EXISTS (SELECT 1 FROM client_messages cm WHERE cm.project_id = p.id);

INSERT INTO client_messages (project_id, sender, channel, content, classification, reasoning)
SELECT p.id, 'client', 'web_demo',
       'Oke mas sudah pas, tinggal warna logo di outro agak diterangin sedikit biar kontras.',
       'IN_SCOPE',
       'Revisi ke-2 dari kuota 2x revisi minor (color grading standar). Kuota revisi kini habis (2/2).'
FROM projects p
WHERE p.slug = 'demo-video-editor'
  AND (SELECT COUNT(*) FROM client_messages cm WHERE cm.project_id = p.id) = 1;

INSERT INTO client_messages (project_id, sender, channel, content, classification, reasoning)
SELECT p.id, 'client', 'web_demo',
       'Kak, judul hero-nya boleh diganti jadi "Kopi Hangat Setiap Pagi" dan tombol order warna hijau tua ya.',
       'IN_SCOPE',
       'Revisi ke-1 dari kuota 2x revisi minor (perubahan copywriting & warna tombol).'
FROM projects p
WHERE p.slug = 'demo-web-dev'
  AND NOT EXISTS (SELECT 1 FROM client_messages cm WHERE cm.project_id = p.id);

INSERT INTO client_messages (project_id, sender, channel, content, classification, reasoning)
SELECT p.id, 'client', 'web_demo',
       'Kak slide 2 hurufnya dibesarin dikit sama harga promo diganti 25rb ya.',
       'IN_SCOPE',
       'Revisi ke-1 dari kuota 2x revisi minor (penyesuaian teks & ukuran tipografi).'
FROM projects p
WHERE p.slug = 'demo-desainer'
  AND NOT EXISTS (SELECT 1 FROM client_messages cm WHERE cm.project_id = p.id);

INSERT INTO client_messages (project_id, sender, channel, content, classification, reasoning)
SELECT p.id, 'client', 'web_demo',
       'Slide 3 background-nya agak digelapin dikit aja kak biar tulisannya kebaca.',
       'IN_SCOPE',
       'Revisi ke-2 dari kuota 2x revisi minor (penyesuaian warna). Kuota revisi kini habis (2/2).'
FROM projects p
WHERE p.slug = 'demo-desainer'
  AND (SELECT COUNT(*) FROM client_messages cm WHERE cm.project_id = p.id) = 1;
