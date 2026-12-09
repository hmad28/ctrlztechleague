# Arsitektur Sistem & Kontrak Agen — Revisi-Kasir

Dokumen ini menjadi acuan teknis bersama (*shared contract*) antara tim **Frontend**, **Backend/AI Agent**, dan **UI/UX** agar modul dapat dikerjakan paralel tanpa bentrok.

---

## 1. Alur End-to-End (Human–AI Collaboration Loop)

```mermaid
flowchart LR
    U[Freelancer] -->|1. Input Brief & Tarif| A1[Tool: extract_scope]
    A1 -->|Simpan Scope Terstruktur| DB[(Database)]
    C[Chat Klien Masuk / Tempel] -->|2. Analisis Konteks| A2[Tool: classify_request]
    DB --> A2
    A2 -->|IN_SCOPE| LOG[Catat & Kurangi Kuota Revisi]
    A2 -->|OUT_OF_SCOPE / GRAY_AREA| A3[Tool: estimate_cost + read_calendar]
    A3 -->|3. Draf Biaya, Deadline & Pesan| GATE{4. APPROVAL GATE<br/>Human-in-the-Loop}
    GATE -->|Approve & Bill + Pilih Nada| A4[Tool: generate_change_order_pdf<br/>+ create_approval_link]
    GATE -->|Waive / Gratis Demi Relasi| WAIVE[Catat Goodwill + Reset Draf]
    GATE -->|Ask Clarification| CLARIFY[Draf Pertanyaan Balik]
    A4 -->|Kirim Link / PDF ke Klien| CLIENT[Halaman Publik /approve/:token]
    CLIENT -->|Klien Klik Setuju| A5[Tool: schedule_reminder]
    A5 --> DB
```

**Prinsip keamanan desain:** Tidak ada satu pun *tool* di backend yang langsung mengirim pesan ke klien atau menerbitkan tagihan publik sebelum baris persetujuan (`approval_decision`) tercatat dari pengguna freelancer terautentikasi (atau sesi demo aktif).

---

## 2. Spesifikasi 7 Tools Agen AI

Agar **Agent Trace** terlihat jelas di antarmuka demo dan saat penjurian video, setiap pemanggilan tool wajib mencatat `tool_name`, `status`, `summary`, `input_preview`, `output_preview`, dan `timestamp` ke tabel/log `agent_traces`.

| No | Nama Tool | Pemicu (*Trigger*) | Input Utama | Output Terstruktur |
|---|---|---|---|---|
| 1 | `extract_scope` | Freelancer membuat proyek / mengunggah brief | `raw_brief`, `rate_card_id` (atau aturan rate), `contract_value`, `currency` | `deliverables[]`, `revision_quota`, `excluded_items[]`, `initial_deadline`, `project_value` |
| 2 | `classify_request` | Pesan klien baru masuk di Chat Monitor | `project_id`, `client_message`, `current_scope`, `revisions_used` | `classification` (`IN_SCOPE` \| `GRAY_AREA` \| `OUT_OF_SCOPE`), `confidence`, `reasoning`, `matched_clause` |
| 3 | `estimate_cost` | Klasifikasi = `OUT_OF_SCOPE` atau `GRAY_AREA` | `request_summary`, `contract_value`, `rate_card_rules`, `pricing_mode` | `complexity_tier` (`minor` \| `moderate` \| `major`), `estimated_hours`, `recommended_fee`, `cost_breakdown[]` |
| 4 | `read_calendar` | Berjalan paralel dengan `estimate_cost` | `freelancer_id`, `estimated_hours`, `current_deadline` | `busy_slots[]`, `suggested_new_deadline`, `delay_days`, `source` (`google_calendar` \| `demo_schedule`) |
| 5 | `generate_change_order_pdf` | **Hanya setelah** freelancer klik `Approve & Bill` | `change_order_id`, `scope_summary`, `fee`, `new_deadline` | `pdf_url`, `document_number`, `generated_at` |
| 6 | `create_approval_link` | Bersamaan dengan `generate_change_order_pdf` | `change_order_id`, `expires_in_days` | `approval_token` (unguessable UUID/nanoid), `public_url` (`/approve/:token`) |
| 7 | `schedule_reminder` | Setelah change order dibuat / disetujui klien | `change_order_id`, `due_date`, `cadence` (`H+1, H+3, H+7`) | `reminder_jobs[]` (`scheduled_for`, `draft_message`, `status`) |

---

## 3. Desain Antarmuka 3 Kolom (Selaras dengan Konsep Workspace)

Untuk memudahkan UI/UX (Figma) dan Frontend:
1. **Kolom Kiri — Scope & Chat Monitor:**
   - Kartu ringkasan scope hasil `extract_scope` (jumlah revisi terpakai mis. `2/2`, daftar deliverable, nama jasa & aturan **Rate Card** aktif).
   - Stream percakapan klien + tombol **"Simulasi Chat Klien / Tempel Pesan WA"** + preset skenario demo cepat (mis. skenario *Video Editor*, *Web Developer*, *Desainer Grafis*).
