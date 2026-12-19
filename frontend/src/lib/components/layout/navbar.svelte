<script lang="ts">
	import { onMount } from 'svelte';
	import { cart } from '$lib/stores/cart.svelte';
	import { cartDrawer } from '$lib/stores/cart-drawer.svelte';
	import { groupOrder } from '$lib/stores/group-order.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { searchModal } from '$lib/stores/search-modal.svelte';
	import { navbarIntent } from '$lib/stores/navbar-intent.svelte';
	import { getPublicSettings } from '$lib/utils/public-settings';
	import LocationModal from '$lib/components/layout/location-modal.svelte';
	import SearchModal from '$lib/components/layout/search-modal.svelte';
	import NavbarMegaMenu from '$lib/components/layout/navbar-mega-menu.svelte';
	import NavbarLocationCountry from '$lib/components/layout/navbar-location-country.svelte';
	import NavbarDynamicCta from '$lib/components/layout/navbar-dynamic-cta.svelte';
	import NavbarMobileDrawer from '$lib/components/layout/navbar-mobile-drawer.svelte';
	import NavbarBottomTabs from '$lib/components/layout/navbar-bottom-tabs.svelte';
	import NotificationBell from '$lib/components/shared/notification-bell.svelte';
	import PublicThemeSwitcher from '$lib/components/shared/public-theme-switcher.svelte';
	import CountrySwitcher from '$lib/components/shared/country-switcher.svelte';
	import { page } from '$app/state';
	import { toast } from 'svelte-sonner';
	import { t, i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import type { Locale } from '$lib/i18n/index.svelte.js';
	import {
		Briefcase, Car, Check, Clock, Gift, Globe, HeartPulse, LayoutGrid, Package, PlayCircle,
		ShoppingBag, ShoppingBasket, Sparkles, User, Users, Utensils, UtensilsCrossed, Wallet, X, Zap
	} from 'lucide-svelte';

	const NAV_ICONS: Record<string, any> = {
		UtensilsCrossed, Zap, ShoppingBasket, HeartPulse, Car, Package,
		Utensils, Sparkles, Clock, Briefcase, Gift, Wallet, Globe
	};

	let isServicesOpen = $state(false);
	let isMobileMenuOpen = $state(false);
	let isUtilityMenuOpen = $state(false);
	let isCountryOpen = $state(false);
	let showLocationModal = $state(false);

	const LANGUAGES: { code: Locale; label: string; short: string }[] = [
		{ code: 'en', label: 'English', short: 'EN' },
		{ code: 'bn', label: 'Bangla', short: 'BN' },
		{ code: 'ar', label: 'العربية', short: 'عربي' },
		{ code: 'zh', label: '中文', short: '中文' }
	];

	function closeAll() { isServicesOpen = false; isMobileMenuOpen = false; isUtilityMenuOpen = false; isCountryOpen = false; }
	function selectLanguage(code: Locale) { if (code !== i18n.locale) { i18n.setLocale(code); announceLanguage(code); } }
	function handleLanguageToggle() { announceLanguage(i18n.toggleLocale()); }
	function announceLanguage(next: Locale) {
		const msg = next === 'en' ? 'Language switched to English' : next === 'bn' ? 'Language changed to Bangla'
			: next === 'ar' ? 'تم التبديل إلى العربية (RTL)' : '语言已切换为简体中文';
		toast.success(msg, { duration: 1500 });
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape') closeAll();
		if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
			e.preventDefault();
			isServicesOpen = false;
			searchModal.toggle();
		}
	}

	$effect(() => {
		if (typeof document !== 'undefined') {
			document.body.style.overflow = isMobileMenuOpen ? 'hidden' : '';
		}
		return () => {
			if (typeof document !== 'undefined') document.body.style.overflow = '';
		};
	});

	onMount(() => {
		void getPublicSettings().then((data) => {
			const ui = data?.['ui'] as Record<string, unknown> | undefined;
			if (ui && typeof ui.navbar_mode === 'string') {
				navbarIntent.setNavbarMode(ui.navbar_mode);
			}
		});
		const onModeEvent = (ev: Event) => {
			const detail = (ev as CustomEvent<{ mode?: string }>).detail;
			if (detail?.mode) navbarIntent.setNavbarMode(detail.mode);
		};
		window.addEventListener('kazi:navbar-mode-changed', onModeEvent);
		return () => window.removeEventListener('kazi:navbar-mode-changed', onModeEvent);
	});

	const isHomeActive = $derived(page.url.pathname === '/');
	const isRidesActive = $derived(page.url.pathname.startsWith('/rides'));
	const isFoodActive = $derived(
		page.url.pathname.startsWith('/food') || page.url.pathname.startsWith('/restaurants')
	);
	const isCartActive = $derived(page.url.pathname.startsWith('/cart'));
	const isOrdersActive = $derived(page.url.pathname.startsWith('/orders'));

	const hideLocationPill = $derived(
		page.url.pathname.startsWith('/merchant/register') ||
			page.url.pathname.startsWith('/merchant/login') ||
			page.url.pathname.startsWith('/auth/')
	);

	// Food, Rides, and All Services are ALWAYS shown by default, plus up to 2 behavior-learned
	// services based on what the customer searches or interacts with.
	const behaviorSlots = $derived(navbarIntent.behaviorNavItems.slice(0, 2));
