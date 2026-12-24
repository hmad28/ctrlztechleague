# Takar.in (AI Human-in-the-Loop Scope Guardian)

> Agen AI yang memantau permintaan klien freelancer, mendeteksi revisi di luar *scope*, lalu menyiapkan *change order* PDF dan tagihan, yang baru terkirim setelah freelancer menyetujuinya di **Approval Gate**.

Karya tim **ctrlz** untuk Tech League 2026 (GDGoC IPB), cabang Software Development, tema *Agentic Era: Human-AI Collaboration in the Digital Economy*.

## 1. Tech Stack
- **Frontend:** SvelteKit 3 (TypeScript, Svelte 5 Runes) + Tailwind CSS v4 (Responsif Desktop 3-Kolom & Mobile PWA)
- **Backend & AI Agent:** Go (Fiber v3) + Google Gemini API (`google.golang.org/genai`)
- **Database:** PostgreSQL (`pgx/v5` — Supabase / Neon / Docker lokal; otomatis fallback ke *in-memory demo store* bila `DATABASE_URL` kosong)
- **PDF & Calendar:** `maroto` v2 (Change Order PDF on-demand) + Google Calendar API v3 (dengan *fallback* jadwal sintetis untuk demo)
- **Hosting:** Vercel / Cloudflare Pages (Frontend) & Railway / Render / Fly.io (Backend Go via `backend/Dockerfile`)

## 2. 7 Tools Agen AI
1. `extract_scope` — mengekstrak *deliverables*, kuota revisi, dan *exclusions* dari brief/chat awal.
2. `classify_request` — melabeli tiap pesan klien sebagai `IN_SCOPE`, `GRAY_AREA`, atau `OUT_OF_SCOPE` dengan *clause traceability*.
3. `estimate_cost` — memetakan bobot kompleksitas (*Ringan / Sedang / Berat*) dan menghitung nominal Rupiah secara deterministik dari Rate Card proyek.
4. `read_calendar` — membaca slot jadwal Google Calendar API v3 (atau jadwal demo sintetis) untuk mengusulkan pergeseran deadline realistis.
5. `generate_change_order_pdf` — merender dokumen PDF Change Order resmi secara *on-demand* dengan `maroto` v2 (hanya setelah Approval Gate).
6. `create_approval_link` — membuat token unik publik (`/approve/:token`) untuk persetujuan klien tanpa login + deep link `wa.me`.
7. `schedule_reminder` — menjadwalkan pengingat tindak lanjut bertahap (`H+1`, `H+3`, `H+7`).

## 3. Halaman Utama (`frontend/src/routes`)
- `/` — Landing Page, Alur Kerja, 7 Tools Agen, & 3 Kartu Proyek Demo 1-Klik
- `/login` — Masuk & Daftar Akun (+ tombol **Masuk sebagai Akun Demo 1-Klik**)
- `/projects` — Dashboard Proyek Aktif, Kapasitas Scope, Ringkasan Status Real-Time, & Change Order Terbaru
- `/projects/new` — Wizard 2 Langkah Buat Proyek & Kunci Scope (`extract_scope`)
- `/projects/[id]` — Workspace 3 Kolom (`Scope & Chat` | `Agent Trace` | `Approval Gate`) + Bottom Tab Bar Mobile PWA + State Output PDF/WA/Reminders
- `/rate-cards` — Setup Rate Card per Jasa (*Persentase Bobot*, *Nominal Tetap*, *Tarif Durasi*) & Jadwal Sibuk Kalender
- `/approve/[token]` — Halaman Persetujuan Klien Publik (tanpa login, mobile-first, unduh PDF resmi)
- `/notifications` — Pusat Notifikasi (`Semua`, `Belum Dibaca`, `Peringatan`)
- `/settings` — Pengaturan Profil, Identitas Studio, & Integrasi Google Calendar

## 4. Environment Variables
| File | Variabel |
|---|---|
| `backend/.env` | `PORT`, `DATABASE_URL`, `FRONTEND_ORIGIN`, `FRONTEND_PUBLIC_URL`, `GEMINI_API_KEY`, `GEMINI_MODEL`, `GOOGLE_CALENDAR_ACCESS_TOKEN`, `GOOGLE_CALENDAR_ID`, `WA_WEBHOOK_VERIFY_TOKEN`, `WA_APP_SECRET` |
| `frontend/.env` | `PUBLIC_API_BASE_URL` (contoh: `http://localhost:8080`) |

## 5. Cara Menjalankan Secara Lokal
```sh
# 1. (opsional) PostgreSQL lokal
docker compose up -d

# 2. Backend Go -> http://localhost:8080/api/health
cd backend
cp .env.example .env
go run ./cmd/server

# 3. Frontend SvelteKit -> http://localhost:5173 (terminal lain)
cd frontend
npm install
cp .env.example .env
npm run dev
```

Tanpa `DATABASE_URL`, backend otomatis berjalan dalam **mode demo in-memory** dengan 3 proyek sintetis (*Video Editor*, *Web Developer*, *Desainer Grafis*). Tanpa `GEMINI_API_KEY`, agen memakai fallback deterministik Bahasa Indonesia sehingga seluruh alur demo tetap berjalan mulus.

## 6. Akun Demo
- Klik tombol **Masuk sebagai Akun Demo (1-Klik)** di `/login`, atau langsung klik **Coba Demo** dari landing page `/`.
- Seluruh data demo bersifat sintetis/fiktif (`demo@takarin.app` · `Raka Pratama · Studio Takar Demo`).
