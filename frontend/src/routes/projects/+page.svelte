<script lang="ts">
	import { onMount } from 'svelte';
	import AppShell from '#lib/components/AppShell.svelte';
	import { api } from '#lib/api.ts';
	import { formatRupiah, formatRupiahCompact, formatDateShort } from '#lib/format.ts';
	import type { DashboardSummary } from '#lib/types.ts';

	let summary = $state<DashboardSummary | null>(null);
	let loading = $state(true);
	let errorMsg = $state('');
	let search = $state('');
	let filter = $state<'all' | 'needs_approval' | 'safe'>('all');

	onMount(async () => {
		await load();
	});

	async function load() {
		loading = true;
		errorMsg = '';
		try {
			summary = await api<DashboardSummary>('/api/dashboard');
		} catch (e) {
			errorMsg = e instanceof Error ? e.message : 'Gagal memuat data proyek.';
		} finally {
			loading = false;
		}
	}

	const filteredProjects = $derived(
		(summary?.projects ?? []).filter((p) => {
			if (filter === 'needs_approval' && p.dashboard_status !== 'needs_approval') return false;
			if (filter === 'safe' && p.dashboard_status !== 'safe') return false;
			if (!search.trim()) return true;
			const q = search.toLowerCase();
			return (
				p.title.toLowerCase().includes(q) ||
				p.client_name.toLowerCase().includes(q) ||
				p.category.toLowerCase().includes(q)
			);
		})
	);

	const pct = $derived(Math.min(100, Math.max(0, summary?.scope_utilization ?? 42.8)));
	const ringRadius = 42;
	const ringCirc = 2 * Math.PI * ringRadius;
	const ringOffset = $derived(ringCirc - (pct / 100) * ringCirc);

	function modeLabel(mode: string, pRules?: { moderate_pct?: number; hourly_rate?: number }): string {
		if (mode === 'complexity_flat') return 'Flat Tier';
		if (mode === 'effort_rate') return `${formatRupiahCompact(pRules?.hourly_rate ?? 75000)}/jam`;
		return `Bobot ${pRules?.moderate_pct ?? 20}%`;
	}
</script>

