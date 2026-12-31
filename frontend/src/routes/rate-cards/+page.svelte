<script lang="ts">
	import { onMount } from "svelte";
	import AppShell from "#lib/components/AppShell.svelte";
	import Icon, { type IconName } from "#lib/components/Icon.svelte";
	import { api } from "#lib/api.ts";
	import { formatRupiah, formatDateDayMonth } from "#lib/format.ts";
	import { i18n, tr } from "#lib/i18n.svelte.ts";
	import type {
		CalendarSlot,
		RateCard,
		WorkspaceSettings,
	} from "#lib/types.ts";

	let rateCards = $state<RateCard[]>([]);
	let selectedId = $state<number | null>(null);
	let settings = $state<WorkspaceSettings>({
		full_name: "Raka Pratama",
		studio_name: "Studio Takar Demo",
		email: "demo@takarin.app",
		whatsapp_business: "6281200000001",
		timezone: "WIB (Asia/Jakarta)",
		default_payment_terms: "DP 50% setelah ACC, pelunasan maksimal H+3.",
		avatar_url: "",
		studio_logo_url: "",
		google_calendar_connected: false,
	});
	let slots = $state<CalendarSlot[]>([]);
	let calSource = $state("demo_schedule");
	let savedState = $state<{ en: string; id: string; bad?: boolean } | null>(
		null,
	);
	const savedMsg = $derived(
		savedState ? tr(savedState.en, savedState.id) : "",
	);

	// Modals
	let showAddModal = $state(false);
	let newServiceName = $state("");
	let newServiceMode = $state<
		"complexity_percent" | "complexity_flat" | "effort_rate"
	>("complexity_percent");

	let showCalModal = $state(false);
	let newSlotTitle = $state("");
	let newSlotStart = $state("2026-12-27");
	let newSlotEnd = $state("2026-12-28");

	function fmtDayMonth(iso: string): string {
		if (i18n.lang === "en") {
			const d = new Date(iso);
			if (!Number.isNaN(d.getTime())) {
				return new Intl.DateTimeFormat("en-US", {
					day: "numeric",
					month: "short",
				}).format(d);
			}
		}
		return formatDateDayMonth(iso);
	}

	onMount(async () => {
		const [rcRes, stRes, calRes] = await Promise.all([
			api<{ rate_cards: RateCard[] }>("/api/rate-cards"),
			api<WorkspaceSettings>("/api/settings"),
			api<{ slots: CalendarSlot[]; source: string }>(
				"/api/calendar/slots",
			),
		]);
		rateCards = rcRes.rate_cards;
		selectedId = rateCards[0]?.id ?? null;
		settings = stRes;
		slots = calRes.slots;
		calSource = calRes.source;
	});

	const selected = $derived(
		rateCards.find((r) => r.id === selectedId) ?? null,
	);

	const modeNames = $derived({
		complexity_percent: tr("Complexity Weight %", "Persentase Bobot"),
		complexity_flat: tr("Flat Rate", "Nominal Tetap"),
		effort_rate: tr("Duration Rate", "Tarif Durasi"),
	});

	const pricingModes = $derived([
		{
			id: "complexity_percent",
			title: tr("Project Weight Percentage", "Persentase Bobot Proyek"),
			desc: tr(
				"Percentage of the initial contract value.",
				"Persentase dari nilai kontrak awal.",
			),
		},
		{
			id: "complexity_flat",
			title: tr("Fixed Amount (Flat Tier)", "Nominal Tetap (Flat Tier)"),
			desc: tr(
				"Rupiah rate per difficulty level.",
				"Tarif Rupiah per tingkat kesulitan.",
			),
		},
		{
			id: "effort_rate",
			title: tr(
				"Work Duration (Daily / Hourly)",
				"Lama Pengerjaan (Harian / Jam)",
			),
			desc: tr(
				"Rate based on effort duration.",
				"Tarif berdasarkan durasi kerja.",
			),
		},
	]);

	const slotRange = $derived.by(() => {
		if (slots.length === 0) return "";
		const start = slots.map((s) => s.start_date).sort()[0];
		const end =
			slots
				.map((s) => s.end_date)
				.sort()
				.at(-1) ?? start;
		return ` (${fmtDayMonth(start)} – ${fmtDayMonth(end)})`;
	});

	function serviceIcon(name: string): IconName {
		const n = name.toLowerCase();
		if (n.includes("web") || n.includes("app")) return "code";
		if (n.includes("desain") || n.includes("design")) return "pen";
		return "play";
	}

	function rateRows(rc: RateCard): [string, string][] {
		if (rc.pricing_mode === "complexity_percent")
			return [
				[tr("Minor", "Ringan"), `${rc.rules.minor_pct}% deal`],
				[tr("Moderate", "Sedang"), `${rc.rules.moderate_pct}% deal`],
				[tr("Major", "Berat"), `${rc.rules.major_pct}% deal`],
			];
		if (rc.pricing_mode === "complexity_flat")
			return [
				[tr("Minor", "Ringan"), formatRupiah(rc.rules.minor_flat)],
				[
					tr("Moderate", "Sedang"),
					formatRupiah(rc.rules.moderate_flat),
				],
				[tr("Major", "Berat"), formatRupiah(rc.rules.major_flat)],
			];
		return [
			[tr("Hourly", "Per Jam"), formatRupiah(rc.rules.hourly_rate)],
			[tr("Daily", "Harian"), formatRupiah(rc.rules.daily_rate)],
		];
	}

	const editorFields = $derived<
		Record<
			RateCard["pricing_mode"],
			{
				key: keyof RateCard["rules"];
				label: string;
				unit: string;
				step: number;
				hint?: keyof RateCard["rules"];
				fallback?: string;
			}[]
		>
	>({
		complexity_percent: [
			{
				key: "minor_pct",
				label: tr("Minor (% Deal Value)", "Ringan (% Nilai Deal)"),
				unit: "%",
				step: 1,
				hint: "minor_example",
				fallback: tr(
					"Change music / minor subtitle",
					"Ganti musik / subtitle minor",
				),
			},
			{
				key: "moderate_pct",
				label: tr("Moderate (% Deal Value)", "Sedang (% Nilai Deal)"),
				unit: "%",
				step: 1,
				hint: "moderate_example",
				fallback: tr(
					"Add vertical Reels version",
					"Tambah versi vertikal Reels",
				),
			},
			{
				key: "major_pct",
				label: tr("Major (% Deal Value)", "Berat (% Nilai Deal)"),
				unit: "%",
				step: 1,
				hint: "major_example",
				fallback: tr(
					"Reshoot / 2 new scenes",
					"Syuting ulang / 2 scene baru",
				),
			},
		],
		complexity_flat: [
			{
				key: "minor_flat",
				label: tr("Minor", "Ringan"),
				unit: "Rp",
				step: 25000,
			},
			{
				key: "moderate_flat",
				label: tr("Moderate", "Sedang"),
				unit: "Rp",
				step: 50000,
			},
			{
				key: "major_flat",
				label: tr("Major", "Berat"),
				unit: "Rp",
				step: 50000,
			},
		],
		effort_rate: [
			{
				key: "hourly_rate",
				label: tr("Hourly Rate", "Tarif Per Jam"),
				unit: "Rp",
				step: 10000,
			},
			{
				key: "daily_rate",
				label: tr("Daily Rate", "Tarif Harian"),
				unit: "Rp",
				step: 50000,
			},
		],
	});

	async function saveSelected() {
		if (!selected) return;
		savedState = { en: "Saving...", id: "Menyimpan..." };
		try {
			await api<RateCard>(`/api/rate-cards/${selected.id}`, {
				method: "PUT",
				body: JSON.stringify(selected),
			});
			savedState = {
				en: "✓ Saved automatically",
				id: "✓ Tersimpan otomatis",
			};
		} catch {
			savedState = {
				en: "Failed to save",
				id: "Gagal menyimpan",
				bad: true,
			};
		}
	}

	async function resetDefaults() {
		const res = await api<{ rate_cards: RateCard[] }>(
			"/api/rate-cards/reset",
			{ method: "POST" },
		);
		rateCards = res.rate_cards;
		selectedId = rateCards[0]?.id ?? null;
		savedState = { en: "✓ Reset to defaults", id: "✓ Direset ke standar" };
	}

	async function addService() {
		if (!newServiceName.trim()) return;
		const created = await api<RateCard>("/api/rate-cards", {
			method: "POST",
			body: JSON.stringify({
				service_name: newServiceName.trim(),
				pricing_mode: newServiceMode,
				is_default: false,
				rules: {
					minor_pct: 10,
					moderate_pct: 20,
					major_pct: 40,
					minor_flat: 250000,
					moderate_flat: 600000,
					major_flat: 1200000,
					hourly_rate: 150000,
					daily_rate: 750000,
				},
			}),
		});
		rateCards = [...rateCards, created];
		selectedId = created.id;
		newServiceName = "";
		showAddModal = false;
	}

	async function deleteSelected() {
		if (!selected || rateCards.length <= 1) return;
		await api(`/api/rate-cards/${selected.id}`, { method: "DELETE" });
		rateCards = rateCards.filter((r) => r.id !== selected.id);
		selectedId = rateCards[0]?.id ?? null;
	}

	async function addSlot() {
		if (!newSlotTitle.trim()) return;
		const created = await api<CalendarSlot>("/api/calendar/slots", {
			method: "POST",
			body: JSON.stringify({
				title: newSlotTitle.trim(),
				start_date: newSlotStart,
				end_date: newSlotEnd,
			}),
		});
		slots = [...slots, created];
		newSlotTitle = "";
	}

	async function removeSlot(id: number) {
		await api(`/api/calendar/slots/${id}`, { method: "DELETE" });
		slots = slots.filter((s) => s.id !== id);
	}
