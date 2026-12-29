# Takar.in — AI Human-in-the-Loop Scope Guardian

> Agen AI yang memantau permintaan klien freelancer, mendeteksi revisi di luar *scope*, lalu menyiapkan *change order* PDF dan tagihan yang **baru terkirim setelah freelancer menyetujuinya di Approval Gate**.

Karya tim **ctrlz** untuk **Tech League 2026 (GDGoC IPB)**, cabang Software Development, tema *Agentic Era: Human-AI Collaboration in the Digital Economy*.

---

## Live Deployment & Dokumentasi
| Layanan | URL | Infrastruktur |
|---|---|---|
| **Web App (Frontend)** | https://takarin.reycannavaro.dev | Cloudflare Pages (`@sveltejs/adapter-static`) |
| **Backend API** | https://takarin-api.reycannavaro.dev | AWS EC2 (`ap-southeast-2`) · Docker Compose + Caddy 2 HTTPS |
| **API Docs (OpenAPI)** | https://takarin-api.reycannavaro.dev/docs | Interactive API Reference (`openapi.json`) |
| **Database Schema** | https://takarin-api.reycannavaro.dev/docs/schema | Live ER / Schema Overview (`001`–`005`) |
| **Object Storage** | https://takarin-assets.reycannavaro.dev | Cloudflare R2 (`takarin-assets`) |

---

## 1. Tech Stack & Arsitektur
- **Frontend:** SvelteKit 3 (TypeScript, Svelte 5 Runes) + Tailwind CSS v4 (Responsif Desktop 3-Kolom & Mobile PWA, self-hosted fonts & static build)
- **Backend & AI Agent:** Go 1.26 (Fiber v3) + Google Gemini API (`google.golang.org/genai`, default `gemini-3.5-flash-lite`)
- **Keamanan & Guardrail Agen:**
  - **Human-in-the-Loop Approval Gate:** agen dilarang mengirim tagihan atau pesan ke klien tanpa persetujuan manual freelancer.
  - **AI Rate Limiter 2 Lapis:** HTTP per-IP burst limiter (`429` + `Retry-After`) dan Gemini RPM/RPD quota guard dengan *graceful fallback* ke engine deterministik Bahasa Indonesia.
- **Database:** PostgreSQL 16 (`pgx/v5`) dengan 5 migrasi SQL idempotent (`001`–`005`) & auto-backup harian (`pg_dump` cron); otomatis fallback ke *in-memory demo store* bila `DATABASE_URL` kosong.
- **Object Storage:** Cloudflare R2 (S3-compatible via `aws-sdk-go-v2`) untuk avatar studio, logo, lampiran brief proyek (`.pdf`/`.txt`), dan aset statis publik.
- **PDF & Calendar:** `maroto` v2 (render Change Order PDF *on-demand* di memori) + Google Calendar API v3 (dengan fallback jadwal sintetis `calendar_slots`).
- **CI/CD:** GitHub Actions otomatis build, test, dan deploy ke AWS EC2 (via GHCR + SSH) dan Cloudflare Pages + R2 saat merge ke `main`.

---

## 2. 7 Tools Agen AI
1. `extract_scope` — mengekstrak *deliverables*, kuota revisi, dan *exclusions* dari brief/chat awal.
2. `classify_request` — melabeli tiap pesan klien sebagai `IN_SCOPE`, `GRAY_AREA`, atau `OUT_OF_SCOPE` dengan *clause traceability*.
3. `estimate_cost` — memetakan bobot kompleksitas (*Ringan / Sedang / Berat*) dan menghitung nominal Rupiah secara deterministik dari Rate Card proyek (LLM tidak pernah mengarang nominal).
4. `read_calendar` — membaca slot jadwal Google Calendar API v3 (atau `calendar_slots` demo) untuk mengusulkan pergeseran deadline realistis.
5. `generate_change_order_pdf` — merender dokumen PDF Change Order resmi secara *on-demand* dengan `maroto` v2 setelah Approval Gate.
6. `create_approval_link` — membuat token publik unik (`/approve/:token`) untuk persetujuan klien tanpa login + tautan `wa.me`.
7. `schedule_reminder` — menjadwalkan pengingat tindak lanjut bertahap (`H+1`, `H+3`, `H+7`).

---