<AppShell breadcrumb="Dashboard / Daftar Proyek">
	{#if loading}
		<div class="space-y-4">
			<div class="h-16 animate-pulse rounded-2xl bg-slate-200/70"></div>
			<div class="grid gap-4 lg:grid-cols-2">
				<div class="h-48 animate-pulse rounded-2xl bg-slate-200/70"></div>
				<div class="h-48 animate-pulse rounded-2xl bg-slate-200/70"></div>
			</div>
		</div>
	{:else if errorMsg}
		<div class="card-surface p-6 text-sm text-rose-600">
			Gagal memuat dashboard: {errorMsg}. Pastikan backend Go berjalan di port 8080.
			<button type="button" onclick={load} class="ml-3 rounded-full bg-[#1D63ED] px-4 py-1.5 text-xs font-semibold text-white">
				Coba Lagi
			</button>
		</div>
	{:else if summary}
		<!-- Header + Top 3 Metrics -->
		<div class="flex flex-col gap-5 xl:flex-row xl:items-end xl:justify-between">
			<div>
				<h1 class="text-2xl font-extrabold tracking-tight text-[#0F172A] sm:text-3xl">
					Proyek Aktif &amp; Batas Scope
				</h1>
				<p class="mt-1 text-xs text-slate-500 sm:text-sm">
					Pantau kuota revisi, deteksi permintaan di luar kesepakatan, dan tinjau draf di Approval Gate.
				</p>
			</div>

			<div class="flex flex-wrap items-center gap-6 sm:gap-8">
				<div>
					<p class="font-mono text-xl font-extrabold text-[#0F172A] tabular-nums">
						{summary.active_projects} <span class="font-sans text-base font-bold">Proyek</span>
					</p>
					<p class="text-[11px] text-slate-500">Proyek Aktif</p>
				</div>
				<div>
					<p class="font-mono text-xl font-extrabold text-amber-500 tabular-nums">
						{summary.out_of_scope_items} <span class="font-sans text-base font-bold">Item</span>
					</p>
					<p class="text-[11px] text-slate-500">Out-of-Scope Terdeteksi</p>
				</div>
				<div>
					<p class="font-mono text-xl font-extrabold text-emerald-500 tabular-nums">
						{formatRupiah(summary.revenue_protected)}
					</p>
					<p class="text-[11px] text-slate-500">Revenue Protected (Disetujui)</p>
				</div>
			</div>
		</div>

		<!-- Overview 2-Card Row -->
		<div class="mt-6 grid gap-5 lg:grid-cols-12">
			<!-- Kapasitas Scope -->
			<div class="card-surface p-5 lg:col-span-5">
				<div class="flex items-center justify-between gap-2">
					<h2 class="text-sm font-bold text-[#0F172A]">Kapasitas Scope</h2>
					<span class="rounded-full bg-[#EFF6FF] px-3 py-1 text-[11px] font-semibold text-[#1D63ED]">
						Approval Gate Aktif
					</span>
				</div>

				<div class="mt-5 flex flex-col items-center gap-5 sm:flex-row">
					<div class="relative h-28 w-28 shrink-0">
						<svg class="h-full w-full -rotate-90" viewBox="0 0 100 100">
							<circle cx="50" cy="50" r={ringRadius} fill="none" stroke="#E5E9F2" stroke-width="8" />
							<circle
								cx="50"
								cy="50"
								r={ringRadius}
								fill="none"
								stroke="#1D63ED"
								stroke-width="8"
								stroke-linecap="round"
								stroke-dasharray={ringCirc}
								stroke-dashoffset={ringOffset}
							/>
						</svg>
						<div class="absolute inset-0 flex flex-col items-center justify-center">
							<span class="font-mono text-lg font-extrabold text-[#0F172A] tabular-nums">{pct.toFixed(1)}%</span>
							<span class="text-[10px] text-slate-500">progres</span>
						</div>
					</div>

					<div class="flex-1 text-center sm:text-left">
						<p class="text-base font-extrabold text-[#0F172A]">
							{summary.active_projects} Proyek Berjalan
						</p>
						<p class="mt-1 text-xs text-slate-500">
							{summary.safe_projects} proyek aman dalam batas scope · {summary.pending_projects} proyek butuh tinjauan di Approval Gate.
						</p>
						<div class="mt-4 flex flex-wrap justify-center gap-2 sm:justify-start">
							<a
								href="/projects/new"
								class="rounded-full bg-[#1D63ED] px-4 py-2 text-xs font-semibold text-white transition-colors hover:bg-[#1752C7]"
							>
								+ Proyek Baru
							</a>
							<a
								href="/rate-cards"
								class="rounded-full border border-[#1D63ED]/40 px-4 py-2 text-xs font-semibold text-[#1D63ED] transition-colors hover:bg-blue-50"
							>
								Setup Rate Card
							</a>
						</div>
					</div>
				</div>
			</div>

			<!-- Ringkasan Status Real-Time -->
			<div class="card-surface p-5 lg:col-span-7">
				<div class="flex items-center justify-between gap-2">
					<h2 class="text-sm font-bold text-[#0F172A]">Ringkasan Status Real-Time</h2>
					<span class="text-[11px] text-slate-400">Status proyek &amp; approval live</span>
				</div>

				<div class="mt-5 grid grid-cols-4 gap-2 sm:gap-4">
					{#each [
						{ label: 'Aman', count: `${summary.safe_projects} prj`, h: Math.min(92, Math.max(25, summary.safe_projects * 34)), active: false },
						{ label: 'Perlu ACC', count: `${summary.pending_projects} prj`, h: Math.min(92, Math.max(18, summary.pending_projects * 30)), active: false },
						{ label: 'Disetujui', count: `${summary.approved_cos} CO`, h: Math.min(92, Math.max(30, summary.approved_cos * 36)), active: true },
						{ label: 'Menunggu Klien', count: `${summary.waiting_client_cos} CO`, h: Math.min(92, Math.max(20, summary.waiting_client_cos * 30)), active: false }
					] as bar}
						<div class="flex flex-col items-center">
							<span class="mb-2 font-mono text-[10px] font-bold text-[#0F172A] sm:text-[11px]">{bar.count}</span>
							<div class="relative flex h-24 w-full max-w-[110px] items-end overflow-hidden rounded-2xl bg-[#E8EEF5]">
								<div
									class="w-full rounded-t-xl transition-all {bar.active ? 'bg-[#1D63ED]' : 'bg-[#8CB8FA]'}"
									style="height: {bar.h}%"
								></div>
							</div>
							<span
								class="mt-2 rounded-full px-1.5 py-0.5 text-center text-[10px] font-medium leading-tight sm:px-2.5 sm:text-[11px] {bar.active
									? 'bg-[#1D63ED] text-white'
									: 'text-slate-600'}"
							>
								{bar.label}
							</span>
						</div>
					{/each}
				</div>
			</div>
		</div>

		<!-- Search & Filter Bar -->
		<div class="mt-6 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
			<div class="relative w-full sm:max-w-xs">
				<input
					type="search"
					bind:value={search}
					placeholder="Cari proyek atau klien..."
					class="w-full rounded-full border border-[#E5E9F2] bg-white px-4 py-2 pr-10 text-xs outline-none focus:border-[#1D63ED]"
				/>
				<span class="pointer-events-none absolute inset-y-0 right-3 flex items-center text-[10px] font-semibold text-slate-400">
					⌘K
				</span>
			</div>

			<div class="flex flex-wrap items-center gap-2">
				<button
					type="button"
					onclick={() => (filter = 'all')}
					class="rounded-full px-3.5 py-1.5 text-xs font-semibold transition-colors {filter === 'all'
						? 'bg-[#1D63ED]/15 text-[#1D63ED] border border-[#1D63ED]/30'
						: 'bg-white text-slate-600 border border-[#E5E9F2] hover:bg-slate-50'}"
				>
					Semua ({summary.projects.length})
				</button>
				<button
					type="button"
					onclick={() => (filter = 'needs_approval')}
					class="rounded-full px-3.5 py-1.5 text-xs font-semibold transition-colors {filter === 'needs_approval'
						? 'bg-rose-50 text-rose-700 border border-rose-200'
						: 'bg-white text-slate-600 border border-[#E5E9F2] hover:bg-slate-50'}"
				>
					Menunggu Approval ({summary.pending_projects})
				</button>
				<button
					type="button"
					onclick={() => (filter = 'safe')}
					class="rounded-full px-3.5 py-1.5 text-xs font-semibold transition-colors {filter === 'safe'
						? 'bg-emerald-50 text-emerald-700 border border-emerald-200'
						: 'bg-white text-slate-600 border border-[#E5E9F2] hover:bg-slate-50'}"
				>
					Scope Terkunci ({summary.safe_projects})
				</button>
			</div>
		</div>

		<!-- Project Cards Grid -->
		{#if filteredProjects.length === 0}
			<div class="card-surface mt-5 p-10 text-center">
				<p class="text-sm font-bold text-[#0F172A]">Tidak ada proyek yang cocok</p>
				<p class="mt-1 text-xs text-slate-500">Ubah kata kunci pencarian atau buat proyek baru dengan agen extract_scope.</p>
				<a href="/projects/new" class="mt-4 inline-block rounded-full bg-[#1D63ED] px-5 py-2 text-xs font-semibold text-white">
					+ Proyek Baru
				</a>
			</div>
		{:else}
			<div class="mt-5 grid gap-5 md:grid-cols-2 xl:grid-cols-3">
				{#each filteredProjects as p}
					{@const quotaPct = p.revision_quota > 0 ? Math.min(100, (p.revisions_used / p.revision_quota) * 100) : 0}
					{@const isPending = p.dashboard_status === 'needs_approval'}
					{@const amount = isPending ? (p.pending_fee ?? 0) : (p.protected_revenue ?? 0)}
					{@const amountPct = p.contract_value > 0 ? Math.min(100, Math.max(8, (amount / p.contract_value) * 100)) : 20}
					<div class="card-surface flex flex-col p-5 transition-shadow hover:shadow-md">
						<div class="flex items-start justify-between gap-2">
							<div class="min-w-0">
								<h3 class="truncate text-sm font-bold text-[#0F172A]">{p.title}</h3>
								<p class="mt-0.5 text-[11px] text-slate-500">
									{p.client_name} · {modeLabel(p.pricing_mode, p.rate_rules)}
								</p>
							</div>
							<span
								class="shrink-0 rounded-full px-2.5 py-0.5 text-[10px] font-bold {isPending
									? 'bg-rose-50 text-rose-600'
									: 'bg-emerald-50 text-emerald-700'}"
							>
								{isPending ? 'Perlu Approval' : 'Scope Aman'}
							</span>
						</div>

						<!-- Quota bar -->
						<div class="mt-4">
							<div class="mb-1 flex items-end justify-between">
								<span class="text-[11px] font-medium text-slate-500">Kuota Revisi</span>
								<span class="font-mono text-sm font-extrabold text-[#0F172A] tabular-nums">
									{p.revisions_used} <span class="font-sans text-[11px] font-normal text-slate-500">dari {p.revision_quota}x</span>
								</span>
							</div>
							<div class="h-2.5 w-full overflow-hidden rounded-full bg-slate-100">
								<div class="h-full rounded-full bg-[#1D63ED]" style="width: {quotaPct}%"></div>
							</div>
							<div class="mt-1 flex justify-between font-mono text-[10px] text-slate-400">
								<span>0</span>
								<span>{p.revision_quota}x</span>
							</div>
						</div>

						<!-- Fee bar -->
						<div class="mt-3">
							<div class="mb-1 flex items-end justify-between">
								<span class="text-[11px] font-medium text-slate-500">
									{isPending ? 'Estimasi CO' : 'Tambahan Terjaga'}
								</span>
								<span class="font-mono text-sm font-extrabold text-[#0F172A] tabular-nums">
									{formatRupiahCompact(amount)}
									<span class="font-sans text-[11px] font-normal text-slate-500">
										{isPending ? 'pending' : 'disetujui'}
									</span>
								</span>
							</div>
							<div class="h-2.5 w-full overflow-hidden rounded-full bg-slate-100">
								<div class="h-full rounded-full bg-[#7DD3FC]" style="width: {amount > 0 ? amountPct : 0}%"></div>
							</div>
							<div class="mt-1 flex justify-between font-mono text-[10px] text-slate-400">
								<span>Rp0</span>
								<span>{formatRupiahCompact(p.contract_value)}</span>
							</div>
						</div>

						<div class="mt-auto flex items-end justify-between pt-4">
							<div>
								<p class="text-[10px] text-slate-400">Nilai Deal</p>
								<p class="font-mono text-sm font-extrabold text-[#0F172A] tabular-nums">{formatRupiah(p.contract_value)}</p>
							</div>
							<a
								href="/projects/{p.slug || p.id}"
								class="rounded-full bg-[#1D63ED] px-4 py-2 text-xs font-semibold text-white transition-colors hover:bg-[#1752C7]"
							>
								Buka Workspace
							</a>
						</div>
					</div>
				{/each}
			</div>
		{/if}

		<!-- Recent Change Orders Table -->
		<section class="card-surface mt-6 p-5">
			<div class="mb-4 flex items-center justify-between gap-2">
				<h2 class="text-sm font-bold text-[#0F172A]">Permintaan &amp; Approval Terbaru</h2>
				<a href="/notifications" class="rounded-full border border-[#E5E9F2] px-3 py-1 text-[11px] font-medium text-slate-600 hover:bg-slate-50">
					Lihat semua
				</a>
			</div>

			<!-- Desktop Table -->
			<div class="hidden overflow-x-auto md:block">
				<table class="w-full text-left text-xs">
					<thead>
						<tr class="border-b border-[#E5E9F2] text-[11px] font-medium text-slate-400">
							<th class="pb-3 pr-4">Dokumen</th>
							<th class="pb-3 pr-4">Proyek</th>
							<th class="pb-3 pr-4">Tanggal</th>
							<th class="pb-3 pr-4">Biaya Tambahan</th>
							<th class="pb-3 pr-4">Status</th>
							<th class="pb-3 text-right"></th>
						</tr>
					</thead>
					<tbody class="divide-y divide-slate-100">
						{#each summary.recent_change_orders.slice(0, 6) as co}
							{@const accepted = co.gate_decision === 'approved_to_bill' && co.client_status === 'accepted'}
							{@const pending = co.gate_decision === 'pending'}
							{@const proj = summary.projects.find((x) => x.id === co.project_id)}
							<tr>
								<td class="py-3.5 pr-4 font-mono font-bold text-[#0F172A]">{co.document_number}</td>
								<td class="py-3.5 pr-4 text-slate-700">{co.project_title}</td>
								<td class="py-3.5 pr-4 text-slate-500">{formatDateShort(co.created_at)}</td>
								<td class="py-3.5 pr-4 font-mono font-bold text-[#0F172A] tabular-nums">{formatRupiah(co.additional_fee)}</td>
								<td class="py-3.5 pr-4">
									<span
										class="inline-flex items-center rounded-full px-3 py-1 text-[11px] font-semibold {accepted
											? 'bg-emerald-50 text-emerald-700'
											: pending
												? 'bg-amber-50 text-amber-700'
												: 'bg-blue-50 text-[#1D63ED]'}"
									>
										{accepted ? '✓ Disetujui' : pending ? 'Menunggu ACC' : 'Menunggu Klien'}
									</span>
								</td>
								<td class="py-3.5 text-right">
									<a
										href="/projects/{proj?.slug || co.project_id}"
										class="inline-flex h-7 w-7 items-center justify-center rounded-full bg-[#1D63ED] text-xs text-white hover:bg-[#1752C7]"
										aria-label="Buka workspace"
									>
										→
									</a>
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>

			<!-- Mobile Card List -->
			<div class="space-y-3 md:hidden">
				{#each summary.recent_change_orders.slice(0, 6) as co}
					{@const accepted = co.gate_decision === 'approved_to_bill' && co.client_status === 'accepted'}
					{@const pending = co.gate_decision === 'pending'}
					{@const proj = summary.projects.find((x) => x.id === co.project_id)}
					<div class="rounded-2xl border border-[#E5E9F2] p-4">
						<p class="font-mono text-xs font-bold text-[#0F172A]">{co.document_number}</p>
						<p class="mt-0.5 text-xs text-slate-700">{co.project_title}</p>
						<p class="mt-1 text-[11px] text-slate-400">{formatDateShort(co.created_at)}</p>
						<p class="mt-1.5 font-mono text-sm font-bold text-[#0F172A]">{formatRupiah(co.additional_fee)}</p>
						<div class="mt-2.5 flex items-center justify-between">
							<span
								class="inline-flex items-center rounded-full px-3 py-1 text-[11px] font-semibold {accepted
									? 'bg-emerald-50 text-emerald-700'
									: pending
										? 'bg-amber-50 text-amber-700'
										: 'bg-blue-50 text-[#1D63ED]'}"
							>
								{accepted ? '✓ Disetujui' : pending ? 'Menunggu ACC' : 'Menunggu Klien'}
							</span>
							<a
								href="/projects/{proj?.slug || co.project_id}"
								class="inline-flex h-8 w-8 items-center justify-center rounded-full bg-[#1D63ED] text-xs text-white"
								aria-label="Buka workspace"
							>
								→
							</a>
						</div>
					</div>
				{/each}
			</div>
		</section>
	{/if}
</AppShell>
