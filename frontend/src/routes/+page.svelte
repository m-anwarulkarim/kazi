<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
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
		KeyRound,
		UserCheck
	} from 'lucide-svelte';

	// Icon name → component mapping for dynamic services
	const ICON_MAP: Record<string, any> = {
		UtensilsCrossed, Car, Zap, Package, HeartPulse, Wallet,
		Store, Bike, Sparkles, Globe, Flame, Briefcase, Baby, ShieldCheck, KeyRound, UserCheck
	};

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
		is_active: boolean;
		is_global: boolean;
		global_desc: string;
		global_desc_bn: string;
		section: string;
	}

	let isBn = $derived(i18n.locale === 'bn');
	let isMuted = $state(true);
	let videoEl = $state<HTMLVideoElement | null>(null);
	let skipHeroVideo = $state(false);

	// Dynamic services from API
	let allServices = $state<ServiceItem[]>([]);
	let servicesLoaded = $state(false);

	// Local services (section = local or both)
	let localServices = $derived(allServices.filter(s => s.section === 'local' || s.section === 'both'));
	// Global services (section = global or both, AND is_global = true)
	let globalServices = $derived(allServices.filter(s => s.is_global && (s.section === 'global' || s.section === 'both')));

	// Fallback hardcoded services (used while API loads or if API fails)
	const FALLBACK_SERVICES = $derived([
		{ title: t('food'), subtitle: t('top_restaurants_delivered_hot_in_30_mins'), href: '/food', icon: 'UtensilsCrossed', accent: 'dark:from-emerald-500/20 dark:to-teal-500/5 dark:border-emerald-500/20 dark:hover:border-[#00EB79]/60', badge: t('popular') },
		{ title: t('rides'), subtitle: t('bike_car_comfort_rides_across_the_city'), href: '/rides', icon: 'Car', accent: 'dark:from-cyan-500/20 dark:to-emerald-500/5 dark:border-cyan-500/20 dark:hover:border-[#00EB79]/60', badge: t('live_gps') },
		{ title: isBn ? 'কিডস সেফরাইড™' : 'Kids SafeRide™', subtitle: isBn ? 'বাচ্চাদের নিরাপদ স্কুল রাইড, সিক্রেট কোড ও লাইভ ট্র্যাকিং' : 'Safe school commute with secret codeword & vetted CareDrivers', href: '/rides?category=school', icon: 'Baby', accent: 'dark:from-emerald-500/25 dark:to-[#00EB79]/10 dark:border-[#00EB79]/40 dark:hover:border-[#00EB79]/80', badge: isBn ? 'শিশু সুরক্ষা' : 'SafeRide' },
		{ title: t('turbo_mart'), subtitle: t('daily_groceries_essentials_in_15_mins'), href: '/turbo-mart', icon: 'Zap', accent: 'dark:from-lime-500/20 dark:to-emerald-500/5 dark:border-lime-500/20 dark:hover:border-[#00EB79]/60', badge: '15 min' },
		{ title: t('parcel_box'), subtitle: t('instant_doortodoor_city_courier'), href: '/parcel', icon: 'Package', accent: 'dark:from-teal-500/20 dark:to-emerald-500/5 dark:border-teal-500/20 dark:hover:border-[#00EB79]/60', badge: '' },
		{ title: t('pharmacy'), subtitle: t('247_authentic_medicines_healthcare'), href: '/pharmacy', icon: 'HeartPulse', accent: 'dark:from-emerald-500/20 dark:to-green-500/5 dark:border-emerald-500/20 dark:hover:border-[#00EB79]/60', badge: '24/7' },
		{ title: t('kazi_pay'), subtitle: t('instant_wallet_bills_rewards_cashback'), href: '/wallet', icon: 'Wallet', accent: 'dark:from-emerald-500/20 dark:to-cyan-500/5 dark:border-emerald-500/20 dark:hover:border-[#00EB79]/60', badge: '' }
	]);

	// Cycling vertical word
	const WORDS_EN = ['rides', 'food', 'kids school rides', 'groceries', 'parcels', 'medicine'];
	const WORDS_BN = ['রাইডস', 'খাবার', 'বাচ্চাদের স্কুল রাইড', 'গ্রোসারি', 'পার্সেল', 'ওষুধ'];
	let wordIndex = $state(0);
	let timer: ReturnType<typeof setInterval> | null = null;

	let activeWord = $derived(isBn ? WORDS_BN[wordIndex] : WORDS_EN[wordIndex]);

	function getIcon(name: string) {
		return ICON_MAP[name] || Package;
	}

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
			videoEl.muted = true;
			videoEl.play().catch(() => {});
		}
		timer = setInterval(() => {
			wordIndex = (wordIndex + 1) % WORDS_EN.length;
		}, 2400);

		// Fetch dynamic services from API
		try {
			const res = await api.get<ServiceItem[]>('/services/items');
			if (res.success && Array.isArray(res.data) && res.data.length > 0) {
				allServices = res.data;
				servicesLoaded = true;
			}
		} catch {
			// Silently fall back to hardcoded
		}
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
	<section class="kazi-hero-always-dark relative w-full h-[calc(100vh-4rem)] min-h-[580px] max-h-[960px] bg-[#04110D] text-white overflow-hidden rounded-b-[28px] md:rounded-b-[40px] flex flex-col items-center justify-center">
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
				autoplay
				muted
				loop
				playsinline
				preload="metadata"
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
		<div class="relative z-10 max-w-3xl mx-auto px-5 text-center flex flex-col items-center">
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

			<!-- Compact Quick-Switch Pills (Rides · Food · Mart · AI) -->
			<div class="mt-8 flex items-center justify-center flex-wrap gap-2">
				<a href="/rides" class="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-full bg-white/10 hover:bg-white/20 backdrop-blur-md border border-white/15 text-xs font-semibold text-white/90 transition-colors">
					<Car class="w-3.5 h-3.5" />
					{t('rides_17')}
				</a>
				<a href="/rides?category=school" class="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-full bg-[#00EB79]/20 hover:bg-[#00EB79]/30 backdrop-blur-md border border-[#00EB79]/40 text-xs font-bold text-[#00EB79] transition-colors shadow-sm">
					<Baby class="w-3.5 h-3.5" />
					{isBn ? 'কিডস সেফরাইড™' : 'Kids SafeRide™'}
				</a>
				<a href="/food" class="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-full bg-white/10 hover:bg-white/20 backdrop-blur-md border border-white/15 text-xs font-semibold text-white/90 transition-colors">
					<UtensilsCrossed class="w-3.5 h-3.5" />
					{t('food_18')}
				</a>
				<a href="/turbo-mart" class="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-full bg-white/10 hover:bg-white/20 backdrop-blur-md border border-white/15 text-xs font-semibold text-white/90 transition-colors">
					<Zap class="w-3.5 h-3.5" />
					{t('turbo_mart_19')}
				</a>
				<a href="/parcel" class="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-full bg-white/10 hover:bg-white/20 backdrop-blur-md border border-white/15 text-xs font-semibold text-white/90 transition-colors">
					<Package class="w-3.5 h-3.5" />
					{t('parcel_20')}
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
	<!-- 2. CLEAN EVERYTHING-APP SERVICES GRID                     -->
	<!-- ========================================================= -->
	<!-- ========================================================= -->
	<!-- 2. LOCAL SERVICES GRID (Dynamic from API)                 -->
	<!-- ========================================================= -->
	<section id="kazi-services" class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-20 sm:py-24">
		<div class="flex flex-col sm:flex-row sm:items-end justify-between gap-4 mb-12">
			<div>
				<p class="text-xs font-bold uppercase tracking-[0.22em] text-[#5B4DFF] dark:text-[#00EB79] mb-2">
					{t('our_services')}
				</p>
				<h2 class="text-3xl sm:text-4xl font-black tracking-tight text-slate-900 dark:text-white">
					{t('everything_you_need_in_one_tap')}
				</h2>
			</div>
			<a
				href="/ai/assistant"
				class="inline-flex items-center gap-2 text-xs font-bold text-[#5B4DFF] hover:text-[#4838F5] dark:text-[#00EB79] dark:hover:text-emerald-300 transition-colors self-start sm:self-auto"
			>
				<Sparkles class="w-4 h-4" />
				<span>{t('try_kazi_ai_assistant')}</span>
				<ArrowRight class="w-3.5 h-3.5" />
			</a>
		</div>

		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-5">
			{#if servicesLoaded}
				{#each localServices as svc (svc.id)}
					{@const IconComp = getIcon(svc.icon)}
					{@const badgeText = isBn ? (svc.badge_bn || svc.badge) : svc.badge}
					<a
						href={svc.href}
						class="group relative p-6 rounded-3xl bg-white hover:shadow-lg border border-slate-200/80 hover:border-[#5B4DFF]/40 dark:bg-transparent dark:bg-gradient-to-br {svc.accent} backdrop-blur-sm transition-all duration-200 hover:-translate-y-1 flex flex-col justify-between min-h-[180px]"
					>
						<div class="flex items-start justify-between gap-3">
							<div class="w-12 h-12 rounded-2xl bg-[#5B4DFF]/10 border border-[#5B4DFF]/20 text-[#5B4DFF] group-hover:bg-[#5B4DFF] group-hover:text-white dark:bg-[#00EB79]/15 dark:border-[#00EB79]/25 dark:text-[#00EB79] dark:group-hover:bg-[#00EB79] dark:group-hover:text-[#04110D] flex items-center justify-center transition-colors">
								<IconComp class="w-6 h-6" />
							</div>
							{#if badgeText}
								<span class="px-2.5 py-1 rounded-full text-[10px] font-bold bg-[#5B4DFF]/10 text-[#5B4DFF] border border-[#5B4DFF]/20 dark:bg-[#00EB79]/15 dark:text-[#00EB79] dark:border-[#00EB79]/20">
									{badgeText}
								</span>
							{/if}
						</div>
						<div class="mt-6">
							<div class="flex items-center justify-between gap-2">
								<h3 class="text-lg font-extrabold text-slate-900 group-hover:text-[#5B4DFF] dark:text-white dark:group-hover:text-[#00EB79] transition-colors">
									{isBn ? (svc.title_bn || svc.title) : svc.title}
								</h3>
								<ArrowRight class="w-4 h-4 text-slate-400 group-hover:text-[#5B4DFF] dark:text-white/40 dark:group-hover:text-[#00EB79] group-hover:translate-x-1 transition-all" />
							</div>
							<p class="text-xs text-slate-500 dark:text-white/65 mt-1.5 leading-relaxed">
								{isBn ? (svc.subtitle_bn || svc.subtitle) : svc.subtitle}
							</p>
						</div>
					</a>
				{/each}
			{:else}
				<!-- Fallback while loading -->
				{#each FALLBACK_SERVICES as svc}
					{@const IconComp = getIcon(svc.icon)}
					<a
						href={svc.href}
						class="group relative p-6 rounded-3xl bg-white hover:shadow-lg border border-slate-200/80 hover:border-[#5B4DFF]/40 dark:bg-transparent dark:bg-gradient-to-br {svc.accent} backdrop-blur-sm transition-all duration-200 hover:-translate-y-1 flex flex-col justify-between min-h-[180px]"
					>
						<div class="flex items-start justify-between gap-3">
							<div class="w-12 h-12 rounded-2xl bg-[#5B4DFF]/10 border border-[#5B4DFF]/20 text-[#5B4DFF] group-hover:bg-[#5B4DFF] group-hover:text-white dark:bg-[#00EB79]/15 dark:border-[#00EB79]/25 dark:text-[#00EB79] dark:group-hover:bg-[#00EB79] dark:group-hover:text-[#04110D] flex items-center justify-center transition-colors">
								<IconComp class="w-6 h-6" />
							</div>
							{#if svc.badge}
								<span class="px-2.5 py-1 rounded-full text-[10px] font-bold bg-[#5B4DFF]/10 text-[#5B4DFF] border border-[#5B4DFF]/20 dark:bg-[#00EB79]/15 dark:text-[#00EB79] dark:border-[#00EB79]/20">
									{svc.badge}
								</span>
							{/if}
						</div>
						<div class="mt-6">
							<div class="flex items-center justify-between gap-2">
								<h3 class="text-lg font-extrabold text-slate-900 group-hover:text-[#5B4DFF] dark:text-white dark:group-hover:text-[#00EB79] transition-colors">
									{svc.title}
								</h3>
								<ArrowRight class="w-4 h-4 text-slate-400 group-hover:text-[#5B4DFF] dark:text-white/40 dark:group-hover:text-[#00EB79] group-hover:translate-x-1 transition-all" />
							</div>
							<p class="text-xs text-slate-500 dark:text-white/65 mt-1.5 leading-relaxed">
								{svc.subtitle}
							</p>
						</div>
					</a>
				{/each}
			{/if}
		</div>
	</section>

	<!-- ========================================================= -->
	<!-- 2a. KIDS SAFERIDE™ DEDICATED SHOWCASE (HopSkipDrive Standard) -->
	<!-- ========================================================= -->
	<section class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8 sm:py-12">
		<div class="relative rounded-[32px] overflow-hidden bg-gradient-to-br from-emerald-950 via-[#062417] to-slate-950 border border-[#00EB79]/30 p-8 sm:p-12 shadow-2xl">
			<!-- Subtle pattern background -->
			<div class="absolute inset-0 bg-[radial-gradient(#00EB79_1px,transparent_1px)] [background-size:24px_24px] opacity-10"></div>

			<div class="relative z-10 grid grid-cols-1 lg:grid-cols-12 gap-8 items-center">
				<div class="lg:col-span-7 space-y-5">
					<div class="flex items-center gap-2 flex-wrap">
						<span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-extrabold bg-[#00EB79]/15 text-[#00EB79] border border-[#00EB79]/30">
							<ShieldCheck class="w-4 h-4" />
							{isBn ? 'শিশু সুরক্ষা প্ল্যাটফর্ম' : 'Child Safety & School Commute'}
						</span>
						<span class="px-2.5 py-0.5 rounded-full text-[10px] font-bold bg-white/10 text-white/80 border border-white/15">
							HopSkipDrive & Zum Standard
						</span>
					</div>

					<h2 class="text-3xl sm:text-4xl lg:text-5xl font-black text-white tracking-tight leading-[1.15]">
						{isBn ? 'বাচ্চাদের নিরাপদ স্কুল রাইড' : 'Kids SafeRide™ for School & Family'}
					</h2>

					<p class="text-sm sm:text-base text-white/80 leading-relaxed max-w-xl">
						{isBn
							? 'বিশ্বমানের শিশু সুরক্ষা নিশ্চিত করে ডিজাইন করা স্কুল রাইড শেয়ারিং—যেখানে ড্রাইভার কোড-ওয়ার্ড বলে বাচ্চাকে গাড়িতে তুলবেন, লাইভ জিপিএস রুট ট্র্যাকিং থাকবে এবং নির্দিষ্ট গেটে ছবি তুলে নিরাপদ হস্তান্তর সম্পন্ন হবে।'
							: 'Purpose-built for kids aged 5–17. Featuring secret codeword verification before boarding, background-vetted CareDrivers, real-time geofenced route monitoring, and photo-verified drop-off handover.'}
					</p>

					<!-- 4 Key Safety Pillars Mini-grid -->
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-2">
						<div class="flex items-start gap-2.5 p-3 rounded-2xl bg-white/5 border border-white/10">
							<KeyRound class="w-5 h-5 text-[#00EB79] shrink-0 mt-0.5" />
							<div>
								<h4 class="text-xs font-bold text-white">{isBn ? 'সিক্রেট কোড-ওয়ার্ড ভেরিফিকেশন' : 'Secret Codeword Auth'}</h4>
								<p class="text-[11px] text-white/60">{isBn ? 'কোড মিললে তবেই বাচ্চা উঠবে' : 'Driver speaks code before boarding'}</p>
							</div>
						</div>
						<div class="flex items-start gap-2.5 p-3 rounded-2xl bg-white/5 border border-white/10">
							<UserCheck class="w-5 h-5 text-[#00EB79] shrink-0 mt-0.5" />
							<div>
								<h4 class="text-xs font-bold text-white">{isBn ? 'অনুমোদিত ব্যক্তির কাছে হস্তান্তর' : 'Authorized Gate Handover'}</h4>
								<p class="text-[11px] text-white/60">{isBn ? 'নির্দিষ্ট শিক্ষক বা গার্ডের কাছে ডেলিভারি' : 'Direct teacher/guard handover with photo'}</p>
							</div>
						</div>
						<div class="flex items-start gap-2.5 p-3 rounded-2xl bg-white/5 border border-white/10">
							<ShieldCheck class="w-5 h-5 text-[#00EB79] shrink-0 mt-0.5" />
							<div>
								<h4 class="text-xs font-bold text-white">{isBn ? 'ভেরিফায়েড কেয়ার-ড্রাইভার' : 'Verified CareDrivers'}</h4>
								<p class="text-[11px] text-white/60">{isBn ? 'পুলিশ ভেরিফিকেশন ও নারী চালক অগ্রাধিকার' : 'Childcare certified & female captain option'}</p>
							</div>
						</div>
						<div class="flex items-start gap-2.5 p-3 rounded-2xl bg-white/5 border border-white/10">
							<Clock class="w-5 h-5 text-[#00EB79] shrink-0 mt-0.5" />
							<div>
								<h4 class="text-xs font-bold text-white">{isBn ? 'অগ্রিম ও মাসিক স্কুল শিডিউল' : 'Recurring School Commute'}</h4>
								<p class="text-[11px] text-white/60">{isBn ? 'পুরো মাসের স্কুল রাইড এক ক্লিকে বুক' : 'Automated Mon-Fri morning/return rides'}</p>
							</div>
						</div>
					</div>

					<div class="pt-4 flex items-center flex-wrap gap-3">
						<a
							href="/rides?category=school"
							class="inline-flex items-center gap-2 px-6 py-3.5 rounded-2xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] text-sm font-black transition-all shadow-lg shadow-[#00EB79]/20 hover:scale-[1.02] cursor-pointer"
						>
							<Baby class="w-4 h-4" />
							<span>{isBn ? 'কিডস সেফরাইড বুক করুন' : 'Book Kids SafeRide™'}</span>
							<ArrowRight class="w-4 h-4 ml-1" />
						</a>
						<a
							href="/rides"
							class="inline-flex items-center gap-2 px-5 py-3.5 rounded-2xl bg-white/10 hover:bg-white/15 text-white border border-white/15 text-xs font-bold transition-all"
						>
							<span>{isBn ? 'অন্যান্য রাইড দেখুন' : 'Explore All Rides'}</span>
						</a>
					</div>
				</div>

				<!-- Right visual card -->
				<div class="lg:col-span-5 relative">
					<div class="rounded-3xl overflow-hidden border border-white/15 shadow-2xl bg-gradient-to-b from-white/10 to-white/5 p-4 sm:p-6 backdrop-blur-md space-y-4">
						<div class="aspect-[16/10] rounded-2xl overflow-hidden bg-slate-900 relative">
							<img
								src="/images/rides/fleet-kids.jpg"
								alt="Kids SafeRide"
								class="w-full h-full object-cover object-center"
							/>
							<div class="absolute inset-0 bg-gradient-to-t from-black/80 via-transparent to-transparent flex items-end p-4">
								<div class="flex items-center gap-2">
									<span class="w-2.5 h-2.5 rounded-full bg-[#00EB79] animate-pulse"></span>
									<span class="text-xs font-bold text-white">Live GPS & Geofence Active</span>
								</div>
							</div>
						</div>

						<div class="p-3.5 rounded-xl bg-black/40 border border-[#00EB79]/30 flex items-center justify-between">
							<div class="flex items-center gap-2.5">
								<div class="w-8 h-8 rounded-lg bg-[#00EB79]/20 flex items-center justify-center text-[#00EB79]">
									<KeyRound class="w-4 h-4" />
								</div>
								<div>
									<div class="text-[10px] text-slate-400 uppercase font-bold">Secret Codeword</div>
									<div class="text-xs font-black text-[#00EB79] tracking-wider">HAPPYPANDA</div>
								</div>
							</div>
							<span class="px-2 py-1 rounded-md text-[10px] font-bold bg-[#00EB79]/20 text-[#00EB79]">
								Verified
							</span>
						</div>
					</div>
				</div>
			</div>
		</div>
	</section>

	<!-- ========================================================= -->
	<!-- 2b. GLOBAL SERVICES SECTION                               -->
	<!-- ========================================================= -->
	{#if globalServices.length > 0}
		<section class="relative overflow-hidden">
			<!-- Gradient background -->
			<div class="absolute inset-0 bg-gradient-to-br from-indigo-950 via-[#0B1A3E] to-slate-950 dark:from-[#030D08] dark:via-[#051812] dark:to-[#071E14]"></div>
			<div class="absolute inset-0 bg-[url('/images/grid-pattern.svg')] opacity-[0.04]"></div>

			<div class="relative max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-20 sm:py-24">
				<div class="flex flex-col sm:flex-row sm:items-end justify-between gap-4 mb-12">
					<div>
						<div class="flex items-center gap-2 mb-2">
							<Globe class="w-5 h-5 text-cyan-400" />
							<p class="text-xs font-bold uppercase tracking-[0.22em] text-cyan-400">
								{isBn ? 'গ্লোবাল সার্ভিসেস' : 'Global Services'}
							</p>
						</div>
						<h2 class="text-3xl sm:text-4xl font-black tracking-tight text-white">
							{isBn ? 'বিশ্বব্যাপী সেবা' : 'Available Worldwide'}
						</h2>
						<p class="text-sm text-white/60 mt-2 max-w-lg">
							{isBn ? 'আন্তর্জাতিক শিপিং, ক্রস-বর্ডার রাইড এবং গ্লোবাল মার্কেটপ্লেস এক্সেস করুন' : 'Access international shipping, cross-border rides, and global marketplace'}
						</p>
					</div>
					<a
						href="/services?mode=global"
						class="inline-flex items-center gap-2 text-xs font-bold text-cyan-400 hover:text-cyan-300 transition-colors self-start sm:self-auto"
					>
						<span>{isBn ? 'সব গ্লোবাল সার্ভিস দেখুন' : 'View All Global Services'}</span>
						<ArrowRight class="w-3.5 h-3.5" />
					</a>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-5">
					{#each globalServices as svc (svc.id)}
						{@const IconComp = getIcon(svc.icon)}
						{@const badgeText = isBn ? (svc.badge_bn || svc.badge) : svc.badge}
						<a
							href={svc.href_global || svc.href}
							class="group relative p-6 rounded-3xl bg-white/[0.04] hover:bg-white/[0.08] border border-white/10 hover:border-cyan-400/40 backdrop-blur-sm transition-all duration-200 hover:-translate-y-1 flex flex-col justify-between min-h-[180px]"
						>
							<div class="flex items-start justify-between gap-3">
								<div class="w-12 h-12 rounded-2xl bg-cyan-400/15 border border-cyan-400/25 text-cyan-400 group-hover:bg-cyan-400 group-hover:text-slate-900 flex items-center justify-center transition-colors">
									<IconComp class="w-6 h-6" />
								</div>
								<div class="flex items-center gap-1.5">
									<span class="px-2 py-0.5 rounded-full text-[9px] font-bold bg-cyan-400/15 text-cyan-400 border border-cyan-400/20">
										<Globe class="w-2.5 h-2.5 inline -mt-0.5 mr-0.5" />{isBn ? 'গ্লোবাল' : 'GLOBAL'}
									</span>
									{#if badgeText}
										<span class="px-2 py-0.5 rounded-full text-[9px] font-bold bg-white/10 text-white/70 border border-white/15">
											{badgeText}
										</span>
									{/if}
								</div>
							</div>
							<div class="mt-6">
								<div class="flex items-center justify-between gap-2">
									<h3 class="text-lg font-extrabold text-white group-hover:text-cyan-400 transition-colors">
										{isBn ? (svc.title_bn || svc.title) : svc.title}
									</h3>
									<ArrowRight class="w-4 h-4 text-white/30 group-hover:text-cyan-400 group-hover:translate-x-1 transition-all" />
								</div>
								<p class="text-xs text-white/50 mt-1.5 leading-relaxed">
									{isBn ? (svc.global_desc_bn || svc.global_desc || svc.subtitle_bn || svc.subtitle) : (svc.global_desc || svc.subtitle)}
								</p>
							</div>
						</a>
					{/each}
				</div>
			</div>
		</section>
	{/if}

	<!-- ========================================================= -->
	<!-- 3. MINIMAL TRUST PILLARS + PARTNER PORTALS                -->
	<!-- ========================================================= -->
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
</div>
