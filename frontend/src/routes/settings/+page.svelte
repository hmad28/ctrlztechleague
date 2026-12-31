<script lang="ts">
	import { onMount } from "svelte";
	import AppShell from "#lib/components/AppShell.svelte";
	import Avatar from "#lib/components/Avatar.svelte";
	import Icon from "#lib/components/Icon.svelte";
	import { api, apiUpload } from "#lib/api.ts";
	import { tr } from "#lib/i18n.svelte.ts";
	import { session } from "#lib/session.svelte.ts";
	import type { MediaAsset, WorkspaceSettings } from "#lib/types.ts";

	let settings = $state<WorkspaceSettings>({
		full_name: "Raka Pratama",
		studio_name: "Studio Takar Demo",
		email: "demo@takarin.app",
		whatsapp_business: "6281200000001",
		timezone: "WIB (Asia/Jakarta)",
		default_payment_terms:
			"DP 50% setelah Change Order disetujui, pelunasan maksimal H+3 setelah file final.",
		avatar_url: "",
		studio_logo_url: "",
		google_calendar_connected: false,
	});
	let editingAccount = $state(false);
	let editingWorkspace = $state(false);
	let uploadingMedia = $state<"avatar" | "logo" | null>(null);
	let savedState = $state<{ en: string; id: string; bad?: boolean } | null>(
		null,
	);
	const savedMsg = $derived(
		savedState ? tr(savedState.en, savedState.id) : "",
	);

	onMount(async () => {
		try {
			settings = await api<WorkspaceSettings>("/api/settings");
		} catch {
			// fallback default
		}
	});

	function formatPhone(raw: string): string {
		const d = raw.replace(/\D/g, "");
		return d.startsWith("62")
			? `+62 ${d.slice(2, 5)}-${d.slice(5, 9)}-${d.slice(9)}`
			: raw;
	}

	async function save() {
		savedState = { en: "Saving...", id: "Menyimpan..." };
		try {
			const updated = await api<WorkspaceSettings>("/api/settings", {
				method: "PUT",
				body: JSON.stringify(settings),
			});
			settings = updated;
			session.settings = updated;
			session.updateUser({
				full_name: updated.full_name,
				studio_name: updated.studio_name,
				email: updated.email,
			});
			editingAccount = false;
			editingWorkspace = false;
			savedState = { en: "✓ Changes saved", id: "✓ Perubahan tersimpan" };
			setTimeout(() => (savedState = null), 2500);
		} catch {
			savedState = {
				en: "Failed to save settings",
				id: "Gagal menyimpan pengaturan",
				bad: true,
			};
		}
	}

	async function handleImageUpload(
		field: "avatar_url" | "studio_logo_url",
		e: Event,
	) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		input.value = "";
		if (file.size > 3 * 1024 * 1024) {
			savedState = {
				en: "Failed: max image size is 3 MB",
				id: "Gagal: ukuran gambar maksimal 3 MB",
				bad: true,
			};
			return;
		}
		const kind = field === "studio_logo_url" ? "logo" : "avatar";
		const formData = new FormData();
		formData.append("kind", kind);
		formData.append("file", file);
		uploadingMedia = kind;
		savedState = { en: "Uploading to R2...", id: "Mengunggah ke R2..." };
		try {
			const res = await apiUpload<{
				settings: WorkspaceSettings;
				asset: MediaAsset;
			}>("/api/uploads/profile", formData);
			settings = res.settings;
			session.settings = res.settings;
			session.updateUser({
				full_name: res.settings.full_name,
				studio_name: res.settings.studio_name,
				email: res.settings.email,
			});
			savedState =
				kind === "logo"
					? {
							en: "✓ Studio logo saved to Cloudflare R2",
							id: "✓ Logo studio tersimpan di Cloudflare R2",
						}
					: {
							en: "✓ Profile photo saved to Cloudflare R2",
							id: "✓ Foto profil tersimpan di Cloudflare R2",
						};
			setTimeout(() => (savedState = null), 2500);
		} catch (err) {
			const msg = err instanceof Error && err.message ? err.message : "";
			savedState = {
				en: `Failed: ${msg || "could not upload to R2"}`,
				id: `Gagal: ${msg || "gagal mengunggah ke R2"}`,
				bad: true,
			};
		} finally {
			uploadingMedia = null;
		}
	}
