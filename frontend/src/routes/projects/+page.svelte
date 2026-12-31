<script lang="ts">
	import { onMount } from "svelte";
	import AppShell from "#lib/components/AppShell.svelte";
	import Icon from "#lib/components/Icon.svelte";
	import { api } from "#lib/api.ts";
	import {
		formatRupiah,
		formatRupiahCompact,
		formatDateShort,
	} from "#lib/format.ts";
	import { i18n, tr } from "#lib/i18n.svelte.ts";
	import type { ChangeOrder, DashboardSummary } from "#lib/types.ts";

	let summary = $state<DashboardSummary | null>(null);
	let loading = $state(true);
	let errorState = $state<{ en: string; id: string } | null>(null);
	const errorMsg = $derived(
		errorState ? tr(errorState.en, errorState.id) : "",
	);
	let search = $state("");
	let filter = $state<"all" | "needs_approval" | "safe">("all");

	onMount(async () => {
		await load();
	});

	async function load() {
		loading = true;
		errorState = null;
		try {
			summary = await api<DashboardSummary>("/api/dashboard");
		} catch (e) {
			errorState =
				e instanceof Error && e.message
					? { en: e.message, id: e.message }
					: {
							en: "Failed to load project data.",
							id: "Gagal memuat data proyek.",
						};
		} finally {
			loading = false;
		}
	}

	function fmtDate(iso: string): string {
		if (i18n.lang === "en") {
			const d = new Date(iso);
			if (!Number.isNaN(d.getTime())) {
				return new Intl.DateTimeFormat("en-US", {
					day: "numeric",
					month: "short",
					year: "numeric",
				}).format(d);
			}
		}
		return formatDateShort(iso);
	}

	const filteredProjects = $derived(
		(summary?.projects ?? []).filter((p) => {
			if (
				filter === "needs_approval" &&
				p.dashboard_status !== "needs_approval"
			)
				return false;
			if (filter === "safe" && p.dashboard_status !== "safe")
				return false;
			if (!search.trim()) return true;
			const q = search.toLowerCase();
			return (
				p.title.toLowerCase().includes(q) ||
				p.client_name.toLowerCase().includes(q) ||
				p.category.toLowerCase().includes(q)
			);
		}),
	);

	const pct = $derived(
		Math.min(100, Math.max(0, summary?.scope_utilization ?? 42.8)),
	);
	const ringRadius = 40;
	const ringCirc = 2 * Math.PI * ringRadius;
	const ringOffset = $derived(ringCirc - (pct / 100) * ringCirc);

	let searchEl = $state<HTMLInputElement | null>(null);

	function focusSearch(e: KeyboardEvent) {
		if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
			e.preventDefault();
			searchEl?.focus();
		}
	}

	const statusBars = $derived.by(() => {
		if (!summary) return [];
		const rows = [
			{
				id: "safe",
				label: tr("Safe", "Aman"),
				n: summary.safe_projects,
				unit: "prj",
				fill: "bg-[#93c5fd] dark:bg-brand-ink",
				pill: "",
			},
			{
				id: "pending",
				label: tr("Needs Review", "Perlu ACC"),
				n: summary.pending_projects,
				unit: "prj",
				fill: "bg-[#dce7fd] dark:bg-[#2a3f6e]",
				pill: "",
			},
			{
				id: "approved",
				label: tr("Approved", "Disetujui"),
				n: summary.approved_cos,
				unit: "CO",
				fill: "bg-brand",
				pill: "bg-brand-soft text-brand-hover",
			},
			{
				id: "waiting",
				label: tr("Awaiting Client", "Menunggu Klien"),
				n: summary.waiting_client_cos,
				unit: "CO",
				fill: "bg-[#dce7fd] dark:bg-[#2a3f6e]",
				pill: "bg-[#efeff1] dark:bg-mute-bg",
			},
		];
		const max = Math.max(3, ...rows.map((r) => r.n));
		return rows.map((r) => ({
			...r,
			h: r.n > 0 ? Math.max(12, (r.n / max) * 100) : 4,
		}));
	});

	const filterTabs = $derived(
		summary
			? [
					{
						id: "all",
						label: tr(
							`All (${summary.projects.length})`,
							`Semua (${summary.projects.length})`,
						),
					},
					{
						id: "needs_approval",
						label: tr(
							`Pending Approval (${summary.pending_projects})`,
							`Menunggu Approval (${summary.pending_projects})`,
						),
					},
					{
						id: "safe",
						label: tr(
							`Scope Locked (${summary.safe_projects})`,
							`Scope Terkunci (${summary.safe_projects})`,
						),
					},
				]
			: [],
	);

	const tableHeaders = $derived([
		{ id: "doc", label: tr("Document", "Dokumen") },
		{ id: "project", label: tr("Project", "Proyek") },
		{ id: "date", label: tr("Date", "Tanggal") },
		{ id: "fee", label: tr("Additional Fee", "Biaya Tambahan") },
		{ id: "status", label: tr("Status", "Status") },
	]);

	function coState(co: ChangeOrder): {
		label: string;
		tone: string;
		ok: boolean;
	} {
		if (co.gate_decision === "pending")
			return {
				label: tr("Pending Approval", "Menunggu ACC"),
				tone: "tone-warn",
				ok: false,
			};
		if (
			co.gate_decision === "approved_to_bill" &&
			co.client_status === "accepted"
		)
			return {
				label: tr("Approved", "Disetujui"),
				tone: "tone-go",
				ok: true,
			};
		return {
			label: tr("Awaiting Client", "Menunggu Klien"),
			tone: "tone-brand",
			ok: false,
		};
	}

	function modeLabel(
		mode: string,
		pRules?: { moderate_pct?: number; hourly_rate?: number },
	): string {
		if (mode === "complexity_flat") return "Flat Tier";
		if (mode === "effort_rate")
			return `${formatRupiahCompact(pRules?.hourly_rate ?? 75000)}/${tr("hr", "jam")}`;
		return `${tr("Weight", "Bobot")} ${pRules?.moderate_pct ?? 20}%`;
	}
