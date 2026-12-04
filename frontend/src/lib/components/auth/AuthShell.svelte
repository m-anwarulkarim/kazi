<script lang="ts">
	import type { Snippet } from 'svelte';
	import { page } from '$app/state';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { safeRedirect } from '$lib/auth/after-login';
	import LanguageSwitcher from '$lib/components/layout/language-switcher.svelte';
	import { Flame, Shield, Store, Bike, Crown, Sparkles, UtensilsCrossed, ShoppingBag, Pill } from 'lucide-svelte';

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
		{ id: 'login', href: `/auth/login${qs}`, label: t('password') },
		{ id: 'otp', href: `/auth/otp${qs}`, label: t('otp_code_4') },
		{ id: 'register', href: `/auth/register${qs}`, label: t('sign_up_5') }
	]);
</script>

<div class="relative flex min-h-[calc(100vh-140px)] items-center justify-center overflow-hidden px-4 sm:px-6 lg:px-8 py-10 sm:py-14">
	<div class="pointer-events-none absolute -left-24 -top-24 h-80 w-80 rounded-full bg-[#00EB79]/15 blur-3xl"></div>
	<div class="pointer-events-none absolute -bottom-24 -right-24 h-80 w-80 rounded-full bg-teal-500/15 blur-3xl"></div>

	<div class="relative w-full max-w-6xl mx-auto grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-12 items-center">
		<!-- Left Showcase Panel -->
		<section class="lg:col-span-6 space-y-6 order-2 lg:order-1">
			<div class="flex items-center justify-between gap-3">
				<a href="/" class="group inline-flex items-center gap-3">
					<span class="flex h-12 w-12 items-center justify-center rounded-2xl bg-[#00EB79] text-[#04110D] shadow-lg shadow-[#00EB79]/25 transition-transform group-hover:scale-105">
						<Flame class="h-6 w-6" aria-hidden="true" />
					</span>
					<span class="text-left">
						<span class="block text-xl font-black tracking-tight text-slate-900 dark:text-white">KAZI <span class="text-violet-600 dark:text-violet-400">SuperApp</span></span>
						<span class="block text-[11px] font-medium text-slate-500 dark:text-slate-400">{t('customer_account')}</span>
					</span>
				</a>
				<div class="shrink-0">
					<LanguageSwitcher variant="pill" />
				</div>
			</div>

			<div class="space-y-3">
				<div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-emerald-500/10 border border-emerald-500/25 text-emerald-700 dark:text-[#00EB79] text-xs font-bold">
					<Sparkles class="w-3.5 h-3.5" />
					<span>{bn ? 'এক অ্যাপেই প্রতিদিনের সব সেবা' : 'Everyday Essentials in One SuperApp'}</span>
				</div>
				<h2 class="text-3xl sm:text-4xl font-black tracking-tight text-slate-900 dark:text-white leading-[1.15]">
					{bn
						? 'খাবার, গ্রোসারি, ফার্মেসি ও রাইড — সবকিছু মুহূর্তে'
						: 'Food, Grocery, Pharmacy & Rides — delivered fast'}
				</h2>
				<p class="text-sm sm:text-base text-slate-600 dark:text-slate-400 leading-relaxed max-w-xl">
					{bn
						? 'আপনার এলাকার সেরা রেস্তোরাঁ, টার্বো মার্ট ও ভেরিফায়েড ফার্মেসি থেকে অর্ডার করুন এবং লাইভ ট্র্যাকিংয়ে সবসময় আপডেট থাকুন।'
						: 'Order from top local restaurants, Turbo Mart & verified pharmacies with live GPS tracking, wallet rewards and instant passkey login.'}
				</p>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
				<div class="p-4 rounded-2xl border border-slate-200/80 bg-white/80 dark:border-white/10 dark:bg-white/[0.04] space-y-1.5">
					<UtensilsCrossed class="w-5 h-5 text-amber-500" />
					<div class="text-xs font-bold text-slate-900 dark:text-white">{bn ? 'ফুড ও ক্লাউড কিচেন' : 'Food & Kitchens'}</div>
					<p class="text-[11px] text-slate-500 dark:text-slate-400 leading-snug">
						{bn ? 'গরম খাবার ও গ্রুপ অর্ডার সরাসরি বাসায়' : 'Fresh meals & group orders at your door'}
					</p>
				</div>
				<div class="p-4 rounded-2xl border border-slate-200/80 bg-white/80 dark:border-white/10 dark:bg-white/[0.04] space-y-1.5">
					<ShoppingBag class="w-5 h-5 text-emerald-500" />
					<div class="text-xs font-bold text-slate-900 dark:text-white">{bn ? 'গ্রোসারি ও টার্বো মার্ট' : 'Grocery & Turbo'}</div>
					<p class="text-[11px] text-slate-500 dark:text-slate-400 leading-snug">
						{bn ? 'দৈনন্দিন বাজার দ্রুততম সময়ে ডেলিভারি' : 'Daily essentials delivered in minutes'}
					</p>
				</div>
				<div class="p-4 rounded-2xl border border-slate-200/80 bg-white/80 dark:border-white/10 dark:bg-white/[0.04] space-y-1.5">
					<Pill class="w-5 h-5 text-cyan-500" />
					<div class="text-xs font-bold text-slate-900 dark:text-white">{bn ? 'ফার্মেসি ও হেলথ' : 'Pharmacy & Care'}</div>
					<p class="text-[11px] text-slate-500 dark:text-slate-400 leading-snug">
						{bn ? 'প্রেসক্রিপশন আপলোড ও আসল ওষুধ' : 'Upload prescription & genuine meds'}
					</p>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
				<div class="rounded-2xl border border-slate-200 bg-gradient-to-r from-amber-500/10 via-emerald-500/10 to-teal-500/10 p-4 dark:border-white/[0.08]">
					<p class="text-xs font-black text-slate-900 dark:text-white">{t('join_the_kazi_partner_network')}</p>
					<div class="mt-2.5 grid grid-cols-2 gap-2">
						<a href="/merchant/register" class="flex items-center justify-center gap-1.5 rounded-xl border border-amber-500/30 bg-amber-500/15 p-2.5 text-[11px] font-bold text-amber-900 hover:bg-amber-500/25 dark:text-amber-200">
							<Store class="h-3.5 w-3.5" aria-hidden="true" />{t('become_a_merchant')}
						</a>
						<a href="/rider/register" class="flex items-center justify-center gap-1.5 rounded-xl border border-emerald-500/30 bg-emerald-500/15 p-2.5 text-[11px] font-bold text-emerald-900 hover:bg-emerald-500/25 dark:text-emerald-200">
							<Bike class="h-3.5 w-3.5" aria-hidden="true" />{t('become_a_rider')}
						</a>
					</div>
				</div>

				<div class="rounded-2xl border border-slate-200 bg-white p-4 dark:border-white/[0.08] dark:bg-white/[0.03]">
					<p class="flex items-center gap-1.5 text-xs font-bold text-slate-700 dark:text-slate-300">
						<Shield class="h-3.5 w-3.5 text-violet-500" aria-hidden="true" />{t('partner_or_admin_signin')}
					</p>
					<div class="mt-2.5 grid grid-cols-3 gap-1.5 text-center text-[11px] font-bold text-slate-700 dark:text-slate-300">
						<a href="/merchant/login" class="rounded-xl border border-slate-200/80 bg-slate-50 p-2 hover:border-amber-400 dark:border-white/10 dark:bg-white/[0.04]"><Store class="mx-auto mb-0.5 h-3.5 w-3.5 text-amber-500" aria-hidden="true" />{t('comm_type_merchant')}</a>
						<a href="/rider/login" class="rounded-xl border border-slate-200/80 bg-slate-50 p-2 hover:border-emerald-400 dark:border-white/10 dark:bg-white/[0.04]"><Bike class="mx-auto mb-0.5 h-3.5 w-3.5 text-emerald-500" aria-hidden="true" />{t('ord_rider_assigned_label')}</a>
						<a href="/admin/login" class="rounded-xl border border-slate-200/80 bg-slate-50 p-2 hover:border-violet-400 dark:border-white/10 dark:bg-white/[0.04]"><Crown class="mx-auto mb-0.5 h-3.5 w-3.5 text-violet-500" aria-hidden="true" />{t('admin')}</a>
					</div>
				</div>
			</div>
		</section>

		<!-- Right Auth Card -->
		<section class="lg:col-span-6 order-1 lg:order-2 w-full max-w-md mx-auto lg:ml-auto lg:mr-0">
			{#if redirect}
				<p class="mb-4 rounded-xl border border-amber-200 bg-amber-50 px-3 py-2 text-center text-xs font-semibold text-amber-800 dark:border-amber-500/20 dark:bg-amber-500/10 dark:text-amber-300" role="status">
					{t('please_sign_in_to_open_that_page')}
				</p>
			{/if}

			<div class="rounded-3xl border border-slate-200 bg-white p-6 shadow-sm dark:border-white/[0.08] dark:bg-white/[0.04] sm:p-8">
				<nav class="mb-6 flex gap-1.5 rounded-2xl border border-slate-200/60 bg-slate-100 p-1.5 dark:border-white/[0.06] dark:bg-white/[0.06]" aria-label={t('account_options')}>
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

			<p class="mt-4 text-center text-xs text-slate-500 dark:text-slate-400">
				<a href="/" class="font-medium transition-colors hover:text-violet-600 dark:hover:text-violet-400">{t('back_to_home_6')}</a>
			</p>
		</section>
	</div>
</div>
