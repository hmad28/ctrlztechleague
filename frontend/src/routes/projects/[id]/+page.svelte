<script lang="ts">
	import { page } from '$app/state';
	import AppShell from '#lib/components/AppShell.svelte';
	import { api, apiUrl } from '#lib/api.ts';
	import {
		buildDraftMessage,
		formatDateDayMonth,
		formatRupiah,
		tierLabel
	} from '#lib/format.ts';
	import type {
		AgentTrace,
		ChangeOrder,
		ClientMessage,
		ProjectDetail,
		Reminder
	} from '#lib/types.ts';

	const projectId = $derived(page.params.id);

	let detail = $state<ProjectDetail | null>(null);
	let loading = $state(true);
	let errorMsg = $state('');

	// Mobile tab state (PDF Page 16)
	let mobileTab = $state<'chat' | 'trace' | 'approval'>('chat');

	// Chat input & simulations
	let chatInput = $state('');
	let analyzing = $state(false);
	let showSimPresets = $state(false);
	let expandedTraceId = $state<number | null>(null);
	let showScopeFull = $state(false);

	// Approval Gate editor state
	let activeCOId = $state<number | null>(null);
	let editFee = $state(0);
	let editDeadline = $state('');
	let editTone = $state<'warm' | 'neutral' | 'firm'>('warm');
	let editDraft = $state('');
	let deciding = $state(false);
	let copiedToken = $state(false);
	let actionToast = $state('');

	// Project Settings Drawer
	let showSettings = $state(false);
	let stTitle = $state('');
	let stClient = $state('');
	let stWA = $state('');
	let stValue = $state(0);
	let stQuota = $state(2);
	let stDeadline = $state('');
	let savingSettings = $state(false);

	$effect(() => {
		const id = projectId;
		if (id) loadProject(id);
	});

	async function loadProject(id: string) {
		loading = true;
		errorMsg = '';
		try {
			const res = await api<ProjectDetail>(`/api/projects/${id}`);
			detail = res;
			syncEditorFromCOs(res.change_orders);
			syncSettingsForm(res);
		} catch (e) {
			errorMsg = e instanceof Error ? e.message : 'Gagal memuat workspace proyek.';
		} finally {
			loading = false;
		}
	}

	function syncSettingsForm(res: ProjectDetail) {
		stTitle = res.project.title;
		stClient = res.project.client_name;
		stWA = res.project.client_whatsapp;
		stValue = res.project.contract_value;
		stQuota = res.project.revision_quota;
		stDeadline = res.project.initial_deadline;
	}

	function syncEditorFromCOs(cos: ChangeOrder[]) {
		const pending = cos.find((c) => c.gate_decision === 'pending');
		const pick = pending ?? cos[0];
		if (!pick) {
			activeCOId = null;
			return;
		}
		activeCOId = pick.id;
		editFee = pick.additional_fee;
		editDeadline = pick.proposed_deadline;
		editTone = pick.tone || 'warm';
		editDraft = pick.drafted_message;
	}

	const pendingCO = $derived(
		detail?.change_orders.find((c) => c.id === activeCOId && c.gate_decision === 'pending') ??
			detail?.change_orders.find((c) => c.gate_decision === 'pending') ??
			null
	);

	const latestApprovedCO = $derived(
		detail?.change_orders.find((c) => c.gate_decision === 'approved_to_bill') ?? null
	);

	const simPresets = $derived.by(() => {
		const cat = (detail?.project.category || '').toLowerCase();
		if (cat.includes('web')) {
			return [
				{ label: 'In-Scope · Ganti Warna', text: 'Bisa ganti warna tombol utama jadi biru tua sedikit?' },
				{ label: 'Abu-abu · Ganti Konsep', text: 'Kayaknya konsep layoutnya agak beda dari bayangan, bisa geser gaya?' },
				{ label: 'Out-of-Scope · Halaman Admin', text: 'Mas, sekalian tambah halaman admin dan sistem login ya.' }
			];
		}
		if (cat.includes('desain')) {
			return [
				{ label: 'In-Scope · Typo Teks', text: 'Ada typo di slide 2, tolong diperbaiki ya.' },
				{ label: 'Abu-abu · Geser Konsep', text: 'Mungkin warna dan mood-nya bisa diganti biar lebih berani?' },
				{ label: 'Out-of-Scope · Ubah Total', text: 'Klien minta ubah konsep total & tambah file cetak spanduk besar.' }
			];
		}
		return [
			{ label: 'In-Scope · Revisi Warna', text: 'Tolong warna logo di intro dibuat lebih cerah ya.' },
			{ label: 'Abu-abu · Ganti Nuansa', text: 'Nuansa musiknya kurang sreg, mungkin perlu ganti arah editing?' },
			{ label: 'Out-of-Scope · Reels + 2 Scene', text: 'Sekalian tambah versi Reels + 2 scene baru, deadline tetap.' }
		];
	});

	async function sendMessage(text: string, channel: 'web_demo' | 'wa_paste' = 'wa_paste') {
		if (!detail || !text.trim()) return;
		analyzing = true;
		showSimPresets = false;
		actionToast = '';
		try {
			const res = await api<{
				message: ClientMessage;
				traces: AgentTrace[];
				change_order: ChangeOrder | null;
			}>(`/api/projects/${detail.project.slug || detail.project.id}/messages`, {
				method: 'POST',
				body: JSON.stringify({ content: text.trim(), channel })
			});
			detail.messages = [...detail.messages, res.message];
			detail.traces = [...detail.traces, ...res.traces];
			if (res.change_order) {
				detail.change_orders = [res.change_order, ...detail.change_orders];
				syncEditorFromCOs(detail.change_orders);
				actionToast = `Deteksi ${res.message.classification}: draf ${res.change_order.document_number} menunggu ACC kamu.`;
				mobileTab = 'approval';
			} else {
				if (detail.project.revisions_used < detail.project.revision_quota) {
					detail.project.revisions_used += 1;
				}
				actionToast = `Pesan diklasifikasikan IN_SCOPE. Kuota revisi: ${detail.project.revisions_used}/${detail.project.revision_quota}.`;
			}
			chatInput = '';
		} catch (e) {
			actionToast = e instanceof Error ? e.message : 'Gagal menganalisis pesan.';
		} finally {
			analyzing = false;
		}
	}

	async function rerunTrace() {
		if (!detail) return;
		const res = await api<{ trace: AgentTrace }>(
			`/api/projects/${detail.project.slug || detail.project.id}/rerun-trace`,
			{ method: 'POST' }
		);
		if (res.trace) {
			detail.traces = [...detail.traces, res.trace];
			actionToast = 'Trace agen diperbarui.';
		}
	}

	function selectTone(tone: 'warm' | 'neutral' | 'firm') {
		editTone = tone;
		if (!pendingCO || !detail) return;
		editDraft = buildDraftMessage(
			tone,
			detail.project.client_name,
			pendingCO.summary,
			editFee,
			editDeadline
		);
	}

	async function submitDecision(decision: 'approved_to_bill' | 'waived_goodwill' | 'clarify') {
		if (!pendingCO || !detail) return;
		deciding = true;
		actionToast = '';
		try {
			const res = await api<{ change_order: ChangeOrder; traces: AgentTrace[] }>(
				`/api/change-orders/${pendingCO.id}/decision`,
				{
					method: 'POST',
					body: JSON.stringify({
						decision,
						tone: editTone,
						additional_fee: Number(editFee),
						proposed_deadline: editDeadline,
						drafted_message: editDraft
					})
				}
			);
			detail.change_orders = detail.change_orders.map((c) =>
				c.id === res.change_order.id ? res.change_order : c
			);
			if (res.traces?.length) {
				detail.traces = [...detail.traces, ...res.traces];
			}
			if (decision === 'approved_to_bill') {
				actionToast = `✓ ${res.change_order.document_number} resmi dibuat! Link persetujuan, PDF, & pengingat H+1/H+3/H+7 siap.`;
			} else if (decision === 'waived_goodwill') {
				actionToast = `Dicatat sebagai bonus goodwill demi menjaga relasi klien.`;
			} else {
				actionToast = `Draf klarifikasi siap disalin ke WhatsApp klien.`;
			}
			syncEditorFromCOs(detail.change_orders);
		} catch (e) {
			actionToast = e instanceof Error ? e.message : 'Gagal memproses keputusan.';
		} finally {
			deciding = false;
		}
	}

	function remindersFor(co: ChangeOrder): Reminder[] {
		if (co.reminders && co.reminders.length > 0) return co.reminders;
		return [
			{ id: 0, change_order_id: co.id, label: 'H+1', scheduled_for: '2026-12-24', draft_message: 'Follow-up link persetujuan', status: 'scheduled' },
			{ id: 0, change_order_id: co.id, label: 'H+3', scheduled_for: '2026-12-26', draft_message: 'Pengingat deadline & DP 50%', status: 'scheduled' },
			{ id: 0, change_order_id: co.id, label: 'H+7', scheduled_for: '2026-12-30', draft_message: 'Konfirmasi final sebelum arsip', status: 'cancelled' }
		];
	}

	async function toggleReminder(rem: Reminder, coId: number) {
		if (!detail) return;
		const next = rem.status === 'cancelled' ? 'scheduled' : 'cancelled';
		const updated = await api<Reminder>(`/api/reminders/${rem.id}`, {
			method: 'PUT',
			body: JSON.stringify({ status: next })
		});
		detail.change_orders = detail.change_orders.map((c) => {
			if (c.id !== coId) return c;
			return {
				...c,
				reminders: (c.reminders ?? []).map((r) => (r.id === updated.id ? { ...r, status: updated.status } : r))
			};
		});
	}

	async function copyApprovalLink(token: string) {
		const url = `${window.location.origin}/approve/${token}`;
		try {
			await navigator.clipboard.writeText(url);
		} catch {
			// fallback
		}
		copiedToken = true;
		setTimeout(() => (copiedToken = false), 2000);
	}

	async function saveProjectSettings() {
		if (!detail) return;
		savingSettings = true;
		try {
			const updated = await api<ProjectDetail['project']>(`/api/projects/${detail.project.id}`, {
				method: 'PUT',
				body: JSON.stringify({
					title: stTitle,
					client_name: stClient,
					client_whatsapp: stWA,
					contract_value: Number(stValue),
					revision_quota: Number(stQuota),
					initial_deadline: stDeadline
				})
			});
			detail.project = updated;
			showSettings = false;
			actionToast = 'Pengaturan proyek berhasil disimpan.';
		} finally {
			savingSettings = false;
		}
	}

	function classBadge(cls: string | null): { text: string; style: string } {
		if (cls === 'OUT_OF_SCOPE') return { text: 'Out of Scope', style: 'bg-rose-50 text-rose-600' };
		if (cls === 'GRAY_AREA') return { text: 'Gray Area', style: 'bg-amber-50 text-amber-700' };
		return { text: 'In Scope', style: 'bg-emerald-50 text-emerald-700' };
	}

	function channelLabel(ch: string): string {
		if (ch === 'web_demo') return 'Web Demo';
		if (ch === 'wa_cloud_api') return 'WA Cloud API';
		return 'Tempel WA';
	}

	function traceSummary(tr: AgentTrace): { headline: string; meta: string } {
		const out = tr.output ?? {};
		if (tr.tool_name === 'classify_request') {
			const cls = String(out.classification ?? 'ANALISIS');
			const conf = out.confidence ? `${Math.round(Number(out.confidence) * 100)}%` : '';
			const clause = String(out.matched_clause ?? '');
			return {
				headline: `${cls}${clause ? ` (${clause})` : ''}`,
				meta: `classify_request${conf ? ` · ${conf}` : ''}`
			};
		}
		if (tr.tool_name === 'estimate_cost') {
			return {
				headline: String(out.summary ?? 'Estimasi tarif Rate Card'),
				meta: `estimate_cost · ~${out.estimated_hours ?? 4} jam`
			};
		}
		if (tr.tool_name === 'read_calendar') {
			return {
				headline: String(out.summary ?? 'Cek bentrok jadwal'),
				meta: `read_calendar · +${out.delay_days ?? 2} hari`
			};
		}
		if (tr.tool_name === 'approval_gate') {
			return {
				headline: String(out.status ?? out.summary ?? 'Tahan kirim hingga kamu Setuju'),
				meta: 'approval_gate'
			};
		}
		if (tr.tool_name === 'generate_change_order_pdf') {
			return {
				headline: 'PDF Change Order siap diunduh on-demand',
				meta: 'generate_change_order_pdf · maroto v2'
			};
		}
		if (tr.tool_name === 'create_approval_link') {
			return {
				headline: `Tautan publik ${String(out.public_url ?? '')}`,
				meta: 'create_approval_link'
			};
		}
		if (tr.tool_name === 'schedule_reminder') {
			return {
				headline: `${out.scheduled_count ?? 3} jadwal pengingat (H+1, H+3, H+7)`,
				meta: 'schedule_reminder'
			};
		}
		return {
			headline: String(out.summary ?? 'Ekstraksi scope selesai'),
			meta: tr.tool_name
		};
	}

	const delayDays = $derived.by(() => {
		if (!detail || !editDeadline) return 0;
		const a = new Date(detail.project.initial_deadline).getTime();
		const b = new Date(editDeadline).getTime();
		if (Number.isNaN(a) || Number.isNaN(b)) return 0;
		return Math.max(0, Math.round((b - a) / 86400000));
	});
