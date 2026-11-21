<script lang="ts">
	import type { Snippet } from 'svelte';
	import { page } from '$app/state';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { safeRedirect } from '$lib/auth/after-login';
	import LanguageSwitcher from '$lib/components/layout/language-switcher.svelte';
	import { Flame, Shield, Store, Bike, Crown } from 'lucide-svelte';

	interface Props {
		active: 'login' | 'otp' | 'register';
		title: string;
		subtitle: string;
		children: Snippet;
	}

	let { active, title, subtitle, children }: Props = $props();

	const bn = $derived(i18n.isBangla);
	const redirect = $derived(safeRedirect(page.url.searchParams.get('redirect')));
	const qs = $derived(redirect ? `?redirect=${encodeURIComponent(redirect)}` : '');

	const tabs = $derived([
		{ id: 'login', href: `/auth/login${qs}`, label: bn ? 'পাসওয়ার্ড' : 'Password' },
		{ id: 'otp', href: `/auth/otp${qs}`, label: bn ? 'OTP কোড' : 'OTP code' },
		{ id: 'register', href: `/auth/register${qs}`, label: bn ? 'নতুন অ্যাকাউন্ট' : 'Sign up' }
	]);
</script>

<div class="relative flex min-h-[calc(100vh-140px)] items-center justify-center overflow-hidden px-4 py-10 sm:py-16">
	<div class="pointer-events-none absolute -left-24 -top-24 h-80 w-80 rounded-full bg-[#00EB79]/15 blur-3xl"></div>
	<div class="pointer-events-none absolute -bottom-24 -right-24 h-80 w-80 rounded-full bg-teal-500/15 blur-3xl"></div>

	<div class="relative w-full max-w-md">
		<div class="mb-6 flex items-center justify-between gap-3">
			<a href="/" class="group inline-flex items-center gap-3">
				<span class="flex h-12 w-12 items-center justify-center rounded-2xl bg-[#00EB79] text-[#04110D] shadow-lg shadow-[#00EB79]/25 transition-transform group-hover:scale-105">
					<Flame class="h-6 w-6" aria-hidden="true" />
				</span>
				<span class="text-left">
					<span class="block text-xl font-black tracking-tight text-slate-900 dark:text-white">KAZI <span class="text-violet-600 dark:text-violet-400">SuperApp</span></span>
					<span class="block text-[11px] font-medium text-slate-500 dark:text-slate-400">{bn ? 'কাস্টমার অ্যাকাউন্ট' : 'Customer account'}</span>
				</span>
			</a>
			<div class="shrink-0">
				<LanguageSwitcher variant="pill" />
			</div>
		</div>
		{#if redirect}
			<p class="mb-4 rounded-xl border border-amber-200 bg-amber-50 px-3 py-2 text-center text-xs font-semibold text-amber-800 dark:border-amber-500/20 dark:bg-amber-500/10 dark:text-amber-300" role="status">
				{bn ? 'এই পেজে যেতে আগে লগইন করুন' : 'Please sign in to open that page'}
			</p>
		{/if}

		<div class="rounded-3xl border border-slate-200 bg-white p-6 shadow-sm dark:border-white/[0.08] dark:bg-white/[0.04] sm:p-8">
			<nav class="mb-6 flex gap-1.5 rounded-2xl border border-slate-200/60 bg-slate-100 p-1.5 dark:border-white/[0.06] dark:bg-white/[0.06]" aria-label={bn ? 'অ্যাকাউন্টের ধরন' : 'Account options'}>
				{#each tabs as tab (tab.id)}
					<a
						href={tab.href}
						aria-current={active === tab.id ? 'page' : undefined}
						class="flex-1 rounded-xl py-2 text-center text-xs font-bold transition-all focus:outline-none focus-visible:ring-2 focus-visible:ring-violet-500 {active === tab.id
							? 'bg-white text-slate-900 shadow-sm dark:bg-violet-600 dark:text-white'
							: 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-white'}"
					>
						{tab.label}
					</a>
				{/each}
			</nav>

			<div class="mb-5 space-y-1 text-center">
				<h1 class="text-lg font-black text-slate-900 dark:text-white">{title}</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400">{subtitle}</p>
			</div>

			{@render children()}
		</div>

		<div class="mt-6 rounded-2xl border border-slate-200 bg-gradient-to-r from-amber-500/10 via-emerald-500/10 to-teal-500/10 p-4 text-center dark:border-white/[0.08]">
			<p class="text-xs font-black text-slate-900 dark:text-white">{bn ? 'কাজী পার্টনার নেটওয়ার্কে যুক্ত হোন' : 'Join the KAZI partner network'}</p>
			<div class="mt-2.5 grid grid-cols-2 gap-2.5">
				<a href="/merchant/onboarding" class="flex items-center justify-center gap-2 rounded-xl border border-amber-500/30 bg-amber-500/15 p-3 text-xs font-bold text-amber-900 hover:bg-amber-500/25 dark:text-amber-200">
					<Store class="h-4 w-4" aria-hidden="true" />{bn ? 'মার্চেন্ট হোন' : 'Become a merchant'}
				</a>
				<a href="/rider/onboarding" class="flex items-center justify-center gap-2 rounded-xl border border-emerald-500/30 bg-emerald-500/15 p-3 text-xs font-bold text-emerald-900 hover:bg-emerald-500/25 dark:text-emerald-200">
					<Bike class="h-4 w-4" aria-hidden="true" />{bn ? 'রাইডার হোন' : 'Become a rider'}
				</a>
			</div>
		</div>

		<div class="mt-4 rounded-2xl border border-slate-200 bg-white p-4 text-center dark:border-white/[0.08] dark:bg-white/[0.03]">
			<p class="flex items-center justify-center gap-1.5 text-xs font-bold text-slate-700 dark:text-slate-300">
				<Shield class="h-3.5 w-3.5 text-violet-500" aria-hidden="true" />{bn ? 'পার্টনার বা অ্যাডমিন লগইন?' : 'Partner or admin sign-in?'}
			</p>
			<div class="mt-2.5 grid grid-cols-3 gap-2 text-[11px] font-bold text-slate-700 dark:text-slate-300">
				<a href="/merchant/login" class="rounded-xl border border-slate-200/80 bg-slate-50 p-2.5 hover:border-amber-400 dark:border-white/10 dark:bg-white/[0.04]"><Store class="mx-auto mb-1 h-4 w-4 text-amber-500" aria-hidden="true" />{bn ? 'মার্চেন্ট' : 'Merchant'}</a>
				<a href="/rider/login" class="rounded-xl border border-slate-200/80 bg-slate-50 p-2.5 hover:border-emerald-400 dark:border-white/10 dark:bg-white/[0.04]"><Bike class="mx-auto mb-1 h-4 w-4 text-emerald-500" aria-hidden="true" />{bn ? 'রাইডার' : 'Rider'}</a>
				<a href="/admin/login" class="rounded-xl border border-slate-200/80 bg-slate-50 p-2.5 hover:border-violet-400 dark:border-white/10 dark:bg-white/[0.04]"><Crown class="mx-auto mb-1 h-4 w-4 text-violet-500" aria-hidden="true" />{bn ? 'অ্যাডমিন' : 'Admin'}</a>
			</div>
		</div>

		<p class="mt-5 text-center text-xs text-slate-500 dark:text-slate-400">
			<a href="/" class="font-medium transition-colors hover:text-violet-600 dark:hover:text-violet-400">{bn ? '← হোমপেজে ফিরুন' : '← Back to home'}</a>
		</p>
	</div>
</div>
