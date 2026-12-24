<script lang="ts">
	import type { Snippet } from 'svelte';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import Logo from './Logo.svelte';
	import { session } from '#lib/session.svelte.ts';

	let {
		breadcrumb = 'Dashboard',
		children
	}: {
		breadcrumb?: string;
		children: Snippet;
	} = $props();

	let mobileOpen = $state(false);
	let menuSearch = $state('');

	onMount(() => {
		session.refreshMeta();
	});

	const pathname = $derived(page.url.pathname);

	const navItems = [
		{ label: 'Daftar Proyek', href: '/projects', icon: 'grid' },
		{ label: 'Setup Rate Card', href: '/rate-cards', icon: 'dollar' },
		{ label: 'Proyek Baru', href: '/projects/new', icon: 'plus' }
	];

	function isActive(href: string): boolean {
		if (href === '/projects') return pathname === '/projects';
		if (href === '/projects/new') return pathname === '/projects/new';
		return pathname.startsWith(href);
	}

	const isWorkspace = $derived(
		pathname.startsWith('/projects/') && pathname !== '/projects/new'
	);

	const filteredMobileNav = $derived(
		[
			{ label: 'Daftar Proyek', href: '/projects' },
			{ label: 'Workspace Proyek', href: '/projects/demo-video-editor' },
			{ label: 'Setup Rate Card', href: '/rate-cards' },
			{ label: 'Proyek Baru', href: '/projects/new' }
		].filter((n) => n.label.toLowerCase().includes(menuSearch.trim().toLowerCase()))
	);

	const todayLabel = '22 Des 2026';

	const initials = $derived(
		(session.user.full_name || 'Raka Pratama')
			.split(' ')
			.slice(0, 2)
			.map((w) => w[0])
			.join('')
			.toUpperCase()
	);
</script>

