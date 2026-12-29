<script lang="ts">
	import { onMount } from 'svelte';
	import AppShell from '#lib/components/AppShell.svelte';
	import Icon, { type IconName } from '#lib/components/Icon.svelte';
	import { api } from '#lib/api.ts';
	import { formatRupiah, formatDateDayMonth } from '#lib/format.ts';
	import type { CalendarSlot, RateCard, WorkspaceSettings } from '#lib/types.ts';

	let rateCards = $state<RateCard[]>([]);
	let selectedId = $state<number | null>(null);
	let settings = $state<WorkspaceSettings>({
		full_name: 'Raka Pratama',
		studio_name: 'Studio Takar Demo',
		email: 'demo@takarin.app',
		whatsapp_business: '6281200000001',
		timezone: 'WIB (Asia/Jakarta)',
		default_payment_terms: 'DP 50% setelah ACC, pelunasan maksimal H+3.',
		avatar_url: '',
		studio_logo_url: '',
		google_calendar_connected: false
	});
	let slots = $state<CalendarSlot[]>([]);
	let calSource = $state('demo_schedule');
	let savedMsg = $state('');

	// Modals
	let showAddModal = $state(false);
	let newServiceName = $state('');
	let newServiceMode = $state<'complexity_percent' | 'complexity_flat' | 'effort_rate'>('complexity_percent');

	let showCalModal = $state(false);
	let newSlotTitle = $state('');
	let newSlotStart = $state('2026-12-27');
	let newSlotEnd = $state('2026-12-28');

	onMount(async () => {
		const [rcRes, stRes, calRes] = await Promise.all([
			api<{ rate_cards: RateCard[] }>('/api/rate-cards'),
			api<WorkspaceSettings>('/api/settings'),
			api<{ slots: CalendarSlot[]; source: string }>('/api/calendar/slots')
		]);
		rateCards = rcRes.rate_cards;
		selectedId = rateCards[0]?.id ?? null;
		settings = stRes;
		slots = calRes.slots;
		calSource = calRes.source;
	});

	const selected = $derived(rateCards.find((r) => r.id === selectedId) ?? null);

	const modeNames = {
		complexity_percent: 'Persentase Bobot',
		complexity_flat: 'Nominal Tetap',
		effort_rate: 'Tarif Durasi'
	};

	const slotRange = $derived.by(() => {
		if (slots.length === 0) return '';
		const start = slots.map((s) => s.start_date).sort()[0];
		const end = slots.map((s) => s.end_date).sort().at(-1);
		return ` (${formatDateDayMonth(start)} – ${formatDateDayMonth(end)})`;
	});

	function serviceIcon(name: string): IconName {
		const n = name.toLowerCase();
		if (n.includes('web') || n.includes('app')) return 'code';
		if (n.includes('desain') || n.includes('design')) return 'pen';
		return 'play';
	}

	function rateRows(rc: RateCard): [string, string][] {
		if (rc.pricing_mode === 'complexity_percent')
			return [
				['Ringan', `${rc.rules.minor_pct}% deal`],
				['Sedang', `${rc.rules.moderate_pct}% deal`],
				['Berat', `${rc.rules.major_pct}% deal`]
			];
		if (rc.pricing_mode === 'complexity_flat')
			return [
				['Ringan', formatRupiah(rc.rules.minor_flat)],
				['Sedang', formatRupiah(rc.rules.moderate_flat)],
				['Berat', formatRupiah(rc.rules.major_flat)]
			];
		return [
			['Per Jam', formatRupiah(rc.rules.hourly_rate)],
			['Harian', formatRupiah(rc.rules.daily_rate)]
		];
	}

	const editorFields: Record<
		RateCard['pricing_mode'],
		{ key: keyof RateCard['rules']; label: string; unit: string; step: number; hint?: keyof RateCard['rules']; fallback?: string }[]
	> = {
		complexity_percent: [
			{ key: 'minor_pct', label: 'Ringan (% Nilai Deal)', unit: '%', step: 1, hint: 'minor_example', fallback: 'Ganti musik / subtitle minor' },
			{ key: 'moderate_pct', label: 'Sedang (% Nilai Deal)', unit: '%', step: 1, hint: 'moderate_example', fallback: 'Tambah versi vertikal Reels' },
			{ key: 'major_pct', label: 'Berat (% Nilai Deal)', unit: '%', step: 1, hint: 'major_example', fallback: 'Syuting ulang / 2 scene baru' }
		],
		complexity_flat: [
			{ key: 'minor_flat', label: 'Ringan', unit: 'Rp', step: 25000 },
			{ key: 'moderate_flat', label: 'Sedang', unit: 'Rp', step: 50000 },
			{ key: 'major_flat', label: 'Berat', unit: 'Rp', step: 50000 }
		],
		effort_rate: [
			{ key: 'hourly_rate', label: 'Tarif Per Jam', unit: 'Rp', step: 10000 },
			{ key: 'daily_rate', label: 'Tarif Harian', unit: 'Rp', step: 50000 }
		]
	};

	async function saveSelected() {
		if (!selected) return;
		savedMsg = 'Menyimpan...';
		try {
			await api<RateCard>(`/api/rate-cards/${selected.id}`, {
				method: 'PUT',
				body: JSON.stringify(selected)
			});
			savedMsg = '✓ Tersimpan otomatis';
		} catch {
			savedMsg = 'Gagal menyimpan';
		}
	}

	async function resetDefaults() {
		const res = await api<{ rate_cards: RateCard[] }>('/api/rate-cards/reset', { method: 'POST' });
		rateCards = res.rate_cards;
		selectedId = rateCards[0]?.id ?? null;
		savedMsg = '✓ Direset ke standar';
	}

	async function addService() {
		if (!newServiceName.trim()) return;
		const created = await api<RateCard>('/api/rate-cards', {
			method: 'POST',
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
					daily_rate: 750000
				}
			})
		});
		rateCards = [...rateCards, created];
		selectedId = created.id;
		newServiceName = '';
		showAddModal = false;
	}

	async function deleteSelected() {
		if (!selected || rateCards.length <= 1) return;
		await api(`/api/rate-cards/${selected.id}`, { method: 'DELETE' });
		rateCards = rateCards.filter((r) => r.id !== selected.id);
		selectedId = rateCards[0]?.id ?? null;
	}

	async function addSlot() {
		if (!newSlotTitle.trim()) return;
		const created = await api<CalendarSlot>('/api/calendar/slots', {
			method: 'POST',
			body: JSON.stringify({
				title: newSlotTitle.trim(),
				start_date: newSlotStart,
				end_date: newSlotEnd
			})
		});
		slots = [...slots, created];
		newSlotTitle = '';
	}

	async function removeSlot(id: number) {
		await api(`/api/calendar/slots/${id}`, { method: 'DELETE' });
		slots = slots.filter((s) => s.id !== id);
	}
