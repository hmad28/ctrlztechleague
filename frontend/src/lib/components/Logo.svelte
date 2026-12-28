<script lang="ts">
	let { inverted = false, class: cls = 'w-[116px]' }: { inverted?: boolean; class?: string } =
		$props();
</script>

<img
	src={inverted ? '/images/logo-white.svg' : '/images/logo.svg'}
	alt="Takar.in"
	width="1066"
	height="360"
	class="h-auto select-none {cls}"
	draggable="false"
/>
