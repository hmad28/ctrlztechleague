<script lang="ts">
	import { onMount } from 'svelte';
	import AppShell from '#lib/components/AppShell.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import { api } from '#lib/api.ts';
	import { formatTimeAgo } from '#lib/format.ts';
	import { session } from '#lib/session.svelte.ts';
	import type { NotificationItem } from '#lib/types.ts';

	let items = $state<NotificationItem[]>([]);
	let unreadCount = $state(0);
	let alertCount = $state(0);
	let tab = $state<'all' | 'unread' | 'alert'>('all');

	onMount(async () => {
		await load();
	});

	async function load() {
		const res = await api<{
			notifications: NotificationItem[];
			unread_count: number;
			alert_count: number;
		}>('/api/notifications');
		items = res.notifications;
		unreadCount = res.unread_count;
		alertCount = res.alert_count;
		session.unreadCount = res.unread_count;
	}

	async function markAllRead() {
		await api('/api/notifications/read-all', { method: 'POST' });
		items = items.map((n) => ({ ...n, is_read: true }));
		unreadCount = 0;
		alertCount = 0;
		session.unreadCount = 0;
	}

	async function markRead(id: number) {
		await api(`/api/notifications/${id}/read`, { method: 'POST' });
		items = items.map((n) => (n.id === id ? { ...n, is_read: true } : n));
		unreadCount = items.filter((n) => !n.is_read).length;
		session.unreadCount = unreadCount;
	}

	const filtered = $derived(
		items.filter((n) => {
			if (tab === 'unread') return !n.is_read;
			if (tab === 'alert') return n.kind === 'alert';
			return true;
		})
	);

	const todayItems = $derived(
		filtered.filter((n) => Date.now() - new Date(n.created_at).getTime() < 20 * 3600 * 1000)
	);
	const earlierItems = $derived(
		filtered.filter((n) => Date.now() - new Date(n.created_at).getTime() >= 20 * 3600 * 1000)
	);
</script>

<svelte:head><title>Notifikasi · Takar.in</title></svelte:head>

{#snippet group(title: string, list: NotificationItem[])}
	{#if list.length > 0}
		<h2 class="mt-5 mb-2 text-xs text-muted uppercase">{title}</h2>
		<ul class="divide-y divide-line overflow-hidden rounded-2xl border border-line">
			{#each list as n (n.id)}
				<li class="flex flex-col gap-3 px-4 py-3.5 transition-colors hover:bg-field sm:flex-row sm:items-center sm:px-5">
					<div class="flex min-w-0 flex-1 items-start gap-3.5 sm:items-center">
						<span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-brand-soft text-[#4b5563]">
							<Icon name="bell" class="h-[18px] w-[18px]" />
						</span>
						<div class="min-w-0">
							<p class="text-sm leading-5 {n.is_read ? 'font-medium' : 'font-semibold'}">
								{n.title}
								{#if !n.is_read}<span class="ml-1 inline-block h-1.5 w-1.5 rounded-full bg-brand align-middle"><span class="sr-only">Belum dibaca</span></span>{/if}
							</p>
							<p class="text-sm leading-5 text-body">{n.body}</p>
						</div>
					</div>
					<div class="flex shrink-0 items-center justify-between gap-3.5 pl-[50px] sm:pl-0">
						{#if n.action_label && n.action_href}
							<a href={n.action_href} onclick={() => !n.is_read && markRead(n.id)} class="rounded-lg bg-brand-soft px-3 py-1.5 text-[13px] font-medium transition-colors hover:bg-brand hover:text-white">{n.action_label}</a>
						{/if}
						<span class="text-xs text-faint">{formatTimeAgo(n.created_at)}</span>
					</div>
				</li>
			{/each}
		</ul>
	{/if}
{/snippet}

<AppShell breadcrumb="Dashboard / Notifikasi">
	<div class="card p-5 sm:p-8">
		<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
			<div>
				<h1 class="text-[22px] leading-7 font-medium">Notifikasi</h1>
				<p class="mt-0.5 text-sm text-body">Kamu punya {unreadCount} notifikasi belum dibaca · {alertCount} butuh perhatian</p>
			</div>
			<button type="button" onclick={markAllRead} disabled={unreadCount === 0} class="w-fit text-sm font-medium text-brand hover:underline disabled:text-faint disabled:no-underline">
				Tandai semua dibaca
			</button>
		</div>

		<div class="mt-4 flex gap-7 border-b border-line text-sm" role="tablist">
			{#each [
				{ id: 'all', label: 'Semua' },
				{ id: 'unread', label: 'Belum Dibaca' },
				{ id: 'alert', label: 'Peringatan' }
			] as t (t.id)}
				<button
					type="button"
					role="tab"
					aria-selected={tab === t.id}
					onclick={() => (tab = t.id as typeof tab)}
					class="-mb-px border-b-2 pb-2.5 transition-colors {tab === t.id ? 'border-brand font-semibold' : 'border-transparent text-body hover:text-ink'}"
				>
					{t.label}
				</button>
			{/each}
		</div>

		{@render group('Hari Ini', todayItems)}
		{@render group('Sebelumnya', earlierItems)}
		{#if filtered.length === 0}
			<p class="py-14 text-center text-sm text-muted">Tidak ada notifikasi pada kategori ini.</p>
		{/if}
	</div>
</AppShell>
