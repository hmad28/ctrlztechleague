<script lang="ts">
	import type { Snippet } from "svelte";
	import { onMount } from "svelte";
	import { page } from "$app/state";
	import Avatar from "./Avatar.svelte";
	import Icon, { type IconName } from "./Icon.svelte";
	import LanguageToggle from "./LanguageToggle.svelte";
	import Logo from "./Logo.svelte";
	import ThemeToggle from "./ThemeToggle.svelte";
	import { api } from "#lib/api.ts";
	import { formatDateShort, formatTimeAgo } from "#lib/format.ts";
	import { i18n, initLang, tr } from "#lib/i18n.svelte.ts";
	import { session } from "#lib/session.svelte.ts";
	import { initTheme } from "#lib/theme.svelte.ts";
	import type { NotificationItem } from "#lib/types.ts";

	let {
		breadcrumb = "Dashboard",
		children,
	}: { breadcrumb?: string; children: Snippet } = $props();

	let mobileOpen = $state(false);
	let menuSearch = $state("");

	// Notification dropdown state
	let notifOpen = $state(false);
	let notifLoading = $state(false);
	let notifItems = $state<NotificationItem[]>([]);
	let notifWrap = $state<HTMLDivElement | null>(null);

	async function loadNotifications() {
		notifLoading = true;
		try {
			const res = await api<{
				notifications: NotificationItem[];
				unread_count: number;
			}>("/api/notifications");
			notifItems = res.notifications;
			session.unreadCount = res.unread_count;
		} catch {
			// keep existing state gracefully
		} finally {
			notifLoading = false;
		}
	}

	async function toggleNotif() {
		notifOpen = !notifOpen;
		if (notifOpen) {
			await loadNotifications();
		}
	}

	async function markAllNotifRead() {
		try {
			await api("/api/notifications/read-all", { method: "POST" });
			notifItems = notifItems.map((n) => ({ ...n, is_read: true }));
			session.unreadCount = 0;
		} catch {
			// ignore gracefully
		}
	}

	async function markOneRead(n: NotificationItem) {
		if (!n.is_read) {
			try {
				await api(`/api/notifications/${n.id}/read`, {
					method: "POST",
				});
				notifItems = notifItems.map((item) =>
					item.id === n.id ? { ...item, is_read: true } : item,
				);
				session.unreadCount = Math.max(0, session.unreadCount - 1);
			} catch {
				// ignore gracefully
			}
		}
		notifOpen = false;
	}

	const unreadNotifs = $derived(
		notifItems.filter((n) => !n.is_read).slice(0, 5),
	);

	const DAYS_ID = [
		"Minggu",
		"Senin",
		"Selasa",
		"Rabu",
		"Kamis",
		"Jumat",
		"Sabtu",
	];
	const DAYS_EN = [
		"Sunday",
		"Monday",
		"Tuesday",
		"Wednesday",
		"Thursday",
		"Friday",
		"Saturday",
	];

	let now = $state(new Date());

	onMount(() => {
		initLang();
		initTheme();
		session.refreshMeta();
		const timer = setInterval(() => {
			now = new Date();
		}, 1000);
		return () => clearInterval(timer);
	});

	const pathname = $derived(page.url.pathname);
	const isWorkspace = $derived(
		pathname.startsWith("/projects/") && pathname !== "/projects/new",
	);

	const activeProjectHref = $derived(`/projects/${session.lastProject}`);

	const displayBreadcrumb = $derived.by(() => {
		const map: Record<string, [string, string]> = {
			Beranda: ["Dashboard", "Beranda"],
			"Daftar Proyek": ["Projects", "Daftar Proyek"],
			"Workspace Proyek": ["Project Workspace", "Workspace Proyek"],
			"Proyek Aktif": ["Active Project", "Proyek Aktif"],
			"Setup Rate Card": ["Rate Card Setup", "Setup Rate Card"],
			"Proyek Baru": ["New Project", "Proyek Baru"],
			Notifikasi: ["Notifications", "Notifikasi"],
			Pengaturan: ["Settings", "Pengaturan"],
		};
		const pair = map[breadcrumb];
		return pair ? tr(pair[0], pair[1]) : breadcrumb;
	});

	const navItems = $derived<
		{ label: string; href: string; icon: IconName }[]
	>([
		{
			label: tr("Projects", "Daftar Proyek"),
			href: "/projects",
			icon: "grid",
		},
		{
			label: tr("Rate Card Setup", "Setup Rate Card"),
			href: "/rate-cards",
			icon: "dollar",
		},
		{
			label: tr("New Project", "Proyek Baru"),
			href: "/projects/new",
			icon: "plus",
		},
	]);

	const mobileNav = $derived(
		[
			{
				label: tr("Projects", "Daftar Proyek"),
				href: "/projects",
				active: pathname === "/projects",
			},
			{
				label: tr("Project Workspace", "Workspace Proyek"),
				href: activeProjectHref,
				active: isWorkspace,
			},
			{
				label: tr("Rate Card Setup", "Setup Rate Card"),
				href: "/rate-cards",
				active: pathname === "/rate-cards",
			},
			{
				label: tr("New Project", "Proyek Baru"),
				href: "/projects/new",
				active: pathname === "/projects/new",
			},
		].filter((n) =>
			n.label.toLowerCase().includes(menuSearch.trim().toLowerCase()),
		),
	);

	const todayLabel = $derived.by(() => {
		const dayName = (i18n.lang === "en" ? DAYS_EN : DAYS_ID)[now.getDay()];
		const datePart =
			i18n.lang === "en"
				? new Intl.DateTimeFormat("en-US", {
						day: "numeric",
						month: "short",
						year: "numeric",
					}).format(now)
				: formatDateShort(
						`${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, "0")}-${String(now.getDate()).padStart(2, "0")}`,
					);
		const hh = String(now.getHours()).padStart(2, "0");
		const mm = String(now.getMinutes()).padStart(2, "0");
		const offsetMin = -now.getTimezoneOffset();
		const tz =
			offsetMin === 420
				? " WIB"
				: offsetMin === 480
					? " WITA"
					: offsetMin === 540
						? " WIT"
						: "";
		return `${dayName}, ${datePart} · ${hh}:${mm}${tz}`;
	});
