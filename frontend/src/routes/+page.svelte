<script lang="ts">
	import { onMount } from "svelte";
	import HeroArt from "#lib/components/HeroArt.svelte";
	import Icon, { type IconName } from "#lib/components/Icon.svelte";
	import Logo from "#lib/components/Logo.svelte";
	import { i18n, tr } from "#lib/i18n.svelte.ts";

	const DEMO = "/projects/demo-video-editor";

	let mobileMenu = $state(false);
	let activeStep = $state(2);
	let showAllTools = $state(false);
	let activeSection = $state("beranda");
	let scrollY = $state(0);
	const scrolled = $derived(scrollY > 24);

	const sections = $derived([
		{ id: "beranda", label: tr("Home", "Beranda") },
		{ id: "alur-kerja", label: tr("Workflow", "Alur Kerja") },
		{ id: "tools-agen", label: tr("7 Agent Tools", "7 Tools Agen") },
		{ id: "proyek-demo", label: tr("Demo Projects", "Proyek Demo") },
	]);

	onMount(() => {
		const io = new IntersectionObserver(
			(entries) => {
				for (const e of entries)
					if (e.isIntersecting) activeSection = e.target.id;
			},
			{ rootMargin: "-35% 0px -60% 0px" },
		);
		for (const s of sections) {
			const el = document.getElementById(s.id);
			if (el) io.observe(el);
		}
		return () => io.disconnect();
	});

	const steps = $derived([
		{
			num: 1,
			title: tr("Lock Project Boundaries", "Kunci Batas Proyek"),
			desc: tr(
				"Paste the brief or initial agreement chat; the agent summarizes deliverables, revision quotas, and boundaries for you to verify.",
				"Tempel brief atau chat kesepakatan awal; agen merangkum deliverable, kuota revisi, dan batasannya untuk kamu verifikasi.",
			),
		},
		{
			num: 2,
			title: tr("Auto-Detect & Estimate", "Deteksi & Takar Otomatis"),
			desc: tr(
				"Paste client messages requesting extras; the agent flags scope creep and calculates estimated costs and timeline impact.",
				"Tempel chat klien yang minta tambahan; agen menandai scope creep sekaligus menghitung estimasi biaya dan waktu.",
			),
		},
		{
			num: 3,
			title: tr("Review at the Approval Gate", "ACC di Approval Gate"),
			desc: tr(
				"Review the fee, deadline, and message tone. Only after your approval does it issue a Change Order PDF and client approval link.",
				"Kamu tinjau nominal, deadline, dan nada pesan. Setelah disetujui, baru terbit PDF Change Order dan link persetujuan klien.",
			),
		},
	]);

	const allSevenTools = $derived([
		{
			name: "extract_scope",
			desc: tr(
				"Reads the initial brief/chat into deliverables, revision quotas, & exclusions.",
				"Membaca brief/chat awal menjadi deliverables, kuota revisi, & exclusions.",
			),
		},
		{
			name: "classify_request",
			desc: tr(
				"Labels client messages as IN_SCOPE, GRAY_AREA, or OUT_OF_SCOPE.",
				"Melabeli chat klien IN_SCOPE, GRAY_AREA, atau OUT_OF_SCOPE.",
			),
		},
		{
			name: "estimate_cost",
			desc: tr(
				"Deterministically calculates fees from the freelancer's Rate Card.",
				"Menghitung nominal secara deterministik dari Rate Card freelancer.",
			),
		},
		{
			name: "read_calendar",
			desc: tr(
				"Checks availability in Google Calendar (or a synthetic demo schedule).",
				"Mengecek jadwal di Google Calendar (atau jadwal demo sintetis).",
			),
		},
		{
			name: "generate_change_order_pdf",
			desc: tr(
				"Renders the Change Order PDF document when needed.",
				"Merender dokumen Change Order PDF saat dibutuhkan.",
			),
		},
		{
			name: "create_approval_link",
			desc: tr(
				"Creates a public, login-free approval link for the client.",
				"Membuat tautan persetujuan publik tanpa login untuk klien.",
			),
		},
		{
			name: "schedule_reminder",
			desc: tr(
				"Schedules follow-up reminders (D+1, D+3, D+7).",
				"Menjadwalkan pengingat tindak lanjut (H+1, H+3, H+7).",
			),
		},
	]);

	const scenarios: {
		slug: string;
		role: string;
		badge: string;
		deal: string;
		meta: string;
		scenario: string;
		fee: string;
		icon: IconName;
	}[] = $derived([
		{
			slug: "demo-video-editor",
			role: tr("Video Editor", "Video Editor"),
			badge: "OUT_OF_SCOPE",
			deal: tr("Deal Rp 3,000,000", "Deal Rp 3.000.000"),
			meta: tr("2x Revision Quota (Used Up)", "Kuota 2x Revisi (Habis)"),
			scenario: tr(
				"Client asks for 2 extra scenes & a vertical Reels version",
				"Klien minta tambah 2 scene & versi vertikal Reels",
			),
			fee: tr("+Rp 600,000 • +2 days", "+Rp 600.000 • +2 hari"),
			icon: "clapper",
		},
		{
			slug: "demo-web-developer",
			role: tr("Web Developer", "Web Developer"),
			badge: "OUT_OF_SCOPE",
			deal: tr("Deal Rp 5,000,000", "Deal Rp 5.000.000"),
			meta: tr("5-Section Landing Page", "Landing Page 5 Section"),
			scenario: tr(
				"Client asks to add an admin dashboard & login system",
				"Klien minta tambah halaman admin & sistem login",
			),
			fee: tr("+Rp 1,500,000 • +4 days", "+Rp 1.500.000 • +4 hari"),
			icon: "code",
		},
		{
			slug: "demo-desainer-grafis",
			role: tr("Graphic Designer", "Desainer Grafis"),
			badge: "GRAY_AREA",
			deal: tr("Deal Rp 1,500,000", "Deal Rp 1.500.000"),
			meta: tr("3 IG Feed Concepts", "3 Konsep Feed IG"),
			scenario: tr(
				"Client asks for a complete concept overhaul in the final revision round",
				"Klien minta ubah konsep total di putaran revisi akhir",
			),
			fee: tr("+Rp 450,000 • +2 days", "+Rp 450.000 • +2 hari"),
			icon: "pen",
		},
	]);

	const comparisons = $derived([
		{
			title: tr("Without Takar.in", "Tanpa Takar.in"),
			sub: tr(
				"Track revisions and calculate impacts manually",
				"Cek revisi dan hitung dampaknya sendiri",
			),
			img: "/images/compare-without.webp",
			alt: tr(
				"Illustration of a freelancer overwhelmed replying to many chats",
				"Ilustrasi freelancer kewalahan membalas banyak chat",
			),
			good: false,
			items: [
				tr(
					"Out-of-brief revisions are hard to spot",
					"Revisi di luar brief sulit dikenali",
				),
				tr(
					"Agreements get buried across chat history",
					"Kesepakatan tercecer di riwayat chat",
				),
				tr(
					"Extra fees and new deadlines are guesswork",
					"Biaya tambahan dan tenggat baru dikira-kira",
				),
				tr(
					"Replies risk being sent without review",
					"Balasan berisiko terkirim tanpa ditinjau",
				),
			],
		},
		{
			title: tr("With Takar.in", "Dengan Takar.in"),
			sub: tr(
				"Check revision impact before replying to clients",
				"Cek dampak revisi sebelum membalas klien",
			),
			img: "/images/compare-with.webp",
			alt: tr(
				"Illustration of a freelancer working with an organized scope list",
				"Ilustrasi freelancer bekerja dengan daftar scope yang rapi",
			),
			good: true,
			items: [
				tr(
					"Out-of-brief revisions are detected from chat",
					"Revisi di luar brief terdeteksi dari chat",
				),
				tr(
					"Scope, deliverables, and revision quotas stay logged",
					"Scope, hasil kerja, dan jatah revisi tercatat",
				),
				tr(
					"Cost estimates and deadline impacts stay visible",
					"Estimasi biaya dan dampak ke tenggat terlihat",
				),
				tr(
					"Drafts require your approval before sending",
					"Draf perlu disetujui sebelum dikirim",
				),
			],
		},
	]);

	const footerCols = $derived([
		{
			title: tr("Explore", "Jelajahi"),
			links: [
				{ label: tr("Home", "Beranda"), href: "#beranda" },
				{ label: tr("Workflow", "Alur Kerja"), href: "#alur-kerja" },
				{
					label: tr("Agent Capabilities", "Kemampuan Agen"),
					href: "#tools-agen",
				},
				{ label: tr("Projects", "Proyek"), href: "/projects" },
			],
		},
		{
			title: tr("Core Features", "Fitur Utama"),
			links: [
				{
					label: tr(
						"Summarize Project Scope",
						"Rangkum Lingkup Proyek",
					),
					href: "/projects/new",
				},
				{
					label: tr("Cost Estimation", "Estimasi Biaya"),
					href: "/rate-cards",
				},
				{
					label: tr("Schedule Impact Check", "Cek Dampak Jadwal"),
					href: "/rate-cards",
				},
				{ label: tr("Reply Drafts", "Draf Balasan"), href: DEMO },
			],
		},
		{
			title: tr("Help", "Bantuan"),
			links: [
				{
					label: tr("How to Try the Demo", "Cara Mencoba Demo"),
					href: "#proyek-demo",
				},
				{
					label: tr("Delivery Approval", "Persetujuan Pengiriman"),
					href: "/approve/tk_8f92a4c1d7e3",
				},
			],
		},
	]);
