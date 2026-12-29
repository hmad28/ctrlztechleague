<script lang="ts">
	import { goto } from '$app/navigation';
	import Icon from '#lib/components/Icon.svelte';
	import Logo from '#lib/components/Logo.svelte';
	import { api } from '#lib/api.ts';
	import { session } from '#lib/session.svelte.ts';
	import type { User } from '#lib/types.ts';

	let mode = $state<'login' | 'register'>('login');
	let fullName = $state('');
	let email = $state('');
	let password = $state('');
	let showPassword = $state(false);
	let rememberMe = $state(false);
	let agreeTerms = $state(false);
	let loading = $state(false);
	let errorMsg = $state('');

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		errorMsg = '';
		loading = true;
		try {
			if (mode === 'login') {
				const res = await api<{ user: User; token: string }>('/api/auth/login', {
					method: 'POST',
					body: JSON.stringify({ email, password })
				});
				session.login(res.user, res.token, rememberMe);
			} else {
				if (!agreeTerms) {
					errorMsg = 'Centang persetujuan Syarat & Ketentuan terlebih dahulu.';
					loading = false;
					return;
				}
				const res = await api<{ user: User; token: string }>('/api/auth/register', {
					method: 'POST',
					body: JSON.stringify({ full_name: fullName, studio_name: fullName, email, password })
				});
				session.login(res.user, res.token, rememberMe);
			}
			await goto('/projects');
		} catch (err) {
			errorMsg = err instanceof Error ? err.message : 'Gagal memproses akun.';
		} finally {
			loading = false;
		}
	}

	async function loginDemo() {
		errorMsg = '';
		loading = true;
		try {
			const res = await api<{ user: User; token: string }>('/api/auth/demo', { method: 'POST' });
			session.login(res.user, res.token, rememberMe);
		} catch {
			// Fallback to local demo profile if backend unreachable
		} finally {
			loading = false;
			await goto('/projects');
		}
	}
</script>

<svelte:head><title>{mode === 'login' ? 'Masuk' : 'Daftar Akun'} · Takar.in</title></svelte:head>

{#snippet switcher(m: 'login' | 'register', label: string)}
	<button
		type="button"
		aria-pressed={mode === m}
		onclick={() => {
			mode = m;
			errorMsg = '';
		}}
		class="rounded-full py-2 text-[13px] leading-4 uppercase transition-colors {mode === m
			? 'bg-brand text-white'
			: 'text-body hover:text-ink'}"
	>
		{label}
	</button>
{/snippet}

