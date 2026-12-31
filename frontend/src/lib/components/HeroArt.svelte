<script lang="ts">
	import Icon from "./Icon.svelte";
	import { tr } from "#lib/i18n.svelte.ts";

	/** Komposisi visual hero. Semua ukuran relatif terhadap lebar lingkaran (575 unit di Figma). */
	const bars = [44, 22, 40, 62, 87];
	const at = (x: number, y: number, w?: number, h?: number) =>
		`left:calc(${x}*var(--u));top:calc(${y}*var(--u));` +
		(w ? `width:calc(${w}*var(--u));` : "") +
		(h ? `height:calc(${h}*var(--u));` : "");
</script>

<!-- Desktop -->
<div class="art relative hidden aspect-square w-full lg:block">
	<div class="absolute inset-0">
		<div class="absolute inset-0 rounded-full bg-accent/50"></div>
		<svg
			class="absolute text-brand"
			style={at(40, -22, 38, 68)}
			viewBox="0 0 38 68"
			fill="currentColor"
			aria-hidden="true"
		>
			{#each [0, 1, 2, 3, 4] as r}
				{#each [0, 1, 2] as c}
					<circle cx={3.5 + c * 15.5} cy={3.5 + r * 15.25} r="3.2" />
				{/each}
			{/each}
		</svg>
		<div
			class="absolute rounded-full bg-accent"
			style={at(455, -21, 34, 34)}
		></div>
		<div
			class="absolute rounded-full bg-[#2057d3]"
			style={at(435, 550, 54, 54)}
		></div>
		<img
			src="/images/hero-freelancer.webp"
			alt={tr(
				"Smiling freelancer holding a tablet",
				"Freelancer tersenyum sambil memegang tablet",
			)}
			width="730"
			height="1186"
			fetchpriority="high"
			class="absolute max-w-none"
			style={at(111, -99, 388)}
		/>
		<div
			class="absolute flex animate-drift items-end justify-between bg-accent-wash shadow-float dark:border dark:border-line"
			style="{at(
				465,
				71,
				126,
				123,
			)}border-radius:calc(12*var(--u));padding:calc(18*var(--u)) calc(21*var(--u))"
			aria-hidden="true"
		>
			{#each bars as h}
				<span
					class="flex h-full items-end overflow-hidden rounded-full bg-track"
					style="width:calc(8.5*var(--u))"
				>
					<span
						class="w-full rounded-full bg-accent dark:bg-brand-ink"
						style="height:{h}%"
					></span>
				</span>
			{/each}
		</div>
		<div class="chip" style={at(-161, 67)}>
			<span class="h-[.62em] w-[.62em] rounded-full bg-[#10b981]"></span>
			AI Agent · classify_request
		</div>
		<div class="chip border-line" style={at(227, 502)}>
			<Icon name="shield" class="h-[1.4em] w-[1.4em] text-brand" />
			{tr("Scope Protected · 2/2", "Scope Terjaga · 2/2")}
		</div>
		<div
			class="absolute border border-line bg-surface shadow-soft"
			style="{at(
				-208,
				406,
				379,
			)}border-radius:calc(22*var(--u));padding:calc(23*var(--u))"
		>
			<span
				class="inline-block rounded-full bg-brand-soft font-semibold text-brand-hover"
				style="font-size:calc(12*var(--u));padding:calc(4*var(--u)) calc(12*var(--u))"
			>
				{tr(
					"Status Preview · Gate Active",
					"Preview Status · Gate Aktif",
				)}
			</span>
			<p
				class="font-medium text-ink"
				style="font-size:calc(17.2*var(--u));line-height:1.35;margin-top:calc(9*var(--u))"
			>
				{tr(
					"Company Profile Video (60s) — OUT_OF_SCOPE +Rp600,000 (+2 days)",
					"Video Company Profile (60 Detik) — OUT_OF_SCOPE +Rp600.000 (+2 hari)",
				)}
			</p>
			<p
				class="font-semibold text-ink"
				style="font-size:calc(13.5*var(--u));margin-top:calc(8*var(--u))"
			>
				Raka Pratama · Studio Takar Demo
			</p>
			<p class="text-muted" style="font-size:calc(12.5*var(--u))">
				{tr(
					"Dec 22, 2026 · Approval Gate Ready",
					"22 Des 2026 · Siap Approval Gate",
				)}
			</p>
		</div>
	</div>
