<script lang="ts">
	import { onMount } from 'svelte';
	import HeroArt from '#lib/components/HeroArt.svelte';
	import Icon, { type IconName } from '#lib/components/Icon.svelte';
	import Logo from '#lib/components/Logo.svelte';

	const DEMO = '/projects/demo-video-editor';

	let mobileMenu = $state(false);
	let activeStep = $state(2);
	let showAllTools = $state(false);
	let activeSection = $state('beranda');
	let scrollY = $state(0);
	const scrolled = $derived(scrollY > 24);

	const sections = [
		{ id: 'beranda', label: 'Beranda' },
		{ id: 'alur-kerja', label: 'Alur Kerja' },
		{ id: 'tools-agen', label: '7 Tools Agen' },
		{ id: 'proyek-demo', label: 'Proyek Demo' }
	];

	onMount(() => {
		const io = new IntersectionObserver(
			(entries) => {
				for (const e of entries) if (e.isIntersecting) activeSection = e.target.id;
			},
			{ rootMargin: '-35% 0px -60% 0px' }
		);
		for (const s of sections) {
			const el = document.getElementById(s.id);
			if (el) io.observe(el);
		}
		return () => io.disconnect();
	});

	const steps = [
		{
			num: 1,
			title: 'Kunci Batas Proyek',
			desc: 'Tempel brief atau chat kesepakatan awal; agen merangkum deliverable, kuota revisi, dan batasannya untuk kamu verifikasi.'
		},
		{
			num: 2,
			title: 'Deteksi & Takar Otomatis',
			desc: 'Tempel chat klien yang minta tambahan; agen menandai scope creep sekaligus menghitung estimasi biaya dan waktu.'
		},
		{
			num: 3,
			title: 'ACC di Approval Gate',
			desc: 'Kamu tinjau nominal, deadline, dan nada pesan. Setelah disetujui, baru terbit PDF Change Order dan link persetujuan klien.'
		}
	];

	const allSevenTools = [
		{ name: 'extract_scope', desc: 'Membaca brief/chat awal menjadi deliverables, kuota revisi, & exclusions.' },
		{ name: 'classify_request', desc: 'Melabeli chat klien IN_SCOPE, GRAY_AREA, atau OUT_OF_SCOPE.' },
		{ name: 'estimate_cost', desc: 'Menghitung nominal secara deterministik dari Rate Card freelancer.' },
		{ name: 'read_calendar', desc: 'Mengecek jadwal di Google Calendar (atau jadwal demo sintetis).' },
		{ name: 'generate_change_order_pdf', desc: 'Merender dokumen Change Order PDF saat dibutuhkan.' },
		{ name: 'create_approval_link', desc: 'Membuat tautan persetujuan publik tanpa login untuk klien.' },
		{ name: 'schedule_reminder', desc: 'Menjadwalkan pengingat tindak lanjut (H+1, H+3, H+7).' }
	];

	const scenarios: {
		slug: string;
		role: string;
		badge: string;
		deal: string;
		meta: string;
		scenario: string;
		fee: string;
		icon: IconName;
	}[] = [
		{
			slug: 'demo-video-editor',
			role: 'Video Editor',
			badge: 'OUT_OF_SCOPE',
			deal: 'Deal Rp 3.000.000',
			meta: 'Kuota 2x Revisi (Habis)',
			scenario: 'Klien minta tambah 2 scene & versi vertikal Reels',
			fee: '+Rp 600.000 • +2 hari',
			icon: 'clapper'
		},
		{
			slug: 'demo-web-developer',
			role: 'Web Developer',
			badge: 'OUT_OF_SCOPE',
			deal: 'Deal Rp 5.000.000',
			meta: 'Landing Page 5 Section',
			scenario: 'Klien minta tambah halaman admin & sistem login',
			fee: '+Rp 1.500.000 • +4 hari',
			icon: 'code'
		},
		{
			slug: 'demo-desainer-grafis',
			role: 'Desainer Grafis',
			badge: 'GRAY_AREA',
			deal: 'Deal Rp 1.500.000',
			meta: '3 Konsep Feed IG',
			scenario: 'Klien minta ubah konsep total di putaran revisi akhir',
			fee: '+Rp 450.000 • +2 hari',
			icon: 'pen'
		}
	];

	const comparisons = [
		{
			title: 'Tanpa Takar.in',
			sub: 'Cek revisi dan hitung dampaknya sendiri',
			img: '/images/compare-without.webp',
			alt: 'Ilustrasi freelancer kewalahan membalas banyak chat',
			good: false,
			items: [
				'Revisi di luar brief sulit dikenali',
				'Kesepakatan tercecer di riwayat chat',
				'Biaya tambahan dan tenggat baru dikira-kira',
				'Balasan berisiko terkirim tanpa ditinjau'
			]
		},
		{
			title: 'Dengan Takar.in',
			sub: 'Cek dampak revisi sebelum membalas klien',
			img: '/images/compare-with.webp',
			alt: 'Ilustrasi freelancer bekerja dengan daftar scope yang rapi',
			good: true,
			items: [
				'Revisi di luar brief terdeteksi dari chat',
				'Scope, hasil kerja, dan jatah revisi tercatat',
				'Estimasi biaya dan dampak ke tenggat terlihat',
				'Draf perlu disetujui sebelum dikirim'
			]
		}
	];

	const footerCols = [
		{
			title: 'Jelajahi',
			links: [
				{ label: 'Beranda', href: '#beranda' },
				{ label: 'Alur Kerja', href: '#alur-kerja' },
				{ label: 'Kemampuan Agen', href: '#tools-agen' },
				{ label: 'Proyek', href: '/projects' }
			]
		},
		{
			title: 'Fitur Utama',
			links: [
				{ label: 'Rangkum Lingkup Proyek', href: '/projects/new' },
				{ label: 'Estimasi Biaya', href: '/rate-cards' },
				{ label: 'Cek Dampak Jadwal', href: '/rate-cards' },
				{ label: 'Draf Balasan', href: DEMO }
			]
		},
		{
			title: 'Bantuan',
			links: [
				{ label: 'Cara Mencoba Demo', href: '#proyek-demo' },
				{ label: 'Persetujuan Pengiriman', href: '/approve/tk_8f92a4c1d7e3' }
			]
		}
	];