</script>

<svelte:head>
	<title>{tr("Settings", "Pengaturan")} · Takar.in</title>
</svelte:head>

{#snippet editButton(editing: boolean, start: () => void)}
	{#if editing}
		<button
			type="button"
			onclick={save}
			class="btn btn-primary rounded-lg px-3.5 py-1.5"
		>
			{tr("Save", "Simpan")}
		</button>
	{:else}
		<button
			type="button"
			onclick={start}
			class="btn btn-quiet rounded-lg px-3.5 py-1.5"
		>
			Edit <Icon name="pencil" class="h-4 w-4" />
		</button>
	{/if}
{/snippet}

<AppShell breadcrumb={tr("Dashboard / Settings", "Dashboard / Pengaturan")}>
	<div class="card p-4 sm:p-8">
		<div class="flex flex-wrap items-center justify-between gap-2">
			<h1 class="text-[22px] leading-7 font-medium">
				{tr("Settings", "Pengaturan")}
			</h1>
			{#if savedMsg}<span
					class="badge {savedState?.bad ? 'tone-bad' : 'tone-ok'}"
					role="status"
				>
					{savedMsg}
				</span>{/if}
		</div>

		<section
			class="mt-4 flex flex-col gap-5 rounded-2xl border border-line p-5 lg:flex-row lg:items-center lg:justify-between lg:px-6"
		>
			<div class="flex items-center gap-5">
				<Avatar
					class="h-[86px] w-[86px] border-2 border-line text-2xl"
				/>
				<div class="min-w-0">
					<h2 class="text-lg font-medium">{settings.full_name}</h2>
					<p class="truncate text-sm text-body">{settings.email}</p>
					<div
						class="mt-0.5 flex flex-wrap items-center gap-2 text-sm text-body"
					>
						{#if settings.studio_logo_url}
							<img
								src={settings.studio_logo_url}
								alt="{tr(
									'Logo of',
									'Logo',
								)} {settings.studio_name}"
								class="h-5 w-5 rounded border border-line bg-surface object-contain"
							/>
						{/if}
						<span>{settings.studio_name} • Jakarta, WIB</span>
					</div>
				</div>
			</div>
			<div
				class="flex flex-wrap gap-2.5 lg:flex-1 lg:justify-between lg:pl-[8%]"
			>
				<button
					type="button"
					onclick={() => (editingAccount = true)}
					class="btn btn-quiet rounded-lg px-3.5"
				>
					Edit <Icon name="pencil" class="h-4 w-4" />
				</button>
				<label
					class="btn rounded-lg border-[#a9c9f5] bg-[#eff6ff] px-3 text-brand-hover focus-within:outline-2 focus-within:outline-brand hover:bg-brand-soft dark:border-brand-border dark:bg-brand-soft dark:hover:bg-brand-soft-hover {uploadingMedia
						? 'pointer-events-none opacity-60'
						: 'cursor-pointer'}"
				>
					{uploadingMedia === "avatar"
						? tr("Uploading...", "Mengunggah...")
						: tr("Upload Profile Photo", "Upload Foto Profil")}
					<input
						type="file"
						accept="image/jpeg,image/png,image/webp"
						disabled={uploadingMedia !== null}
						class="sr-only"
						onchange={(e) => handleImageUpload("avatar_url", e)}
					/>
				</label>
				<label
					class="btn rounded-lg border-[#dbe2ea] bg-[#f8fafc] px-3 text-[#1f2937] focus-within:outline-2 focus-within:outline-brand hover:border-brand dark:border-line dark:bg-field dark:text-ink {uploadingMedia
						? 'pointer-events-none opacity-60'
						: 'cursor-pointer'}"
				>
					{uploadingMedia === "logo"
						? tr("Uploading...", "Mengunggah...")
						: tr("Upload Studio Logo", "Upload Logo Studio")}
					<input
						type="file"
						accept="image/jpeg,image/png,image/webp"
						disabled={uploadingMedia !== null}
						class="sr-only"
						onchange={(e) =>
							handleImageUpload("studio_logo_url", e)}
					/>
				</label>
			</div>
		</section>

		<section class="mt-5 rounded-2xl border border-line p-5 lg:p-6">
			<div class="mb-4 flex items-center justify-between gap-2">
				<h2 class="text-base font-medium">
					{tr(
						"Account & Contact Settings",
						"Pengaturan Akun & Kontak",
					)}
				</h2>
				{@render editButton(
					editingAccount,
					() => (editingAccount = true),
				)}
			</div>
			<div class="grid gap-x-5 gap-y-4 sm:grid-cols-2">
				<div>
					<label for="setFull" class="label font-normal text-body">
						{tr("Full Name", "Nama Lengkap")}
					</label>
					<input
						id="setFull"
						type="text"
						readonly={!editingAccount}
						bind:value={settings.full_name}
						class="field bg-surface py-2.5 text-sm text-ink"
					/>
				</div>
				<div>
					<label for="setStudio" class="label font-normal text-body">
						{tr("Studio / Brand Name", "Nama Studio / Brand")}
					</label>
					<input
						id="setStudio"
						type="text"
						readonly={!editingAccount}
						bind:value={settings.studio_name}
						class="field bg-surface py-2.5 text-sm text-ink"
					/>
				</div>
				<div>
					<label for="setEmail" class="label font-normal text-body">
						{tr("Account Email", "Email Akun")}
					</label>
					<input
						id="setEmail"
						type="email"
						readonly={!editingAccount}
						bind:value={settings.email}
						class="field bg-surface py-2.5 text-sm text-ink"
					/>
				</div>
				<div>
					<label for="setWA" class="label font-normal text-body">
						{tr("Business WhatsApp", "WhatsApp Bisnis")}
					</label>
					{#if editingAccount}
						<input
							id="setWA"
							type="text"
							inputmode="tel"
							bind:value={settings.whatsapp_business}
							class="field bg-surface py-2.5 text-sm text-ink"
						/>
					{:else}
						<input
							id="setWA"
							type="text"
							readonly
							value={formatPhone(settings.whatsapp_business)}
							class="field bg-surface py-2.5 text-sm text-ink"
						/>
					{/if}
				</div>
			</div>
		</section>

		<section class="mt-5 rounded-2xl border border-line p-5 lg:p-6">
			<div class="mb-4 flex items-center justify-between gap-2">
				<h2 class="text-base font-medium">
					{tr(
						"Workspace & Integration Settings",
						"Pengaturan Workspace & Integrasi",
					)}
				</h2>
				{@render editButton(
					editingWorkspace,
					() => (editingWorkspace = true),
				)}
			</div>
			<div class="grid gap-x-5 gap-y-4 sm:grid-cols-2">
				<div>
					<label for="setTz" class="label font-normal text-body">
						{tr("Timezone", "Zona Waktu")}
					</label>
					<input
						id="setTz"
						type="text"
						readonly={!editingWorkspace}
						bind:value={settings.timezone}
						class="field bg-surface py-2.5 text-sm text-ink"
					/>
				</div>
				<div>
					<p class="label font-normal text-body">
						Google Calendar (read_calendar)
					</p>
					<div
						class="field flex flex-wrap items-center gap-x-1.5 bg-surface py-2.5 text-sm text-ink"
					>
						<span>
							{settings.google_calendar_connected
								? tr(
										"Connected to Google Calendar",
										"Terhubung ke Google Calendar",
									)
								: tr("Demo Schedule Mode", "Mode Jadwal Demo")} ·
						</span>
						<button
							type="button"
							onclick={() => {
								settings.google_calendar_connected =
									!settings.google_calendar_connected;
								save();
							}}
							class="text-brand hover:underline"
						>
							{settings.google_calendar_connected
								? tr("Disconnect", "Putuskan")
								: tr("Connect Calendar", "Hubungkan Calendar")}
						</button>
					</div>
				</div>
				<div class="sm:col-span-2">
					<label for="setTerms" class="label font-normal text-body">
						{tr(
							"Default Payment Terms (Change Order)",
							"Syarat Pembayaran Default (Change Order)",
						)}
					</label>
					<input
						id="setTerms"
						type="text"
						readonly={!editingWorkspace}
						bind:value={settings.default_payment_terms}
						class="field bg-surface py-2.5 text-sm text-ink"
					/>
				</div>
			</div>
		</section>
	</div>
</AppShell>
