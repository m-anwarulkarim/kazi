<script lang="ts">
	import { cart } from '$lib/stores/cart.svelte';
	import { groupOrder } from '$lib/stores/group-order.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import LocationModal from '$lib/components/layout/location-modal.svelte';
	import SearchModal from '$lib/components/layout/search-modal.svelte';
	import NavbarMegaMenu from '$lib/components/layout/navbar-mega-menu.svelte';
	import NotificationBell from '$lib/components/shared/notification-bell.svelte';
	import { searchModal } from '$lib/stores/search-modal.svelte';
	import PublicThemeSwitcher from '$lib/components/shared/public-theme-switcher.svelte';
	import CountrySwitcher from '$lib/components/shared/country-switcher.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { page } from '$app/state';
	import { toast } from 'svelte-sonner';
	import {
		ShoppingBag,
		Users,
		MapPin,
		Search,
		User,
		ChevronDown,
		ChevronUp,
		Store,
		Zap,
		Package,
		Flame,
		Sparkles,
		Headphones,
		Receipt,
		Menu,
		X,
		Globe,
		Check,
		Layers,
		Car,
		Wallet,
		Trophy,
		Gift,
		HeartPulse,
		Briefcase,
		Bike,
	} from 'lucide-svelte';
	import { t, i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import type { Locale } from '$lib/i18n/index.svelte.js';

	let showLocationModal = $state(false);
	let isMobileMenuOpen = $state(false);
	let isServicesOpen = $state(false);

	function closeAll() {
		isMobileMenuOpen = false;
		isServicesOpen = false;
	}

	const LANGUAGES: { code: Locale; label: string; short: string }[] = [
		{ code: 'en', label: 'English', short: 'EN' },
		{ code: 'bn', label: 'বাংলা', short: 'বাং' },
		{ code: 'ar', label: 'العربية', short: 'عربي' },
		{ code: 'zh', label: '中文', short: '中文' }
	];
	let isLangOpen = $state(false);
	let langCloseTimer: ReturnType<typeof setTimeout> | undefined;
	function openLangMenu() {
		clearTimeout(langCloseTimer);
		isLangOpen = true;
	}
	function closeLangMenuSoon() {
		clearTimeout(langCloseTimer);
		langCloseTimer = setTimeout(() => (isLangOpen = false), 150);
	}
	function selectLanguage(code: Locale) {
		isLangOpen = false;
		if (code === i18n.locale) return;
		i18n.setLocale(code);
		announceLanguage(code);
	}

	function handleLanguageToggle() {
		announceLanguage(i18n.toggleLocale());
	}

	function announceLanguage(next: Locale) {
		const msg =
			next === 'en'
				? 'Language switched to English'
				: next === 'bn'
					? 'ভাষা পরিবর্তন করা হয়েছে: বাংলা'
					: next === 'ar'
						? 'تم التبديل إلى العربية (RTL)'
						: '语言已切换为简体中文';
		toast.success(msg, {
			duration: 1500
		});
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape') {
			if (isServicesOpen) isServicesOpen = false;
			if (isMobileMenuOpen) isMobileMenuOpen = false;
			if (isLangOpen) isLangOpen = false;
		}
		if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
			e.preventDefault();
			isServicesOpen = false;
			searchModal.toggle();
		}
	}

	// Lock body scroll when mobile drawer is open
	$effect(() => {
		if (typeof document !== 'undefined') {
			document.body.style.overflow = isMobileMenuOpen ? 'hidden' : '';
		}
		return () => {
			if (typeof document !== 'undefined') {
				document.body.style.overflow = '';
			}
		};
	});

	// Active route states
	const isBn = $derived(i18n.locale === 'bn');
	const isHomeActive = $derived(page.url.pathname === '/');
	const isRidesActive = $derived(page.url.pathname.startsWith('/rides'));
	const isFoodActive = $derived(
		page.url.pathname.startsWith('/food') ||
			page.url.pathname.startsWith('/restaurants')
	);
	const isMartActive = $derived(
		page.url.pathname.startsWith('/turbo-mart') ||
			page.url.pathname.startsWith('/grocery') ||
			page.url.searchParams.get('type') === 'GROCERY_MART'
	);
	const isCartActive = $derived(page.url.pathname.startsWith('/cart'));
	const isOrdersActive = $derived(page.url.pathname.startsWith('/orders'));
</script>

<svelte:window onkeydown={handleKeydown} />