<div class="grid min-h-screen bg-white lg:grid-cols-2">
	<div class="flex flex-col px-4 pt-6 pb-8 sm:px-10 lg:px-[5.5vw] lg:pt-12 lg:pb-10">
		<div class="flex items-center justify-between">
			<a href="/" aria-label="Beranda Takar.in"><Logo class="w-[92px]" /></a>
			<a href="/" class="flex items-center gap-1.5 text-[13px] text-body transition-colors hover:text-brand">
				<Icon name="arrow" class="h-3.5 w-3.5 rotate-180" />
				Kembali ke Beranda
			</a>
		</div>

		<div class="mx-auto my-auto w-full max-w-[420px] py-6">
			<h1 class="text-[34px] leading-tight font-medium tracking-[-0.02em] lg:text-4xl">
				{mode === 'login' ? 'Masuk ke ' : 'Buat Akun '}<span class="text-brand">Takar.in</span>
			</h1>
			<p class="mt-1 text-[15px] text-body">
				{mode === 'login' ? 'Belum punya akun?' : 'Sudah punya akun?'}
				<button
					type="button"
					onclick={() => {
						mode = mode === 'login' ? 'register' : 'login';
						errorMsg = '';
					}}
					class="ml-1 text-brand hover:underline"
				>
					{mode === 'login' ? 'Daftar sekarang' : 'Masuk sekarang'}
				</button>
			</p>

			<div class="mt-4 grid grid-cols-2 rounded-full bg-track p-1">
				{@render switcher('login', 'Masuk')}
				{@render switcher('register', 'Daftar Akun')}
			</div>

			{#if errorMsg}
				<div role="alert" class="tone-bad mt-4 rounded-xl px-3.5 py-2.5 text-[13px]">{errorMsg}</div>
			{/if}

			<form class="mt-5 space-y-5" onsubmit={handleSubmit}>
				{#if mode === 'register'}
					<div>
						<label for="fullName" class="label">Nama Lengkap / Studio</label>
						<input id="fullName" type="text" required autocomplete="name" bind:value={fullName} placeholder="Raka Pratama · Studio Takar" class="field px-3.5 py-3 text-[15px]" />
					</div>
				{/if}
				<div>
					<label for="email" class="label">Email</label>
					<input id="email" type="email" required autocomplete="email" bind:value={email} placeholder="nama@studio.com" class="field px-3.5 py-3 text-[15px]" />
				</div>
				<div>
					<label for="password" class="label">Password</label>
					<div class="relative">
						<input
							id="password"
							type={showPassword ? 'text' : 'password'}
							required
							autocomplete={mode === 'login' ? 'current-password' : 'new-password'}
							bind:value={password}
							placeholder="••••••••"
							class="field px-3.5 py-3 pr-16 text-[15px]"
						/>
						<button
							type="button"
							onclick={() => (showPassword = !showPassword)}
							class="absolute inset-y-0 right-3.5 text-[13px] text-body hover:text-brand"
						>
							{showPassword ? 'Tutup' : 'Lihat'}
						</button>
					</div>
				</div>

				{#if mode === 'login'}
					<div class="flex items-center justify-between text-[13px]">
						<label class="flex items-center gap-2 text-body">
							<input type="checkbox" bind:checked={rememberMe} class="accent-brand" />
							Ingat saya
						</label>
						<button type="button" onclick={loginDemo} class="text-brand hover:underline">Lupa password?</button>
					</div>
				{:else}
					<label class="flex items-center gap-2 text-[13px] text-body">
						<input type="checkbox" bind:checked={agreeTerms} class="accent-brand" />
						Saya menyetujui Syarat &amp; Ketentuan Takar.in
					</label>
				{/if}

				<button type="submit" disabled={loading} class="btn btn-primary w-full py-3 text-[15px]">
					{loading ? 'Memproses...' : mode === 'login' ? 'Masuk' : 'Daftar Sekarang'}
				</button>
			</form>

			<div class="my-4 flex items-center gap-3 text-[13px] text-faint">
				<span class="h-px flex-1 bg-line"></span>atau<span class="h-px flex-1 bg-line"></span>
			</div>

			<button
				type="button"
				onclick={loginDemo}
				disabled={loading}
				class="btn w-full border-accent bg-brand-soft py-3 text-[15px] text-brand hover:bg-[#dbe6fd]"
			>
				Masuk sebagai Akun Demo (1-Klik)
			</button>
		</div>

		<p class="text-center text-[13px] text-faint">Tech League 2026 · Takar.in Scope Guard</p>
	</div>

	<div class="relative flex min-h-[520px] flex-col justify-end overflow-hidden bg-[#1a2140] p-5 text-white sm:p-10 lg:p-14">
		<img
			src="/images/login.webp"
			alt="Freelancer bekerja dengan laptop"
			class="absolute inset-x-0 top-0 h-[345px] w-full object-cover object-[45%_0%] sm:h-[70%] lg:h-[88%]"
		/>
		<div class="absolute inset-0 bg-[linear-gradient(180deg,transparent_35%,#1a2140_66%)] lg:bg-[linear-gradient(180deg,transparent_52%,rgb(26_33_64/0.72)_74%,#1a2140_88%)]"></div>
		<div class="relative">
			<h2 class="max-w-[500px] text-2xl leading-tight font-medium tracking-[-0.01em] lg:text-4xl lg:leading-[1.18]">
				Cek dampak revisi sebelum membalas klien.
			</h2>
			<p class="mt-3 max-w-[580px] text-sm leading-snug text-white/75">
				Deteksi permintaan di luar scope, hitung tarif Rate Card, dan tunggu ACC kamu sebelum pesan terkirim.
			</p>
			<div class="mt-5 flex flex-wrap gap-2.5 text-[13px] text-body">
				<span class="rounded-full bg-white px-3.5 py-1.5">CO-2026-001 <span class="num ml-1 text-brand">+Rp600.000</span></span>
				<span class="rounded-full bg-white px-3.5 py-1.5">Kuota Revisi <span class="num ml-1 font-bold text-ink">2/2 Terjaga</span></span>
			</div>
		</div>
	</div>
</div>
