<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { country } from '$lib/stores/country.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { api } from '$lib/api';
	import { navbarIntent } from '$lib/stores/navbar-intent.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { resolveServiceImage } from '$lib/data/service-images';
	import AiVibeHero from '$lib/components/home/hero/AiVibeHero.svelte';
	import ServicesMarquee from '$lib/components/home/services-marquee.svelte';
	import HomeGlobalAndTrust from '$lib/components/home/HomeGlobalAndTrust.svelte';
	import HomeStoreRail from '$lib/components/home/home-store-rail.svelte';
	import PromoClaimStrip from '$lib/components/shared/PromoClaimStrip.svelte';
	import HomeAdSlot from '$lib/components/home/home-ad-slot.svelte';
	import OutOfZoneState from '$lib/components/shared/OutOfZoneState.svelte';
	import PartChain from '$lib/components/discovery/part-chain.svelte';
	import { parseOpened, type Part } from '$lib/components/discovery/part-chain';
	import { splitHome } from '$lib/components/home/home-parts';
	import { syncUrl } from '$lib/utils/sync-url';
	import { railKey, readRail, writeRail } from '$lib/utils/rail-cache';
	import { page } from '$app/state';
	import { DEFAULT_HOME_SECTIONS, type HomeSection } from '$lib/components/home/home-types';
	import { Sparkles, ArrowRight, WifiOff, RefreshCw, X } from 'lucide-svelte';

	interface ServiceItem {
		id: string;
		slug: string;
		title: string;
		title_bn: string;
		subtitle: string;
		subtitle_bn: string;
		icon: string;
		href: string;
		href_global: string;
		badge: string;
		badge_bn: string;
		accent: string;
		accent_global: string;
		image_url?: string;
		is_active: boolean;
		is_global: boolean;
		global_desc: string;
		global_desc_bn: string;
		section: string;
		availability_mode?: 'live' | 'coming_soon' | 'maintenance';
	}

	let isBn = $derived(i18n.locale === 'bn');

	// Hidden by default so the AI Vibe Hero stays clean; expands smoothly when user clicks
	// "Show all services in my area" or Card 3 ("Explore All N Area Services ->").
	let showAllServices = $state(false);

	// Shared country/city active services (deduplicated via navbarIntent store)
	let allServices = $derived(navbarIntent.services);
	let servicesLoaded = $derived(navbarIntent.servicesLoaded);
	let serverUnreachable = $derived(navbarIntent.serverUnreachable);
	let lastServicesRegionKey = '';

	// Homepage layout (admin-managed).
	let sections = $state<HomeSection[]>(DEFAULT_HOME_SECTIONS);
	const parts = $derived(splitHome(sections));
	// Off by default; an admin turns the "Deals & Rewards" strip on from /admin/home-sections.
	const dealsRewardsEnabled = $derived(sections.some((s) => s.type === 'deals_rewards'));

	// Worldwide and Collection are closed until chosen
	let opened = $state<Part[]>(parseOpened(page.url.searchParams.get('show')));
	const rememberOpened = (now: Part[]) => syncUrl(now.length ? `/?show=${now.join(',')}` : '/');
	let layoutSeq = 0;

	async function loadHomeLayout(cc: string, city: string) {
		const mine = ++layoutSeq;
		// Show the layout seen last time at once so the rails do not jump when the fresh one lands.
		const key = railKey(['home-layout', cc, city]);
		const saved = readRail<HomeSection>(key);
		if (saved) sections = saved;
		try {
			const params = new URLSearchParams({ country: cc });
			if (city) params.set('city', city);
			const res = await api.get<HomeSection[]>(`/home/sections?${params}`);
			if (mine === layoutSeq && res.success && Array.isArray(res.data) && res.data.length > 0) {
				sections = res.data;
				writeRail(key, res.data);
			}
		} catch {
			// keep built-in layout
		}
	}

	const loc = (en: string, bn: string, fallback = '') => (isBn ? bn || en : en) || fallback;

	async function loadRegionServices(cc: string, city: string, force = false) {
		void loadHomeLayout(cc, city);
		await navbarIntent.loadRegionServices(cc, city, force);
	}

	$effect(() => {
		const cc = (country.code || 'BD').toUpperCase();
		const city = userLocation.areaName || '';
		const key = `${cc}_${city}`;
		if (key !== lastServicesRegionKey) {
			lastServicesRegionKey = key;
			void loadRegionServices(cc, city);
		}
	});

	let localServices = $derived(allServices.filter((s) => s.section === 'local' || s.section === 'both'));
	let globalServices = $derived(allServices.filter((s) => s.is_global && (s.section === 'global' || s.section === 'both')));

	const FALLBACK_SERVICES = $derived([
		{ slug: 'food', title: t('food'), subtitle: t('top_restaurants_delivered_hot_in_30_mins'), href: '/food', icon: 'UtensilsCrossed', badge: t('popular') },
		{ slug: 'rides', title: t('rides'), subtitle: t('bike_car_comfort_rides_across_the_city'), href: '/rides', icon: 'Car', badge: t('live_gps') },
		{ slug: 'kids-saferide', title: t('ui_kids_saferide'), subtitle: t('ui_safe_school_commute_with_secret_codeword_v'), href: '/rides?category=school', icon: 'Baby', badge: t('ui_saferide') },
		{ slug: 'turbo-mart', title: t('turbo_mart'), subtitle: t('daily_groceries_essentials_in_15_mins'), href: '/turbo-mart', icon: 'Zap', badge: '15 min' },
		{ slug: 'parcel', title: t('parcel_box'), subtitle: t('instant_doortodoor_city_courier'), href: '/parcel', icon: 'Package', badge: '' },
		{ slug: 'pharmacy', title: t('pharmacy'), subtitle: t('247_authentic_medicines_healthcare'), href: '/pharmacy', icon: 'HeartPulse', badge: '24/7' },
		{ slug: 'kazi-pay', title: t('kazi_pay'), subtitle: t('instant_wallet_bills_rewards_cashback'), href: '/wallet', icon: 'Wallet', badge: '' }
	]);

	const marqueeItems = $derived(
		servicesLoaded
			? localServices.map((s) => ({
					id: s.id,
					href: s.href,
					title: isBn ? s.title_bn || s.title : s.title,
					subtitle: isBn ? s.subtitle_bn || s.subtitle : s.subtitle,
					icon: s.icon,
					badge: isBn ? s.badge_bn || s.badge : s.badge,
					imageUrl: resolveServiceImage(s.slug, s.image_url),
					availabilityMode: s.availability_mode ?? 'live'
				}))
			: FALLBACK_SERVICES.map((s, i) => ({
					id: `fallback-${i}`,
					href: s.href,
					title: s.title,
					subtitle: s.subtitle,
					icon: s.icon,
					badge: s.badge,
					imageUrl: resolveServiceImage(s.slug)
				}))
	);

	const heroServiceTitles = $derived(marqueeItems.map((m) => m.title));

	async function revealAndScrollServices() {
		showAllServices = true;
		navbarIntent.unlockAllServices();
		await tick();
		const el = document.getElementById('kazi-services');
		if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' });
	}

	async function toggleAndScrollServices() {
		showAllServices = !showAllServices;
		if (showAllServices) {
			navbarIntent.unlockAllServices();
			await tick();
			const el = document.getElementById('kazi-services');
			if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' });
		}
	}

	onMount(async () => {
		const cc = (country.code || 'BD').toUpperCase();
		const city = userLocation.areaName || '';
		lastServicesRegionKey = `${cc}_${city}`;
		await loadRegionServices(cc, city);
	});
