<script lang="ts">
	import { session } from '#lib/session.svelte.ts';

	let { class: cls = 'h-9 w-9 text-xs' }: { class?: string } = $props();

	const src = $derived(
		session.settings.avatar_url || (session.user.is_demo ? '/images/avatar-demo.webp' : '')
	);
	const initials = $derived(
		(session.user.full_name || 'T')
			.split(' ')
			.slice(0, 2)
			.map((w) => w[0])
			.join('')
			.toUpperCase()
	);
</script>

{#if src}
	<img {src} alt="Foto {session.user.full_name}" class="shrink-0 rounded-full object-cover {cls}" />
{:else}
	<span
		class="flex shrink-0 items-center justify-center rounded-full bg-brand font-semibold text-white {cls}"
	>
		{initials}
	</span>
{/if}