</script>

<svelte:head><title>Setup Rate Card · Takar.in</title></svelte:head>

{#snippet readonlyBox(label: string, value: string, mono = false)}
	<div class="inset px-3.5 py-2.5">
		<p class="text-[13px] text-muted">{label}</p>
		<p class="{mono ? 'num text-sm' : 'text-[13px]'} mt-0.5">{value}</p>
	</div>
{/snippet}

<AppShell breadcrumb="Dashboard / Setup Rate Card">
	<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
		<div>
			<h1 class="page-title">Setup <span class="text-brand">Rate Card</span> &amp; Identitas Studio</h1>
			<p class="mt-1 text-sm text-muted">Atur identitas studio, tarif standar per jasa, dan jadwal kerja.</p>
		</div>
		<div class="flex shrink-0 gap-2.5">
			<button type="button" onclick={resetDefaults} class="btn btn-outline">Reset Standar</button>
			<button type="button" onclick={() => (showAddModal = true)} class="btn btn-primary">+ Tambah Jasa</button>
		</div>
	</div>

	<div class="mt-5 grid gap-3.5 lg:gap-5 xl:grid-cols-[531fr_340fr]">
		<section class="card p-5 sm:p-6">
			<div class="mb-3 flex items-center justify-between gap-2">
				<h2 class="card-title">Ringkasan Identitas Studio (Read-Only)</h2>
				<span class="badge tone-brand">Kop PDF &amp; WA</span>
			</div>
			<div class="grid gap-3.5 sm:grid-cols-2">
				{@render readonlyBox('Nama Studio / Freelancer', `${settings.studio_name} · ${settings.full_name}`)}
				{@render readonlyBox('Nomor WhatsApp Bisnis', settings.whatsapp_business, true)}
				<div class="sm:col-span-2">{@render readonlyBox('Syarat Pembayaran Standar (Footer Change Order)', settings.default_payment_terms)}</div>
			</div>
		</section>

		<section class="card flex flex-col p-5 sm:p-6">
			<div class="mb-4 flex items-center justify-between gap-2">
				<h2 class="card-title">Kalender Beban Kerja</h2>
				<span class="badge tone-ok">{calSource === 'google_calendar' ? 'Google Calendar Aktif' : 'Mode Jadwal Demo'}</span>
			</div>
			<div class="rounded-xl bg-field px-3.5 py-3">
				<p class="num text-sm">WIB · {slots.length} Slot Padat{slotRange}</p>
				<p class="mt-1.5 text-[13px] text-muted">Dipakai read_calendar untuk estimasi deadline otomatis.</p>
			</div>
			<div class="mt-auto flex items-center justify-between gap-2 pt-4">
				<span class="text-[13px] text-muted">{slots.length} slot sibuk tercatat</span>
				<button type="button" onclick={() => (showCalModal = true)} class="btn btn-primary">Atur Jadwal Sibuk</button>
			</div>
		</section>
	</div>

	<div class="mt-3.5 grid gap-3.5 md:grid-cols-2 lg:mt-6 lg:gap-5 xl:grid-cols-3">
		{#each rateCards as rc (rc.id)}
			{@const isSelected = rc.id === selectedId}
			<article class="card flex flex-col p-5 transition-shadow hover:shadow-soft">
				<div class="flex items-center gap-3">
					<span class="flex h-10 w-10 shrink-0 items-center justify-center rounded-[10px] bg-[#edf4fe] text-brand">
						<Icon name={serviceIcon(rc.service_name)} class="h-[22px] w-[22px]" />
					</span>
					<div class="min-w-0 flex-1">
						<h3 class="truncate text-[17px] leading-6 font-medium">{rc.service_name}</h3>
						<p class="text-[13px] leading-4 {rc.is_default ? 'text-brand' : 'text-muted'}">{modeNames[rc.pricing_mode]}{rc.is_default ? ' · Default' : ''}</p>
					</div>
					<span class="badge tone-brand">{rc.is_default ? 'Default' : `${rc.project_count} Proyek`}</span>
				</div>
				<dl class="mt-3 mb-3 flex-1 divide-y divide-[#e5e7eb] rounded-xl bg-field px-3.5 text-[13px]">
					{#each rateRows(rc) as [k, v] (k)}
						<div class="flex items-center justify-between py-2.5"><dt class="text-muted">{k}</dt><dd class="num text-sm">{v}</dd></div>
					{/each}
				</dl>
				<button
					type="button"
					aria-pressed={isSelected}
					onclick={() => {
						selectedId = rc.id;
						savedMsg = '';
					}}
					class="btn btn-primary w-full"
				>
					{isSelected ? 'Sedang Diedit' : 'Atur Tarif'}
				</button>
			</article>
		{/each}
	</div>

	{#if selected}
		<section class="card mt-3.5 p-5 sm:p-6 lg:mt-6">
			<div class="mb-4 flex flex-wrap items-center justify-between gap-2">
				<div class="flex flex-wrap items-center gap-2.5">
					<h2 class="card-title">Konfigurasi Tarif: {selected.service_name}</h2>
					<span class="badge {savedMsg.startsWith('Gagal') ? 'tone-bad' : 'tone-ok'}" aria-live="polite">{savedMsg || '✓ Tersimpan otomatis'}</span>
				</div>
				{#if rateCards.length > 1}
					<button type="button" onclick={deleteSelected} class="btn btn-quiet text-muted hover:!border-bad hover:!text-bad">Hapus Jasa</button>
				{/if}
			</div>

			<div class="grid gap-3 md:grid-cols-3" role="radiogroup" aria-label="Mode hitung tarif">
				{#each [
					{ id: 'complexity_percent', title: 'Persentase Bobot Proyek', desc: 'Persentase dari nilai kontrak awal.' },
					{ id: 'complexity_flat', title: 'Nominal Tetap (Flat Tier)', desc: 'Tarif Rupiah per tingkat kesulitan.' },
					{ id: 'effort_rate', title: 'Lama Pengerjaan (Harian / Jam)', desc: 'Tarif berdasarkan durasi kerja.' }
				] as m (m.id)}
					{@const on = selected.pricing_mode === m.id}
					<button
						type="button"
						role="radio"
						aria-checked={on}
						onclick={() => {
							selected.pricing_mode = m.id as RateCard['pricing_mode'];
							saveSelected();
						}}
						class="rounded-2xl border px-3.5 py-3 text-left transition-colors {on ? 'border-brand bg-brand-soft' : 'border-line bg-white hover:border-brand/50'}"
					>
						<span class="flex items-center gap-1.5 text-[13px] font-medium">
							<span class="h-2.5 w-2.5 rounded-full border {on ? 'border-brand bg-brand' : 'border-[#6b7280]'}"></span>
							{m.title}
						</span>
						<span class="mt-0.5 block text-[13px] text-muted">{m.desc}</span>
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
									(selected.rules[f.key] as number) = Math.max(0, Number(e.currentTarget.value) || 0);
									saveSelected();
								}}
								class="field num rounded-full bg-white pr-10 text-sm text-ink"
							/>
							<span class="num pointer-events-none absolute inset-y-0 right-4 flex items-center text-xs font-medium text-muted">{f.unit}</span>
						</div>
						{#if f.hint}
							<p class="mt-1.5 text-[13px] text-muted">Contoh: {selected.rules[f.hint] || f.fallback}</p>
						{/if}
					</div>
				{/each}
			</div>
		</section>
	{/if}

	{#if showAddModal}
		<div class="fixed inset-0 z-50 flex items-center justify-center bg-[#0f1423]/60 p-4">
			<div class="w-full max-w-md rounded-3xl bg-white p-6 shadow-2xl" role="dialog" aria-modal="true" aria-label="Tambah jasa">
				<h3 class="text-lg font-medium">Tambah Jasa Baru</h3>
				<div class="mt-4 space-y-3.5">
					<div>
						<label for="newSvc" class="label">Nama Jasa</label>
						<input id="newSvc" type="text" bind:value={newServiceName} placeholder="Mis. UI/UX Design" class="field" />
					</div>
					<div>
						<label for="newMode" class="label">Mode Hitung</label>
						<select id="newMode" bind:value={newServiceMode} class="field">
							<option value="complexity_percent">Persentase Bobot Proyek</option>
							<option value="complexity_flat">Nominal Tetap (Flat Tier)</option>
							<option value="effort_rate">Lama Pengerjaan (Per Jam / Hari)</option>
						</select>
					</div>
				</div>
				<div class="mt-6 flex justify-end gap-2">
					<button type="button" onclick={() => (showAddModal = false)} class="btn btn-quiet">Batal</button>
					<button type="button" onclick={addService} class="btn btn-primary">Simpan</button>
				</div>
			</div>
		</div>
	{/if}

	{#if showCalModal}
		<div class="fixed inset-0 z-50 flex items-center justify-center bg-[#0f1423]/60 p-4">
			<div class="w-full max-w-lg rounded-3xl bg-white p-6 shadow-2xl" role="dialog" aria-modal="true" aria-label="Atur jadwal sibuk">
				<div class="flex items-center justify-between">
					<h3 class="text-lg font-medium">Atur Jadwal Sibuk</h3>
					<button type="button" onclick={() => (showCalModal = false)} aria-label="Tutup" class="p-1 text-muted hover:text-ink"><Icon name="close" class="h-5 w-5" /></button>
				</div>
				<div class="mt-4 max-h-56 space-y-2 overflow-y-auto">
					{#each slots as sl (sl.id)}
						<div class="inset flex items-center justify-between px-3.5 py-2.5 text-[13px]">
							<div>
								<p class="font-medium">{sl.title}</p>
								<p class="num text-xs font-medium text-muted">{formatDateDayMonth(sl.start_date)} – {formatDateDayMonth(sl.end_date)}</p>
							</div>
							<button type="button" onclick={() => removeSlot(sl.id)} class="text-bad hover:underline">Hapus</button>
						</div>
					{/each}
				</div>
				<div class="mt-4 grid gap-2.5 border-t border-line pt-4 sm:grid-cols-2">
					<input type="text" bind:value={newSlotTitle} placeholder="Nama jadwal sibuk..." aria-label="Nama jadwal" class="field sm:col-span-2" />
					<input type="date" bind:value={newSlotStart} aria-label="Mulai" class="field num" />
					<input type="date" bind:value={newSlotEnd} aria-label="Selesai" class="field num" />
				</div>
				<div class="mt-5 flex justify-end gap-2">
					<button type="button" onclick={() => (showCalModal = false)} class="btn btn-quiet">Tutup</button>
					<button type="button" onclick={addSlot} class="btn btn-primary">+ Tambah Slot</button>
				</div>
			</div>
		</div>
	{/if}
</AppShell>