</script>

<svelte:window
	onkeydown={(e) => {
		if (e.key === "Escape") {
			mobileOpen = false;
			notifOpen = false;
		}
	}}
	onclick={(e) => {
		if (notifOpen && notifWrap && !notifWrap.contains(e.target as Node)) {
			notifOpen = false;
		}
	}}
/>

{#snippet navLink(label: string, href: string, icon: IconName, active: boolean)}
	<a
		{href}
		aria-current={active ? "page" : undefined}
		class="flex items-center gap-3 rounded-full px-3 py-2 text-[15px] leading-5 font-medium transition-colors {active
			? 'bg-brand text-white'
			: 'text-muted hover:bg-brand-soft hover:text-brand'}"
	>
		<Icon name={icon} class="h-[18px] w-[18px]" />
		{label}
	</a>
{/snippet}

{#snippet account(close?: () => void)}
	<Avatar class="h-9 w-9 text-xs" />
	<div class="min-w-0 flex-1">
		<p class="truncate text-sm font-medium text-ink">
			{session.user.full_name}
		</p>
		<p class="text-xs text-muted">Freelancer</p>
	</div>
	<a
		href="/settings"
		onclick={close}
		aria-label={tr("Settings", "Pengaturan")}
		title={tr("Settings", "Pengaturan")}
		class="rounded-lg p-1 transition-colors hover:text-brand {pathname ===
		'/settings'
			? 'text-brand'
			: 'text-mute-text'}"
	>
		<Icon name="gear" class="h-[18px] w-[18px]" />
	</a>
	<a
		href="/"
		onclick={() => {
			session.logout();
			close?.();
		}}
		aria-label={tr("Log out", "Keluar")}
		title={tr("Log out to Home", "Keluar ke Beranda")}
		class="rounded-lg p-1 text-mute-text transition-colors hover:text-bad"
	>
		<Icon name="logout" class="h-[18px] w-[18px]" />
	</a>
{/snippet}

