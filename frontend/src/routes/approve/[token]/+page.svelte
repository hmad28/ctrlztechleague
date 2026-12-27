<script lang="ts">
	import { page } from '$app/state';
	import Logo from '#lib/components/Logo.svelte';
	import { api, apiUrl } from '#lib/api.ts';
	import {
		formatDateDayMonth,
		formatDateShort,
		formatDateTimeWIB,
		formatRupiah
	} from '#lib/format.ts';
	import type { PublicApprovalView } from '#lib/types.ts';

	const token = $derived(page.params.token);

	let doc = $state<PublicApprovalView | null>(null);
	let loading = $state(true);
	let errorMsg = $state('');
	let note = $state('');
	let submitting = $state(false);

	$effect(() => {
		const t = token;
		if (t) load(t);
	});

	async function load(t: string) {
		loading = true;
		errorMsg = '';
		try {
			doc = await api<PublicApprovalView>(`/api/public/approve/${t}`);
		} catch (e) {
			errorMsg = e instanceof Error ? e.message : 'Tautan tidak ditemukan.';
		} finally {
			loading = false;
		}
	}

	async function respond(action: 'accepted' | 'declined') {
		if (!doc || !token) return;
		submitting = true;
		try {
			doc = await api<PublicApprovalView>(`/api/public/approve/${token}`, {
				method: 'POST',
				body: JSON.stringify({ action, note })
			});
		} catch (e) {
			errorMsg = e instanceof Error ? e.message : 'Gagal mengirim persetujuan.';
		} finally {
			submitting = false;
		}
	}
</script>