</script>

<svelte:window onkeydown={handleKeydown} />

<header class="sticky top-0 z-40 w-full bg-white/95 dark:bg-[#060D14]/95 backdrop-blur-md border-b border-slate-200/80 dark:border-slate-800/80 text-slate-900 dark:text-white transition-colors print:hidden">
	<div class="relative max-w-7xl mx-auto px-3 sm:px-6 lg:px-8 h-14 sm:h-16 flex items-center justify-between gap-2 sm:gap-4">
		<!-- Left: KAZI AI Brand + Split Location/Country Pill + Conditional Desktop Nav -->
		<div class="flex items-center gap-2.5 sm:gap-4 lg:gap-5 min-w-0">
			<a href="/" onclick={closeAll} class="flex items-center gap-1.5 group shrink-0">
				<span class="text-xl font-black tracking-tight text-slate-900 dark:text-white leading-none">KAZI</span>
				<span class="inline-flex items-center justify-center px-2 py-0.5 rounded-lg bg-gradient-to-r from-indigo-500 via-sky-500 to-emerald-400 text-white text-[11px] font-extrabold tracking-wide shadow-[0_2px_10px_rgba(99,102,241,0.32)] group-hover:scale-105 transition-transform">
					AI
				</span>
			</a>

			{#if !hideLocationPill}
				<NavbarLocationCountry
					bind:isOpen={isCountryOpen}
					onOpenLocation={() => (showLocationModal = true)}
					onInteract={() => {
						isServicesOpen = false;
						isUtilityMenuOpen = false;
					}}
				/>
			{/if}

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

				<!-- Up to 2 behavior-learned service links based on customer searches -->
				{#each behaviorSlots as item (item.slug)}
					{@const Icon = NAV_ICONS[item.iconKey] || Sparkles}
					{@const isActive = page.url.pathname.startsWith(item.href.split('?')[0])}
					<div class="group inline-flex items-center rounded-xl border border-emerald-200/80 dark:border-emerald-500/30 bg-emerald-50/70 dark:bg-emerald-500/10 transition-colors whitespace-nowrap">
						<a
							href={item.href}
							onclick={closeAll}
							class="inline-flex items-center gap-1.5 pl-2.5 pr-1.5 py-1.5 text-[13px] {isActive
								? 'text-emerald-800 dark:text-emerald-200 font-bold'
								: 'text-emerald-700 hover:text-emerald-900 dark:text-emerald-300 dark:hover:text-white'}"
						>
							<Icon class="w-3.5 h-3.5 shrink-0" />
							<span>{item.label}</span>
						</a>
						<button
							type="button"
							onclick={() => navbarIntent.removeBehaviorItem(item.slug)}
							aria-label={`Remove ${item.label}`}
							title="Remove shortcut"
							class="mr-1 w-4 h-4 rounded-full hover:bg-emerald-200/70 dark:hover:bg-emerald-500/30 text-emerald-600/70 hover:text-emerald-900 dark:text-emerald-300 inline-flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity cursor-pointer"
						>
							<X class="w-2.5 h-2.5" />
						</button>
					</div>
				{/each}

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

		<!-- Right: Dynamic Intent CTA + Group Order + Cart + Reels + Bell + Sign In + Preferences -->
		<div class="flex items-center gap-2 shrink-0">
			<NavbarDynamicCta
				cta={navbarIntent.activeCta}
				onNavigate={closeAll}
				onDismiss={() => navbarIntent.setExplicitCta(null)}
			/>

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

			<button
				type="button"
				onclick={() => { closeAll(); cartDrawer.openCart(); }}
				title={t('cart')}
				aria-label={t('cart')}
				aria-haspopup="dialog"
				class="relative inline-flex items-center justify-center gap-1.5 w-9 h-9 md:w-auto md:px-3.5 md:py-1.5 rounded-full border border-emerald-200/90 dark:border-emerald-500/35 bg-emerald-50/90 hover:bg-emerald-100/90 dark:bg-emerald-500/15 dark:hover:bg-emerald-500/25 text-emerald-700 dark:text-emerald-300 text-[13px] font-semibold shadow-[0_2px_10px_-4px_rgba(16,185,129,0.28)] transition-all whitespace-nowrap shrink-0"
			>
				<ShoppingBag class="w-4 h-4 md:w-3.5 md:h-3.5" />
				<span class="hidden md:inline">{t('cart') || 'Cart'}</span>
				{#if cart.totalCount > 0}
					<span class="absolute -top-1 -right-1 md:static md:ml-0.5 min-w-[18px] h-[18px] px-1 rounded-full bg-emerald-600 text-white text-[10px] font-black flex items-center justify-center leading-none">
						{cart.totalCount > 99 ? '99+' : formatNumber(cart.totalCount)}
					</span>
				{/if}
			</button>

			<a
				href="/reels"
				onclick={closeAll}
				class="hidden sm:inline-flex items-center gap-1.5 rounded-full border border-slate-200/90 dark:border-slate-700 bg-white hover:bg-slate-50 dark:bg-slate-900 dark:hover:bg-slate-800 px-3.5 py-1.5 text-[13px] font-semibold text-slate-700 dark:text-slate-200 shadow-2xs transition-all whitespace-nowrap shrink-0"
			>
				<PlayCircle class="w-3.5 h-3.5 text-slate-600 dark:text-slate-300" />
				<span>Reels</span>
			</a>

			{#if auth.isLoggedIn}
				<div class="hidden md:inline-flex">
					<NotificationBell buttonClass="text-slate-600 hover:text-slate-900 hover:bg-slate-100 dark:text-slate-300 dark:hover:text-white dark:hover:bg-slate-800" />
				</div>
				<a
					href="/profile"
					onclick={closeAll}
					class="hidden sm:inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-slate-900 hover:bg-slate-800 text-white dark:bg-white dark:hover:bg-slate-100 dark:text-slate-900 text-[13px] font-bold transition-colors shadow-xs whitespace-nowrap shrink-0"
				>
					<span class="max-w-[90px] truncate">{auth.user?.full_name?.split(' ')[0] || t('profile')}</span>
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

			<!-- Preferences / Account Popover -->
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
					<button type="button" aria-label="Close preferences menu" onclick={() => (isUtilityMenuOpen = false)} class="fixed inset-0 z-40 cursor-default"></button>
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

	<NavbarMegaMenu open={isServicesOpen} onClose={() => (isServicesOpen = false)} />
</header>

<NavbarMobileDrawer
	open={isMobileMenuOpen}
	onClose={closeAll}
	onOpenLocation={() => (showLocationModal = true)}
	onToggleLanguage={handleLanguageToggle}
/>

<NavbarBottomTabs
	{isHomeActive}
	{isFoodActive}
	{isCartActive}
	{isOrdersActive}
	{isMobileMenuOpen}
	onNavigate={closeAll}
	onToggleMenu={() => (isMobileMenuOpen = !isMobileMenuOpen)}
/>

<LocationModal bind:isOpen={showLocationModal} />

<SearchModal
	bind:isOpen={searchModal.isOpen}
	bind:searchQuery={searchModal.searchQuery}
	restaurants={searchModal.restaurants}
	dishes={searchModal.dishes}
	onSelectKeyword={(kw) => searchModal.selectKeyword(kw)}
/>
