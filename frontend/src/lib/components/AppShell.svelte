<script lang="ts">
	import type { Snippet } from 'svelte';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import Avatar from './Avatar.svelte';
	import Icon, { type IconName } from './Icon.svelte';
	import Logo from './Logo.svelte';
	import { formatDateShort } from '#lib/format.ts';
	import { session } from '#lib/session.svelte.ts';

	let { breadcrumb = 'Dashboard', children }: { breadcrumb?: string; children: Snippet } = $props();

	let mobileOpen = $state(false);
	let menuSearch = $state('');

	onMount(() => {
		session.refreshMeta();
	});

	const pathname = $derived(page.url.pathname);
	const isWorkspace = $derived(pathname.startsWith('/projects/') && pathname !== '/projects/new');

	const activeProjectHref = $derived(`/projects/${session.lastProject}`);

	const navItems: { label: string; href: string; icon: IconName }[] = [
		{ label: 'Daftar Proyek', href: '/projects', icon: 'grid' },
		{ label: 'Setup Rate Card', href: '/rate-cards', icon: 'dollar' },
		{ label: 'Proyek Baru', href: '/projects/new', icon: 'plus' }
	];

	const mobileNav = $derived(
		[
			{ label: 'Daftar Proyek', href: '/projects', active: pathname === '/projects' },
			{ label: 'Workspace Proyek', href: activeProjectHref, active: isWorkspace },
			{ label: 'Setup Rate Card', href: '/rate-cards', active: pathname === '/rate-cards' },
			{ label: 'Proyek Baru', href: '/projects/new', active: pathname === '/projects/new' }
		].filter((n) => n.label.toLowerCase().includes(menuSearch.trim().toLowerCase()))
	);

	const now = new Date();
	const todayLabel = formatDateShort(
		`${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`
	);
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && (mobileOpen = false)} />

{#snippet navLink(label: string, href: string, icon: IconName, active: boolean)}
	<a
		{href}
		aria-current={active ? 'page' : undefined}
		class="flex items-center gap-3 rounded-full px-3 py-2 text-[15px] leading-5 font-medium transition-colors {active
			? 'bg-brand text-white'
			: 'text-[#6b6b6b] hover:bg-brand-soft hover:text-brand'}"
	>
		<Icon name={icon} class="h-[18px] w-[18px]" />
		{label}
	</a>
{/snippet}

{#snippet account(close?: () => void)}
	<Avatar class="h-9 w-9 text-xs" />
	<div class="min-w-0 flex-1">
		<p class="truncate text-sm font-medium text-[#0f1e4a]">{session.user.full_name}</p>
		<p class="text-xs text-muted">Freelancer</p>
	</div>
	<a
		href="/settings"
		onclick={close}
		aria-label="Pengaturan"
		title="Pengaturan"
		class="rounded-lg p-1 transition-colors hover:text-brand {pathname === '/settings'
			? 'text-brand'
			: 'text-[#4b5563]'}"
	>
		<Icon name="gear" class="h-[18px] w-[18px]" />
	</a>
	<a
		href="/"
		onclick={() => {
			session.logout();
			close?.();
		}}
		aria-label="Keluar"
		title="Keluar ke Beranda"
		class="rounded-lg p-1 text-[#4b5563] transition-colors hover:text-bad"
	>
		<Icon name="logout" class="h-[18px] w-[18px]" />
	</a>
{/snippet}

<div class="min-h-screen bg-canvas lg:flex">
	<aside class="hidden shrink-0 p-4 pr-0 lg:sticky lg:top-0 lg:block lg:h-screen">
		<div class="flex h-full w-[240px] flex-col rounded-[2rem] border border-line bg-white px-4 pt-11 pb-6 xl:w-[256px]">
			<a href="/" class="mb-6 ml-7 block w-fit" aria-label="Beranda Takar.in"><Logo /></a>
			<nav class="flex flex-1 flex-col gap-1 px-3" aria-label="Menu utama">
				{#each navItems as item (item.href)}
					{@render navLink(item.label, item.href, item.icon, pathname === item.href)}
				{/each}
				<p class="mt-3 mb-1 px-3 text-[13px] font-medium text-ink">Menu</p>
				{@render navLink('Proyek Aktif', activeProjectHref, 'folder', isWorkspace)}
			</nav>
			<div class="flex items-center gap-1.5 border-t border-line px-2 pt-4 [&>:first-child]:mr-1">
				{@render account()}
			</div>
		</div>
	</aside>

	{#if mobileOpen}
		<div class="fixed inset-0 z-50 flex lg:hidden">
			<div class="flex w-[78%] max-w-[330px] flex-col bg-white p-5 shadow-2xl" role="dialog" aria-modal="true" aria-label="Menu">
				<div class="mb-5 flex items-center justify-between">
					<a href="/" onclick={() => (mobileOpen = false)}><Logo class="w-[108px]" /></a>
					<button
						type="button"
						onclick={() => (mobileOpen = false)}
						aria-label="Tutup menu"
						class="inset flex h-10 w-10 items-center justify-center"
					>
						<Icon name="close" />
					</button>
				</div>
				<input type="search" bind:value={menuSearch} placeholder="Cari menu..." class="field mb-4" />
				<nav class="flex flex-1 flex-col gap-1.5" aria-label="Menu utama">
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
				<div class="flex items-center gap-2.5 border-t border-line pt-4">
					{@render account(() => (mobileOpen = false))}
				</div>
			</div>
			<button
				type="button"
				class="flex-1 bg-[#0f1423]/70"
				onclick={() => (mobileOpen = false)}
				aria-label="Tutup menu"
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
				aria-label="Buka menu"
				class="flex h-[38px] w-[38px] shrink-0 items-center justify-center rounded-xl border border-line bg-field lg:hidden"
			>
				<Icon name="menu" stroke={2.2} />
			</button>
			<div
				class="min-w-0 flex-1 truncate rounded-full border border-line bg-field px-3.5 py-2 text-sm leading-5 text-body sm:flex-none lg:min-w-[270px] lg:text-[15px]"
			>
				{breadcrumb}
			</div>
			<div class="ml-auto flex shrink-0 items-center gap-3 lg:gap-6">
				<div
					class="hidden items-center gap-2 rounded-full border border-line bg-white px-4 py-2 text-[15px] leading-5 text-body sm:flex"
				>
					<Icon name="calendar" class="h-[17px] w-[17px]" />
					{todayLabel}
				</div>
				<a
					href="/notifications"
					aria-label="Notifikasi{session.unreadCount > 0 ? `, ${session.unreadCount} belum dibaca` : ''}"
					class="relative flex h-[38px] w-[38px] items-center justify-center rounded-full border bg-white transition-colors hover:border-brand hover:text-brand {pathname ===
					'/notifications'
						? 'border-brand bg-brand-soft text-brand'
						: 'border-line text-[#1f2937]'}"
				>
					<Icon name="bell" class="h-[18px] w-[18px]" />
					{#if session.unreadCount > 0}
						<span class="absolute top-1 right-1 h-2 w-2 rounded-full bg-brand"></span>
					{/if}
				</a>
			</div>
		</header>

		<main class="mx-auto w-full max-w-[1240px] flex-1 px-3.5 pt-6 pb-14 lg:px-12 lg:pt-7">
			{@render children()}
		</main>
	</div>
</div>