<div class="min-h-screen bg-[#F5F7FA] lg:flex">
	<!-- Desktop Sidebar -->
	<aside
		class="hidden lg:sticky lg:top-0 lg:flex lg:h-screen lg:w-[238px] lg:shrink-0 lg:flex-col lg:border-r lg:border-[#E5E9F2] lg:bg-white lg:px-4 lg:py-5"
	>
		<a href="/" class="mb-7 block px-2">
			<Logo />
		</a>

		<nav class="flex flex-1 flex-col gap-1.5">
			{#each navItems as item}
				{@const active = isActive(item.href)}
				<a
					href={item.href}
					class="flex items-center gap-3 rounded-xl px-3.5 py-2.5 text-sm font-medium transition-colors {active
						? 'bg-[#1D63ED] text-white shadow-sm shadow-blue-500/20'
						: 'text-[#475569] hover:bg-slate-50 hover:text-[#0F172A]'}"
				>
					{#if item.icon === 'grid'}
						<svg class="h-4 w-4 shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
							<rect x="3" y="3" width="7" height="7" rx="1.5" />
							<rect x="14" y="3" width="7" height="7" rx="1.5" />
							<rect x="3" y="14" width="7" height="7" rx="1.5" />
							<rect x="14" y="14" width="7" height="7" rx="1.5" />
						</svg>
					{:else if item.icon === 'dollar'}
						<svg class="h-4 w-4 shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
							<path d="M12 2v20M17 5H9.5a3.5 3.5 0 0 0 0 7h5a3.5 3.5 0 0 1 0 7H6" stroke-linecap="round" stroke-linejoin="round" />
						</svg>
					{:else}
						<svg class="h-4 w-4 shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
							<path d="M12 5v14M5 12h14" stroke-linecap="round" />
						</svg>
					{/if}
					<span>{item.label}</span>
				</a>
			{/each}

			<div class="mt-5">
				<p class="mb-2 px-3 text-[11px] font-semibold uppercase tracking-wider text-slate-400">
					Menu
				</p>
				<a
					href="/projects/demo-video-editor"
					class="flex items-center gap-3 rounded-xl px-3.5 py-2.5 text-sm font-medium transition-colors {isWorkspace
						? 'bg-[#1D63ED] text-white shadow-sm shadow-blue-500/20'
						: 'text-[#475569] hover:bg-slate-50 hover:text-[#0F172A]'}"
				>
					<svg class="h-4 w-4 shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
						<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7Z" stroke-linejoin="round" />
					</svg>
					<span>Proyek Aktif</span>
				</a>
			</div>
		</nav>

		<!-- Bottom User Card -->
		<div class="mt-auto flex items-center gap-2.5 border-t border-[#E5E9F2] pt-4">
			{#if session.settings.avatar_url}
				<img
					src={session.settings.avatar_url}
					alt={session.user.full_name}
					class="h-9 w-9 shrink-0 rounded-full object-cover"
				/>
			{:else}
				<div
					class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-[#1D63ED] to-sky-400 text-xs font-bold text-white"
				>
					{initials}
				</div>
			{/if}
			<div class="min-w-0 flex-1">
				<p class="truncate text-xs font-semibold text-[#0F172A]">{session.user.full_name}</p>
				<p class="truncate text-[11px] text-slate-500">Freelancer</p>
			</div>
			<div class="flex items-center gap-1">
				<a
					href="/settings"
					title="Pengaturan"
					class="rounded-lg p-1.5 text-slate-400 transition-colors hover:bg-slate-100 hover:text-[#0F172A] {pathname === '/settings' ? 'bg-blue-50 text-[#1D63ED]' : ''}"
				>
					<svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
						<circle cx="12" cy="12" r="3" />
						<path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9c.26.6.85 1 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1Z" />
					</svg>
				</a>
				<a
					href="/"
					title="Keluar ke Beranda"
					onclick={() => session.logout()}
					class="rounded-lg p-1.5 text-slate-400 transition-colors hover:bg-rose-50 hover:text-rose-600"
				>
					<svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
						<path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4M16 17l5-5-5-5M21 12H9" stroke-linecap="round" stroke-linejoin="round" />
					</svg>
				</a>
			</div>
		</div>
	</aside>

	<!-- Mobile Drawer (PDF Page 2) -->
	{#if mobileOpen}
		<div class="fixed inset-0 z-50 flex lg:hidden">
			<div class="flex w-[84%] max-w-[330px] flex-col bg-white p-5 shadow-2xl">
				<div class="mb-5 flex items-center justify-between">
					<a href="/" onclick={() => (mobileOpen = false)} class="text-xl font-extrabold text-[#1D63ED]">
						Takar.in
					</a>
					<button
						type="button"
						onclick={() => (mobileOpen = false)}
						aria-label="Tutup menu"
						class="flex h-9 w-9 items-center justify-center rounded-xl border border-[#E5E9F2] text-slate-600"
					>
						✕
					</button>
				</div>

				<input
					type="search"
					bind:value={menuSearch}
					placeholder="Cari menu..."
					class="mb-4 w-full rounded-xl border border-[#E5E9F2] bg-slate-50 px-3.5 py-2.5 text-sm outline-none focus:border-[#1D63ED] focus:bg-white"
				/>

				<nav class="flex flex-1 flex-col gap-1.5">
					{#each filteredMobileNav as item}
						{@const active = item.href === pathname || (item.label === 'Workspace Proyek' && isWorkspace)}
						<a
							href={item.href}
							onclick={() => (mobileOpen = false)}
							class="rounded-2xl px-4 py-3 text-[15px] font-medium transition-colors {active
								? 'bg-[#1D63ED] text-white'
								: 'text-[#334155] hover:bg-slate-50'}"
						>
							{item.label}
						</a>
					{/each}
				</nav>

				<div class="mt-auto flex items-center gap-3 border-t border-[#E5E9F2] pt-4">
					<div
						class="flex h-10 w-10 items-center justify-center rounded-full bg-gradient-to-br from-[#1D63ED] to-sky-400 text-xs font-bold text-white"
					>
						{initials}
					</div>
					<div class="min-w-0 flex-1">
						<p class="truncate text-sm font-semibold text-[#0F172A]">{session.user.full_name}</p>
						<p class="text-xs text-slate-500">Freelancer</p>
					</div>
					<a
						href="/settings"
						onclick={() => (mobileOpen = false)}
						class="rounded-lg p-2 text-slate-500 hover:bg-slate-100"
						aria-label="Pengaturan"
					>
						<svg class="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
							<circle cx="12" cy="12" r="3" />
							<path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9c.26.6.85 1 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1Z" />
						</svg>
					</a>
					<a
						href="/"
						onclick={() => {
							session.logout();
							mobileOpen = false;
						}}
						class="rounded-lg p-2 text-slate-500 hover:bg-rose-50 hover:text-rose-600"
						aria-label="Keluar"
					>
						<svg class="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
							<path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4M16 17l5-5-5-5M21 12H9" stroke-linecap="round" stroke-linejoin="round" />
						</svg>
					</a>
				</div>
			</div>
			<button
				type="button"
				class="flex-1 bg-slate-900/40 backdrop-blur-[2px]"
				onclick={() => (mobileOpen = false)}
				aria-label="Tutup backdrop"
			></button>
		</div>
	{/if}

	<!-- Main Content Column -->
	<div class="flex min-w-0 flex-1 flex-col">
		<!-- Top Header Bar -->
		<header class="sticky top-0 z-30 flex items-center justify-between gap-3 border-b border-[#E5E9F2]/70 bg-[#F5F7FA]/90 px-4 py-3 backdrop-blur-md lg:px-7">
			<div class="flex min-w-0 items-center gap-2.5">
				<button
					type="button"
					onclick={() => (mobileOpen = true)}
					aria-label="Buka menu"
					class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-[#E5E9F2] bg-white text-slate-700 lg:hidden"
				>
					<svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
						<path d="M4 6h16M4 12h16M4 18h16" stroke-linecap="round" />
					</svg>
				</button>
				<div class="truncate rounded-full border border-[#E5E9F2] bg-white px-4 py-1.5 text-xs font-medium text-slate-500 shadow-2xs">
					{breadcrumb}
				</div>
			</div>

			<div class="flex shrink-0 items-center gap-2.5">
				<div class="hidden items-center gap-1.5 rounded-full border border-[#E5E9F2] bg-white px-3.5 py-1.5 text-xs font-medium text-slate-600 sm:flex">
					<svg class="h-3.5 w-3.5 text-slate-400" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
						<rect x="3" y="4" width="18" height="18" rx="2" />
						<path d="M16 2v4M8 2v4M3 10h18" />
					</svg>
					<span class="tabular-nums">{todayLabel}</span>
				</div>
				<a
					href="/notifications"
					aria-label="Notifikasi"
					class="relative flex h-9 w-9 items-center justify-center rounded-full border border-[#E5E9F2] bg-white text-slate-600 transition-colors hover:border-[#1D63ED] hover:text-[#1D63ED]"
				>
					<svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
						<path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9M13.73 21a2 2 0 0 1-3.46 0" stroke-linecap="round" stroke-linejoin="round" />
					</svg>
					{#if session.unreadCount > 0}
						<span class="absolute top-1.5 right-2 h-2 w-2 rounded-full bg-[#1D63ED] ring-2 ring-white"></span>
					{/if}
				</a>
			</div>
		</header>

		<main class="flex-1 px-4 py-5 lg:px-7 lg:py-6">
			{@render children()}
		</main>
	</div>
</div>
