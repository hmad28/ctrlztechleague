<script lang="ts">
	import Logo from '#lib/components/Logo.svelte';
	import { api } from '#lib/api.ts';

	let mobileMenu = $state(false);
	let activeStep = $state(2);
	let showAllTools = $state(false);
	let health = $state<{ status: string; db: string } | null>(null);

	$effect(() => {
		api<{ status: string; db: string }>('/api/health')
			.then((h) => (health = h))
			.catch(() => (health = null));
	});

	const steps = [
		{
			num: 1,
			title: 'Kunci Batas Proyek',
			desc: 'Tempel brief atau kesepakatan chat awal. Agen extract_scope otomatis merangkum deliverables, batas kuota revisi, dan exclusions untuk kamu verifikasi.'
		},
		{
			num: 2,
			title: 'Deteksi & Takar Otomatis',
			desc: 'Tempel chat klien yang minta tambahan; agen menandai scope creep sekaligus menghitung estimasi biaya dan waktu.'
		},
		{
			num: 3,
			title: 'ACC di Approval Gate',
			desc: 'Tidak ada pesan atau tagihan keluar otomatis. Kamu tinjau nominal, deadline, dan nada pesan—baru terbit PDF Change Order & link persetujuan klien.'
		}
	];

	const coreTools = [
		{
			title: 'Ekstraksi Scope Awal',
			desc: 'Rangkum brief, deliverable, dan batas revisi sejak awal.',
			tool: 'extract_scope',
			icon: 'scope'
		},
		{
			title: 'Kalkulasi Tarif Adil',
			desc: 'Taksir biaya dari tarif, tingkat kerumitan, dan riwayat revisi.',
			tool: 'estimate_cost',
			icon: 'cost'
		},
		{
			title: 'Cek Dampak Jadwal',
			desc: 'Cek pergeseran deadline dan bentrok jadwal revisi.',
			tool: 'read_calendar',
			icon: 'calendar'
		},
		{
			title: 'Draf Balasan Sopan',
			desc: 'Susun change order atau balasan yang tegas dan sopan.',
			tool: 'approval_gate',
			icon: 'chat'
		}
	];

	const allSevenTools = [
		{ name: 'extract_scope', desc: 'Membaca brief/chat awal menjadi deliverables, kuota revisi, & exclusions.' },
		{ name: 'classify_request', desc: 'Melabeli chat klien IN_SCOPE, GRAY_AREA, atau OUT_OF_SCOPE.' },
		{ name: 'estimate_cost', desc: 'Hitung nominal deterministik dari Rate Card freelancer (anti-halusinasi).' },
		{ name: 'read_calendar', desc: 'Cek Google Calendar v3 (fallback jadwal demo sintetis).' },
		{ name: 'generate_change_order_pdf', desc: 'Render dokumen Change Order PDF on-demand (maroto v2).' },
		{ name: 'create_approval_link', desc: 'Buat tautan persetujuan publik /approve/:token tanpa login.' },
		{ name: 'schedule_reminder', desc: 'Jadwalkan pengingat tindak lanjut bertahap (H+1, H+3, H+7).' }
	];

	const scenarios = [
		{
			slug: 'demo-video-editor',
			role: 'Video Editor',
			badge: 'OUT_OF_SCOPE',
			badgeClass: 'bg-blue-50 text-[#1D63ED] border-blue-200',
			deal: 'Deal Rp 3.000.000',
			meta: 'Kuota 2x Revisi (Habis)',
			scenario: 'Klien minta tambah 2 scene & versi vertikal Reels',
			fee: '+Rp 600.000',
			days: '+2 hari',
			icon: 'video'
		},
		{
			slug: 'demo-web-developer',
			role: 'Web Developer',
			badge: 'OUT_OF_SCOPE',
			badgeClass: 'bg-blue-50 text-[#1D63ED] border-blue-200',
			deal: 'Deal Rp 5.000.000',
			meta: 'Landing Page 5 Section',
			scenario: 'Klien minta tambah halaman admin & sistem login',
			fee: '+Rp 1.500.000',
			days: '+4 hari',
			icon: 'code'
		},
		{
			slug: 'demo-desainer-grafis',
			role: 'Desainer Grafis',
			badge: 'GRAY_AREA',
			badgeClass: 'bg-amber-50 text-amber-700 border-amber-200',
			deal: 'Deal Rp 1.500.000',
			meta: '3 Konsep Feed IG',
			scenario: 'Klien minta ubah konsep total di putaran revisi akhir',
			fee: '+Rp 450.000',
			days: '+2 hari',
			icon: 'design'
		}
	];
