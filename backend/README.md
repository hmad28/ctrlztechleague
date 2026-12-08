# Backend + Agen AI — Go (Fiber v3)

```sh
cd backend
cp .env.example .env   # isi DATABASE_URL kalau mau pakai DB
go run ./cmd/server    # http://localhost:8080/api/health
```

Tanpa `DATABASE_URL`, server tetap jalan dan `/api/health` melaporkan `"db":"disabled"`. Dengan DB, skema dibuat otomatis saat start.

Perintah lain: `go test ./...`, `go vet ./...`.

## Struktur
```
cmd/server/main.go            # entry point: load .env, connect DB, start server
internal/config/              # baca environment variable
internal/db/                  # pgxpool + migrasi SQL (embed, jalan saat start)
internal/db/migrations/       # 001_init.sql = 5 tabel dari docs/architecture.md §4
internal/httpapi/             # router Fiber, CORS, handler
```

## Konvensi
- Endpoint baru ditambahkan di `internal/httpapi`, mengikuti kontrak API di [docs/architecture.md](../docs/architecture.md) §5.
- Perubahan skema: tambah file `internal/db/migrations/00N_*.sql` yang **idempotent** (`IF NOT EXISTS`). Jangan ubah file migrasi lama.
- Logika agen + 7 tools nanti di `internal/agent/`. SDK Gemini (`google.golang.org/genai`), `maroto` v2, dan Calendar API ditambahkan saat modulnya dikerjakan.
- PDF change order dirender on-demand dari DB (tidak disimpan ke disk, karena disk hosting bersifat sementara).