<!-- 1. Top Navbar Header (Dual Mode: Crisp Classic Light | Obsidian-Emerald Dark) -->
<header class="sticky top-0 z-40 w-full bg-white/95 dark:bg-[#071913]/98 backdrop-blur-md border-b border-slate-200/80 dark:border-white/10 text-slate-900 dark:text-white transition-colors print:hidden">
	<div class="relative max-w-7xl mx-auto px-3 sm:px-6 lg:px-8 h-14 sm:h-16 flex items-center justify-between gap-2 sm:gap-4">
		<!-- Left: KAZI Brand Logo + Horizontal Primary Nav Links -->
		<div class="flex items-center gap-4 lg:gap-8 shrink-0">
			<!-- KAZI Brand Logo -->
			<a href="/" onclick={closeAll} class="flex items-center gap-2 group shrink-0">
				<div class="w-8 h-8 rounded-xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 dark:from-[#00EB79] dark:to-[#00EB79] text-white dark:text-[#071913] flex items-center justify-center shadow-sm shadow-[#5B4DFF]/25 dark:shadow-[#00EB79]/25 group-hover:scale-105 transition-transform">
					<Flame class="w-4.5 h-4.5 stroke-[2.5]" />
				</div>
				<span class="text-xl font-black tracking-tight text-[#5B4DFF] dark:text-[#00EB79] leading-none shrink-0">
					KAZI
				</span>
			</a>

			<!-- Primary Desktop Links -->
			<nav class="hidden lg:flex items-center gap-1 text-[14px] font-semibold" aria-label="Primary Navigation">
				<a
					href="/rides"
					onclick={() => (isServicesOpen = false)}
					class="px-3.5 py-2 rounded-xl transition-colors whitespace-nowrap {isRidesActive
						? 'text-[#5B4DFF] bg-[#5B4DFF]/10 dark:bg-transparent dark:text-[#00EB79]'
						: 'text-slate-700 hover:text-[#5B4DFF] hover:bg-slate-100/80 dark:text-white/95 dark:hover:text-[#00EB79] dark:hover:bg-transparent'}"
				>
					{t('rides')}
				</a>

				<a
					href="/food"
					onclick={() => (isServicesOpen = false)}
					class="px-3.5 py-2 rounded-xl transition-colors whitespace-nowrap {isFoodActive
						? 'text-[#5B4DFF] bg-[#5B4DFF]/10 dark:bg-transparent dark:text-[#00EB79]'
						: 'text-slate-700 hover:text-[#5B4DFF] hover:bg-slate-100/80 dark:text-white/95 dark:hover:text-[#00EB79] dark:hover:bg-transparent'}"
				>
					{t('food')}
				</a>

				<a
					href="/turbo-mart"
					onclick={() => (isServicesOpen = false)}
					class="px-3.5 py-2 rounded-xl transition-colors whitespace-nowrap {isMartActive
						? 'text-[#5B4DFF] bg-[#5B4DFF]/10 dark:bg-transparent dark:text-[#00EB79]'
						: 'text-slate-700 hover:text-[#5B4DFF] hover:bg-slate-100/80 dark:text-white/95 dark:hover:text-[#00EB79] dark:hover:bg-transparent'}"
				>
					{t('turbo_mart')}
				</a>

				<!-- All Services Mega-Menu Trigger -->
				<button
					type="button"
					onclick={() => (isServicesOpen = !isServicesOpen)}
					aria-expanded={isServicesOpen}
					class="inline-flex items-center gap-2 px-3.5 py-2 rounded-xl transition-all cursor-pointer whitespace-nowrap {isServicesOpen
						? 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-[#0C3D2E] dark:text-white'
						: 'text-slate-700 hover:text-[#5B4DFF] hover:bg-slate-100/80 dark:text-white/95 dark:hover:text-[#00EB79] dark:hover:bg-white/5'}"
				>
					<Layers class="w-4 h-4 {isServicesOpen ? 'text-[#5B4DFF] dark:text-[#00EB79]' : 'text-slate-500 dark:text-white/80'}" />
					<span>{t('all_services')}</span>
					{#if isServicesOpen}
						<ChevronUp class="w-3.5 h-3.5 text-[#5B4DFF] dark:text-white/90" />
					{:else}
						<ChevronDown class="w-3.5 h-3.5 text-slate-500 dark:text-white/75" />
					{/if}
				</button>
			</nav>
		</div>

		<!-- Right: Utility Icons + Get App / AI Pill + Sign In Button + Location + Theme + Language -->
		<div class="flex items-center gap-1 sm:gap-1.5 shrink-0">
			<!-- Search Trigger (Ctrl K - Desktop/Tablet) -->
			<button
				type="button"
				onclick={() => {
					isServicesOpen = false;
					searchModal.open();
				}}
				title="{t('search')} (Ctrl+K)"
				aria-label={t('search')}
				class="hidden sm:inline-flex items-center justify-center w-8 h-8 sm:w-9 sm:h-9 rounded-xl text-slate-600 hover:text-[#5B4DFF] hover:bg-slate-100 dark:text-white/80 dark:hover:text-[#00EB79] dark:hover:bg-white/10 transition-colors cursor-pointer shrink-0"
			>
				<Search class="w-4 h-4" />
			</button>

			<!-- Active Group Order Live Pill -->
			{#if groupOrder.savedSession}
				<a
					href="/group-orders/{groupOrder.savedSession.groupId}"
					onclick={() => (isServicesOpen = false)}
					title={i18n.isBangla ? 'সক্রিয় গ্রুপ অর্ডার' : 'Active Group Order'}
					class="inline-flex relative items-center gap-1.5 px-2.5 h-9 rounded-xl bg-emerald-500/15 hover:bg-emerald-500/25 border border-emerald-500/35 text-emerald-700 dark:text-[#00EB79] text-xs font-black transition-all shrink-0"
				>
					<span class="w-2 h-2 rounded-full bg-emerald-500 animate-ping absolute top-1.5 left-1.5 opacity-75"></span>
					<Users class="w-3.5 h-3.5 relative z-10" />
					<span class="hidden sm:inline">{i18n.isBangla ? 'গ্রুপ' : 'Group'}</span>
					<span class="px-1.5 py-0.5 rounded-full bg-emerald-500 text-slate-950 text-[10px] font-black leading-none">
						{formatNumber(groupOrder.savedSession.itemCount ?? 0)}
					</span>
				</a>
			{/if}

			<!-- Cart Trigger (Desktop) -->
			<a
				href="/cart"
				onclick={() => (isServicesOpen = false)}
				title={t('cart')}
				aria-label={t('cart')}
				class="hidden sm:inline-flex relative items-center justify-center w-9 h-9 rounded-xl text-slate-600 hover:text-[#5B4DFF] hover:bg-slate-100 dark:text-white/80 dark:hover:text-[#00EB79] dark:hover:bg-white/10 transition-colors shrink-0"
			>
				<ShoppingBag class="w-4 h-4" />
				{#if cart.totalCount > 0}
					<span class="absolute -top-0.5 -right-0.5 min-w-[17px] h-[17px] px-1 rounded-full bg-[#5B4DFF] dark:bg-[#00EB79] text-white dark:text-[#071913] text-[10px] font-black flex items-center justify-center shadow-xs">
						{cart.totalCount > 99 ? '99+' : formatNumber(cart.totalCount)}
					</span>
				{/if}
			</a>

			<!-- Notifications Bell (Desktop, when logged in) -->
			{#if auth.isLoggedIn}
				<div class="hidden md:inline-flex">
					<NotificationBell
						buttonClass="text-slate-600 hover:text-[#5B4DFF] hover:bg-slate-100 dark:text-white/80 dark:hover:text-[#00EB79] dark:hover:bg-white/10"
					/>
				</div>
			{/if}

			<!-- Accent Pill CTA -->
			<a
				href="/ai/assistant"
				onclick={() => (isServicesOpen = false)}
				class="hidden xl:inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-[#5B4DFF]/10 hover:bg-[#5B4DFF]/15 text-[#5B4DFF] dark:bg-[#0B3828] dark:hover:bg-[#104C37] dark:text-[#00EB79] text-[13px] font-bold transition-colors whitespace-nowrap shrink-0"
			>
				<Sparkles class="w-3.5 h-3.5" />
				<span>AI</span>
			</a>

			<!-- Primary Pill CTA: Sign In / Account -->
			{#if auth.isLoggedIn}
				<a
					href="/profile"
					onclick={() => (isServicesOpen = false)}
					class="hidden sm:inline-flex items-center gap-2 px-4 py-2 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white dark:bg-white dark:hover:bg-slate-100 dark:text-[#071913] text-[13px] font-bold transition-colors shadow-xs whitespace-nowrap shrink-0"
				>
					<User class="w-3.5 h-3.5 text-white dark:text-[#071913]" />
					<span class="max-w-[90px] truncate">
						{auth.user?.full_name?.split(' ')[0] || t('profile')}
					</span>
				</a>
			{:else}
				<a
					href="/auth/login"
					onclick={() => (isServicesOpen = false)}
					class="hidden sm:inline-flex items-center justify-center px-5 py-2 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white dark:bg-white dark:hover:bg-slate-100 dark:text-[#071913] text-[13px] font-bold transition-colors shadow-xs whitespace-nowrap shrink-0"
				>
					{t('sign_in')}
				</a>
			{/if}

			<!-- Country Flag & Delivery Location Selector -->
			<button
				type="button"
				onclick={() => {
					isServicesOpen = false;
					showLocationModal = true;
				}}
				title={userLocation.areaName || (t('select_delivery_location'))}
				class="inline-flex items-center gap-1 sm:gap-1.5 px-1.5 sm:px-2.5 py-1.5 sm:py-2 rounded-xl hover:bg-slate-100 dark:hover:bg-white/10 transition-colors cursor-pointer shrink-0"
			>
				{#if (userLocation.countryCode || country.code) === 'GB'}
					<span class="w-5 h-3.5 rounded-[3px] overflow-hidden inline-flex items-stretch shrink-0 ring-1 ring-black/10 dark:ring-white/20 relative bg-[#012169]">
						<svg viewBox="0 0 60 42" class="w-full h-full" xmlns="http://www.w3.org/2000/svg">
							<rect width="60" height="42" fill="#012169"/>
							<line x1="0" y1="0" x2="60" y2="42" stroke="white" stroke-width="7"/>
							<line x1="60" y1="0" x2="0" y2="42" stroke="white" stroke-width="7"/>
							<line x1="0" y1="0" x2="60" y2="42" stroke="#C8102E" stroke-width="4"/>
							<line x1="60" y1="0" x2="0" y2="42" stroke="#C8102E" stroke-width="4"/>
							<rect x="24" y="0" width="12" height="42" fill="white"/>
							<rect x="0" y="15" width="60" height="12" fill="white"/>
							<rect x="26" y="0" width="8" height="42" fill="#C8102E"/>
							<rect x="0" y="17" width="60" height="8" fill="#C8102E"/>
						</svg>
					</span>
				{:else if (userLocation.countryCode || country.code) === 'US'}
					<span class="w-5 h-3.5 rounded-[3px] overflow-hidden inline-flex items-stretch shrink-0 ring-1 ring-black/10 dark:ring-white/20 relative">
						<span class="w-[40%] h-full bg-[#3C3B6E] inline-flex items-center justify-center">
							<span class="w-1 h-1 rounded-full bg-white block"></span>
						</span>
						<span class="w-[60%] h-full flex flex-col">
							<span class="flex-1 bg-[#B22234]"></span>
							<span class="flex-1 bg-white"></span>
							<span class="flex-1 bg-[#B22234]"></span>
							<span class="flex-1 bg-white"></span>
							<span class="flex-1 bg-[#B22234]"></span>
						</span>
					</span>
				{:else}
					<span class="w-5 h-3.5 rounded-[3px] overflow-hidden inline-flex items-center justify-center bg-[#006A4E] shrink-0 ring-1 ring-black/10 dark:ring-white/20">
						<span class="w-2 h-2 rounded-full bg-[#F42A41] -ml-0.5"></span>
					</span>
				{/if}
				<span class="hidden 2xl:inline text-xs font-semibold text-slate-700 dark:text-white/90 max-w-[100px] truncate">
					{userLocation.areaName || (t('select_delivery_location'))}
				</span>
				<ChevronDown class="w-3.5 h-3.5 text-slate-500 dark:text-white/75" />
			</button>

			<!-- Theme switcher: one button, all themes in a hover/click popover -->
			<PublicThemeSwitcher class="hidden lg:block" />

			<!-- Active Market / Country Switcher (BD / GB / US) -->
			<div class="hidden md:inline-flex items-center">
				<CountrySwitcher />
			</div>

			<!-- Global Currency & Accessibility Center -->
			<a
				href="/global"
				title="Currency, RTL, Offline PWA & Accessibility"
				aria-label="Global Currency & Accessibility Settings"
				class="hidden md:inline-flex items-center gap-1 px-2 py-1.5 rounded-xl border border-slate-200/80 dark:border-white/15 text-[11px] font-extrabold text-slate-700 dark:text-white/90 hover:bg-slate-100 dark:hover:bg-white/10 transition-colors shrink-0"
			>
				<span>{i18n.currency}</span>
			</a>

			<!-- Language picker: hover (or click/tap) to open, pick a language -->
			<div
				class="relative shrink-0"
				role="presentation"
				onmouseenter={openLangMenu}
				onmouseleave={closeLangMenuSoon}
				onfocusin={openLangMenu}
				onfocusout={closeLangMenuSoon}
			>
				<button
					type="button"
					onclick={() => (isLangOpen = !isLangOpen)}
					aria-haspopup="listbox"
					aria-expanded={isLangOpen}
					aria-label="Select language"
					class="inline-flex items-center gap-1 sm:gap-1.5 px-2 sm:px-2.5 py-1.5 sm:py-2 rounded-xl text-slate-700 hover:text-[#5B4DFF] hover:bg-slate-100 dark:text-white dark:hover:text-[#00EB79] dark:hover:bg-white/10 text-xs sm:text-[13px] font-bold transition-colors cursor-pointer"
				>
					<Globe class="w-3.5 h-3.5 sm:w-4 sm:h-4 text-slate-500 dark:text-white/85" />
					<span class="font-bold tracking-wide">{LANGUAGES.find((l) => l.code === i18n.locale)?.short ?? 'EN'}</span>
				</button>
				{#if isLangOpen}
					<ul
						role="listbox"
						aria-label="Language"
						class="absolute end-0 top-full mt-1 z-50 min-w-36 py-1 rounded-xl border border-slate-200 bg-white shadow-lg dark:border-white/15 dark:bg-[#0b1f1a]"
					>
						{#each LANGUAGES as lang (lang.code)}
							<li role="option" aria-selected={i18n.locale === lang.code}>
								<button
									type="button"
									onclick={() => selectLanguage(lang.code)}
									class="w-full flex items-center justify-between gap-3 px-3 py-2 text-[13px] font-semibold text-start cursor-pointer transition-colors {i18n.locale === lang.code
										? 'text-[#5B4DFF] bg-slate-100 dark:text-[#00EB79] dark:bg-white/10'
										: 'text-slate-700 hover:bg-slate-100 dark:text-white/90 dark:hover:bg-white/10'}"
								>
									<span>{lang.label}</span>
									{#if i18n.locale === lang.code}<Check class="w-3.5 h-3.5 shrink-0" aria-hidden="true" />{/if}
								</button>
							</li>
						{/each}
					</ul>
				{/if}
			</div>

			<!-- Mobile Hamburger Trigger (< lg) -->
			<button
				type="button"
				onclick={() => (isMobileMenuOpen = !isMobileMenuOpen)}
				class="lg:hidden inline-flex items-center justify-center w-8 h-8 sm:w-9 sm:h-9 rounded-xl text-slate-700 hover:bg-slate-100 dark:text-white dark:hover:bg-white/10 transition-colors cursor-pointer shrink-0"
				aria-label="Toggle navigation menu"
			>
				{#if isMobileMenuOpen}
					<X class="w-5 h-5" />
				{:else}
					<Menu class="w-5 h-5" />
				{/if}
			</button>
		</div>
	</div>

	<!-- Full-Width All Services Mega-Menu Dropdown -->
	<NavbarMegaMenu open={isServicesOpen} onClose={() => (isServicesOpen = false)} />
</header>

<!-- 2. Mobile Slide-Over Drawer (< lg, Dual Light & Obsidian-Emerald Dark) -->
{#if isMobileMenuOpen}
	<div
		class="lg:hidden fixed inset-0 z-50 bg-black/55 backdrop-blur-xs animate-in fade-in duration-200"
		onclick={closeAll}
		aria-hidden="true"
	></div>

	<aside
		class="lg:hidden fixed top-0 bottom-0 right-0 z-50 w-80 max-w-[85vw] bg-white dark:bg-[#071913] text-slate-900 dark:text-white shadow-2xl flex flex-col border-l border-slate-200 dark:border-white/10 animate-in slide-in-from-right duration-200"
		aria-label="Mobile Navigation Drawer"
	>
		<!-- Drawer Header -->
		<div class="p-4 border-b border-slate-200/80 dark:border-white/10 flex items-center justify-between">
			<a href="/" onclick={closeAll} class="flex items-center gap-2">
				<div class="w-8 h-8 rounded-xl bg-[#5B4DFF] dark:bg-[#00EB79] text-white dark:text-[#071913] flex items-center justify-center">
					<Flame class="w-4 h-4 stroke-[2.5]" />
				</div>
				<span class="text-lg font-black tracking-tight text-[#5B4DFF] dark:text-[#00EB79]">KAZI</span>
			</a>
			<div class="flex items-center gap-2">
				<!-- Language Toggle inside Drawer -->
				<button
					type="button"
					onclick={handleLanguageToggle}
					class="px-2.5 h-8.5 rounded-xl bg-slate-100 hover:bg-slate-200 dark:bg-white/10 dark:hover:bg-white/15 text-slate-800 dark:text-[#00EB79] text-xs font-bold flex items-center gap-1.5 cursor-pointer transition-colors"
					title={i18n.isBangla ? 'Switch to English' : 'বাংলায় পরিবর্তন করুন'}
				>
					<Globe class="w-3.5 h-3.5 text-slate-600 dark:text-slate-300" />
					<span>{i18n.isBangla ? 'EN' : 'বাং'}</span>
				</button>
				<!-- Theme row inside drawer: all themes fit, no popover needed -->
				<PublicThemeSwitcher variant="row" />
				<button
					type="button"
					onclick={closeAll}
					class="w-8.5 h-8.5 rounded-xl text-slate-500 hover:text-slate-900 hover:bg-slate-100 dark:text-white/70 dark:hover:text-white dark:hover:bg-white/10 flex items-center justify-center cursor-pointer transition-colors"
					aria-label="Close menu"
				>
					<X class="w-5 h-5" />
				</button>
			</div>
		</div>

		<!-- User / Auth Card -->
		<div class="p-4 border-b border-slate-200/80 dark:border-white/10 bg-slate-50/80 dark:bg-white/[0.03]">
			{#if auth.isLoggedIn}
				<div class="flex items-center justify-between gap-3">
					<div class="flex items-center gap-3 min-w-0">
						<div class="w-10 h-10 rounded-xl bg-[#5B4DFF]/15 dark:bg-[#0B3828] text-[#5B4DFF] dark:text-[#00EB79] font-black flex items-center justify-center text-sm shrink-0">
							{auth.user?.full_name?.charAt(0) || 'K'}
						</div>
						<div class="min-w-0">
							<p class="text-sm font-bold text-slate-900 dark:text-white truncate">{auth.user?.full_name || t('profile')}</p>
							<p class="text-xs text-slate-500 dark:text-white/60 truncate">{auth.user?.phone || ''}</p>
						</div>
					</div>
					<a href="/profile" onclick={closeAll} class="px-3 py-1.5 rounded-lg bg-[#5B4DFF]/10 dark:bg-[#0B3828] text-[#5B4DFF] dark:text-[#00EB79] text-xs font-bold shrink-0">
						{t('profile')}
					</a>
				</div>
			{:else}
				<div class="flex items-center justify-between gap-3">
					<div>
						<p class="text-xs font-bold text-slate-900 dark:text-white">{t('welcome_kazi')}</p>
						<p class="text-[11px] text-slate-500 dark:text-white/60 mt-0.5">{t('login_to_order')}</p>
					</div>
					<a href="/auth/login" onclick={closeAll} class="px-4 py-2 rounded-xl bg-[#5B4DFF] dark:bg-white text-white dark:text-[#071913] text-xs font-bold shrink-0">
						{t('sign_in')}
					</a>
				</div>
			{/if}
		</div>

		<!-- Scrollable Mobile Links -->
		<div class="flex-1 overflow-y-auto p-4 space-y-5">
			<!-- Active Market / Country Switcher in Mobile Drawer -->
			<div class="flex items-center justify-between gap-2 px-3 py-2 rounded-xl bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/10">
				<span class="text-xs font-bold text-slate-700 dark:text-white/80 flex items-center gap-1.5">
					<Globe class="w-3.5 h-3.5 text-[#5B4DFF] dark:text-[#00EB79]" />
					{i18n.isBangla ? 'দেশ ও মুদ্রা' : 'Country & Currency'}
				</span>
				<CountrySwitcher />
			</div>

			<!-- Delivery Location Card -->
			<button
				type="button"
				onclick={() => {
					closeAll();
					showLocationModal = true;
				}}
				class="w-full p-3 rounded-xl bg-slate-50 hover:bg-slate-100 border border-slate-200 dark:bg-white/5 dark:hover:bg-white/10 dark:border-white/10 flex items-center justify-between gap-2 text-left cursor-pointer"
			>
				<div class="flex items-center gap-2.5 min-w-0">
					<MapPin class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0" />
					<div class="min-w-0">
						<p class="text-[10px] text-slate-500 dark:text-white/50">{t('delivery_address')}</p>
						<p class="text-xs font-bold text-slate-900 dark:text-white truncate">{userLocation.areaName || (t('dhanmondi_dhaka'))}</p>
					</div>
				</div>
				<span class="text-[11px] font-bold text-[#5B4DFF] dark:text-[#00EB79] shrink-0">{t('change')}</span>
			</button>

			<!-- Search Trigger in Mobile Drawer -->
			<button
				type="button"
				onclick={() => {
					closeAll();
					searchModal.open();
				}}
				class="w-full p-2.5 rounded-xl bg-slate-50 hover:bg-slate-100 border border-slate-200 dark:bg-white/5 dark:hover:bg-white/10 dark:border-white/10 flex items-center gap-2.5 text-left text-xs font-semibold text-slate-700 dark:text-white/80 cursor-pointer transition-colors"
			>
				<Search class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0" />
				<span>{t('search')}...</span>
			</button>

			<!-- Core Services -->
			<div class="space-y-2.5">
				<h4 class="text-[11px] font-bold uppercase tracking-wider text-[#5B4DFF] dark:text-[#00EB79]">
					{t('services')}
				</h4>
				<div class="grid grid-cols-2 gap-2">
					<a href="/rides" onclick={closeAll} class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 hover:bg-[#5B4DFF]/10 text-slate-800 dark:bg-white/5 dark:hover:bg-[#0B3828] dark:text-white text-xs font-semibold">
						<Car class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0" />
						<span>{t('rides')}</span>
					</a>
					<a href="/food" onclick={closeAll} class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 hover:bg-[#5B4DFF]/10 text-slate-800 dark:bg-white/5 dark:hover:bg-[#0B3828] dark:text-white text-xs font-semibold">
						<Store class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0" />
						<span>{t('food')}</span>
					</a>
					<a href="/turbo-mart" onclick={closeAll} class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 hover:bg-[#5B4DFF]/10 text-slate-800 dark:bg-white/5 dark:hover:bg-[#0B3828] dark:text-white text-xs font-semibold">
						<Zap class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0" />
						<span>{t('turbo_mart')}</span>
					</a>
					<a href="/parcel" onclick={closeAll} class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 hover:bg-[#5B4DFF]/10 text-slate-800 dark:bg-white/5 dark:hover:bg-[#0B3828] dark:text-white text-xs font-semibold">
						<Package class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0" />
						<span>{t('parcel')}</span>
					</a>
					<a href="/pharmacy" onclick={closeAll} class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 hover:bg-[#5B4DFF]/10 text-slate-800 dark:bg-white/5 dark:hover:bg-[#0B3828] dark:text-white text-xs font-semibold">
						<HeartPulse class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0" />
						<span>{t('pharmacy')}</span>
					</a>
					<a href="/services" onclick={closeAll} class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 hover:bg-[#5B4DFF]/10 text-slate-800 dark:bg-white/5 dark:hover:bg-[#0B3828] dark:text-white text-xs font-semibold">
						<Sparkles class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79] shrink-0" />
						<span>{t('services')}</span>
					</a>
				</div>
			</div>

			<!-- Account & More -->
			<div class="space-y-1.5">
				<h4 class="text-[11px] font-bold uppercase tracking-wider text-[#5B4DFF] dark:text-[#00EB79] pb-1">
					{t('account_rewards')}
				</h4>
				<a href="/wallet" onclick={closeAll} class="flex items-center gap-3 px-3 py-2 rounded-xl hover:bg-slate-100 dark:hover:bg-white/5 text-sm font-semibold text-slate-800 dark:text-white/90">
					<Wallet class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79]" /> <span>{t('kazi_pay')}</span>
				</a>
				<a href="/orders" onclick={closeAll} class="flex items-center gap-3 px-3 py-2 rounded-xl hover:bg-slate-100 dark:hover:bg-white/5 text-sm font-semibold text-slate-800 dark:text-white/90">
					<Receipt class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79]" /> <span>{t('my_orders')}</span>
				</a>
				<a href="/rewards/games" onclick={closeAll} class="flex items-center gap-3 px-3 py-2 rounded-xl hover:bg-slate-100 dark:hover:bg-white/5 text-sm font-semibold text-slate-800 dark:text-white/90">
					<Trophy class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79]" /> <span>{t('rewards')}</span>
				</a>
				<a href="/referrals" onclick={closeAll} class="flex items-center gap-3 px-3 py-2 rounded-xl hover:bg-slate-100 dark:hover:bg-white/5 text-sm font-semibold text-slate-800 dark:text-white/90">
					<Gift class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79]" /> <span>{t('refer_earn')}</span>
				</a>
				<a href="/support" onclick={closeAll} class="flex items-center gap-3 px-3 py-2 rounded-xl hover:bg-slate-100 dark:hover:bg-white/5 text-sm font-semibold text-slate-800 dark:text-white/90">
					<Headphones class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79]" /> <span>{t('247_support')}</span>
				</a>
			</div>

			<!-- Partners -->
			<div class="space-y-1.5 pt-2 border-t border-slate-200 dark:border-white/10">
				<h4 class="text-[11px] font-bold uppercase tracking-wider text-[#5B4DFF] dark:text-[#00EB79] pb-1">
					{t('for_partners_5')}
				</h4>
				<a href="/corporate" onclick={closeAll} class="flex items-center gap-3 px-3 py-2 rounded-xl hover:bg-slate-100 dark:hover:bg-white/5 text-sm font-semibold text-slate-800 dark:text-white/90">
					<Briefcase class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79]" /> <span>KAZI for Business</span>
				</a>
				<a href="/merchant/login" onclick={closeAll} class="flex items-center gap-3 px-3 py-2 rounded-xl hover:bg-slate-100 dark:hover:bg-white/5 text-sm font-semibold text-slate-800 dark:text-white/90">
					<Store class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79]" /> <span>{t('merchant_portal')}</span>
				</a>
				<a href="/rider/login" onclick={closeAll} class="flex items-center gap-3 px-3 py-2 rounded-xl hover:bg-slate-100 dark:hover:bg-white/5 text-sm font-semibold text-slate-800 dark:text-white/90">
					<Bike class="w-4 h-4 text-[#5B4DFF] dark:text-[#00EB79]" /> <span>{t('rider_portal')}</span>
				</a>
			</div>
		</div>
	</aside>
{/if}

<!-- 3. Mobile Sticky Bottom Navigation Bar (< lg) -->
<nav
	class="lg:hidden fixed bottom-0 inset-x-0 z-40 bg-white/95 dark:bg-[#071913]/98 backdrop-blur-md border-t border-slate-200 dark:border-white/10 shadow-[0_-4px_20px_rgba(0,0,0,0.08)] dark:shadow-[0_-4px_20px_rgba(0,0,0,0.25)] px-2 pt-1.5 pb-[max(0.4rem,env(safe-area-inset-bottom))] flex items-center justify-around select-none print:hidden"
	aria-label="Mobile Navigation"
>
	<a
		href="/"
		onclick={closeAll}
		class="flex flex-col items-center justify-center py-1 px-2.5 rounded-xl transition-colors min-w-[56px] {isHomeActive
			? 'text-[#5B4DFF] dark:text-[#00EB79]'
			: 'text-slate-500 hover:text-slate-900 dark:text-white/65 dark:hover:text-white'}"
	>
		<Flame class="w-5 h-5 {isHomeActive ? 'stroke-[2.5]' : 'stroke-[1.8]'}" />
		<span class="text-[10px] font-bold mt-1 tracking-tight">{t('home')}</span>
	</a>

	<a
		href="/food"
		onclick={closeAll}
		class="flex flex-col items-center justify-center py-1 px-2.5 rounded-xl transition-colors min-w-[56px] {isFoodActive
			? 'text-[#5B4DFF] dark:text-[#00EB79]'
			: 'text-slate-500 hover:text-slate-900 dark:text-white/65 dark:hover:text-white'}"
	>
		<Store class="w-5 h-5 {isFoodActive ? 'stroke-[2.5]' : 'stroke-[1.8]'}" />
		<span class="text-[10px] font-bold mt-1 tracking-tight">{t('food')}</span>
	</a>

	<a
		href="/cart"
		onclick={closeAll}
		class="relative flex flex-col items-center justify-center py-1 px-2.5 rounded-xl transition-colors min-w-[56px] {isCartActive
			? 'text-[#5B4DFF] dark:text-[#00EB79]'
			: 'text-slate-500 hover:text-slate-900 dark:text-white/65 dark:hover:text-white'}"
	>
		<div class="relative">
			<ShoppingBag class="w-5 h-5 {isCartActive ? 'stroke-[2.5]' : 'stroke-[1.8]'}" />
			{#if cart.totalCount > 0}
				<span class="absolute -top-1.5 -right-2 min-w-[17px] h-[17px] px-1 rounded-full bg-[#5B4DFF] dark:bg-[#00EB79] text-white dark:text-[#071913] text-[9px] font-black flex items-center justify-center ring-2 ring-white dark:ring-[#071913]">
					{cart.totalCount > 99 ? '99+' : formatNumber(cart.totalCount)}
				</span>
			{/if}
		</div>
		<span class="text-[10px] font-bold mt-1 tracking-tight">{t('cart')}</span>
	</a>

	<a
		href="/orders"
		onclick={closeAll}
		class="flex flex-col items-center justify-center py-1 px-2.5 rounded-xl transition-colors min-w-[56px] {isOrdersActive
			? 'text-[#5B4DFF] dark:text-[#00EB79]'
			: 'text-slate-500 hover:text-slate-900 dark:text-white/65 dark:hover:text-white'}"
	>
		<Receipt class="w-5 h-5 {isOrdersActive ? 'stroke-[2.5]' : 'stroke-[1.8]'}" />
		<span class="text-[10px] font-bold mt-1 tracking-tight">{t('orders')}</span>
	</a>

	<button
		type="button"
		onclick={() => (isMobileMenuOpen = !isMobileMenuOpen)}
		class="flex flex-col items-center justify-center py-1 px-2.5 rounded-xl transition-colors min-w-[56px] cursor-pointer {isMobileMenuOpen
			? 'text-[#5B4DFF] dark:text-[#00EB79]'
			: 'text-slate-500 hover:text-slate-900 dark:text-white/65 dark:hover:text-white'}"
		aria-label={t('menu')}
	>
		<Menu class="w-5 h-5 {isMobileMenuOpen ? 'stroke-[2.5]' : 'stroke-[1.8]'}" />
		<span class="text-[10px] font-bold mt-1 tracking-tight">{t('menu')}</span>
	</button>
</nav>

<!-- Location Modal Dialog -->
<LocationModal bind:isOpen={showLocationModal} />

<!-- Search Modal Dialog -->
<SearchModal
	bind:isOpen={searchModal.isOpen}
	bind:searchQuery={searchModal.searchQuery}
	restaurants={searchModal.restaurants}
	dishes={searchModal.dishes}
	onSelectKeyword={(kw) => searchModal.selectKeyword(kw)}
/>
