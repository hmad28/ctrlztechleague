<script lang="ts">
	import "./layout.css";
	import { onMount } from "svelte";
	import { page } from "$app/state";
	import favicon from "#lib/assets/favicon.svg";
	import LanguageToggle from "#lib/components/LanguageToggle.svelte";
	import ThemeToggle from "#lib/components/ThemeToggle.svelte";
	import { initLang } from "#lib/i18n.svelte.ts";
	import { session } from "#lib/session.svelte.ts";
	import { initTheme } from "#lib/theme.svelte.ts";
	import type { LayoutProps } from "./$types";

	let { children }: LayoutProps = $props();

	const pathname = $derived(page.url.pathname);
	const hasAppShell = $derived(
		!page.error &&
			(pathname.startsWith("/projects") ||
				pathname.startsWith("/rate-cards") ||
				pathname.startsWith("/notifications") ||
				pathname.startsWith("/settings")),
	);

	onMount(() => {
		session.restore();
		initLang();
		initTheme();
	});
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

{@render children()}

{#if !hasAppShell}
	<div class="fixed right-4 bottom-4 z-50 flex items-center gap-2">
		<ThemeToggle class="shadow-soft" />
		<LanguageToggle class="shadow-soft" />
	</div>
{/if}
