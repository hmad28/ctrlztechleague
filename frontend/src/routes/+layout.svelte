<script lang="ts">
	import "./layout.css";
	import { onMount } from "svelte";
	import { page } from "$app/state";
	import favicon from "#lib/assets/favicon.svg";
	import LanguageToggle from "#lib/components/LanguageToggle.svelte";
	import { initLang } from "#lib/i18n.svelte.ts";
	import { session } from "#lib/session.svelte.ts";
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
	});
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

{@render children()}

{#if !hasAppShell}
	<div class="fixed right-4 bottom-4 z-50">
		<LanguageToggle class="shadow-lg shadow-slate-900/10" />
	</div>
{/if}