</script>

<svelte:head>
	<title>{tr("Projects", "Daftar Proyek")} · Takar.in</title>
</svelte:head>

<svelte:window onkeydown={focusSearch} />

{#snippet meter(
	label: string,
	value: string,
	unit: string,
	pct: number,
	fill: string,
	min: string,
	max: string,
)}
	<div>
		<div class="flex items-end justify-between">
			<span class="pb-1 text-[13px]">{label}</span>
			<span class="flex items-baseline gap-1.5">
				<span class="num text-xl font-medium">{value}</span>
				<span class="text-[13px] text-muted">{unit}</span>
			</span>
		</div>
		<div class="mt-0.5 h-[22px] overflow-hidden rounded-lg bg-track">
			<div class="h-full rounded-lg {fill}" style="width:{pct}%"></div>
		</div>
		<div
			class="num mt-1 flex justify-between text-xs font-medium text-faint"
		>
			<span>{min}</span><span>{max}</span>
		</div>
	</div>
{/snippet}

{#snippet statusBadge(co: ChangeOrder)}
	{@const st = coState(co)}
	<span class="badge {st.tone}">
		{#if st.ok}<Icon
				name="check"
				class="h-3 w-3"
				stroke={2.6}
			/>{/if}{st.label}
	</span>
{/snippet}

<AppShell breadcrumb={tr("Dashboard / Projects", "Dashboard / Daftar Proyek")}>
	{#if loading}
		<div
			class="space-y-5"
			aria-busy="true"
			aria-label={tr("Loading dashboard", "Memuat dashboard")}
		>
			<div class="h-16 animate-pulse rounded-3xl bg-surface/80"></div>
			<div class="grid gap-5 lg:grid-cols-[372fr_500fr]">
				<div class="h-60 animate-pulse rounded-3xl bg-surface/80"></div>
				<div class="h-60 animate-pulse rounded-3xl bg-surface/80"></div>
			</div>
		</div>
	{:else if errorMsg}
		<div class="card flex flex-wrap items-center gap-4 p-6 text-sm">
			<p class="flex-1">
				<span class="font-medium text-bad">
					{tr(
						"Unable to load dashboard.",
						"Dashboard belum bisa dimuat.",
					)}
				</span>
				<span class="text-body">
					{tr(
						"Make sure the backend server is running, then try again.",
						"Pastikan server backend menyala, lalu coba lagi.",
					)} ({errorMsg})
				</span>
			</p>
			<button type="button" onclick={load} class="btn btn-primary">
				{tr("Try Again", "Coba Lagi")}
			</button>
		</div>
	{:else if summary}
		<div
			class="flex flex-col gap-4 xl:flex-row xl:items-start xl:justify-between"
		>
			<div>
				<h1 class="page-title">
					{tr("Active Projects &", "Proyek Aktif &")}
					<span class="text-brand">
						{tr("Scope Limits", "Batas Scope")}
					</span>
				</h1>
				<p class="mt-1 text-sm text-muted">
					{tr(
						"Track revision quotas, detect out-of-agreement requests, and review drafts at the Approval Gate.",
						"Pantau kuota revisi, deteksi permintaan di luar kesepakatan, dan tinjau draf di Approval Gate.",
					)}
				</p>
			</div>
			<dl class="flex shrink-0 flex-wrap gap-x-8 gap-y-3 xl:pt-1">
				<div class="flex flex-col-reverse">
					<dt class="text-xs text-muted">
						{tr("Active Projects", "Proyek Aktif")}
					</dt>
					<dd class="num text-[22px] leading-7 font-medium">
						{summary.active_projects}
						{tr("Projects", "Proyek")}
					</dd>
				</div>
				<div class="flex flex-col-reverse">
					<dt class="text-xs text-muted">
						{tr("Out-of-Scope Detected", "Out-of-Scope Terdeteksi")}
					</dt>
					<dd
						class="num text-[22px] leading-7 font-medium text-[#d97706] dark:text-warn"
					>
						{summary.out_of_scope_items}
						{tr("Items", "Item")}
					</dd>
				</div>
				<div class="flex flex-col-reverse">
					<dt class="text-xs text-muted">
						{tr(
							"Revenue Protected (Approved)",
							"Revenue Protected (Disetujui)",
						)}
					</dt>
					<dd
						class="num text-[22px] leading-7 font-medium text-[#10a693] dark:text-ok"
					>
						{formatRupiah(summary.revenue_protected)}
					</dd>
				</div>
			</dl>
		</div>

		<div class="mt-7 grid gap-3.5 lg:gap-5 xl:grid-cols-[372fr_500fr]">
			<section class="card flex flex-col p-6">
				<div class="flex items-center justify-between gap-2">
					<h2 class="card-title">
						{tr("Scope Capacity", "Kapasitas Scope")}
					</h2>
					<span class="badge tone-brand">
						{tr("Approval Gate Active", "Approval Gate Aktif")}
					</span>
				</div>
				<div
					class="flex flex-1 flex-col items-center gap-5 pt-5 sm:flex-row sm:pt-3"
				>
					<div class="relative h-[118px] w-[118px] shrink-0">
						<svg
							class="h-full w-full -rotate-90"
							viewBox="0 0 100 100"
							role="img"
							aria-label={tr(
								`Scope quota used ${pct.toFixed(1)} percent`,
								`Kuota scope terpakai ${pct.toFixed(1)} persen`,
							)}
						>
							<circle
								cx="50"
								cy="50"
								r={ringRadius}
								fill="none"
								class="stroke-track"
								stroke-width="12"
							/>
							<circle
								cx="50"
								cy="50"
								r={ringRadius}
								fill="none"
								class="stroke-brand dark:stroke-brand-ink"
								stroke-width="12"
								stroke-linecap="round"
								stroke-dasharray={ringCirc}
								stroke-dashoffset={ringOffset}
							/>
						</svg>
						<div
							class="absolute inset-0 flex flex-col items-center justify-center"
						>
							<span class="num text-lg leading-6">
								{pct.toFixed(1)}%
							</span>
							<span class="text-xs text-muted">
								{tr("progress", "progres")}
							</span>
						</div>
					</div>
					<div class="w-full">
						<p class="text-lg font-medium">
							{summary.active_projects}
							{tr("Running Projects", "Proyek Berjalan")}
						</p>
						<p class="mt-1.5 text-xs leading-snug text-muted">
							{summary.safe_projects}
							{tr(
								"projects safe within scope",
								"proyek aman dalam batas scope",
							)} · {summary.pending_projects}
							{tr(
								"projects need review at the Approval Gate.",
								"proyek butuh tinjauan di Approval Gate.",
							)}
						</p>
						<div class="mt-3.5 flex flex-wrap gap-2">
							<a
								href="/projects/new"
								class="btn btn-primary px-3.5 text-xs"
							>
								+ {tr("New Project", "Proyek Baru")}
							</a>
							<a
								href="/rate-cards"
								class="btn btn-outline px-3.5 text-xs"
							>
								{tr("Rate Card Setup", "Setup Rate Card")}
							</a>
						</div>
					</div>
				</div>
			</section>

			<section class="card p-6">
				<div
					class="flex flex-col justify-between gap-1 sm:flex-row sm:items-center"
				>
					<h2 class="card-title">
						{tr(
							"Real-Time Status Summary",
							"Ringkasan Status Real-Time",
						)}
					</h2>
					<span class="text-[13px] text-muted">
						{tr(
							"Live project & approval status",
							"Status proyek & approval live",
						)}
					</span>
				</div>
				<div class="mt-4 grid grid-cols-4 gap-3">
					{#each statusBars as bar (bar.id)}
						<div class="flex flex-col items-center">
							<span class="num text-xs">{bar.n} {bar.unit}</span>
							<div
								class="mt-1.5 flex h-[110px] w-full items-end overflow-hidden rounded-[10px] bg-track"
							>
								<div
									class="w-full rounded-[10px] {bar.fill}"
									style="height:{bar.h}%"
								></div>
							</div>
							<span
								class="mt-1.5 rounded-full px-2 py-0.5 text-center text-[11px] leading-4 text-body sm:text-[13px] {bar.pill}"
							>
								{bar.label}
							</span>
						</div>
					{/each}
				</div>
			</section>
		</div>

		<div
			class="mt-7 flex flex-col gap-3 md:flex-row md:items-center md:justify-between"
		>
			<div class="relative w-full md:max-w-[340px]">
				<input
					type="search"
					bind:this={searchEl}
					bind:value={search}
					placeholder={tr(
						"Search project or client...",
						"Cari proyek atau klien...",
					)}
					aria-label={tr(
						"Search project or client",
						"Cari proyek atau klien",
					)}
					class="field rounded-full bg-surface py-2.5 pr-14 pl-4"
				/>
				<kbd
					class="num pointer-events-none absolute top-1/2 right-3.5 -translate-y-1/2 rounded-full bg-track px-2 py-0.5 text-[11px] text-body"
				>
					⌘K
				</kbd>
			</div>
			<div class="flex flex-wrap gap-2">
				{#each filterTabs as f (f.id)}
					<button
						type="button"
						aria-pressed={filter === f.id}
						onclick={() => (filter = f.id as typeof filter)}
						class="btn px-4 {filter === f.id
							? 'bg-accent text-ink'
							: 'btn-quiet'}"
					>
						{f.label}
					</button>
				{/each}
			</div>
		</div>

		{#if filteredProjects.length === 0}
			<div class="card mt-7 p-10 text-center">
				<p class="card-title">
					{tr(
						"No matching projects found",
						"Tidak ada proyek yang cocok",
					)}
				</p>
				<p class="mt-1 text-sm text-muted">
					{tr(
						"Change your search keywords or create a new project.",
						"Ubah kata kunci pencarian atau buat proyek baru.",
					)}
				</p>
				<a href="/projects/new" class="btn btn-primary mt-4">
					+ {tr("New Project", "Proyek Baru")}
				</a>
			</div>
		{:else}
			<div
				class="mt-7 grid gap-3.5 md:grid-cols-2 lg:gap-5 xl:grid-cols-3"
			>
				{#each filteredProjects as p (p.id)}
					{@const quotaPct =
						p.revision_quota > 0
							? Math.min(
									100,
									(p.revisions_used / p.revision_quota) * 100,
								)
							: 0}
					{@const isPending = p.dashboard_status === "needs_approval"}
					{@const amount = isPending
						? (p.pending_fee ?? 0)
						: (p.protected_revenue ?? 0)}
					{@const amountPct =
						p.contract_value > 0
							? Math.min(
									100,
									Math.max(
										8,
										(amount / p.contract_value) * 100,
									),
								)
							: 20}
					<article
						class="card flex flex-col p-6 transition-shadow hover:shadow-soft"
					>
						<h3 class="truncate text-lg leading-6 font-medium">
							{p.title}
						</h3>
						<div class="mt-1 mb-1 flex items-center gap-2.5">
							<p class="truncate text-[13px] text-muted">
								{p.client_name.replace(" (Fiktif)", "")} · {modeLabel(
									p.pricing_mode,
									p.rate_rules,
								)}
							</p>
							<span
								class="badge tag {isPending
									? 'tone-bad'
									: 'tone-ok'}"
							>
								{isPending
									? tr("Needs Approval", "Perlu Approval")
									: tr("Scope Safe", "Scope Aman")}
							</span>
						</div>
						{@render meter(
							tr("Revision Quota", "Kuota Revisi"),
							String(p.revisions_used),
							`${tr("of", "dari")} ${p.revision_quota}x`,
							quotaPct > 0 ? quotaPct : 4,
							quotaPct > 0 ? "bg-brand" : "bg-[#dce7fd] dark:bg-[#24375f]",
							"0",
							`${p.revision_quota}x`,
						)}
						{@render meter(
							isPending
								? tr("Estimated CO", "Estimasi CO")
								: tr("Protected Add-On", "Tambahan Terjaga"),
							formatRupiahCompact(amount),
							isPending ? "pending" : tr("approved", "disetujui"),
							amount > 0 ? amountPct : 0,
							"bg-accent",
							"Rp0",
							formatRupiahCompact(p.contract_value),
						)}
						<div
							class="mt-auto flex items-end justify-between gap-2 pt-2"
						>
							<div>
								<p class="text-[13px] text-muted">
									{tr("Deal Value", "Nilai Deal")}
								</p>
								<p class="num text-base leading-5">
									{formatRupiah(p.contract_value)}
								</p>
							</div>
							<a
								href="/projects/{p.slug || p.id}"
								class="btn btn-primary px-4"
							>
								{tr("Open Workspace", "Buka Workspace")}
							</a>
						</div>
					</article>
				{/each}
			</div>
		{/if}

		<section class="card mt-7 p-6">
			<div class="flex items-center justify-between gap-4">
				<h2 class="card-title">
					{tr(
						"Recent Requests & Approvals",
						"Permintaan & Approval Terbaru",
					)}
				</h2>
				<a href="/notifications" class="btn btn-quiet shrink-0 py-1.5">
					{tr("View all", "Lihat semua")}
				</a>
			</div>

			<table class="mt-4 hidden w-full text-left text-[13px] md:table">
				<thead>
					<tr class="text-faint">
						{#each tableHeaders as h (h.id)}
							<th scope="col" class="py-2 pr-4 font-normal">
								{h.label}
							</th>
						{/each}
						<th scope="col">
							<span class="sr-only">{tr("Open", "Buka")}</span>
						</th>
					</tr>
				</thead>
				<tbody class="divide-y divide-line">
					{#each summary.recent_change_orders.slice(0, 6) as co (co.id)}
						{@const proj = summary.projects.find(
							(x) => x.id === co.project_id,
						)}
						<tr>
							<td class="num py-5 pr-4 text-sm">
								{co.document_number}
							</td>
							<td class="py-5 pr-4">{co.project_title}</td>
							<td class="py-5 pr-4 text-muted">
								{fmtDate(co.created_at)}
							</td>
							<td class="num py-5 pr-4 text-sm">
								{formatRupiah(co.additional_fee)}
							</td>
							<td class="py-5 pr-4">{@render statusBadge(co)}</td>
							<td class="py-5 text-right">
								<a
									href="/projects/{proj?.slug ||
										co.project_id}"
									aria-label="{tr(
										'Open workspace',
										'Buka workspace',
									)} {co.project_title}"
									class="btn btn-primary h-[34px] w-[34px] p-0"
								>
									<Icon
										name="arrow"
										class="h-3.5 w-3.5"
										stroke={2.2}
									/>
								</a>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>

			<ul class="mt-2 divide-y divide-line md:hidden">
				{#each summary.recent_change_orders.slice(0, 6) as co (co.id)}
					{@const proj = summary.projects.find(
						(x) => x.id === co.project_id,
					)}
					<li class="flex items-end justify-between gap-3 py-5">
						<div class="space-y-1 text-[13px]">
							<p class="num text-sm">{co.document_number}</p>
							<p>{co.project_title}</p>
							<p class="text-muted">{fmtDate(co.created_at)}</p>
							<p class="num text-sm">
								{formatRupiah(co.additional_fee)}
							</p>
							{@render statusBadge(co)}
						</div>
						<a
							href="/projects/{proj?.slug || co.project_id}"
							aria-label="{tr(
								'Open workspace',
								'Buka workspace',
							)} {co.project_title}"
							class="btn btn-primary h-10 w-10 shrink-0 p-0"
						>
							<Icon name="arrow" class="h-4 w-4" stroke={2.2} />
						</a>
					</li>
				{/each}
			</ul>
		</section>
	{/if}
</AppShell>
