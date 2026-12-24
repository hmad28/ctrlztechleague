# Frontend — SvelteKit + Tailwind CSS

Stack terkunci: **SvelteKit 3 (Svelte 5 + TypeScript) + Tailwind CSS v4 + `@sveltejs/adapter-static` (SPA Cloudflare Pages)** (lihat [docs/architecture.md](../docs/architecture.md) dan [docs/ui-pages.md](../docs/ui-pages.md)).

## Development Lokal
```bash
cp .env.example .env
# PUBLIC_API_BASE_URL=http://localhost:8080 (atau https://takarin-api.reycannavaro.dev)
npm install
npm run dev
```

## Produksi (Cloudflare Pages)
- **URL:** `https://takarin.reycannavaro.dev` (project `takarin-web`)
- **Env Build:** `PUBLIC_API_BASE_URL=https://takarin-api.reycannavaro.dev`
- **CI/CD:** Otomatis dicek pada PR ke `main` dan di-deploy saat merge ke `main` melalui [.github/workflows/deploy-frontend.yml](../.github/workflows/deploy-frontend.yml).
