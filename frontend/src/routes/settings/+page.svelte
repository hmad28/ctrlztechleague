<script lang="ts">
	import { onMount } from 'svelte';
	import AppShell from '#lib/components/AppShell.svelte';
	import { api } from '#lib/api.ts';
	import { session } from '#lib/session.svelte.ts';
	import type { WorkspaceSettings } from '#lib/types.ts';

	let settings = $state<WorkspaceSettings>({
		full_name: 'Raka Pratama',
		studio_name: 'Studio Takar Demo',
		email: 'demo@takarin.app',
		whatsapp_business: '6281200000001',
		timezone: 'WIB (Asia/Jakarta)',
		default_payment_terms: 'DP 50% setelah Change Order disetujui, pelunasan maksimal H+3 setelah file final.',
		avatar_url: '',
		studio_logo_url: '',
		google_calendar_connected: false
	});
	let editingAccount = $state(false);
	let editingWorkspace = $state(false);
	let savedMsg = $state('');

	onMount(async () => {
		try {
			settings = await api<WorkspaceSettings>('/api/settings');
		} catch {
			// fallback default
		}
	});

	async function save() {
		savedMsg = 'Menyimpan...';
		try {
			const updated = await api<WorkspaceSettings>('/api/settings', {
				method: 'PUT',
				body: JSON.stringify(settings)
			});
			settings = updated;
			session.settings = updated;
			session.user = {
				...session.user,
				full_name: updated.full_name,
				studio_name: updated.studio_name,
				email: updated.email
			};
			editingAccount = false;
			editingWorkspace = false;
			savedMsg = '✓ Perubahan tersimpan';
			setTimeout(() => (savedMsg = ''), 2500);
		} catch {
			savedMsg = 'Gagal menyimpan pengaturan';
		}
	}

	function handleImageUpload(field: 'avatar_url' | 'studio_logo_url', e: Event) {
		const file = (e.currentTarget as HTMLInputElement).files?.[0];
		if (!file) return;
		const reader = new FileReader();
		reader.onload = () => {
			if (typeof reader.result === 'string') {
				settings[field] = reader.result;
				save();
			}
		};
		reader.readAsDataURL(file);
	}

	const initials = $derived(
		settings.full_name
			.split(' ')
			.slice(0, 2)
			.map((w) => w[0])
			.join('')
			.toUpperCase()
	);
</script>

