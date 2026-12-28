<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		code = '',
		title,
		message,
		actions
	}: { code?: string; title: string; message: string; actions?: Snippet } = $props();
</script>

<section class="card mx-auto flex w-full max-w-[640px] flex-col items-center px-6 py-12 text-center sm:px-12 sm:py-16">
	<img src="/images/mark.svg" alt="" width="361" height="381" class="h-auto w-16" />
	{#if code}<p class="num mt-6 text-sm text-brand">{code}</p>{/if}
	<h1 class="mt-2 text-[26px] leading-tight font-medium tracking-[-0.01em] text-balance sm:text-[32px]">{title}</h1>
	<p class="mt-3 max-w-[440px] text-[15px] leading-snug text-body">{message}</p>
	{#if actions}
		<div class="mt-7 flex flex-wrap justify-center gap-2.5">{@render actions()}</div>
	{/if}
</section>