</script>

<svelte:head>
	<title>{t('kazi_the_everything_app_rides_food_mart_more')}</title>
</svelte:head>

<div class="bg-[#F8F9FD] dark:bg-[#04110D] text-slate-900 dark:text-white transition-colors">
	<!-- 1. AI VIBE ENTERPRISE HERO -->
	<AiVibeHero
		serviceTitles={heroServiceTitles}
		serviceCount={marqueeItems.length}
		{showAllServices}
		onRevealServices={revealAndScrollServices}
		onToggleServices={toggleAndScrollServices}
	/>

	<!-- 1b. EXPANDABLE AREA SERVICES GRID (Hidden by default; revealed via hero CTA / Card 3) -->
	{#if showAllServices && marqueeItems.length > 0}
		<section
			id="kazi-services"
			class="py-14 sm:py-18 bg-white dark:bg-[#071510] border-b border-slate-200/80 dark:border-white/10 animate-in fade-in slide-in-from-top-2 duration-300"
			aria-labelledby="kazi-services-title"
		>
			<div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 flex flex-col sm:flex-row sm:items-end justify-between gap-4 mb-8">
				<div>
					<p class="text-xs font-bold uppercase tracking-[0.22em] text-indigo-600 dark:text-emerald-400 mb-1.5">
						{t('our_services')}
					</p>
					<h2 id="kazi-services-title" class="text-2xl sm:text-3xl font-black tracking-tight text-foreground">
						{t('everything_you_need_in_one_tap')}
					</h2>
				</div>
				<div class="flex flex-wrap items-center gap-x-5 gap-y-2 self-start sm:self-auto">
					<a href="/services" class="inline-flex items-center gap-1.5 text-xs font-bold text-muted-foreground hover:text-primary transition-colors">
						<span>{t('ui_all_services')}</span>
						<ArrowRight class="w-3.5 h-3.5" />
					</a>
					<a href="/ai/assistant" class="inline-flex items-center gap-2 text-xs font-bold text-primary hover:opacity-80 transition-opacity">
						<Sparkles class="w-4 h-4" />
						<span>{t('try_kazi_ai_assistant')}</span>
						<ArrowRight class="w-3.5 h-3.5" />
					</a>
					<button
						type="button"
						onclick={() => (showAllServices = false)}
						class="inline-flex items-center gap-1 rounded-full border border-slate-200 dark:border-slate-700 px-3 py-1 text-xs font-semibold text-slate-500 hover:text-slate-900 dark:text-slate-300 dark:hover:text-white cursor-pointer"
					>
						<X class="w-3.5 h-3.5" /> Hide
					</button>
				</div>
			</div>

			<ServicesMarquee
				services={marqueeItems}
				label={t('our_services')}
				pauseLabel={t('ui_pause_2')}
				playLabel={t('ui_play_2')}
			/>
		</section>
	{/if}

	<!-- 1c. OUT-OF-ZONE GUARD -->
	{#if userLocation.isServiceable === false}
		<section class="mx-auto max-w-7xl px-4 py-10 sm:px-6 sm:py-14 lg:px-8">
			<OutOfZoneState />
		</section>
	{/if}

	<!-- Server unreachable banner -->
	{#if serverUnreachable}
		<div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 mt-4">
			<div class="flex items-center justify-between gap-3 rounded-2xl border border-amber-500/30 bg-amber-500/10 p-4 text-sm" role="alert">
				<div class="flex items-center gap-3">
					<WifiOff class="h-5 w-5 shrink-0 text-amber-500" aria-hidden="true" />
					<p class="text-amber-700 dark:text-amber-300 font-medium">
						{t('ui_server_temporarily_unavailable') || 'Server is temporarily unavailable. Showing cached content.'}
					</p>
				</div>
				<button
					onclick={() => {
						const cc = (country.code || 'BD').toUpperCase();
						const city = userLocation.areaName || '';
						void loadRegionServices(cc, city, true);
					}}
					class="flex items-center gap-1.5 rounded-full border border-amber-500/40 px-3 py-1.5 text-xs font-bold text-amber-600 dark:text-amber-300 hover:bg-amber-500/10 transition"
				>
					<RefreshCw class="h-3.5 w-3.5" aria-hidden="true" />
					{t('try_again')}
				</button>
			</div>
		</div>
	{/if}

	<!-- 2. BELOW-HERO SECTIONS (Intact) -->
	{#each parts.before as sec (sec.id)}
		{@render homeSection(sec)}
	{/each}

	{#if dealsRewardsEnabled && userLocation.isServiceable !== false && ![...parts.before, ...parts.after].some((s) => s.type === 'recommended')}
		<div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 pt-6">
			<PromoClaimStrip />
		</div>
	{/if}

	{#if parts.offered.length > 0}
		<PartChain parts={parts.offered} anchor="home-chooser" bind:opened onchange={rememberOpened} content={openedPart} />
	{/if}

	{#each parts.after as sec (sec.id)}
		{@render homeSection(sec)}
	{/each}
</div>

{#snippet railOf(sec: HomeSection, mode: 'recommended' | 'category' | 'trending' | 'popular' | 'reorder', fallbackTitle: string, eager: boolean = false)}
	{@const scope = sec.config.scope ?? 'local'}
	<HomeStoreRail
		{mode}
		{scope}
		sectionId={sec.id}
		cards={sec.config.cards}
		{eager}
		showOutOfZoneFallback={false}
		businessType={sec.config.business_type ?? ''}
		limit={sec.config.limit ?? 12}
		eyebrow={scope === 'global' ? t('global_delivery') : scope === 'collection' ? t('ui_collection') : mode === 'recommended' ? t('ui_for_you') : ''}
		title={loc(sec.title_en, sec.title_bn, fallbackTitle)}
		subtitle={loc(sec.subtitle_en, sec.subtitle_bn)}
		href={sec.config.href ?? ''}
		linkLabel={sec.config.href ? t('ui_see_all') : ''}
	/>
{/snippet}

{#snippet openedPart(part: Part)}
	{#each parts[part] as sec (sec.id)}
		{@render homeSection(sec)}
	{/each}
	<p class="pb-4 text-center">
		<a href="/food/{part}" class="text-sm font-bold text-primary hover:underline">
			{t('ui_see_every_product_on_one_page')} →
		</a>
	</p>
{/snippet}

{#snippet homeSection(sec: HomeSection)}
	{#if sec.type === 'recommended'}
		{@render railOf(sec, 'recommended', t('ui_recommended_for_you'), (sec.config.scope ?? 'local') === 'local')}
		{#if dealsRewardsEnabled && userLocation.isServiceable !== false && sec.id === [...parts.before, ...parts.after].find((s) => s.type === 'recommended')?.id}
			<div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 pt-6">
				<PromoClaimStrip />
			</div>
		{/if}
	{:else if sec.type === 'services'}
		<!-- Rendered in the expandable #kazi-services drawer above when showAllServices is toggled -->
	{:else if sec.type === 'global_services'}
		<HomeGlobalAndTrust
			mode="global"
			{isBn}
			{globalServices}
			title={loc(sec.title_en, sec.title_bn, t('ui_available_worldwide'))}
			subtitle={loc(sec.subtitle_en, sec.subtitle_bn, t('ui_access_international_shipping_cross_border'))}
		/>
	{:else if sec.type === 'ad_slot'}
		<HomeAdSlot placement={sec.config.placement ?? 'banner'} limit={sec.config.limit ?? 3} />
	{:else if sec.type === 'category_stores'}
		{@render railOf(sec, 'category', '')}
	{:else if sec.type === 'trending'}
		{@render railOf(sec, 'trending', t('ui_trending'))}
	{:else if sec.type === 'popular'}
		{@render railOf(sec, 'popular', t('ui_popular'))}
	{:else if sec.type === 'reorder'}
		{@render railOf(sec, 'reorder', t('ui_order_again'))}
	{:else if sec.type === 'trust'}
		<HomeGlobalAndTrust mode="trust" />
	{/if}
{/snippet}