2. **Kolom Tengah — Agent Trace (Transparansi AI):**
   - Timeline *real-time* / berurutan yang menampilkan langkah agen berpikir dan memanggil tool:
     - contoh badge: `[1] classify_request -> OUT_OF_SCOPE` → `[2] estimate_cost -> Bobot Sedang 20% (±4 jam = Rp600.000)` → `[3] read_calendar -> Deadline +2 hari`.
3. **Kolom Kanan — Approval Gate & Action Panel:**
   - Menampilkan kartu status `MENUNGGU PERSETUJUAN FREELANCER`.
   - Pemilih **Nada Pesan** (`Sopan & Hangat`, `Profesional Netral`, `Tegas`), kotak edit nominal biaya & pesan, lalu 3 tombol aksi:
     - **Setujui & Buat Change Order**
     - **Gratiskan Demi Relasi (Goodwill)**
     - **Minta Klarifikasi Dulu**
   - Setelah disetujui: menampilkan **Link Persetujuan Klien** (siap copy/buka QR), tombol **Unduh PDF Change Order**, tombol **"Kirim via WhatsApp (`wa.me`)"** (terisi otomatis untuk WA pribadi) / kirim via Cloud API (jika aktif), dan status pengingat (`schedule_reminder`).

---

## 4. Entitas Database Inti (Minimum Viable Schema)

*(Catatan migrasi DB: `001_init.sql` masih memakai `hourly_rate` sebagai baseline; penambahan tabel `rate_cards` serta kolom `rate_card_id`, `pricing_mode`, `rate_rules_json`, dan `complexity_tier` disiapkan pada migrasi lanjutan `002_rate_cards.sql`.)*

```
rate_cards
- id, service_name (mis. "Video Editing"), pricing_mode ("complexity_percent" | "complexity_flat" | "effort_rate")
- rules_json (contoh: {"minor_pct": 10, "moderate_pct": 20, "major_pct": 40, "hourly_rate": 150000})
- is_default, created_at

projects
- id, rate_card_id (nullable FK), title, client_name, client_whatsapp, category, raw_brief
- deliverables_json, revision_quota, revisions_used, contract_value
- pricing_mode, rate_rules_json, hourly_rate (fallback/legacy)
- initial_deadline, status

client_messages
- id, project_id, sender ("client" | "freelancer"), channel ("web_demo" | "wa_paste" | "wa_cloud_api"), content
- classification ("IN_SCOPE" | "GRAY_AREA" | "OUT_OF_SCOPE" | null)
- reasoning, external_msg_id, created_at

change_orders
- id, project_id, source_message_id, document_number
- summary, complexity_tier ("minor" | "moderate" | "major"), estimated_hours, additional_fee, proposed_deadline
- tone ("warm" | "neutral" | "firm"), drafted_message
- gate_decision ("pending" | "approved_to_bill" | "waived_goodwill" | "clarify")
- approval_token (unique), client_status ("waiting" | "accepted" | "declined")
- client_responded_at, pdf_path, created_at

agent_traces
- id, project_id, message_id, step_order, tool_name
- input_json, output_json, status, duration_ms, created_at

reminders
- id, change_order_id, scheduled_for, draft_message, status ("scheduled" | "sent_approved" | "cancelled")
```

---

## 5. Kontrak API Inti (`backend` ↔ `frontend`)

| Method & Endpoint | Fungsi | Catatan Keamanan |
|---|---|---|
| `GET /api/rate-cards` & `POST /api/rate-cards` | Ambil & simpan daftar Rate Card per jasa freelancer (beserta *preset* default) | Preset default tersedia untuk demo tanpa login |
| `PUT /api/rate-cards/:id` | Perbarui aturan bobot (*Ringan/Sedang/Berat*) atau tarif lama kerja | Validasi persentase/nominal >= 0 |
| `GET /api/projects` | Daftar proyek workspace + proyek demo sintetis | Data demo aman untuk preview publik |
| `POST /api/projects/extract-scope` | Jalankan `extract_scope` dari brief mentah & simpan proyek | Validasi input & rate limit |
| `POST /api/projects/:id/messages` | Tambah chat klien lalu jalankan pipeline `classify_request` → `estimate_cost` → `read_calendar` | Mengembalikan pesan + `agent_traces` + pending `change_order` |
| `POST /api/change-orders/:id/decision` | Eksekusi keputusan Approval Gate (`approved_to_bill` / `waived_goodwill` / `clarify`) | Menjalankan `generate_change_order_pdf`, `create_approval_link`, `schedule_reminder` hanya jika `approved_to_bill` |
| `GET /api/change-orders/:id/pdf` | Unduh / render file PDF change order | Hanya untuk owner atau via validasi token publik |
| `GET /api/public/approve/:token` | Data halaman persetujuan klien (tanpa login) | Token acak panjang, tidak mengekspos chat internal lain |
| `POST /api/public/approve/:token` | Klien klik `Setuju` / `Tolak` + catatan opsional | Idempotent, mencatat timestamp |
| `GET /api/webhooks/whatsapp` | Verifikasi webhook Meta WhatsApp Cloud API *(Stretch)* | Cek `hub.verify_token` |
| `POST /api/webhooks/whatsapp` | Terima pesan masuk WA Business API ke proyek terkait *(Stretch)* | Verifikasi signature `X-Hub-Signature-256` + simpan `wa_cloud_api`, tidak auto-reply sebelum Approval Gate |