</script>

<div class="min-h-screen bg-[#F5F7FA]">
	<!-- Navbar -->
	<header class="sticky top-0 z-40 border-b border-[#E5E9F2]/60 bg-white/90 backdrop-blur-md">
		<div class="mx-auto flex max-w-6xl items-center justify-between px-4 py-3.5 sm:px-6">
			<a href="/" class="shrink-0">
				<Logo />
			</a>

			<nav class="hidden items-center gap-1 rounded-full border border-[#E5E9F2] bg-slate-50/80 p-1 md:flex">
				<a href="#beranda" class="rounded-full bg-[#1D63ED] px-4 py-1.5 text-xs font-semibold text-white">Beranda</a>
				<a href="#alur-kerja" class="rounded-full px-4 py-1.5 text-xs font-medium text-slate-600 hover:text-[#0F172A]">Alur Kerja</a>
				<a href="#tools-agen" class="rounded-full px-4 py-1.5 text-xs font-medium text-slate-600 hover:text-[#0F172A]">7 Tools Agen</a>
				<a href="#proyek-demo" class="rounded-full px-4 py-1.5 text-xs font-medium text-slate-600 hover:text-[#0F172A]">Proyek Demo</a>
			</nav>

			<div class="hidden items-center gap-2.5 md:flex">
				<a
					href="/login"
					class="rounded-full border border-[#1D63ED]/40 px-5 py-2 text-xs font-semibold text-[#1D63ED] transition-colors hover:bg-blue-50"
				>
					Masuk
				</a>
				<a
					href="/projects/demo-video-editor"
					class="rounded-full bg-[#1D63ED] px-5 py-2 text-xs font-semibold text-white shadow-sm shadow-blue-500/20 transition-colors hover:bg-[#1752C7]"
				>
					Coba Demo Gratis
				</a>
			</div>

			<button
				type="button"
				onclick={() => (mobileMenu = true)}
				aria-label="Buka navigasi"
				class="flex h-9 w-9 items-center justify-center rounded-xl border border-[#E5E9F2] bg-white text-slate-700 md:hidden"
			>
				<svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
					<path d="M4 6h16M4 12h16M4 18h16" stroke-linecap="round" />
				</svg>
			</button>
		</div>
	</header>

	<!-- Mobile Navigation Drawer (PDF Page 1) -->
	{#if mobileMenu}
		<div class="fixed inset-0 z-50 flex justify-end md:hidden">
			<button
				type="button"
				class="flex-1 bg-slate-900/40 backdrop-blur-[2px]"
				onclick={() => (mobileMenu = false)}
				aria-label="Tutup menu"
			></button>
			<div class="flex w-[84%] max-w-[330px] flex-col bg-white p-6 shadow-2xl">
				<div class="mb-6 flex items-center justify-between">
					<span class="text-xl font-extrabold text-[#1D63ED]">Takar.in</span>
					<button
						type="button"
						onclick={() => (mobileMenu = false)}
						class="flex h-9 w-9 items-center justify-center rounded-xl border border-[#E5E9F2] text-slate-600"
					>
						✕
					</button>
				</div>
				<nav class="flex flex-col gap-2">
					<a href="#beranda" onclick={() => (mobileMenu = false)} class="rounded-2xl bg-[#1D63ED] px-4 py-3 text-[15px] font-semibold text-white">Beranda</a>
					<a href="#alur-kerja" onclick={() => (mobileMenu = false)} class="rounded-2xl px-4 py-3 text-[15px] font-medium text-slate-700 hover:bg-slate-50">Alur Kerja</a>
					<a href="#tools-agen" onclick={() => (mobileMenu = false)} class="rounded-2xl px-4 py-3 text-[15px] font-medium text-slate-700 hover:bg-slate-50">7 Tools Agen</a>
					<a href="#proyek-demo" onclick={() => (mobileMenu = false)} class="rounded-2xl px-4 py-3 text-[15px] font-medium text-slate-700 hover:bg-slate-50">Proyek Demo</a>
				</nav>
				<div class="mt-auto flex flex-col gap-3 border-t border-[#E5E9F2] pt-5">
					<a
						href="/login"
						class="rounded-full border border-[#1D63ED] py-3 text-center text-sm font-semibold text-[#1D63ED]"
					>
						Masuk
					</a>
					<a
						href="/projects/demo-video-editor"
						class="rounded-full bg-[#1D63ED] py-3 text-center text-sm font-semibold text-white shadow-sm"
					>
						Coba Demo Gratis
					</a>
				</div>
			</div>
		</div>
	{/if}

	<!-- Hero Section -->
	<section id="beranda" class="mx-auto max-w-6xl px-4 pt-12 pb-16 sm:px-6 lg:pt-16 lg:pb-24">
		<div class="grid items-center gap-12 lg:grid-cols-12">
			<div class="lg:col-span-6">
				{#if health}
					<div class="mb-5 inline-flex items-center gap-2 rounded-full border border-emerald-200 bg-emerald-50 px-3 py-1 text-[11px] font-semibold text-emerald-700">
						<span class="h-1.5 w-1.5 rounded-full bg-emerald-500"></span>
						<span>API {health.status} · Mode {health.db === 'ok' ? 'PostgreSQL' : 'Demo Siap Pakai'}</span>
					</div>
				{/if}
				<h1 class="text-4xl font-extrabold leading-[1.12] tracking-tight text-[#0F172A] sm:text-5xl">
					Berhenti Revisi Gratis, Tanpa Merusak Relasi Klien
				</h1>
				<p class="mt-5 max-w-lg text-[15px] leading-relaxed text-slate-600">
					Takar.in menandai permintaan di luar kesepakatan, menghitung estimasi biaya dan deadline, lalu menyiapkan draf balasan sopan. Terkirim hanya kalau kamu setuju.
				</p>
				<div class="mt-8 flex flex-wrap items-center gap-3">
					<a
						href="/projects/demo-video-editor"
						class="rounded-full bg-[#1D63ED] px-7 py-3 text-sm font-semibold text-white shadow-lg shadow-blue-500/25 transition-all hover:bg-[#1752C7]"
					>
						Coba Demo
					</a>
					<a
						href="/projects/new"
						class="rounded-full border border-[#1D63ED]/40 bg-white px-7 py-3 text-sm font-semibold text-[#1D63ED] transition-all hover:bg-blue-50"
					>
						Buat Proyek Baru
					</a>
				</div>
				<div class="mt-10 flex items-center gap-2">
					<span class="h-1.5 w-8 rounded-full bg-[#1D63ED]"></span>
					<span class="h-1.5 w-4 rounded-full bg-blue-200"></span>
					<span class="h-1.5 w-4 rounded-full bg-blue-200"></span>
					<span class="h-1.5 w-4 rounded-full bg-blue-200"></span>
				</div>
			</div>

			<!-- Right Hero Preview Visual (inspired by PDF page 3) -->
			<div class="relative lg:col-span-6">
				<div class="relative mx-auto max-w-md">
					<!-- Soft blue organic backdrop -->
					<div class="absolute inset-4 rounded-full bg-gradient-to-tr from-[#1D63ED]/20 via-sky-200/40 to-blue-100/20 blur-2xl"></div>
					<div class="relative rounded-3xl border border-[#E5E9F2] bg-white/95 p-6 shadow-xl shadow-slate-900/5">
						<div class="mb-4 flex items-center justify-between">
							<span class="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 px-3 py-1 text-[11px] font-semibold text-emerald-700 border border-emerald-200">
								<span class="h-1.5 w-1.5 rounded-full bg-emerald-500"></span>
								AI Agent · classify_request
							</span>
							<span class="rounded-full bg-blue-50 px-2.5 py-1 text-[11px] font-semibold text-[#1D63ED]">
								Gate Aktif
							</span>
						</div>

						<!-- Mini mock chat -->
						<div class="space-y-3 rounded-2xl bg-[#F8FAFC] p-4 border border-[#E5E9F2]">
							<div class="rounded-xl bg-white p-3 text-xs text-slate-700 border border-slate-100 shadow-2xs">
								<div class="mb-1 flex items-center justify-between">
									<span class="font-semibold text-slate-900">PT Nusantara (WA)</span>
									<span class="rounded-full bg-rose-50 px-2 py-0.5 text-[10px] font-bold text-rose-600">OUT_OF_SCOPE</span>
								</div>
								<p class="text-slate-600">"Sekalian tambah versi Reels + 2 scene baru, deadline tetap ya."</p>
							</div>
							<div class="grid grid-cols-2 gap-2.5">
								<div class="rounded-xl bg-blue-50 p-3 border border-blue-100">
									<p class="text-[10px] font-semibold uppercase text-blue-600">Estimasi AI</p>
									<p class="mt-0.5 font-mono text-sm font-bold text-[#1D63ED] tabular-nums">+Rp600.000</p>
								</div>
								<div class="rounded-xl bg-amber-50 p-3 border border-amber-100">
									<p class="text-[10px] font-semibold uppercase text-amber-700">Kalender</p>
									<p class="mt-0.5 font-mono text-sm font-bold text-amber-800 tabular-nums">26 Des (+2 hr)</p>
								</div>
							</div>
						</div>

						<!-- Bottom Floating Status Card -->
						<div class="mt-4 flex items-center justify-between rounded-2xl border border-blue-100 bg-white px-4 py-3 shadow-sm">
							<div>
								<p class="text-[11px] font-semibold text-[#1D63ED]">Preview Status · Gate Aktif</p>
								<p class="mt-0.5 text-xs font-bold text-[#0F172A]">Video Company Profile (60 Detik)</p>
								<p class="text-[11px] text-slate-500">Raka Pratama · Studio Takar Demo · 22 Des 2026</p>
							</div>
							<span class="shrink-0 rounded-full bg-emerald-50 px-2.5 py-1 text-[10px] font-bold text-emerald-700 border border-emerald-200">
								Scope Terjaga · 2/2
							</span>
						</div>
					</div>
				</div>
			</div>
		</div>
	</section>

	<!-- Alur Kerja Section -->
	<section id="alur-kerja" class="mx-auto max-w-6xl px-4 py-16 sm:px-6">
		<div class="grid items-center gap-10 lg:grid-cols-12">
			<div class="lg:col-span-6">
				<p class="text-xs font-bold uppercase tracking-wider text-[#1D63ED]">Alur Kerja</p>
				<h2 class="mt-2 text-3xl font-extrabold tracking-tight text-[#0F172A] sm:text-4xl">
					Menjaga Batas Proyek, Tanpa Ribet
				</h2>
				<p class="mt-3 text-sm leading-relaxed text-slate-600">
					Dari obrolan klien sampai persetujuan tambahan biaya—semua terukur dan tetap di bawah kendalimu.
				</p>

				<div class="mt-7 space-y-3">
					{#each steps as step}
						{@const open = activeStep === step.num}
						<button
							type="button"
							onclick={() => (activeStep = step.num)}
							class="w-full rounded-2xl border p-4 text-left transition-all {open
								? 'border-[#1D63ED]/40 bg-white shadow-md shadow-blue-500/5'
								: 'border-[#E5E9F2] bg-white/70 hover:bg-white'}"
						>
							<div class="flex items-center justify-between gap-3">
								<div class="flex items-center gap-3.5">
									<span
										class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl text-sm font-extrabold {open
											? 'bg-[#1D63ED] text-white'
											: 'bg-blue-50 text-[#1D63ED]'}"
									>
										{step.num}
									</span>
									<span class="text-sm font-bold text-[#0F172A]">{step.title}</span>
								</div>
								<svg
									class="h-4 w-4 text-slate-400 transition-transform {open ? 'rotate-180 text-[#1D63ED]' : ''}"
									viewBox="0 0 24 24"
									fill="none"
									stroke="currentColor"
									stroke-width="2"
								>
									<path d="M6 9l6 6 6-6" stroke-linecap="round" stroke-linejoin="round" />
								</svg>
							</div>
							{#if open}
								<p class="mt-3 pl-[50px] text-xs leading-relaxed text-slate-600">{step.desc}</p>
							{/if}
						</button>
					{/each}
				</div>
			</div>

			<div class="lg:col-span-6">
				<div class="relative overflow-hidden rounded-3xl border border-[#E5E9F2] bg-gradient-to-br from-[#0F172A] via-[#1E293B] to-[#1D63ED] p-8 text-white shadow-xl">
					<div class="mb-4 flex items-center justify-between text-xs text-blue-200">
						<span class="font-mono">Agent Trace · Step {activeStep}/3</span>
						<span class="rounded-full bg-white/10 px-2.5 py-0.5 font-semibold text-white">Human-in-the-Loop</span>
					</div>
					<div class="space-y-3 rounded-2xl bg-white/10 p-5 backdrop-blur-sm border border-white/10">
						<div class="flex items-center justify-between text-xs">
							<span class="font-mono text-sky-200">01 · classify_request</span>
							<span class="rounded-full bg-emerald-400/20 px-2 py-0.5 text-[10px] font-bold text-emerald-200">Selesai</span>
						</div>
						<div class="h-1.5 w-full rounded-full bg-white/10">
							<div class="h-full w-full rounded-full bg-emerald-400"></div>
						</div>
						<div class="flex items-center justify-between text-xs pt-2">
							<span class="font-mono text-sky-200">02 · estimate_cost + read_calendar</span>
							<span class="rounded-full bg-emerald-400/20 px-2 py-0.5 text-[10px] font-bold text-emerald-200">Selesai</span>
						</div>
						<div class="h-1.5 w-full rounded-full bg-white/10">
							<div class="h-full w-full rounded-full bg-sky-400"></div>
						</div>
						<div class="flex items-center justify-between text-xs pt-2">
							<span class="font-mono text-amber-200">03 · approval_gate</span>
							<span class="rounded-full bg-amber-400/25 px-2 py-0.5 text-[10px] font-bold text-amber-100">Menunggu ACC</span>
						</div>
						<div class="h-1.5 w-full rounded-full bg-white/10">
							<div class="h-full w-2/3 rounded-full bg-amber-400"></div>
						</div>
					</div>
					<p class="mt-5 text-xs text-blue-100/90">
						"Tidak ada satu pun PDF resmi, tautan tagihan, atau pesan WhatsApp yang dikirim sebelum kamu menekan tombol Setuju."
					</p>
				</div>
			</div>
		</div>
	</section>

	<!-- 7 Tools Agen Section -->
	<section id="tools-agen" class="mx-auto max-w-6xl px-4 py-16 sm:px-6">
		<div class="mx-auto max-w-2xl text-center">
			<h2 class="text-3xl font-extrabold tracking-tight text-[#0F172A] sm:text-4xl">
				Dibekali Tools Terukur Untuk Menjaga Batas Kerja
			</h2>
			<p class="mt-3 text-sm text-slate-600">
				Bukan sekadar ringkasan chat—agen membaca konteks proyek, menghitung dampak change order, lalu berhenti di pintu persetujuanmu.
			</p>
		</div>

		<div class="mt-10 grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
			{#each coreTools as t}
				<div class="card-surface p-6 transition-all hover:-translate-y-0.5 hover:border-blue-200 hover:shadow-md">
					<div class="mb-4 flex h-12 w-12 items-center justify-center rounded-2xl bg-[#EFF6FF] text-[#1D63ED]">
						{#if t.icon === 'scope'}
							<svg class="h-6 w-6" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
								<path d="M9 11l3 3L22 4M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11" stroke-linecap="round" stroke-linejoin="round" />
							</svg>
						{:else if t.icon === 'cost'}
							<svg class="h-6 w-6" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
								<ellipse cx="12" cy="5" rx="8" ry="3" />
								<path d="M4 5v6c0 1.7 3.6 3 8 3s8-1.3 8-3V5M4 11v6c0 1.7 3.6 3 8 3s8-1.3 8-3v-6" />
							</svg>
						{:else if t.icon === 'calendar'}
							<svg class="h-6 w-6" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
								<rect x="3" y="4" width="18" height="18" rx="2" />
								<path d="M16 2v4M8 2v4M3 10h18" />
							</svg>
						{:else}
							<svg class="h-6 w-6" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
								<path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z" stroke-linejoin="round" />
							</svg>
						{/if}
					</div>
					<h3 class="text-base font-bold text-[#0F172A]">{t.title}</h3>
					<p class="mt-2 text-xs leading-relaxed text-slate-500">{t.desc}</p>
					<span class="mt-3 inline-block rounded-md bg-slate-100 px-2 py-0.5 font-mono text-[10px] font-medium text-slate-600">
						{t.tool}
					</span>
				</div>
			{/each}
		</div>

		<div class="mt-6 text-center">
			<button
				type="button"
				onclick={() => (showAllTools = !showAllTools)}
				class="text-xs font-semibold text-[#1D63ED] hover:underline"
			>
				{showAllTools ? 'Sembunyikan daftar lengkap' : 'Lihat seluruh 7 Tools Agen AI →'}
			</button>
		</div>

		{#if showAllTools}
			<div class="mt-6 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
				{#each allSevenTools as tool, i}
					<div class="rounded-2xl border border-[#E5E9F2] bg-white p-4">
						<div class="flex items-center gap-2">
							<span class="flex h-6 w-6 items-center justify-center rounded-lg bg-blue-50 font-mono text-[11px] font-bold text-[#1D63ED]">
								{i + 1}
							</span>
							<code class="font-mono text-xs font-semibold text-[#0F172A]">{tool.name}</code>
						</div>
						<p class="mt-2 text-xs text-slate-500">{tool.desc}</p>
					</div>
				{/each}
			</div>
		{/if}
	</section>

	<!-- Proyek Demo Section -->
	<section id="proyek-demo" class="mx-auto max-w-6xl px-4 py-16 sm:px-6">
		<div class="mx-auto max-w-2xl text-center">
			<h2 class="text-3xl font-extrabold tracking-tight text-[#0F172A] sm:text-4xl">
				Proyek Tetap Jalan, <em class="font-extrabold italic">Change Order</em> Tercatat Rapi
			</h2>
			<p class="mt-3 text-sm text-slate-600">
				Cuplikan proyek nyata (data sintetis) yang dijaga Takar.in—mulai dari deteksi revisi di luar brief sampai estimasi biaya dan deadline tambahannya.
			</p>
		</div>

		<div class="mt-10 grid gap-5 md:grid-cols-3">
			{#each scenarios as sc}
				<div class="card-surface flex flex-col p-6 transition-all hover:border-blue-200 hover:shadow-md">
					<div class="flex items-center justify-between gap-2">
						<div class="flex items-center gap-2.5">
							<span class="flex h-9 w-9 items-center justify-center rounded-xl bg-blue-50 text-[#1D63ED]">
								{#if sc.icon === 'video'}
									<svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
										<rect x="2" y="5" width="15" height="14" rx="2" />
										<path d="M17 10l5-3v10l-5-3v-4z" />
									</svg>
								{:else if sc.icon === 'code'}
									<svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
										<path d="M16 18l6-6-6-6M8 6l-6 6 6 6" stroke-linecap="round" stroke-linejoin="round" />
									</svg>
								{:else}
									<svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
										<path d="M12 19l7-7 3 3-7 7-3-3z" />
										<path d="M18 13l-1.5-7.5L2 2l3.5 14.5L13 18l5-5z" />
									</svg>
								{/if}
							</span>
							<h3 class="text-sm font-bold text-[#0F172A]">{sc.role}</h3>
						</div>
						<span class="rounded-full border px-2.5 py-0.5 font-mono text-[10px] font-bold {sc.badgeClass}">
							{sc.badge}
						</span>
					</div>

					<p class="mt-3 text-xs text-slate-500">
						<span class="font-semibold text-slate-700">{sc.deal}</span> • {sc.meta}
					</p>

					<div class="mt-4 flex-1 rounded-xl bg-[#F1F6FE] p-3.5 text-xs text-slate-700">
						<p class="mb-1 text-[10px] font-semibold uppercase tracking-wide text-slate-500">Skenario:</p>
						<p class="font-medium leading-relaxed">{sc.scenario}</p>
					</div>

					<div class="mt-4 flex items-center justify-between text-xs">
						<span class="text-slate-500">Estimasi AI:</span>
						<span class="font-mono font-bold text-[#1D63ED] tabular-nums">{sc.fee} • {sc.days}</span>
					</div>

					<a
						href="/projects/{sc.slug}"
						class="mt-4 block rounded-full bg-[#1D63ED] py-2.5 text-center text-xs font-semibold text-white transition-colors hover:bg-[#1752C7]"
					>
						Coba Skenario Ini
					</a>
				</div>
			{/each}
		</div>

		<div class="mt-8 text-center">
			<a
				href="/projects"
				class="inline-block rounded-full bg-[#1D63ED] px-8 py-2.5 text-xs font-semibold text-white shadow-sm hover:bg-[#1752C7]"
			>
				Lihat Semua
			</a>
		</div>
	</section>

	<!-- Comparison Section -->
	<section class="mx-auto max-w-5xl px-4 py-16 sm:px-6">
		<div class="text-center">
			<h2 class="text-3xl font-extrabold tracking-tight text-[#0F172A] sm:text-4xl">
				Revisi klien, <span class="text-[#1D63ED]">tanpa tebak-tebakan</span>
			</h2>
			<p class="mt-2.5 text-sm text-slate-600">
				Bandingkan cara mengelola revisi, biaya, dan tenggat dengan dan tanpa Takar.in.
			</p>
		</div>

		<div class="mt-10 grid gap-6 md:grid-cols-2">
			<div class="card-surface p-6">
				<h3 class="text-center text-base font-bold text-[#0F172A]">Tanpa Takar.in</h3>
				<p class="mt-1 text-center text-xs text-slate-500">Cek revisi dan hitung dampaknya sendiri</p>
				<ul class="mt-6 space-y-3.5 text-sm text-slate-600">
					{#each [
						'Revisi di luar brief sulit dikenali',
						'Kesepakatan tercecer di riwayat chat',
						'Biaya tambahan dan tenggat baru dikira-kira',
						'Balasan berisiko terkirim tanpa ditinjau'
					] as item}
						<li class="flex items-center justify-between gap-3">
							<span>{item}</span>
							<span class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-rose-50 text-xs font-bold text-rose-500">✕</span>
						</li>
					{/each}
				</ul>
			</div>

			<div class="card-surface border-blue-200 bg-gradient-to-b from-[#EFF6FF]/70 to-white p-6">
				<h3 class="text-center text-base font-bold text-[#1D63ED]">Dengan Takar.in</h3>
				<p class="mt-1 text-center text-xs text-slate-500">Cek dampak revisi sebelum membalas klien</p>
				<ul class="mt-6 space-y-3.5 text-sm text-slate-700">
					{#each [
						'Revisi di luar brief terdeteksi dari chat',
						'Scope, hasil kerja, dan jatah revisi tercatat',
						'Estimasi biaya dan dampak ke tenggat terlihat',
						'Draf perlu disetujui sebelum dikirim'
					] as item}
						<li class="flex items-center justify-between gap-3">
							<span class="font-medium">{item}</span>
							<span class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-emerald-50 text-xs font-bold text-emerald-600">✓</span>
						</li>
					{/each}
				</ul>
			</div>
		</div>

		<div class="mt-6 flex flex-wrap items-center justify-center gap-6 text-xs text-slate-500">
			<span>Balasan tidak dikirim otomatis</span>
			<span>Nominal dan draf bisa diedit</span>
		</div>
	</section>

	<!-- Blue CTA Banner -->
	<section class="mx-auto max-w-5xl px-4 pb-16 sm:px-6">
		<div class="overflow-hidden rounded-3xl bg-gradient-to-r from-[#1D63ED] via-[#2563EB] to-[#60A5FA] px-8 py-12 text-white shadow-xl shadow-blue-500/20 sm:px-12">
			<div class="max-w-lg">
				<h2 class="text-3xl font-extrabold leading-tight">
					Revisi di luar scope?<br />Cek dampaknya dulu.
				</h2>
				<p class="mt-3 text-sm text-blue-100">
					Perkirakan biaya tambahan dan perubahan tenggat, lalu tinjau draf balasan sebelum dikirim ke klien.
				</p>
				<a
					href="/projects/demo-video-editor"
					class="mt-6 inline-block rounded-full bg-white px-7 py-2.5 text-xs font-bold text-[#1D63ED] shadow-sm transition-transform hover:scale-[1.02]"
				>
					Coba Demo
				</a>
			</div>
		</div>
	</section>

	<!-- Footer -->
	<footer class="relative overflow-hidden bg-[#1D63ED] pt-14 pb-8 text-white">
		<div class="mx-auto max-w-6xl px-4 sm:px-6">
			<div class="flex flex-wrap items-center justify-between gap-4 border-b border-white/15 pb-8">
				<Logo inverted />
				<p class="text-xs text-blue-100">Untuk freelancer yang ingin menjaga batas proyek · Tim ctrlz Tech League 2026</p>
			</div>

			<div class="mt-8 grid gap-8 sm:grid-cols-2 lg:grid-cols-4">
				<div>
					<h4 class="text-sm font-bold">Revisi di luar kesepakatan?</h4>
					<p class="mt-2 text-xs leading-relaxed text-blue-100">
						Cek dampaknya ke biaya dan tenggat, lalu tinjau draf balasan sebelum dikirim.
					</p>
					<a href="/projects/demo-video-editor" class="mt-4 inline-block rounded-full bg-white px-5 py-2 text-xs font-bold text-[#1D63ED]">
						Coba Demo
					</a>
				</div>
				<div>
					<h4 class="text-xs font-bold uppercase tracking-wider text-blue-200">Jelajahi</h4>
					<ul class="mt-3 space-y-2 text-xs text-blue-50">
						<li><a href="#beranda" class="hover:underline">Beranda</a></li>
						<li><a href="#alur-kerja" class="hover:underline">Alur Kerja</a></li>
						<li><a href="#tools-agen" class="hover:underline">Kemampuan Agen</a></li>
						<li><a href="/projects" class="hover:underline">Proyek</a></li>
					</ul>
				</div>
				<div>
					<h4 class="text-xs font-bold uppercase tracking-wider text-blue-200">Fitur Utama</h4>
					<ul class="mt-3 space-y-2 text-xs text-blue-50">
						<li><a href="/projects/new" class="hover:underline">Rangkum Lingkup Proyek</a></li>
						<li><a href="/rate-cards" class="hover:underline">Estimasi Biaya</a></li>
						<li><a href="/settings" class="hover:underline">Cek Dampak Jadwal</a></li>
						<li><a href="/projects/demo-video-editor" class="hover:underline">Draf Balasan</a></li>
					</ul>
				</div>
				<div>
					<h4 class="text-xs font-bold uppercase tracking-wider text-blue-200">Bantuan</h4>
					<ul class="mt-3 space-y-2 text-xs text-blue-50">
						<li><a href="/projects/demo-video-editor" class="hover:underline">Cara Mencoba Demo</a></li>
						<li><a href="/approve/tk_8f92a4c1d7e3" class="hover:underline">Persetujuan Pengiriman</a></li>
					</ul>
				</div>
			</div>

			<div class="pointer-events-none mt-8 select-none text-center text-[18vw] font-extrabold leading-none tracking-tight text-white/10 lg:text-[148px]">
				Takar.in
			</div>

			<div class="mt-4 flex flex-wrap items-center justify-between gap-2 border-t border-white/15 pt-5 text-[11px] text-blue-100">
				<span>© 2026 Takar.in · Karya tim ctrlz (Tech League 2026). Seluruh data demo bersifat sintetis.</span>
				<span>Syarat &amp; Ketentuan • Kebijakan Privasi</span>
			</div>
		</div>
	</footer>
</div>
