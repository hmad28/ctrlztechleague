# Backend + Agen AI — Go (Fiber v3)

```sh
cd backend
cp .env.example .env   # isi DATABASE_URL kalau mau pakai PostgreSQL
go test ./...
go run ./cmd/server    # http://localhost:8080/api/health | docs: http://localhost:8080/docs
```

Tanpa `DATABASE_URL`, server otomatis menjalankan **mode demo in-memory** (`store_mode: "memory"`, `/api/health` melaporkan `"db":"disabled"`). Dengan PostgreSQL, migrasi SQL (`001`–`005`) dan seed data demo dijalankan otomatis saat server start.

## Struktur
```text
cmd/server/main.go            # Entry point: load .env, connect DB, init Gemini agent & R2, start server
internal/agent/               # Agen AI Gemini + fallback deterministik + RPM/RPD rate limiter
internal/calendar/            # Google Calendar API v3 client dengan fallback jadwal sintetis
internal/config/              # Loader environment variables (PORT, DB, Gemini, R2, rate limit)
internal/db/migrations/       # Migrasi SQL idempotent 001–005 (embed, dijalankan saat start)
internal/httpapi/             # Router Fiber v3, HTTP burst rate limiter, R2 upload handlers, & /docs UI
internal/models/              # Domain models (Project, ChangeOrder, RateCard, Trace, MediaAsset, dll.)
internal/pdf/                 # Generator PDF Change Order on-demand menggunakan maroto v2
internal/storage/             # Client Cloudflare R2 (S3-compatible) + validasi magic bytes & ukuran file
internal/store/               # Interface Repository, PostgresStore, MemoryStore, kalkulator tarif, & seed demo
```

## Konvensi
- Perubahan skema database wajib menambah file `internal/db/migrations/00N_*.sql` yang **idempotent** (`IF NOT EXISTS`); jangan mengubah file migrasi lama yang sudah berjalan di produksi.
- Kalkulasi nominal Rupiah dilakukan deterministik oleh `internal/store/pricing.go`, tidak diserahkan ke LLM.
- PDF Change Order dirender *on-demand* di memori (`internal/pdf`), sedangkan upload avatar, logo studio, dan lampiran brief disimpan terstruktur ke Cloudflare R2 (`internal/storage`).
