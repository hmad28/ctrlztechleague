<script lang="ts">
	import { goto } from "$app/navigation";
	import Icon from "#lib/components/Icon.svelte";
	import Logo from "#lib/components/Logo.svelte";
	import { api } from "#lib/api.ts";
	import { i18n, tr } from "#lib/i18n.svelte.ts";
	import { session } from "#lib/session.svelte.ts";
	import type { User } from "#lib/types.ts";

	let mode = $state<"login" | "register">("login");
	let fullName = $state("");
	let email = $state("");
	let password = $state("");
	let showPassword = $state(false);
	let rememberMe = $state(false);
	let agreeTerms = $state(false);
	let loading = $state(false);
	let errorState = $state<{ en: string; id: string } | null>(null);
	const errorMsg = $derived(
		errorState ? tr(errorState.en, errorState.id) : "",
	);

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		errorState = null;
		loading = true;
		try {
			if (mode === "login") {
				const res = await api<{ user: User; token: string }>(
					"/api/auth/login",
					{
						method: "POST",
						body: JSON.stringify({ email, password }),
					},
				);
				session.login(res.user, res.token, rememberMe);
			} else {
				if (!agreeTerms) {
					errorState = {
						en: "Please agree to the Terms & Conditions first.",
						id: "Centang persetujuan Syarat & Ketentuan terlebih dahulu.",
					};
					loading = false;
					return;
				}
				const res = await api<{ user: User; token: string }>(
					"/api/auth/register",
					{
						method: "POST",
						body: JSON.stringify({
							full_name: fullName,
							studio_name: fullName,
							email,
							password,
						}),
					},
				);
				session.login(res.user, res.token, rememberMe);
			}
			await goto("/projects");
		} catch (err) {
			errorState =
				err instanceof Error && err.message
					? { en: err.message, id: err.message }
					: {
							en: "Failed to process account.",
							id: "Gagal memproses akun.",
						};
		} finally {
			loading = false;
		}
	}

	async function loginDemo() {
		errorState = null;
		loading = true;
		try {
			const res = await api<{ user: User; token: string }>(
				"/api/auth/demo",
				{ method: "POST" },
			);
			session.login(res.user, res.token, rememberMe);
		} catch {
			// Fallback to local demo profile if backend unreachable
		} finally {
			loading = false;
			await goto("/projects");
		}
	}
</script>

<svelte:head>
	<title
		>{mode === "login"
			? tr("Sign In", "Masuk")
			: tr("Create Account", "Daftar Akun")} · Takar.in</title
	>
</svelte:head>

{#snippet switcher(m: "login" | "register", label: string)}
	<button
		type="button"
		aria-pressed={mode === m}
		onclick={() => {
			mode = m;
			errorState = null;
		}}
		class="rounded-full py-2 text-[13px] leading-4 uppercase transition-colors {mode ===
		m
			? 'bg-brand text-white'
			: 'text-body hover:text-ink'}"
	>
		{label}
	</button>
{/snippet}

