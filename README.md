# Revisi-Kasir (nama kerja)

> Agen AI yang memantau permintaan klien freelancer, mendeteksi revisi di luar *scope*, lalu menyiapkan *change order* dan tagihan, yang baru terkirim setelah freelancer menyetujuinya.

Karya tim **ctrlz** untuk Tech League 2026 (GDGoC IPB), cabang Software Development, tema *Agentic Era: Human-AI Collaboration in the Digital Economy*.

> **Status:** tahap awal. Bagian bertanda `TODO` diisi seiring pengerjaan. Struktur README ini mengikuti 9 poin wajib guidebook.

## 1. Project Header
- Live demo: `TODO`
- Video demo: `TODO`
- Proposal: `TODO`

## 2. Key Features
1. **Ekstraksi scope**: membaca brief/kesepakatan awal (jumlah revisi, *deliverable*, format).
2. **Deteksi scope creep**: melabeli tiap permintaan klien sebagai *dalam scope*, *di luar scope*, atau *abu-abu*.
3. **Estimasi biaya & deadline**: menghitung jam kerja tambahan dari tarif freelancer dan beban kerja di Google Calendar.
4. **Change order PDF + link persetujuan klien**: klien klik "Setuju" dan persetujuannya tercatat sebagai jejak tertulis.
5. **Approval gate (human-in-the-loop)**: tidak ada yang terkirim ke klien sebelum freelancer menyetujuinya.

## 3. Tech Stack
- **Frontend:** SvelteKit (TypeScript) + Tailwind CSS (Responsif Desktop 3-Kolom & Mobile PWA)
- **Backend & AI Agent:** Go (Fiber) + Google Gemini API (`google.golang.org/genai`)
- **Database:** PostgreSQL (`pgx` / Supabase atau Neon)
- **PDF & Calendar:** `maroto` v2 (Change Order PDF) + Google Calendar API v3 (dengan *fallback* jadwal sintetis untuk demo)
- **Hosting:** Vercel / Cloudflare Pages (Frontend) & Railway / Render / Fly.io (Backend Go)

## 4. System Prerequisites
- **Node.js** `^20.19` atau `>=22.12` + npm (frontend SvelteKit 3 / Vite 8)
- **Go** >= 1.26 (backend Fiber v3; Go versi lebih lama akan otomatis mengunduh toolchain 1.26)
- **PostgreSQL** (opsional saat awal): `docker compose up -d`, instalasi lokal, atau Neon/Supabase
- **Google Gemini API Key** (untuk eksekusi 7 tools agen AI)

## 5. Environment Variables
Tiap aplikasi punya `.env.example` sendiri. Salin ke `.env` lalu isi. Jangan pernah commit `.env`.

| File | Variabel |
|---|---|
| `backend/.env` | `PORT`, `DATABASE_URL`, `FRONTEND_ORIGIN` (CORS, pisahkan dengan koma), `GEMINI_API_KEY`, `GEMINI_MODEL` |
| `frontend/.env` | `PUBLIC_API_BASE_URL` (URL backend) |

## 6. Getting Started
```sh
# 1. (opsional) database lokal
docker compose up -d

# 2. backend -> http://localhost:8080/api/health
cd backend
cp .env.example .env
go run ./cmd/server

# 3. frontend -> http://localhost:5173 (terminal lain)
cd frontend
npm install
cp .env.example .env
npm run dev
```
Landing page menampilkan status koneksi backend. Tanpa `DATABASE_URL`, backend tetap jalan dengan status `db: disabled`.

## 7. Usage Example
`TODO`

## 8. Demo Credentials
`TODO`. Seluruh data demo bersifat sintetis/fiktif.

## 9. License & Acknowledgments
`TODO`: tentukan lisensi (misalnya MIT). Cantumkan semua library, aset, dan alat bantu AI yang dipakai.

## Struktur Repo
```
.
├── docs/               # brief, riset, scope, arsitektur, konsep UI
├── frontend/           # SvelteKit 3 + Tailwind 4 (lihat frontend/README.md)
├── backend/            # Go + Fiber v3 + pgx, agen AI (lihat backend/README.md)
├── assets/             # screenshot untuk lampiran proposal, poster
└── docker-compose.yml  # Postgres lokal (opsional)
```
