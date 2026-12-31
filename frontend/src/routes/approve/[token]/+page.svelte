<script lang="ts">
	import { page } from "$app/state";
	import Icon from "#lib/components/Icon.svelte";
	import Logo from "#lib/components/Logo.svelte";
	import { api, apiUrl } from "#lib/api.ts";
	import {
		formatDateDayMonth,
		formatDateShort,
		formatDateTimeWIB,
		formatRupiah,
	} from "#lib/format.ts";
	import { i18n, tr } from "#lib/i18n.svelte.ts";
	import type { PublicApprovalView } from "#lib/types.ts";

	const token = $derived(page.params.token);

	let doc = $state<PublicApprovalView | null>(null);
	let loading = $state(true);
	let errorState = $state<{ en: string; id: string } | null>(null);
	const errorMsg = $derived(
		errorState ? tr(errorState.en, errorState.id) : "",
	);
	let note = $state("");
	let submitting = $state(false);

	function fmtDateShort(iso: string): string {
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

	function fmtDateTime(iso: string | null | undefined): string {
		if (iso && i18n.lang === "en") {
			const d = new Date(iso);
			if (!Number.isNaN(d.getTime())) {
				const formatted = new Intl.DateTimeFormat("en-US", {
					day: "numeric",
					month: "short",
					year: "numeric",
					hour: "2-digit",
					minute: "2-digit",
					hour12: false,
				}).format(d);
				return `${formatted} WIB`;
			}
		}
		return formatDateTimeWIB(iso ?? "");
	}

	$effect(() => {
		const t = token;
		if (t) load(t);
	});

	async function load(t: string) {
		loading = true;
		errorState = null;
		try {
			doc = await api<PublicApprovalView>(`/api/public/approve/${t}`);
		} catch (e) {
			errorState =
				e instanceof Error && e.message
					? { en: e.message, id: e.message }
					: { en: "Link not found.", id: "Tautan tidak ditemukan." };
		} finally {
			loading = false;
		}
	}

	async function respond(action: "accepted" | "declined") {
		if (!doc || !token) return;
		submitting = true;
		try {
			doc = await api<PublicApprovalView>(
				`/api/public/approve/${token}`,
				{
					method: "POST",
					body: JSON.stringify({ action, note }),
				},
			);
		} catch (e) {
			errorState =
				e instanceof Error && e.message
					? { en: e.message, id: e.message }
					: {
							en: "Failed to submit approval.",
							id: "Gagal mengirim persetujuan.",
						};
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head>
	<title
		>{tr("Approval", "Persetujuan")}
		{doc?.document_number ?? "Change Order"} · Takar.in</title
	>
	<meta name="robots" content="noindex" />
</svelte:head>

<div class="min-h-screen bg-[#ededed] dark:bg-canvas">
	<header class="bg-surface border-b border-transparent dark:border-line">
		<div
			class="mx-auto flex max-w-[1440px] items-center justify-between gap-2 px-4 py-3 sm:px-10 lg:px-16"
		>
			<div class="flex items-center gap-7">
				<a
					href="/"
					aria-label={tr("Takar.in Home", "Beranda Takar.in")}
				>
					<Logo class="w-[104px] sm:w-[116px]" />
				</a>
				<span
					class="hidden border-l border-line pl-3 text-[13px] text-body md:inline"
				>
					{tr("Client Approval Page", "Halaman Persetujuan Klien")}
				</span>
			</div>
			<span class="badge tone-brand">
				{tr("No Login", "Tanpa Login")}<span class="hidden sm:inline">
					&nbsp;· {tr("Official Document", "Dokumen Resmi")}
				</span>
			</span>
		</div>
	</header>

	<main class="mx-auto max-w-[1080px] px-3.5 py-5 sm:px-6 lg:py-11">
		{#if loading}
			<div
				class="mx-auto h-96 max-w-[640px] animate-pulse rounded-3xl bg-surface/80"
				aria-busy="true"
				aria-label={tr("Loading document", "Memuat dokumen")}
			></div>
		{:else if errorMsg || !doc}
			<div class="card mx-auto max-w-[520px] p-10 text-center">
				<h1 class="text-xl font-medium">
					{tr(
						"Approval link not found",
						"Tautan persetujuan tidak ditemukan",
					)}
				</h1>
				<p class="mt-2 text-sm text-muted">
					{tr(
						"The link may have expired or contains a typo. Please contact your freelancer for a fresh link.",
						"Tautan mungkin sudah kedaluwarsa atau salah ketik. Hubungi freelancer kamu untuk tautan terbaru.",
					)}
				</p>
				<a href="/" class="btn btn-primary mt-5">
					{tr("Back to Takar.in", "Kembali ke Takar.in")}
				</a>
			</div>
		{:else}
			<div
				class="grid items-start gap-4 lg:grid-cols-[618fr_398fr] lg:gap-[30px]"
			>
				<section class="rounded-3xl bg-surface border border-transparent dark:border-line p-5 sm:p-7">
					<div
						class="flex flex-wrap items-center justify-between gap-2.5"
					>
						<div>
							<h1 class="text-lg leading-6 font-medium">
								{doc.studio_name} · {doc.freelancer_name}
							</h1>
							<p class="num text-xs font-medium text-body">
								{doc.document_number} · {tr("Issued", "Terbit")}
								{fmtDateShort(doc.issued_at)}
							</p>
						</div>
						<span
							class="badge {doc.client_status === 'accepted'
								? 'tone-go'
								: doc.client_status === 'declined'
									? 'tone-bad'
									: 'tone-warn'}"
						>
							{doc.client_status === "accepted"
								? tr("Approved", "Disetujui")
								: doc.client_status === "declined"
									? tr(
											"Discussion Requested",
											"Minta Diskusi",
										)
									: tr(
											"Pending Approval",
											"Menunggu Persetujuan",
										)}
						</span>
					</div>

					<div class="inset mt-5 px-4 py-3.5">
						<div
							class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1"
						>
							<h2 class="text-[15px] font-medium">
								{doc.project_title}
							</h2>
							<span class="text-[13px] text-body">
								{doc.client_name}
							</span>
						</div>
						<p
							class="num mt-1.5 text-xs leading-5 font-medium text-body"
						>
							{tr("Initial Contract:", "Kontrak Awal:")}
							{formatRupiah(doc.contract_value)} · {tr(
								"Revision Quota:",
								"Kuota Revisi:",
							)}
							{doc.revisions_used}/{doc.revision_quota}
							{tr("Used", "Terpakai")} · {tr(
								"Initial Deadline:",
								"Deadline Awal:",
							)}
							{fmtDayMonth(doc.initial_deadline)}
						</p>
					</div>

					<h2 class="mt-5 text-[15px] font-medium">
						{tr("Additional Request", "Permintaan Tambahan")}
					</h2>
					<p class="mt-2 text-[15px] leading-snug text-body">
						{doc.summary}
					</p>

					<dl class="mt-3 grid gap-3.5 sm:grid-cols-2">
						<div class="inset px-4 py-3">
							<dt class="text-[13px] text-body">
								{tr("Additional Fee", "Biaya Tambahan")}
							</dt>
							<dd class="num text-[22px] leading-7 text-brand">
								{formatRupiah(doc.additional_fee)}
							</dd>
							<dd class="mt-0.5 text-[13px] text-body">
								{tr(
									`Est. ±${doc.estimated_hours} work hours`,
									`Estimasi ±${doc.estimated_hours} jam kerja`,
								)}
							</dd>
						</div>
						<div class="inset px-4 py-3">
							<dt class="text-[13px] text-body">
								{tr(
									"Deadline Adjustment",
									"Penyesuaian Deadline",
								)}
							</dt>
							<dd class="num text-[22px] leading-7">
								{fmtDateShort(doc.proposed_deadline)}
							</dd>
							<dd class="mt-0.5 text-[13px] text-body">
								{tr("From", "Dari")}
								{fmtDayMonth(
									doc.initial_deadline,
								)}{doc.delay_days > 0
									? ` (+${doc.delay_days} ${tr(doc.delay_days === 1 ? "day" : "days", "hari")})`
									: ""}
							</dd>
						</div>
					</dl>

					<p class="mt-3 text-[13px] text-body">
						{tr("Payment terms:", "Syarat pembayaran:")}
						{doc.payment_terms}
					</p>

					<input
						type="text"
						bind:value={note}
						placeholder={tr(
							"Note for freelancer (optional)...",
							"Catatan untuk freelancer (opsional)...",
						)}
						aria-label={tr(
							"Note for freelancer",
							"Catatan untuk freelancer",
						)}
						class="field mt-5 py-2.5"
					/>

					<div class="mt-5 flex flex-col-reverse gap-2.5 sm:flex-row">
						<a
							href={apiUrl(doc.pdf_url)}
							target="_blank"
							rel="noreferrer"
							class="btn btn-outline"
						>
							{tr("Download PDF", "Unduh PDF")}
						</a>
						<button
							type="button"
							disabled={submitting}
							onclick={() => respond("declined")}
							class="btn btn-quiet"
						>
							{tr("Request Discussion", "Minta Diskusi")}
						</button>
						<button
							type="button"
							disabled={submitting}
							onclick={() => respond("accepted")}
							class="btn btn-primary flex-1 py-2.5 sm:py-2"
						>
							{submitting
								? tr("Saving...", "Menyimpan...")
								: tr(
										"Approve Fee & Deadline",
										"Setuju Biaya & Deadline",
									)}
						</button>
					</div>
				</section>

				<aside class="rounded-3xl bg-surface border border-transparent dark:border-line p-5 sm:p-6">
					{#if doc.client_status === "accepted"}
						<div class="flex items-center justify-between gap-2">
							<h2 class="card-title">
								{tr("Receipt", "Tanda Terima")}
							</h2>
							<span class="badge tone-brand">Confirmed</span>
						</div>
						<div
							class="mt-4 rounded-2xl bg-ok-soft px-4 py-3 text-ok"
							role="status"
						>
							<p
								class="flex items-center gap-1.5 text-base font-medium"
							>
								<Icon
									name="check"
									class="h-4 w-4"
									stroke={2.4}
								/>{tr(
									"Approval Recorded",
									"Persetujuan Tercatat",
								)}
							</p>
							<p class="num text-xs">
								{fmtDateTime(doc.client_responded_at)}
							</p>
						</div>
					{:else}
						<div class="flex items-center justify-between gap-2">
							<h2 class="card-title">
								{tr(
									"Approval Summary",
									"Ringkasan Persetujuan",
								)}
							</h2>
							<span
								class="badge {doc.client_status === 'declined'
									? 'tone-bad'
									: 'tone-brand'}"
							>
								{doc.client_status === "declined"
									? tr("In Discussion", "Didiskusikan")
									: tr("Not yet approved", "Belum disetujui")}
							</span>
						</div>
						<p
							class="mt-4 rounded-2xl bg-field px-4 py-3 text-[13px] leading-snug text-body"
						>
							{doc.client_status === "declined"
								? tr(
										"Your discussion request has been forwarded to the freelancer. You can still approve anytime.",
										"Permintaan diskusi sudah diteruskan ke freelancer. Kamu masih bisa menyetujui kapan saja.",
									)
								: tr(
										"Additional work will only begin after you approve this fee and deadline.",
										"Pengerjaan tambahan baru dimulai setelah kamu menyetujui biaya dan deadline ini.",
									)}
						</p>
					{/if}

					<dl class="inset mt-4 space-y-2 px-3.5 py-3 text-[13px]">
						<div class="flex justify-between gap-3">
							<dt class="text-body">
								{tr("Document", "Dokumen")}
							</dt>
							<dd class="num">{doc.document_number}</dd>
						</div>
						<div class="flex justify-between gap-3">
							<dt class="text-body">
								{doc.client_status === "accepted"
									? tr("Approved Fee", "Biaya Disetujui")
									: tr("Additional Fee", "Biaya Tambahan")}
							</dt>
							<dd class="num text-sm text-brand">
								{formatRupiah(doc.additional_fee)}
							</dd>
						</div>
						<div class="flex justify-between gap-3">
							<dt class="text-body">
								{tr("New Deadline", "Deadline Baru")}
							</dt>
							<dd class="num">
								{fmtDateShort(doc.proposed_deadline)}
							</dd>
						</div>
					</dl>
					{#if doc.client_note}
						<p class="mt-3 text-[13px] text-body">
							<span class="font-medium text-ink">
								{tr("Note:", "Catatan:")}
							</span>
							"{doc.client_note}"
						</p>
					{/if}
					{#if doc.client_status === "accepted"}
						<a
							href={apiUrl(doc.pdf_url)}
							target="_blank"
							rel="noreferrer"
							class="btn btn-outline mt-4 w-full"
						>
							{tr("Download PDF Again", "Unduh Ulang PDF")}
						</a>
					{/if}
				</aside>
			</div>
		{/if}
	</main>
</div>
