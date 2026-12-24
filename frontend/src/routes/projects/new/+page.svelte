<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import AppShell from '#lib/components/AppShell.svelte';
	import { api } from '#lib/api.ts';
	import type { Project, RateCard, ScopeExtractionResult } from '#lib/types.ts';

	let rateCards = $state<RateCard[]>([]);
	let selectedRateCardId = $state<number | null>(null);
	let title = $state('Video Company Profile (60 Detik)');
	let clientName = $state('PT Nusantara (Fiktif)');
	let clientWhatsApp = $state('6281200000002');
	let contractValue = $state(3000000);
	let initialDeadline = $state('2026-12-28');
	let rawBrief = $state(
		'Deal Rp3.000.000 untuk 1 video company profile 60 dtk (16:9), color grading, maks 2x revisi minor. Di luar scope: syuting ulang, scene baru, format Reels/TikTok.'
	);

	// Step 2 extracted fields
	let deliverables = $state<string[]>([
		'Video Compro 60s (16:9)',
		'Color Grading & Mixing',
		'Musik Bebas Royalti'
	]);
	let exclusions = $state<string[]>([
		'Penambahan scene baru',
		'Format vertikal Reels/TikTok',
		'Voice over tambahan'
	]);
	let revisionQuota = $state(2);
	let newDeliverable = $state('');
	let newExclusion = $state('');
	let addingDeliverable = $state(false);
	let addingExclusion = $state(false);

	let extracting = $state(false);
	let extractedOnce = $state(false);
	let saving = $state(false);
	let extractSource = $state('');
	let errorMsg = $state('');

	onMount(async () => {
		try {
			const res = await api<{ rate_cards: RateCard[] }>('/api/rate-cards');
			rateCards = res.rate_cards;
			const def = rateCards.find((r) => r.is_default) ?? rateCards[0];
			if (def) selectedRateCardId = def.id;
		} catch {
			// graceful
		}
	});

	const selectedRC = $derived(rateCards.find((r) => r.id === selectedRateCardId) ?? null);

	function fillQuickExample() {
		title = 'Video Company Profile (60 Detik)';
		clientName = 'PT Nusantara (Fiktif)';
		clientWhatsApp = '6281200000002';
		contractValue = 3000000;
		initialDeadline = '2026-12-28';
		rawBrief =
			'Deal Rp3.000.000 untuk 1 video company profile 60 detik (16:9), color grading & mixing, musik bebas royalti, maks 2x revisi minor. Di luar scope: penambahan scene baru, format vertikal Reels/TikTok, voice over tambahan.';
	}

	async function handleFileUpload(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		if (file.type.startsWith('text/') || file.name.endsWith('.txt') || file.name.endsWith('.md')) {
			rawBrief = await file.text();
		} else {
			rawBrief = `[Lampiran: ${file.name}]\n` + rawBrief;
		}
	}

	async function runExtractScope() {
		errorMsg = '';
		extracting = true;
		try {
			const res = await api<{ extraction: ScopeExtractionResult }>('/api/projects/extract-scope', {
				method: 'POST',
				body: JSON.stringify({
					raw_brief: rawBrief,
					contract_value: Number(contractValue),
					category: selectedRC?.service_name ?? 'Video Editing'
				})
			});
			deliverables = res.extraction.deliverables;
			exclusions = res.extraction.exclusions;
			revisionQuota = res.extraction.revision_quota || 2;
			if (res.extraction.initial_deadline) {
				initialDeadline = res.extraction.initial_deadline;
			}
			extractSource = res.extraction.source;
			extractedOnce = true;
		} catch (e) {
			errorMsg = e instanceof Error ? e.message : 'Gagal mengekstrak scope.';
		} finally {
			extracting = false;
		}
	}

	function addDeliverable() {
		const v = newDeliverable.trim();
		if (v) deliverables = [...deliverables, v];
		newDeliverable = '';
		addingDeliverable = false;
	}

	function addExclusion() {
		const v = newExclusion.trim();
		if (v) exclusions = [...exclusions, v];
		newExclusion = '';
		addingExclusion = false;
	}

	async function saveProject() {
		errorMsg = '';
		saving = true;
		try {
			const created = await api<Project>('/api/projects', {
				method: 'POST',
				body: JSON.stringify({
					rate_card_id: selectedRateCardId,
					title,
					client_name: clientName,
					client_whatsapp: clientWhatsApp,
					category: selectedRC?.service_name ?? 'Video Editing',
					raw_brief: rawBrief,
					deliverables,
					exclusions,
					revision_quota: revisionQuota,
					contract_value: Number(contractValue),
					initial_deadline: initialDeadline
				})
			});
			await goto(`/projects/${created.slug || created.id}`);
		} catch (e) {
			errorMsg = e instanceof Error ? e.message : 'Gagal menyimpan proyek.';
		} finally {
			saving = false;
		}
	}
