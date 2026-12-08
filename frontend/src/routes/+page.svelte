<script lang="ts">
	import { api } from '#lib/api.ts';

	type Health = { status: string; db: string };
	const health = api<Health>('/api/health');
</script>

<main class="mx-auto max-w-2xl p-8">
	<h1 class="text-3xl font-bold">Revisi-Kasir</h1>
	<p class="mt-2 text-gray-600">Landing page &amp; 1-klik demo (lihat docs/ui-pages.md, Halaman 1).</p>

	<p class="mt-6 text-sm">
		Backend:
		{#await health}
			<span>mengecek...</span>
		{:then h}
			<span class="text-green-700">{h.status} (db: {h.db})</span>
		{:catch e}
			<span class="text-red-700">tidak terhubung ({e.message})</span>
		{/await}
	</p>

	<nav class="mt-6 flex gap-4 underline">
		<a href="/projects">Daftar proyek</a>
		<a href="/projects/new">Proyek baru</a>
	</nav>
</main>
