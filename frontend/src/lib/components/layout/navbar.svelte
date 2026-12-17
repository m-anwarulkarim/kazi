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
	import CountryFlag from '$lib/components/CountryFlag.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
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
		UtensilsCrossed,
		LayoutGrid,
		PlayCircle,
	} from 'lucide-svelte';
	import { t, i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import type { Locale } from '$lib/i18n/index.svelte.js';

	let showLocationModal = $state(false);
	let isMobileMenuOpen = $state(false);
	let isServicesOpen = $state(false);
	let isUtilityMenuOpen = $state(false);

	function closeAll() {
		isMobileMenuOpen = false;
		isServicesOpen = false;
		isUtilityMenuOpen = false;
	}

	let isCountryOpen = $state(false);
	let countryCloseTimer: ReturnType<typeof setTimeout> | undefined;
	function openCountryMenu() {
		clearTimeout(countryCloseTimer);
		isCountryOpen = true;
	}
	function closeCountryMenuSoon() {
		clearTimeout(countryCloseTimer);
		countryCloseTimer = setTimeout(() => (isCountryOpen = false), 180);
	}
	function selectNavCountry(code: string) {
		isCountryOpen = false;
		if (code === country.code) return;
		country.select(code);
		const picked = country.countries.find((c) => c.code === code);
		if (picked) {
			toast.success(`Switched country to ${picked.name}`, { duration: 1800 });
		}
	}

	const areaPillLabel = $derived.by(() => {
		const area = (userLocation.areaName || '').trim();
		if (area) return area;
		return t('select_delivery_location') || 'Select area';
	});

	const countryPillShort = $derived.by(() => {
		const cc = (country.code || 'BD').toUpperCase();
		return cc === 'GB' ? 'UK' : cc;
	});

	const LANGUAGES: { code: Locale; label: string; short: string }[] = [
		{ code: 'en', label: 'English', short: 'EN' },
		{ code: 'bn', label: 'Bangla', short: 'BN' },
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
					? 'Language changed to Bangla'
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
			if (isCountryOpen) isCountryOpen = false;
			if (isUtilityMenuOpen) isUtilityMenuOpen = false;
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

<!-- 1. Top Navbar Header (Pixel-Faithful AI Vibe Minimalist Nav — Light + Dark Parity) -->
<header class="sticky top-0 z-40 w-full bg-white/95 dark:bg-[#060D14]/95 backdrop-blur-md border-b border-slate-200/80 dark:border-slate-800/80 text-slate-900 dark:text-white transition-colors print:hidden">
	<div class="relative max-w-7xl mx-auto px-3 sm:px-6 lg:px-8 h-14 sm:h-16 flex items-center justify-between gap-2 sm:gap-4">
		<!-- Left: KAZI AI Brand + Location Pill + 3 Primary Links (Food, Rides, All Services) -->
		<div class="flex items-center gap-2.5 sm:gap-4 lg:gap-5 min-w-0">
			<!-- KAZI AI Brand Lockup -->
			<a href="/" onclick={closeAll} class="flex items-center gap-1.5 group shrink-0">
				<span class="text-xl font-black tracking-tight text-slate-900 dark:text-white leading-none">
					KAZI
				</span>
				<span class="inline-flex items-center justify-center px-2 py-0.5 rounded-lg bg-gradient-to-r from-indigo-500 via-sky-500 to-emerald-400 text-white text-[11px] font-extrabold tracking-wide shadow-[0_2px_10px_rgba(99,102,241,0.32)] group-hover:scale-105 transition-transform">
					AI
				</span>
			</a>

			<!-- Split Location + Hover/Click Country Switcher Pill with Live Emerald Dot -->
			{#if !page.url.pathname.startsWith('/merchant/register') && !page.url.pathname.startsWith('/merchant/login') && !page.url.pathname.startsWith('/auth/')}
				<div class="relative inline-flex items-center rounded-full border border-slate-200/90 dark:border-slate-700/80 bg-white dark:bg-slate-900 shadow-2xs shrink-0">
					<!-- Left: Click to pick/change delivery area -->
					<button
						type="button"
						onclick={() => {
							isServicesOpen = false;
							isUtilityMenuOpen = false;
							isCountryOpen = false;
							showLocationModal = true;
						}}
						title={`${areaPillLabel} — click to change location`}
						class="inline-flex items-center gap-1.5 pl-2.5 sm:pl-3 pr-2 py-1.5 rounded-l-full hover:bg-slate-50 dark:hover:bg-slate-800/80 text-xs font-semibold text-slate-700 dark:text-slate-200 transition-colors cursor-pointer max-w-[108px] sm:max-w-[140px]"
					>
						<MapPin class="w-3.5 h-3.5 text-slate-500 dark:text-emerald-400 shrink-0" />
						<span class="truncate">{areaPillLabel}</span>
					</button>

					<span class="w-px h-3.5 bg-slate-200 dark:bg-slate-700 shrink-0" aria-hidden="true"></span>

					<!-- Right: Hover (PC) or Click (Mobile/PC) to switch Country -->
					<div
						class="relative"
						role="presentation"
						onmouseenter={openCountryMenu}
						onmouseleave={closeCountryMenuSoon}
					>
						<button
							type="button"
							onclick={() => {
								isServicesOpen = false;
								isUtilityMenuOpen = false;
								isCountryOpen = !isCountryOpen;
							}}
							aria-haspopup="listbox"
							aria-expanded={isCountryOpen}
							title="Hover or click to switch country"
							class="inline-flex items-center gap-1 pl-2 pr-2.5 py-1.5 rounded-r-full hover:bg-emerald-50/70 dark:hover:bg-emerald-500/15 text-xs font-bold text-slate-800 dark:text-slate-100 transition-colors cursor-pointer"
						>
							<span>{countryPillShort}</span>
							<ChevronDown class="w-3 h-3 text-slate-400 shrink-0 transition-transform {isCountryOpen ? 'rotate-180' : ''}" />
						</button>

						{#if isCountryOpen}
							<div
								role="listbox"
								aria-label="Switch country"
								class="absolute left-0 sm:left-auto sm:right-0 top-full mt-2 w-56 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200/90 dark:border-slate-700/80 shadow-2xl py-1.5 z-50"
							>
								<div class="px-3 py-1.5 border-b border-slate-100 dark:border-slate-800">
									<span class="text-[10px] font-extrabold uppercase tracking-wider text-slate-400 dark:text-slate-500">
										Select Country
									</span>
								</div>
								<div class="max-h-64 overflow-y-auto py-1">
									{#each country.countries as c (c.code)}
										{@const active = country.code === c.code}
										<button
											type="button"
											role="option"
											aria-selected={active}
											onclick={() => selectNavCountry(c.code)}
											class="w-full flex items-center justify-between gap-2.5 px-3 py-2 text-xs font-semibold text-left transition-colors cursor-pointer {active
												? 'bg-emerald-50/90 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
												: 'text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800'}"
										>
											<span class="inline-flex items-center gap-2 min-w-0">
												<CountryFlag code={c.code} size="sm" />
												<span class="truncate">{c.name}</span>
											</span>
											<span class="inline-flex items-center gap-1.5 shrink-0">
												<span class="text-[10px] font-bold text-slate-400 dark:text-slate-500">
													{c.currency_code}
												</span>
												{#if active}
													<Check class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
												{/if}
											</span>
										</button>
									{/each}
								</div>
							</div>
						{/if}
					</div>

					<span class="pointer-events-none absolute -top-0.5 -right-0.5 w-2.5 h-2.5 rounded-full bg-emerald-500 ring-2 ring-white dark:ring-[#060D14]"></span>
				</div>
			{/if}

			<!-- Primary Desktop Links: Food, Rides, All Services -->
			<nav class="hidden lg:flex items-center gap-1 text-[13px] font-semibold" aria-label="Primary Navigation">
				<a
					href="/food"
					onclick={closeAll}
					class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl transition-colors whitespace-nowrap {isFoodActive
						? 'bg-slate-100 dark:bg-slate-800 text-slate-900 dark:text-white font-bold'
						: 'text-slate-600 hover:text-slate-900 hover:bg-slate-100/80 dark:text-slate-300 dark:hover:text-white dark:hover:bg-slate-800/70'}"
				>
					<UtensilsCrossed class="w-3.5 h-3.5" />
					<span>{t('food')}</span>
				</a>

				<a
					href="/rides"
					onclick={closeAll}
					class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl transition-colors whitespace-nowrap {isRidesActive
						? 'bg-slate-100 dark:bg-slate-800 text-slate-900 dark:text-white font-bold'
						: 'text-slate-600 hover:text-slate-900 hover:bg-slate-100/80 dark:text-slate-300 dark:hover:text-white dark:hover:bg-slate-800/70'}"
				>
					<Car class="w-3.5 h-3.5" />
					<span>{t('rides')}</span>
				</a>

				<!-- All Services Mega-Menu Trigger -->
				<button
					type="button"
					onclick={() => {
						isUtilityMenuOpen = false;
						isServicesOpen = !isServicesOpen;
					}}
					aria-expanded={isServicesOpen}
					class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl transition-colors cursor-pointer whitespace-nowrap {isServicesOpen
						? 'bg-slate-100 dark:bg-slate-800 text-slate-900 dark:text-white font-bold'
						: 'text-slate-600 hover:text-slate-900 hover:bg-slate-100/80 dark:text-slate-300 dark:hover:text-white dark:hover:bg-slate-800/70'}"
				>
					<LayoutGrid class="w-3.5 h-3.5" />
					<span>{t('all_services')}</span>
				</button>
			</nav>
		</div>

		<!-- Right: Order Food Pill + Reels Pill + Sign In + Circular Account/Preferences Button -->
		<div class="flex items-center gap-2 shrink-0">
			<!-- Active Group Order Live Pill (only when active) -->
			{#if groupOrder.savedSession}
				<a
					href="/group-orders/{groupOrder.savedSession.groupId}"
					onclick={closeAll}
					title={t('ui_active_group_order')}
					class="inline-flex relative items-center gap-1.5 px-2.5 h-9 rounded-full bg-emerald-500/15 hover:bg-emerald-500/25 border border-emerald-500/35 text-emerald-700 dark:text-emerald-300 text-xs font-bold transition-all shrink-0"
				>
					<Users class="w-3.5 h-3.5" />
					<span class="px-1.5 py-0.5 rounded-full bg-emerald-500 text-white text-[10px] font-black leading-none">
						{formatNumber(groupOrder.savedSession.itemCount ?? 0)}
					</span>
				</a>
			{/if}

			<!-- Cart / Shopping Bag (Always visible on Mobile & Desktop — replaces duplicate Order Food button on PC and sits left of Profile on Mobile) -->
			<a
				href="/cart"
				onclick={closeAll}
				title={t('cart')}
				aria-label={t('cart')}
				class="relative inline-flex items-center justify-center gap-1.5 w-9 h-9 md:w-auto md:px-3.5 md:py-1.5 rounded-full border border-emerald-200/90 dark:border-emerald-500/35 bg-emerald-50/90 hover:bg-emerald-100/90 dark:bg-emerald-500/15 dark:hover:bg-emerald-500/25 text-emerald-700 dark:text-emerald-300 text-[13px] font-semibold shadow-[0_2px_10px_-4px_rgba(16,185,129,0.28)] transition-all whitespace-nowrap shrink-0"
			>
				<ShoppingBag class="w-4 h-4 md:w-3.5 md:h-3.5" />
				<span class="hidden md:inline">{t('cart') || 'Cart'}</span>
				{#if cart.totalCount > 0}
					<span class="absolute -top-1 -right-1 md:static md:ml-0.5 min-w-[18px] h-[18px] px-1 rounded-full bg-emerald-600 text-white text-[10px] font-black flex items-center justify-center leading-none">
						{cart.totalCount > 99 ? '99+' : formatNumber(cart.totalCount)}
					</span>
				{/if}
			</a>

			<!-- Reels Crisp White Pill -->
			<a
				href="/reels"
				onclick={closeAll}
				class="hidden sm:inline-flex items-center gap-1.5 rounded-full border border-slate-200/90 dark:border-slate-700 bg-white hover:bg-slate-50 dark:bg-slate-900 dark:hover:bg-slate-800 px-3.5 py-1.5 text-[13px] font-semibold text-slate-700 dark:text-slate-200 shadow-2xs transition-all whitespace-nowrap shrink-0"
			>
				<PlayCircle class="w-3.5 h-3.5 text-slate-600 dark:text-slate-300" />
				<span>Reels</span>
			</a>

			<!-- Notifications Bell (when logged in) -->
			{#if auth.isLoggedIn}
				<div class="hidden md:inline-flex">
					<NotificationBell
						buttonClass="text-slate-600 hover:text-slate-900 hover:bg-slate-100 dark:text-slate-300 dark:hover:text-white dark:hover:bg-slate-800"
					/>
				</div>
			{/if}

			<!-- Primary Dark Sign In / Profile Button -->
			{#if auth.isLoggedIn}
				<a
					href="/profile"
					onclick={closeAll}
					class="hidden sm:inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-slate-900 hover:bg-slate-800 text-white dark:bg-white dark:hover:bg-slate-100 dark:text-slate-900 text-[13px] font-bold transition-colors shadow-xs whitespace-nowrap shrink-0"
				>
					<span class="max-w-[90px] truncate">
						{auth.user?.full_name?.split(' ')[0] || t('profile')}
					</span>
				</a>
			{:else}
				<a
					href="/auth/login"
					onclick={closeAll}
					class="hidden sm:inline-flex items-center justify-center px-4 py-2 rounded-xl bg-slate-900 hover:bg-slate-800 text-white dark:bg-white dark:hover:bg-slate-100 dark:text-slate-900 text-[13px] font-bold transition-colors shadow-xs whitespace-nowrap shrink-0"
				>
					{t('sign_in')}
				</a>
			{/if}

			<!-- Circular Account / Preferences Button (Far-right on both Mobile & Desktop; top hamburger menu removed since bottom nav handles mobile menu) -->
			<div class="relative shrink-0">
				<button
					type="button"
					onclick={() => {
						isServicesOpen = false;
						isUtilityMenuOpen = !isUtilityMenuOpen;
					}}
					aria-expanded={isUtilityMenuOpen}
					aria-label="Account, Theme & Preferences"
					title="Account, Theme, Country & Language"
					class="inline-flex items-center justify-center w-9 h-9 rounded-full border border-slate-200/90 dark:border-slate-700 bg-white hover:bg-slate-50 dark:bg-slate-900 dark:hover:bg-slate-800 text-slate-600 dark:text-slate-300 shadow-2xs transition-colors cursor-pointer"
				>
					<User class="w-4 h-4" />
				</button>

				{#if isUtilityMenuOpen}
					<button
						type="button"
						aria-label="Close preferences menu"
						onclick={() => (isUtilityMenuOpen = false)}
						class="fixed inset-0 z-40 cursor-default"
					></button>
					<div class="absolute right-0 top-full mt-2 z-50 w-64 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-3 shadow-xl space-y-3">
						<div class="flex items-center justify-between gap-2 pb-2 border-b border-slate-100 dark:border-slate-800">
							<span class="text-xs font-bold text-slate-500 dark:text-slate-400">Appearance</span>
							<PublicThemeSwitcher />
						</div>
						<div class="flex items-center justify-between gap-2 pb-2 border-b border-slate-100 dark:border-slate-800">
							<span class="text-xs font-bold text-slate-500 dark:text-slate-400">Market</span>
							<CountrySwitcher />
						</div>
						<div class="space-y-1.5 pb-2 border-b border-slate-100 dark:border-slate-800">
							<span class="text-xs font-bold text-slate-500 dark:text-slate-400">Language</span>
							<div class="grid grid-cols-2 gap-1">
								{#each LANGUAGES as lang (lang.code)}
									<button
										type="button"
										onclick={() => selectLanguage(lang.code)}
										class="flex items-center justify-between rounded-lg px-2.5 py-1.5 text-xs font-semibold cursor-pointer {i18n.locale === lang.code
											? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-300'
											: 'text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800'}"
									>
										<span>{lang.label}</span>
										{#if i18n.locale === lang.code}<Check class="w-3 h-3" />{/if}
									</button>
								{/each}
							</div>
						</div>
						<div class="flex flex-col gap-1">
							<a href="/cart" onclick={closeAll} class="flex items-center justify-between rounded-lg px-2.5 py-1.5 text-xs font-semibold text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800">
								<span class="inline-flex items-center gap-2"><ShoppingBag class="w-3.5 h-3.5" /> {t('cart')}</span>
								{#if cart.totalCount > 0}<span class="font-bold text-emerald-600">{formatNumber(cart.totalCount)}</span>{/if}
							</a>
							<a href={auth.isLoggedIn ? '/profile' : '/auth/login'} onclick={closeAll} class="flex items-center gap-2 rounded-lg px-2.5 py-1.5 text-xs font-semibold text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800">
								<User class="w-3.5 h-3.5" />
								<span>{auth.isLoggedIn ? t('profile') : t('sign_in')}</span>
							</a>
						</div>
					</div>
				{/if}
			</div>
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
		<div class="px-4 pt-4 pb-3 border-b border-slate-200/80 dark:border-white/10 space-y-3 shrink-0">
			<div class="flex items-center justify-between gap-2">
				<a href="/" onclick={closeAll} class="flex items-center gap-2 shrink-0">
					<div class="w-8 h-8 rounded-xl bg-[#5B4DFF] dark:bg-[#00EB79] text-white dark:text-[#071913] flex items-center justify-center shrink-0">
						<Flame class="w-4 h-4 stroke-[2.5]" />
					</div>
					<span class="text-lg font-black tracking-tight text-[#5B4DFF] dark:text-[#00EB79]">KAZI</span>
				</a>
				<button
					type="button"
					onclick={closeAll}
					class="w-8.5 h-8.5 rounded-xl text-slate-500 hover:text-slate-900 hover:bg-slate-100 dark:text-white/70 dark:hover:text-white dark:hover:bg-white/10 flex items-center justify-center cursor-pointer transition-colors shrink-0"
					aria-label="Close menu"
				>
					<X class="w-5 h-5" />
				</button>
			</div>

			<!-- Quick Language & Theme Controls (own row so nothing ever clips on 320px-360px screens) -->
			<div class="flex flex-wrap items-center justify-between gap-2">
				<button
					type="button"
					onclick={handleLanguageToggle}
					class="px-2.5 h-8.5 rounded-xl bg-slate-100 hover:bg-slate-200 dark:bg-white/10 dark:hover:bg-white/15 text-slate-800 dark:text-[#00EB79] text-xs font-bold flex items-center gap-1.5 cursor-pointer transition-colors shrink-0"
					title={i18n.isBangla ? 'Switch to English' : 'Switch to Bangla'}
				>
					<Globe class="w-3.5 h-3.5 text-slate-600 dark:text-slate-300" />
					<span>{i18n.isBangla ? 'English' : 'বাংলা (BN)'}</span>
				</button>
				<PublicThemeSwitcher variant="row" />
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
					{t('ui_country_currency')}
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
						<p class="text-xs font-bold text-slate-900 dark:text-white truncate">{userLocation.areaName || getCountryPlaceholders(country.code, country.current).area}</p>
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
