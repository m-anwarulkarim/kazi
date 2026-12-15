<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { serviceIcon } from '$lib/data/service-icons';
	import { resolveServiceImage } from '$lib/data/service-images';
	import ServicesMarquee from '$lib/components/home/services-marquee.svelte';
	import HomeMasterSearch from '$lib/components/home/HomeMasterSearch.svelte';
	import HomeStoreRail from '$lib/components/home/home-store-rail.svelte';
import PromoClaimStrip from '$lib/components/shared/PromoClaimStrip.svelte';
	import HomeAdSlot from '$lib/components/home/home-ad-slot.svelte';
	import OutOfZoneState from '$lib/components/shared/OutOfZoneState.svelte';
	import PartChain from '$lib/components/discovery/part-chain.svelte';
	import { parseOpened, type Part } from '$lib/components/discovery/part-chain';
	import { splitHome } from '$lib/components/home/home-parts';
	import { syncUrl } from '$lib/utils/sync-url';
	import { page } from '$app/state';
	import { DEFAULT_HOME_SECTIONS, type HomeSection } from '$lib/components/home/home-types';
	import {
		Flame,
		Car,
		UtensilsCrossed,
		Zap,
		Package,
		HeartPulse,
		Wallet,
		Sparkles,
		ArrowRight,
		ChevronDown,
		ShieldCheck,
		Clock,
		Store,
		Bike,
		Briefcase,
		Volume2,
		VolumeX,
		Globe,
		Baby,
		WifiOff,
		RefreshCw,
		Video
	} from 'lucide-svelte';

	const getIcon = serviceIcon;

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
	let isMuted = $state(true);
	let videoEl = $state<HTMLVideoElement | null>(null);
	let skipHeroVideo = $state(false);

	// Dynamic services from API
	let allServices = $state<ServiceItem[]>([]);
	let servicesLoaded = $state(false);
	let lastServicesRegionKey = '';
	let serverUnreachable = $state(false);

	// Homepage layout (admin-managed). Shows the built-in layout until the server answers, and keeps it if it cannot.
	let sections = $state<HomeSection[]>(DEFAULT_HOME_SECTIONS);
	const parts = $derived(splitHome(sections));


	// Worldwide and Collection are closed until chosen; the choice is in the address so Back keeps it
	let opened = $state<Part[]>(parseOpened(page.url.searchParams.get('show')));
	const rememberOpened = (now: Part[]) => syncUrl(now.length ? `/?show=${now.join(',')}` : '/');
	let layoutSeq = 0;
	async function loadHomeLayout(cc: string, city: string) {
		const mine = ++layoutSeq; // ignore answers that a newer request (country/city change) has superseded
		try {
			const params = new URLSearchParams({ country: cc });
			if (city) params.set('city', city);
			const res = await api.get<HomeSection[]>(`/home/sections?${params}`);
			if (mine === layoutSeq && res.success && Array.isArray(res.data) && res.data.length > 0) sections = res.data;
		} catch {
			// keep the built-in layout
		}
	}
	/** admin-set title in the visitor's language, else the fallback */
	const loc = (en: string, bn: string, fallback = '') => (isBn ? bn || en : en) || fallback;

	async function loadRegionServices(cc: string, city: string) {
		void loadHomeLayout(cc, city);
		try {
			const params = new URLSearchParams();
			if (cc) params.set('country', cc);
			if (city) params.set('city', city);
			const res = await api.get<ServiceItem[]>(`/services/items?${params.toString()}`);
			if (res.success && Array.isArray(res.data) && res.data.length > 0) {
				allServices = res.data;
				servicesLoaded = true;
				serverUnreachable = false;
			} else {
				serverUnreachable = true;
			}
		} catch {
			serverUnreachable = true;
		}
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

	// Local services (section = local or both)
	let localServices = $derived(allServices.filter(s => s.section === 'local' || s.section === 'both'));
	// Global services (section = global or both, AND is_global = true)
	let globalServices = $derived(allServices.filter(s => s.is_global && (s.section === 'global' || s.section === 'both')));

	// Fallback hardcoded services (used while API loads or if API fails)
	const FALLBACK_SERVICES = $derived([
		{ slug: 'food', title: t('food'), subtitle: t('top_restaurants_delivered_hot_in_30_mins'), href: '/food', icon: 'UtensilsCrossed', accent: 'dark:from-emerald-500/20 dark:to-teal-500/5 dark:border-emerald-500/20 dark:hover:border-[#00EB79]/60', badge: t('popular') },
		{ slug: 'rides', title: t('rides'), subtitle: t('bike_car_comfort_rides_across_the_city'), href: '/rides', icon: 'Car', accent: 'dark:from-cyan-500/20 dark:to-emerald-500/5 dark:border-cyan-500/20 dark:hover:border-[#00EB79]/60', badge: t('live_gps') },
		{ slug: 'kids-saferide', title: t('ui_kids_saferide'), subtitle: t('ui_safe_school_commute_with_secret_codeword_v'), href: '/rides?category=school', icon: 'Baby', accent: 'dark:from-emerald-500/25 dark:to-[#00EB79]/10 dark:border-[#00EB79]/40 dark:hover:border-[#00EB79]/80', badge: t('ui_saferide') },
		{ slug: 'turbo-mart', title: t('turbo_mart'), subtitle: t('daily_groceries_essentials_in_15_mins'), href: '/turbo-mart', icon: 'Zap', accent: 'dark:from-lime-500/20 dark:to-emerald-500/5 dark:border-lime-500/20 dark:hover:border-[#00EB79]/60', badge: '15 min' },
		{ slug: 'parcel', title: t('parcel_box'), subtitle: t('instant_doortodoor_city_courier'), href: '/parcel', icon: 'Package', accent: 'dark:from-teal-500/20 dark:to-emerald-500/5 dark:border-teal-500/20 dark:hover:border-[#00EB79]/60', badge: '' },
		{ slug: 'pharmacy', title: t('pharmacy'), subtitle: t('247_authentic_medicines_healthcare'), href: '/pharmacy', icon: 'HeartPulse', accent: 'dark:from-emerald-500/20 dark:to-green-500/5 dark:border-emerald-500/20 dark:hover:border-[#00EB79]/60', badge: '24/7' },
		{ slug: 'kazi-pay', title: t('kazi_pay'), subtitle: t('instant_wallet_bills_rewards_cashback'), href: '/wallet', icon: 'Wallet', accent: 'dark:from-emerald-500/20 dark:to-cyan-500/5 dark:border-emerald-500/20 dark:hover:border-[#00EB79]/60', badge: '' }
	]);

	// What the marquee shows: the admin-managed list once loaded (even if empty), the built-in set only
	// while loading or if the API is unreachable.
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

	// Cycling vertical word
	const WORDS_EN = ['rides', 'food', 'kids school rides', 'groceries', 'parcels', 'medicine'];
	let wordIndex = $state(0);
	let timer: ReturnType<typeof setInterval> | null = null;

	let activeWord = $derived(WORDS_EN[wordIndex]);


	function toggleMute() {
		isMuted = !isMuted;
		if (videoEl) {
			videoEl.muted = isMuted;
		}
	}

	function scrollToServices() {
		const el = document.getElementById('kazi-services');
		if (el) el.scrollIntoView({ behavior: 'smooth' });
	}

	onMount(async () => {
		const nav = navigator as Navigator & {
			connection?: { saveData?: boolean; effectiveType?: string };
		};
		const conn = nav.connection;
		const prefersReducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
		const isSlowConnection = Boolean(
			conn?.saveData || conn?.effectiveType === 'slow-2g' || conn?.effectiveType === '2g'
		);
		skipHeroVideo = prefersReducedMotion || isSlowConnection;

		if (videoEl && !skipHeroVideo) {
			const startHeroVideo = () => {
				if (!videoEl) return;
				videoEl.muted = true;
				videoEl.load();
				videoEl.play().catch(() => {});
			};
			if ('requestIdleCallback' in window) {
				(window as Window & { requestIdleCallback: (cb: () => void, opts?: { timeout: number }) => number }).requestIdleCallback(startHeroVideo, { timeout: 1200 });
			} else {
				setTimeout(startHeroVideo, 300);
			}
		}
		timer = setInterval(() => {
			wordIndex = (wordIndex + 1) % WORDS_EN.length;
		}, 2400);

		// Fetch dynamic services from API with country & city
		const cc = (country.code || 'BD').toUpperCase();
		const city = userLocation.areaName || '';
		lastServicesRegionKey = `${cc}_${city}`;
		await loadRegionServices(cc, city);
	});

	onDestroy(() => {
		if (timer) clearInterval(timer);
	});
</script>

<svelte:head>
	<title>{t('kazi_the_everything_app_rides_food_mart_more')}</title>
</svelte:head>

<div class="bg-[#F8F9FD] dark:bg-[#04110D] text-slate-900 dark:text-white transition-colors">
	<!-- ========================================================= -->
	<!-- 1. FULL-VIEWPORT CINEMATIC VIDEO HERO (Always cinematic)  -->
	<!-- ========================================================= -->
	<!-- Bottom corners only: the hero is full-bleed and sits flush under the
	     navbar, so rounding the top would read as a gap. `overflow-hidden`
	     above clips every layer (video, poster, both gradients) together. -->
	<section class="kazi-hero-always-dark relative w-full min-h-[calc(100svh-4rem)] lg:h-[calc(100vh-4rem)] lg:min-h-[600px] lg:max-h-[960px] py-12 pb-20 lg:py-0 bg-[#04110D] text-white overflow-hidden rounded-b-[28px] md:rounded-b-[40px] flex flex-col items-center justify-center">
		{#if skipHeroVideo}
			<!-- Slow connection / reduced-motion: static poster frame only, never fetches the video. -->
			<img
				src="/images/hero-poster.jpg"
				alt=""
				aria-hidden="true"
				class="absolute inset-0 w-full h-full object-cover object-center scale-[1.03] pointer-events-none select-none"
			/>
		{:else}
			<!-- Native HTML5 Background Video (zero branding, seamless loop). `poster` shows instantly
				 while the ~3MB clip buffers, so the hero is never a blank screen. -->
			<video
				bind:this={videoEl}
				src="/videos/hero.mp4"
				poster="/images/hero-poster.jpg"
				muted
				loop
				playsinline
				preload="none"
				class="absolute inset-0 w-full h-full object-cover object-center scale-[1.03] pointer-events-none select-none"
			></video>
		{/if}

		<!-- Cinematic Obsidian-Emerald Vignette & Gradient Overlay -->
		<div class="absolute inset-0 bg-gradient-to-b from-[#04110D]/75 via-[#04110D]/45 to-[#04110D]/90 pointer-events-none"></div>
		<div
			class="absolute inset-0 pointer-events-none"
			style="background: radial-gradient(circle at 50% 48%, rgba(4, 17, 13, 0.58) 0%, rgba(4, 17, 13, 0.18) 55%, rgba(4, 17, 13, 0.72) 100%);"
		></div>

		<!-- Centered Minimal Brand & CTA Lockup -->
		<div class="relative z-10 w-full min-w-0 max-w-4xl mx-auto px-4 sm:px-6 text-center flex flex-col items-center">
			<!-- Eyebrow -->
			<p class="text-[11px] sm:text-xs font-bold uppercase tracking-[0.28em] text-white/80 mb-3 sm:mb-4 drop-shadow">
				{t('the_everything_app')}
			</p>

			<!-- Giant Iconic KAZI Brand Wordmark -->
			<div class="flex items-center justify-center gap-3 sm:gap-4 mb-4 sm:mb-5">
				<div class="w-12 h-12 sm:w-16 sm:h-16 rounded-2xl sm:rounded-3xl bg-[#00EB79] text-[#051811] flex items-center justify-center shadow-[0_0_40px_rgba(0,235,121,0.45)]">
					<Flame class="w-7 h-7 sm:w-9 sm:h-9 stroke-[2.6]" />
				</div>
				<h1 class="text-5xl sm:text-7xl md:text-[84px] font-black tracking-tight text-[#00EB79] leading-none drop-shadow-[0_6px_28px_rgba(0,235,121,0.28)]">
					KAZI
				</h1>
			</div>

			<!-- Animated Cycling Tagline ("Get [rides] and everything else") -->
			<p class="text-base sm:text-xl md:text-2xl font-medium text-white/90 tracking-tight mb-7 sm:mb-8 flex items-center justify-center flex-wrap gap-x-2">
				<span>{t('get')}</span>
				{#key wordIndex}
					<span class="text-[#00EB79] font-extrabold inline-block min-w-[78px] sm:min-w-[100px] animate-in fade-in slide-in-from-bottom-1 duration-300">
						{activeWord}
					</span>
				{/key}
				<span>{t('and_everything_else')}</span>
			</p>

			<!-- Universal Master Search Bar (Text + Live Camera/Photo + Voice across all verticals) -->
			<HomeMasterSearch />

			<!-- Dual Sleek Careem-Style CTA Buttons -->
			<div class="flex items-center justify-center flex-wrap gap-3">
				<a
					href="/food"
					class="inline-flex items-center gap-2 px-6 sm:px-7 py-3 rounded-xl bg-[#0B3D2C]/95 hover:bg-[#10543D] text-[#00EB79] border border-[#00EB79]/25 text-sm font-bold transition-all shadow-lg shadow-black/30 hover:scale-[1.02]"
				>
					<UtensilsCrossed class="w-4 h-4" />
					<span>{t('order_food')}</span>
				</a>

				{#if auth.isLoggedIn}
					<a
						href="/rides"
						class="inline-flex items-center gap-2 px-6 sm:px-7 py-3 rounded-xl bg-white hover:bg-slate-100 text-[#071913] text-sm font-bold transition-all shadow-lg shadow-black/30 hover:scale-[1.02]"
					>
						<Car class="w-4 h-4" />
						<span>{t('book_a_ride')}</span>
					</a>
				{:else}
					<a
						href="/auth/login"
						class="inline-flex items-center gap-2 px-7 py-3 rounded-xl bg-white hover:bg-slate-100 text-[#071913] text-sm font-bold transition-all shadow-lg shadow-black/30 hover:scale-[1.02]"
					>
						<span>{t('sign_in')}</span>
					</a>
				{/if}
			</div>

			<!-- Compact Quick-Switch Pills (Single Row on Desktop, Clean Centered Wrap on Smaller Screens) -->
			<div class="mt-6 sm:mt-7 w-full max-w-4xl mx-auto px-2 sm:px-4 flex flex-wrap items-center justify-center gap-2 sm:gap-2.5">
				<a href="/rides" class="shrink-0 whitespace-nowrap inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-white/10 hover:bg-white/20 backdrop-blur-md border border-white/15 text-xs font-semibold text-white/90 transition-colors">
					<Car class="w-3.5 h-3.5" />
					{t('rides_17')}
				</a>
				<a href="/rides?category=school" class="shrink-0 whitespace-nowrap inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-[#00EB79]/20 hover:bg-[#00EB79]/30 backdrop-blur-md border border-[#00EB79]/40 text-xs font-bold text-[#00EB79] transition-colors shadow-sm">
					<Baby class="w-3.5 h-3.5" />
					{t('ui_kids_saferide')}
				</a>
				<a href="/food" class="shrink-0 whitespace-nowrap inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-white/10 hover:bg-white/20 backdrop-blur-md border border-white/15 text-xs font-semibold text-white/90 transition-colors">
					<UtensilsCrossed class="w-3.5 h-3.5" />
					{t('food_18')}
				</a>
				<a href="/turbo-mart" class="shrink-0 whitespace-nowrap inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-white/10 hover:bg-white/20 backdrop-blur-md border border-white/15 text-xs font-semibold text-white/90 transition-colors">
					<Zap class="w-3.5 h-3.5" />
					{t('turbo_mart_19')}
				</a>
				<a href="/parcel" class="shrink-0 whitespace-nowrap inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-white/10 hover:bg-white/20 backdrop-blur-md border border-white/15 text-xs font-semibold text-white/90 transition-colors">
					<Package class="w-3.5 h-3.5" />
					{t('parcel_20')}
				</a>
				<a href="/pharmacy" class="shrink-0 whitespace-nowrap inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-white/10 hover:bg-white/20 backdrop-blur-md border border-white/15 text-xs font-semibold text-white/90 transition-colors">
					<HeartPulse class="w-3.5 h-3.5" />
					{t('pharmacy')}
				</a>
				<a href="/wallet" class="shrink-0 whitespace-nowrap inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-white/10 hover:bg-white/20 backdrop-blur-md border border-white/15 text-xs font-semibold text-white/90 transition-colors">
					<Wallet class="w-3.5 h-3.5" />
					{t('wallet')}
				</a>
				<a href="/profile?tab=rewards" class="shrink-0 whitespace-nowrap inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-white/10 hover:bg-white/20 backdrop-blur-md border border-white/15 text-xs font-semibold text-white/90 transition-colors">
					<Sparkles class="w-3.5 h-3.5" />
					Rewards
				</a>
				<a href="/reels" class="shrink-0 whitespace-nowrap inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-rose-500/20 hover:bg-rose-500/30 backdrop-blur-md border border-rose-400/40 text-xs font-bold text-rose-200 transition-colors">
					<Video class="w-3.5 h-3.5" />
					Reels
				</a>
			</div>
		</div>

		<!-- Bottom Centered SCROLL Indicator (matching Careem screenshot) -->
		<button
			type="button"
			onclick={scrollToServices}
			class="absolute bottom-6 left-1/2 -translate-x-1/2 z-10 flex flex-col items-center gap-1.5 text-white/70 hover:text-[#00EB79] transition-colors cursor-pointer group"
			aria-label="Scroll to services"
		>
			<span class="text-[10px] font-bold tracking-[0.26em] uppercase">SCROLL</span>
			<ChevronDown class="w-4 h-4 animate-bounce text-[#00EB79]" />
		</button>

		<!-- Subtle Bottom-Right Audio Toggle -->
		<button
			type="button"
			onclick={toggleMute}
			title={isMuted ? (t('unmute_video')) : (t('mute_video'))}
			aria-label={isMuted ? 'Unmute video' : 'Mute video'}
			class="absolute bottom-6 right-5 z-10 w-10 h-10 rounded-full bg-black/45 hover:bg-black/65 backdrop-blur-md border border-white/15 text-white/80 hover:text-[#00EB79] flex items-center justify-center transition-colors cursor-pointer"
		>
			{#if isMuted}
				<VolumeX class="w-4 h-4" />
			{:else}
				<Volume2 class="w-4 h-4 text-[#00EB79]" />
			{/if}
		</button>
	</section>

	<!-- ========================================================= -->
	<!-- 1b. OUT-OF-ZONE GUARD (Location-First resolution)         -->
	<!-- ========================================================= -->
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
					onclick={() => { serverUnreachable = false; const cc = (country.code || 'BD').toUpperCase(); const city = userLocation.areaName || ''; void loadRegionServices(cc, city); }}
					class="flex items-center gap-1.5 rounded-full border border-amber-500/40 px-3 py-1.5 text-xs font-bold text-amber-600 dark:text-amber-300 hover:bg-amber-500/10 transition"
				>
					<RefreshCw class="h-3.5 w-3.5" aria-hidden="true" />
					{t('try_again')}
				</button>
			</div>
		</div>
	{/if}

	<!-- ========================================================= -->
	<!-- 2. LOCAL SERVICES GRID (Dynamic from API)                 -->
	<!-- ========================================================= -->
	{#each parts.before as sec (sec.id)}
		{@render homeSection(sec)}
	{/each}

	{#if userLocation.isServiceable !== false && ![...parts.before, ...parts.after].some((s) => s.type === 'recommended')}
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

	<!-- ========================================================= -->
	<!-- 2b. GLOBAL SERVICES SECTION                               -->
	<!-- ========================================================= -->
	

	<!-- ========================================================= -->
	<!-- 3. MINIMAL TRUST PILLARS + PARTNER PORTALS                -->
	<!-- ========================================================= -->
	
</div>

{#snippet servicesBlock(sec: HomeSection)}
	{#if marqueeItems.length > 0}
		<section id="kazi-services" class="py-20 sm:py-24" aria-labelledby="kazi-services-title">
			<div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 flex flex-col sm:flex-row sm:items-end justify-between gap-4 mb-10">
				<div>
					<p class="text-xs font-bold uppercase tracking-[0.22em] text-primary mb-2">
						{t('our_services')}
					</p>
					<h2 id="kazi-services-title" class="text-3xl sm:text-4xl font-black tracking-tight text-foreground">
						{loc(sec.title_en, sec.title_bn, t('everything_you_need_in_one_tap'))}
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
{/snippet}

{#snippet globalBlock(sec: HomeSection)}
	{#if globalServices.length > 0}
		{#snippet globalCard(svc: ServiceItem, real: boolean)}
							{@const IconComp = getIcon(svc.icon)}
								{@const badgeText = isBn ? (svc.badge_bn || svc.badge) : svc.badge}
								{@const cardImg = resolveServiceImage(svc.slug, svc.image_url)}
								{@const isUnavailable = svc.availability_mode === 'coming_soon' || svc.availability_mode === 'maintenance'}
								{#if isUnavailable}
									<div
										aria-disabled="true"
										aria-hidden={real ? undefined : 'true'}
										class="group relative overflow-hidden p-2.5 sm:p-5 lg:p-6 rounded-2xl sm:rounded-3xl bg-white/[0.04] border border-white/10 backdrop-blur-sm opacity-75 grayscale-[35%] cursor-not-allowed select-none flex flex-col justify-between min-h-[9.5rem] sm:min-h-[11rem] lg:min-h-[200px]"
									>
										{#if cardImg}
											<img
												src={cardImg}
												alt={isBn ? (svc.title_bn || svc.title) : svc.title}
												loading="lazy"
												decoding="async"
												class="absolute inset-0 w-full h-full object-cover"
											/>
											<div class="absolute inset-0 bg-gradient-to-b from-slate-950/45 via-slate-950/65 to-slate-950/95"></div>
										{/if}
										<div class="relative z-10 flex items-start justify-between gap-3">
											<div class="w-8 h-8 sm:w-11 sm:h-11 rounded-xl sm:rounded-2xl bg-cyan-400/15 backdrop-blur-md border border-cyan-400/30 text-cyan-300 flex items-center justify-center">
												<IconComp class="w-4 h-4 sm:w-5 sm:h-5" />
											</div>
											<span class="px-2 py-0.5 rounded-full text-[9px] font-black bg-amber-400/90 text-slate-950">
												{badgeText || (svc.availability_mode === 'maintenance' ? 'Maintenance' : 'Coming Soon')}
											</span>
										</div>
										<div class="relative z-10 mt-4 sm:mt-6">
											<h3 class="text-[0.8125rem] sm:text-base lg:text-lg leading-tight font-extrabold text-white">
												{isBn ? (svc.title_bn || svc.title) : svc.title}
											</h3>
											<p class="hidden sm:block text-xs text-white/75 mt-1.5 leading-relaxed">
												{isBn ? (svc.global_desc_bn || svc.global_desc || svc.subtitle_bn || svc.subtitle) : (svc.global_desc || svc.subtitle)}
											</p>
										</div>
									</div>
								{:else}
									<a
										href={svc.href_global || svc.href}
										tabindex={real ? undefined : -1}
										aria-hidden={real ? undefined : 'true'}
										class="group relative overflow-hidden p-2.5 sm:p-5 lg:p-6 rounded-2xl sm:rounded-3xl bg-white/[0.04] hover:bg-white/[0.08] border border-white/10 hover:border-cyan-400/40 backdrop-blur-sm transition-all duration-200 hover:-translate-y-1 flex flex-col justify-between min-h-[9.5rem] sm:min-h-[11rem] lg:min-h-[200px]"
									>
										{#if cardImg}
											<img
												src={cardImg}
												alt={isBn ? (svc.title_bn || svc.title) : svc.title}
												loading="lazy"
												decoding="async"
												class="absolute inset-0 w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
											/>
											<div class="absolute inset-0 bg-gradient-to-b from-slate-950/35 via-slate-950/55 to-slate-950/95"></div>
										{/if}
										<div class="relative z-10 flex items-start justify-between gap-3">
											<div class="w-8 h-8 sm:w-11 sm:h-11 rounded-xl sm:rounded-2xl bg-cyan-400/15 backdrop-blur-md border border-cyan-400/30 text-cyan-300 group-hover:bg-cyan-400 group-hover:text-slate-900 flex items-center justify-center transition-colors">
												<IconComp class="w-4 h-4 sm:w-5 sm:h-5" />
											</div>
											<div class="hidden sm:flex items-center gap-1.5">
												<span class="px-2 py-0.5 rounded-full text-[9px] font-bold bg-slate-950/65 backdrop-blur-md text-cyan-300 border border-cyan-400/30">
													<Globe class="w-2.5 h-2.5 inline -mt-0.5 mr-0.5" />{t('ui_global')}
												</span>
												{#if badgeText}
													<span class="px-2 py-0.5 rounded-full text-[9px] font-bold bg-slate-950/65 backdrop-blur-md text-white/85 border border-white/20">
														{badgeText}
													</span>
												{/if}
											</div>
										</div>
										<div class="relative z-10 mt-4 sm:mt-6">
											<div class="flex items-center justify-between gap-2">
												<h3 class="text-[0.8125rem] sm:text-base lg:text-lg leading-tight font-extrabold text-white group-hover:text-cyan-400 transition-colors">
													{isBn ? (svc.title_bn || svc.title) : svc.title}
												</h3>
												<ArrowRight class="hidden sm:block w-4 h-4 shrink-0 text-white/60 group-hover:text-cyan-400 group-hover:translate-x-1 transition-all" />
											</div>
											<p class="hidden sm:block text-xs text-white/75 mt-1.5 leading-relaxed">
												{isBn ? (svc.global_desc_bn || svc.global_desc || svc.subtitle_bn || svc.subtitle) : (svc.global_desc || svc.subtitle)}
											</p>
										</div>
									</a>
								{/if}
						{/snippet}

		<section class="relative overflow-hidden">
			<!-- Gradient background -->
			<div class="absolute inset-0 bg-gradient-to-br from-indigo-950 via-[#0B1A3E] to-slate-950 dark:from-[#030D08] dark:via-[#051812] dark:to-[#071E14]"></div>
			<div class="absolute inset-0 bg-[url('/images/grid-pattern.svg')] opacity-[0.04]"></div>

			<div class="relative max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-20 sm:pt-24">
				<div class="flex flex-col sm:flex-row sm:items-end justify-between gap-4 mb-12">
					<div>
						<div class="flex items-center gap-2 mb-2">
							<Globe class="w-5 h-5 text-cyan-400" />
							<p class="text-xs font-bold uppercase tracking-[0.22em] text-cyan-400">
								{t('ui_global_services')}
							</p>
						</div>
						<h2 class="text-3xl sm:text-4xl font-black tracking-tight text-white">
							{loc(sec.title_en, sec.title_bn, t('ui_available_worldwide'))}
						</h2>
						<p class="text-sm text-white/60 mt-2 max-w-lg">
							{loc(sec.subtitle_en, sec.subtitle_bn, t('ui_access_international_shipping_cross_border'))}
						</p>
					</div>
					<a
						href="/services?mode=global"
						class="inline-flex items-center gap-2 text-xs font-bold text-cyan-400 hover:text-cyan-300 transition-colors self-start sm:self-auto"
					>
						<span>{t('ui_view_all_global_services')}</span>
						<ArrowRight class="w-3.5 h-3.5" />
					</a>
				</div>
			</div>
			<div class="relative pb-20 sm:pb-24">
				<ServicesMarquee
					services={globalServices}
					label={t('ui_global_services')}
					pauseLabel={t('ui_pause_2')}
					playLabel={t('ui_play_2')}
					card={globalCard}
				/>
			</div>
		</section>
	{/if}
{/snippet}

{#snippet trustBlock()}
	<section class="border-t border-slate-200/80 dark:border-white/10 bg-white dark:bg-[#061812]">
		<div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-16 sm:py-20 space-y-14">
			<!-- 3 Minimal Value Highlights -->
			<div class="grid grid-cols-1 md:grid-cols-3 gap-6">
				<div class="p-6 rounded-2xl bg-[#F8F9FD] border border-slate-200/80 dark:bg-white/[0.03] dark:border-white/10 space-y-2">
					<Clock class="w-6 h-6 text-[#5B4DFF] dark:text-[#00EB79]" />
					<h3 class="text-base font-bold text-slate-900 dark:text-white">{t('lightning_fast')}</h3>
					<p class="text-xs text-slate-500 dark:text-white/60 leading-relaxed">
						{t('15minute_turbo_mart_groceries_and_30minute_hot_foo')}
					</p>
				</div>
				<div class="p-6 rounded-2xl bg-[#F8F9FD] border border-slate-200/80 dark:bg-white/[0.03] dark:border-white/10 space-y-2">
					<ShieldCheck class="w-6 h-6 text-[#5B4DFF] dark:text-[#00EB79]" />
					<h3 class="text-base font-bold text-slate-900 dark:text-white">{t('live_gps_sos_safety')}</h3>
					<p class="text-xs text-slate-500 dark:text-white/60 leading-relaxed">
						{t('realtime_route_tracking_verified_captains_and_247')}
					</p>
				</div>
				<div class="p-6 rounded-2xl bg-[#F8F9FD] border border-slate-200/80 dark:bg-white/[0.03] dark:border-white/10 space-y-2">
					<Sparkles class="w-6 h-6 text-[#5B4DFF] dark:text-[#00EB79]" />
					<h3 class="text-base font-bold text-slate-900 dark:text-white">{t('aipowered_experience')}</h3>
					<p class="text-xs text-slate-500 dark:text-white/60 leading-relaxed">
						{t('search_with_voice_plan_meals_and_get_instant_smart')}
					</p>
				</div>
			</div>

			<!-- Partner With KAZI Strip -->
			<div class="rounded-3xl bg-gradient-to-r from-[#5B4DFF] via-indigo-600 to-violet-600 dark:from-[#0A2B1F] dark:via-[#0B3627] dark:to-[#08241A] border border-indigo-500/20 dark:border-[#00EB79]/20 p-7 sm:p-10 flex flex-col lg:flex-row lg:items-center justify-between gap-6 shadow-lg">
				<div class="max-w-xl">
					<p class="text-[11px] font-bold uppercase tracking-[0.2em] text-white/80 dark:text-[#00EB79] mb-2">
						{t('grow_with_kazi')}
					</p>
					<h3 class="text-2xl sm:text-3xl font-black text-white">
						{t('partner_as_a_merchant_rider_or_enterprise')}
					</h3>
				</div>
				<div class="flex flex-wrap gap-3">
					<a href="/merchant/login" class="inline-flex items-center gap-2 px-5 py-3 rounded-xl bg-white hover:bg-slate-100 text-[#5B4DFF] dark:bg-[#00EB79] dark:hover:bg-[#00d46d] dark:text-[#04110D] text-xs font-black transition-colors shadow-xs">
						<Store class="w-4 h-4" />
						<span>{t('merchant_portal')}</span>
					</a>
					<a href="/rider/login" class="inline-flex items-center gap-2 px-5 py-3 rounded-xl bg-white/15 hover:bg-white/25 text-white border border-white/25 dark:bg-white/10 dark:hover:bg-white/20 dark:border-white/15 text-xs font-bold transition-colors">
						<Bike class="w-4 h-4 text-white dark:text-[#00EB79]" />
						<span>{t('become_a_rider_21')}</span>
					</a>
					<a href="/corporate" class="inline-flex items-center gap-2 px-5 py-3 rounded-xl bg-white/15 hover:bg-white/25 text-white border border-white/25 dark:bg-white/10 dark:hover:bg-white/20 dark:border-white/15 text-xs font-bold transition-colors">
						<Briefcase class="w-4 h-4 text-white dark:text-[#00EB79]" />
						<span>{t('kazi_business')}</span>
					</a>
				</div>
			</div>
		</div>
	</section>
{/snippet}

{#snippet railOf(sec: HomeSection, mode: 'recommended' | 'category' | 'trending' | 'popular', fallbackTitle: string, eager: boolean = false)}
	{@const scope = sec.config.scope ?? 'local'}
	<HomeStoreRail
		{mode}
		{scope}
		{eager}
		showOutOfZoneFallback={false}
		businessType={sec.config.business_type ?? ''}
		limit={sec.config.limit ?? 12}
		eyebrow={scope === 'global' ? (t('global_delivery')) : scope === 'collection' ? (t('ui_collection')) : mode === 'recommended' ? (t('ui_for_you')) : ''}
		title={loc(sec.title_en, sec.title_bn, fallbackTitle)}
		subtitle={loc(sec.subtitle_en, sec.subtitle_bn)}
		href={sec.config.href ?? ''}
		linkLabel={sec.config.href ? (t('ui_see_all')) : ''}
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
		{#if userLocation.isServiceable !== false && sec.id === [...parts.before, ...parts.after].find((s) => s.type === 'recommended')?.id}
			<div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 pt-6">
				<PromoClaimStrip />
			</div>
		{/if}
	{:else if sec.type === 'services'}
		{@render servicesBlock(sec)}
	{:else if sec.type === 'global_services'}
		{@render globalBlock(sec)}
	{:else if sec.type === 'ad_slot'}
		<HomeAdSlot placement={sec.config.placement ?? 'banner'} limit={sec.config.limit ?? 3} />
	{:else if sec.type === 'category_stores'}
		{@render railOf(sec, 'category', '')}
	{:else if sec.type === 'trending'}
		{@render railOf(sec, 'trending', t('ui_trending'))}
	{:else if sec.type === 'popular'}
		{@render railOf(sec, 'popular', t('ui_popular'))}
	{:else if sec.type === 'trust'}
		{@render trustBlock()}
	{/if}
{/snippet}
