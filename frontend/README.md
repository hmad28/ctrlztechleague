# Frontend — SvelteKit 3 + Tailwind CSS 4

```sh
cd frontend
npm install
cp .env.example .env   # PUBLIC_API_BASE_URL=http://localhost:8080
npm run dev            # http://localhost:5173
```

Perintah lain: `npm run check` (cek tipe), `npm run build`.

## Struktur
- `src/env.ts`: definisi env (SvelteKit 3 memakai `defineEnvVars`, diimpor dari `$app/env/public`).
- `src/lib/api.ts`: `api<T>(path)` untuk memanggil backend.
- `src/routes/`: stub halaman sesuai [docs/ui-pages.md](../docs/ui-pages.md)
  - `/` landing + status koneksi backend
  - `/projects`, `/projects/new`, `/projects/[id]` (workspace 3 kolom)
  - `/approve/[token]` halaman publik klien (tanpa login)

Import dari `src/lib` pakai alias `#lib/...` dengan ekstensi, mis. `import { api } from '#lib/api.ts'`.

Deploy: `adapter-auto` otomatis terdeteksi di Vercel. Set `PUBLIC_API_BASE_URL` ke URL backend produksi.
