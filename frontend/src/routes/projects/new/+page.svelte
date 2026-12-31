<script lang="ts">
	import { onMount } from "svelte";
	import { goto } from "$app/navigation";
	import AppShell from "#lib/components/AppShell.svelte";
	import Icon from "#lib/components/Icon.svelte";
	import { api, apiUpload } from "#lib/api.ts";
	import { i18n, tr } from "#lib/i18n.svelte.ts";
	import type {
		Project,
		RateCard,
		ScopeExtractionResult,
	} from "#lib/types.ts";

	let rateCards = $state<RateCard[]>([]);
	let selectedRateCardId = $state<number | null>(null);
	let title = $state("Video Company Profile (60 Detik)");
	let clientName = $state("PT Nusantara (Fiktif)");
	let clientWhatsApp = $state("6281200000002");
	let contractValue = $state(3000000);
	let initialDeadline = $state("2026-12-28");
	let rawBrief = $state(
		"Deal Rp3.000.000 untuk 1 video company profile 60 dtk (16:9), color grading, maks 2x revisi minor. Di luar scope: syuting ulang, scene baru, format Reels/TikTok.",
	);

	// Step 2 extracted fields
	let deliverables = $state<string[]>([
		"Video Compro 60s (16:9)",
		"Color Grading & Mixing",
		"Musik Bebas Royalti",
	]);
	let exclusions = $state<string[]>([
		"Penambahan scene baru",
		"Format vertikal Reels/TikTok",
		"Voice over tambahan",
	]);
	let revisionQuota = $state(2);
	let newDeliverable = $state("");
	let newExclusion = $state("");
	let addingDeliverable = $state(false);
	let addingExclusion = $state(false);

	let extracting = $state(false);
	let extractingBriefFile = $state(false);
	let briefFileState = $state<{ en: string; id: string } | null>(null);
	const briefFileStatus = $derived(
		briefFileState ? tr(briefFileState.en, briefFileState.id) : "",
	);
	let extractedOnce = $state(false);
	let saving = $state(false);
	let extractSource = $state("");
	let errorState = $state<{ en: string; id: string } | null>(null);
	const errorMsg = $derived(
		errorState ? tr(errorState.en, errorState.id) : "",
	);
	let pendingBriefFile = $state<File | null>(null);

	const numLocale = $derived(i18n.lang === "en" ? "en-US" : "id-ID");

	onMount(async () => {
		try {
			const res = await api<{ rate_cards: RateCard[] }>(
				"/api/rate-cards",
			);
			rateCards = res.rate_cards;
			const def = rateCards.find((r) => r.is_default) ?? rateCards[0];
			if (def) selectedRateCardId = def.id;
		} catch {
			// graceful
		}
	});

	const selectedRC = $derived(
		rateCards.find((r) => r.id === selectedRateCardId) ?? null,
	);

	const protectionTools = $derived([
		{
			code: "classify_request",
			badge: "Tool 01",
			cls: "tone-accent",
			title: tr("Client Chat Detection", "Deteksi Chat Klien"),
			desc: tr(
				"Detects IN_SCOPE & OUT_OF_SCOPE messages.",
				"Deteksi chat IN_SCOPE & OUT_OF_SCOPE.",
			),
		},
		{
			code: "estimate_cost + read_calendar",
			badge: "Tool 02",
			cls: "tone-accent",
			title: tr("Rate & Schedule Estimate", "Estimasi Tarif & Jadwal"),
			desc: tr(
				"Calculates Rate Card costs & calendar availability.",
				"Hitung biaya Rate Card & jadwal kalender.",
			),
		},
		{
			code: "approval_gate",
			badge: "Approval Gate",
			cls: "tone-ok",
			title: tr("Human Approval", "Persetujuan Manusia"),
			desc: tr(
				"Waits for your sign-off before PDF & WA link are created.",
				"Tunggu ACC sebelum PDF & link WA dibuat.",
			),
		},
	]);

	function fillQuickExample() {
		title = "Video Company Profile (60 Detik)";
		clientName = "PT Nusantara (Fiktif)";
		clientWhatsApp = "6281200000002";
		contractValue = 3000000;
		initialDeadline = "2026-12-28";
		rawBrief =
			"Deal Rp3.000.000 untuk 1 video company profile 60 detik (16:9), color grading & mixing, musik bebas royalti, maks 2x revisi minor. Di luar scope: penambahan scene baru, format vertikal Reels/TikTok, voice over tambahan.";
	}

	async function handleFileUpload(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		input.value = "";
		if (file.size > 5 * 1024 * 1024) {
			errorState = {
				en: "Brief attachment file size cannot exceed 5 MB.",
				id: "Ukuran file lampiran brief maksimal 5 MB.",
			};
			return;
		}
		errorState = null;
		briefFileState = null;
		pendingBriefFile = file;
		if (
			file.type.startsWith("text/") ||
			file.name.endsWith(".txt") ||
			file.name.endsWith(".md")
		) {
			rawBrief = await file.text();
			briefFileState = {
				en: "✓ Brief text loaded",
				id: "✓ Teks brief dimuat",
			};
			return;
		}
		extractingBriefFile = true;
		try {
			const formData = new FormData();
			formData.append("file", file);
			const res = await apiUpload<{
				filename: string;
				text: string;
				page_count: number;
			}>("/api/projects/extract-brief-file", formData);
			rawBrief = res.text;
			briefFileState = {
				en: `✓ PDF text extracted (${res.page_count} ${res.page_count === 1 ? "page" : "pages"})`,
				id: `✓ Teks PDF diekstrak (${res.page_count} hal)`,
			};
		} catch (err) {
			errorState =
				err instanceof Error && err.message
					? { en: err.message, id: err.message }
					: {
							en: "Failed to read PDF file contents.",
							id: "Gagal membaca isi file PDF.",
						};
		} finally {
			extractingBriefFile = false;
		}
	}

	async function runExtractScope() {
		errorState = null;
		extracting = true;
		try {
			const res = await api<{ extraction: ScopeExtractionResult }>(
				"/api/projects/extract-scope",
				{
					method: "POST",
					body: JSON.stringify({
						raw_brief: rawBrief,
						contract_value: Number(contractValue),
						category: selectedRC?.service_name ?? "Video Editing",
					}),
				},
			);
			deliverables = res.extraction.deliverables;
			exclusions = res.extraction.exclusions;
			revisionQuota = res.extraction.revision_quota || 2;
			if (res.extraction.initial_deadline) {
				initialDeadline = res.extraction.initial_deadline;
			}
			extractSource = res.extraction.source;
			extractedOnce = true;
		} catch (e) {
			errorState =
				e instanceof Error && e.message
					? { en: e.message, id: e.message }
					: {
							en: "Failed to extract scope.",
							id: "Gagal mengekstrak scope.",
						};
		} finally {
			extracting = false;
		}
	}

	function addDeliverable() {
		const v = newDeliverable.trim();
		if (v) deliverables = [...deliverables, v];
		newDeliverable = "";
		addingDeliverable = false;
	}

	function addExclusion() {
		const v = newExclusion.trim();
		if (v) exclusions = [...exclusions, v];
		newExclusion = "";
		addingExclusion = false;
	}

	async function saveProject() {
		errorState = null;
		saving = true;
		try {
			const created = await api<Project>("/api/projects", {
				method: "POST",
				body: JSON.stringify({
					rate_card_id: selectedRateCardId,
					title,
					client_name: clientName,
					client_whatsapp: clientWhatsApp,
					category: selectedRC?.service_name ?? "Video Editing",
					raw_brief: rawBrief,
					deliverables,
					exclusions,
					revision_quota: revisionQuota,
					contract_value: Number(contractValue),
					initial_deadline: initialDeadline,
				}),
			});
			if (pendingBriefFile) {
				const formData = new FormData();
				formData.append("kind", "brief");
				formData.append("file", pendingBriefFile);
				try {
					await apiUpload(
						`/api/projects/${created.id}/attachments`,
						formData,
					);
				} catch {
					// Tetap lanjut ke workspace proyek bila R2 belum aktif di environment lokal.
				}
			}
			await goto(`/projects/${created.slug || created.id}`);
		} catch (e) {
			errorState =
				e instanceof Error && e.message
					? { en: e.message, id: e.message }
					: {
							en: "Failed to save project.",
							id: "Gagal menyimpan proyek.",
						};
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>{tr("New Project", "Proyek Baru")} · Takar.in</title>
</svelte:head>

{#snippet stepCard(
	n: number,
	title: string,
	desc: string,
	badge: string,
	active: boolean,
	pct: number,
)}
	<div class="card rounded-[1.25rem] p-4">
		<div class="flex items-center gap-3">
			<span
				class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full text-[13px] {active
					? 'bg-brand text-white'
					: 'bg-track text-muted'}"
			>
				{n}
			</span>
			<div class="min-w-0 flex-1">
				<p class="text-[15px] leading-5 font-medium">{title}</p>
				<p class="text-[13px] leading-4 text-muted">{desc}</p>
			</div>
			<span class="badge {active ? 'tone-accent' : 'tone-brand'}">
				{badge}
			</span>
		</div>
		<div class="mt-2.5 h-[5px] overflow-hidden rounded-full bg-track">
			<div
				class="h-full rounded-full transition-[width] duration-500 {active
					? 'bg-brand'
					: 'bg-accent'}"
				style="width:{pct}%"
			></div>
		</div>
	</div>
{/snippet}