<div class="grid min-h-screen bg-surface lg:grid-cols-2">
	<div
		class="flex flex-col px-4 pt-6 pb-8 sm:px-10 lg:px-[5.5vw] lg:pt-12 lg:pb-10"
	>
		<div class="flex items-center justify-between">
			<a href="/" aria-label={tr("Takar.in Home", "Beranda Takar.in")}>
				<Logo class="w-[92px]" />
			</a>
			<a
				href="/"
				class="flex items-center gap-1.5 text-[13px] text-body transition-colors hover:text-brand"
			>
				<Icon name="arrow" class="h-3.5 w-3.5 rotate-180" />
				{tr("Back to Home", "Kembali ke Beranda")}
			</a>
		</div>

		<div class="mx-auto my-auto w-full max-w-[420px] py-6">
			<h1
				class="text-[34px] leading-tight font-medium tracking-[-0.02em] lg:text-4xl"
			>
				{#if mode === "login"}
					{tr("Sign in to ", "Masuk ke ")}<span class="text-brand">
						Takar.in
					</span>
				{:else if i18n.lang === "en"}
					Create a <span class="text-brand">Takar.in</span> Account
				{:else}
					Buat Akun <span class="text-brand">Takar.in</span>
				{/if}
			</h1>
			<p class="mt-1 text-[15px] text-body">
				{mode === "login"
					? tr("Don't have an account?", "Belum punya akun?")
					: tr("Already have an account?", "Sudah punya akun?")}
				<button
					type="button"
					onclick={() => {
						mode = mode === "login" ? "register" : "login";
						errorState = null;
					}}
					class="ml-1 text-brand hover:underline"
				>
					{mode === "login"
						? tr("Sign up now", "Daftar sekarang")
						: tr("Sign in now", "Masuk sekarang")}
				</button>
			</p>

			<div class="mt-4 grid grid-cols-2 rounded-full bg-track p-1">
				{@render switcher("login", tr("Sign In", "Masuk"))}
				{@render switcher(
					"register",
					tr("Create Account", "Daftar Akun"),
				)}
			</div>

			{#if errorMsg}
				<div
					role="alert"
					class="tone-bad mt-4 rounded-xl px-3.5 py-2.5 text-[13px]"
				>
					{errorMsg}
				</div>
			{/if}

			<form class="mt-5 space-y-5" onsubmit={handleSubmit}>
				{#if mode === "register"}
					<div>
						<label for="fullName" class="label">
							{tr("Full Name / Studio", "Nama Lengkap / Studio")}
						</label>
						<input
							id="fullName"
							type="text"
							required
							autocomplete="name"
							bind:value={fullName}
							placeholder="Raka Pratama · Studio Takar"
							class="field px-3.5 py-3 text-[15px]"
						/>
					</div>
				{/if}
				<div>
					<label for="email" class="label">Email</label>
					<input
						id="email"
						type="email"
						required
						autocomplete="email"
						bind:value={email}
						placeholder={tr("name@studio.com", "nama@studio.com")}
						class="field px-3.5 py-3 text-[15px]"
					/>
				</div>
				<div>
					<label for="password" class="label">Password</label>
					<div class="relative">
						<input
							id="password"
							type={showPassword ? "text" : "password"}
							required
							autocomplete={mode === "login"
								? "current-password"
								: "new-password"}
							bind:value={password}
							placeholder="••••••••"
							class="field px-3.5 py-3 pr-16 text-[15px]"
						/>
						<button
							type="button"
							onclick={() => (showPassword = !showPassword)}
							class="absolute inset-y-0 right-3.5 text-[13px] text-body hover:text-brand"
						>
							{showPassword
								? tr("Hide", "Tutup")
								: tr("Show", "Lihat")}
						</button>
					</div>
				</div>

				{#if mode === "login"}
					<div class="flex items-center justify-between text-[13px]">
						<label class="flex items-center gap-2 text-body">
							<input
								type="checkbox"
								bind:checked={rememberMe}
								class="accent-brand"
							/>
							{tr("Remember me", "Ingat saya")}
						</label>
						<button
							type="button"
							onclick={loginDemo}
							class="text-brand hover:underline"
						>
							{tr("Forgot password?", "Lupa password?")}
						</button>
					</div>
				{:else}
					<label
						class="flex items-center gap-2 text-[13px] text-body"
					>
						<input
							type="checkbox"
							bind:checked={agreeTerms}
							class="accent-brand"
						/>
						{tr(
							"I agree to the Takar.in Terms & Conditions",
							"Saya menyetujui Syarat & Ketentuan Takar.in",
						)}
					</label>
				{/if}

				<button
					type="submit"
					disabled={loading}
					class="btn btn-primary w-full py-3 text-[15px]"
				>
					{loading
						? tr("Processing...", "Memproses...")
						: mode === "login"
							? tr("Sign In", "Masuk")
							: tr("Sign Up Now", "Daftar Sekarang")}
				</button>
			</form>

			<div class="my-4 flex items-center gap-3 text-[13px] text-faint">
				<span class="h-px flex-1 bg-line"></span>{tr("or", "atau")}<span
					class="h-px flex-1 bg-line"
				></span>
			</div>

			<button
				type="button"
				onclick={loginDemo}
				disabled={loading}
				class="btn w-full border-accent bg-brand-soft py-3 text-[15px] text-brand hover:bg-brand-soft-hover"
			>
				{tr(
					"Sign in with Demo Account (1-Click)",
					"Masuk sebagai Akun Demo (1-Klik)",
				)}
			</button>
		</div>

		<p class="text-center text-[13px] text-faint">
			Tech League 2026 · Takar.in Scope Guard
		</p>
	</div>

	<div
		class="relative flex min-h-[520px] flex-col justify-end overflow-hidden bg-[#1a2140] p-5 text-white sm:p-10 lg:p-14"
	>
		<img
			src="/images/login.webp"
			alt={tr(
				"Freelancer working on a laptop",
				"Freelancer bekerja dengan laptop",
			)}
			class="absolute inset-x-0 top-0 h-[345px] w-full object-cover object-[45%_0%] sm:h-[70%] lg:h-[88%]"
		/>
		<div
			class="absolute inset-0 bg-[linear-gradient(180deg,transparent_35%,#1a2140_66%)] lg:bg-[linear-gradient(180deg,transparent_52%,rgb(26_33_64/0.72)_74%,#1a2140_88%)]"
		></div>
		<div class="relative">
			<h2
				class="max-w-[500px] text-2xl leading-tight font-medium tracking-[-0.01em] lg:text-4xl lg:leading-[1.18]"
			>
				{tr(
					"Check revision impact before replying to clients.",
					"Cek dampak revisi sebelum membalas klien.",
				)}
			</h2>
			<p class="mt-3 max-w-[580px] text-sm leading-snug text-white/75">
				{tr(
					"Detect out-of-scope requests, calculate Rate Card fees, and wait for your approval before anything is sent.",
					"Deteksi permintaan di luar scope, hitung tarif Rate Card, dan tunggu ACC kamu sebelum pesan terkirim.",
				)}
			</p>
			<div class="mt-5 flex flex-wrap gap-2.5 text-[13px] text-body">
				<span class="rounded-full bg-surface px-3.5 py-1.5">
					CO-2026-001 <span class="num ml-1 text-brand">
						{tr("+Rp600,000", "+Rp600.000")}
					</span>
				</span>
				<span class="rounded-full bg-surface px-3.5 py-1.5">
					{tr("Revision Quota", "Kuota Revisi")}
					<span class="num ml-1 font-bold text-ink">
						{tr("2/2 Protected", "2/2 Terjaga")}
					</span>
				</span>
			</div>
		</div>
	</div>
</div>
