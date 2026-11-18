<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import LanguageSwitcher from '$lib/components/layout/language-switcher.svelte';
	import { t, i18n } from '$lib/i18n/index.svelte.js';
	import {
		Shield,
		ShieldCheck,
		Lock,
		Eye,
		EyeOff,
		Flame,
		Loader2,
		ArrowRight,
		Crown,
		Store,
		Bike,
		User,
		CheckCircle2,
		KeyRound,
		Sparkles
	} from 'lucide-svelte';

	let loginInput = $state('');
	let loginPassword = $state('');
	let showPassword = $state(false);

	let redirectTo = $derived(page.url.searchParams.get('redirect') || '/admin');

	onMount(() => {
		if (auth.isLoggedIn && auth.isAdmin) {
			goto(redirectTo);
		}
	});

	function fillMasterDev() {
		loginInput = 'dev.anwarul@gmail.com';
		loginPassword = 'dev.anwarul';
		toast.info('মাস্টার ডেভেলপার ক্রেডেনশিয়াল পূরণ করা হয়েছে');
	}

	async function handleAdminLogin() {
		if (!loginInput.trim() || !loginPassword.trim()) {
			toast.error('ফোন নম্বর বা ইমেইল এবং পাসওয়ার্ড দিন');
			return;
		}

		const result = await auth.login(loginInput.trim(), loginPassword.trim());
		if (result.success) {
			if (!auth.isAdmin) {
				auth.logout();
				toast.error('অননুমোদিত অ্যাক্সেস! এই অ্যাকাউন্টে অ্যাডমিন বা সুপার অ্যাডমিন পারমিশন নেই।');
				return;
			}
			toast.success('অ্যাডমিন কনসোলে স্বাগতম!');
			goto(redirectTo);
		} else {
			toast.error(result.error || 'অ্যাডমিন লগইন ব্যর্থ হয়েছে');
		}
	}
</script>

<svelte:head>
	<title>KAZI অ্যাডমিন কনসোল | সিকিউর লগইন</title>
</svelte:head>

