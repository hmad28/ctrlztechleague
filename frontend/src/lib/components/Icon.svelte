<script lang="ts" module>
	/** Ikon garis 24x24, mengikuti gaya ikon di Figma. */
	const paths = {
		grid: 'M4 4h6v9H4zM4 16h6v4H4zM14 11h6v9h-6zM14 4h6v4h-6z',
		dollar: 'M12 3v18M16.5 7.5C16 6 14.3 5.5 12 5.5c-2.5 0-4.5 1-4.5 3.2 0 4.6 9.3 2 9.3 6.7 0 2.2-2.1 3.2-4.8 3.2-2.6 0-4.5-.9-5-2.7',
		plus: 'M12 5v14M5 12h14',
		folder: 'M3 7a2 2 0 0 1 2-2h4l2 2.5h8a2 2 0 0 1 2 2V17a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z',
		menu: 'M4 7h16M4 12h16M4 17h16',
		close: 'M6 6l12 12M18 6L6 18',
		calendar: 'M8 3v4M16 3v4M4 10h16M6 5h12a2 2 0 0 1 2 2v11a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2zM8 15h2M14 15h2',
		bell: 'M18 9a6 6 0 1 0-12 0c0 6-2.5 7.5-2.5 7.5h17S18 15 18 9M10 20a2.3 2.3 0 0 0 4 0',
		gear: 'M10.3 3.6c.4-1.5 3-1.5 3.4 0a1.7 1.7 0 0 0 2.6 1.1c1.5-.9 3.3.9 2.4 2.4a1.7 1.7 0 0 0 1 2.6c1.8.4 1.8 3 0 3.4a1.7 1.7 0 0 0-1 2.6c.9 1.5-.9 3.3-2.4 2.4a1.7 1.7 0 0 0-2.6 1c-.4 1.8-3 1.8-3.4 0a1.7 1.7 0 0 0-2.6-1c-1.5.9-3.3-.9-2.4-2.4a1.7 1.7 0 0 0-1-2.6c-1.8-.4-1.8-3 0-3.4a1.7 1.7 0 0 0 1-2.6c-.9-1.5.9-3.3 2.4-2.4 1 .6 2.3.1 2.6-1.1zM12 8.6a3 3 0 1 0 0 6 3 3 0 0 0 0-6z',
		logout: 'M10 4H6a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h4M15 8l4 4-4 4M19 12H9',
		chevron: 'M6 9l6 6 6-6',
		check: 'M5 12.5l4.5 4.5L19 7.5',
		arrow: 'M5 12h14M13 6l6 6-6 6',
		lock: 'M7 11V8a5 5 0 0 1 10 0v3M6 11h12a1 1 0 0 1 1 1v7a1 1 0 0 1-1 1H6a1 1 0 0 1-1-1v-7a1 1 0 0 1 1-1zM12 14.5v2',
		edit: 'M12 5H6a2 2 0 0 0-2 2v11a2 2 0 0 0 2 2h11a2 2 0 0 0 2-2v-6M18.5 3.5a2 2 0 0 1 2.8 2.8L13 14.6 9 15.5l.9-4z',
		pencil: 'M4 20l1-4.5L16 4.5a2.1 2.1 0 0 1 3 0l.5.5a2.1 2.1 0 0 1 0 3L8.5 19zM14 6.5l3.5 3.5',
		shield: 'M12 3l8 2.5V12c0 5-3.5 8-8 9.5C7.5 20 4 17 4 12V5.5z',
		play: 'M5 4h14a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2zM10 9v6l5-3z',
		clapper: 'M3 10h18v8a3 3 0 0 1-3 3H6a3 3 0 0 1-3-3zM3 10l-.6-2.6a2 2 0 0 1 1.5-2.4L17 2.2a2 2 0 0 1 2.4 1.5L20 6 3 10M8 4.2l2.5 4M13 3.1l2.5 4M10.5 13v5l4-2.5z',
		code: 'M8 7l-5 5 5 5M16 7l5 5-5 5M13.5 5l-3 14',
		pen: 'M3 3l7.5 1.8 7 5.7-7 7-5.7-7zM3 3l6.8 6.8M12.3 10.7a1.5 1.5 0 1 1-2.1 2.1 1.5 1.5 0 0 1 2.1-2.1M17.5 10.5L21 14l-7 7-3.5-3.5'
	} as const;
	export type IconName = keyof typeof paths;
</script>

<script lang="ts">
	let {
		name,
		class: cls = 'h-4 w-4',
		stroke = 1.7
	}: { name: IconName; class?: string; stroke?: number } = $props();
</script>

<svg
	class="shrink-0 {cls}"
	viewBox="0 0 24 24"
	fill="none"
	stroke="currentColor"
	stroke-width={stroke}
	stroke-linecap="round"
	stroke-linejoin="round"
	aria-hidden="true"
>
	<path d={paths[name]} />
</svg>