</script>

<svelte:head>
	<title
		>{tr(
			"Takar.in — Stop Free Revisions, Without Damaging Client Relationships",
			"Takar.in — Berhenti Revisi Gratis, Tanpa Merusak Relasi Klien",
		)}</title
	>
</svelte:head>

<svelte:window
	bind:scrollY
	onkeydown={(e) => e.key === "Escape" && (mobileMenu = false)}
/>

{#snippet waves(cls: string)}
	<svg
		class="absolute hidden h-[42px] w-[80px] text-accent lg:block {cls}"
		viewBox="0 0 80 42"
		fill="none"
		stroke="currentColor"
		stroke-width="4"
		aria-hidden="true"
	>
		{#each [0, 22] as dy}
			<path
				d="M1.5 {17 + dy}C8 {12 + dy} 13 {3 + dy} 21 {3 + dy}S32 {15 +
					dy} 40 {15 + dy} 51 {3 + dy} 59 {4 + dy} 70 {12 +
					dy} 78.5 {1 + dy}"
				transform="translate(0 1)"
			/>
		{/each}
	</svg>
{/snippet}

<div class="overflow-x-clip bg-surface">
	<header
		class="sticky top-0 z-40 transition-colors duration-200 {scrolled
			? 'bg-surface/90 backdrop-blur-md'
			: ''}"
	>
		<div
			class="mx-auto flex max-w-[1440px] items-center h-[88px] justify-between px-4 sm:px-8 lg:px-[6%]"
		>
			<a
				href="/"
				class="shrink-0"
				aria-label={tr("Takar.in Home", "Beranda Takar.in")}
			>
				<Logo class="w-[116px]" />
			</a>

			<nav
				class="hidden items-center gap-1 rounded-full bg-surface p-2 whitespace-nowrap shadow-soft dark:border dark:border-line lg:flex"
				aria-label={tr("Navigation", "Navigasi")}
			>
				{#each sections as s (s.id)}
					<a
						href="#{s.id}"
						class="rounded-full px-3 py-2 text-sm leading-5 transition-colors xl:px-4 xl:text-base xl:leading-5 {activeSection ===
						s.id
							? 'bg-brand font-medium text-white'
							: 'text-muted hover:text-brand'}"
					>
						{s.label}
					</a>
				{/each}
			</nav>

			<div class="hidden items-center gap-3 lg:flex">
				<a
					href="/login"
					class="btn btn-outline border-2 px-5 py-2.5 text-sm whitespace-nowrap xl:px-6 xl:py-3 xl:text-base xl:leading-5"
				>
					{tr("Sign In", "Masuk")}
				</a>
				<a
					href={DEMO}
					class="btn btn-primary px-5 py-2.5 text-sm whitespace-nowrap xl:px-6 xl:py-3 xl:text-base xl:leading-5"
				>
					{tr("Try Free Demo", "Coba Demo Gratis")}
				</a>
			</div>

			<button
				type="button"
				onclick={() => (mobileMenu = true)}
				aria-label={tr("Open navigation", "Buka navigasi")}
				class="flex h-[42px] w-[42px] items-center justify-center rounded-xl border border-line bg-surface lg:hidden"
			>
				<Icon name="menu" stroke={2.4} />
			</button>
		</div>
	</header>

	{#if mobileMenu}
		<div class="fixed inset-0 z-50 flex justify-end lg:hidden">
			<button
				type="button"
				class="flex-1 bg-[#0f1423]/70"
				onclick={() => (mobileMenu = false)}
				aria-label={tr("Close menu", "Tutup menu")}
			></button>
			<div
				class="flex w-[82%] max-w-[330px] flex-col bg-surface p-5"
				role="dialog"
				aria-modal="true"
				aria-label={tr("Navigation", "Navigasi")}
			>
				<div class="mb-6 flex items-center justify-between">
					<Logo class="w-[108px]" />
					<button
						type="button"
						onclick={() => (mobileMenu = false)}
						aria-label={tr("Close", "Tutup")}
						class="inset flex h-10 w-10 items-center justify-center"
					>
						<Icon name="close" />
					</button>
				</div>
				<nav class="flex flex-col gap-1.5">
					{#each sections as s (s.id)}
						<a
							href="#{s.id}"
							onclick={() => (mobileMenu = false)}
							class="rounded-full px-4 py-3 text-[15px] font-medium {activeSection ===
							s.id
								? 'bg-brand text-white'
								: 'text-body hover:bg-brand-soft'}"
						>
							{s.label}
						</a>
					{/each}
				</nav>
				<div
					class="mt-auto flex flex-col gap-2.5 border-t border-line pt-4"
				>
					<a href="/login" class="btn btn-outline py-3 text-sm">
						{tr("Sign In", "Masuk")}
					</a>
					<a href={DEMO} class="btn btn-primary py-3 text-sm">
						{tr("Try Free Demo", "Coba Demo Gratis")}
					</a>
				</div>
			</div>
		</div>
	{/if}

	<div class="hero-wash -mt-[88px] pt-[88px]">
		<section
			id="beranda"
			class="hero mx-auto max-w-[1440px] px-4 pt-8 pb-14 sm:px-8 lg:relative lg:px-[6.25%] lg:pt-0 lg:pb-0"
		>
			<div class="hero-copy animate-rise">
				<h1 class="hero-title font-medium">
					{tr("Stop Free Revisions,", "Berhenti Revisi Gratis,")}
					<span class="text-brand">
						{tr(
							"Without Damaging Client Relationships",
							"Tanpa Merusak Relasi Klien",
						)}
					</span>
				</h1>
				<p
					class="mt-5 max-w-[535px] text-[15px] leading-[1.35] text-body lg:mt-6 lg:max-w-[calc(535*var(--v))] xl:text-lg xl:leading-[1.3]"
				>
					{tr(
						"Takar.in flags requests outside the agreed scope, calculates estimated costs and deadlines, and prepares polite reply drafts. Sent only when you approve.",
						"Takar.in menandai permintaan di luar kesepakatan, menghitung estimasi biaya dan deadline, lalu menyiapkan draf balasan sopan. Terkirim hanya kalau kamu setuju.",
					)}
				</p>
				<div
					class="mt-8 flex flex-col items-start gap-3 sm:flex-row lg:mt-8"
				>
					<a
						href={DEMO}
						class="btn btn-primary btn-lg shadow-soft lg:max-xl:px-5 lg:max-xl:py-2.5 lg:max-xl:text-[15px]"
					>
						{tr("Try Demo", "Coba Demo")}
					</a>
					<a
						href="/projects/new"
						class="btn btn-outline btn-lg lg:max-xl:px-5 lg:max-xl:py-2.5 lg:max-xl:text-[15px]"
					>
						{tr("Create New Project", "Buat Proyek Baru")}
					</a>
				</div>
				<div
					class="mt-12 hidden gap-1.5 lg:mt-[calc(120*var(--v))] lg:flex"
					aria-hidden="true"
				>
					<span class="h-1.5 w-5 rounded-full bg-brand/30"></span>
					<span class="h-1.5 w-10 rounded-full bg-brand"></span>
					<span class="h-1.5 w-5 rounded-full bg-brand/30"></span>
					<span class="h-1.5 w-5 rounded-full bg-brand/30"></span>
				</div>
			</div>
			<div class="hero-art mt-14 lg:mt-0"><HeroArt /></div>
		</section>
	</div>

	<section
		id="alur-kerja"
		class="mx-auto grid max-w-[1440px] scroll-mt-20 items-end gap-12 px-4 py-14 sm:px-8 lg:grid-cols-[650fr_528fr] lg:gap-[6%] lg:px-[6%] lg:py-20"
	>
		<div>
			<p class="text-lg text-[#5f9fb8] lg:text-xl">
				{tr("Workflow", "Alur Kerja")}
			</p>
			<h2 class="section-title mt-2">
				{tr("Protect Project Boundaries,", "Menjaga Batas Proyek,")}
				<br class="hidden lg:block" /><span class="text-brand">
					{tr("Without the Hassle", "Tanpa Ribet")}
				</span>
			</h2>
			<p class="mt-3 max-w-[640px] text-[15px] leading-snug lg:text-base">
				{tr(
					"From client chats to extra-fee approvals—everything stays measurable and under your control.",
					"Dari obrolan klien sampai persetujuan tambahan biaya—semua terukur dan tetap di bawah kendalimu.",
				)}
			</p>

			<div class="mt-10 space-y-4 lg:mt-16 lg:space-y-9">
				{#each steps as step (step.num)}
					{@const open = activeStep === step.num}
					<button
						type="button"
						aria-expanded={open}
						onclick={() => (activeStep = step.num)}
						class="flex w-full items-center gap-4 rounded-[1.625rem] bg-surface p-4 text-left shadow-[0_8px_36px_-6px_rgb(17_24_39/0.09)] transition-shadow hover:shadow-float dark:border dark:border-line lg:px-6"
					>
						<span
							class="flex h-14 w-14 shrink-0 items-center justify-center self-start rounded-full bg-accent-soft font-mono text-3xl font-bold text-brand lg:h-[84px] lg:w-[84px] lg:rounded-[1.625rem] lg:text-[40px]"
						>
							{step.num}
						</span>
						<span class="min-w-0 flex-1">
							<span
								class="block text-[17px] font-medium lg:text-[22px]"
							>
								{step.title}
							</span>
							<span
								class="grid transition-[grid-template-rows] duration-300 {open
									? 'grid-rows-[1fr]'
									: 'grid-rows-[0fr]'}"
							>
								<span class="overflow-hidden">
									<span
										class="block pt-1.5 text-sm leading-snug text-muted lg:max-w-[480px] lg:text-lg lg:leading-[1.25]"
									>
										{step.desc}
									</span>
								</span>
							</span>
						</span>
						{#if !open}
							<Icon
								name="chevron"
								class="h-7 w-7 text-brand lg:mr-6"
							/>
						{/if}
					</button>
				{/each}
			</div>
		</div>

		<div class="relative">
			<div class="overflow-hidden rounded-[1.875rem] shadow-soft">
				<img
					src="/images/workflow.webp"
					alt={tr(
						"Excited freelancer in front of a laptop",
						"Freelancer bersemangat di depan laptop",
					)}
					width="999"
					height="1138"
					loading="lazy"
					class="aspect-[4/3] w-full scale-[1.18] object-cover object-[50%_66%] lg:aspect-auto lg:scale-100"
				/>
			</div>
			<svg
				class="absolute left-[1.5%] hidden w-[21.5%] text-brand lg:block"
				style="top:-7.2%"
				viewBox="0 0 113 86"
				fill="currentColor"
				aria-hidden="true"
			>
				{#each [0, 1, 2, 3] as r}
					{#each [0, 1, 2, 3, 4] as c}
						<circle
							cx={3.6 + c * 26.4}
							cy={3.6 + r * 26.3}
							r="3.5"
						/>
					{/each}
				{/each}
			</svg>
			{@render waves("-right-[8.5%] top-[11.5%]")}
			{@render waves("-left-[7.5%] top-[64%]")}
			{@render waves("-right-[8.5%] top-[87%]")}
		</div>
	</section>

	<section
		id="tools-agen"
		class="mx-auto max-w-[1280px] scroll-mt-20 px-4 py-14 sm:px-8 lg:py-20"
	>
		<h2 class="section-title mx-auto max-w-[760px] text-center">
			{tr("Equipped with", "Dibekali")}
			<span class="text-brand">
				{tr("Measurable Tools", "Tools Terukur")}
			</span>
			{tr("to Protect Your Scope", "Untuk Menjaga Batas Kerja")}
		</h2>
		<p
			class="mx-auto mt-5 max-w-[720px] text-center text-[15px] leading-snug lg:text-base"
		>
			{#if i18n.lang === "en"}
				More than just chat summaries—the agent reads project context,
				calculates <em>change order</em> impact, and stops at your approval
				gate.
			{:else}
				Bukan sekadar ringkasan chat—agen membaca konteks proyek,
				menghitung dampak <em>change order</em>, lalu berhenti di pintu
				persetujuanmu.
			{/if}
		</p>

		<div
			class="mt-10 grid gap-4 sm:grid-cols-2 lg:mt-16 lg:grid-cols-4 lg:gap-6"
		>
			{#snippet tool(
				title: string,
				icon: "scope" | "cost" | "calendar" | "chat",
			)}
				<svg
					class="h-[60px] w-[60px] text-brand"
					viewBox="0 0 60 60"
					fill="none"
					aria-hidden="true"
				>
					{#if icon === "scope"}
						<rect
							x="6"
							y="6"
							width="47"
							height="50"
							rx="5"
							stroke="currentColor"
							stroke-width="6"
						/>
						<path
							d="M17 3h25a2 2 0 0 1 2 2v11H15V5a2 2 0 0 1 2-2z"
							fill="currentColor"
						/>
						<path
							d="M20 33l7.5 7.5L41 27"
							stroke="currentColor"
							stroke-width="5"
						/>
					{:else if icon === "cost"}
						<g
							stroke="currentColor"
							stroke-width="1.7"
							class="fill-[#cfe0fb] dark:fill-[#1d335c]"
						>
							<path
								d="M2 37v10c0 5 10 9 22 9s22-4 22-9V37"
							/><path d="M15 13v9c0 5 10 9 22 9s22-4 22-9v-9" />
							<ellipse
								cx="24"
								cy="37"
								rx="22"
								ry="8.5"
								class="fill-[#f5faff] dark:fill-[#111a2e]"
							/><ellipse
								cx="37"
								cy="13"
								rx="22"
								ry="8.5"
								class="fill-[#f5faff] dark:fill-[#111a2e]"
							/>
							<path
								d="M10 43.5v9.5M18 45.5v10M30 45.5v10M39 43v9.5M23 19.5v9M31 21.5v9.5M43 21.5v9.5M52 19v9"
							/>
						</g>
					{:else if icon === "calendar"}
						<path
							d="M29 53H10a4 4 0 0 1-4-4V14a4 4 0 0 1 4-4h38a4 4 0 0 1 4 4v14M6 21h46M18 3v11M40 3v11"
							stroke="currentColor"
							stroke-width="6"
						/>
						<circle
							cx="43"
							cy="43"
							r="13.5"
							stroke="currentColor"
							stroke-width="5.5"
						/><path
							d="M43 35v9h6.5"
							stroke="currentColor"
							stroke-width="4.5"
						/>
					{:else}
						<path
							d="M8 6h44a4 4 0 0 1 4 4v32a4 4 0 0 1-4 4H16L4.5 56V10A4 4 0 0 1 8 6z"
							stroke="currentColor"
							stroke-width="5.5"
							stroke-linejoin="round"
						/>
						<path
							d="M28 20v6c0 5-3 8-7 9l-1-3c2-.8 3-2 3-4h-4v-8zM43 20v6c0 5-3 8-7 9l-1-3c2-.8 3-2 3-4h-4v-8z"
							fill="currentColor"
						/>
					{/if}
				</svg>
				<h3 class="mt-4 text-xl font-medium">{title}</h3>
			{/snippet}
			<div class="tool-card">
				{@render tool(
					tr("Initial Scope Extraction", "Ekstraksi Scope Awal"),
					"scope",
				)}
				<p>
					{#if i18n.lang === "en"}Summarize the <em>brief</em>,
						<em>deliverables</em>, and revision limits right from
						the start.{:else}Rangkum <em>brief</em>,
						<em>deliverable</em>, dan batas revisi sejak awal.{/if}
				</p>
			</div>
			<div class="tool-card">
				{@render tool(
					tr("Fair Rate Calculation", "Kalkulasi Tarif Adil"),
					"cost",
				)}
				<p>
					{tr(
						"Estimate fees from your rates, task complexity, and revision history.",
						"Taksir biaya dari tarif, tingkat kerumitan, dan riwayat revisi.",
					)}
				</p>
			</div>
			<div class="tool-card">
				{@render tool(
					tr("Schedule Impact Check", "Cek Dampak Jadwal"),
					"calendar",
				)}
				<p>
					{#if i18n.lang === "en"}Check <em>deadline</em> shifts and revision
						schedule conflicts.{:else}Cek pergeseran <em>
							deadline
						</em> dan bentrok jadwal revisi.{/if}
				</p>
			</div>
			<div class="tool-card">
				{@render tool(
					tr("Polite Reply Drafts", "Draf Balasan Sopan"),
					"chat",
				)}
				<p>
					{#if i18n.lang === "en"}Draft a firm yet polite <em>
							change order
						</em> or client reply.{:else}Susun <em>change order</em>
						atau balasan yang tegas dan sopan.{/if}
				</p>
			</div>
		</div>

		<div class="mt-8 text-center">
			<button
				type="button"
				aria-expanded={showAllTools}
				onclick={() => (showAllTools = !showAllTools)}
				class="inline-flex items-center gap-1.5 text-[15px] font-medium text-brand hover:underline"
			>
				{showAllTools
					? tr("Hide full list", "Sembunyikan daftar lengkap")
					: tr(
							"View all 7 agent tools",
							"Lihat seluruh 7 tools agen",
						)}
				<Icon
					name="chevron"
					class="h-4 w-4 transition-transform {showAllTools
						? 'rotate-180'
						: ''}"
				/>
			</button>
		</div>
		{#if showAllTools}
			<ol class="mt-6 grid gap-x-8 sm:grid-cols-2">
				{#each allSevenTools as t (t.name)}
					<li class="border-t border-line py-4">
						<code
							class="font-mono text-sm font-semibold text-brand"
						>
							{t.name}
						</code>
						<p class="mt-1 text-sm text-body">{t.desc}</p>
					</li>
				{/each}
			</ol>
		{/if}
	</section>

	<section
		id="proyek-demo"
		class="mx-auto max-w-[1364px] scroll-mt-20 px-4 py-14 sm:px-8 lg:py-20"
	>
		<h2 class="section-title mx-auto max-w-[760px] text-center">
			{tr("Projects Stay on Track,", "Proyek Tetap Jalan,")}
			<span class="text-brand">
				{#if i18n.lang === "en"}<em>Change Orders</em> Logged Neatly{:else}<em>
						Change Order
					</em> Tercatat Rapi{/if}
			</span>
		</h2>
		<p
			class="mx-auto mt-5 max-w-[680px] text-center text-[15px] leading-snug lg:text-base"
		>
			{#if i18n.lang === "en"}
				Snapshots of demo projects protected by Takar.in—from detecting
				out-of-<em>brief</em> revisions to estimating extra fees and
				<em>deadlines</em>.
			{:else}
				Cuplikan proyek demo yang dijaga Takar.in—mulai dari deteksi
				revisi di luar <em>brief</em> sampai estimasi biaya dan
				<em>deadline</em> tambahannya.
			{/if}
		</p>

		<div
			class="mt-10 grid gap-5 md:grid-cols-2 lg:mt-14 lg:grid-cols-3 lg:gap-6"
		>
			{#each scenarios as sc (sc.slug)}
				<article
					class="flex flex-col rounded-[1.25rem] border border-line-strong bg-surface p-4 transition-shadow hover:shadow-float sm:p-6"
				>
					<div class="flex items-center gap-3">
						<span
							class="flex h-14 w-14 shrink-0 items-center justify-center rounded-xl bg-brand-soft text-brand"
						>
							<Icon name={sc.icon} class="h-7 w-7" stroke={1.8} />
						</span>
						<h3 class="flex-1 text-lg leading-tight font-medium">
							{sc.role}
						</h3>
						<span class="badge tone-accent">{sc.badge}</span>
					</div>
					<p
						class="mt-5 flex flex-wrap items-center gap-x-2 text-xs text-muted"
					>
						<span class="num text-sm font-bold text-ink">
							{sc.deal}
						</span>
						<span class="h-1.5 w-1.5 rounded-full bg-muted"
						></span>
						{sc.meta}
					</p>
					<div
						class="mt-4 flex-1 rounded-xl bg-accent-wash px-3 py-3.5"
					>
						<p class="text-xs font-medium text-muted">
							{tr("Scenario:", "Skenario:")}
						</p>
						<p class="mt-1 max-w-[300px] text-[15px] leading-snug">
							{sc.scenario}
						</p>
					</div>
					<div
						class="mt-5 flex flex-wrap items-center justify-between gap-2 border-t border-line-strong pt-2 text-xs"
					>
						<span>{tr("AI Estimate:", "Estimasi AI:")}</span>
						<span class="num text-sm text-brand">{sc.fee}</span>
					</div>
					<a
						href="/projects/{sc.slug}"
						class="btn btn-primary btn-lg mt-4"
					>
						{tr("Try This Scenario", "Coba Skenario Ini")}
					</a>
				</article>
			{/each}
		</div>
		<div class="mt-12 text-center">
			<a
				href="/projects"
				class="btn btn-primary btn-lg px-12 shadow-soft"
			>
				{tr("View All", "Lihat Semua")}
			</a>
		</div>
	</section>

	<div class="bg-[#fcfcfc] dark:bg-canvas">
		<section class="mx-auto max-w-[1184px] px-4 py-14 sm:px-8 lg:px-8">
			<h2 class="section-title text-center">
				{tr("Client revisions,", "Revisi klien,")}
				<span class="text-brand">
					{tr("without the guesswork", "tanpa tebak-tebakan")}
				</span>
			</h2>
			<p
				class="mx-auto mt-3 max-w-[720px] text-center text-base text-body lg:text-lg"
			>
				{tr(
					"Compare how you handle revisions, costs, and deadlines with and without Takar.in.",
					"Bandingkan cara mengelola revisi, biaya, dan tenggat dengan dan tanpa Takar.in.",
				)}
			</p>

			<div class="mt-6 grid gap-5 lg:grid-cols-2 lg:gap-6">
				{#each comparisons as c (c.title)}
					<div
						class="rounded-[1.625rem] border bg-[#fcfcfc] dark:bg-surface px-4 py-5 sm:px-6 {c.good
							? 'border-[#b4cdf7] dark:border-brand-border'
							: 'border-[#e3ebfa] dark:border-line'}"
					>
						<h3
							class="text-center text-[22px] font-medium {c.good
								? 'text-brand-deep dark:text-brand-ink'
								: ''}"
						>
							{c.title}
						</h3>
						<p class="mt-1 text-center text-sm text-body">
							{c.sub}
						</p>
						<img
							src={c.img}
							alt={c.alt}
							width="780"
							height="280"
							loading="lazy"
							class="mx-auto mt-5 w-full max-w-[415px] mix-blend-multiply dark:rounded-2xl dark:bg-white dark:p-2 dark:mix-blend-normal"
						/>
						<ul
							class="mt-6 space-y-2.5 border-t pt-5 text-[15px] text-body lg:text-base {c.good
								? 'border-[#b4cdf7] dark:border-brand-border'
								: 'border-[#dbe4f3] dark:border-line'}"
						>
							{#each c.items as item}
								<li
									class="flex items-center justify-between gap-3"
								>
									{item}
									<span
										class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full border border-brand-border bg-brand-soft {c.good
											? 'text-brand'
											: 'text-bad'}"
									>
										<Icon
											name={c.good ? "check" : "close"}
											class="h-3 w-3"
											stroke={2.4}
										/>
									</span>
								</li>
							{/each}
						</ul>
					</div>
				{/each}
			</div>

			<div
				class="mt-7 flex flex-col items-center justify-center gap-3 text-sm text-body sm:flex-row sm:gap-7"
			>
				<span class="flex items-center gap-2">
					<Icon
						name="lock"
						class="h-[18px] w-[18px] text-brand"
					/>{tr(
						"Replies are never sent automatically",
						"Balasan tidak dikirim otomatis",
					)}
				</span>
				<span class="flex items-center gap-2">
					<Icon
						name="edit"
						class="h-[18px] w-[18px] text-brand"
					/>{tr(
						"Fees and drafts remain editable",
						"Nominal dan draf bisa diedit",
					)}
				</span>
			</div>
		</section>

		<section class="mx-auto max-w-[1230px] px-4 pt-10 pb-14 sm:px-8">
			<div
				class="cta relative overflow-hidden rounded-[1.25rem] text-white shadow-soft lg:h-[392px]"
			>
				<div
					class="relative z-10 p-5 sm:p-10 lg:max-w-[600px] lg:px-[76px] lg:py-[84px] lg:pr-0"
				>
					<h2
						class="text-[26px] leading-[1.15] tracking-[-0.01em] lg:text-[43px]"
					>
						{#if i18n.lang === "en"}
							Out-of-scope revision?<br />Check the impact first.
						{:else}
							Revisi di luar scope?<br />Cek dampaknya dulu.
						{/if}
					</h2>
					<p
						class="mt-4 max-w-[510px] text-base leading-snug lg:text-[17px]"
					>
						{tr(
							"Estimate additional costs and deadline shifts, then review the reply draft before sending it to your client.",
							"Perkirakan biaya tambahan dan perubahan tenggat, lalu tinjau draf balasan sebelum dikirim ke klien.",
						)}
					</p>
					<a
						href={DEMO}
						class="btn mt-4 w-full bg-white py-3 text-base text-[#123a63] transition-colors hover:bg-[#e8eefd] sm:w-auto sm:px-6"
					>
						{tr("Try Demo", "Coba Demo")}
					</a>
				</div>
				<img
					src="/images/cta-freelancer.webp"
					alt={tr(
						"Freelancer holding a laptop and glasses",
						"Freelancer memegang laptop dan kacamatanya",
					)}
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
			<div
				class="flex flex-col gap-3 border-b border-white/70 pb-4 sm:flex-row sm:items-center sm:justify-between"
			>
				<Logo inverted class="w-[158px] sm:ml-5" />
				<p class="text-[15px] lg:text-base">
					{tr(
						"For freelancers who want to protect project boundaries",
						"Untuk freelancer yang ingin menjaga batas proyek",
					)}
				</p>
			</div>

			<div
				class="mt-8 grid gap-9 sm:grid-cols-2 lg:mt-10 lg:grid-cols-[563fr_265fr_265fr_228fr] lg:gap-0"
			>
				<div>
					<h3 class="text-lg font-medium">
						{tr(
							"Revisions outside the agreement?",
							"Revisi di luar kesepakatan?",
						)}
					</h3>
					<p
						class="mt-3 max-w-[420px] text-[15px] leading-snug text-white/75 lg:text-base lg:leading-snug"
					>
						{tr(
							"Check the cost and deadline impact, then review the reply draft before sending.",
							"Cek dampaknya ke biaya dan tenggat, lalu tinjau draf balasan sebelum dikirim.",
						)}
					</p>
					<a
						href={DEMO}
						class="btn mt-4 bg-white px-6 py-3 text-[15px] text-brand-deep hover:bg-[#e8eefd]"
					>
						{tr("Try Demo", "Coba Demo")}
					</a>
				</div>
				{#each footerCols as col (col.title)}
					<div>
						<h3 class="text-lg font-medium">{col.title}</h3>
						<ul class="mt-4 space-y-2.5">
							{#each col.links as l (l.label)}
								<li>
									<a
										href={l.href}
										class="text-[15px] text-white/75 transition-colors hover:text-white lg:text-base"
									>
										{l.label}
									</a>
								</li>
							{/each}
						</ul>
					</div>
				{/each}
			</div>

			<div
				class="watermark pointer-events-none my-14 text-center font-extrabold select-none lg:my-20"
				aria-hidden="true"
			>
				Takar.in
			</div>

			<div
				class="flex flex-col gap-2 border-t border-white/70 pt-5 text-sm text-white/85 sm:flex-row sm:justify-between"
			>
				<span>
					{tr(
						"© 2026 Takar.in. All rights reserved.",
						"© 2026 Takar.in. Hak cipta dilindungi.",
					)}
				</span>
				<span>
					{tr(
						"Tech League 2026 · All demo data is synthetic",
						"Tech League 2026 · Seluruh data demo sintetis",
					)}
				</span>
			</div>
		</div>
	</footer>
</div>

<style>
	.hero-wash {
		background: radial-gradient(
				75% 90% at 100% 0%,
				#e2ebff 0%,
				rgb(226 235 255 / 0.55) 40%,
				transparent 78%
			),
			#fff;
	}
	:global(html.dark) .hero-wash {
		background: radial-gradient(
				75% 90% at 100% 0%,
				rgb(37 99 235 / 0.2) 0%,
				rgb(30 58 138 / 0.1) 45%,
				transparent 78%
			),
			var(--color-canvas);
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
	:global(html.dark) .tool-card {
		border: 1px solid var(--color-line);
		box-shadow: 0 12px 32px -8px rgb(2 6 23 / 0.45);
	}
	.tool-card :global(p) {
		margin-top: 0.5rem;
		font-size: 1rem;
		line-height: 1.25;
		color: var(--color-muted);
	}
	.cta {
		background: linear-gradient(
			100deg,
			#2563eb 0%,
			#2563eb 45%,
			#8fabef 70%,
			#e6e5e6 100%
		);
	}
	:global(html.dark) .cta {
		background: linear-gradient(
			100deg,
			#1d4ed8 0%,
			#1e40af 50%,
			#1b2a4a 82%,
			#131e36 100%
		);
	}
	.watermark {
		font-size: min(21vw, 216px);
		line-height: 1;
		letter-spacing: 0.04em;
		color: transparent;
		background: linear-gradient(
			180deg,
			rgb(255 255 255 / 0.5) 10%,
			rgb(255 255 255 / 0.08) 95%
		);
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
			background: linear-gradient(
				100deg,
				#2563eb 0%,
				#2563eb 48%,
				#8fabef 78%,
				#e6e5e6 105%
			);
		}
		:global(html.dark) .cta {
			background: linear-gradient(
				100deg,
				#1d4ed8 0%,
				#1e40af 52%,
				#1b2a4a 85%,
				#131e36 105%
			);
		}
	}
</style>