</script>

<svelte:head><title>Takar.in — Berhenti Revisi Gratis, Tanpa Merusak Relasi Klien</title></svelte:head>

<svelte:window bind:scrollY onkeydown={(e) => e.key === 'Escape' && (mobileMenu = false)} />

{#snippet waves(cls: string)}
	<svg class="absolute hidden h-[42px] w-[80px] text-accent lg:block {cls}" viewBox="0 0 80 42" fill="none" stroke="currentColor" stroke-width="4" aria-hidden="true">
		{#each [0, 22] as dy}
			<path d="M1.5 {17 + dy}C8 {12 + dy} 13 {3 + dy} 21 {3 + dy}S32 {15 + dy} 40 {15 + dy} 51 {3 + dy} 59 {4 + dy} 70 {12 + dy} 78.5 {1 + dy}" transform="translate(0 1)" />
		{/each}
	</svg>
{/snippet}

<div class="overflow-x-clip bg-white">
	<header class="sticky top-0 z-40 transition-colors duration-200 {scrolled ? 'bg-white/90 backdrop-blur-md' : ''}">
		<div class="mx-auto flex max-w-[1440px] items-center h-[88px] justify-between px-4 sm:px-8 lg:px-[6%]">
			<a href="/" class="shrink-0" aria-label="Beranda Takar.in"><Logo class="w-[116px]" /></a>

			<nav class="hidden items-center gap-1 rounded-full bg-white p-2 whitespace-nowrap shadow-soft lg:flex" aria-label="Navigasi">
				{#each sections as s (s.id)}
					<a
						href="#{s.id}"
						class="rounded-full px-3 py-2 text-sm leading-5 transition-colors xl:px-4 xl:text-base xl:leading-5 {activeSection === s.id
							? 'bg-brand font-medium text-white'
							: 'text-[#8a8a8a] hover:text-brand'}"
					>
						{s.label}
					</a>
				{/each}
			</nav>

			<div class="hidden items-center gap-3 lg:flex">
				<a href="/login" class="btn btn-outline border-2 px-5 py-2.5 text-sm whitespace-nowrap xl:px-6 xl:py-3 xl:text-base xl:leading-5">Masuk</a>
				<a href={DEMO} class="btn btn-primary px-5 py-2.5 text-sm whitespace-nowrap xl:px-6 xl:py-3 xl:text-base xl:leading-5">Coba Demo Gratis</a>
			</div>

			<button
				type="button"
				onclick={() => (mobileMenu = true)}
				aria-label="Buka navigasi"
				class="flex h-[42px] w-[42px] items-center justify-center rounded-xl border border-line bg-white lg:hidden"
			>
				<Icon name="menu" stroke={2.4} />
			</button>
		</div>
	</header>

	{#if mobileMenu}
		<div class="fixed inset-0 z-50 flex justify-end lg:hidden">
			<button type="button" class="flex-1 bg-[#0f1423]/70" onclick={() => (mobileMenu = false)} aria-label="Tutup menu"></button>
			<div class="flex w-[82%] max-w-[330px] flex-col bg-white p-5" role="dialog" aria-modal="true" aria-label="Navigasi">
				<div class="mb-6 flex items-center justify-between">
					<Logo class="w-[108px]" />
					<button type="button" onclick={() => (mobileMenu = false)} aria-label="Tutup" class="inset flex h-10 w-10 items-center justify-center">
						<Icon name="close" />
					</button>
				</div>
				<nav class="flex flex-col gap-1.5">
					{#each sections as s (s.id)}
						<a
							href="#{s.id}"
							onclick={() => (mobileMenu = false)}
							class="rounded-full px-4 py-3 text-[15px] font-medium {activeSection === s.id ? 'bg-brand text-white' : 'text-body hover:bg-brand-soft'}"
						>
							{s.label}
						</a>
					{/each}
				</nav>
				<div class="mt-auto flex flex-col gap-2.5 border-t border-line pt-4">
					<a href="/login" class="btn btn-outline py-3 text-sm">Masuk</a>
					<a href={DEMO} class="btn btn-primary py-3 text-sm">Coba Demo Gratis</a>
				</div>
			</div>
		</div>
	{/if}

	<div class="hero-wash -mt-[88px] pt-[88px]">
		<section id="beranda" class="hero mx-auto max-w-[1440px] px-4 pt-8 pb-14 sm:px-8 lg:relative lg:px-[6.25%] lg:pt-0 lg:pb-0">
			<div class="hero-copy animate-rise">
				<h1 class="hero-title font-medium">
					Berhenti Revisi Gratis, <span class="text-brand">Tanpa Merusak Relasi Klien</span>
				</h1>
				<p class="mt-5 max-w-[535px] text-[15px] leading-[1.35] text-body lg:mt-6 lg:max-w-[calc(535*var(--v))] xl:text-lg xl:leading-[1.3]">
					Takar.in menandai permintaan di luar kesepakatan, menghitung estimasi biaya dan deadline, lalu
					menyiapkan draf balasan sopan. Terkirim hanya kalau kamu setuju.
				</p>
				<div class="mt-8 flex flex-col items-start gap-3 sm:flex-row lg:mt-8">
					<a href={DEMO} class="btn btn-primary btn-lg shadow-soft lg:max-xl:px-5 lg:max-xl:py-2.5 lg:max-xl:text-[15px]">Coba Demo</a>
					<a href="/projects/new" class="btn btn-outline btn-lg lg:max-xl:px-5 lg:max-xl:py-2.5 lg:max-xl:text-[15px]">Buat Proyek Baru</a>
				</div>
				<div class="mt-12 hidden gap-1.5 lg:mt-[calc(120*var(--v))] lg:flex" aria-hidden="true">
					<span class="h-1.5 w-5 rounded-full bg-brand/30"></span>
					<span class="h-1.5 w-10 rounded-full bg-brand"></span>
					<span class="h-1.5 w-5 rounded-full bg-brand/30"></span>
					<span class="h-1.5 w-5 rounded-full bg-brand/30"></span>
				</div>
			</div>
			<div class="hero-art mt-14 lg:mt-0"><HeroArt /></div>
		</section>
	</div>

	<section id="alur-kerja" class="mx-auto grid max-w-[1440px] scroll-mt-20 items-end gap-12 px-4 py-14 sm:px-8 lg:grid-cols-[650fr_528fr] lg:gap-[6%] lg:px-[6%] lg:py-20">
		<div>
			<p class="text-lg text-[#5f9fb8] lg:text-xl">Alur Kerja</p>
			<h2 class="section-title mt-2">Menjaga Batas Proyek, <br class="hidden lg:block" /><span class="text-brand">Tanpa Ribet</span></h2>
			<p class="mt-3 max-w-[640px] text-[15px] leading-snug lg:text-base">
				Dari obrolan klien sampai persetujuan tambahan biaya—semua terukur dan tetap di bawah kendalimu.
			</p>

			<div class="mt-10 space-y-4 lg:mt-16 lg:space-y-9">
				{#each steps as step (step.num)}
					{@const open = activeStep === step.num}
					<button
						type="button"
						aria-expanded={open}
						onclick={() => (activeStep = step.num)}
						class="flex w-full items-center gap-4 rounded-[1.625rem] bg-white p-4 text-left shadow-[0_8px_36px_-6px_rgb(17_24_39/0.09)] transition-shadow hover:shadow-float lg:px-6"
					>
						<span class="flex h-14 w-14 shrink-0 items-center justify-center self-start rounded-full bg-accent-soft font-mono text-3xl font-bold text-brand lg:h-[84px] lg:w-[84px] lg:rounded-[1.625rem] lg:text-[40px]">
							{step.num}
						</span>
						<span class="min-w-0 flex-1">
							<span class="block text-[17px] font-medium lg:text-[22px]">{step.title}</span>
							<span class="grid transition-[grid-template-rows] duration-300 {open ? 'grid-rows-[1fr]' : 'grid-rows-[0fr]'}">
								<span class="overflow-hidden">
									<span class="block pt-1.5 text-sm leading-snug text-muted lg:max-w-[480px] lg:text-lg lg:leading-[1.25]">{step.desc}</span>
								</span>
							</span>
						</span>
						{#if !open}
							<Icon name="chevron" class="h-7 w-7 text-brand lg:mr-6" />
						{/if}
					</button>
				{/each}
			</div>
		</div>

		<div class="relative">
			<div class="overflow-hidden rounded-[1.875rem] shadow-soft">
			<img
				src="/images/workflow.webp"
				alt="Freelancer bersemangat di depan laptop"
				width="999"
				height="1138"
				loading="lazy"
				class="aspect-[4/3] w-full scale-[1.18] object-cover object-[50%_66%] lg:aspect-auto lg:scale-100"
			/>
			</div>
			<svg class="absolute left-[1.5%] hidden w-[21.5%] text-brand lg:block" style="top:-7.2%" viewBox="0 0 113 86" fill="currentColor" aria-hidden="true">
				{#each [0, 1, 2, 3] as r}
					{#each [0, 1, 2, 3, 4] as c}
						<circle cx={3.6 + c * 26.4} cy={3.6 + r * 26.3} r="3.5" />
					{/each}
				{/each}
			</svg>
			{@render waves('-right-[8.5%] top-[11.5%]')}
			{@render waves('-left-[7.5%] top-[64%]')}
			{@render waves('-right-[8.5%] top-[87%]')}
		</div>
	</section>

	<section id="tools-agen" class="mx-auto max-w-[1280px] scroll-mt-20 px-4 py-14 sm:px-8 lg:py-20">
		<h2 class="section-title mx-auto max-w-[760px] text-center">Dibekali <span class="text-brand">Tools Terukur</span> Untuk Menjaga Batas Kerja</h2>
		<p class="mx-auto mt-5 max-w-[720px] text-center text-[15px] leading-snug lg:text-base">
			Bukan sekadar ringkasan chat—agen membaca konteks proyek, menghitung dampak <em>change order</em>, lalu
			berhenti di pintu persetujuanmu.
		</p>

		<div class="mt-10 grid gap-4 sm:grid-cols-2 lg:mt-16 lg:grid-cols-4 lg:gap-6">
			{#snippet tool(title: string, icon: 'scope' | 'cost' | 'calendar' | 'chat')}
				<svg class="h-[60px] w-[60px] text-brand" viewBox="0 0 60 60" fill="none" aria-hidden="true">
					{#if icon === 'scope'}
						<rect x="6" y="6" width="47" height="50" rx="5" stroke="currentColor" stroke-width="6" />
						<path d="M17 3h25a2 2 0 0 1 2 2v11H15V5a2 2 0 0 1 2-2z" fill="currentColor" />
						<path d="M20 33l7.5 7.5L41 27" stroke="currentColor" stroke-width="5" />
					{:else if icon === 'cost'}
						<g stroke="currentColor" stroke-width="1.7" fill="#cfe0fb">
							<path d="M2 37v10c0 5 10 9 22 9s22-4 22-9V37" /><path d="M15 13v9c0 5 10 9 22 9s22-4 22-9v-9" />
							<ellipse cx="24" cy="37" rx="22" ry="8.5" fill="#f5faff" /><ellipse cx="37" cy="13" rx="22" ry="8.5" fill="#f5faff" />
							<path d="M10 43.5v9.5M18 45.5v10M30 45.5v10M39 43v9.5M23 19.5v9M31 21.5v9.5M43 21.5v9.5M52 19v9" />
						</g>
					{:else if icon === 'calendar'}
						<path d="M29 53H10a4 4 0 0 1-4-4V14a4 4 0 0 1 4-4h38a4 4 0 0 1 4 4v14M6 21h46M18 3v11M40 3v11" stroke="currentColor" stroke-width="6" />
						<circle cx="43" cy="43" r="13.5" stroke="currentColor" stroke-width="5.5" /><path d="M43 35v9h6.5" stroke="currentColor" stroke-width="4.5" />
					{:else}
						<path d="M8 6h44a4 4 0 0 1 4 4v32a4 4 0 0 1-4 4H16L4.5 56V10A4 4 0 0 1 8 6z" stroke="currentColor" stroke-width="5.5" stroke-linejoin="round" />
						<path d="M28 20v6c0 5-3 8-7 9l-1-3c2-.8 3-2 3-4h-4v-8zM43 20v6c0 5-3 8-7 9l-1-3c2-.8 3-2 3-4h-4v-8z" fill="currentColor" />
					{/if}
				</svg>
				<h3 class="mt-4 text-xl font-medium">{title}</h3>
			{/snippet}
			<div class="tool-card">{@render tool('Ekstraksi Scope Awal', 'scope')}<p>Rangkum <em>brief</em>, <em>deliverable</em>, dan batas revisi sejak awal.</p></div>
			<div class="tool-card">{@render tool('Kalkulasi Tarif Adil', 'cost')}<p>Taksir biaya dari tarif, tingkat kerumitan, dan riwayat revisi.</p></div>
			<div class="tool-card">{@render tool('Cek Dampak Jadwal', 'calendar')}<p>Cek pergeseran <em>deadline</em> dan bentrok jadwal revisi.</p></div>
			<div class="tool-card">{@render tool('Draf Balasan Sopan', 'chat')}<p>Susun <em>change order</em> atau balasan yang tegas dan sopan.</p></div>
		</div>

		<div class="mt-8 text-center">
			<button
				type="button"
				aria-expanded={showAllTools}
				onclick={() => (showAllTools = !showAllTools)}
				class="inline-flex items-center gap-1.5 text-[15px] font-medium text-brand hover:underline"
			>
				{showAllTools ? 'Sembunyikan daftar lengkap' : 'Lihat seluruh 7 tools agen'}
				<Icon name="chevron" class="h-4 w-4 transition-transform {showAllTools ? 'rotate-180' : ''}" />
			</button>
		</div>
		{#if showAllTools}
			<ol class="mt-6 grid gap-x-8 sm:grid-cols-2">
				{#each allSevenTools as t (t.name)}
					<li class="border-t border-line py-4">
						<code class="font-mono text-sm font-semibold text-brand">{t.name}</code>
						<p class="mt-1 text-sm text-body">{t.desc}</p>
					</li>
				{/each}
			</ol>
		{/if}
	</section>

	<section id="proyek-demo" class="mx-auto max-w-[1364px] scroll-mt-20 px-4 py-14 sm:px-8 lg:py-20">
		<h2 class="section-title mx-auto max-w-[760px] text-center">Proyek Tetap Jalan, <span class="text-brand"><em>Change Order</em> Tercatat Rapi</span></h2>
		<p class="mx-auto mt-5 max-w-[680px] text-center text-[15px] leading-snug lg:text-base">
			Cuplikan proyek demo yang dijaga Takar.in—mulai dari deteksi revisi di luar <em>brief</em> sampai estimasi
			biaya dan <em>deadline</em> tambahannya.
		</p>

		<div class="mt-10 grid gap-5 md:grid-cols-2 lg:mt-14 lg:grid-cols-3 lg:gap-6">
			{#each scenarios as sc (sc.slug)}
				<article class="flex flex-col rounded-[1.25rem] border border-[#e5e7eb] bg-white p-4 transition-shadow hover:shadow-float sm:p-6">
					<div class="flex items-center gap-3">
						<span class="flex h-14 w-14 shrink-0 items-center justify-center rounded-xl bg-[#edf4fe] text-brand">
							<Icon name={sc.icon} class="h-7 w-7" stroke={1.8} />
						</span>
						<h3 class="flex-1 text-lg leading-tight font-medium">{sc.role}</h3>
						<span class="badge tone-accent">{sc.badge}</span>
					</div>
					<p class="mt-5 flex flex-wrap items-center gap-x-2 text-xs text-muted">
						<span class="num text-sm font-bold text-ink">{sc.deal}</span>
						<span class="h-1.5 w-1.5 rounded-full bg-[#6b7280]"></span>
						{sc.meta}
					</p>
					<div class="mt-4 flex-1 rounded-xl bg-[#f6fafe] px-3 py-3.5">
						<p class="text-xs font-medium text-muted">Skenario:</p>
						<p class="mt-1 max-w-[300px] text-[15px] leading-snug">{sc.scenario}</p>
					</div>
					<div class="mt-5 flex flex-wrap items-center justify-between gap-2 border-t border-[#e5e7eb] pt-2 text-xs">
						<span>Estimasi AI:</span>
						<span class="num text-sm text-brand">{sc.fee}</span>
					</div>
					<a href="/projects/{sc.slug}" class="btn btn-primary btn-lg mt-4">Coba Skenario Ini</a>
				</article>
			{/each}
		</div>
		<div class="mt-12 text-center">
			<a href="/projects" class="btn btn-primary btn-lg px-12 shadow-soft">Lihat Semua</a>
		</div>
	</section>

	<div class="bg-[#fcfcfc]">
		<section class="mx-auto max-w-[1184px] px-4 py-14 sm:px-8 lg:px-8">
			<h2 class="section-title text-center">Revisi klien, <span class="text-brand">tanpa tebak-tebakan</span></h2>
			<p class="mx-auto mt-3 max-w-[720px] text-center text-base text-body lg:text-lg">
				Bandingkan cara mengelola revisi, biaya, dan tenggat dengan dan tanpa Takar.in.
			</p>

			<div class="mt-6 grid gap-5 lg:grid-cols-2 lg:gap-6">
				{#each comparisons as c (c.title)}
					<div class="rounded-[1.625rem] border bg-[#fcfcfc] px-4 py-5 sm:px-6 {c.good ? 'border-[#b4cdf7]' : 'border-[#e3ebfa]'}">
						<h3 class="text-center text-[22px] font-medium {c.good ? 'text-brand-deep' : ''}">{c.title}</h3>
						<p class="mt-1 text-center text-sm text-body">{c.sub}</p>
						<img src={c.img} alt={c.alt} width="780" height="280" loading="lazy" class="mx-auto mt-5 w-full max-w-[415px] mix-blend-multiply" />
						<ul class="mt-6 space-y-2.5 border-t pt-5 text-[15px] text-[#3f3f46] lg:text-base {c.good ? 'border-[#b4cdf7]' : 'border-[#dbe4f3]'}">
							{#each c.items as item}
								<li class="flex items-center justify-between gap-3">
									{item}
									<span class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full border border-[#dbe7fb] bg-[#eff6ff] {c.good ? 'text-brand' : 'text-bad'}">
										<Icon name={c.good ? 'check' : 'close'} class="h-3 w-3" stroke={2.4} />
									</span>
								</li>
							{/each}
						</ul>
					</div>
				{/each}
			</div>

			<div class="mt-7 flex flex-col items-center justify-center gap-3 text-sm text-body sm:flex-row sm:gap-7">
				<span class="flex items-center gap-2"><Icon name="lock" class="h-[18px] w-[18px] text-brand" />Balasan tidak dikirim otomatis</span>
				<span class="flex items-center gap-2"><Icon name="edit" class="h-[18px] w-[18px] text-brand" />Nominal dan draf bisa diedit</span>
			</div>
		</section>

		<section class="mx-auto max-w-[1230px] px-4 pt-10 pb-14 sm:px-8">
			<div class="cta relative overflow-hidden rounded-[1.25rem] text-white shadow-soft lg:h-[392px]">
				<div class="relative z-10 p-5 sm:p-10 lg:max-w-[600px] lg:px-[76px] lg:py-[84px] lg:pr-0">
					<h2 class="text-[26px] leading-[1.15] tracking-[-0.01em] lg:text-[43px]">Revisi di luar scope?<br />Cek dampaknya dulu.</h2>
					<p class="mt-4 max-w-[510px] text-base leading-snug lg:text-[17px]">
						Perkirakan biaya tambahan dan perubahan tenggat, lalu tinjau draf balasan sebelum dikirim ke klien.
					</p>
					<a href={DEMO} class="btn mt-4 w-full bg-white py-3 text-base text-[#123a63] transition-colors hover:bg-brand-soft sm:w-auto sm:px-6">Coba Demo</a>
				</div>
				<img
					src="/images/cta-freelancer.webp"
					alt="Freelancer memegang laptop dan kacamatanya"
					width="840"
					height="698"
					loading="lazy"
					class="relative mx-auto w-[88%] max-w-[420px] lg:absolute lg:right-[4.5%] lg:bottom-0 lg:w-[446px] lg:max-w-none"
				/>
			</div>
		</section>
	</div>

	<footer class="bg-brand-deep text-white">
		<div class="mx-auto max-w-[1384px] px-4 pt-10 pb-8 sm:px-8 lg:pt-12">
			<div class="flex flex-col gap-3 border-b border-white/70 pb-4 sm:flex-row sm:items-center sm:justify-between">
				<Logo inverted class="w-[158px] sm:ml-5" />
				<p class="text-[15px] lg:text-base">Untuk freelancer yang ingin menjaga batas proyek</p>
			</div>

			<div class="mt-8 grid gap-9 sm:grid-cols-2 lg:mt-10 lg:grid-cols-[563fr_265fr_265fr_228fr] lg:gap-0">
				<div>
					<h3 class="text-lg font-medium">Revisi di luar kesepakatan?</h3>
					<p class="mt-3 max-w-[420px] text-[15px] leading-snug text-white/75 lg:text-base lg:leading-snug">
						Cek dampaknya ke biaya dan tenggat, lalu tinjau draf balasan sebelum dikirim.
					</p>
					<a href={DEMO} class="btn mt-4 bg-white px-6 py-3 text-[15px] text-brand-deep hover:bg-brand-soft">Coba Demo</a>
				</div>
				{#each footerCols as col (col.title)}
					<div>
						<h3 class="text-lg font-medium">{col.title}</h3>
						<ul class="mt-4 space-y-2.5">
							{#each col.links as l (l.label)}
								<li><a href={l.href} class="text-[15px] text-white/75 transition-colors hover:text-white lg:text-base">{l.label}</a></li>
							{/each}
						</ul>
					</div>
				{/each}
			</div>

			<div class="watermark pointer-events-none my-14 text-center font-extrabold select-none lg:my-20" aria-hidden="true">Takar.in</div>

			<div class="flex flex-col gap-2 border-t border-white/70 pt-5 text-sm text-white/85 sm:flex-row sm:justify-between">
				<span>© 2026 Takar.in. Hak cipta dilindungi.</span>
				<span>Tim ctrlz · Tech League 2026 · Seluruh data demo sintetis</span>
			</div>
		</div>
	</footer>
</div>

<style>
	.hero-wash {
		background:
			radial-gradient(75% 90% at 100% 0%, #e2ebff 0%, rgb(226 235 255 / 0.55) 40%, transparent 78%), #fff;
	}
	.hero-title {
		font-size: clamp(1.9rem, 8.3vw, 3rem);
		line-height: 1.13;
		text-wrap: balance;
	}
	.section-title {
		font-size: clamp(1.75rem, 3.9vw, 3.5rem);
		line-height: 1.16;
		font-weight: 500;
		letter-spacing: -0.005em;
		text-wrap: balance;
	}
	.tool-card {
		border-radius: 1rem;
		background: var(--color-accent-wash);
		padding: 1.625rem 1.5rem 1.5rem;
		box-shadow: 0 8px 36px -6px rgb(17 24 39 / 0.08);
	}
	.tool-card :global(p) {
		margin-top: 0.5rem;
		font-size: 1rem;
		line-height: 1.25;
		color: var(--color-muted);
	}
	.cta {
		background: linear-gradient(100deg, #2563eb 0%, #2563eb 45%, #8fabef 70%, #e6e5e6 100%);
	}
	.watermark {
		font-size: min(21vw, 216px);
		line-height: 1;
		letter-spacing: 0.04em;
		color: transparent;
		background: linear-gradient(180deg, rgb(255 255 255 / 0.5) 10%, rgb(255 255 255 / 0.08) 95%);
		background-clip: text;
	}
	@media (min-width: 64rem) {
		/* 1 unit = 1px pada frame Figma selebar 1440 */
		.hero {
			--v: calc(min(100vw, 1440px) / 1440);
			min-height: calc(850 * var(--v));
		}
		.hero-title {
			font-size: calc(60 * var(--v));
			line-height: 1.2;
			text-wrap: wrap;
		}
		.hero-copy {
			width: calc(590 * var(--v));
			padding-top: calc(118 * var(--v));
		}
		.hero-art {
			position: absolute;
			left: 54.2%;
			top: calc(146 * var(--v));
			width: calc(575 * var(--v));
		}
	}
	@media (max-width: 63.99rem) {
		.cta {
			background: linear-gradient(100deg, #2563eb 0%, #2563eb 48%, #8fabef 78%, #e6e5e6 105%);
		}
	}
</style>