## 3. Halaman Utama (`frontend/src/routes`)
- `/` — Landing Page, Alur Kerja, 7 Tools Agen, & 3 Kartu Proyek Demo 1-Klik
- `/login` — Masuk & Daftar Akun (+ tombol **Masuk sebagai Akun Demo 1-Klik**, persistensi session & *Ingat saya*)
- `/projects` — Dashboard Proyek Aktif, Kapasitas Scope, Ringkasan Status Real-Time, & Change Order Terbaru
- `/projects/new` — Wizard 2 Langkah Buat Proyek, Ekstraksi Scope (`extract_scope`), & Upload Lampiran Brief ke R2
- `/projects/[id]` — Workspace 3 Kolom (`Scope & Chat` | `Agent Trace` | `Approval Gate`) + Bottom Tab Bar Mobile PWA + Output PDF/WA/Reminders
- `/rate-cards` — Setup Rate Card per Jasa (*Persentase Bobot*, *Nominal Tetap*, *Tarif Durasi*) & Jadwal Sibuk Kalender
- `/approve/[token]` — Halaman Persetujuan Klien Publik (tanpa login, mobile-first, unduh PDF resmi)
- `/notifications` — Pusat Notifikasi (`Semua`, `Belum Dibaca`, `Peringatan`)
- `/settings` — Pengaturan Profil, Upload Avatar & Logo Studio ke Cloudflare R2, & Integrasi Google Calendar
- `+error.svelte` — Halaman 404 / error selaras desain sistem

---

## 4. Struktur Repositori
```text
.
├── .github/workflows/   # CI/CD: AWS EC2 (GHCR), Cloudflare Pages, Cloudflare R2 sync
├── backend/             # Go Fiber v3 API, 7 tools agen AI, AI rate limiter, PDF, R2, migrasi SQL
├── deploy/              # docker-compose.prod.yml & Caddyfile untuk produksi EC2
├── docs/                # PRD, arsitektur sistem, brief, dan spesifikasi halaman UI
├── frontend/            # SvelteKit 3 + Svelte 5 + Tailwind v4 (static build / PWA)
├── assets/              # Aset publik yang di-sync otomatis ke Cloudflare R2
└── docker-compose.yml   # PostgreSQL lokal untuk development
```

---

## 5. Environment Variables
| File | Variabel |
|---|---|
| `backend/.env` | `PORT`, `DATABASE_URL`, `FRONTEND_ORIGIN`, `FRONTEND_PUBLIC_URL` (atau fallback `APP_BASE_URL`), `GEMINI_API_KEY`, `GEMINI_MODEL`, `GEMINI_RPM_LIMIT`, `GEMINI_RPD_LIMIT`, `AI_HTTP_RPM_LIMIT`, `GOOGLE_CALENDAR_ACCESS_TOKEN`, `GOOGLE_CALENDAR_ID`, `R2_ACCOUNT_ID`, `R2_BUCKET`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`, `R2_PUBLIC_URL`, `WA_WEBHOOK_VERIFY_TOKEN`, `WA_APP_SECRET` |
| `frontend/.env` | `PUBLIC_API_BASE_URL` (lokal: `http://localhost:8080`, produksi: `https://takarin-api.reycannavaro.dev`) |

---

## 6. Cara Menjalankan Secara Lokal
```sh
# 1. (opsional) PostgreSQL lokal
docker compose up -d

# 2. Backend Go -> http://localhost:8080/api/health (docs: /docs)
cd backend
cp .env.example .env
go test ./...
go run ./cmd/server

# 3. Frontend SvelteKit -> http://localhost:5173 (terminal lain)
cd frontend
npm ci
cp .env.example .env
npm run check
npm run dev
```

Tanpa `DATABASE_URL`, backend otomatis berjalan dalam **mode demo in-memory** dengan 3 proyek sintetis (*Video Editor*, *Web Developer*, *Desainer Grafis*). Tanpa `GEMINI_API_KEY`, agen memakai fallback deterministik Bahasa Indonesia sehingga seluruh alur demo tetap berjalan mulus.

---

## 7. Akun Demo
- Klik tombol **Masuk sebagai Akun Demo (1-Klik)** di `/login`, langsung klik **Coba Demo** dari landing page `/`, atau login manual dengan `demo@takarin.app` / password `demo`.
- Seluruh data demo bersifat sintetis/fiktif (`Raka Pratama · Studio Takar Demo`).
