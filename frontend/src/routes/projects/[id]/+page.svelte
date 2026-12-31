<script lang="ts">
	import { page } from "$app/state";
	import AppShell from "#lib/components/AppShell.svelte";
	import ErrorState from "#lib/components/ErrorState.svelte";
	import Icon from "#lib/components/Icon.svelte";
	import { api, apiUpload, apiUrl, ApiError } from "#lib/api.ts";
	import {
		buildDraftMessage,
		formatDateDayMonth,
		formatRupiah,
		tierLabel,
	} from "#lib/format.ts";
	import { i18n, tr } from "#lib/i18n.svelte.ts";
	import { session } from "#lib/session.svelte.ts";
	import type {
		AgentTrace,
		ChangeOrder,
		ClientMessage,
		MediaAsset,
		ProjectDetail,
		Reminder,
	} from "#lib/types.ts";

	const projectId = $derived(page.params.id);

	let detail = $state<ProjectDetail | null>(null);
	let loading = $state(true);
	let errorState = $state<{ en: string; id: string } | null>(null);
	const errorMsg = $derived(
		errorState ? tr(errorState.en, errorState.id) : "",
	);
	let notFound = $state(false);

	// Mobile tab state (PDF Page 16)
	let mobileTab = $state<"chat" | "trace" | "approval">("chat");

	// Chat input & simulations
	let chatInput = $state("");
	let analyzing = $state(false);
	let showSimPresets = $state(false);
	let expandedTraceId = $state<number | null>(null);
	let showScopeFull = $state(false);

	// Approval Gate editor state
	let activeCOId = $state<number | null>(null);
	let editFee = $state(0);
	let editDeadline = $state("");
	let editTone = $state<"warm" | "neutral" | "firm">("warm");
	let editDraft = $state("");
	let deciding = $state(false);
	let copiedToken = $state(false);
	let toastState = $state<{ en: string; id: string } | null>(null);
	const actionToast = $derived(
		toastState ? tr(toastState.en, toastState.id) : "",
	);

	// Project Settings Drawer
	let showSettings = $state(false);
	let stTitle = $state("");
	let stClient = $state("");
	let stWA = $state("");
	let stValue = $state(0);
	let stQuota = $state(2);
	let stDeadline = $state("");
	let savingSettings = $state(false);

	// Cloudflare R2 media attachments
	let mediaAssets = $state<MediaAsset[]>([]);
	let showMediaPanel = $state(false);
	let uploadingMedia = $state(false);
	let mediaKind = $state<"chat" | "brief">("chat");

	const numLocale = $derived(i18n.lang === "en" ? "en-US" : "id-ID");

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

	function fmtTier(tier: string): string {
		if (i18n.lang === "en") {
			if (tier === "minor") return "Minor";
			if (tier === "moderate") return "Moderate";
			if (tier === "major") return "Major";
		}
		return tierLabel(tier);
	}

	$effect(() => {
		const id = projectId;
		if (id) loadProject(id);
	});

	async function loadProject(id: string) {
		loading = true;
		errorState = null;
		notFound = false;
		try {
			const res = await api<ProjectDetail>(`/api/projects/${id}`);
			if (id !== projectId) return;
			detail = res;
			session.openedProject(res.project.slug || String(res.project.id));
			syncEditorFromCOs(res.change_orders);
			syncSettingsForm(res);
			try {
				const media = await api<{ assets: MediaAsset[] }>(
					`/api/media?project_id=${res.project.id}`,
				);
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
			errorState =
				e instanceof Error && e.message
					? { en: e.message, id: e.message }
					: {
							en: "Failed to load project workspace.",
							id: "Gagal memuat workspace proyek.",
						};
		} finally {
			if (id === projectId) loading = false;
		}
	}

	async function uploadProjectMedia(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file || !detail) return;
		input.value = "";
		if (file.size > 5 * 1024 * 1024) {
			toastState = {
				en: "Attachment file size cannot exceed 5 MB.",
				id: "Ukuran file lampiran maksimal 5 MB.",
			};
			return;
		}
		uploadingMedia = true;
		toastState = null;
		try {
			const formData = new FormData();
			formData.append("kind", mediaKind);
			formData.append("file", file);
			const res = await apiUpload<{ asset: MediaAsset }>(
				`/api/projects/${detail.project.id}/attachments`,
				formData,
			);
			mediaAssets = [res.asset, ...mediaAssets];
			showMediaPanel = true;
			toastState = {
				en: `Attachment "${res.asset.original_name}" saved to Cloudflare R2.`,
				id: `Lampiran "${res.asset.original_name}" tersimpan di Cloudflare R2.`,
			};
		} catch (err) {
			toastState =
				err instanceof Error && err.message
					? { en: err.message, id: err.message }
					: {
							en: "Failed to upload attachment to R2.",
							id: "Gagal mengunggah lampiran ke R2.",
						};
		} finally {
			uploadingMedia = false;
		}
	}

	async function deleteProjectMedia(asset: MediaAsset) {
		toastState = null;
		try {
			await api(`/api/media/${asset.id}`, { method: "DELETE" });
			mediaAssets = mediaAssets.filter((a) => a.id !== asset.id);
			toastState = {
				en: `Attachment "${asset.original_name}" deleted.`,
				id: `Lampiran "${asset.original_name}" dihapus.`,
			};
		} catch (err) {
			toastState =
				err instanceof Error && err.message
					? { en: err.message, id: err.message }
					: {
							en: "Failed to delete attachment.",
							id: "Gagal menghapus lampiran.",
						};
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
		const pending = cos.find((c) => c.gate_decision === "pending");
		const pick = pending ?? cos[0];
		if (!pick) {
			activeCOId = null;
			return;
		}
		activeCOId = pick.id;
		editFee = pick.additional_fee;
		editDeadline = pick.proposed_deadline;
		editTone = pick.tone || "warm";
		editDraft = pick.drafted_message;
	}

	const pendingCO = $derived(
		detail?.change_orders.find(
			(c) => c.id === activeCOId && c.gate_decision === "pending",
		) ??
			detail?.change_orders.find((c) => c.gate_decision === "pending") ??
			null,
	);

	const latestApprovedCO = $derived(
		detail?.change_orders.find(
			(c) => c.gate_decision === "approved_to_bill",
		) ?? null,
	);

	const simPresets = $derived.by(() => {
		const cat = (detail?.project.category || "").toLowerCase();
		if (cat.includes("web")) {
			return [
				{
					id: "in",
					label: tr(
						"In-Scope · Button Color",
						"In-Scope · Ganti Warna",
					),
					text: "Bisa ganti warna tombol utama jadi biru tua sedikit?",
				},
				{
					id: "gray",
					label: tr(
						"Gray Area · Layout Shift",
						"Abu-abu · Ganti Konsep",
					),
					text: "Kayaknya konsep layoutnya agak beda dari bayangan, bisa geser gaya?",
				},
				{
					id: "out",
					label: tr(
						"Out-of-Scope · Admin Page",
						"Out-of-Scope · Halaman Admin",
					),
					text: "Mas, sekalian tambah halaman admin dan sistem login ya.",
				},
			];
		}
		if (cat.includes("desain")) {
			return [
				{
					id: "in",
					label: tr("In-Scope · Fix Typo", "In-Scope · Typo Teks"),
					text: "Ada typo di slide 2, tolong diperbaiki ya.",
				},
				{
					id: "gray",
					label: tr(
						"Gray Area · Mood Shift",
						"Abu-abu · Geser Konsep",
					),
					text: "Mungkin warna dan mood-nya bisa diganti biar lebih berani?",
				},
				{
					id: "out",
					label: tr(
						"Out-of-Scope · Full Overhaul",
						"Out-of-Scope · Ubah Total",
					),
					text: "Klien minta ubah konsep total & tambah file cetak spanduk besar.",
				},
			];
		}
		return [
			{
				id: "in",
				label: tr("In-Scope · Color Tweak", "In-Scope · Revisi Warna"),
				text: "Tolong warna logo di intro dibuat lebih cerah ya.",
			},
			{
				id: "gray",
				label: tr("Gray Area · Change Vibe", "Abu-abu · Ganti Nuansa"),
				text: "Nuansa musiknya kurang sreg, mungkin perlu ganti arah editing?",
			},
			{
				id: "out",
				label: tr(
					"Out-of-Scope · Reels + 2 Scenes",
					"Out-of-Scope · Reels + 2 Scene",
				),
				text: "Sekalian tambah versi Reels + 2 scene baru, deadline tetap.",
			},
		];
	});

	async function sendMessage(
		text: string,
		channel: "web_demo" | "wa_paste" = "wa_paste",
	) {
		if (!detail || !text.trim()) return;
		analyzing = true;
		showSimPresets = false;
		toastState = null;
		try {
			const res = await api<{
				message: ClientMessage;
				traces: AgentTrace[];
				change_order: ChangeOrder | null;
			}>(
				`/api/projects/${detail.project.slug || detail.project.id}/messages`,
				{
					method: "POST",
					body: JSON.stringify({ content: text.trim(), channel }),
				},
			);
			detail.messages = [...detail.messages, res.message];
			detail.traces = [...detail.traces, ...res.traces];
			if (res.change_order) {
				detail.change_orders = [
					res.change_order,
					...detail.change_orders,
				];
				syncEditorFromCOs(detail.change_orders);
				toastState = {
					en: `Detected ${res.message.classification}: draft ${res.change_order.document_number} is awaiting your approval.`,
					id: `Deteksi ${res.message.classification}: draf ${res.change_order.document_number} menunggu ACC kamu.`,
				};
				goToTab("approval");
			} else {
				if (
					detail.project.revisions_used <
					detail.project.revision_quota
				) {
					detail.project.revisions_used += 1;
				}
				toastState = {
					en: `Message classified IN_SCOPE. Revision quota: ${detail.project.revisions_used}/${detail.project.revision_quota}.`,
					id: `Pesan diklasifikasikan IN_SCOPE. Kuota revisi: ${detail.project.revisions_used}/${detail.project.revision_quota}.`,
				};
			}
			chatInput = "";
		} catch (e) {
			toastState =
				e instanceof Error && e.message
					? { en: e.message, id: e.message }
					: {
							en: "Failed to analyze message.",
							id: "Gagal menganalisis pesan.",
						};
		} finally {
			analyzing = false;
		}
	}

	/** Di HP ketiga panel ditumpuk (sesuai Figma); tab bawah menggulir ke panel yang dipilih. */
	function goToTab(tab: typeof mobileTab) {
		mobileTab = tab;
		if (window.innerWidth < 1024) {
			document
				.getElementById(`panel-${tab}`)
				?.scrollIntoView({ behavior: "smooth", block: "start" });
		}
	}

	const tierPct = $derived.by(() => {
		const r = detail?.project.rate_rules;
		if (
			!r ||
			detail?.project.pricing_mode !== "complexity_percent" ||
			!pendingCO
		)
			return "";
		const pct = {
			minor: r.minor_pct,
			moderate: r.moderate_pct,
			major: r.major_pct,
		}[pendingCO.complexity_tier];
		return ` (${pct}%)`;
	});

	async function rerunTrace() {
		if (!detail) return;
		const res = await api<{ trace: AgentTrace }>(
			`/api/projects/${detail.project.slug || detail.project.id}/rerun-trace`,
			{ method: "POST" },
		);
		if (res.trace) {
			detail.traces = [...detail.traces, res.trace];
			toastState = {
				en: "Agent trace updated.",
				id: "Trace agen diperbarui.",
			};
		}
	}

	function selectTone(tone: "warm" | "neutral" | "firm") {
		editTone = tone;
		if (!pendingCO || !detail) return;
		editDraft = buildDraftMessage(
			tone,
			detail.project.client_name,
			pendingCO.summary,
			editFee,
			editDeadline,
		);
	}

	async function submitDecision(
		decision: "approved_to_bill" | "waived_goodwill" | "clarify",
	) {
		if (!pendingCO || !detail) return;
		deciding = true;
		toastState = null;
		try {
			const res = await api<{
				change_order: ChangeOrder;
				traces: AgentTrace[];
			}>(`/api/change-orders/${pendingCO.id}/decision`, {
				method: "POST",
				body: JSON.stringify({
					decision,
					tone: editTone,
					additional_fee: Number(editFee),
					proposed_deadline: editDeadline,
					drafted_message: editDraft,
				}),
			});
			detail.change_orders = detail.change_orders.map((c) =>
				c.id === res.change_order.id ? res.change_order : c,
			);
			if (res.traces?.length) {
				detail.traces = [...detail.traces, ...res.traces];
			}
			if (decision === "approved_to_bill") {
				toastState = {
					en: `✓ ${res.change_order.document_number} issued! Approval link, PDF & D+1/D+3/D+7 reminders are ready.`,
					id: `✓ ${res.change_order.document_number} resmi dibuat! Link persetujuan, PDF, & pengingat H+1/H+3/H+7 siap.`,
				};
			} else if (decision === "waived_goodwill") {
				toastState = {
					en: "Logged as a goodwill bonus to maintain the client relationship.",
					id: "Dicatat sebagai bonus goodwill demi menjaga relasi klien.",
				};
			} else {
				toastState = {
					en: "Clarification draft ready to copy to client WhatsApp.",
					id: "Draf klarifikasi siap disalin ke WhatsApp klien.",
				};
			}
			syncEditorFromCOs(detail.change_orders);
		} catch (e) {
			toastState =
				e instanceof Error && e.message
					? { en: e.message, id: e.message }
					: {
							en: "Failed to process decision.",
							id: "Gagal memproses keputusan.",
						};
		} finally {
			deciding = false;
		}
	}

	function remindersFor(co: ChangeOrder): Reminder[] {
		if (co.reminders && co.reminders.length > 0) return co.reminders;
		return [
			{
				id: 0,
				change_order_id: co.id,
				label: "H+1",
				scheduled_for: "2026-12-24",
				draft_message: tr(
					"Approval link follow-up",
					"Follow-up link persetujuan",
				),
				status: "scheduled",
			},
			{
				id: 0,
				change_order_id: co.id,
				label: "H+3",
				scheduled_for: "2026-12-26",
				draft_message: tr(
					"Deadline & 50% DP reminder",
					"Pengingat deadline & DP 50%",
				),
				status: "scheduled",
			},
			{
				id: 0,
				change_order_id: co.id,
				label: "H+7",
				scheduled_for: "2026-12-30",
				draft_message: tr(
					"Final confirmation before archive",
					"Konfirmasi final sebelum arsip",
				),
				status: "cancelled",
			},
		];
	}

	async function toggleReminder(rem: Reminder, coId: number) {
		if (!detail) return;
		const next = rem.status === "cancelled" ? "scheduled" : "cancelled";
		const updated = await api<Reminder>(`/api/reminders/${rem.id}`, {
			method: "PUT",
			body: JSON.stringify({ status: next }),
		});
		detail.change_orders = detail.change_orders.map((c) => {
			if (c.id !== coId) return c;
			return {
				...c,
				reminders: (c.reminders ?? []).map((r) =>
					r.id === updated.id ? { ...r, status: updated.status } : r,
				),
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
			const updated = await api<ProjectDetail["project"]>(
				`/api/projects/${detail.project.id}`,
				{
					method: "PUT",
					body: JSON.stringify({
						title: stTitle,
						client_name: stClient,
						client_whatsapp: stWA,
						contract_value: Number(stValue),
						revision_quota: Number(stQuota),
						initial_deadline: stDeadline,
					}),
				},
			);
			detail.project = updated;
			showSettings = false;
			toastState = {
				en: "Project settings saved successfully.",
				id: "Pengaturan proyek berhasil disimpan.",
			};
		} finally {
			savingSettings = false;
		}
	}

	function classBadge(cls: string | null): { text: string; style: string } {
		if (cls === "OUT_OF_SCOPE")
			return { text: "Out of Scope", style: "tone-bad" };
		if (cls === "GRAY_AREA")
			return { text: "Gray Area", style: "tone-warn" };
		return { text: "In Scope", style: "tone-go" };
	}

	function channelLabel(ch: string): string {
		if (ch === "web_demo") return "Web Demo";
		if (ch === "wa_cloud_api") return "WA Cloud API";
		return tr("Pasted WA", "Tempel WA");
	}

	function traceSummary(trace: AgentTrace): {
		headline: string;
		meta: string;
	} {
		const out = trace.output ?? {};
		if (trace.tool_name === "classify_request") {
			const cls = String(
				out.classification ?? tr("ANALYSIS", "ANALISIS"),
			);
			const conf = out.confidence
				? `${Math.round(Number(out.confidence) * 100)}%`
				: "";
			const clause = String(out.matched_clause ?? "");
			return {
				headline: `${cls}${clause ? ` (${clause})` : ""}`,
				meta: `classify_request${conf ? ` · ${conf}` : ""}`,
			};
		}
		if (trace.tool_name === "estimate_cost") {
			return {
				headline: String(
					out.summary ??
						tr(
							"Rate Card fee estimate",
							"Estimasi tarif Rate Card",
						),
				),
				meta: `estimate_cost · ~${out.estimated_hours ?? 4} ${tr("hrs", "jam")}`,
			};
		}
		if (trace.tool_name === "read_calendar") {
			return {
				headline: String(
					out.summary ??
						tr("Check schedule conflicts", "Cek bentrok jadwal"),
				),
				meta: `read_calendar · +${out.delay_days ?? 2} ${tr("days", "hari")}`,
			};
		}
		if (trace.tool_name === "approval_gate") {
			return {
				headline: String(
					out.status ??
						out.summary ??
						tr(
							"Hold sending until you approve",
							"Tahan kirim hingga kamu Setuju",
						),
				),
				meta: "approval_gate",
			};
		}
		if (trace.tool_name === "generate_change_order_pdf") {
			return {
				headline: tr(
					"Change Order PDF ready to download on-demand",
					"PDF Change Order siap diunduh on-demand",
				),
				meta: "generate_change_order_pdf · maroto v2",
			};
		}
		if (trace.tool_name === "create_approval_link") {
			return {
				headline: `${tr("Public link", "Tautan publik")} ${String(out.public_url ?? "")}`,
				meta: "create_approval_link",
			};
		}
		if (trace.tool_name === "schedule_reminder") {
			return {
				headline: tr(
					`${out.scheduled_count ?? 3} scheduled reminders (D+1, D+3, D+7)`,
					`${out.scheduled_count ?? 3} jadwal pengingat (H+1, H+3, H+7)`,
				),
				meta: "schedule_reminder",
			};
		}
		return {
			headline: String(
				out.summary ??
					tr("Scope extraction complete", "Ekstraksi scope selesai"),
			),
			meta: trace.tool_name,
		};
	}

	const delayDays = $derived.by(() => {
		if (!detail || !editDeadline) return 0;
		const a = new Date(detail.project.initial_deadline).getTime();
		const b = new Date(editDeadline).getTime();
		if (Number.isNaN(a) || Number.isNaN(b)) return 0;
		return Math.max(0, Math.round((b - a) / 86400000));
	});

	const toneOptions = $derived([
		{ id: "warm", label: tr("Warm & Polite", "Sopan & Hangat") },
		{ id: "neutral", label: tr("Professional", "Profesional") },
		{ id: "firm", label: tr("Firm", "Tegas") },
	]);
</script>

<svelte:head>
	<title
		>{detail?.project.title ??
			(notFound
				? tr("Project not found", "Proyek tidak ditemukan")
				: "Workspace")} · Takar.in</title
	>
</svelte:head>

{#snippet panelHead(title: string, count: number)}
	<div class="flex items-center gap-2.5">
		<h2 class="flex-1 text-[15px] font-medium text-brand">{title}</h2>
		<span
			class="num min-w-7 rounded-full bg-accent px-2 py-0.5 text-center text-xs"
		>
			{count}
		</span>
		<span class="flex gap-[3px]" aria-hidden="true">
			{#each [0, 1, 2] as d (d)}<span
					class="h-[5px] w-[5px] rounded-full bg-faint"
				></span>{/each}
		</span>
	</div>
{/snippet}

<AppShell
	breadcrumb={detail
		? `${tr("Dashboard / Active Project /", "Dashboard / Proyek Aktif /")} ${detail.project.title.split("(")[0].trim()}`
		: "Dashboard / Workspace"}
>
	{#if loading}
		<div
			class="grid gap-5 lg:grid-cols-3"
			aria-busy="true"
			aria-label={tr("Loading workspace", "Memuat workspace")}
		>
			{#each [0, 1, 2] as i (i)}<div
					class="h-[520px] animate-pulse rounded-3xl bg-surface/80"
				></div>{/each}
		</div>
	{:else if errorMsg || !detail}
		<ErrorState
			code={notFound ? "404" : ""}
			title={notFound
				? tr("Project not found", "Proyek ini tidak ditemukan")
				: tr("Unable to open workspace", "Workspace belum bisa dibuka")}
			message={notFound
				? tr(
						"The link may have a typo or the project has been deleted.",
						"Tautannya mungkin salah ketik atau proyeknya sudah dihapus.",
					)
				: `${tr("Check your internet connection and try again.", "Pastikan koneksi internet lancar, lalu coba lagi.")} (${errorMsg})`}
		>
			{#snippet actions()}
				{#if !notFound && projectId}
					<button
						type="button"
						onclick={() => projectId && loadProject(projectId)}
						class="btn btn-primary px-5 py-2.5"
					>
						{tr("Try Again", "Coba Lagi")}
					</button>
				{/if}
				<a
					href="/projects"
					class="btn px-5 py-2.5 {notFound
						? 'btn-primary'
						: 'btn-outline'}"
				>
					{tr("Back to Projects", "Kembali ke Daftar Proyek")}
				</a>
				{#if notFound}<a
						href="/projects/new"
						class="btn btn-outline px-5 py-2.5"
					>
						+ {tr("New Project", "Proyek Baru")}
					</a>{/if}
			{/snippet}
		</ErrorState>
	{:else}
		<div
			class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between"
		>
			<div>
				<h1
					class="text-[22px] leading-7 font-medium tracking-[-0.01em] text-balance"
				>
					{detail.project.title}
				</h1>
				<p class="text-[13px] text-muted">
					{detail.project.client_name} · {detail.project.category} · Deal
					{formatRupiah(detail.project.contract_value)} · {tr(
						`Limit ${detail.project.revision_quota}x revisions`,
						`Batas ${detail.project.revision_quota}x revisi`,
					)}
				</p>
			</div>
			<div class="flex flex-wrap items-center gap-2">
				<button
					type="button"
					onclick={() => (showMediaPanel = !showMediaPanel)}
					class="btn btn-outline w-fit shrink-0"
				>
					{tr("R2 Attachments", "Lampiran R2")} ({mediaAssets.length})
				</button>
				<button
					type="button"
					onclick={() => (showSettings = true)}
					class="btn btn-quiet w-fit shrink-0"
				>
					{tr("Project Settings", "Pengaturan Proyek")}
				</button>
			</div>
		</div>

		{#if actionToast}
			<div
				class="tone-brand mt-4 flex items-center justify-between gap-3 rounded-2xl px-4 py-2.5 text-[13px]"
				role="status"
			>
				<span>{actionToast}</span>
				<button
					type="button"
					onclick={() => (toastState = null)}
					aria-label={tr("Dismiss message", "Tutup pesan")}
				>
					<Icon name="close" class="h-4 w-4" />
				</button>
			</div>
		{/if}

		<div class="pb-16 lg:pb-0">
			<div class="mt-4 grid gap-3.5 lg:gap-5 xl:grid-cols-3">
				<!-- Scope & Chat -->
				<section
					id="panel-chat"
					class="card flex scroll-mt-20 flex-col p-4 xl:h-[526px]"
				>
					{@render panelHead(
						"Scope & Chat",
						detail.messages.length + 1,
					)}

					<div class="relative mt-2.5">
						<button
							type="button"
							aria-expanded={showSimPresets}
							onclick={() => (showSimPresets = !showSimPresets)}
							class="btn w-full rounded-lg bg-accent text-ink hover:bg-accent-hover"
						>
							{tr("Simulate Client Chat", "Simulasi Chat Klien")}
						</button>
						{#if showSimPresets}
							<div
								class="absolute inset-x-0 top-full z-20 mt-1.5 rounded-2xl border border-line bg-surface-elevated p-1.5 shadow-soft"
							>
								{#each simPresets as sp (sp.id)}
									<button
										type="button"
										onclick={() =>
											sendMessage(sp.text, "web_demo")}
										class="block w-full rounded-xl px-3 py-2 text-left text-[13px] hover:bg-brand-soft"
									>
										<span
											class="block font-medium text-brand"
										>
											{sp.label}
										</span>
										<span class="block text-body">
											{sp.text}
										</span>
									</button>
								{/each}
							</div>
						{/if}
					</div>

					<div
						class="-mx-1 mt-4 min-h-0 flex-1 divide-y divide-line overflow-y-auto px-1"
					>
						<div class="pb-6">
							<button
								type="button"
								aria-expanded={showScopeFull}
								onclick={() => (showScopeFull = !showScopeFull)}
								class="w-full text-left"
							>
								<span class="block text-[13px] leading-snug">
									{detail.project.deliverables.join(", ")}, {tr(
										`max ${detail.project.revision_quota}x revisions`,
										`maks ${detail.project.revision_quota}x revisi`,
									)}
								</span>
								<span
									class="mt-2 block h-1 overflow-hidden rounded-full bg-track"
								>
									<span
										class="block h-full rounded-full bg-brand transition-[width]"
										style="width:{detail.project
											.revision_quota > 0
											? Math.min(
													100,
													(detail.project
														.revisions_used /
														detail.project
															.revision_quota) *
														100,
												)
											: 100}%"
									></span>
								</span>
								<span
									class="mt-2.5 flex items-center justify-between gap-2"
								>
									<span
										class="num text-xs font-medium text-muted"
									>
										{detail.project.revisions_used}/{detail
											.project.revision_quota}
										{tr("revisions", "revisi")} · Rate Card {detail
											.project.rate_rules?.moderate_pct ??
											20}%
									</span>
									<span class="badge tag tone-mute">
										{tr("Locked", "Terkunci")}
									</span>
								</span>
							</button>
							{#if showScopeFull}
								<div
									class="inset mt-3 space-y-1 px-3 py-2.5 text-[13px] text-body"
								>
									<p>
										<span class="font-medium text-ink">
											{tr(
												"Out of scope:",
												"Di luar scope:",
											)}
										</span>
										{detail.project.exclusions.join(", ") ||
											"-"}
									</p>
									<p>
										<span class="font-medium text-ink">
											{tr(
												"Initial deadline:",
												"Deadline awal:",
											)}
										</span>
										{fmtDayMonth(
											detail.project.initial_deadline,
										)}
									</p>
								</div>
							{/if}
						</div>
						{#each detail.messages as msg (msg.id)}
							{@const badge = classBadge(msg.classification)}
							<div class="py-5">
								<p class="text-[13px] leading-snug">
									"{msg.content}"
								</p>
								<div
									class="mt-2 flex items-center justify-between gap-2"
								>
									<span
										class="truncate text-[13px] text-muted"
									>
										{detail.project.client_name.replace(
											" (Fiktif)",
											"",
										)} · {channelLabel(msg.channel)}
									</span>
									<span class="badge tag {badge.style}">
										{badge.text}
									</span>
								</div>
							</div>
						{/each}
					</div>

					<form
						class="mt-3 flex items-center gap-2"
						onsubmit={(e) => {
							e.preventDefault();
							sendMessage(chatInput, "wa_paste");
						}}
					>
						<input
							type="text"
							bind:value={chatInput}
							placeholder={tr(
								"Paste client WA chat...",
								"Tempel chat WA klien...",
							)}
							aria-label={tr(
								"Paste client WA chat",
								"Tempel chat WA klien",
							)}
							class="field min-w-0 flex-1 rounded-lg"
						/>
						<button
							type="submit"
							disabled={analyzing || !chatInput.trim()}
							class="btn btn-primary shrink-0 px-3.5"
						>
							{analyzing
								? tr("Analyzing", "Menganalisis")
								: tr("Analyze", "Analisis")}
						</button>
					</form>
				</section>

				<!-- Agent Trace -->
				<section
					id="panel-trace"
					class="card flex scroll-mt-20 flex-col p-4 xl:h-[526px]"
				>
					{@render panelHead("Agent Trace", detail.traces.length)}
					<button
						type="button"
						onclick={rerunTrace}
						class="btn mt-2.5 w-full rounded-lg bg-accent text-ink hover:bg-accent-hover"
					>
						{tr("Re-run Trace", "Jalankan Ulang Trace")}
					</button>

					<ol
						class="-mx-1 mt-4 min-h-0 flex-1 divide-y divide-line overflow-y-auto px-1"
					>
						{#each detail.traces.slice(-8) as trace (trace.id)}
							{@const info = traceSummary(trace)}
							{@const waiting =
								trace.status === "waiting_approval"}
							<li class="py-5 first:pt-0">
								<button
									type="button"
									aria-expanded={expandedTraceId === trace.id}
									onclick={() =>
										(expandedTraceId =
											expandedTraceId === trace.id
												? null
												: trace.id)}
									class="w-full text-left"
								>
									<span
										class="block text-[13px] leading-snug break-words"
									>
										{info.headline}
									</span>
									<span
										class="mt-1.5 block h-1 overflow-hidden rounded-full bg-track"
									>
										<span
											class="block h-full rounded-full {waiting
												? 'w-[55%] bg-[#d97706]'
												: 'w-full bg-[#10a37f]'}"
										></span>
									</span>
									<span
										class="mt-2.5 flex items-center justify-between gap-2"
									>
										<code
											class="num truncate text-xs font-medium text-muted"
										>
											{info.meta}
										</code>
										<span
											class="badge tag {waiting
												? 'tone-bad'
												: 'tone-mute'}"
										>
											{waiting
												? tr(
														"Pending Approval",
														"Menunggu ACC",
													)
												: tr("Done", "Selesai")}
										</span>
									</span>
								</button>
								{#if expandedTraceId === trace.id}
									<div
										class="inset mt-3 space-y-1.5 p-3 font-mono text-[11px] text-body"
									>
										<p class="font-semibold text-ink">
											Input ({trace.duration_ms}ms)
										</p>
										<pre
											class="whitespace-pre-wrap break-words">{JSON.stringify(
												trace.input,
												null,
												2,
											)}</pre>
										<p class="font-semibold text-ink">
											Output
										</p>
										<pre
											class="whitespace-pre-wrap break-words">{JSON.stringify(
												trace.output,
												null,
												2,
											)}</pre>
									</div>
								{/if}
							</li>
						{/each}
					</ol>
				</section>

				<!-- Approval Gate -->
				<section
					id="panel-approval"
					class="card flex scroll-mt-20 flex-col p-4 xl:h-[526px]"
				>
					{@render panelHead("Approval Gate", pendingCO ? 1 : 0)}

					{#if pendingCO}
						<p
							class="mt-4 rounded-lg bg-bad-soft py-2 text-center text-[13px] text-[#b91c1c] dark:text-bad"
						>
							{tr(
								"Before Approval · Not sent yet",
								"Sebelum Setuju · Belum terkirim",
							)}
						</p>

						<div
							class="mt-4 space-y-1.5 border-b border-line pb-5 text-[13px]"
						>
							<div
								class="flex items-center justify-between gap-2 py-0.5"
							>
								<span class="text-body">
									{tr("Task Weight", "Bobot Pekerjaan")}
								</span>
								<span class="font-medium">
									{fmtTier(
										pendingCO.complexity_tier,
									)}{tierPct}
								</span>
							</div>
							<div
								class="flex items-center justify-between gap-2"
							>
								<label for="gateFee" class="text-body">
									{tr(
										"Estimated Additional Fee",
										"Estimasi Biaya Tambahan",
									)}
								</label>
								<span
									class="num flex items-center text-[15px] text-brand"
								>
									Rp<input
										id="gateFee"
										type="text"
										inputmode="numeric"
										value={Number(
											editFee || 0,
										).toLocaleString(numLocale)}
										oninput={(e) => {
											editFee = Number(
												e.currentTarget.value.replace(
													/\D/g,
													"",
												),
											);
											e.currentTarget.value =
												editFee.toLocaleString(
													numLocale,
												);
										}}
										size={Math.max(
											4,
											Number(editFee || 0).toLocaleString(
												numLocale,
											).length,
										)}
										class="rounded border-b border-dashed border-brand/40 bg-transparent outline-none focus:border-solid focus:border-brand"
										style="width:{Math.max(
											2,
											Number(editFee || 0).toLocaleString(
												numLocale,
											).length,
										)}ch"
									/>
								</span>
							</div>
							<div
								class="flex items-center justify-between gap-2"
							>
								<label for="gateDeadline" class="text-body">
									{tr(
										"Proposed New Deadline",
										"Usulan Deadline Baru",
									)}
								</label>
								<span
									class="num relative flex items-center gap-1 text-[13px]"
								>
									<span
										class="border-b border-dashed border-ink/30"
									>
										{fmtDayMonth(editDeadline)}
									</span>
									{#if delayDays > 0}<span>
											(+{delayDays}
											{tr(
												delayDays === 1
													? "day"
													: "days",
												"hari",
											)})
										</span>{/if}
									<input
										id="gateDeadline"
										type="date"
										bind:value={editDeadline}
										onclick={(e) =>
											e.currentTarget.showPicker?.()}
										class="absolute inset-0 w-full cursor-pointer opacity-0"
									/>
								</span>
							</div>
						</div>

						<p class="mt-4 mb-1.5 text-[13px]" id="tone-label">
							{tr("Select Message Tone", "Pilih Nada Pesan")}
						</p>
						<div
							class="flex flex-wrap gap-1.5"
							role="group"
							aria-labelledby="tone-label"
						>
							{#each toneOptions as opt (opt.id)}
								<button
									type="button"
									aria-pressed={editTone === opt.id}
									onclick={() =>
										selectTone(
											opt.id as
												| "warm"
												| "neutral"
												| "firm",
										)}
									class="rounded-md border px-2.5 py-1 text-[13px] transition-colors {editTone ===
									opt.id
										? 'border-accent bg-accent font-medium text-ink'
										: 'border-line bg-surface text-body hover:border-brand'}"
								>
									{opt.label}
								</button>
							{/each}
						</div>

						<textarea
							rows="4"
							bind:value={editDraft}
							aria-label={tr(
								"Draft message for client",
								"Draf pesan untuk klien",
							)}
							class="field mt-4 min-h-[112px] flex-1 resize-none leading-snug"
						></textarea>

						<button
							type="button"
							disabled={deciding}
							onclick={() => submitDecision("approved_to_bill")}
							class="btn btn-primary mt-4 w-full"
						>
							{deciding
								? tr("Processing...", "Memproses...")
								: tr(
										"Approve & Create Change Order",
										"Setujui & Buat Change Order",
									)}
						</button>
						<div class="mt-2 grid grid-cols-2 gap-2">
							<button
								type="button"
								disabled={deciding}
								onclick={() =>
									submitDecision("waived_goodwill")}
								class="btn btn-quiet px-2 py-1.5"
							>
								{tr(
									"Waive for Goodwill",
									"Gratiskan Demi Relasi",
								)}
							</button>
							<button
								type="button"
								disabled={deciding}
								onclick={() => submitDecision("clarify")}
								class="btn btn-quiet px-2 py-1.5"
							>
								{tr("Ask Clarification", "Minta Klarifikasi")}
							</button>
						</div>
					{:else}
						<div
							class="mt-4 flex flex-1 flex-col items-center justify-center rounded-2xl bg-ok-soft/60 p-6 py-14 text-center"
						>
							<span
								class="flex h-11 w-11 items-center justify-center rounded-full bg-surface text-ok"
							>
								<Icon
									name="check"
									class="h-5 w-5"
									stroke={2.4}
								/>
							</span>
							<p class="mt-3 text-[15px] font-medium">
								{tr(
									"All requests have been reviewed",
									"Semua permintaan sudah ditinjau",
								)}
							</p>
							<p class="mt-1 max-w-[260px] text-[13px] text-body">
								{tr(
									"Paste a client chat in the Scope & Chat panel to check the next request.",
									"Tempel chat klien di panel Scope & Chat untuk mengecek permintaan berikutnya.",
								)}
							</p>
						</div>
					{/if}
				</section>
			</div>

			{#if latestApprovedCO || pendingCO}
				{@const outCO = latestApprovedCO ?? pendingCO!}
				{@const live = Boolean(latestApprovedCO)}
				<section class="card mt-3.5 p-4 sm:p-5 lg:mt-5">
					<div
						class="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-[#a7e8d3] bg-[#ecfdf5] px-3.5 py-2 text-[13px] font-medium text-[#0b6b52] dark:border-ok/35 dark:bg-ok-soft dark:text-ok"
					>
						<span>
							{live
								? tr(
										"Change order issued",
										"Change order terbit",
									)
								: tr(
										"State: After Clicking Approve",
										"State: Setelah Klik Setuju",
									)}
						</span>
						<span class="badge bg-[#d1fae5] text-[#0b6b52] dark:bg-ok/20 dark:text-ok">
							{live
								? tr("Active", "Aktif")
								: tr(
										"Shown After Approval",
										"Muncul Setelah ACC",
									)}
						</span>
					</div>

					<div
						class="mt-4 flex flex-col gap-3.5 border-b border-line pb-4 lg:flex-row lg:items-center lg:justify-between {live
							? ''
							: 'opacity-60'}"
					>
						<div class="flex flex-wrap items-center gap-2.5">
							<span class="num text-base">
								{outCO.document_number}
							</span>
							<span class="text-[13px] text-muted">
								Change Order
							</span>
							<span
								class="badge {outCO.client_status === 'accepted'
									? 'tone-go'
									: outCO.client_status === 'declined'
										? 'tone-bad'
										: 'tone-warn'}"
							>
								{outCO.client_status === "accepted"
									? tr("Client Approved", "Disetujui Klien")
									: outCO.client_status === "declined"
										? tr(
												"Needs Discussion",
												"Perlu Diskusi",
											)
										: tr(
												"Awaiting Client",
												"Menunggu Klien",
											)}
							</span>
						</div>
						<div
							class="flex flex-wrap items-center gap-2"
							inert={!live}
						>
							<div
								class="flex max-w-full min-w-0 items-center gap-2.5 rounded-full border border-line bg-field px-3.5 py-2 text-[13px] leading-[18px]"
							>
								<a
									href="/approve/{outCO.approval_token}"
									class="num truncate text-xs font-medium text-body hover:text-brand"
								>
									/approve/{outCO.approval_token}
								</a>
								<button
									type="button"
									onclick={() =>
										copyApprovalLink(outCO.approval_token)}
									class="shrink-0 font-medium text-brand hover:underline"
								>
									{copiedToken
										? tr("Copied", "Disalin")
										: tr("Copy", "Salin")}
								</button>
							</div>
							<a
								href={apiUrl(
									`/api/change-orders/${outCO.id}/pdf`,
								)}
								target="_blank"
								rel="noreferrer"
								class="btn btn-outline px-4"
							>
								{tr("Download PDF", "Unduh PDF")}
							</a>
							<a
								href={outCO.whatsapp_url ||
									`https://wa.me/${detail.project.client_whatsapp}`}
								target="_blank"
								rel="noreferrer"
								class="btn btn-primary px-4"
							>
								{tr("Send WhatsApp", "Kirim WhatsApp")}
							</a>
						</div>
					</div>

					<div
						class="mt-4 grid gap-3.5 md:grid-cols-3 {live
							? ''
							: 'opacity-60'}"
						inert={!live}
					>
						{#each remindersFor(outCO) as rem (rem.label)}
							<div class="inset px-3.5 py-3">
								<div
									class="flex items-center justify-between gap-2"
								>
									<span class="num text-[13px]">
										{i18n.lang === "en"
											? rem.label
													.split(" ")[0]
													.replace(/^H\+/i, "D+")
											: rem.label.split(" ")[0]} · {fmtDayMonth(
											rem.scheduled_for,
										)}
									</span>
									<button
										type="button"
										title={rem.status === "cancelled"
											? tr(
													"Enable reminder",
													"Aktifkan pengingat",
												)
											: tr(
													"Cancel reminder",
													"Batalkan pengingat",
												)}
										onclick={() =>
											rem.id > 0 &&
											toggleReminder(rem, outCO.id)}
										class="badge {rem.status === 'cancelled'
											? 'tone-mute'
											: rem.status === 'sent_approved'
												? 'tone-go'
												: 'tone-brand'}"
									>
										{rem.status === "cancelled"
											? tr("Optional", "Opsional")
											: rem.status === "sent_approved"
												? tr("Sent", "Terkirim")
												: tr("Scheduled", "Terjadwal")}
									</button>
								</div>
								<p
									class="mt-1 line-clamp-2 text-[13px] text-muted"
								>
									{rem.draft_message}
								</p>
							</div>
						{/each}
					</div>
				</section>
			{/if}

			{#if showMediaPanel || mediaAssets.length > 0}
				<section class="card mt-3.5 p-4 sm:p-5 lg:mt-5">
					<div
						class="flex flex-wrap items-center justify-between gap-3 border-b border-line pb-3.5"
					>
						<div>
							<h2 class="card-title text-base">
								{tr(
									"Brief & Chat Attachments (Cloudflare R2)",
									"Lampiran Brief & Chat (Cloudflare R2)",
								)}
							</h2>
							<p class="text-[13px] text-muted">
								{tr(
									"Stored neatly in your project folder on the R2 bucket.",
									"Tersimpan rapi di folder proyek pada bucket R2.",
								)}
							</p>
						</div>
						<div class="flex flex-wrap items-center gap-2">
							<select
								bind:value={mediaKind}
								aria-label={tr(
									"Attachment category",
									"Kategori lampiran",
								)}
								class="field w-auto py-1.5 text-[13px]"
							>
								<option value="chat">
									{tr("Chat Attachment", "Lampiran Chat")}
								</option>
								<option value="brief">
									{tr("Brief Document", "Dokumen Brief")}
								</option>
							</select>
							<label
								class="btn btn-primary cursor-pointer px-3.5 py-2"
							>
								{uploadingMedia
									? tr("Uploading...", "Mengunggah...")
									: tr("+ Upload to R2", "+ Unggah ke R2")}
								<input
									type="file"
									accept=".pdf,.txt,.md,.csv,.jpg,.jpeg,.png,.webp"
									disabled={uploadingMedia}
									class="sr-only"
									onchange={uploadProjectMedia}
								/>
							</label>
						</div>
					</div>

					{#if mediaAssets.length === 0}
						<p class="py-6 text-center text-[13px] text-muted">
							{tr(
								"No project attachments on R2 yet. Upload PDF/TXT briefs or chat screenshot evidence here.",
								"Belum ada file lampiran proyek di R2. Unggah PDF/TXT brief atau bukti chat gambar di sini.",
							)}
						</p>
					{:else}
						<div
							class="mt-3.5 grid gap-2.5 sm:grid-cols-2 lg:grid-cols-3"
						>
							{#each mediaAssets as asset (asset.id)}
								<div
									class="inset flex items-center justify-between gap-3 px-3.5 py-3"
								>
									<div class="min-w-0">
										<a
											href={asset.public_url}
											target="_blank"
											rel="noreferrer"
											class="block truncate text-[13px] font-medium text-brand hover:underline"
										>
											{asset.original_name}
										</a>
										<p
											class="num mt-0.5 truncate text-xs text-muted"
										>
											{asset.folder} · {formatBytes(
												asset.size_bytes,
											)}
										</p>
									</div>
									<button
										type="button"
										onclick={() =>
											deleteProjectMedia(asset)}
										aria-label="{tr(
											'Delete',
											'Hapus',
										)} {asset.original_name}"
										class="shrink-0 rounded-lg p-1.5 text-muted transition-colors hover:bg-bad-soft hover:text-bad"
									>
										<Icon
											name="close"
											class="h-3.5 w-3.5"
											stroke={2.4}
										/>
									</button>
								</div>
							{/each}
						</div>
					{/if}
				</section>
			{/if}
		</div>

		<nav
			class="fixed inset-x-0 bottom-0 z-40 border-t border-line bg-surface/95 px-3 pt-2 pb-[max(0.5rem,env(safe-area-inset-bottom))] backdrop-blur-md lg:hidden"
			aria-label={tr("Workspace panels", "Panel workspace")}
		>
			<div class="grid grid-cols-3 gap-1.5">
				{#each [{ id: "chat", label: "Chat", n: detail.messages.length + 1 }, { id: "trace", label: "Trace", n: detail.traces.length }, { id: "approval", label: "Approval", n: pendingCO ? 1 : 0 }] as tabItem (tabItem.id)}
					<button
						type="button"
						aria-pressed={mobileTab === tabItem.id}
						onclick={() => goToTab(tabItem.id as typeof mobileTab)}
						class="flex min-h-11 items-center justify-center gap-1.5 rounded-full text-[13px] font-medium transition-colors {mobileTab ===
						tabItem.id
							? 'bg-brand text-white'
							: 'text-body'}"
					>
						{tabItem.label}<span class="num text-xs opacity-80">
							{tabItem.n}
						</span>
					</button>
				{/each}
			</div>
		</nav>

		{#if showSettings}
			<div class="fixed inset-0 z-50 flex justify-end">
				<button
					type="button"
					class="flex-1 bg-[#0f1423]/60"
					onclick={() => (showSettings = false)}
					aria-label={tr("Close", "Tutup")}
				></button>
				<div
					class="flex w-full max-w-md flex-col bg-surface p-6 shadow-2xl border-l border-transparent dark:border-line"
					role="dialog"
					aria-modal="true"
					aria-label={tr("Project settings", "Pengaturan proyek")}
				>
					<div class="flex items-center justify-between">
						<h3 class="text-lg font-medium">
							{tr("Project Settings", "Pengaturan Proyek")}
						</h3>
						<button
							type="button"
							onclick={() => (showSettings = false)}
							aria-label={tr("Close", "Tutup")}
							class="p-1 text-muted hover:text-ink"
						>
							<Icon name="close" class="h-5 w-5" />
						</button>
					</div>
					<div
						class="-mx-1 mt-5 flex-1 space-y-4 overflow-y-auto px-1"
					>
						<div>
							<label for="stTitle" class="label">
								{tr("Project Name", "Nama Proyek")}
							</label><input
								id="stTitle"
								type="text"
								bind:value={stTitle}
								class="field"
							/>
						</div>
						<div>
							<label for="stClient" class="label">
								{tr("Client Name", "Nama Klien")}
							</label><input
								id="stClient"
								type="text"
								bind:value={stClient}
								class="field"
							/>
						</div>
						<div>
							<label for="stWA" class="label">
								{tr("Client WhatsApp", "WhatsApp Klien")}
							</label><input
								id="stWA"
								type="text"
								inputmode="tel"
								bind:value={stWA}
								class="field num font-medium"
							/>
						</div>
						<div class="grid grid-cols-2 gap-3">
							<div>
								<label for="stVal" class="label">
									{tr(
										"Contract Value (Rp)",
										"Nilai Kontrak (Rp)",
									)}
								</label><input
									id="stVal"
									type="number"
									min="0"
									bind:value={stValue}
									class="field num font-medium"
								/>
							</div>
							<div>
								<label for="stQuota" class="label">
									{tr("Revision Quota", "Kuota Revisi")}
								</label><input
									id="stQuota"
									type="number"
									min="0"
									bind:value={stQuota}
									class="field num font-medium"
								/>
							</div>
						</div>
						<div>
							<label for="stDl" class="label">
								{tr("Initial Deadline", "Deadline Awal")}
							</label><input
								id="stDl"
								type="date"
								bind:value={stDeadline}
								class="field num font-medium"
							/>
						</div>
						<p
							class="rounded-xl bg-brand-soft p-3.5 text-[13px] leading-snug text-brand-deep"
						>
							{tr(
								"WhatsApp messages open via wa.me links, so you always press send yourself.",
								"Pesan WhatsApp dibuka lewat tautan wa.me, jadi kamu tetap menekan tombol kirim sendiri.",
							)}
						</p>
					</div>
					<div
						class="mt-4 flex justify-end gap-2 border-t border-line pt-4"
					>
						<button
							type="button"
							onclick={() => (showSettings = false)}
							class="btn btn-quiet"
						>
							{tr("Cancel", "Batal")}
						</button>
						<button
							type="button"
							onclick={saveProjectSettings}
							disabled={savingSettings}
							class="btn btn-primary"
						>
							{savingSettings
								? tr("Saving...", "Menyimpan...")
								: tr("Save Changes", "Simpan Perubahan")}
						</button>
					</div>
				</div>
			</div>
		{/if}
	{/if}
</AppShell>