</div>

<!-- Mobile & tablet -->
<div class="art relative mx-auto w-full max-w-[420px] lg:hidden">
	<div class="relative overflow-hidden" style="height:calc(358*var(--u))">
		<div
			class="absolute rounded-full bg-accent/50"
			style={at(36, 62, 500, 500)}
		></div>
		<svg
			class="absolute text-brand"
			style={at(66, 28, 66, 116)}
			viewBox="0 0 38 68"
			fill="currentColor"
			aria-hidden="true"
		>
			{#each [0, 1, 2, 3, 4] as r}
				{#each [0, 1, 2] as c}
					<circle cx={3.5 + c * 15.5} cy={3.5 + r * 15.25} r="3.2" />
				{/each}
			{/each}
		</svg>
		<img
			src="/images/hero-freelancer.webp"
			alt={tr(
				"Smiling freelancer holding a tablet",
				"Freelancer tersenyum sambil memegang tablet",
			)}
			width="730"
			height="1186"
			class="absolute max-w-none"
			style={at(166, 50, 278)}
		/>
		<div
			class="absolute flex items-end justify-between bg-accent-wash shadow-float dark:border dark:border-line"
			style="{at(
				424,
				30,
				104,
				104,
			)}border-radius:calc(12*var(--u));padding:calc(15*var(--u))"
			aria-hidden="true"
		>
			{#each bars as h}
				<span
					class="flex h-full items-end overflow-hidden rounded-full bg-track"
					style="width:calc(7*var(--u))"
				>
					<span
						class="w-full rounded-full bg-accent dark:bg-brand-ink"
						style="height:{h}%"
					></span>
				</span>
			{/each}
		</div>
		<div class="chip" style="{at(24, 292)}font-size:11px">
			<span class="h-[.62em] w-[.62em] rounded-full bg-[#10b981]"></span>
			{tr("AI Agent Active", "AI Agent Aktif")}
		</div>
	</div>
	<div
		class="relative z-10 -mt-2 mx-3 rounded-2xl border border-line bg-surface p-4 shadow-soft"
	>
		<span class="badge bg-brand-soft font-semibold text-brand-hover">
			{tr("Status Preview · Gate Active", "Preview Status · Gate Aktif")}
		</span>
		<p class="mt-2.5 text-[15px] leading-5 font-semibold text-ink">
			{tr(
				"Company Profile Video · +Rp600,000 (+2 days)",
				"Video Company Profile · +Rp600.000 (+2 hari)",
			)}
		</p>
		<p class="mt-2 text-xs font-semibold text-ink">
			Raka Pratama · Studio Takar Demo
		</p>
		<p class="mt-0.5 text-[11px] text-muted">
			{tr(
				"Dec 22, 2026 · Approval Gate Ready",
				"22 Des 2026 · Siap Approval Gate",
			)}
		</p>
	</div>
</div>

<style>
	.art {
		container-type: inline-size;
	}
	.art > :global(*) {
		--u: calc(100cqw / 575);
	}
	.chip {
		position: absolute;
		display: flex;
		align-items: center;
		gap: 0.6em;
		white-space: nowrap;
		border-radius: 999px;
		border: 1px solid #a9c9f5;
		background: var(--color-surface);
		padding: 0.65em 1.15em;
		font-size: calc(12.5 * var(--u));
		line-height: 1.3;
		font-weight: 600;
		color: var(--color-ink);
	}
	:global(html.dark) .chip {
		border-color: #2f4b7c;
	}
</style>