</script>

<svelte:head>
	<title>{tr("Rate Card Setup", "Setup Rate Card")} · Takar.in</title>
</svelte:head>

{#snippet readonlyBox(label: string, value: string, mono = false)}
	<div class="inset px-3.5 py-2.5">
		<p class="text-[13px] text-muted">{label}</p>
		<p class="{mono ? 'num text-sm' : 'text-[13px]'} mt-0.5">{value}</p>
	</div>
{/snippet}

<AppShell
	breadcrumb={tr(
		"Dashboard / Rate Card Setup",
		"Dashboard / Setup Rate Card",
	)}
>
	<div
		class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between"
	>
		<div>
			<h1 class="page-title">
				{tr("Setup", "Setup")} <span class="text-brand">Rate Card</span>
				&amp; {tr("Studio Identity", "Identitas Studio")}
			</h1>
			<p class="mt-1 text-sm text-muted">
				{tr(
					"Configure studio identity, standard rates per service, and work schedule.",
					"Atur identitas studio, tarif standar per jasa, dan jadwal kerja.",
				)}
			</p>
		</div>
		<div class="flex shrink-0 gap-2.5">
			<button
				type="button"
				onclick={resetDefaults}
				class="btn btn-outline"
			>
				{tr("Reset Defaults", "Reset Standar")}
			</button>
			<button
				type="button"
				onclick={() => (showAddModal = true)}
				class="btn btn-primary"
			>
				+ {tr("Add Service", "Tambah Jasa")}
			</button>
		</div>
	</div>

	<div class="mt-5 grid gap-3.5 lg:gap-5 xl:grid-cols-[531fr_340fr]">
		<section class="card p-5 sm:p-6">
			<div class="mb-3 flex items-center justify-between gap-2">
				<h2 class="card-title">
					{tr(
						"Studio Identity Summary (Read-Only)",
						"Ringkasan Identitas Studio (Read-Only)",
					)}
				</h2>
				<span class="badge tone-brand">
					{tr("PDF & WA Header", "Kop PDF & WA")}
				</span>
			</div>
			<div class="grid gap-3.5 sm:grid-cols-2">
				{@render readonlyBox(
					tr("Studio / Freelancer Name", "Nama Studio / Freelancer"),
					`${settings.studio_name} · ${settings.full_name}`,
				)}
				{@render readonlyBox(
					tr("Business WhatsApp Number", "Nomor WhatsApp Bisnis"),
					settings.whatsapp_business,
					true,
				)}
				<div class="sm:col-span-2">
					{@render readonlyBox(
						tr(
							"Default Payment Terms (Change Order Footer)",
							"Syarat Pembayaran Standar (Footer Change Order)",
						),
						settings.default_payment_terms,
					)}
				</div>
			</div>
		</section>

		<section class="card flex flex-col p-5 sm:p-6">
			<div class="mb-4 flex items-center justify-between gap-2">
				<h2 class="card-title">
					{tr("Workload Calendar", "Kalender Beban Kerja")}
				</h2>
				<span class="badge tone-ok">
					{calSource === "google_calendar"
						? tr("Google Calendar Active", "Google Calendar Aktif")
						: tr("Demo Schedule Mode", "Mode Jadwal Demo")}
				</span>
			</div>
			<div class="rounded-xl bg-field px-3.5 py-3">
				<p class="num text-sm">
					WIB · {slots.length}
					{tr("Busy Slots", "Slot Padat")}{slotRange}
				</p>
				<p class="mt-1.5 text-[13px] text-muted">
					{tr(
						"Used by read_calendar for automatic deadline estimates.",
						"Dipakai read_calendar untuk estimasi deadline otomatis.",
					)}
				</p>
			</div>
			<div class="mt-auto flex items-center justify-between gap-2 pt-4">
				<span class="text-[13px] text-muted">
					{slots.length}
					{tr("busy slots logged", "slot sibuk tercatat")}
				</span>
				<button
					type="button"
					onclick={() => (showCalModal = true)}
					class="btn btn-primary"
				>
					{tr("Manage Busy Schedule", "Atur Jadwal Sibuk")}
				</button>
			</div>
		</section>
	</div>

	<div
		class="mt-3.5 grid gap-3.5 md:grid-cols-2 lg:mt-6 lg:gap-5 xl:grid-cols-3"
	>
		{#each rateCards as rc (rc.id)}
			{@const isSelected = rc.id === selectedId}
			<article
				class="card flex flex-col p-5 transition-shadow hover:shadow-soft"
			>
				<div class="flex items-center gap-3">
					<span
						class="flex h-10 w-10 shrink-0 items-center justify-center rounded-[10px] bg-brand-soft text-brand"
					>
						<Icon
							name={serviceIcon(rc.service_name)}
							class="h-[22px] w-[22px]"
						/>
					</span>
					<div class="min-w-0 flex-1">
						<h3 class="truncate text-[17px] leading-6 font-medium">
							{rc.service_name}
						</h3>
						<p
							class="text-[13px] leading-4 {rc.is_default
								? 'text-brand'
								: 'text-muted'}"
						>
							{modeNames[rc.pricing_mode]}{rc.is_default
								? " · Default"
								: ""}
						</p>
					</div>
					<span class="badge tone-brand">
						{rc.is_default
							? "Default"
							: `${rc.project_count} ${tr("Projects", "Proyek")}`}
					</span>
				</div>
				<dl
					class="mt-3 mb-3 flex-1 divide-y divide-line-strong rounded-xl bg-field px-3.5 text-[13px]"
				>
					{#each rateRows(rc) as [k, v] (k)}
						<div class="flex items-center justify-between py-2.5">
							<dt class="text-muted">{k}</dt>
							<dd class="num text-sm">{v}</dd>
						</div>
					{/each}
				</dl>
				<button
					type="button"
					aria-pressed={isSelected}
					onclick={() => {
						selectedId = rc.id;
						savedState = null;
					}}
					class="btn btn-primary w-full"
				>
					{isSelected
						? tr("Currently Editing", "Sedang Diedit")
						: tr("Configure Rates", "Atur Tarif")}
				</button>
			</article>
		{/each}
	</div>

	{#if selected}
		<section class="card mt-3.5 p-5 sm:p-6 lg:mt-6">
			<div class="mb-4 flex flex-wrap items-center justify-between gap-2">
				<div class="flex flex-wrap items-center gap-2.5">
					<h2 class="card-title">
						{tr("Rate Configuration:", "Konfigurasi Tarif:")}
						{selected.service_name}
					</h2>
					<span
						class="badge {savedState?.bad ? 'tone-bad' : 'tone-ok'}"
						aria-live="polite"
					>
						{savedMsg ||
							tr("✓ Saved automatically", "✓ Tersimpan otomatis")}
					</span>
				</div>
				{#if rateCards.length > 1}
					<button
						type="button"
						onclick={deleteSelected}
						class="btn btn-quiet text-muted hover:!border-bad hover:!text-bad"
					>
						{tr("Delete Service", "Hapus Jasa")}
					</button>
				{/if}
			</div>

			<div
				class="grid gap-3 md:grid-cols-3"
				role="radiogroup"
				aria-label={tr("Rate calculation mode", "Mode hitung tarif")}
			>
				{#each pricingModes as m (m.id)}
					{@const on = selected.pricing_mode === m.id}
					<button
						type="button"
						role="radio"
						aria-checked={on}
						onclick={() => {
							selected.pricing_mode =
								m.id as RateCard["pricing_mode"];
							saveSelected();
						}}
						class="rounded-2xl border px-3.5 py-3 text-left transition-colors {on
							? 'border-brand bg-brand-soft'
							: 'border-line bg-surface hover:border-brand/50'}"
					>
						<span
							class="flex items-center gap-1.5 text-[13px] font-medium"
						>
							<span
								class="h-2.5 w-2.5 rounded-full border {on
									? 'border-brand bg-brand'
									: 'border-muted'}"
							></span>
							{m.title}
						</span>
						<span class="mt-0.5 block text-[13px] text-muted">
							{m.desc}
						</span>
					</button>
				{/each}
			</div>

			<div class="mt-5 grid gap-3 md:grid-cols-3">
				{#each editorFields[selected.pricing_mode] as f (f.key)}
					<div class="rounded-xl bg-field px-3.5 py-3">
						<label for={f.key} class="label">{f.label}</label>
						<div class="relative">
							<input
								id={f.key}
								type="number"
								min="0"
								step={f.step}
								value={selected.rules[f.key]}
								onchange={(e) => {
									(selected.rules[f.key] as number) =
										Math.max(
											0,
											Number(e.currentTarget.value) || 0,
										);
									saveSelected();
								}}
								class="field num rounded-full bg-surface pr-10 text-sm text-ink"
							/>
							<span
								class="num pointer-events-none absolute inset-y-0 right-4 flex items-center text-xs font-medium text-muted"
							>
								{f.unit}
							</span>
						</div>
						{#if f.hint}
							<p class="mt-1.5 text-[13px] text-muted">
								{tr("Example:", "Contoh:")}
								{selected.rules[f.hint] || f.fallback}
							</p>
						{/if}
					</div>
				{/each}
			</div>
		</section>
	{/if}

	{#if showAddModal}
		<div
			class="fixed inset-0 z-50 flex items-center justify-center bg-[#0f1423]/60 p-4"
		>
			<div
				class="w-full max-w-md rounded-3xl border border-transparent bg-surface p-6 shadow-2xl dark:border-line"
				role="dialog"
				aria-modal="true"
				aria-label={tr("Add service", "Tambah jasa")}
			>
				<h3 class="text-lg font-medium">
					{tr("Add New Service", "Tambah Jasa Baru")}
				</h3>
				<div class="mt-4 space-y-3.5">
					<div>
						<label for="newSvc" class="label">
							{tr("Service Name", "Nama Jasa")}
						</label>
						<input
							id="newSvc"
							type="text"
							bind:value={newServiceName}
							placeholder={tr(
								"e.g. UI/UX Design",
								"Mis. UI/UX Design",
							)}
							class="field"
						/>
					</div>
					<div>
						<label for="newMode" class="label">
							{tr("Calculation Mode", "Mode Hitung")}
						</label>
						<select
							id="newMode"
							bind:value={newServiceMode}
							class="field"
						>
							<option value="complexity_percent">
								{tr(
									"Project Weight Percentage",
									"Persentase Bobot Proyek",
								)}
							</option>
							<option value="complexity_flat">
								{tr(
									"Fixed Amount (Flat Tier)",
									"Nominal Tetap (Flat Tier)",
								)}
							</option>
							<option value="effort_rate">
								{tr(
									"Work Duration (Hourly / Daily)",
									"Lama Pengerjaan (Per Jam / Hari)",
								)}
							</option>
						</select>
					</div>
				</div>
				<div class="mt-6 flex justify-end gap-2">
					<button
						type="button"
						onclick={() => (showAddModal = false)}
						class="btn btn-quiet"
					>
						{tr("Cancel", "Batal")}
					</button>
					<button
						type="button"
						onclick={addService}
						class="btn btn-primary"
					>
						{tr("Save", "Simpan")}
					</button>
				</div>
			</div>
		</div>
	{/if}

	{#if showCalModal}
		<div
			class="fixed inset-0 z-50 flex items-center justify-center bg-[#0f1423]/60 p-4"
		>
			<div
				class="w-full max-w-lg rounded-3xl border border-transparent bg-surface p-6 shadow-2xl dark:border-line"
				role="dialog"
				aria-modal="true"
				aria-label={tr("Manage busy schedule", "Atur jadwal sibuk")}
			>
				<div class="flex items-center justify-between">
					<h3 class="text-lg font-medium">
						{tr("Manage Busy Schedule", "Atur Jadwal Sibuk")}
					</h3>
					<button
						type="button"
						onclick={() => (showCalModal = false)}
						aria-label={tr("Close", "Tutup")}
						class="p-1 text-muted hover:text-ink"
					>
						<Icon name="close" class="h-5 w-5" />
					</button>
				</div>
				<div class="mt-4 max-h-56 space-y-2 overflow-y-auto">
					{#each slots as sl (sl.id)}
						<div
							class="inset flex items-center justify-between px-3.5 py-2.5 text-[13px]"
						>
							<div>
								<p class="font-medium">{sl.title}</p>
								<p class="num text-xs font-medium text-muted">
									{fmtDayMonth(sl.start_date)} – {fmtDayMonth(
										sl.end_date,
									)}
								</p>
							</div>
							<button
								type="button"
								onclick={() => removeSlot(sl.id)}
								class="text-bad hover:underline"
							>
								{tr("Delete", "Hapus")}
							</button>
						</div>
					{/each}
				</div>
				<div
					class="mt-4 grid gap-2.5 border-t border-line pt-4 sm:grid-cols-2"
				>
					<input
						type="text"
						bind:value={newSlotTitle}
						placeholder={tr(
							"Busy slot name...",
							"Nama jadwal sibuk...",
						)}
						aria-label={tr("Schedule name", "Nama jadwal")}
						class="field sm:col-span-2"
					/>
					<input
						type="date"
						bind:value={newSlotStart}
						aria-label={tr("Start date", "Mulai")}
						class="field num"
					/>
					<input
						type="date"
						bind:value={newSlotEnd}
						aria-label={tr("End date", "Selesai")}
						class="field num"
					/>
				</div>
				<div class="mt-5 flex justify-end gap-2">
					<button
						type="button"
						onclick={() => (showCalModal = false)}
						class="btn btn-quiet"
					>
						{tr("Close", "Tutup")}
					</button>
					<button
						type="button"
						onclick={addSlot}
						class="btn btn-primary"
					>
						+ {tr("Add Slot", "Tambah Slot")}
					</button>
				</div>
			</div>
		</div>
	{/if}
</AppShell>
