<script lang="ts">
	import { onMount } from 'svelte';
	import AppShell from '#lib/components/AppShell.svelte';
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

<AppShell breadcrumb="Dashboard / Notifikasi">
	<div class="card-surface mx-auto max-w-4xl p-5 sm:p-7">
		<div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
			<div>
				<h1 class="text-2xl font-extrabold tracking-tight text-[#0F172A]">Notifikasi</h1>
				<p class="mt-1 text-xs text-slate-500">
					Kamu punya {unreadCount} notifikasi belum dibaca · {alertCount} butuh perhatian
				</p>
			</div>
			<button
				type="button"
				onclick={markAllRead}
				class="w-fit text-xs font-bold text-[#1D63ED] hover:underline"
			>
				Tandai semua dibaca
			</button>
		</div>

		<!-- Tabs -->
		<div class="mt-5 flex items-center gap-6 border-b border-[#E5E9F2] text-xs font-semibold">
			<button
				type="button"
				onclick={() => (tab = 'all')}
				class="border-b-2 pb-2.5 transition-colors {tab === 'all'
					? 'border-[#1D63ED] text-[#0F172A]'
					: 'border-transparent text-slate-500 hover:text-slate-800'}"
			>
				Semua
			</button>
			<button
				type="button"
				onclick={() => (tab = 'unread')}
				class="border-b-2 pb-2.5 transition-colors {tab === 'unread'
					? 'border-[#1D63ED] text-[#0F172A]'
					: 'border-transparent text-slate-500 hover:text-slate-800'}"
			>
				Belum Dibaca
			</button>
			<button
				type="button"
				onclick={() => (tab = 'alert')}
				class="border-b-2 pb-2.5 transition-colors {tab === 'alert'
					? 'border-[#1D63ED] text-[#0F172A]'
					: 'border-transparent text-slate-500 hover:text-slate-800'}"
			>
				Peringatan
			</button>
		</div>

		{#if todayItems.length > 0}
			<p class="mt-6 mb-3 text-[11px] font-bold uppercase tracking-wider text-slate-400">Hari Ini</p>
			<div class="space-y-3">
				{#each todayItems as n}
					<div class="flex flex-col gap-3 rounded-2xl border border-[#E5E9F2] bg-white p-4 sm:flex-row sm:items-center sm:justify-between">
						<div class="flex min-w-0 items-start gap-3">
							<span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-slate-100 text-slate-600">
								<svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
									<path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9M13.73 21a2 2 0 0 1-3.46 0" stroke-linecap="round" />
								</svg>
							</span>
							<div class="min-w-0">
								<p class="text-xs font-bold text-[#0F172A]">
									{n.title}
									{#if !n.is_read}
										<span class="ml-1 inline-block h-1.5 w-1.5 rounded-full bg-[#1D63ED] align-middle"></span>
									{/if}
								</p>
								<p class="mt-0.5 text-[11px] text-slate-500">{n.body}</p>
							</div>
						</div>
						<div class="flex shrink-0 flex-wrap items-center justify-between gap-3 sm:justify-end">
							{#if n.action_label && n.action_href}
								<a
									href={n.action_href}
									onclick={() => markRead(n.id)}
									class="rounded-full border border-[#E5E9F2] px-3.5 py-1.5 text-[11px] font-semibold text-[#0F172A] hover:border-[#1D63ED] hover:text-[#1D63ED]"
								>
									{n.action_label}
								</a>
							{/if}
							<span class="text-[11px] text-slate-400">{formatTimeAgo(n.created_at)}</span>
						</div>
					</div>
				{/each}
			</div>
		{/if}

		{#if earlierItems.length > 0}
			<p class="mt-6 mb-3 text-[11px] font-bold uppercase tracking-wider text-slate-400">Sebelumnya</p>
			<div class="space-y-3">
				{#each earlierItems as n}
					<div class="flex flex-col gap-3 rounded-2xl border border-[#E5E9F2] bg-white p-4 sm:flex-row sm:items-center sm:justify-between">
						<div class="flex min-w-0 items-start gap-3">
							<span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-slate-100 text-slate-500">
								<svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
									<path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9M13.73 21a2 2 0 0 1-3.46 0" stroke-linecap="round" />
								</svg>
							</span>
							<div class="min-w-0">
								<p class="text-xs font-bold text-[#0F172A]">{n.title}</p>
								<p class="mt-0.5 text-[11px] text-slate-500">{n.body}</p>
							</div>
						</div>
						<div class="flex shrink-0 flex-wrap items-center justify-between gap-3 sm:justify-end">
							{#if n.action_label && n.action_href}
								<a
									href={n.action_href}
									class="rounded-full border border-[#E5E9F2] px-3.5 py-1.5 text-[11px] font-semibold text-[#0F172A] hover:border-[#1D63ED] hover:text-[#1D63ED]"
								>
									{n.action_label}
								</a>
							{/if}
							<span class="text-[11px] text-slate-400">{formatTimeAgo(n.created_at)}</span>
						</div>
					</div>
				{/each}
			</div>
		{/if}

		{#if filtered.length === 0}
			<p class="py-12 text-center text-xs text-slate-400">Tidak ada notifikasi pada kategori ini.</p>
		{/if}
	</div>
</AppShell>
