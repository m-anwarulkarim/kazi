<script lang="ts">
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { mediaUrl } from '$lib/utils/media-url';
	import { PLACEHOLDER_IMG } from '$lib/utils/placeholder';
	import { getAdStyleToken, resolveAdHref, resolveAdCtaText } from './ad-styles';
	import { observeViewability, trackAdClick } from './ad-attribution';
	import { Megaphone, ChevronLeft, ChevronRight, Clock } from 'lucide-svelte';

	interface CarouselCard {
		title?: string;
		subtitle?: string;
		image_url?: string;
		link?: string;
	}

	interface SponsoredAd {
		id: string;
		ad_set_id?: string;
		ad_id?: string;
		merchant_id?: string;
		merchant_name: string;
		merchant_slug: string;
		logo_url: string;
		banner_url: string;
		rating_avg: number;
		rating_count: number;
		name: string;
		type: string;
		bid_amount: number;
		format?: string;
		style_preset?: string;
		placements?: string[];
		carousel_cards?: CarouselCard[] | string;
		headline?: string;
		body?: string;
		media_url?: string;
		cta_text?: string;
		cta_link?: string;
		currency_code?: string;
		ends_at?: string | null;
	}

	interface Props {
		ads: SponsoredAd[];
	}

	let { ads }: Props = $props();

	let isBn = $derived(i18n.isBangla);
	let bannerAds = $derived(
		ads.filter((a) => a.type === 'banner' || (Array.isArray(a.placements) && a.placements.includes('banner')))
	);
	let currentSlide = $state(0);
	let paused = $state(false);
	let isInViewport = $state(false);
	let touchStartX = $state(0);
	let slideTimer: ReturnType<typeof setInterval> | null = null;
	let nowMs = $state(Date.now());
	let trackedIds = new Set<string>();

	function formatTimeLeft(endsAt?: string | null): string {
		if (!endsAt) return '';
		const end = new Date(endsAt).getTime();
		if (!Number.isFinite(end)) return '';
		const diffSec = Math.floor((end - nowMs) / 1000);
		if (diffSec <= 0) return '';
		if (diffSec > 7 * 86400) return '';
		const d = Math.floor(diffSec / 86400);
		const h = Math.floor((diffSec % 86400) / 3600);
		const m = Math.floor((diffSec % 3600) / 60);
		const s = diffSec % 60;
		if (d > 0) return `${d}d ${h}h left`;
		if (h > 0) return `${h}h ${String(m).padStart(2, '0')}m left`;
		return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')} left`;
	}

	const hasTimedAds = $derived(bannerAds.some((a) => Boolean(a.ends_at)));
	const desktopGridAds = $derived(bannerAds.slice(0, 4));

	$effect(() => {
		if (!hasTimedAds) return;
		const tick = setInterval(() => {
			nowMs = Date.now();
		}, 1000);
		return () => clearInterval(tick);
	});

	function parseCarouselCards(raw: SponsoredAd['carousel_cards']): CarouselCard[] {
		if (!raw) return [];
		if (Array.isArray(raw)) return raw;
		if (typeof raw === 'string') {
			try {
				const parsed = JSON.parse(raw);
				return Array.isArray(parsed) ? parsed : [];
			} catch {
				return [];
			}
		}
		return [];
	}

	function handleTouchStart(e: TouchEvent) {
		paused = true;
		touchStartX = e.touches[0]?.clientX ?? 0;
	}

	function handleTouchEnd(e: TouchEvent) {
		paused = false;
		const endX = e.changedTouches[0]?.clientX ?? 0;
		const delta = endX - touchStartX;
		if (Math.abs(delta) > 40) {
			if (delta < 0) nextSlide();
			else prevSlide();
		}
	}

	function prevSlide() {
		if (bannerAds.length <= 1) return;
		currentSlide = (currentSlide - 1 + bannerAds.length) % bannerAds.length;
	}

	function nextSlide() {
		if (bannerAds.length <= 1) return;
		currentSlide = (currentSlide + 1) % bannerAds.length;
	}

	$effect(() => {
		if (bannerAds.length > 1) {
			slideTimer = setInterval(() => {
				if (!paused) {
					currentSlide = (currentSlide + 1) % bannerAds.length;
				}
			}, 5000);
			return () => {
				if (slideTimer) clearInterval(slideTimer);
			};
		}
	});

	function trackImpression(ad: SponsoredAd) {
		if (trackedIds.has(ad.id)) return;
		trackedIds.add(ad.id);
		api.post(`/ads/${ad.id}/event`, {
			event_type: 'impression',
			placement: 'home_banner',
			ad_set_id: ad.ad_set_id,
			ad_id: ad.ad_id
		}).catch(() => {});
	}

	function handleClick(ad: SponsoredAd) {
		trackAdClick(ad, 'home_banner');
	}

	// Track impressions only once the banner is ≥50% visible in viewport
	$effect(() => {
		if (!isInViewport || bannerAds.length === 0) return;
		if (bannerAds[currentSlide]) {
			trackImpression(bannerAds[currentSlide]);
		}
		// On desktop 2-row grid (up to 4 visible banners), track visible grid ads too
		if (typeof window !== 'undefined' && window.innerWidth >= 1024 && desktopGridAds.length >= 2) {
			for (const ad of desktopGridAds) {
				trackImpression(ad);
			}
		}
	});