---

## 5B. Arsitektur Integrasi WhatsApp (Dua Jalur: Aman & Anti-Gagal)

Untuk menjembatani kebiasaan freelancer Indonesia yang deal lewat WhatsApp tanpa melanggar ToS Meta:

1. **Mode A — Co-Pilot (Wajib di MVP, Nol Risiko Ban/API):**
   - **Masuk:** Freelancer menempelkan (*paste*) atau memilih chat klien di *Chat Monitor* (`channel: "wa_paste" | "web_demo"`).
   - **Keluar:** Setelah Approval Gate disetujui, UI menyediakan tombol **Kirim via WhatsApp** berbasis `https://wa.me/<client_whatsapp>?text=<encoded_draft_and_approval_link>`. Freelancer mengirim sendiri pesan tersebut dari akun WA pribadinya dalam 1 klik.
2. **Mode B — Meta WhatsApp Business Cloud API Adapter (Stretch / Opsional Demo):**
   - **Masuk:** Nomor WhatsApp Business API terhubung ke webhook `POST /api/webhooks/whatsapp`. Pesan klien masuk otomatis ke `client_messages` dan langsung memicu pipeline analisis agen.
   - **Keluar (Tetap Menunggu Approval Gate):** Setelah freelancer klik `Approve`, backend mengirim pesan melalui Graph API (`POST /{phone-number-id}/messages`).
   - **Aturan Teknis Meta yang Dipatuhi:**
     - **24-Hour Customer Service Window:** Balasan teks/PDF bebas hanya dikirim jika <24 jam sejak pesan klien terakhir. Pengingat tagihan (`schedule_reminder` H+3/H+7) di luar jendela 24 jam wajib memakai **Message Template** yang disetujui Meta.
     - **Batas Test Number Sandbox:** Selama tahap lomba menggunakan *Meta Test Number*, penerima pesan dibatasi maksimal **5 nomor uji terdaftar** (sehingga Mode A `wa.me` tetap aktif sebagai *fallback* utama untuk juri).
     - **Dilarang Library Unofficial:** Tidak menggunakan `Baileys` / `whatsapp-web.js` / QR scraping WA pribadi.

---

## 6. Tech Stack Terkunci (Keputusan Tim)

Berdasarkan kesepakatan tim **ctrlz** untuk mengutamakan performa ringan, kecepatan iterasi backend, dan kenyamanan UI interaktif 3 kolom sebelum deadline **6 Januari 2027**:

| Komponen | Pilihan Terkunci | Keterangan |
|---|---|---|
| **Frontend** | **SvelteKit (TypeScript) + Tailwind CSS** | Ringan, *file-based routing* (`/`, `/projects/[id]`, `/approve/[token]`), dan *reactivity* natural untuk Workspace 3 kolom + PWA mobile tabs. |
| **Backend + Agent** | **Go + Fiber** | Performa tinggi, struktur API & *concurrency* bersih untuk orkestrasi 7 tools agen, validasi token publik, dan adapter webhook. |
| **LLM & Tool Calling** | **Google Gemini API (`gemini-2.5-flash` / `2.5-pro`)** | Menggunakan official Go SDK (`google.golang.org/genai`) dengan native *Function Calling* & *Structured Output*. |
| **Database** | **PostgreSQL (Supabase / Neon) + `pgx` / `gorm`** | Skema relasional untuk proyek, chat, *change order*, *agent traces*, dan *reminders*. |
| **PDF Generator** | **`maroto` v2** (di Go) | Generate PDF *Change Order* langsung di server Go tanpa dependensi browser headless. |
| **Kalender** | **Google Calendar API v3** (`google.golang.org/api/calendar/v3`) | Mode hybrid dengan *fallback* jadwal sintetis di DB saat mode demo 1-klik. |
| **Hosting** | **Vercel / Cloudflare Pages** (Frontend) + **Railway / Render / Fly.io** (Backend Go) | HTTPS aktif untuk QR Poster & webhook. |

### Keputusan yang Masih Perlu Dikunci Berikutnya:
- [ ] **Nama produk final:** tetap **Revisi-Kasir** atau ubah ke nama komersial lain?
- [ ] **Auth demo:** 1-klik Demo Account (wajib untuk juri & QR Poster tanpa login) + opsi login Google/email standar.
