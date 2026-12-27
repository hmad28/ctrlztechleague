<script lang="ts">
	import { onMount } from 'svelte';
	import AppShell from '#lib/components/AppShell.svelte';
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

<AppShell breadcrumb="Dashboard / Setup Rate Card">
	<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
		<div>
			<h1 class="text-2xl font-extrabold tracking-tight text-[#0F172A] sm:text-3xl">
				Setup Rate Card &amp; Identitas Studio
			</h1>
			<p class="mt-1 text-xs text-slate-500 sm:text-sm">
				Atur identitas studio, tarif standar per jasa, dan jadwal kerja.
			</p>
		</div>
		<div class="grid grid-cols-2 gap-2.5 sm:flex sm:items-center">
			<button
				type="button"
				onclick={resetDefaults}
				class="rounded-full border border-[#1D63ED]/40 bg-white px-4 py-2 text-center text-xs font-semibold text-[#1D63ED] hover:bg-blue-50"
			>
				Reset Standar
			</button>
			<button
				type="button"
				onclick={() => (showAddModal = true)}
				class="rounded-full bg-[#1D63ED] px-4 py-2 text-center text-xs font-semibold text-white hover:bg-[#1752C7]"
			>
				+ Tambah Jasa
			</button>
		</div>
	</div>

	<!-- Top 2 Info Cards -->
	<div class="mt-6 grid gap-5 lg:grid-cols-12">
		<div class="card-surface p-5 lg:col-span-7">
			<div class="mb-4 flex items-center justify-between gap-2">
				<h2 class="text-sm font-bold text-[#0F172A]">Ringkasan Identitas Studio (Read-Only)</h2>
				<span class="shrink-0 whitespace-nowrap rounded-full bg-blue-50 px-3 py-1 text-[11px] font-semibold text-[#1D63ED]">Kop PDF &amp; WA</span>
			</div>
			<div class="grid gap-3 sm:grid-cols-2">
				<div class="rounded-xl border border-[#E5E9F2] bg-[#F8FAFC] p-3">
					<p class="text-[10px] text-slate-500">Nama Studio / Freelancer</p>
					<p class="mt-0.5 text-xs font-bold text-[#0F172A]">{settings.studio_name} · {settings.full_name}</p>
				</div>
				<div class="rounded-xl border border-[#E5E9F2] bg-[#F8FAFC] p-3">
					<p class="text-[10px] text-slate-500">Nomor WhatsApp Bisnis</p>
					<p class="mt-0.5 font-mono text-xs font-bold text-[#0F172A]">{settings.whatsapp_business}</p>
				</div>
			</div>
			<div class="mt-3 rounded-xl border border-[#E5E9F2] bg-[#F8FAFC] p-3">
				<p class="text-[10px] text-slate-500">Syarat Pembayaran Standar (Footer Change Order)</p>
				<p class="mt-0.5 text-xs text-slate-700">{settings.default_payment_terms}</p>
			</div>
		</div>

		<div class="card-surface flex flex-col p-5 lg:col-span-5">
			<div class="mb-4 flex items-center justify-between gap-2">
				<h2 class="text-sm font-bold text-[#0F172A]">Kalender Beban Kerja</h2>
				<span class="rounded-full bg-emerald-50 px-3 py-1 text-[11px] font-semibold text-emerald-700">
					{calSource === 'google_calendar' ? 'Google Calendar Aktif' : 'Mode Jadwal Demo'}
				</span>
			</div>
			<div class="rounded-xl border border-[#E5E9F2] bg-[#F8FAFC] p-3.5">
				<p class="font-mono text-xs font-bold text-[#0F172A]">
					WIB · {slots.length} Slot Padat
				</p>
				<p class="mt-1 text-[11px] text-slate-500">
					Dipakai <code class="font-mono text-[#1D63ED]">read_calendar</code> untuk estimasi deadline otomatis.
				</p>
			</div>
			<div class="mt-auto flex items-center justify-between pt-4">
				<span class="text-xs text-slate-500">{slots.length} slot sibuk minggu ini</span>
				<button
					type="button"
					onclick={() => (showCalModal = true)}
					class="rounded-full bg-[#1D63ED] px-4 py-2 text-xs font-semibold text-white hover:bg-[#1752C7]"
				>
					Atur Jadwal Sibuk
				</button>
			</div>
		</div>
	</div>

	<!-- Service Rate Card Grid -->
	<div class="mt-5 grid gap-5 md:grid-cols-3">
		{#each rateCards as rc}
			{@const isSelected = rc.id === selectedId}
			<div class="card-surface flex flex-col p-5 transition-all {isSelected ? 'border-[#1D63ED] ring-1 ring-blue-100' : ''}">
				<div class="flex items-start justify-between gap-2">
					<div>
						<h3 class="text-sm font-bold text-[#0F172A]">{rc.service_name}</h3>
						<p class="text-[11px] font-medium text-[#1D63ED]">
							{rc.pricing_mode === 'complexity_percent'
								? 'Persentase Bobot'
								: rc.pricing_mode === 'complexity_flat'
									? 'Nominal Tetap'
									: 'Tarif Durasi'}{rc.is_default ? ' · Default' : ''}
						</p>
					</div>
					<span class="rounded-full bg-blue-50 px-2.5 py-0.5 text-[10px] font-bold text-[#1D63ED]">
						{rc.is_default ? 'Default' : `${rc.project_count} Proyek`}
					</span>
				</div>

				<div class="mt-4 space-y-2 text-xs">
					{#if rc.pricing_mode === 'complexity_percent'}
						<div class="flex justify-between"><span class="text-slate-500">Ringan</span><span class="font-mono font-bold text-[#0F172A]">{rc.rules.minor_pct}% deal</span></div>
						<div class="flex justify-between"><span class="text-slate-500">Sedang</span><span class="font-mono font-bold text-[#0F172A]">{rc.rules.moderate_pct}% deal</span></div>
						<div class="flex justify-between"><span class="text-slate-500">Berat</span><span class="font-mono font-bold text-[#0F172A]">{rc.rules.major_pct}% deal</span></div>
					{:else if rc.pricing_mode === 'complexity_flat'}
						<div class="flex justify-between"><span class="text-slate-500">Ringan</span><span class="font-mono font-bold text-[#0F172A]">{formatRupiah(rc.rules.minor_flat)}</span></div>
						<div class="flex justify-between"><span class="text-slate-500">Sedang</span><span class="font-mono font-bold text-[#0F172A]">{formatRupiah(rc.rules.moderate_flat)}</span></div>
						<div class="flex justify-between"><span class="text-slate-500">Berat</span><span class="font-mono font-bold text-[#0F172A]">{formatRupiah(rc.rules.major_flat)}</span></div>
					{:else}
						<div class="flex justify-between"><span class="text-slate-500">Per Jam</span><span class="font-mono font-bold text-[#0F172A]">{formatRupiah(rc.rules.hourly_rate)}/jam</span></div>
						<div class="flex justify-between"><span class="text-slate-500">Harian</span><span class="font-mono font-bold text-[#0F172A]">{formatRupiah(rc.rules.daily_rate)}/hari</span></div>
					{/if}
				</div>

				<button
					type="button"
					onclick={() => { selectedId = rc.id; savedMsg = ''; }}
					class="mt-5 w-full rounded-full py-2 text-xs font-semibold transition-colors {isSelected
						? 'bg-[#1D63ED] text-white'
						: 'bg-[#1D63ED]/90 text-white hover:bg-[#1D63ED]'}"
				>
					{isSelected ? 'Sedang Diedit' : 'Atur Tarif'}
				</button>
			</div>
		{/each}
	</div>

	<!-- Rate Card Live Editor -->
	{#if selected}
		<section class="card-surface mt-5 p-5 sm:p-6">
			<div class="mb-5 flex flex-wrap items-center justify-between gap-2">
				<div class="flex items-center gap-3">
					<h2 class="text-base font-extrabold text-[#0F172A]">Konfigurasi Tarif: {selected.service_name}</h2>
					<span class="rounded-full bg-emerald-50 px-3 py-1 text-[11px] font-semibold text-emerald-700">
						{savedMsg || '✓ Tersimpan otomatis'}
					</span>
				</div>
				{#if rateCards.length > 1}
					<button
						type="button"
						onclick={deleteSelected}
						class="rounded-full border border-[#E5E9F2] px-3.5 py-1.5 text-[11px] font-semibold text-slate-500 hover:border-rose-200 hover:bg-rose-50 hover:text-rose-600"
					>
						Hapus Jasa
					</button>
				{/if}
			</div>

			<!-- Pricing Mode Radios -->
			<div class="grid gap-3 md:grid-cols-3">
				{#each [
					{ id: 'complexity_percent', title: 'Persentase Bobot Proyek', desc: 'Persentase dari nilai kontrak awal.' },
					{ id: 'complexity_flat', title: 'Nominal Tetap (Flat Tier)', desc: 'Tarif Rupiah per tingkat kesulitan.' },
					{ id: 'effort_rate', title: 'Lama Pengerjaan (Harian / Jam)', desc: 'Tarif berdasarkan durasi kerja.' }
				] as m}
					<button
						type="button"
						onclick={() => {
							selected.pricing_mode = m.id as RateCard['pricing_mode'];
							saveSelected();
						}}
						class="rounded-2xl border p-4 text-left transition-all {selected.pricing_mode === m.id
							? 'border-[#1D63ED] bg-[#EFF6FF]/60'
							: 'border-[#E5E9F2] bg-white hover:bg-slate-50'}"
					>
						<div class="flex items-center gap-2">
							<span class="flex h-4 w-4 items-center justify-center rounded-full border {selected.pricing_mode === m.id ? 'border-[#1D63ED]' : 'border-slate-300'}">
								{#if selected.pricing_mode === m.id}
									<span class="h-2 w-2 rounded-full bg-[#1D63ED]"></span>
								{/if}
							</span>
							<span class="text-xs font-bold text-[#0F172A]">{m.title}</span>
						</div>
						<p class="mt-1 pl-6 text-[11px] text-slate-500">{m.desc}</p>
					</button>
				{/each}
			</div>

			<!-- Dynamic Inputs -->
			<div class="mt-5 grid gap-4 md:grid-cols-3">
				{#if selected.pricing_mode === 'complexity_percent'}
					<div>
						<label for="minorPct" class="mb-1 block text-xs font-semibold text-slate-700">Ringan (% Nilai Deal)</label>
						<div class="relative">
							<input id="minorPct" type="number" min="0" bind:value={selected.rules.minor_pct} onchange={saveSelected} class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2.5 pr-9 font-mono text-sm font-bold outline-none focus:border-[#1D63ED]" />
							<span class="pointer-events-none absolute inset-y-0 right-3 flex items-center text-xs text-slate-400">%</span>
						</div>
						<p class="mt-1 text-[10px] text-slate-400">Contoh: {selected.rules.minor_example || 'Ganti musik / subtitle minor'}</p>
					</div>
					<div>
						<label for="modPct" class="mb-1 block text-xs font-semibold text-slate-700">Sedang (% Nilai Deal)</label>
						<div class="relative">
							<input id="modPct" type="number" min="0" bind:value={selected.rules.moderate_pct} onchange={saveSelected} class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2.5 pr-9 font-mono text-sm font-bold outline-none focus:border-[#1D63ED]" />
							<span class="pointer-events-none absolute inset-y-0 right-3 flex items-center text-xs text-slate-400">%</span>
						</div>
						<p class="mt-1 text-[10px] text-slate-400">Contoh: {selected.rules.moderate_example || 'Tambah versi vertikal Reels'}</p>
					</div>
					<div>
						<label for="majPct" class="mb-1 block text-xs font-semibold text-slate-700">Berat (% Nilai Deal)</label>
						<div class="relative">
							<input id="majPct" type="number" min="0" bind:value={selected.rules.major_pct} onchange={saveSelected} class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2.5 pr-9 font-mono text-sm font-bold outline-none focus:border-[#1D63ED]" />
							<span class="pointer-events-none absolute inset-y-0 right-3 flex items-center text-xs text-slate-400">%</span>
						</div>
						<p class="mt-1 text-[10px] text-slate-400">Contoh: {selected.rules.major_example || 'Syuting ulang / 2 scene baru'}</p>
					</div>
				{:else if selected.pricing_mode === 'complexity_flat'}
					<div>
						<label for="minorFlat" class="mb-1 block text-xs font-semibold text-slate-700">Ringan (Rp)</label>
						<input id="minorFlat" type="number" min="0" step="25000" bind:value={selected.rules.minor_flat} onchange={saveSelected} class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2.5 font-mono text-sm font-bold outline-none focus:border-[#1D63ED]" />
					</div>
					<div>
						<label for="modFlat" class="mb-1 block text-xs font-semibold text-slate-700">Sedang (Rp)</label>
						<input id="modFlat" type="number" min="0" step="50000" bind:value={selected.rules.moderate_flat} onchange={saveSelected} class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2.5 font-mono text-sm font-bold outline-none focus:border-[#1D63ED]" />
					</div>
					<div>
						<label for="majFlat" class="mb-1 block text-xs font-semibold text-slate-700">Berat (Rp)</label>
						<input id="majFlat" type="number" min="0" step="50000" bind:value={selected.rules.major_flat} onchange={saveSelected} class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2.5 font-mono text-sm font-bold outline-none focus:border-[#1D63ED]" />
					</div>
				{:else}
					<div>
						<label for="hourlyRate" class="mb-1 block text-xs font-semibold text-slate-700">Tarif Per Jam (Rp)</label>
						<input id="hourlyRate" type="number" min="0" step="10000" bind:value={selected.rules.hourly_rate} onchange={saveSelected} class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2.5 font-mono text-sm font-bold outline-none focus:border-[#1D63ED]" />
					</div>
					<div>
						<label for="dailyRate" class="mb-1 block text-xs font-semibold text-slate-700">Tarif Harian (Rp)</label>
						<input id="dailyRate" type="number" min="0" step="50000" bind:value={selected.rules.daily_rate} onchange={saveSelected} class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2.5 font-mono text-sm font-bold outline-none focus:border-[#1D63ED]" />
					</div>
				{/if}
			</div>
		</section>
	{/if}

	<!-- Add Service Modal -->
	{#if showAddModal}
		<div class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4 backdrop-blur-[2px]">
			<div class="w-full max-w-md rounded-3xl bg-white p-6 shadow-2xl">
				<h3 class="text-base font-extrabold text-[#0F172A]">Tambah Jasa Baru</h3>
				<div class="mt-4 space-y-3">
					<div>
						<label for="newSvc" class="mb-1 block text-xs font-semibold text-slate-700">Nama Jasa</label>
						<input id="newSvc" type="text" bind:value={newServiceName} placeholder="Mis. UI/UX Design" class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2.5 text-sm outline-none focus:border-[#1D63ED]" />
					</div>
					<div>
						<label for="newMode" class="mb-1 block text-xs font-semibold text-slate-700">Mode Hitung</label>
						<select id="newMode" bind:value={newServiceMode} class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2.5 text-sm outline-none focus:border-[#1D63ED]">
							<option value="complexity_percent">Persentase Bobot Proyek</option>
							<option value="complexity_flat">Nominal Tetap (Flat Tier)</option>
							<option value="effort_rate">Lama Pengerjaan (Per Jam / Hari)</option>
						</select>
					</div>
				</div>
				<div class="mt-5 flex justify-end gap-2">
					<button type="button" onclick={() => (showAddModal = false)} class="rounded-full border border-[#E5E9F2] px-4 py-2 text-xs font-semibold text-slate-600">Batal</button>
					<button type="button" onclick={addService} class="rounded-full bg-[#1D63ED] px-5 py-2 text-xs font-semibold text-white">Simpan</button>
				</div>
			</div>
		</div>
	{/if}

	<!-- Calendar Slots Modal -->
	{#if showCalModal}
		<div class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4 backdrop-blur-[2px]">
			<div class="w-full max-w-lg rounded-3xl bg-white p-6 shadow-2xl">
				<div class="flex items-center justify-between">
					<h3 class="text-base font-extrabold text-[#0F172A]">Atur Jadwal Sibuk (read_calendar)</h3>
					<button type="button" onclick={() => (showCalModal = false)} class="text-slate-400 hover:text-slate-700">✕</button>
				</div>
				<div class="mt-4 max-h-56 space-y-2 overflow-y-auto">
					{#each slots as sl}
						<div class="flex items-center justify-between rounded-xl border border-[#E5E9F2] bg-slate-50 px-3.5 py-2.5 text-xs">
							<div>
								<p class="font-semibold text-[#0F172A]">{sl.title}</p>
								<p class="font-mono text-[11px] text-slate-500">{formatDateDayMonth(sl.start_date)} – {formatDateDayMonth(sl.end_date)}</p>
							</div>
							<button type="button" onclick={() => removeSlot(sl.id)} class="text-rose-500 hover:text-rose-700 font-semibold">Hapus</button>
						</div>
					{/each}
				</div>
				<div class="mt-4 grid gap-2 border-t border-[#E5E9F2] pt-4 sm:grid-cols-2">
					<input type="text" bind:value={newSlotTitle} placeholder="Nama jadwal sibuk..." class="sm:col-span-2 rounded-xl border border-[#E5E9F2] px-3 py-2 text-xs outline-none focus:border-[#1D63ED]" />
					<input type="date" bind:value={newSlotStart} class="rounded-xl border border-[#E5E9F2] px-3 py-2 font-mono text-xs" />
					<input type="date" bind:value={newSlotEnd} class="rounded-xl border border-[#E5E9F2] px-3 py-2 font-mono text-xs" />
				</div>
				<div class="mt-4 flex justify-end gap-2">
					<button type="button" onclick={() => (showCalModal = false)} class="rounded-full border border-[#E5E9F2] px-4 py-2 text-xs font-semibold text-slate-600">Tutup</button>
					<button type="button" onclick={addSlot} class="rounded-full bg-[#1D63ED] px-5 py-2 text-xs font-semibold text-white">+ Tambah Slot</button>
				</div>
			</div>
		</div>
	{/if}
</AppShell>
