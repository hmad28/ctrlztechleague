<script lang="ts">
	import { page } from "$app/state";
	import ErrorState from "#lib/components/ErrorState.svelte";
	import Logo from "#lib/components/Logo.svelte";
	import { tr } from "#lib/i18n.svelte.ts";

	const notFound = $derived(page.status === 404);
</script>

<svelte:head>
	<title
		>{notFound
			? tr("Page not found", "Halaman tidak ditemukan")
			: tr("Something went wrong", "Terjadi kendala")} · Takar.in</title
	>
	<meta name="robots" content="noindex" />
</svelte:head>

<div class="flex min-h-screen flex-col bg-canvas px-3.5 pb-14 sm:px-8">
	<header class="mx-auto w-full max-w-[1240px] py-6">
		<a
			href="/"
			class="inline-block"
			aria-label={tr("Takar.in Home", "Beranda Takar.in")}
		>
			<Logo />
		</a>
	</header>
	<main class="flex flex-1 items-center">
		<ErrorState
			code={String(page.status)}
			title={notFound
				? tr("Page not found", "Halaman ini tidak ditemukan")
				: tr("Failed to load this page", "Halaman ini gagal dimuat")}
			message={notFound
				? tr(
						"The link may have a typo or the page has been moved.",
						"Tautannya mungkin salah ketik atau halamannya sudah dipindahkan.",
					)
				: tr(
						"Try reloading the page. If the issue persists, try again in a few minutes.",
						"Coba muat ulang halaman. Kalau masih sama, coba lagi beberapa menit lagi.",
					)}
		>
			{#snippet actions()}
				{#if notFound}
					<a href="/projects" class="btn btn-primary px-5 py-2.5">
						{tr("Open Projects", "Buka Daftar Proyek")}
					</a>
				{:else}
					<button
						type="button"
						onclick={() => location.reload()}
						class="btn btn-primary px-5 py-2.5"
					>
						{tr("Reload", "Muat Ulang")}
					</button>
				{/if}
				<a href="/" class="btn btn-outline px-5 py-2.5">
					{tr("Go Home", "Ke Beranda")}
				</a>
			{/snippet}
		</ErrorState>
	</main>
</div>
