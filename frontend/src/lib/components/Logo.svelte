<script lang="ts">
	let { inverted = false, size = 'md' }: { inverted?: boolean; size?: 'sm' | 'md' | 'lg' } =
		$props();

	const iconClass = $derived(
		size === 'lg' ? 'h-9 w-9' : size === 'sm' ? 'h-6 w-6' : 'h-7 w-7'
	);
	const textClass = $derived(
		size === 'lg' ? 'text-xl' : size === 'sm' ? 'text-base' : 'text-[1.15rem]'
	);
</script>

<span class="inline-flex items-center gap-2 select-none">
	<svg
		class={iconClass}
		viewBox="0 0 32 32"
		fill="none"
		xmlns="http://www.w3.org/2000/svg"
		aria-hidden="true"
	>
		<path
			d="M16 2.5L5.5 7v8.2c0 6.5 4.4 12.1 10.5 14.3 6.1-2.2 10.5-7.8 10.5-14.3V7L16 2.5Z"
			fill={inverted ? '#FFFFFF' : '#EFF6FF'}
			stroke={inverted ? '#FFFFFF' : '#1D63ED'}
			stroke-width="2.2"
			stroke-linejoin="round"
		/>
		<path
			d="M11.2 16.2l3.1 3.2 6.7-7"
			stroke={inverted ? '#1D63ED' : '#1D63ED'}
			stroke-width="2.5"
			stroke-linecap="round"
			stroke-linejoin="round"
		/>
	</svg>
	<span class="{textClass} font-extrabold tracking-tight {inverted ? 'text-white' : 'text-[#0F172A]'}">
		Takar<span class={inverted ? 'text-blue-200' : 'text-[#1D63ED]'}>.in</span>
	</span>
</span>