</script>

<AppShell breadcrumb="Dashboard / Proyek Baru">
	<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
		<div>
			<h1 class="text-2xl font-extrabold tracking-tight text-[#0F172A] sm:text-3xl">
				Buat Proyek &amp; Kunci Scope
			</h1>
			<p class="mt-1 text-xs text-slate-500 sm:text-sm">
				Ekstrak brief dengan AI, lalu kunci batas scope sebelum proyek berjalan.
			</p>
		</div>
		<a
			href="/projects"
			class="inline-flex w-fit items-center rounded-full border border-[#1D63ED]/40 bg-white px-5 py-2 text-xs font-semibold text-[#1D63ED] hover:bg-blue-50"
		>
			← Kembali ke Daftar Proyek
		</a>
	</div>

	<!-- Step Progress Header -->
	<div class="mt-6 grid gap-4 md:grid-cols-2">
		<div class="card-surface-sm p-4">
			<div class="flex items-center justify-between gap-3">
				<div class="flex items-center gap-3">
					<span class="flex h-8 w-8 items-center justify-center rounded-xl bg-[#1D63ED] text-xs font-bold text-white">1</span>
					<div>
						<p class="text-xs font-bold text-[#0F172A]">Input Kesepakatan Awal</p>
						<p class="text-[11px] text-slate-500">Isi deal awal dan tempel brief klien</p>
					</div>
				</div>
				<span class="rounded-full bg-blue-50 px-2.5 py-1 text-[10px] font-bold text-[#1D63ED]">Langkah Aktif</span>
			</div>
			<div class="mt-3 h-1 w-full rounded-full bg-slate-100">
				<div class="h-full w-full rounded-full bg-[#1D63ED]"></div>
			</div>
		</div>

		<div class="card-surface-sm p-4">
			<div class="flex items-center justify-between gap-3">
				<div class="flex items-center gap-3">
					<span
						class="flex h-8 w-8 items-center justify-center rounded-xl text-xs font-bold {extractedOnce
							? 'bg-[#1D63ED] text-white'
							: 'bg-slate-100 text-slate-500'}"
					>
						2
					</span>
					<div>
						<p class="text-xs font-bold text-[#0F172A]">Verifikasi Scope AI (Approval Gate)</p>
						<p class="text-[11px] text-slate-500">Tinjau deliverables, kuota, dan exclusions</p>
					</div>
				</div>
				<span class="rounded-full bg-blue-50 px-2.5 py-1 text-[10px] font-bold text-[#1D63ED]">Konfirmasi Scope</span>
			</div>
			<div class="mt-3 h-1 w-full rounded-full bg-slate-100">
				<div class="h-full rounded-full bg-[#1D63ED] transition-all" style="width: {extractedOnce ? '100%' : '35%'}"></div>
			</div>
		</div>
	</div>

	{#if errorMsg}
		<div class="mt-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-xs text-rose-700">
			{errorMsg}
		</div>
	{/if}

	<!-- Main 2-Column Wizard -->
	<div class="mt-5 grid gap-5 lg:grid-cols-12">
		<!-- Step 1 Form -->
		<section class="card-surface p-5 sm:p-6 lg:col-span-7">
			<div class="mb-5 flex items-center justify-between gap-2">
				<div>
					<p class="text-[10px] font-bold uppercase tracking-wider text-[#1D63ED]">LANGKAH 1</p>
					<h2 class="text-lg font-extrabold text-[#0F172A]">Input Kesepakatan Awal</h2>
				</div>
				<span class="rounded-full bg-blue-50 px-3 py-1 text-[11px] font-semibold text-[#1D63ED]">
					{extracting ? 'Mengekstrak...' : 'Siap Ekstraksi'}
				</span>
			</div>

			<div class="grid gap-4 sm:grid-cols-2">
				<div>
					<label for="rcSelect" class="mb-1.5 block text-xs font-semibold text-slate-700">Pilih Jasa / Rate Card</label>
					<select
						id="rcSelect"
						bind:value={selectedRateCardId}
						class="w-full rounded-xl border border-[#E5E9F2] bg-white px-3.5 py-2.5 text-xs font-medium outline-none focus:border-[#1D63ED]"
					>
						{#each rateCards as rc}
							<option value={rc.id}>
								{rc.service_name} ({rc.pricing_mode === 'complexity_percent'
									? `Bobot ${rc.rules.minor_pct}/${rc.rules.moderate_pct}/${rc.rules.major_pct}%`
									: rc.pricing_mode === 'complexity_flat'
										? 'Flat Tier'
										: `Rp${rc.rules.hourly_rate}/jam`})
							</option>
						{/each}
					</select>
				</div>
				<div>
					<label for="projTitle" class="mb-1.5 block text-xs font-semibold text-slate-700">Nama Proyek</label>
					<input
						id="projTitle"
						type="text"
						bind:value={title}
						class="w-full rounded-xl border border-[#E5E9F2] bg-white px-3.5 py-2.5 text-xs outline-none focus:border-[#1D63ED]"
					/>
				</div>
				<div>
					<label for="clientName" class="mb-1.5 block text-xs font-semibold text-slate-700">Nama Klien</label>
					<input
						id="clientName"
						type="text"
						bind:value={clientName}
						class="w-full rounded-xl border border-[#E5E9F2] bg-white px-3.5 py-2.5 text-xs outline-none focus:border-[#1D63ED]"
					/>
				</div>
				<div>
					<label for="clientWA" class="mb-1.5 block text-xs font-semibold text-slate-700">WhatsApp Klien (Opsional)</label>
					<input
						id="clientWA"
						type="text"
						bind:value={clientWhatsApp}
						class="w-full rounded-xl border border-[#E5E9F2] bg-white px-3.5 py-2.5 font-mono text-xs outline-none focus:border-[#1D63ED]"
					/>
				</div>
				<div>
					<label for="contractVal" class="mb-1.5 block text-xs font-semibold text-slate-700">Nilai Kontrak Awal</label>
					<div class="relative">
						<span class="pointer-events-none absolute inset-y-0 left-3.5 flex items-center text-xs font-semibold text-slate-400">Rp</span>
						<input
							id="contractVal"
							type="number"
							min="0"
							step="50000"
							bind:value={contractValue}
							class="w-full rounded-xl border border-[#E5E9F2] bg-white py-2.5 pr-3.5 pl-9 font-mono text-xs font-bold outline-none focus:border-[#1D63ED]"
						/>
					</div>
				</div>
				<div>
					<label for="deadline" class="mb-1.5 block text-xs font-semibold text-slate-700">Deadline Awal</label>
					<input
						id="deadline"
						type="date"
						bind:value={initialDeadline}
						class="w-full rounded-xl border border-[#E5E9F2] bg-white px-3.5 py-2.5 font-mono text-xs outline-none focus:border-[#1D63ED]"
					/>
				</div>
			</div>

			<div class="mt-4">
				<div class="mb-1.5 flex items-center justify-between gap-2">
					<label for="rawBrief" class="text-xs font-semibold text-slate-700">Tempel Chat Deal Awal / Brief Proyek</label>
					<button
						type="button"
						onclick={fillQuickExample}
						class="rounded-full bg-blue-50 px-3 py-1 text-[11px] font-semibold text-[#1D63ED] hover:bg-blue-100"
					>
						✦ Isi Contoh Teks Cepat
					</button>
				</div>
				<div class="rounded-2xl border border-[#E5E9F2] bg-[#F8FAFC] p-3 focus-within:border-[#1D63ED] focus-within:bg-white">
					<textarea
						id="rawBrief"
						rows="4"
						bind:value={rawBrief}
						class="w-full resize-none bg-transparent text-xs leading-relaxed text-slate-700 outline-none"
					></textarea>
					<label class="mt-2 inline-flex cursor-pointer items-center gap-1.5 text-[11px] font-medium text-slate-500 hover:text-[#1D63ED]">
						<span>↑ Seret file brief (.pdf, .txt)</span>
						<input type="file" accept=".txt,.md,.pdf" class="hidden" onchange={handleFileUpload} />
					</label>
				</div>
			</div>

			<div class="mt-5 flex flex-col-reverse gap-2.5 sm:flex-row sm:items-center sm:justify-between">
				<a href="/projects" class="rounded-full border border-[#E5E9F2] px-5 py-2.5 text-center text-xs font-semibold text-slate-600 hover:bg-slate-50">
					Batal
				</a>
				<button
					type="button"
					onclick={runExtractScope}
					disabled={extracting}
					class="rounded-full bg-[#1D63ED] px-6 py-2.5 text-xs font-semibold text-white shadow-sm hover:bg-[#1752C7] disabled:opacity-60"
				>
					{extracting ? 'Menjalankan extract_scope...' : 'Ekstrak Scope dengan Agen AI'}
				</button>
			</div>
		</section>

		<!-- Step 2 Verification Panel -->
		<section class="card-surface flex flex-col p-5 sm:p-6 lg:col-span-5">
			<div class="mb-4 flex items-center justify-between gap-2">
				<div>
					<p class="text-[10px] font-bold uppercase tracking-wider text-[#1D63ED]">LANGKAH 2</p>
					<h2 class="text-lg font-extrabold text-[#0F172A]">Verifikasi Scope AI</h2>
				</div>
				<span class="rounded-full bg-emerald-50 px-3 py-1 text-[11px] font-semibold text-emerald-700">
					✓ Konfirmasi Scope
				</span>
			</div>

			<div class="rounded-xl bg-[#EFF6FF] px-3.5 py-2.5 text-[11px] text-slate-600">
				<code class="font-mono font-semibold text-[#1D63ED]">extract_scope</code>
				<span class="ml-1.5">
					Edit hasil ekstraksi sebelum scope dikunci.{extractSource ? ` (${extractSource})` : ''}
				</span>
			</div>

			<!-- Deliverables -->
			<div class="mt-5">
				<div class="mb-2 flex items-center justify-between">
					<span class="text-xs font-bold text-[#0F172A]">Daftar Deliverables (Dalam Deal)</span>
					<button type="button" onclick={() => (addingDeliverable = !addingDeliverable)} class="text-xs font-semibold text-[#1D63ED]">
						+ Tambah
					</button>
				</div>
				<div class="flex flex-wrap gap-2">
					{#each deliverables as d, i}
						<span class="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 px-3 py-1 text-[11px] font-semibold text-emerald-700">
							{d}
							<button
								type="button"
								onclick={() => (deliverables = deliverables.filter((_, idx) => idx !== i))}
								class="text-emerald-500 hover:text-emerald-900"
								aria-label="Hapus deliverable"
							>
								×
							</button>
						</span>
					{/each}
				</div>
				{#if addingDeliverable}
					<div class="mt-2 flex gap-2">
						<input
							type="text"
							bind:value={newDeliverable}
							placeholder="Tambah deliverable..."
							class="flex-1 rounded-xl border border-[#E5E9F2] px-3 py-1.5 text-xs outline-none focus:border-[#1D63ED]"
							onkeydown={(e) => e.key === 'Enter' && addDeliverable()}
						/>
						<button type="button" onclick={addDeliverable} class="rounded-xl bg-[#1D63ED] px-3 py-1.5 text-xs font-semibold text-white">
							OK
						</button>
					</div>
				{/if}
			</div>

			<!-- Revision Quota Stepper -->
			<div class="mt-5 flex items-center justify-between rounded-2xl border border-[#E5E9F2] p-3.5">
				<div>
					<p class="text-xs font-bold text-[#0F172A]">Kuota Revisi Maksimal</p>
					<p class="text-[11px] text-slate-500">Di atas kuota = Change Order</p>
				</div>
				<div class="flex items-center gap-2 rounded-full bg-slate-50 px-2 py-1 border border-[#E5E9F2]">
					<button
						type="button"
						onclick={() => (revisionQuota = Math.max(0, revisionQuota - 1))}
						class="flex h-7 w-7 items-center justify-center rounded-full bg-white text-sm font-bold text-slate-700 shadow-2xs"
					>
						-
					</button>
					<span class="w-6 text-center font-mono text-sm font-extrabold text-[#0F172A]">{revisionQuota}</span>
					<button
						type="button"
						onclick={() => (revisionQuota += 1)}
						class="flex h-7 w-7 items-center justify-center rounded-full bg-white text-sm font-bold text-[#1D63ED] shadow-2xs"
					>
						+
					</button>
				</div>
			</div>

			<!-- Exclusions -->
			<div class="mt-5">
				<div class="mb-2 flex items-center justify-between">
					<span class="text-xs font-bold text-[#0F172A]">Di Luar Kesepakatan (Exclusions)</span>
					<button type="button" onclick={() => (addingExclusion = !addingExclusion)} class="text-xs font-semibold text-[#1D63ED]">
						+ Tambah
					</button>
				</div>
				<div class="flex flex-wrap gap-2">
					{#each exclusions as ex, i}
						<span class="inline-flex items-center gap-1.5 rounded-full bg-amber-50 px-3 py-1 text-[11px] font-semibold text-amber-800">
							{ex}
							<button
								type="button"
								onclick={() => (exclusions = exclusions.filter((_, idx) => idx !== i))}
								class="text-amber-500 hover:text-amber-900"
								aria-label="Hapus exclusion"
							>
								×
							</button>
						</span>
					{/each}
				</div>
				{#if addingExclusion}
					<div class="mt-2 flex gap-2">
						<input
							type="text"
							bind:value={newExclusion}
							placeholder="Tambah batasan exclusion..."
							class="flex-1 rounded-xl border border-[#E5E9F2] px-3 py-1.5 text-xs outline-none focus:border-[#1D63ED]"
							onkeydown={(e) => e.key === 'Enter' && addExclusion()}
						/>
						<button type="button" onclick={addExclusion} class="rounded-xl bg-[#1D63ED] px-3 py-1.5 text-xs font-semibold text-white">
							OK
						</button>
					</div>
				{/if}
			</div>

			<button
				type="button"
				onclick={saveProject}
				disabled={saving}
				class="mt-6 w-full rounded-full bg-[#1D63ED] py-3 text-xs font-bold text-white shadow-sm hover:bg-[#1752C7] disabled:opacity-60"
			>
				{saving ? 'Menyimpan...' : 'Simpan & Mulai Pantau Chat'}
			</button>
		</section>
	</div>

	<!-- Bottom Auto-Active Tools Card -->
	<section class="card-surface mt-5 p-5">
		<div class="mb-4 flex items-center justify-between gap-2">
			<div>
				<h3 class="text-sm font-bold text-[#0F172A]">Proteksi Agen AI yang Otomatis Aktif</h3>
				<p class="text-[11px] text-slate-500">Otomatis aktif setelah scope dikunci.</p>
			</div>
			<span class="rounded-full bg-blue-50 px-3 py-1 text-[11px] font-bold text-[#1D63ED]">3 Tool Aktif</span>
		</div>
		<div class="grid gap-3 md:grid-cols-3">
			{#each [
				{ code: 'classify_request', badge: 'Tool 01', cls: 'bg-blue-50 text-[#1D63ED]', title: 'Deteksi Chat Klien', desc: 'Deteksi chat IN_SCOPE & OUT_OF_SCOPE.' },
				{ code: 'estimate_cost + read_calendar', badge: 'Tool 02', cls: 'bg-sky-50 text-sky-700', title: 'Estimasi Tarif & Jadwal', desc: 'Hitung biaya Rate Card & jadwal kalender.' },
				{ code: 'approval_gate', badge: 'Approval Gate', cls: 'bg-emerald-50 text-emerald-700', title: 'Persetujuan Manusia', desc: 'Tunggu ACC sebelum PDF & link WA dibuat.' }
			] as item}
				<div class="rounded-2xl border border-[#E5E9F2] bg-[#F8FAFC] p-4">
					<div class="flex items-center justify-between gap-2">
						<code class="font-mono text-[11px] font-semibold text-[#1D63ED]">{item.code}</code>
						<span class="rounded-full px-2 py-0.5 text-[10px] font-bold {item.cls}">{item.badge}</span>
					</div>
					<p class="mt-2 text-xs font-bold text-[#0F172A]">{item.title}</p>
					<p class="mt-0.5 text-[11px] text-slate-500">{item.desc}</p>
				</div>
			{/each}
		</div>
	</section>
</AppShell>
