<script lang="ts">
	import { page } from '$app/state';
	import AppShell from '#lib/components/AppShell.svelte';
	import ErrorState from '#lib/components/ErrorState.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import { api, apiUpload, apiUrl, ApiError } from '#lib/api.ts';
	import {
		buildDraftMessage,
		formatDateDayMonth,
		formatRupiah,
		tierLabel
	} from '#lib/format.ts';
	import { session } from '#lib/session.svelte.ts';
	import type {
		AgentTrace,
		ChangeOrder,
		ClientMessage,
		MediaAsset,
		ProjectDetail,
		Reminder
	} from '#lib/types.ts';

	const projectId = $derived(page.params.id);

	let detail = $state<ProjectDetail | null>(null);
	let loading = $state(true);
	let errorMsg = $state('');
	let notFound = $state(false);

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

	// Cloudflare R2 media attachments
	let mediaAssets = $state<MediaAsset[]>([]);
	let showMediaPanel = $state(false);
	let uploadingMedia = $state(false);
	let mediaKind = $state<'chat' | 'brief'>('chat');

	$effect(() => {
		const id = projectId;
		if (id) loadProject(id);
	});

	async function loadProject(id: string) {
		loading = true;
		errorMsg = '';
		notFound = false;
		try {
			const res = await api<ProjectDetail>(`/api/projects/${id}`);
			if (id !== projectId) return;
			detail = res;
			session.openedProject(res.project.slug || String(res.project.id));
			syncEditorFromCOs(res.change_orders);
			syncSettingsForm(res);
			try {
				const media = await api<{ assets: MediaAsset[] }>(`/api/media?project_id=${res.project.id}`);
				if (id === projectId) mediaAssets = media.assets ?? [];
			} catch {
				mediaAssets = [];
			}
		} catch (e) {
			if (id !== projectId) return;
			detail = null;
			mediaAssets = [];
			notFound = e instanceof ApiError && e.status === 404;
			if (notFound) session.forgetProject(id);
			errorMsg = e instanceof Error ? e.message : 'Gagal memuat workspace proyek.';
		} finally {
			if (id === projectId) loading = false;
		}
	}

	async function uploadProjectMedia(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file || !detail) return;
		input.value = '';
		if (file.size > 5 * 1024 * 1024) {
			actionToast = 'Ukuran file lampiran maksimal 5 MB.';
			return;
		}
		uploadingMedia = true;
		actionToast = '';
		try {
			const formData = new FormData();
			formData.append('kind', mediaKind);
			formData.append('file', file);
			const res = await apiUpload<{ asset: MediaAsset }>(
				`/api/projects/${detail.project.id}/attachments`,
				formData
			);
			mediaAssets = [res.asset, ...mediaAssets];
			showMediaPanel = true;
			actionToast = `Lampiran "${res.asset.original_name}" tersimpan di Cloudflare R2.`;
		} catch (err) {
			actionToast = err instanceof Error ? err.message : 'Gagal mengunggah lampiran ke R2.';
		} finally {
			uploadingMedia = false;
		}
	}

	async function deleteProjectMedia(asset: MediaAsset) {
		actionToast = '';
		try {
			await api(`/api/media/${asset.id}`, { method: 'DELETE' });
			mediaAssets = mediaAssets.filter((a) => a.id !== asset.id);
			actionToast = `Lampiran "${asset.original_name}" dihapus.`;
		} catch (err) {
			actionToast = err instanceof Error ? err.message : 'Gagal menghapus lampiran.';
		}
	}

	function formatBytes(n: number): string {
		if (n < 1024) return `${n} B`;
		if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
		return `${(n / (1024 * 1024)).toFixed(2)} MB`;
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
				goToTab('approval');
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

	/** Di HP ketiga panel ditumpuk (sesuai Figma); tab bawah menggulir ke panel yang dipilih. */
	function goToTab(tab: typeof mobileTab) {
		mobileTab = tab;
		if (window.innerWidth < 1024) {
			document.getElementById(`panel-${tab}`)?.scrollIntoView({ behavior: 'smooth', block: 'start' });
		}
	}

	const tierPct = $derived.by(() => {
		const r = detail?.project.rate_rules;
		if (!r || detail?.project.pricing_mode !== 'complexity_percent' || !pendingCO) return '';
		const pct = { minor: r.minor_pct, moderate: r.moderate_pct, major: r.major_pct }[pendingCO.complexity_tier];
		return ` (${pct}%)`;
	});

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
		if (cls === 'OUT_OF_SCOPE') return { text: 'Out of Scope', style: 'tone-bad' };
		if (cls === 'GRAY_AREA') return { text: 'Gray Area', style: 'tone-warn' };
		return { text: 'In Scope', style: 'tone-go' };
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

<svelte:head><title>{detail?.project.title ?? (notFound ? 'Proyek tidak ditemukan' : 'Workspace')} · Takar.in</title></svelte:head>

{#snippet panelHead(title: string, count: number)}
	<div class="flex items-center gap-2.5">
		<h2 class="flex-1 text-[15px] font-medium text-brand">{title}</h2>
		<span class="num min-w-7 rounded-full bg-accent px-2 py-0.5 text-center text-xs">{count}</span>
		<span class="flex gap-[3px]" aria-hidden="true">
			{#each [0, 1, 2] as d (d)}<span class="h-[5px] w-[5px] rounded-full bg-[#9ca3af]"></span>{/each}
		</span>
	</div>
{/snippet}

<AppShell
	breadcrumb={detail
		? `Dashboard / Proyek Aktif / ${detail.project.title.split('(')[0].trim()}`
		: 'Dashboard / Workspace'}
>
	{#if loading}
		<div class="grid gap-5 lg:grid-cols-3" aria-busy="true" aria-label="Memuat workspace">
			{#each [0, 1, 2] as i (i)}<div class="h-[520px] animate-pulse rounded-3xl bg-white/80"></div>{/each}
		</div>
	{:else if errorMsg || !detail}
		<ErrorState
			code={notFound ? '404' : ''}
			title={notFound ? 'Proyek ini tidak ditemukan' : 'Workspace belum bisa dibuka'}
			message={notFound
				? 'Tautannya mungkin salah ketik atau proyeknya sudah dihapus.'
				: `Pastikan koneksi internet lancar, lalu coba lagi. (${errorMsg})`}
		>
			{#snippet actions()}
				{#if !notFound && projectId}
					<button type="button" onclick={() => projectId && loadProject(projectId)} class="btn btn-primary px-5 py-2.5">Coba Lagi</button>
				{/if}
				<a href="/projects" class="btn px-5 py-2.5 {notFound ? 'btn-primary' : 'btn-outline'}">Kembali ke Daftar Proyek</a>
				{#if notFound}<a href="/projects/new" class="btn btn-outline px-5 py-2.5">+ Proyek Baru</a>{/if}
			{/snippet}
		</ErrorState>
	{:else}
		<div class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
			<div>
				<h1 class="text-[22px] leading-7 font-medium tracking-[-0.01em] text-balance">{detail.project.title}</h1>
				<p class="text-[13px] text-muted">
					{detail.project.client_name} · {detail.project.category} · Deal {formatRupiah(detail.project.contract_value)} · Batas {detail.project.revision_quota}x revisi
				</p>
			</div>
			<div class="flex flex-wrap items-center gap-2">
				<button
					type="button"
					onclick={() => (showMediaPanel = !showMediaPanel)}
					class="btn btn-outline w-fit shrink-0"
				>
					Lampiran R2 ({mediaAssets.length})
				</button>
				<button type="button" onclick={() => (showSettings = true)} class="btn btn-quiet w-fit shrink-0">Pengaturan Proyek</button>
			</div>
		</div>

		{#if actionToast}
			<div class="tone-brand mt-4 flex items-center justify-between gap-3 rounded-2xl px-4 py-2.5 text-[13px]" role="status">
				<span>{actionToast}</span>
				<button type="button" onclick={() => (actionToast = '')} aria-label="Tutup pesan"><Icon name="close" class="h-4 w-4" /></button>
			</div>
		{/if}

		<div class="pb-16 lg:pb-0">
			<div class="mt-4 grid gap-3.5 lg:gap-5 xl:grid-cols-3">
				<!-- Scope & Chat -->
				<section id="panel-chat" class="card flex scroll-mt-20 flex-col p-4 xl:h-[526px]">
					{@render panelHead('Scope & Chat', detail.messages.length + 1)}

					<div class="relative mt-2.5">
						<button type="button" aria-expanded={showSimPresets} onclick={() => (showSimPresets = !showSimPresets)} class="btn w-full rounded-lg bg-accent text-ink hover:bg-[#7fd0f3]">
							Simulasi Chat Klien
						</button>
						{#if showSimPresets}
							<div class="absolute inset-x-0 top-full z-20 mt-1.5 rounded-2xl border border-line bg-white p-1.5 shadow-soft">
								{#each simPresets as sp (sp.label)}
									<button type="button" onclick={() => sendMessage(sp.text, 'web_demo')} class="block w-full rounded-xl px-3 py-2 text-left text-[13px] hover:bg-brand-soft">
										<span class="block font-medium text-brand">{sp.label}</span>
										<span class="block text-body">{sp.text}</span>
									</button>
								{/each}
							</div>
						{/if}
					</div>

					<div class="-mx-1 mt-4 min-h-0 flex-1 divide-y divide-line overflow-y-auto px-1">
						<div class="pb-6">
							<button type="button" aria-expanded={showScopeFull} onclick={() => (showScopeFull = !showScopeFull)} class="w-full text-left">
								<span class="block text-[13px] leading-snug">{detail.project.deliverables.join(', ')}, maks {detail.project.revision_quota}x revisi</span>
								<span class="mt-2 block h-1 overflow-hidden rounded-full bg-track">
									<span
										class="block h-full rounded-full bg-brand transition-[width]"
										style="width:{detail.project.revision_quota > 0 ? Math.min(100, (detail.project.revisions_used / detail.project.revision_quota) * 100) : 100}%"
									></span>
								</span>
								<span class="mt-2.5 flex items-center justify-between gap-2">
									<span class="num text-xs font-medium text-muted">{detail.project.revisions_used}/{detail.project.revision_quota} revisi · Rate Card {detail.project.rate_rules?.moderate_pct ?? 20}%</span>
									<span class="badge tag tone-mute">Terkunci</span>
								</span>
							</button>
							{#if showScopeFull}
								<div class="inset mt-3 space-y-1 px-3 py-2.5 text-[13px] text-body">
									<p><span class="font-medium text-ink">Di luar scope:</span> {detail.project.exclusions.join(', ') || '-'}</p>
									<p><span class="font-medium text-ink">Deadline awal:</span> {formatDateDayMonth(detail.project.initial_deadline)}</p>
								</div>
							{/if}
						</div>
						{#each detail.messages as msg (msg.id)}
							{@const badge = classBadge(msg.classification)}
							<div class="py-5">
								<p class="text-[13px] leading-snug">"{msg.content}"</p>
								<div class="mt-2 flex items-center justify-between gap-2">
									<span class="truncate text-[13px] text-muted">{detail.project.client_name.replace(' (Fiktif)', '')} · {channelLabel(msg.channel)}</span>
									<span class="badge tag {badge.style}">{badge.text}</span>
								</div>
							</div>
						{/each}
					</div>

					<form
						class="mt-3 flex items-center gap-2"
						onsubmit={(e) => {
							e.preventDefault();
							sendMessage(chatInput, 'wa_paste');
						}}
					>
						<input type="text" bind:value={chatInput} placeholder="Tempel chat WA klien..." aria-label="Tempel chat WA klien" class="field min-w-0 flex-1 rounded-lg" />
						<button type="submit" disabled={analyzing || !chatInput.trim()} class="btn btn-primary shrink-0 px-3.5">{analyzing ? 'Menganalisis' : 'Analisis'}</button>
					</form>
				</section>

				<!-- Agent Trace -->
				<section id="panel-trace" class="card flex scroll-mt-20 flex-col p-4 xl:h-[526px]">
					{@render panelHead('Agent Trace', detail.traces.length)}
					<button type="button" onclick={rerunTrace} class="btn mt-2.5 w-full rounded-lg bg-accent text-ink hover:bg-[#7fd0f3]">Jalankan Ulang Trace</button>

					<ol class="-mx-1 mt-4 min-h-0 flex-1 divide-y divide-line overflow-y-auto px-1">
						{#each detail.traces.slice(-8) as tr (tr.id)}
							{@const info = traceSummary(tr)}
							{@const waiting = tr.status === 'waiting_approval'}
							<li class="py-5 first:pt-0">
								<button type="button" aria-expanded={expandedTraceId === tr.id} onclick={() => (expandedTraceId = expandedTraceId === tr.id ? null : tr.id)} class="w-full text-left">
									<span class="block text-[13px] leading-snug break-words">{info.headline}</span>
									<span class="mt-1.5 block h-1 overflow-hidden rounded-full bg-track">
										<span class="block h-full rounded-full {waiting ? 'w-[55%] bg-[#d97706]' : 'w-full bg-[#10a37f]'}"></span>
									</span>
									<span class="mt-2.5 flex items-center justify-between gap-2">
										<code class="num truncate text-xs font-medium text-muted">{info.meta}</code>
										<span class="badge tag {waiting ? 'tone-bad' : 'tone-mute'}">{waiting ? 'Menunggu ACC' : 'Selesai'}</span>
									</span>
								</button>
								{#if expandedTraceId === tr.id}
									<div class="inset mt-3 space-y-1.5 p-3 font-mono text-[11px] text-body">
										<p class="font-semibold text-ink">Input ({tr.duration_ms}ms)</p>
										<pre class="whitespace-pre-wrap break-words">{JSON.stringify(tr.input, null, 2)}</pre>
										<p class="font-semibold text-ink">Output</p>
										<pre class="whitespace-pre-wrap break-words">{JSON.stringify(tr.output, null, 2)}</pre>
									</div>
								{/if}
							</li>
						{/each}
					</ol>
				</section>

				<!-- Approval Gate -->
				<section id="panel-approval" class="card flex scroll-mt-20 flex-col p-4 xl:h-[526px]">
					{@render panelHead('Approval Gate', pendingCO ? 1 : 0)}

					{#if pendingCO}
						<p class="mt-4 rounded-lg bg-bad-soft py-2 text-center text-[13px] text-[#b91c1c]">Sebelum Setuju · Belum terkirim</p>

						<div class="mt-4 space-y-1.5 border-b border-line pb-5 text-[13px]">
							<div class="flex items-center justify-between gap-2 py-0.5">
								<span class="text-body">Bobot Pekerjaan</span>
								<span class="font-medium">{tierLabel(pendingCO.complexity_tier)}{tierPct}</span>
							</div>
							<div class="flex items-center justify-between gap-2">
								<label for="gateFee" class="text-body">Estimasi Biaya Tambahan</label>
								<span class="num flex items-center text-[15px] text-brand">
									Rp<input
										id="gateFee"
										type="text"
										inputmode="numeric"
										value={Number(editFee || 0).toLocaleString('id-ID')}
										oninput={(e) => {
											editFee = Number(e.currentTarget.value.replace(/\D/g, ''));
											e.currentTarget.value = editFee.toLocaleString('id-ID');
										}}
										size={Math.max(4, Number(editFee || 0).toLocaleString('id-ID').length)}
										class="rounded border-b border-dashed border-brand/40 bg-transparent outline-none focus:border-solid focus:border-brand"
										style="width:{Math.max(2, Number(editFee || 0).toLocaleString('id-ID').length)}ch"
									/>
								</span>
							</div>
							<div class="flex items-center justify-between gap-2">
								<label for="gateDeadline" class="text-body">Usulan Deadline Baru</label>
								<span class="num relative flex items-center gap-1 text-[13px]">
									<span class="border-b border-dashed border-ink/30">{formatDateDayMonth(editDeadline)}</span>
									{#if delayDays > 0}<span>(+{delayDays} hari)</span>{/if}
									<input
										id="gateDeadline"
										type="date"
										bind:value={editDeadline}
										onclick={(e) => e.currentTarget.showPicker?.()}
										class="absolute inset-0 w-full cursor-pointer opacity-0"
									/>
								</span>
							</div>
						</div>

						<p class="mt-4 mb-1.5 text-[13px]" id="tone-label">Pilih Nada Pesan</p>
						<div class="flex flex-wrap gap-1.5" role="group" aria-labelledby="tone-label">
							{#each [
								{ id: 'warm', label: 'Sopan & Hangat' },
								{ id: 'neutral', label: 'Profesional' },
								{ id: 'firm', label: 'Tegas' }
							] as t (t.id)}
								<button
									type="button"
									aria-pressed={editTone === t.id}
									onclick={() => selectTone(t.id as 'warm' | 'neutral' | 'firm')}
									class="rounded-md border px-2.5 py-1 text-[13px] transition-colors {editTone === t.id ? 'border-accent bg-accent font-medium' : 'border-line bg-white text-body hover:border-brand'}"
								>
									{t.label}
								</button>
							{/each}
						</div>

						<textarea rows="4" bind:value={editDraft} aria-label="Draf pesan untuk klien" class="field mt-4 min-h-[112px] flex-1 resize-none leading-snug"></textarea>

						<button type="button" disabled={deciding} onclick={() => submitDecision('approved_to_bill')} class="btn btn-primary mt-4 w-full">
							{deciding ? 'Memproses...' : 'Setujui & Buat Change Order'}
						</button>
						<div class="mt-2 grid grid-cols-2 gap-2">
							<button type="button" disabled={deciding} onclick={() => submitDecision('waived_goodwill')} class="btn btn-quiet px-2 py-1.5">Gratiskan Demi Relasi</button>
							<button type="button" disabled={deciding} onclick={() => submitDecision('clarify')} class="btn btn-quiet px-2 py-1.5">Minta Klarifikasi</button>
						</div>
					{:else}
						<div class="mt-4 flex flex-1 flex-col items-center justify-center rounded-2xl bg-ok-soft/60 p-6 py-14 text-center">
							<span class="flex h-11 w-11 items-center justify-center rounded-full bg-white text-ok"><Icon name="check" class="h-5 w-5" stroke={2.4} /></span>
							<p class="mt-3 text-[15px] font-medium">Semua permintaan sudah ditinjau</p>
							<p class="mt-1 max-w-[260px] text-[13px] text-body">Tempel chat klien di panel Scope &amp; Chat untuk mengecek permintaan berikutnya.</p>
						</div>
					{/if}
				</section>
			</div>

			{#if latestApprovedCO || pendingCO}
				{@const outCO = latestApprovedCO ?? pendingCO!}
				{@const live = Boolean(latestApprovedCO)}
				<section class="card mt-3.5 p-4 sm:p-5 lg:mt-5">
					<div class="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-[#a7e8d3] bg-[#ecfdf5] px-3.5 py-2 text-[13px] font-medium text-[#0b6b52]">
						<span>{live ? 'Change order terbit' : 'State: Setelah Klik Setuju'}</span>
						<span class="badge bg-[#d1fae5] text-[#0b6b52]">{live ? 'Aktif' : 'Muncul Setelah ACC'}</span>
					</div>

					<div class="mt-4 flex flex-col gap-3.5 border-b border-line pb-4 lg:flex-row lg:items-center lg:justify-between {live ? '' : 'opacity-60'}">
						<div class="flex flex-wrap items-center gap-2.5">
							<span class="num text-base">{outCO.document_number}</span>
							<span class="text-[13px] text-muted">Change Order</span>
							<span class="badge {outCO.client_status === 'accepted' ? 'tone-go' : outCO.client_status === 'declined' ? 'tone-bad' : 'tone-warn'}">
								{outCO.client_status === 'accepted' ? 'Disetujui Klien' : outCO.client_status === 'declined' ? 'Perlu Diskusi' : 'Menunggu Klien'}
							</span>
						</div>
						<div class="flex flex-wrap items-center gap-2" inert={!live}>
							<div class="flex max-w-full min-w-0 items-center gap-2.5 rounded-full border border-line bg-field px-3.5 py-2 text-[13px] leading-[18px]">
								<a href="/approve/{outCO.approval_token}" class="num truncate text-xs font-medium text-body hover:text-brand">/approve/{outCO.approval_token}</a>
								<button type="button" onclick={() => copyApprovalLink(outCO.approval_token)} class="shrink-0 font-medium text-brand hover:underline">{copiedToken ? 'Disalin' : 'Salin'}</button>
							</div>
							<a href={apiUrl(`/api/change-orders/${outCO.id}/pdf`)} target="_blank" rel="noreferrer" class="btn btn-outline px-4">Unduh PDF</a>
							<a href={outCO.whatsapp_url || `https://wa.me/${detail.project.client_whatsapp}`} target="_blank" rel="noreferrer" class="btn btn-primary px-4">Kirim WhatsApp</a>
						</div>
					</div>

					<div class="mt-4 grid gap-3.5 md:grid-cols-3 {live ? '' : 'opacity-60'}" inert={!live}>
						{#each remindersFor(outCO) as rem (rem.label)}
							<div class="inset px-3.5 py-3">
								<div class="flex items-center justify-between gap-2">
									<span class="num text-[13px]">{rem.label.split(' ')[0]} · {formatDateDayMonth(rem.scheduled_for)}</span>
									<button
										type="button"
										title={rem.status === 'cancelled' ? 'Aktifkan pengingat' : 'Batalkan pengingat'}
										onclick={() => rem.id > 0 && toggleReminder(rem, outCO.id)}
										class="badge {rem.status === 'cancelled' ? 'tone-mute' : rem.status === 'sent_approved' ? 'tone-go' : 'tone-brand'}"
									>
										{rem.status === 'cancelled' ? 'Opsional' : rem.status === 'sent_approved' ? 'Terkirim' : 'Terjadwal'}
									</button>
								</div>
								<p class="mt-1 line-clamp-2 text-[13px] text-muted">{rem.draft_message}</p>
							</div>
						{/each}
					</div>
				</section>
			{/if}

			{#if showMediaPanel || mediaAssets.length > 0}
				<section class="card mt-3.5 p-4 sm:p-5 lg:mt-5">
					<div class="flex flex-wrap items-center justify-between gap-3 border-b border-line pb-3.5">
						<div>
							<h2 class="card-title text-base">Lampiran Brief &amp; Chat (Cloudflare R2)</h2>
							<p class="text-[13px] text-muted">Tersimpan rapi di folder proyek pada bucket R2.</p>
						</div>
						<div class="flex flex-wrap items-center gap-2">
							<select bind:value={mediaKind} aria-label="Kategori lampiran" class="field w-auto py-1.5 text-[13px]">
								<option value="chat">Lampiran Chat</option>
								<option value="brief">Dokumen Brief</option>
							</select>
							<label class="btn btn-primary cursor-pointer px-3.5 py-2">
								{uploadingMedia ? 'Mengunggah...' : '+ Unggah ke R2'}
								<input type="file" accept=".pdf,.txt,.md,.csv,.jpg,.jpeg,.png,.webp" disabled={uploadingMedia} class="sr-only" onchange={uploadProjectMedia} />
							</label>
						</div>
					</div>

					{#if mediaAssets.length === 0}
						<p class="py-6 text-center text-[13px] text-muted">Belum ada file lampiran proyek di R2. Unggah PDF/TXT brief atau bukti chat gambar di sini.</p>
					{:else}
						<div class="mt-3.5 grid gap-2.5 sm:grid-cols-2 lg:grid-cols-3">
							{#each mediaAssets as asset (asset.id)}
								<div class="inset flex items-center justify-between gap-3 px-3.5 py-3">
									<div class="min-w-0">
										<a href={asset.public_url} target="_blank" rel="noreferrer" class="block truncate text-[13px] font-medium text-brand hover:underline">
											{asset.original_name}
										</a>
										<p class="num mt-0.5 truncate text-xs text-muted">{asset.folder} · {formatBytes(asset.size_bytes)}</p>
									</div>
									<button
										type="button"
										onclick={() => deleteProjectMedia(asset)}
										aria-label="Hapus {asset.original_name}"
										class="shrink-0 rounded-lg p-1.5 text-muted transition-colors hover:bg-bad-soft hover:text-bad"
									>
										<Icon name="close" class="h-3.5 w-3.5" stroke={2.4} />
									</button>
								</div>
							{/each}
						</div>
					{/if}
				</section>
			{/if}
		</div>

		<nav class="fixed inset-x-0 bottom-0 z-40 border-t border-line bg-white/95 px-3 pt-2 pb-[max(0.5rem,env(safe-area-inset-bottom))] backdrop-blur-md lg:hidden" aria-label="Panel workspace">
			<div class="grid grid-cols-3 gap-1.5">
				{#each [
					{ id: 'chat', label: 'Chat', n: detail.messages.length + 1 },
					{ id: 'trace', label: 'Trace', n: detail.traces.length },
					{ id: 'approval', label: 'Approval', n: pendingCO ? 1 : 0 }
				] as t (t.id)}
					<button
						type="button"
						aria-pressed={mobileTab === t.id}
						onclick={() => goToTab(t.id as typeof mobileTab)}
						class="flex min-h-11 items-center justify-center gap-1.5 rounded-full text-[13px] font-medium transition-colors {mobileTab === t.id ? 'bg-brand text-white' : 'text-body'}"
					>
						{t.label}<span class="num text-xs opacity-80">{t.n}</span>
					</button>
				{/each}
			</div>
		</nav>

		{#if showSettings}
			<div class="fixed inset-0 z-50 flex justify-end">
				<button type="button" class="flex-1 bg-[#0f1423]/60" onclick={() => (showSettings = false)} aria-label="Tutup"></button>
				<div class="flex w-full max-w-md flex-col bg-white p-6 shadow-2xl" role="dialog" aria-modal="true" aria-label="Pengaturan proyek">
					<div class="flex items-center justify-between">
						<h3 class="text-lg font-medium">Pengaturan Proyek</h3>
						<button type="button" onclick={() => (showSettings = false)} aria-label="Tutup" class="p-1 text-muted hover:text-ink"><Icon name="close" class="h-5 w-5" /></button>
					</div>
					<div class="-mx-1 mt-5 flex-1 space-y-4 overflow-y-auto px-1">
						<div><label for="stTitle" class="label">Nama Proyek</label><input id="stTitle" type="text" bind:value={stTitle} class="field" /></div>
						<div><label for="stClient" class="label">Nama Klien</label><input id="stClient" type="text" bind:value={stClient} class="field" /></div>
						<div><label for="stWA" class="label">WhatsApp Klien</label><input id="stWA" type="text" inputmode="tel" bind:value={stWA} class="field num font-medium" /></div>
						<div class="grid grid-cols-2 gap-3">
							<div><label for="stVal" class="label">Nilai Kontrak (Rp)</label><input id="stVal" type="number" min="0" bind:value={stValue} class="field num font-medium" /></div>
							<div><label for="stQuota" class="label">Kuota Revisi</label><input id="stQuota" type="number" min="0" bind:value={stQuota} class="field num font-medium" /></div>
						</div>
						<div><label for="stDl" class="label">Deadline Awal</label><input id="stDl" type="date" bind:value={stDeadline} class="field num font-medium" /></div>
						<p class="rounded-xl bg-brand-soft p-3.5 text-[13px] leading-snug text-brand-deep">
							Pesan WhatsApp dibuka lewat tautan wa.me, jadi kamu tetap menekan tombol kirim sendiri.
						</p>
					</div>
					<div class="mt-4 flex justify-end gap-2 border-t border-line pt-4">
						<button type="button" onclick={() => (showSettings = false)} class="btn btn-quiet">Batal</button>
						<button type="button" onclick={saveProjectSettings} disabled={savingSettings} class="btn btn-primary">{savingSettings ? 'Menyimpan...' : 'Simpan Perubahan'}</button>
					</div>
				</div>
			</div>
		{/if}
	{/if}
</AppShell>