<div class="min-h-screen bg-canvas lg:flex">
	<aside
		class="hidden shrink-0 p-4 pr-0 lg:sticky lg:top-0 lg:block lg:h-screen"
	>
		<div
			class="flex h-full w-[240px] flex-col rounded-[2rem] border border-line bg-surface px-4 pt-11 pb-6 xl:w-[256px]"
		>
			<a
				href="/"
				class="mb-6 ml-7 block w-fit"
				aria-label={tr("Takar.in Home", "Beranda Takar.in")}
			>
				<Logo />
			</a>
			<nav
				class="flex flex-1 flex-col gap-1 px-3"
				aria-label={tr("Main menu", "Menu utama")}
			>
				{#each navItems as item (item.href)}
					{@render navLink(
						item.label,
						item.href,
						item.icon,
						pathname === item.href,
					)}
				{/each}
				<p class="mt-3 mb-1 px-3 text-[13px] font-medium text-ink">
					Menu
				</p>
				{@render navLink(
					tr("Active Project", "Proyek Aktif"),
					activeProjectHref,
					"folder",
					isWorkspace,
				)}
			</nav>
			<div
				class="flex items-center gap-1.5 border-t border-line px-2 pt-4 [&>:first-child]:mr-1"
			>
				{@render account()}
			</div>
		</div>
	</aside>

	{#if mobileOpen}
		<div class="fixed inset-0 z-50 flex lg:hidden">
			<div
				class="flex w-[78%] max-w-[330px] flex-col bg-surface p-5 shadow-2xl"
				role="dialog"
				aria-modal="true"
				aria-label="Menu"
			>
				<div class="mb-5 flex items-center justify-between">
					<a href="/" onclick={() => (mobileOpen = false)}>
						<Logo class="w-[108px]" />
					</a>
					<button
						type="button"
						onclick={() => (mobileOpen = false)}
						aria-label={tr("Close menu", "Tutup menu")}
						class="inset flex h-10 w-10 items-center justify-center"
					>
						<Icon name="close" />
					</button>
				</div>
				<input
					type="search"
					bind:value={menuSearch}
					placeholder={tr("Search menu...", "Cari menu...")}
					class="field mb-4"
				/>
				<nav
					class="flex flex-1 flex-col gap-1.5"
					aria-label={tr("Main menu", "Menu utama")}
				>
					{#each mobileNav as item (item.href)}
						<a
							href={item.href}
							onclick={() => (mobileOpen = false)}
							class="rounded-full px-4 py-3 text-[15px] font-medium transition-colors {item.active
								? 'bg-brand text-white'
								: 'text-body hover:bg-brand-soft'}"
						>
							{item.label}
						</a>
					{/each}
				</nav>
				<div
					class="flex items-center gap-2.5 border-t border-line pt-4"
				>
					{@render account(() => (mobileOpen = false))}
				</div>
			</div>
			<button
				type="button"
				class="flex-1 bg-[#0f1423]/70"
				onclick={() => (mobileOpen = false)}
				aria-label={tr("Close menu", "Tutup menu")}
			></button>
		</div>
	{/if}

	<div class="flex min-w-0 flex-1 flex-col">
		<header
			class="sticky top-0 z-30 flex items-center gap-2 bg-canvas/90 px-3.5 py-3 backdrop-blur-md sm:gap-3 lg:px-6 lg:pt-6 lg:pb-4"
		>
			<button
				type="button"
				onclick={() => (mobileOpen = true)}
				aria-label={tr("Open menu", "Buka menu")}
				class="flex h-[38px] w-[38px] shrink-0 items-center justify-center rounded-xl border border-line bg-field lg:hidden"
			>
				<Icon name="menu" stroke={2.2} />
			</button>
			<div
				class="min-w-0 flex-1 truncate rounded-full border border-line bg-field px-3.5 py-2 text-sm leading-5 text-body sm:flex-none lg:min-w-[270px] lg:text-[15px]"
			>
				{displayBreadcrumb}
			</div>
			<div
				class="ml-auto flex shrink-0 items-center gap-2 sm:gap-3 lg:gap-4"
			>
				<div
					class="hidden items-center gap-2 rounded-full border border-line bg-surface px-4 py-2 text-[14px] leading-5 whitespace-nowrap text-body tabular-nums sm:flex"
				>
					<Icon name="calendar" class="h-[17px] w-[17px] shrink-0" />
					{todayLabel}
				</div>
				<ThemeToggle />
				<LanguageToggle />
				<div class="relative" bind:this={notifWrap}>
					<button
						type="button"
						onclick={toggleNotif}
						aria-expanded={notifOpen}
						aria-haspopup="menu"
						aria-label="{tr(
							'Notifications',
							'Notifikasi',
						)}{session.unreadCount > 0
							? `, ${session.unreadCount} ${tr('unread', 'belum dibaca')}`
							: ''}"
						class="relative flex h-[38px] w-[38px] items-center justify-center rounded-full border bg-surface transition-colors hover:border-brand hover:text-brand {notifOpen ||
						pathname === '/notifications'
							? 'border-brand bg-brand-soft text-brand'
							: 'border-line text-ink'}"
					>
						<Icon name="bell" class="h-[18px] w-[18px]" />
						{#if session.unreadCount > 0}
							<span
								class="absolute top-1 right-1 h-2 w-2 rounded-full bg-brand"
							></span>
						{/if}
					</button>

					{#if notifOpen}
						<div
							role="menu"
							aria-label={tr(
								"Recent Notifications",
								"Notifikasi Terbaru",
							)}
							class="fixed inset-x-3.5 top-16 z-50 overflow-hidden rounded-2xl border border-line bg-surface-elevated shadow-xl shadow-slate-900/20 sm:absolute sm:inset-x-auto sm:top-[calc(100%+10px)] sm:right-0 sm:w-[360px]"
						>
							<div
								class="flex items-center justify-between gap-3 border-b border-line px-4 py-3.5"
							>
								<p class="text-sm font-semibold text-ink">
									{tr(
										"Recent Notifications",
										"Notifikasi Terbaru",
									)}
								</p>
								<button
									type="button"
									onclick={markAllNotifRead}
									disabled={session.unreadCount === 0}
									class="text-xs font-semibold text-brand transition-opacity hover:underline disabled:cursor-default disabled:opacity-50"
								>
									{tr(
										"Mark All as Read",
										"Tandai Semua Dibaca",
									)}
								</button>
							</div>

							<div class="max-h-[300px] overflow-y-auto">
								{#if notifLoading && unreadNotifs.length === 0}
									<p
										class="px-4 py-7 text-center text-sm text-muted"
									>
										{tr(
											"Loading notifications...",
											"Memuat notifikasi...",
										)}
									</p>
								{:else if unreadNotifs.length === 0}
									<p
										class="px-4 py-8 text-center text-sm text-muted"
									>
										{tr(
											"No new notifications",
											"Tidak ada notifikasi baru",
										)}
									</p>
								{:else}
									<div class="divide-y divide-line">
										{#each unreadNotifs as n (n.id)}
											<a
												href={n.action_href ||
													"/notifications"}
												onclick={() => markOneRead(n)}
												class="flex items-start gap-3 px-4 py-3 transition-colors hover:bg-brand-soft/50"
											>
												<span
													class="mt-1.5 h-2 w-2 shrink-0 rounded-full bg-brand"
												></span>
												<div class="min-w-0 flex-1">
													<p
														class="truncate text-xs font-semibold text-ink"
													>
														{n.title}
													</p>
													<p
														class="mt-0.5 line-clamp-2 text-[11px] leading-relaxed text-body"
													>
														{n.body}
													</p>
													<p
														class="mt-1 text-[10px] text-muted"
													>
														{formatTimeAgo(
															n.created_at,
														)}
													</p>
												</div>
											</a>
										{/each}
									</div>
								{/if}
							</div>

							<div
								class="border-t border-line px-4 py-3 text-center"
							>
								<a
									href="/notifications"
									onclick={() => (notifOpen = false)}
									class="inline-flex items-center gap-1.5 text-sm font-semibold text-brand hover:underline"
								>
									{tr(
										"View All Notifications →",
										"Lihat Semua Notifikasi →",
									)}
								</a>
							</div>
						</div>
					{/if}
				</div>
			</div>
		</header>

		<main
			class="mx-auto w-full max-w-[1240px] flex-1 px-3.5 pt-6 pb-14 lg:px-12 lg:pt-7"
		>
			{@render children()}
		</main>
	</div>
</div>
