<script lang="ts">
	import { goto } from '$app/navigation';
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
				session.setUser(res.user);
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
				session.setUser(res.user);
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
			session.setUser(res.user);
		} catch {
			// Fallback to local demo profile if backend unreachable
		} finally {
			loading = false;
			await goto('/projects');
		}
	}
</script>

<div class="grid min-h-screen bg-white lg:grid-cols-2">
	<!-- Left Form Column -->
	<div class="flex flex-col justify-between px-6 py-8 sm:px-12 lg:px-16">
		<div class="flex items-center justify-between">
			<a href="/">
				<Logo />
			</a>
			<a href="/" class="text-xs font-medium text-slate-500 hover:text-[#1D63ED]">
				← Kembali ke Beranda
			</a>
		</div>

		<div class="mx-auto my-10 w-full max-w-sm">
			<h1 class="text-3xl font-extrabold tracking-tight text-[#0F172A]">
				{mode === 'login' ? 'Masuk ke Takar.in' : 'Buat Akun Takar.in'}
			</h1>
			<p class="mt-2 text-xs text-slate-500">
				{#if mode === 'login'}
					Belum punya akun?
					<button type="button" onclick={() => { mode = 'register'; errorMsg = ''; }} class="font-semibold text-[#1D63ED] hover:underline">
						Daftar sekarang
					</button>
				{:else}
					Sudah punya akun?
					<button type="button" onclick={() => { mode = 'login'; errorMsg = ''; }} class="font-semibold text-[#1D63ED] hover:underline">
						Masuk sekarang
					</button>
				{/if}
			</p>

			<!-- Segmented Switch -->
			<div class="mt-6 grid grid-cols-2 rounded-full bg-slate-100 p-1">
				<button
					type="button"
					onclick={() => { mode = 'login'; errorMsg = ''; }}
					class="rounded-full py-2 text-xs font-bold uppercase tracking-wide transition-all {mode === 'login'
						? 'bg-[#1D63ED] text-white shadow-sm'
						: 'text-slate-600 hover:text-slate-900'}"
				>
					Masuk
				</button>
				<button
					type="button"
					onclick={() => { mode = 'register'; errorMsg = ''; }}
					class="rounded-full py-2 text-xs font-bold uppercase tracking-wide transition-all {mode === 'register'
						? 'bg-[#1D63ED] text-white shadow-sm'
						: 'text-slate-600 hover:text-slate-900'}"
				>
					Daftar Akun
				</button>
			</div>

			{#if errorMsg}
				<div class="mt-4 rounded-xl border border-rose-200 bg-rose-50 px-3.5 py-2.5 text-xs text-rose-700">
					{errorMsg}
				</div>
			{/if}

			<form class="mt-5 space-y-4" onsubmit={handleSubmit}>
				{#if mode === 'register'}
					<div>
						<label for="fullName" class="mb-1.5 block text-xs font-semibold text-slate-700">
							Nama Lengkap / Studio
						</label>
						<input
							id="fullName"
							type="text"
							required
							bind:value={fullName}
							placeholder="Raka Pratama · Studio Takar"
							class="w-full rounded-xl border border-[#E5E9F2] bg-white px-4 py-2.5 text-sm outline-none focus:border-[#1D63ED] focus:ring-2 focus:ring-blue-100"
						/>
					</div>
				{/if}

				<div>
					<label for="email" class="mb-1.5 block text-xs font-semibold text-slate-700">Email</label>
					<input
						id="email"
						type="email"
						required
						bind:value={email}
						placeholder="nama@studio.com"
						class="w-full rounded-xl border border-[#E5E9F2] bg-white px-4 py-2.5 text-sm outline-none focus:border-[#1D63ED] focus:ring-2 focus:ring-blue-100"
					/>
				</div>

				<div>
					<label for="password" class="mb-1.5 block text-xs font-semibold text-slate-700">Password</label>
					<div class="relative">
						<input
							id="password"
							type={showPassword ? 'text' : 'password'}
							required
							bind:value={password}
							placeholder="••••••••"
							class="w-full rounded-xl border border-[#E5E9F2] bg-white px-4 py-2.5 pr-16 text-sm outline-none focus:border-[#1D63ED] focus:ring-2 focus:ring-blue-100"
						/>
						<button
							type="button"
							onclick={() => (showPassword = !showPassword)}
							class="absolute inset-y-0 right-3 flex items-center text-xs font-semibold text-slate-500 hover:text-[#1D63ED]"
						>
							{showPassword ? 'Tutup' : 'Lihat'}
						</button>
					</div>
				</div>

				{#if mode === 'login'}
					<div class="flex items-center justify-between text-xs">
						<label class="flex items-center gap-2 text-slate-600">
							<input type="checkbox" bind:checked={rememberMe} class="rounded border-slate-300 text-[#1D63ED]" />
							<span>Ingat saya</span>
						</label>
						<button type="button" onclick={loginDemo} class="font-semibold text-[#1D63ED] hover:underline">
							Lupa password?
						</button>
					</div>
				{:else}
					<label class="flex items-start gap-2 text-xs text-slate-600">
						<input type="checkbox" bind:checked={agreeTerms} class="mt-0.5 rounded border-slate-300 text-[#1D63ED]" />
						<span>Saya menyetujui Syarat &amp; Ketentuan Takar.in</span>
					</label>
				{/if}

				<button
					type="submit"
					disabled={loading}
					class="w-full rounded-full bg-[#1D63ED] py-3 text-sm font-semibold text-white shadow-sm shadow-blue-500/20 transition-colors hover:bg-[#1752C7] disabled:opacity-60"
				>
					{loading ? 'Memproses...' : mode === 'login' ? 'Masuk' : 'Daftar Sekarang'}
				</button>
			</form>

			<div class="my-4 flex items-center gap-3 text-[11px] text-slate-400">
				<span class="h-px flex-1 bg-slate-200"></span>
				<span>atau</span>
				<span class="h-px flex-1 bg-slate-200"></span>
			</div>

			<button
				type="button"
				onclick={loginDemo}
				disabled={loading}
				class="w-full rounded-full border border-blue-200 bg-[#EFF6FF] py-3 text-xs font-bold text-[#1D63ED] transition-colors hover:bg-blue-100"
			>
				Masuk sebagai Akun Demo (1-Klik)
			</button>
		</div>

		<p class="text-center text-[11px] text-slate-400">
			Tim ctrlz · Takar.in Scope Guard
		</p>
	</div>

	<!-- Right Visual Column -->
	<div class="relative flex min-h-[360px] flex-col justify-end overflow-hidden bg-gradient-to-br from-[#0F172A] via-[#1E293B] to-[#1D63ED] p-8 text-white sm:p-12">
		<div class="pointer-events-none absolute -top-24 -right-24 h-80 w-80 rounded-full bg-blue-500/30 blur-3xl"></div>
		<div class="pointer-events-none absolute bottom-10 left-10 h-60 w-60 rounded-full bg-sky-400/20 blur-3xl"></div>

		<div class="relative z-10 max-w-md">
			<h2 class="text-3xl font-extrabold leading-tight sm:text-4xl">
				Cek dampak revisi sebelum membalas klien.
			</h2>
			<p class="mt-3 text-sm leading-relaxed text-blue-100/90">
				Deteksi permintaan di luar scope, hitung tarif Rate Card, dan tunggu ACC kamu sebelum pesan terkirim.
			</p>
			<div class="mt-6 flex flex-wrap gap-2.5">
				<span class="rounded-full bg-white px-4 py-1.5 font-mono text-xs font-bold text-slate-800 shadow-sm">
					CO-2026-001 <span class="text-[#1D63ED]">+Rp600.000</span>
				</span>
				<span class="rounded-full bg-white px-4 py-1.5 text-xs font-bold text-slate-800 shadow-sm">
					Kuota Revisi <span class="font-mono">2/2</span> Terjaga
				</span>
			</div>
		</div>
	</div>
</div>