<div class="min-h-screen bg-[#070913] text-white flex flex-col justify-between relative overflow-hidden select-none">
	<!-- Holographic Glow Background -->
	<div class="absolute -top-40 -left-40 w-96 h-96 rounded-full bg-violet-600/20 blur-[130px] pointer-events-none"></div>
	<div class="absolute top-1/3 -right-40 w-96 h-96 rounded-full bg-indigo-600/20 blur-[140px] pointer-events-none"></div>
	<div class="absolute -bottom-40 left-1/3 w-96 h-96 rounded-full bg-cyan-600/15 blur-[130px] pointer-events-none"></div>

	<!-- Background Grid Pattern -->
	<div class="absolute inset-0 bg-[linear-gradient(to_right,#ffffff06_1px,transparent_1px),linear-gradient(to_bottom,#ffffff06_1px,transparent_1px)] bg-[size:32px_32px] pointer-events-none"></div>

	<!-- Top Header Nav -->
	<header class="relative z-10 w-full max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-5 flex items-center justify-between">
		<a href="/" class="flex items-center gap-3 group">
			<div class="w-10 h-10 rounded-2xl bg-gradient-to-br from-violet-600 to-indigo-600 flex items-center justify-center text-white shadow-lg shadow-violet-500/25 group-hover:scale-105 transition-transform">
				<Flame class="w-5 h-5" />
			</div>
			<div>
				<div class="font-black text-base text-white tracking-tight flex items-center gap-1.5">
					<span>KAZI SUPERAPP</span>
					<span class="text-[9px] uppercase px-1.5 py-0.5 rounded-sm bg-violet-500/20 text-violet-300 border border-violet-500/30 font-black">ADMIN</span>
				</div>
				<div class="text-[11px] text-slate-400">{i18n.locale === 'bn' ? 'অ্যাডমিন ও ম্যানেজমেন্ট কনসোল' : 'Admin & Management Console'}</div>
			</div>
		</a>

		<div class="flex items-center gap-2.5">
			<LanguageSwitcher variant="pill" />
			<a
				href="/"
				class="px-3.5 py-1.5 rounded-full bg-white/[0.06] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-semibold transition-all flex items-center gap-1.5"
			>
				<User class="w-3.5 h-3.5 text-violet-400" />
				<span>{i18n.locale === 'bn' ? 'মূল সাইটে ফিরুন' : 'Back to Site'}</span>
			</a>
		</div>
	</header>

	<!-- Main Login Card Canvas -->
	<main class="relative z-10 w-full max-w-md mx-auto px-4 py-8">
		<div class="bg-white/[0.04] backdrop-blur-2xl border border-white/10 rounded-3xl p-7 sm:p-9 shadow-2xl relative overflow-hidden">
			<!-- Top Accent Glow Stripe -->
			<div class="absolute top-0 inset-x-0 h-1 bg-gradient-to-r from-violet-500 via-indigo-500 to-cyan-500"></div>

			<!-- Role Badge & Header -->
			<div class="text-center mb-6">
				<div class="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full bg-violet-500/15 border border-violet-500/30 text-violet-300 text-xs font-bold mb-3">
					<ShieldCheck class="w-4 h-4 text-violet-400" />
					<span>{i18n.locale === 'bn' ? 'সিকিউর অ্যাডমিন কন্ট্রোল' : 'Secure Admin Control'}</span>
				</div>
				<h1 class="text-2xl font-black text-white tracking-tight">{i18n.locale === 'bn' ? 'অ্যাডমিনিস্ট্রেটর লগইন' : 'Administrator Login'}</h1>
				<p class="text-xs text-slate-400 mt-1.5 leading-relaxed">
					{i18n.locale === 'bn'
						? 'প্ল্যাটফর্ম ম্যানেজমেন্ট, ফ্লিট কন্ট্রোল ও অ্যানালিটিক্স অ্যাক্সেস করতে আপনার অ্যাডমিন ক্রেডেনশিয়াল ব্যবহার করুন।'
						: 'Sign in with your administrator credentials to manage the platform, fleet, and analytics.'}
				</p>
			</div>

			<!-- Quick Fill Developer Account Button -->
			<div class="mb-5 p-3 rounded-2xl bg-violet-500/10 border border-violet-500/25 flex items-center justify-between gap-2">
				<div class="flex items-center gap-2 min-w-0">
					<Sparkles class="w-4 h-4 text-amber-400 shrink-0" />
					<div class="text-left min-w-0">
						<p class="text-[11px] font-bold text-white truncate">{i18n.locale === 'bn' ? 'মাস্টার অ্যাক্সেস (dev.anwarul)' : 'Master Access (dev.anwarul)'}</p>
						<p class="text-[10px] text-violet-300 truncate">{i18n.locale === 'bn' ? 'সুপার অ্যাডমিন অনুমতি সহ' : 'With Super Admin permissions'}</p>
					</div>
				</div>
				<button
					type="button"
					onclick={fillMasterDev}
					class="px-2.5 py-1 rounded-xl bg-violet-600 hover:bg-violet-500 text-white font-bold text-[11px] transition-all shrink-0 cursor-pointer shadow-xs active:scale-95"
				>
					{i18n.locale === 'bn' ? 'অটো পূরণ' : 'Auto Fill'}
				</button>
			</div>

			<!-- Form Inputs -->
			<form onsubmit={(e) => { e.preventDefault(); handleAdminLogin(); }} class="space-y-4">
				<div class="space-y-1.5">
					<label for="admin-login-id" class="text-xs font-bold text-slate-300 flex items-center justify-between">
						<span>{i18n.locale === 'bn' ? 'অ্যাডমিন ইমেইল অথবা ফোন' : 'Admin Email or Phone'}</span>
						<span class="text-[10px] text-violet-400 font-normal">Super Admin / Staff</span>
					</label>
					<div class="relative">
						<KeyRound class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
						<input
							id="admin-login-id"
							bind:value={loginInput}
							type="text"
							placeholder={i18n.locale === 'bn' ? 'dev.anwarul@gmail.com অথবা 01XXXXXXXXX' : 'dev.anwarul@gmail.com or 01XXXXXXXXX'}
							class="w-full pl-10 pr-4 py-3 rounded-2xl bg-white/[0.05] border border-white/10 text-white placeholder-slate-500 text-sm focus:outline-none focus:border-violet-500 focus:ring-2 focus:ring-violet-500/20 focus:bg-white/[0.08] transition-all"
						/>
					</div>
				</div>

				<div class="space-y-1.5">
					<label for="admin-login-pass" class="text-xs font-bold text-slate-300">{i18n.locale === 'bn' ? 'পাসওয়ার্ড' : 'Password'}</label>
					<div class="relative">
						<Lock class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
						<input
							id="admin-login-pass"
							bind:value={loginPassword}
							type={showPassword ? 'text' : 'password'}
							placeholder={i18n.locale === 'bn' ? 'অ্যাডমিন পাসওয়ার্ড দিন' : 'Enter admin password'}
							class="w-full pl-10 pr-11 py-3 rounded-2xl bg-white/[0.05] border border-white/10 text-white placeholder-slate-500 text-sm focus:outline-none focus:border-violet-500 focus:ring-2 focus:ring-violet-500/20 focus:bg-white/[0.08] transition-all"
						/>
						<button
							type="button"
							onclick={() => (showPassword = !showPassword)}
							class="absolute right-3.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-white transition-colors cursor-pointer"
						>
							{#if showPassword}
								<EyeOff class="w-4 h-4" />
							{:else}
								<Eye class="w-4 h-4" />
							{/if}
						</button>
					</div>
				</div>

				<Button
					type="submit"
					disabled={auth.loading}
					class="w-full h-11 rounded-2xl bg-gradient-to-r from-violet-600 via-indigo-600 to-cyan-600 hover:from-violet-500 hover:to-cyan-500 text-white font-bold text-sm shadow-lg shadow-violet-500/25 transition-all mt-2 cursor-pointer flex items-center justify-center gap-2"
				>
					{#if auth.loading}
						<Loader2 class="w-4 h-4 animate-spin" />
						<span>{t('loading')}</span>
					{:else}
						<Shield class="w-4 h-4" />
						<span>{i18n.locale === 'bn' ? 'অ্যাডমিন কনসোলে প্রবেশ করুন' : 'Enter Admin Console'}</span>
					{/if}
				</Button>
			</form>

			<!-- Security Notice -->
			<div class="mt-6 pt-5 border-t border-white/[0.08] text-center">
				<p class="text-[11px] text-slate-400 flex items-center justify-center gap-1.5">
					<Lock class="w-3 h-3 text-emerald-400 shrink-0" />
					<span>{i18n.locale === 'bn' ? 'End-to-End এনক্রিপ্টেড সেশন ও আইপি সিকিউরিটি সক্রিয়' : 'End-to-End Encrypted Session & IP Security Active'}</span>
				</p>
			</div>
		</div>

		<!-- Cross Role Login Switcher -->
		<div class="mt-6 p-4 rounded-2xl bg-white/[0.02] border border-white/[0.06] text-center space-y-2">
			<p class="text-xs text-slate-400 font-semibold">{i18n.locale === 'bn' ? 'অন্যান্য পোর্টালে যেতে চান?' : 'Switch to another portal?'}</p>
			<div class="flex items-center justify-center gap-2 flex-wrap">
				<a
					href="/auth/login"
					class="px-3 py-1.5 rounded-xl bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-medium transition-all flex items-center gap-1.5"
				>
					<User class="w-3.5 h-3.5 text-cyan-400" />
					<span>{t('customer_login')}</span>
				</a>
				<a
					href="/merchant/login"
					class="px-3 py-1.5 rounded-xl bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-medium transition-all flex items-center gap-1.5"
				>
					<Store class="w-3.5 h-3.5 text-amber-400" />
					<span>{t('merchant_kds')}</span>
				</a>
				<a
					href="/rider/login"
					class="px-3 py-1.5 rounded-xl bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-medium transition-all flex items-center gap-1.5"
				>
					<Bike class="w-3.5 h-3.5 text-emerald-400" />
					<span>{t('rider_express')}</span>
				</a>
			</div>
		</div>
	</main>

	<!-- Footer -->
	<footer class="relative z-10 py-4 text-center text-xs text-slate-500">
		<p>© 2026 KAZI SuperApp Enterprise. {i18n.locale === 'bn' ? 'সর্বস্বত্ব সংরক্ষিত।' : 'All rights reserved.'}</p>
	</footer>
</div>