<div class="min-h-screen bg-[#F5F7FA]">
	<!-- Clean Header -->
	<header class="border-b border-[#E5E9F2] bg-white">
		<div class="mx-auto flex max-w-5xl items-center justify-between gap-2 px-4 py-3.5 sm:px-6">
			<div class="flex items-center gap-4">
				<a href="/">
					<Logo />
				</a>
				<span class="hidden border-l border-slate-200 pl-4 text-xs font-medium text-slate-500 sm:inline">
					Halaman Persetujuan Klien
				</span>
			</div>
			<span class="shrink-0 whitespace-nowrap rounded-full bg-[#EFF6FF] px-2.5 py-1 text-[10px] font-bold text-[#1D63ED] sm:px-3.5 sm:text-[11px]">
				Tanpa Login · Dokumen Resmi
			</span>
		</div>
	</header>

	<main class="mx-auto max-w-5xl px-4 py-8 sm:px-6 sm:py-12">
		{#if loading}
			<div class="mx-auto h-96 max-w-[640px] animate-pulse rounded-3xl bg-slate-200/70"></div>
		{:else if errorMsg || !doc}
			<div class="card-surface mx-auto max-w-[520px] p-10 text-center">
				<p class="text-4xl font-extrabold text-[#1D63ED]">404</p>
				<h1 class="mt-2 text-lg font-extrabold text-[#0F172A]">Tautan Persetujuan Tidak Ditemukan</h1>
				<p class="mt-2 text-xs text-slate-500">
					{errorMsg || 'Tautan mungkin sudah kedaluwarsa atau salah ketik. Hubungi freelancer terkait untuk tautan terbaru.'}
				</p>
				<a href="/" class="mt-5 inline-block rounded-full bg-[#1D63ED] px-6 py-2.5 text-xs font-semibold text-white">
					Kembali ke Takar.in
				</a>
			</div>
		{:else}
			<div class="grid items-start gap-6 lg:grid-cols-12">
				<!-- Main Approval Document -->
				<div class="card-surface p-6 sm:p-7 lg:col-span-7">
					<div class="flex flex-wrap items-start justify-between gap-2">
						<div>
							<h1 class="text-lg font-extrabold text-[#0F172A]">
								{doc.studio_name} · {doc.freelancer_name}
							</h1>
							<p class="mt-0.5 font-mono text-[11px] text-slate-500">
								{doc.document_number} · Terbit {formatDateShort(doc.issued_at)}
							</p>
						</div>
						<span
							class="rounded-full px-3 py-1 text-[11px] font-bold {doc.client_status === 'accepted'
								? 'bg-emerald-50 text-emerald-700'
								: doc.client_status === 'declined'
									? 'bg-rose-50 text-rose-600'
									: 'bg-amber-50 text-amber-700'}"
						>
							{doc.client_status === 'accepted'
								? '✓ Disetujui'
								: doc.client_status === 'declined'
									? 'Minta Diskusi'
									: 'Menunggu Persetujuan'}
						</span>
					</div>

					<!-- Project Context Box -->
					<div class="mt-5 rounded-2xl border border-[#E5E9F2] bg-[#F8FAFC] p-4">
						<div class="flex flex-wrap items-center justify-between gap-2">
							<p class="text-sm font-bold text-[#0F172A]">{doc.project_title}</p>
							<span class="text-xs font-medium text-slate-500">{doc.client_name}</span>
						</div>
						<p class="mt-1.5 font-mono text-[11px] text-slate-500">
							Kontrak Awal: {formatRupiah(doc.contract_value)} · Kuota Revisi: {doc.revisions_used}/{doc.revision_quota} Terpakai · Deadline Awal: {formatDateDayMonth(doc.initial_deadline)}
						</p>
					</div>

					<!-- Summary -->
					<div class="mt-6">
						<h2 class="text-xs font-extrabold text-[#0F172A]">Permintaan Tambahan</h2>
						<p class="mt-1.5 text-sm leading-relaxed text-slate-600">{doc.summary}</p>
					</div>

					<!-- Fee & Deadline Cards -->
					<div class="mt-5 grid gap-3 sm:grid-cols-2">
						<div class="rounded-2xl border border-[#E5E9F2] p-4">
							<p class="text-[11px] text-slate-500">Biaya Tambahan</p>
							<p class="mt-1 font-mono text-xl font-extrabold text-[#1D63ED] tabular-nums sm:text-2xl">
								{formatRupiah(doc.additional_fee)}
							</p>
							<p class="mt-1 text-[11px] text-slate-400">Estimasi ±{doc.estimated_hours} jam kerja</p>
						</div>
						<div class="rounded-2xl border border-[#E5E9F2] p-4">
							<p class="text-[11px] text-slate-500">Penyesuaian Deadline</p>
							<p class="mt-1 font-mono text-xl font-extrabold text-[#0F172A] tabular-nums sm:text-2xl">
								{formatDateShort(doc.proposed_deadline)}
							</p>
							<p class="mt-1 text-[11px] text-slate-400">
								Dari {formatDateDayMonth(doc.initial_deadline)}{doc.delay_days > 0 ? ` (+${doc.delay_days} hari)` : ''}
							</p>
						</div>
					</div>

					<p class="mt-5 text-[11px] text-slate-500">
						Syarat pembayaran: {doc.payment_terms}
					</p>

					<input
						type="text"
						bind:value={note}
						placeholder="Catatan untuk freelancer (opsional)..."
						class="mt-4 w-full rounded-xl border border-[#E5E9F2] bg-slate-50 px-4 py-2.5 text-xs outline-none focus:border-[#1D63ED] focus:bg-white"
					/>

					<div class="mt-5 flex flex-col gap-2.5 sm:flex-row">
						<a
							href={apiUrl(doc.pdf_url)}
							target="_blank"
							rel="noreferrer"
							class="rounded-full border border-[#1D63ED]/40 px-5 py-2.5 text-center text-xs font-bold text-[#1D63ED] hover:bg-blue-50"
						>
							Unduh PDF
						</a>
						<button
							type="button"
							disabled={submitting}
							onclick={() => respond('declined')}
							class="rounded-full border border-[#E5E9F2] bg-white px-5 py-2.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
						>
							Minta Diskusi
						</button>
						<button
							type="button"
							disabled={submitting}
							onclick={() => respond('accepted')}
							class="flex-1 rounded-full bg-[#1D63ED] px-6 py-2.5 text-xs font-bold text-white shadow-sm hover:bg-[#1752C7] disabled:opacity-60"
						>
							{submitting ? 'Menyimpan...' : 'Setuju Biaya & Deadline'}
						</button>
					</div>
				</div>

				<!-- Right Confirmation State Card (PDF Page 17) -->
				<aside class="card-surface p-6 lg:col-span-5">
					<div class="flex items-center justify-between gap-2">
						<h2 class="text-sm font-extrabold text-[#0F172A]">State: Setelah Disetujui</h2>
						<span class="rounded-full bg-blue-50 px-2.5 py-0.5 text-[10px] font-bold text-[#1D63ED]">
							{doc.client_status === 'accepted' ? 'Confirmed' : 'Pratinjau'}
						</span>
					</div>

					<div class="mt-4 rounded-2xl bg-emerald-50 p-4">
						<p class="text-sm font-extrabold text-emerald-700">✓ Persetujuan Tercatat</p>
						<p class="mt-1 font-mono text-[11px] font-semibold text-emerald-600">
							{doc.client_responded_at ? formatDateTimeWIB(doc.client_responded_at) : 'Menunggu klik persetujuan klien'}
						</p>
					</div>

					<div class="mt-5 space-y-3 text-xs">
						<div class="flex justify-between">
							<span class="text-slate-500">Dokumen</span>
							<span class="font-mono font-bold text-[#0F172A]">{doc.document_number}</span>
						</div>
						<div class="flex justify-between">
							<span class="text-slate-500">Biaya Disetujui</span>
							<span class="font-mono font-bold text-[#1D63ED]">{formatRupiah(doc.additional_fee)}</span>
						</div>
						<div class="flex justify-between">
							<span class="text-slate-500">Deadline Baru</span>
							<span class="font-mono font-bold text-[#0F172A]">{formatDateShort(doc.proposed_deadline)}</span>
						</div>
						{#if doc.client_note}
							<div class="rounded-xl bg-slate-50 p-3 text-[11px] text-slate-600">
								<strong>Catatan:</strong> "{doc.client_note}"
							</div>
						{/if}
					</div>

					<a
						href={apiUrl(doc.pdf_url)}
						target="_blank"
						rel="noreferrer"
						class="mt-6 block w-full rounded-full border border-[#1D63ED]/50 py-2.5 text-center text-xs font-bold text-[#1D63ED] hover:bg-blue-50"
					>
						Unduh Ulang PDF
					</a>
				</aside>
			</div>
		{/if}
	</main>
</div>