</script>

{#if bannerAds.length > 0}
	<section
		use:observeViewability={() => (isInViewport = true)}
		class="px-4 py-3"
		aria-label={t('sponsored')}
		onmouseenter={() => (paused = true)}
		onmouseleave={() => (paused = false)}
		ontouchstart={handleTouchStart}
		ontouchend={handleTouchEnd}
	>
		<!-- Desktop 2-Column (up to 2 Rows) Grid when 2+ banner ads exist -->
		{#if desktopGridAds.length >= 2}
			<div class="hidden lg:grid lg:grid-cols-2 gap-4">
				{#each desktopGridAds as ad (ad.id)}
					{@const st = getAdStyleToken(ad.style_preset)}
					{@const countdown = formatTimeLeft(ad.ends_at)}
					<a
						href={resolveAdHref(ad)}
						onclick={() => handleClick(ad)}
						class="group relative block overflow-hidden rounded-2xl shadow-md hover:shadow-xl transition-all border border-slate-200/70 dark:border-white/10"
					>
						<div class="relative h-48 w-full bg-slate-900">
							{#if ad.format === 'video' && ad.media_url}
								<video src={mediaUrl(ad.media_url)} autoplay muted loop playsinline class="w-full h-full object-cover"></video>
							{:else}
								<img
									src={ad.media_url ? mediaUrl(ad.media_url) : ad.banner_url ? mediaUrl(ad.banner_url) : PLACEHOLDER_IMG}
									alt={ad.headline || ad.name}
									style="filter: {st.imageFilter}"
									onerror={(e) => { (e.currentTarget as HTMLImageElement).src = PLACEHOLDER_IMG; }}
									class="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
								/>
							{/if}
							<div class="absolute inset-0 bg-gradient-to-t from-black/75 via-black/25 to-transparent pointer-events-none"></div>
							<div class="absolute top-3 left-3 right-3 flex items-center justify-between gap-2">
								<span class="inline-flex items-center gap-1.5 bg-white/95 backdrop-blur-sm px-2.5 py-1 rounded-full">
									<Megaphone class="w-3 h-3 text-amber-600" />
									<span class="text-[10px] font-bold text-amber-700 uppercase tracking-wider">{t('sponsored')}</span>
								</span>
								{#if countdown}
									<span class="inline-flex items-center gap-1 rounded-full bg-rose-600/95 text-white px-2.5 py-1 text-[10px] font-extrabold font-mono shadow-xs">
										<Clock class="w-3 h-3" />
										{countdown}
									</span>
								{/if}
							</div>
							<div class="absolute bottom-0 left-0 right-0 p-4 flex items-end justify-between gap-3">
								<div class="min-w-0 flex-1">
									{#if ad.headline}
										<h3 class="text-white font-bold text-base leading-tight line-clamp-1">{ad.headline}</h3>
									{/if}
									{#if ad.body}
										<p class="text-white/85 text-xs mt-0.5 line-clamp-1">{ad.body}</p>
									{/if}
									<span class="text-white/90 text-[11px] font-semibold mt-1 block truncate">{ad.merchant_name}</span>
								</div>
								{#if ad.cta_text || ad.merchant_slug || ad.merchant_id}
									<span class="{st.ctaClass} text-xs font-bold px-3 py-1.5 rounded-full whitespace-nowrap shrink-0 shadow-sm">
										{resolveAdCtaText(ad.cta_text, isBn)}
									</span>
								{/if}
							</div>
						</div>
					</a>
				{/each}
			</div>
		{/if}

		<!-- Mobile Carousel (and single-banner Desktop fallback) -->
		<div class="relative overflow-hidden rounded-2xl shadow-lg group/banner {desktopGridAds.length >= 2 ? 'lg:hidden' : ''}">
			{#each bannerAds as ad, idx}
				{@const st = getAdStyleToken(ad.style_preset)}
				<a
					href={resolveAdHref(ad)}
					style="-webkit-tap-highlight-color: transparent;"
					class="w-full cursor-pointer text-left outline-none focus:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500/60 select-none {idx === currentSlide ? 'block' : 'hidden'}"
					onclick={() => handleClick(ad)}
				>
					{#if ad.format === 'text_banner'}
						<div class="p-5 sm:p-6 bg-gradient-to-r from-slate-900 to-slate-800 text-white">
							<div class="flex items-center justify-between gap-2 mb-2">
								<span class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[10px] font-bold uppercase {st.badgeClass}">
									<Megaphone class="w-3 h-3" />
									{t('sponsored')}
								</span>
								<span class="text-xs font-medium text-white/80">{ad.merchant_name}</span>
							</div>
							{#if ad.headline}
								<h3 class="text-white font-bold text-lg sm:text-xl leading-tight">{ad.headline}</h3>
							{/if}
							{#if ad.body}
								<p class="text-white/80 text-sm mt-1">{ad.body}</p>
							{/if}
							{#if ad.cta_text || ad.merchant_slug || ad.merchant_id}
								<span class="inline-block mt-3 text-xs font-bold px-3.5 py-1.5 rounded-full {st.ctaClass}">
									{resolveAdCtaText(ad.cta_text, isBn)}
								</span>
							{/if}
						</div>
					{:else if ad.format === 'carousel'}
						{@const slides = parseCarouselCards(ad.carousel_cards)}
						<div class="p-4 sm:p-5 bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 space-y-3">
							<div class="flex items-center justify-between gap-2">
								<span class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[10px] font-bold uppercase {st.badgeClass}">
									<Megaphone class="w-3 h-3" />
									{t('sponsored')}
								</span>
								<span class="text-xs font-bold text-slate-700 dark:text-slate-200 truncate">{ad.merchant_name}</span>
							</div>
							{#if slides.length > 0}
								<div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-2.5">
									{#each slides.slice(0, 4) as card}
										<div class="rounded-xl border border-slate-200 dark:border-slate-800 overflow-hidden bg-slate-50 dark:bg-slate-950">
											<img
												src={card.image_url ? mediaUrl(card.image_url) : PLACEHOLDER_IMG}
												alt={card.title || ad.merchant_name}
												onerror={(e) => { (e.currentTarget as HTMLImageElement).src = PLACEHOLDER_IMG; }}
												class="w-full h-24 object-cover"
											/>
											<div class="p-2">
												<div class="text-xs font-bold text-slate-900 dark:text-white truncate">{card.title || ad.headline || ad.merchant_name}</div>
												{#if card.subtitle}
													<div class="text-[10px] font-semibold text-indigo-600 dark:text-indigo-400 truncate">{card.subtitle}</div>
												{/if}
											</div>
										</div>
									{/each}
								</div>
							{/if}
							<div class="flex items-center justify-between gap-2">
								<div class="min-w-0">
									{#if ad.headline}
										<h3 class="text-slate-900 dark:text-white font-bold text-sm sm:text-base truncate">{ad.headline}</h3>
									{/if}
									{#if ad.body}
										<p class="text-slate-500 dark:text-slate-400 text-xs truncate">{ad.body}</p>
									{/if}
								</div>
								<span class="{st.ctaClass} text-xs font-bold px-3.5 py-1.5 rounded-full whitespace-nowrap shrink-0">
									{resolveAdCtaText(ad.cta_text, isBn)}
								</span>
							</div>
						</div>
					{:else if ad.format === 'video' && ad.media_url}
						<div class="relative h-44 sm:h-52 md:h-60 w-full bg-black">
							<video
								src={mediaUrl(ad.media_url)}
								autoplay
								muted
								loop
								playsinline
								class="w-full h-full object-cover"
							></video>
							<div class="absolute inset-0 bg-gradient-to-t {st.overlayGradient} pointer-events-none"></div>
							<div class="absolute top-3 left-3 flex items-center gap-1.5 bg-white/95 backdrop-blur-sm px-2.5 py-1 rounded-full">
								<Megaphone class="w-3 h-3 text-amber-600" />
								<span class="text-[10px] font-bold text-amber-700 uppercase tracking-wider">{t('sponsored')}</span>
							</div>
							<div class="absolute bottom-0 left-0 right-0 p-4 flex items-end justify-between gap-2">
								<div class="min-w-0">
									{#if ad.headline}
										<h3 class="text-white font-bold text-lg leading-tight line-clamp-1">{ad.headline}</h3>
									{/if}
									<span class="text-white/90 text-xs font-medium">{ad.merchant_name}</span>
								</div>
								<span class="{st.ctaClass} text-xs font-bold px-3.5 py-1.5 rounded-full whitespace-nowrap shrink-0">
									{resolveAdCtaText(ad.cta_text, isBn)}
								</span>
							</div>
						</div>
					{:else}
						<div class="relative h-44 sm:h-52 md:h-60 w-full">
							<img
								src={ad.media_url ? mediaUrl(ad.media_url) : ad.banner_url ? mediaUrl(ad.banner_url) : PLACEHOLDER_IMG}
								alt={ad.headline || ad.name}
								style="filter: {st.imageFilter}"
								onerror={(e) => { (e.currentTarget as HTMLImageElement).src = PLACEHOLDER_IMG; }}
								class="w-full h-full object-cover"
							/>
							<!-- Gradient overlay -->
							<div class="absolute inset-0 bg-gradient-to-t {st.overlayGradient}"></div>

							<!-- Sponsored badge + Time-bound countdown -->
							<div class="absolute top-3 left-3 right-3 flex items-center justify-between gap-2">
								<div class="flex items-center gap-1.5 bg-white/95 backdrop-blur-sm px-2.5 py-1 rounded-full">
									<Megaphone class="w-3 h-3 text-amber-600" />
									<span class="text-[10px] font-bold text-amber-700 uppercase tracking-wider">
										{t('sponsored')}
									</span>
								</div>
								{#if formatTimeLeft(ad.ends_at)}
									<span class="inline-flex items-center gap-1 rounded-full bg-rose-600/95 text-white px-2.5 py-1 text-[10px] font-extrabold font-mono shadow-xs">
										<Clock class="w-3 h-3" />
										{formatTimeLeft(ad.ends_at)}
									</span>
								{/if}
							</div>

							<!-- Content -->
							<div class="absolute bottom-0 left-0 right-0 p-4">
								<div class="flex items-end justify-between">
									<div class="flex-1 min-w-0">
										{#if ad.headline}
											<h3 class="text-white font-bold text-lg leading-tight line-clamp-1">
												{ad.headline}
											</h3>
										{/if}
										{#if ad.body}
											<p class="text-white/80 text-sm mt-0.5 line-clamp-1">{ad.body}</p>
										{/if}
										<div class="flex items-center gap-2 mt-1.5">
											{#if ad.logo_url}
												<img
													src={mediaUrl(ad.logo_url)}
													alt=""
													onerror={(e) => { (e.currentTarget as HTMLImageElement).style.display = 'none'; }}
													class="w-6 h-6 rounded-full border border-white/30 object-cover"
												/>
											{/if}
											<span class="text-white/90 text-xs font-medium">{ad.merchant_name}</span>
										</div>
									</div>
									{#if ad.cta_text || ad.merchant_slug || ad.merchant_id}
										<span class="{st.ctaClass} text-xs font-bold px-3.5 py-1.5 rounded-full whitespace-nowrap ml-3 shadow-sm">
											{resolveAdCtaText(ad.cta_text, isBn)}
										</span>
									{/if}
								</div>
							</div>
						</div>
					{/if}
				</a>
			{/each}

			<!-- Desktop prev/next controls -->
			{#if bannerAds.length > 1}
				<button
					type="button"
					onclick={(e) => { e.preventDefault(); e.stopPropagation(); prevSlide(); }}
					aria-label="Previous ad"
					class="hidden sm:flex absolute left-3 top-1/2 -translate-y-1/2 w-8 h-8 rounded-full bg-black/45 hover:bg-black/65 text-white items-center justify-center backdrop-blur-xs opacity-0 group-hover/banner:opacity-100 transition-opacity cursor-pointer"
				>
					<ChevronLeft class="w-4 h-4" />
				</button>
				<button
					type="button"
					onclick={(e) => { e.preventDefault(); e.stopPropagation(); nextSlide(); }}
					aria-label="Next ad"
					class="hidden sm:flex absolute right-3 top-1/2 -translate-y-1/2 w-8 h-8 rounded-full bg-black/45 hover:bg-black/65 text-white items-center justify-center backdrop-blur-xs opacity-0 group-hover/banner:opacity-100 transition-opacity cursor-pointer"
				>
					<ChevronRight class="w-4 h-4" />
				</button>
			{/if}
		</div>

		<!-- Clean pagination dots below banner (never overlaps CTA on mobile) -->
		{#if bannerAds.length > 1}
			<div class="flex items-center justify-center gap-1.5 mt-2 {desktopGridAds.length >= 2 ? 'lg:hidden' : ''}">
				{#each bannerAds as _, idx}
					<button
						type="button"
						aria-label="Go to banner {idx + 1}"
						class="h-1.5 rounded-full transition-all cursor-pointer {idx === currentSlide ? 'bg-[#5B4DFF] w-5' : 'bg-slate-300 dark:bg-slate-600 w-1.5'}"
						onclick={() => { currentSlide = idx; }}
					></button>
				{/each}
			</div>
		{/if}
	</section>
{/if}