{#snippet chips(list: string[], tone: string, remove: (i: number) => void)}
	<div class="flex flex-wrap gap-2">
		{#each list as item, i}
			<span class="badge {tone}">
				{item}
				<button
					type="button"
					onclick={() => remove(i)}
					aria-label="{tr('Remove', 'Hapus')} {item}"
					class="-mr-1 rounded-full p-0.5 opacity-70 hover:opacity-100"
				>
					<Icon name="close" class="h-2.5 w-2.5" stroke={3} />
				</button>
			</span>
		{/each}
	</div>
{/snippet}

<AppShell breadcrumb={tr("Dashboard / New Project", "Dashboard / Proyek Baru")}>
	<div
		class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between"
	>
		<div>
			<h1 class="page-title">
				{tr("Create Project &", "Buat Proyek &")}
				<span class="text-brand">
					{tr("Lock Scope", "Kunci Scope")}
				</span>
			</h1>
			<p class="mt-1 text-sm text-muted">
				{tr(
					"Extract the brief with AI, then lock scope boundaries before the project starts.",
					"Ekstrak brief dengan AI, lalu kunci batas scope sebelum proyek berjalan.",
				)}
			</p>
		</div>
		<a href="/projects" class="btn btn-outline w-fit shrink-0">
			<Icon name="arrow" class="h-3 w-3 rotate-180" stroke={2.2} />{tr(
				"Back to Projects",
				"Kembali ke Daftar Proyek",
			)}
		</a>
	</div>

	<div class="mt-5 grid gap-3.5 md:grid-cols-2 lg:gap-5">
		{@render stepCard(
			1,
			tr("Initial Agreement Input", "Input Kesepakatan Awal"),
			tr(
				"Enter the initial deal and paste the client brief",
				"Isi deal awal dan tempel brief klien",
			),
			extractedOnce
				? tr("Done", "Selesai")
				: tr("Active Step", "Langkah Aktif"),
			true,
			100,
		)}
		{@render stepCard(
			2,
			tr(
				"Verify AI Scope (Approval Gate)",
				"Verifikasi Scope AI (Approval Gate)",
			),
			tr(
				"Review deliverables, quota, and exclusions",
				"Tinjau deliverables, kuota, dan exclusions",
			),
			tr("Confirm Scope", "Konfirmasi Scope"),
			extractedOnce,
			extractedOnce ? 100 : 35,
		)}
	</div>

	{#if errorMsg}
		<div role="alert" class="tone-bad mt-4 rounded-2xl px-4 py-3 text-sm">
			{errorMsg}
		</div>
	{/if}

	<div
		class="mt-3.5 grid gap-3.5 lg:mt-6 lg:gap-5 xl:grid-cols-[498fr_373fr]"
	>
		<section class="card p-5 sm:p-6">
			<div class="mb-3 flex items-center justify-between gap-2">
				<div>
					<p class="num text-xs text-brand">
						{tr("STEP 1", "LANGKAH 1")}
					</p>
					<h2 class="card-title text-lg">
						{tr(
							"Initial Agreement Input",
							"Input Kesepakatan Awal",
						)}
					</h2>
				</div>
				<span class="badge tone-brand">
					{extracting
						? tr("Extracting...", "Mengekstrak...")
						: tr("Ready to Extract", "Siap Ekstraksi")}
				</span>
			</div>

			<div class="grid gap-x-3.5 gap-y-3.5 sm:grid-cols-2">
				<div>
					<label for="rcSelect" class="label">
						{tr(
							"Select Service / Rate Card",
							"Pilih Jasa / Rate Card",
						)}
					</label>
					<div class="relative">
						<select
							id="rcSelect"
							bind:value={selectedRateCardId}
							class="field appearance-none pr-9"
						>
							{#each rateCards as rc (rc.id)}
								<option value={rc.id}>
									{rc.service_name} ({rc.pricing_mode ===
									"complexity_percent"
										? `${tr("Weight", "Bobot")} ${rc.rules.minor_pct}/${rc.rules.moderate_pct}/${rc.rules.major_pct}%`
										: rc.pricing_mode === "complexity_flat"
											? "Flat Tier"
											: `Rp${rc.rules.hourly_rate}/${tr("hr", "jam")}`})
								</option>
							{/each}
						</select>
						<Icon
							name="chevron"
							class="pointer-events-none absolute top-1/2 right-3 h-4 w-4 -translate-y-1/2 text-muted"
						/>
					</div>
				</div>
				<div>
					<label for="projTitle" class="label">
						{tr("Project Name", "Nama Proyek")}
					</label>
					<input
						id="projTitle"
						type="text"
						bind:value={title}
						class="field"
					/>
				</div>
				<div>
					<label for="clientName" class="label">
						{tr("Client Name", "Nama Klien")}
					</label>
					<input
						id="clientName"
						type="text"
						bind:value={clientName}
						class="field"
					/>
				</div>
				<div>
					<label for="clientWA" class="label">
						{tr(
							"Client WhatsApp (Optional)",
							"WhatsApp Klien (Opsional)",
						)}
					</label>
					<input
						id="clientWA"
						type="text"
						inputmode="tel"
						bind:value={clientWhatsApp}
						class="field num font-medium"
					/>
				</div>
				<div>
					<label for="contractVal" class="label">
						{tr("Initial Contract Value", "Nilai Kontrak Awal")}
					</label>
					<div class="relative">
						<span
							class="num pointer-events-none absolute inset-y-0 left-3.5 flex items-center text-[13px] font-medium text-muted"
						>
							Rp
						</span>
						<input
							id="contractVal"
							type="text"
							inputmode="numeric"
							value={Number(contractValue || 0).toLocaleString(
								numLocale,
							)}
							oninput={(e) => {
								contractValue = Number(
									e.currentTarget.value.replace(/\D/g, ""),
								);
								e.currentTarget.value =
									contractValue.toLocaleString(numLocale);
							}}
							class="field num pl-9 text-[15px] text-ink"
						/>
					</div>
				</div>
				<div>
					<label for="deadline" class="label">
						{tr("Initial Deadline", "Deadline Awal")}
					</label>
					<input
						id="deadline"
						type="date"
						bind:value={initialDeadline}
						class="field num text-ink"
					/>
				</div>
			</div>

			<div class="mt-4">
				<div
					class="mb-1.5 flex flex-wrap items-center justify-between gap-2"
				>
					<label for="rawBrief" class="text-[13px] font-medium">
						{tr(
							"Paste Initial Deal Chat / Project Brief",
							"Tempel Chat Deal Awal / Brief Proyek",
						)}
					</label>
					<button
						type="button"
						onclick={fillQuickExample}
						class="badge tone-brand transition-colors hover:bg-brand-soft-hover"
					>
						{tr("✦ Fill Quick Example", "✦ Isi Contoh Teks Cepat")}
					</button>
				</div>
				<div class="field py-3">
					<textarea
						id="rawBrief"
						rows="3"
						bind:value={rawBrief}
						class="w-full resize-none bg-transparent leading-snug text-body outline-none"
					></textarea>
					<div class="mt-1 flex flex-wrap items-center gap-2">
						<label
							class="inline-flex cursor-pointer items-center gap-1.5 text-[13px] text-muted hover:text-brand"
						>
							<Icon
								name="arrow"
								class="h-3 w-3 -rotate-90"
								stroke={2}
							/>
							{extractingBriefFile
								? tr(
										"Reading PDF text...",
										"Membaca teks PDF...",
									)
								: tr(
										"Attach brief file (.pdf, .txt)",
										"Seret file brief (.pdf, .txt)",
									)}
							<input
								type="file"
								accept=".txt,.md,.pdf"
								disabled={extractingBriefFile}
								class="sr-only"
								onchange={handleFileUpload}
							/>
						</label>
						{#if pendingBriefFile}
							<span class="badge tone-brand">
								{pendingBriefFile.name}
								<button
									type="button"
									onclick={() => {
										pendingBriefFile = null;
										briefFileState = null;
									}}
									aria-label={tr(
										"Remove brief attachment",
										"Hapus lampiran brief",
									)}
									class="-mr-1 rounded-full p-0.5 opacity-70 hover:opacity-100"
								>
									<Icon
										name="close"
										class="h-2.5 w-2.5"
										stroke={3}
									/>
								</button>
							</span>
						{/if}
						{#if briefFileStatus}
							<span class="badge tone-ok">{briefFileStatus}</span>
						{/if}
					</div>
				</div>
			</div>

			<div
				class="mt-5 flex flex-col-reverse gap-2.5 sm:flex-row sm:items-center sm:justify-between"
			>
				<a href="/projects" class="btn btn-quiet">
					{tr("Cancel", "Batal")}
				</a>
				<button
					type="button"
					onclick={runExtractScope}
					disabled={extracting}
					class="btn btn-primary px-5"
				>
					{extracting
						? tr(
								"Running extract_scope...",
								"Menjalankan extract_scope...",
							)
						: tr(
								"Extract Scope with AI Agent",
								"Ekstrak Scope dengan Agen AI",
							)}
				</button>
			</div>
		</section>

		<section class="card flex flex-col p-5 sm:p-6">
			<div class="mb-3 flex items-center justify-between gap-2">
				<div>
					<p class="num text-xs text-brand">
						{tr("STEP 2", "LANGKAH 2")}
					</p>
					<h2 class="card-title text-lg">
						{tr("Verify AI Scope", "Verifikasi Scope AI")}
					</h2>
				</div>
				<span class="badge tone-ok">
					<Icon name="check" class="h-3 w-3" stroke={2.6} />{tr(
						"Confirm Scope",
						"Konfirmasi Scope",
					)}
				</span>
			</div>

			<p
				class="rounded-xl bg-brand-soft px-3 py-2 text-[13px] text-brand-deep dark:text-brand-hover"
			>
				<code class="num mr-1.5 text-xs text-brand">
					extract_scope
				</code>{tr(
					"Edit extracted items before locking the scope.",
					"Edit hasil ekstraksi sebelum scope dikunci.",
				)}{extractSource ? ` (${extractSource})` : ""}
			</p>

			<div class="mt-4">
				<div
					class="mb-1.5 flex items-center justify-between text-[13px] font-medium"
				>
					<span>
						{tr(
							"Deliverables (Included in Deal)",
							"Daftar Deliverables (Dalam Deal)",
						)}
					</span>
					<button
						type="button"
						onclick={() => (addingDeliverable = !addingDeliverable)}
						class="text-brand hover:underline"
					>
						+ {tr("Add", "Tambah")}
					</button>
				</div>
				{@render chips(
					deliverables,
					"tone-ok",
					(i) =>
						(deliverables = deliverables.filter(
							(_, idx) => idx !== i,
						)),
				)}
				{#if addingDeliverable}
					<div class="mt-2.5 flex gap-2">
						<input
							type="text"
							bind:value={newDeliverable}
							placeholder={tr(
								"Add deliverable...",
								"Tambah deliverable...",
							)}
							aria-label={tr(
								"New deliverable",
								"Deliverable baru",
							)}
							class="field"
							onkeydown={(e) =>
								e.key === "Enter" && addDeliverable()}
						/>
						<button
							type="button"
							onclick={addDeliverable}
							class="btn btn-primary"
						>
							OK
						</button>
					</div>
				{/if}
			</div>

			<div
				class="inset mt-4 flex items-center justify-between px-3.5 py-3"
			>
				<div>
					<p class="text-[13px] font-medium">
						{tr("Max Revision Quota", "Kuota Revisi Maksimal")}
					</p>
					<p class="text-[13px] text-muted">
						{tr(
							"Above quota = Change Order",
							"Di atas kuota = Change Order",
						)}
					</p>
				</div>
				<div
					class="flex items-center rounded-full border border-line bg-surface px-1"
				>
					<button
						type="button"
						onclick={() =>
							(revisionQuota = Math.max(0, revisionQuota - 1))}
						aria-label={tr("Decrease quota", "Kurangi kuota")}
						class="h-8 w-7 text-lg text-muted hover:text-brand"
					>
						-
					</button>
					<span
						class="w-6 text-center font-semibold"
						aria-live="polite"
					>
						{revisionQuota}
					</span>
					<button
						type="button"
						onclick={() => (revisionQuota += 1)}
						aria-label={tr("Increase quota", "Tambah kuota")}
						class="h-8 w-7 text-lg text-brand"
					>
						+
					</button>
				</div>
			</div>

			<div class="mt-4 mb-6">
				<div
					class="mb-1.5 flex items-center justify-between text-[13px] font-medium"
				>
					<span>
						{tr(
							"Out of Agreement (Exclusions)",
							"Di Luar Kesepakatan (Exclusions)",
						)}
					</span>
					<button
						type="button"
						onclick={() => (addingExclusion = !addingExclusion)}
						class="text-brand hover:underline"
					>
						+ {tr("Add", "Tambah")}
					</button>
				</div>
				{@render chips(
					exclusions,
					"tone-warn",
					(i) =>
						(exclusions = exclusions.filter((_, idx) => idx !== i)),
				)}
				{#if addingExclusion}
					<div class="mt-2.5 flex gap-2">
						<input
							type="text"
							bind:value={newExclusion}
							placeholder={tr(
								"Add exclusion...",
								"Tambah batasan...",
							)}
							aria-label={tr("New exclusion", "Exclusion baru")}
							class="field"
							onkeydown={(e) =>
								e.key === "Enter" && addExclusion()}
						/>
						<button
							type="button"
							onclick={addExclusion}
							class="btn btn-primary"
						>
							OK
						</button>
					</div>
				{/if}
			</div>

			<button
				type="button"
				onclick={saveProject}
				disabled={saving}
				class="btn btn-primary mt-auto w-full"
			>
				{saving
					? tr("Saving...", "Menyimpan...")
					: tr(
							"Save & Start Monitoring Chat",
							"Simpan & Mulai Pantau Chat",
						)}
			</button>
		</section>
	</div>

	<section class="card mt-3.5 p-5 sm:p-6 lg:mt-6">
		<div class="mb-3 flex items-center justify-between gap-2">
			<div>
				<h2 class="card-title">
					{tr(
						"AI Agent Protection Activated Automatically",
						"Proteksi Agen AI yang Otomatis Aktif",
					)}
				</h2>
				<p class="text-[13px] text-muted">
					{tr(
						"Automatically active once scope is locked.",
						"Otomatis aktif setelah scope dikunci.",
					)}
				</p>
			</div>
			<span class="badge tone-brand">
				{tr("3 Active Tools", "3 Tool Aktif")}
			</span>
		</div>
		<div class="grid gap-3.5 md:grid-cols-3">
			{#each protectionTools as item (item.code)}
				<div class="inset px-4 py-3.5">
					<div class="flex items-center justify-between gap-2">
						<code class="num text-xs text-brand">{item.code}</code>
						<span class="badge px-2 py-0.5 {item.cls}">
							{item.badge}
						</span>
					</div>
					<p class="mt-2 text-[15px] font-medium">{item.title}</p>
					<p class="mt-0.5 text-[13px] text-muted">{item.desc}</p>
				</div>
			{/each}
		</div>
	</section>
</AppShell>