<AppShell breadcrumb="Dashboard / Pengaturan">
	<div class="card-surface mx-auto max-w-4xl p-5 sm:p-7">
		<div class="flex flex-wrap items-center justify-between gap-2">
			<h1 class="text-2xl font-extrabold tracking-tight text-[#0F172A]">Pengaturan</h1>
			{#if savedMsg}
				<span class="rounded-full bg-emerald-50 px-3 py-1 text-xs font-semibold text-emerald-700">
					{savedMsg}
				</span>
			{/if}
		</div>

		<!-- Profile Header Card -->
		<div class="mt-5 flex flex-col gap-4 rounded-2xl border border-[#E5E9F2] p-5 sm:flex-row sm:items-center sm:justify-between">
			<div class="flex items-center gap-4">
				{#if settings.avatar_url}
					<img src={settings.avatar_url} alt={settings.full_name} class="h-14 w-14 rounded-full object-cover" />
				{:else}
					<div class="flex h-14 w-14 shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-[#1D63ED] to-sky-400 text-base font-extrabold text-white">
						{initials}
					</div>
				{/if}
				<div>
					<h2 class="text-base font-extrabold text-[#0F172A]">{settings.full_name}</h2>
					<p class="text-xs text-slate-500">{settings.email}</p>
					<p class="text-[11px] text-slate-400">{settings.studio_name} • Jakarta, WIB</p>
				</div>
			</div>

			<div class="flex flex-wrap items-center gap-2">
				<button
					type="button"
					onclick={() => (editingAccount = true)}
					class="rounded-full border border-[#E5E9F2] px-4 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
				>
					Edit ✎
				</button>
				<label class="cursor-pointer rounded-full bg-[#EFF6FF] px-4 py-1.5 text-xs font-semibold text-[#1D63ED] hover:bg-blue-100">
					Upload Foto Profil
					<input type="file" accept="image/*" class="hidden" onchange={(e) => handleImageUpload('avatar_url', e)} />
				</label>
				<label class="cursor-pointer rounded-full border border-[#E5E9F2] px-4 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50">
					Upload Logo Studio
					<input type="file" accept="image/*" class="hidden" onchange={(e) => handleImageUpload('studio_logo_url', e)} />
				</label>
			</div>
		</div>

		<!-- Account & Contact -->
		<div class="mt-5 rounded-2xl border border-[#E5E9F2] p-5">
			<div class="mb-4 flex items-center justify-between gap-2">
				<h3 class="text-sm font-bold text-[#0F172A]">Pengaturan Akun &amp; Kontak</h3>
				{#if editingAccount}
					<button type="button" onclick={save} class="rounded-full bg-[#1D63ED] px-4 py-1.5 text-xs font-semibold text-white">
						Simpan
					</button>
				{:else}
					<button type="button" onclick={() => (editingAccount = true)} class="rounded-full border border-[#E5E9F2] px-3.5 py-1 text-xs font-semibold text-slate-700">
						Edit ✎
					</button>
				{/if}
			</div>

			<div class="grid gap-4 sm:grid-cols-2">
				<div>
					<label for="setFull" class="mb-1 block text-[11px] font-medium text-slate-500">Nama Lengkap</label>
					<input id="setFull" type="text" readonly={!editingAccount} bind:value={settings.full_name} class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2.5 text-xs font-medium {editingAccount ? 'bg-white focus:border-[#1D63ED]' : 'bg-slate-50 text-slate-700'} outline-none" />
				</div>
				<div>
					<label for="setStudio" class="mb-1 block text-[11px] font-medium text-slate-500">Nama Studio / Brand</label>
					<input id="setStudio" type="text" readonly={!editingAccount} bind:value={settings.studio_name} class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2.5 text-xs font-medium {editingAccount ? 'bg-white focus:border-[#1D63ED]' : 'bg-slate-50 text-slate-700'} outline-none" />
				</div>
				<div>
					<label for="setEmail" class="mb-1 block text-[11px] font-medium text-slate-500">Email Akun</label>
					<input id="setEmail" type="email" readonly={!editingAccount} bind:value={settings.email} class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2.5 text-xs font-medium {editingAccount ? 'bg-white focus:border-[#1D63ED]' : 'bg-slate-50 text-slate-700'} outline-none" />
				</div>
				<div>
					<label for="setWA" class="mb-1 block text-[11px] font-medium text-slate-500">WhatsApp Bisnis</label>
					<input id="setWA" type="text" readonly={!editingAccount} bind:value={settings.whatsapp_business} class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2.5 font-mono text-xs font-medium {editingAccount ? 'bg-white focus:border-[#1D63ED]' : 'bg-slate-50 text-slate-700'} outline-none" />
				</div>
			</div>
		</div>

		<!-- Workspace & Integrations -->
		<div class="mt-5 rounded-2xl border border-[#E5E9F2] p-5">
			<div class="mb-4 flex items-center justify-between gap-2">
				<h3 class="text-sm font-bold text-[#0F172A]">Pengaturan Workspace &amp; Integrasi</h3>
				{#if editingWorkspace}
					<button type="button" onclick={save} class="rounded-full bg-[#1D63ED] px-4 py-1.5 text-xs font-semibold text-white">
						Simpan
					</button>
				{:else}
					<button type="button" onclick={() => (editingWorkspace = true)} class="rounded-full border border-[#E5E9F2] px-3.5 py-1 text-xs font-semibold text-slate-700">
						Edit ✎
					</button>
				{/if}
			</div>

			<div class="grid gap-4 sm:grid-cols-2">
				<div>
					<label for="setTz" class="mb-1 block text-[11px] font-medium text-slate-500">Zona Waktu</label>
					<input id="setTz" type="text" readonly={!editingWorkspace} bind:value={settings.timezone} class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2.5 text-xs font-medium {editingWorkspace ? 'bg-white focus:border-[#1D63ED]' : 'bg-slate-50 text-slate-700'} outline-none" />
				</div>
				<div>
					<p class="mb-1 text-[11px] font-medium text-slate-500">Google Calendar (read_calendar)</p>
					<div class="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-[#E5E9F2] bg-slate-50 px-3.5 py-2.5 text-xs font-medium text-slate-700">
						<span>{settings.google_calendar_connected ? 'Terhubung ke Calendar v3' : 'Mode Jadwal Demo'}</span>
						<button
							type="button"
							onclick={() => {
								settings.google_calendar_connected = !settings.google_calendar_connected;
								save();
							}}
							class="shrink-0 text-[11px] font-bold text-[#1D63ED] hover:underline"
						>
							{settings.google_calendar_connected ? 'Putuskan' : 'Hubungkan Calendar'}
						</button>
					</div>
				</div>
				<div class="sm:col-span-2">
					<label for="setTerms" class="mb-1 block text-[11px] font-medium text-slate-500">Syarat Pembayaran Default (Change Order)</label>
					<input id="setTerms" type="text" readonly={!editingWorkspace} bind:value={settings.default_payment_terms} class="w-full rounded-xl border border-[#E5E9F2] px-3.5 py-2.5 text-xs font-medium {editingWorkspace ? 'bg-white focus:border-[#1D63ED]' : 'bg-slate-50 text-slate-700'} outline-none" />
				</div>
			</div>
		</div>
	</div>
</AppShell>
