<script lang="ts">
	import { onMount } from 'svelte';
	import { tr } from '#lib/i18n.svelte.ts';
	import { initTheme, setTheme, theme } from '#lib/theme.svelte.ts';

	let { class: className = '' }: { class?: string } = $props();

	onMount(() => {
		initTheme();
	});
</script>

<div
	role="group"
	aria-label={tr('Theme switcher', 'Pilih tema tampilan')}
	data-no-translate
	class="relative inline-grid h-[38px] shrink-0 grid-cols-2 items-center rounded-full border border-line bg-surface p-[3px] select-none {className}"
>
	<span
		aria-hidden="true"
		class="pointer-events-none absolute top-[3px] bottom-[3px] left-[3px] w-[calc(50%-3px)] rounded-full bg-brand shadow-sm transition-transform duration-200 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none {theme.mode ===
		'dark'
			? 'translate-x-full'
			: 'translate-x-0'}"
	></span>

	<button
		type="button"
		onclick={() => setTheme('light')}
		aria-pressed={theme.mode === 'light'}
		aria-label={tr('Light mode', 'Mode terang')}
		title={tr('Light mode', 'Mode terang')}
		class="relative z-10 flex h-full cursor-pointer items-center justify-center rounded-full px-2.5 transition-colors duration-150 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand motion-reduce:transition-none {theme.mode ===
		'light'
			? 'text-white'
			: 'text-muted hover:text-ink'}"
	>
		<svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
			<circle cx="12" cy="12" r="4" />
			<path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41" />
		</svg>
	</button>

	<button
		type="button"
		onclick={() => setTheme('dark')}
		aria-pressed={theme.mode === 'dark'}
		aria-label={tr('Dark mode', 'Mode gelap')}
		title={tr('Dark mode', 'Mode gelap')}
		class="relative z-10 flex h-full cursor-pointer items-center justify-center rounded-full px-2.5 transition-colors duration-150 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand motion-reduce:transition-none {theme.mode ===
		'dark'
			? 'text-white'
			: 'text-muted hover:text-ink'}"
	>
		<svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
			<path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z" />
		</svg>
	</button>
</div>
