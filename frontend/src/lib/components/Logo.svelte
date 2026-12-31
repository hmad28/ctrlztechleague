<script lang="ts">
	import { theme } from '#lib/theme.svelte.ts';

	let { inverted = false, class: cls = 'w-[116px]' }: { inverted?: boolean; class?: string } =
		$props();

	const useWhite = $derived(inverted || theme.mode === 'dark');
</script>

<img
	src={useWhite ? '/images/logo-white.svg' : '/images/logo.svg'}
	alt="Takar.in"
	width="1066"
	height="360"
	class="h-auto select-none {cls}"
	draggable="false"
/>
