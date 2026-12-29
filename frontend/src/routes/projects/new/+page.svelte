<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import AppShell from '#lib/components/AppShell.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import { api, apiUpload } from '#lib/api.ts';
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
	let extractingBriefFile = $state(false);
	let briefFileStatus = $state('');
	let extractedOnce = $state(false);
	let saving = $state(false);
	let extractSource = $state('');
	let errorMsg = $state('');
	let pendingBriefFile = $state<File | null>(null);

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
		input.value = '';
		if (file.size > 5 * 1024 * 1024) {
			errorMsg = 'Ukuran file lampiran brief maksimal 5 MB.';
			return;
		}
		errorMsg = '';
		briefFileStatus = '';
		pendingBriefFile = file;
		if (file.type.startsWith('text/') || file.name.endsWith('.txt') || file.name.endsWith('.md')) {
			rawBrief = await file.text();
			briefFileStatus = '✓ Teks brief dimuat';
			return;
		}
		extractingBriefFile = true;
		try {
			const formData = new FormData();
			formData.append('file', file);
			const res = await apiUpload<{ filename: string; text: string; page_count: number }>(
				'/api/projects/extract-brief-file',
				formData
			);
			rawBrief = res.text;
			briefFileStatus = `✓ Teks PDF diekstrak (${res.page_count} hal)`;
		} catch (err) {
			errorMsg = err instanceof Error ? err.message : 'Gagal membaca isi file PDF.';
		} finally {
			extractingBriefFile = false;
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
			if (pendingBriefFile) {
				const formData = new FormData();
				formData.append('kind', 'brief');
				formData.append('file', pendingBriefFile);
				try {
					await apiUpload(`/api/projects/${created.id}/attachments`, formData);
				} catch {
					// Tetap lanjut ke workspace proyek bila R2 belum aktif di environment lokal.
				}
			}
			await goto(`/projects/${created.slug || created.id}`);
		} catch (e) {
			errorMsg = e instanceof Error ? e.message : 'Gagal menyimpan proyek.';
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head><title>Proyek Baru · Takar.in</title></svelte:head>

{#snippet stepCard(n: number, title: string, desc: string, badge: string, active: boolean, pct: number)}
	<div class="card rounded-[1.25rem] p-4">
		<div class="flex items-center gap-3">
			<span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full text-[13px] {active ? 'bg-brand text-white' : 'bg-track text-muted'}">{n}</span>
			<div class="min-w-0 flex-1">
				<p class="text-[15px] leading-5 font-medium">{title}</p>
				<p class="text-[13px] leading-4 text-muted">{desc}</p>
			</div>
			<span class="badge {active ? 'tone-accent' : 'tone-brand'}">{badge}</span>
		</div>
		<div class="mt-2.5 h-[5px] overflow-hidden rounded-full bg-track">
			<div class="h-full rounded-full transition-[width] duration-500 {active ? 'bg-brand' : 'bg-accent'}" style="width:{pct}%"></div>
		</div>
	</div>
{/snippet}

{#snippet chips(list: string[], tone: string, remove: (i: number) => void)}
	<div class="flex flex-wrap gap-2">
		{#each list as item, i}
			<span class="badge {tone}">
				{item}
				<button type="button" onclick={() => remove(i)} aria-label="Hapus {item}" class="-mr-1 rounded-full p-0.5 opacity-70 hover:opacity-100">
					<Icon name="close" class="h-2.5 w-2.5" stroke={3} />
				</button>
			</span>
		{/each}
	</div>
{/snippet}

<AppShell breadcrumb="Dashboard / Proyek Baru">
	<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
		<div>
			<h1 class="page-title">Buat Proyek &amp; <span class="text-brand">Kunci Scope</span></h1>
			<p class="mt-1 text-sm text-muted">Ekstrak brief dengan AI, lalu kunci batas scope sebelum proyek berjalan.</p>
		</div>
		<a href="/projects" class="btn btn-outline w-fit shrink-0">
			<Icon name="arrow" class="h-3 w-3 rotate-180" stroke={2.2} />Kembali ke Daftar Proyek
		</a>
	</div>

	<div class="mt-5 grid gap-3.5 md:grid-cols-2 lg:gap-5">
		{@render stepCard(1, 'Input Kesepakatan Awal', 'Isi deal awal dan tempel brief klien', extractedOnce ? 'Selesai' : 'Langkah Aktif', true, 100)}
		{@render stepCard(2, 'Verifikasi Scope AI (Approval Gate)', 'Tinjau deliverables, kuota, dan exclusions', 'Konfirmasi Scope', extractedOnce, extractedOnce ? 100 : 35)}
	</div>

	{#if errorMsg}
		<div role="alert" class="tone-bad mt-4 rounded-2xl px-4 py-3 text-sm">{errorMsg}</div>
	{/if}

	<div class="mt-3.5 grid gap-3.5 lg:mt-6 lg:gap-5 xl:grid-cols-[498fr_373fr]">
		<section class="card p-5 sm:p-6">
			<div class="mb-3 flex items-center justify-between gap-2">
				<div>
					<p class="num text-xs text-brand">LANGKAH 1</p>
					<h2 class="card-title text-lg">Input Kesepakatan Awal</h2>
				</div>
				<span class="badge tone-brand">{extracting ? 'Mengekstrak...' : 'Siap Ekstraksi'}</span>
			</div>

			<div class="grid gap-x-3.5 gap-y-3.5 sm:grid-cols-2">
				<div>
					<label for="rcSelect" class="label">Pilih Jasa / Rate Card</label>
					<div class="relative">
						<select id="rcSelect" bind:value={selectedRateCardId} class="field appearance-none pr-9">
							{#each rateCards as rc (rc.id)}
								<option value={rc.id}>
									{rc.service_name} ({rc.pricing_mode === 'complexity_percent'
										? `Bobot ${rc.rules.minor_pct}/${rc.rules.moderate_pct}/${rc.rules.major_pct}%`
										: rc.pricing_mode === 'complexity_flat'
											? 'Flat Tier'
											: `Rp${rc.rules.hourly_rate}/jam`})
								</option>
							{/each}
						</select>
						<Icon name="chevron" class="pointer-events-none absolute top-1/2 right-3 h-4 w-4 -translate-y-1/2 text-muted" />
					</div>
				</div>
				<div>
					<label for="projTitle" class="label">Nama Proyek</label>
					<input id="projTitle" type="text" bind:value={title} class="field" />
				</div>
				<div>
					<label for="clientName" class="label">Nama Klien</label>
					<input id="clientName" type="text" bind:value={clientName} class="field" />
				</div>
				<div>
					<label for="clientWA" class="label">WhatsApp Klien (Opsional)</label>
					<input id="clientWA" type="text" inputmode="tel" bind:value={clientWhatsApp} class="field num font-medium" />
				</div>
				<div>
					<label for="contractVal" class="label">Nilai Kontrak Awal</label>
					<div class="relative">
						<span class="num pointer-events-none absolute inset-y-0 left-3.5 flex items-center text-[13px] font-medium text-muted">Rp</span>
						<input
							id="contractVal"
							type="text"
							inputmode="numeric"
							value={Number(contractValue || 0).toLocaleString('id-ID')}
							oninput={(e) => {
								contractValue = Number(e.currentTarget.value.replace(/\D/g, ''));
								e.currentTarget.value = contractValue.toLocaleString('id-ID');
							}}
							class="field num pl-9 text-[15px] text-ink"
						/>
					</div>
				</div>
				<div>
					<label for="deadline" class="label">Deadline Awal</label>
					<input id="deadline" type="date" bind:value={initialDeadline} class="field num text-ink" />
				</div>
			</div>

			<div class="mt-4">
				<div class="mb-1.5 flex flex-wrap items-center justify-between gap-2">
					<label for="rawBrief" class="text-[13px] font-medium">Tempel Chat Deal Awal / Brief Proyek</label>
					<button type="button" onclick={fillQuickExample} class="badge tone-brand transition-colors hover:bg-[#dbe6fd]">✦ Isi Contoh Teks Cepat</button>
				</div>
				<div class="field py-3">
					<textarea id="rawBrief" rows="3" bind:value={rawBrief} class="w-full resize-none bg-transparent leading-snug text-body outline-none"></textarea>
					<div class="mt-1 flex flex-wrap items-center gap-2">
						<label class="inline-flex cursor-pointer items-center gap-1.5 text-[13px] text-muted hover:text-brand">
							<Icon name="arrow" class="h-3 w-3 -rotate-90" stroke={2} />
							{extractingBriefFile ? 'Membaca teks PDF...' : 'Seret file brief (.pdf, .txt)'}
							<input type="file" accept=".txt,.md,.pdf" disabled={extractingBriefFile} class="sr-only" onchange={handleFileUpload} />
						</label>
						{#if pendingBriefFile}
							<span class="badge tone-brand">
								{pendingBriefFile.name}
								<button
									type="button"
									onclick={() => {
										pendingBriefFile = null;
										briefFileStatus = '';
									}}
									aria-label="Hapus lampiran brief"
									class="-mr-1 rounded-full p-0.5 opacity-70 hover:opacity-100"
								>
									<Icon name="close" class="h-2.5 w-2.5" stroke={3} />
								</button>
							</span>
						{/if}
						{#if briefFileStatus}
							<span class="badge tone-ok">{briefFileStatus}</span>
						{/if}
					</div>
				</div>
			</div>

			<div class="mt-5 flex flex-col-reverse gap-2.5 sm:flex-row sm:items-center sm:justify-between">
				<a href="/projects" class="btn btn-quiet">Batal</a>
				<button type="button" onclick={runExtractScope} disabled={extracting} class="btn btn-primary px-5">
					{extracting ? 'Menjalankan extract_scope...' : 'Ekstrak Scope dengan Agen AI'}
				</button>
			</div>
		</section>

		<section class="card flex flex-col p-5 sm:p-6">
			<div class="mb-3 flex items-center justify-between gap-2">
				<div>
					<p class="num text-xs text-brand">LANGKAH 2</p>
					<h2 class="card-title text-lg">Verifikasi Scope AI</h2>
				</div>
				<span class="badge tone-ok"><Icon name="check" class="h-3 w-3" stroke={2.6} />Konfirmasi Scope</span>
			</div>

			<p class="rounded-xl bg-brand-soft px-3 py-2 text-[13px] text-brand-deep">
				<code class="num mr-1.5 text-xs text-brand">extract_scope</code>Edit hasil ekstraksi sebelum scope dikunci.{extractSource ? ` (${extractSource})` : ''}
			</p>

			<div class="mt-4">
				<div class="mb-1.5 flex items-center justify-between text-[13px] font-medium">
					<span>Daftar Deliverables (Dalam Deal)</span>
					<button type="button" onclick={() => (addingDeliverable = !addingDeliverable)} class="text-brand hover:underline">+ Tambah</button>
				</div>
				{@render chips(deliverables, 'tone-ok', (i) => (deliverables = deliverables.filter((_, idx) => idx !== i)))}
				{#if addingDeliverable}
					<div class="mt-2.5 flex gap-2">
						<input type="text" bind:value={newDeliverable} placeholder="Tambah deliverable..." aria-label="Deliverable baru" class="field" onkeydown={(e) => e.key === 'Enter' && addDeliverable()} />
						<button type="button" onclick={addDeliverable} class="btn btn-primary">OK</button>
					</div>
				{/if}
			</div>

			<div class="inset mt-4 flex items-center justify-between px-3.5 py-3">
				<div>
					<p class="text-[13px] font-medium">Kuota Revisi Maksimal</p>
					<p class="text-[13px] text-muted">Di atas kuota = Change Order</p>
				</div>
				<div class="flex items-center rounded-full border border-line bg-white px-1">
					<button type="button" onclick={() => (revisionQuota = Math.max(0, revisionQuota - 1))} aria-label="Kurangi kuota" class="h-8 w-7 text-lg text-muted hover:text-brand">-</button>
					<span class="w-6 text-center font-semibold" aria-live="polite">{revisionQuota}</span>
					<button type="button" onclick={() => (revisionQuota += 1)} aria-label="Tambah kuota" class="h-8 w-7 text-lg text-brand">+</button>
				</div>
			</div>

			<div class="mt-4 mb-6">
				<div class="mb-1.5 flex items-center justify-between text-[13px] font-medium">
					<span>Di Luar Kesepakatan (Exclusions)</span>
					<button type="button" onclick={() => (addingExclusion = !addingExclusion)} class="text-brand hover:underline">+ Tambah</button>
				</div>
				{@render chips(exclusions, 'tone-warn', (i) => (exclusions = exclusions.filter((_, idx) => idx !== i)))}
				{#if addingExclusion}
					<div class="mt-2.5 flex gap-2">
						<input type="text" bind:value={newExclusion} placeholder="Tambah batasan..." aria-label="Exclusion baru" class="field" onkeydown={(e) => e.key === 'Enter' && addExclusion()} />
						<button type="button" onclick={addExclusion} class="btn btn-primary">OK</button>
					</div>
				{/if}
			</div>

			<button type="button" onclick={saveProject} disabled={saving} class="btn btn-primary mt-auto w-full">
				{saving ? 'Menyimpan...' : 'Simpan & Mulai Pantau Chat'}
			</button>
		</section>
	</div>

	<section class="card mt-3.5 p-5 sm:p-6 lg:mt-6">
		<div class="mb-3 flex items-center justify-between gap-2">
			<div>
				<h2 class="card-title">Proteksi Agen AI yang Otomatis Aktif</h2>
				<p class="text-[13px] text-muted">Otomatis aktif setelah scope dikunci.</p>
			</div>
			<span class="badge tone-brand">3 Tool Aktif</span>
		</div>
		<div class="grid gap-3.5 md:grid-cols-3">
			{#each [
				{ code: 'classify_request', badge: 'Tool 01', cls: 'tone-accent', title: 'Deteksi Chat Klien', desc: 'Deteksi chat IN_SCOPE & OUT_OF_SCOPE.' },
				{ code: 'estimate_cost + read_calendar', badge: 'Tool 02', cls: 'tone-accent', title: 'Estimasi Tarif & Jadwal', desc: 'Hitung biaya Rate Card & jadwal kalender.' },
				{ code: 'approval_gate', badge: 'Approval Gate', cls: 'tone-ok', title: 'Persetujuan Manusia', desc: 'Tunggu ACC sebelum PDF & link WA dibuat.' }
			] as item (item.code)}
				<div class="inset px-4 py-3.5">
					<div class="flex items-center justify-between gap-2">
						<code class="num text-xs text-brand">{item.code}</code>
						<span class="badge px-2 py-0.5 {item.cls}">{item.badge}</span>
					</div>
					<p class="mt-2 text-[15px] font-medium">{item.title}</p>
					<p class="mt-0.5 text-[13px] text-muted">{item.desc}</p>
				</div>
			{/each}
		</div>
	</section>
</AppShell>