</script>

<AppShell
	breadcrumb={detail
		? `Dashboard / Proyek Aktif / ${detail.project.title.split('(')[0].trim()}`
		: 'Dashboard / Workspace'}
>
	{#if loading}
		<div class="grid gap-4 lg:grid-cols-3">
			<div class="h-96 animate-pulse rounded-2xl bg-slate-200/70"></div>
			<div class="h-96 animate-pulse rounded-2xl bg-slate-200/70"></div>
			<div class="h-96 animate-pulse rounded-2xl bg-slate-200/70"></div>
		</div>
	{:else if errorMsg || !detail}
		<div class="card-surface p-8 text-center">
			<p class="text-sm font-bold text-rose-600">{errorMsg || 'Proyek tidak ditemukan'}</p>
			<a href="/projects" class="mt-4 inline-block rounded-full bg-[#1D63ED] px-5 py-2 text-xs font-semibold text-white">
				Kembali ke Daftar Proyek
			</a>
		</div>
	{:else}
		<!-- Workspace Header -->
		<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
			<div>
				<h1 class="text-2xl font-extrabold tracking-tight text-[#0F172A]">
					{detail.project.title}
				</h1>
				<p class="mt-0.5 text-xs text-slate-500">
					{detail.project.client_name} · {detail.project.category} · Deal {formatRupiah(detail.project.contract_value)} · Batas {detail.project.revision_quota}x revisi
				</p>
			</div>
			<button
				type="button"
				onclick={() => (showSettings = true)}
				class="w-fit rounded-full border border-[#E5E9F2] bg-white px-4 py-2 text-xs font-semibold text-slate-700 hover:border-[#1D63ED] hover:text-[#1D63ED]"
			>
				Pengaturan Proyek
			</button>
		</div>

		{#if actionToast}
			<div class="mt-4 flex items-center justify-between rounded-2xl border border-blue-200 bg-[#EFF6FF] px-4 py-2.5 text-xs font-medium text-[#1D63ED]">
				<span>{actionToast}</span>
				<button type="button" onclick={() => (actionToast = '')} class="font-bold">✕</button>
			</div>
		{/if}

		<!-- 3-Column Workspace (PDF Pages 15-16) -->
		<div class="pb-24 lg:pb-0">
		<div class="mt-5 grid gap-5 xl:grid-cols-[34fr_30fr_36fr]">
			<!-- COLUMN 1: Scope & Chat Monitor -->
			<section class="card-surface flex flex-col p-4 {mobileTab !== 'chat' ? 'hidden lg:flex' : 'flex'}">
				<div class="flex items-center justify-between">
					<div class="flex items-center gap-2">
						<h2 class="text-sm font-bold text-[#1D63ED]">Scope &amp; Chat</h2>
						<span class="rounded-full bg-sky-100 px-2 py-0.5 font-mono text-[10px] font-bold text-[#1D63ED]">
							{detail.messages.length + 1}
						</span>
					</div>
					<span class="text-slate-400">•••</span>
				</div>

				<div class="relative mt-3">
					<button
						type="button"
						onclick={() => (showSimPresets = !showSimPresets)}
						class="w-full rounded-xl bg-[#93D5FA]/60 py-2 text-xs font-semibold text-[#0F172A] transition-colors hover:bg-[#93D5FA]"
					>
						Simulasi Chat Klien
					</button>
					{#if showSimPresets}
						<div class="absolute left-0 right-0 top-10 z-20 rounded-2xl border border-[#E5E9F2] bg-white p-2 shadow-xl">
							{#each simPresets as sp}
								<button
									type="button"
									onclick={() => sendMessage(sp.text, 'web_demo')}
									class="block w-full rounded-xl px-3 py-2 text-left text-xs hover:bg-blue-50"
								>
									<p class="font-bold text-[#1D63ED]">{sp.label}</p>
									<p class="text-[11px] text-slate-600">{sp.text}</p>
								</button>
							{/each}
						</div>
					{/if}
				</div>

				<!-- Locked Scope Summary Card -->
				<div class="mt-3 rounded-2xl border border-[#E5E9F2] bg-[#F8FAFC] p-3.5">
					<button
						type="button"
						onclick={() => (showScopeFull = !showScopeFull)}
						class="w-full text-left"
					>
						<p class="text-xs font-medium text-slate-700">
							{detail.project.deliverables.join(', ')}, maks {detail.project.revision_quota}x revisi
						</p>
						<div class="mt-2.5 flex items-center justify-between border-t border-slate-200/70 pt-2">
							<span class="font-mono text-[11px] text-slate-500">
								{detail.project.revisions_used}/{detail.project.revision_quota} revisi · Rate Card {detail.project.rate_rules?.moderate_pct ?? 20}%
							</span>
							<span class="rounded-full bg-slate-100 px-2 py-0.5 text-[10px] font-semibold text-slate-600">
								Terkunci
							</span>
						</div>
					</button>
					{#if showScopeFull}
						<div class="mt-2.5 space-y-1 border-t border-slate-200 pt-2 text-[11px] text-slate-600">
							<p><strong>Exclusions:</strong> {detail.project.exclusions.join(', ') || '-'}</p>
							<p><strong>Deadline Awal:</strong> {formatDateDayMonth(detail.project.initial_deadline)}</p>
						</div>
					{/if}
				</div>

				<!-- Chat Stream -->
				<div class="mt-3 flex-1 space-y-3 overflow-y-auto max-h-[340px] pr-0.5">
					{#each detail.messages as msg}
						{@const badge = classBadge(msg.classification)}
						<div class="rounded-2xl border border-[#E5E9F2] bg-white p-3.5">
							<p class="text-xs font-medium leading-relaxed text-[#0F172A]">"{msg.content}"</p>
							<div class="mt-2.5 flex items-center justify-between gap-2">
								<span class="truncate text-[10px] text-slate-500">
									{detail.project.client_name.replace(' (Fiktif)', '')} · {channelLabel(msg.channel)}
								</span>
								<span class="shrink-0 rounded-full px-2.5 py-0.5 text-[10px] font-bold {badge.style}">
									{badge.text}
								</span>
							</div>
						</div>
					{/each}
				</div>

				<!-- Bottom Input -->
				<form
					class="mt-4 flex items-center gap-2 border-t border-slate-100 pt-3"
					onsubmit={(e) => {
						e.preventDefault();
						sendMessage(chatInput, 'wa_paste');
					}}
				>
					<input
						type="text"
						bind:value={chatInput}
						placeholder="Tempel chat WA klien..."
						class="min-w-0 flex-1 rounded-full border border-[#E5E9F2] bg-slate-50 px-3.5 py-2 text-xs outline-none focus:border-[#1D63ED] focus:bg-white"
					/>
					<button
						type="submit"
						disabled={analyzing || !chatInput.trim()}
						class="shrink-0 rounded-full bg-[#1D63ED] px-4 py-2 text-xs font-semibold text-white transition-colors hover:bg-[#1752C7] disabled:opacity-60"
					>
						{analyzing ? '...' : 'Analisis'}
					</button>
				</form>
			</section>

			<!-- COLUMN 2: Agent Trace -->
			<section class="card-surface flex flex-col p-4 {mobileTab !== 'trace' ? 'hidden lg:flex' : 'flex'}">
				<div class="flex items-center justify-between">
					<div class="flex items-center gap-2">
						<h2 class="text-sm font-bold text-[#1D63ED]">Agent Trace</h2>
						<span class="rounded-full bg-sky-100 px-2 py-0.5 font-mono text-[10px] font-bold text-[#1D63ED]">
							{detail.traces.length}
						</span>
					</div>
					<span class="text-slate-400">•••</span>
				</div>

				<button
					type="button"
					onclick={rerunTrace}
					class="mt-3 w-full rounded-xl bg-[#93D5FA]/60 py-2 text-xs font-semibold text-[#0F172A] transition-colors hover:bg-[#93D5FA]"
				>
					Jalankan Ulang Trace
				</button>

				<div class="mt-3 flex-1 space-y-3 overflow-y-auto max-h-[450px] pr-0.5">
					{#each detail.traces.slice(-8) as tr}
						{@const info = traceSummary(tr)}
						{@const waiting = tr.status === 'waiting_approval'}
						<div class="rounded-2xl border border-[#E5E9F2] bg-white p-3.5">
							<button
								type="button"
								onclick={() => (expandedTraceId = expandedTraceId === tr.id ? null : tr.id)}
								class="w-full text-left"
							>
								<p class="text-xs font-semibold text-[#0F172A]">{info.headline}</p>
								<div class="my-2 h-1 w-full rounded-full bg-slate-100">
									<div
										class="h-full rounded-full {waiting ? 'w-3/4 bg-amber-500' : 'w-full bg-emerald-500'}"
									></div>
								</div>
								<div class="flex items-center justify-between gap-2">
									<code class="truncate font-mono text-[10px] text-slate-500">{info.meta}</code>
									<span
										class="shrink-0 rounded-full px-2.5 py-0.5 text-[10px] font-bold {waiting
											? 'bg-rose-50 text-rose-600'
											: 'bg-slate-100 text-slate-600'}"
									>
										{waiting ? 'Menunggu ACC' : 'Selesai'}
									</span>
								</div>
							</button>
							{#if expandedTraceId === tr.id}
								<div class="mt-3 space-y-2 rounded-xl bg-slate-50 p-2.5 font-mono text-[10px] text-slate-600">
									<p class="font-bold text-slate-800">Input ({tr.duration_ms}ms):</p>
									<pre class="overflow-x-auto whitespace-pre-wrap">{JSON.stringify(tr.input, null, 2)}</pre>
									<p class="font-bold text-slate-800">Output:</p>
									<pre class="overflow-x-auto whitespace-pre-wrap">{JSON.stringify(tr.output, null, 2)}</pre>
								</div>
							{/if}
						</div>
					{/each}
				</div>
			</section>

			<!-- COLUMN 3: Approval Gate -->
			<section class="card-surface flex flex-col p-4 {mobileTab !== 'approval' ? 'hidden lg:flex' : 'flex'}">
				<div class="flex items-center justify-between">
					<div class="flex items-center gap-2">
						<h2 class="text-sm font-bold text-[#1D63ED]">Approval Gate</h2>
						<span class="rounded-full bg-sky-100 px-2 py-0.5 font-mono text-[10px] font-bold text-[#1D63ED]">
							{pendingCO ? 1 : 0}
						</span>
					</div>
					<span class="text-slate-400">•••</span>
				</div>

				{#if pendingCO}
					<div class="mt-3 rounded-xl bg-rose-50 py-2 text-center text-[11px] font-bold text-rose-600">
						Sebelum Setuju · Belum terkirim
					</div>

					<div class="mt-4 space-y-2.5 text-xs">
						<div class="flex items-center justify-between">
							<span class="text-slate-500">Bobot Pekerjaan</span>
							<span class="font-bold text-[#0F172A]">
								{tierLabel(pendingCO.complexity_tier)} ({detail.project.rate_rules?.moderate_pct ?? 20}%)
							</span>
						</div>
						<div class="flex items-center justify-between gap-2">
							<span class="text-slate-500">Estimasi Biaya Tambahan</span>
							<input
								type="number"
								min="0"
								step="50000"
								bind:value={editFee}
								aria-label="Biaya tambahan"
								class="w-32 rounded-lg border border-transparent bg-transparent text-right font-mono text-sm font-extrabold text-[#1D63ED] outline-none focus:border-[#1D63ED] focus:bg-blue-50/40"
							/>
						</div>
						<div class="flex items-center justify-between gap-2">
							<span class="text-slate-500">Usulan Deadline Baru</span>
							<div class="flex items-center gap-1.5">
								<input
									type="date"
									bind:value={editDeadline}
									aria-label="Usulan deadline baru"
									class="rounded-lg border border-transparent bg-transparent text-right font-mono text-xs font-bold text-[#0F172A] outline-none focus:border-[#1D63ED]"
								/>
								{#if delayDays > 0}
									<span class="font-mono text-[11px] font-bold text-slate-600">(+{delayDays} hr)</span>
								{/if}
							</div>
						</div>
					</div>

					<!-- Tone Picker -->
					<div class="mt-5">
						<p class="mb-2 text-[11px] font-semibold text-slate-700">Pilih Nada Pesan</p>
						<div class="grid grid-cols-3 gap-1.5">
							{#each [
								{ id: 'warm', label: 'Sopan & Hangat' },
								{ id: 'neutral', label: 'Profesional' },
								{ id: 'firm', label: 'Tegas' }
							] as t}
								<button
									type="button"
									onclick={() => selectTone(t.id as 'warm' | 'neutral' | 'firm')}
									class="rounded-xl px-2 py-2 text-[11px] font-semibold transition-colors {editTone === t.id
										? 'bg-[#93D5FA]/80 text-[#0F172A]'
										: 'border border-[#E5E9F2] bg-white text-slate-600 hover:bg-slate-50'}"
								>
									{t.label}
								</button>
							{/each}
						</div>
					</div>

					<textarea
						rows="4"
						bind:value={editDraft}
						class="mt-3 w-full rounded-2xl border border-[#E5E9F2] bg-[#F8FAFC] p-3 text-xs leading-relaxed text-slate-700 outline-none focus:border-[#1D63ED] focus:bg-white"
					></textarea>

					<button
						type="button"
						disabled={deciding}
						onclick={() => submitDecision('approved_to_bill')}
						class="mt-4 w-full rounded-full bg-[#1D63ED] py-2.5 text-xs font-bold text-white shadow-sm transition-colors hover:bg-[#1752C7] disabled:opacity-60"
					>
						{deciding ? 'Memproses...' : 'Setujui & Buat Change Order'}
					</button>

					<div class="mt-2 grid grid-cols-2 gap-2">
						<button
							type="button"
							disabled={deciding}
							onclick={() => submitDecision('waived_goodwill')}
							class="rounded-full border border-[#E5E9F2] bg-white py-2 text-[11px] font-semibold text-slate-700 hover:bg-slate-50"
						>
							Gratiskan Demi Relasi
						</button>
						<button
							type="button"
							disabled={deciding}
							onclick={() => submitDecision('clarify')}
							class="rounded-full border border-[#E5E9F2] bg-white py-2 text-[11px] font-semibold text-slate-700 hover:bg-slate-50"
						>
							Minta Klarifikasi
						</button>
					</div>
				{:else}
					<div class="mt-4 flex flex-1 flex-col items-center justify-center rounded-2xl border border-dashed border-emerald-200 bg-emerald-50/50 p-6 text-center">
						<span class="flex h-10 w-10 items-center justify-center rounded-full bg-emerald-100 text-lg text-emerald-700">✓</span>
						<p class="mt-3 text-xs font-bold text-[#0F172A]">Semua permintaan sudah ditinjau</p>
						<p class="mt-1 text-[11px] text-slate-500">
							Kirim atau tempel chat klien di kolom kiri untuk menguji deteksi scope creep berikutnya.
						</p>
					</div>
				{/if}
			</section>
		</div>

		<!-- BOTTOM OUTPUT STATE: Setelah Klik Setuju (PDF Pages 15-16) -->
		{#if latestApprovedCO || pendingCO}
			{@const outCO = latestApprovedCO ?? pendingCO!}
			<section class="card-surface mt-5 p-5">
				<div class="flex flex-wrap items-center justify-between gap-2 rounded-xl bg-emerald-50 px-4 py-2 text-[11px] font-bold text-emerald-700">
					<span>State: Setelah Klik Setuju</span>
					<span class="rounded-full bg-white px-2.5 py-0.5 text-[10px]">
						{latestApprovedCO ? 'Aktif & Terbit' : 'Muncul Setelah ACC'}
					</span>
				</div>

				<div class="mt-4 flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
					<div class="flex flex-wrap items-center gap-2.5">
						<span class="font-mono text-sm font-extrabold text-[#0F172A]">{outCO.document_number}</span>
						<span class="text-xs text-slate-500">Change Order</span>
						<span
							class="rounded-full px-3 py-0.5 text-[11px] font-semibold {outCO.client_status === 'accepted'
								? 'bg-emerald-50 text-emerald-700'
								: outCO.client_status === 'declined'
									? 'bg-rose-50 text-rose-600'
									: 'bg-amber-50 text-amber-700'}"
						>
							{outCO.client_status === 'accepted'
								? '✓ Disetujui Klien'
								: outCO.client_status === 'declined'
									? 'Perlu Diskusi'
									: 'Menunggu Klien'}
						</span>
					</div>

					<div class="flex flex-wrap items-center gap-2">
						<div class="flex min-w-0 max-w-full items-center gap-2 rounded-full border border-[#E5E9F2] bg-slate-50 px-3 py-1.5 font-mono text-[11px]">
							<a href="/approve/{outCO.approval_token}" class="truncate text-slate-700 hover:text-[#1D63ED]">
								/approve/{outCO.approval_token}
							</a>
							<button
								type="button"
								onclick={() => copyApprovalLink(outCO.approval_token)}
								class="shrink-0 font-sans font-bold text-[#1D63ED]"
							>
								{copiedToken ? 'Disalin!' : 'Salin'}
							</button>
						</div>
						<a
							href={apiUrl(`/api/change-orders/${outCO.id}/pdf`)}
							target="_blank"
							rel="noreferrer"
							class="rounded-full border border-[#1D63ED]/40 px-4 py-1.5 text-xs font-semibold text-[#1D63ED] hover:bg-blue-50"
						>
							Unduh PDF
						</a>
						<a
							href={outCO.whatsapp_url || `https://wa.me/${detail.project.client_whatsapp}`}
							target="_blank"
							rel="noreferrer"
							class="rounded-full bg-[#1D63ED] px-4 py-1.5 text-xs font-semibold text-white hover:bg-[#1752C7]"
						>
							Kirim WhatsApp
						</a>
					</div>
				</div>

				<!-- Reminder Schedule H+1 / H+3 / H+7 -->
				<div class="mt-4 grid gap-3 md:grid-cols-3">
					{#each remindersFor(outCO) as rem}
						<div class="rounded-2xl border border-[#E5E9F2] bg-[#F8FAFC] p-3.5">
							<div class="flex items-center justify-between gap-2">
								<span class="font-mono text-xs font-bold text-[#0F172A]">
									{rem.label} · {formatDateDayMonth(rem.scheduled_for)}
								</span>
								<button
									type="button"
									onclick={() => rem.id > 0 && toggleReminder(rem, outCO.id)}
									class="rounded-full px-2.5 py-0.5 text-[10px] font-bold {rem.status === 'cancelled'
										? 'bg-slate-200 text-slate-600'
										: rem.status === 'sent_approved'
											? 'bg-emerald-100 text-emerald-700'
											: 'bg-blue-50 text-[#1D63ED]'}"
								>
									{rem.status === 'cancelled' ? 'Opsional' : rem.status === 'sent_approved' ? 'Terkirim' : 'Terjadwal'}
								</button>
							</div>
							<p class="mt-1.5 text-[11px] text-slate-600">{rem.draft_message}</p>
						</div>
					{/each}
				</div>
			</section>
		{/if}
		</div>

		<!-- Mobile Bottom Tab Bar (PDF Page 16) -->
		<nav class="fixed inset-x-0 bottom-0 z-40 border-t border-[#E5E9F2] bg-white/95 px-3 pt-2 pb-[max(0.5rem,env(safe-area-inset-bottom))] backdrop-blur-md lg:hidden">
			<div class="grid grid-cols-3 gap-2">
				<button
					type="button"
					onclick={() => (mobileTab = 'chat')}
					class="rounded-full py-2 text-[11px] font-bold transition-colors {mobileTab === 'chat'
						? 'bg-[#1D63ED]/15 text-[#1D63ED]'
						: 'text-slate-600'}"
				>
					1. Chat ({detail.messages.length + 1})
				</button>
				<button
					type="button"
					onclick={() => (mobileTab = 'trace')}
					class="rounded-full py-2 text-[11px] font-bold transition-colors {mobileTab === 'trace'
						? 'bg-[#1D63ED]/15 text-[#1D63ED]'
						: 'text-slate-600'}"
				>
					2. Trace ({detail.traces.length})
				</button>
				<button
					type="button"
					onclick={() => (mobileTab = 'approval')}
					class="rounded-full py-2 text-[11px] font-bold transition-colors {mobileTab === 'approval'
						? 'bg-[#1D63ED]/15 text-[#1D63ED]'
						: 'text-slate-600'}"
				>
					3. Approval ({pendingCO ? 1 : 0})
				</button>
			</div>
		</nav>

		<!-- Project Settings Drawer -->
		{#if showSettings}
			<div class="fixed inset-0 z-50 flex justify-end">
				<button type="button" class="flex-1 bg-slate-900/40 backdrop-blur-[2px]" onclick={() => (showSettings = false)} aria-label="Tutup"></button>
				<div class="flex w-full max-w-md flex-col bg-white p-6 shadow-2xl">
					<div class="flex items-center justify-between">
						<h3 class="text-base font-extrabold text-[#0F172A]">Pengaturan Proyek</h3>
						<button type="button" onclick={() => (showSettings = false)} class="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100">✕</button>
					</div>
					<div class="mt-5 flex-1 space-y-4 overflow-y-auto">
						<div>
							<label for="stTitle" class="mb-1 block text-xs font-semibold text-slate-700">Nama Proyek</label>
							<input id="stTitle" type="text" bind:value={stTitle} class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2 text-xs" />
						</div>
						<div>
							<label for="stClient" class="mb-1 block text-xs font-semibold text-slate-700">Nama Klien</label>
							<input id="stClient" type="text" bind:value={stClient} class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2 text-xs" />
						</div>
						<div>
							<label for="stWA" class="mb-1 block text-xs font-semibold text-slate-700">WhatsApp Klien</label>
							<input id="stWA" type="text" bind:value={stWA} class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2 font-mono text-xs" />
						</div>
						<div class="grid grid-cols-2 gap-3">
							<div>
								<label for="stVal" class="mb-1 block text-xs font-semibold text-slate-700">Nilai Kontrak (Rp)</label>
								<input id="stVal" type="number" bind:value={stValue} class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2 font-mono text-xs" />
							</div>
							<div>
								<label for="stQuota" class="mb-1 block text-xs font-semibold text-slate-700">Kuota Revisi</label>
								<input id="stQuota" type="number" bind:value={stQuota} class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2 font-mono text-xs" />
							</div>
						</div>
						<div>
							<label for="stDl" class="mb-1 block text-xs font-semibold text-slate-700">Deadline Awal</label>
							<input id="stDl" type="date" bind:value={stDeadline} class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2 font-mono text-xs" />
						</div>
						<div class="rounded-xl bg-[#EFF6FF] p-3 text-[11px] text-slate-600">
							<p class="font-bold text-[#1D63ED]">Integrasi WhatsApp</p>
							<p class="mt-0.5">Mode Co-Pilot (`wa.me`) aktif &amp; aman tanpa risiko banned. Meta Cloud API webhook tersedia sebagai opsional di backend.</p>
						</div>
					</div>
					<div class="mt-4 flex justify-end gap-2 border-t border-[#E5E9F2] pt-4">
						<button type="button" onclick={() => (showSettings = false)} class="rounded-full border border-[#E5E9F2] px-4 py-2 text-xs font-semibold text-slate-600">Batal</button>
						<button type="button" onclick={saveProjectSettings} disabled={savingSettings} class="rounded-full bg-[#1D63ED] px-5 py-2 text-xs font-semibold text-white">
							{savingSettings ? 'Menyimpan...' : 'Simpan Perubahan'}
						</button>
					</div>
				</div>
			</div>
		{/if}
	{/if}
</AppShell>
