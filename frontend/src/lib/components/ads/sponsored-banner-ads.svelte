<script lang="ts">
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { PLACEHOLDER_IMG } from '$lib/utils/placeholder';
	import { getAdStyleToken, resolveAdHref, resolveAdCtaText } from './ad-styles';
	import { Megaphone } from 'lucide-svelte';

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
		headline?: string;
		body?: string;
		media_url?: string;
		cta_text?: string;
		cta_link?: string;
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
	let slideTimer: any = null;
	let trackedIds = new Set<string>();

	$effect(() => {
		if (bannerAds.length > 1) {
			slideTimer = setInterval(() => {
				currentSlide = (currentSlide + 1) % bannerAds.length;
			}, 5000);
			return () => clearInterval(slideTimer);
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
		api.post(`/ads/${ad.id}/event`, {
			event_type: 'click',
			placement: 'home_banner',
			ad_set_id: ad.ad_set_id,
			ad_id: ad.ad_id
		}).catch(() => {});
	}

	// Track impressions for visible ads
	$effect(() => {
		if (bannerAds.length > 0 && bannerAds[currentSlide]) {
			trackImpression(bannerAds[currentSlide]);
		}
	});
</script>

{#if bannerAds.length > 0}
	<section class="px-4 py-3">
		<div class="relative overflow-hidden rounded-2xl shadow-lg">
			{#each bannerAds as ad, idx}
				{@const st = getAdStyleToken(ad.style_preset)}
				<a
					href={resolveAdHref(ad)}
					class="w-full transition-all duration-500 cursor-pointer text-left {idx === currentSlide ? 'block' : 'hidden'}"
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
					{:else}
						<div class="relative h-40 sm:h-48 md:h-56 w-full">
							<img
								src={ad.media_url || ad.banner_url || PLACEHOLDER_IMG}
								alt={ad.name}
								style="filter: {st.imageFilter}"
								class="w-full h-full object-cover"
							/>
							<!-- Gradient overlay -->
							<div class="absolute inset-0 bg-gradient-to-t {st.overlayGradient}"></div>

							<!-- Sponsored badge -->
							<div class="absolute top-3 left-3 flex items-center gap-1.5 bg-white/95 backdrop-blur-sm px-2.5 py-1 rounded-full">
								<Megaphone class="w-3 h-3 text-amber-600" />
								<span class="text-[10px] font-bold text-amber-700 uppercase tracking-wider">
									{t('sponsored')}
								</span>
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
												<img src={ad.logo_url} alt="" class="w-6 h-6 rounded-full border border-white/30 object-cover" />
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

			<!-- Dots indicator -->
			{#if bannerAds.length > 1}
				<div class="absolute bottom-2 right-3 flex gap-1.5">
					{#each bannerAds as _, idx}
						<button
							type="button"
							class="w-1.5 h-1.5 rounded-full transition-all cursor-pointer {idx === currentSlide ? 'bg-white w-4' : 'bg-white/50'}"
							onclick={() => { currentSlide = idx; }}
						></button>
					{/each}
				</div>
			{/if}
		</div>
	</section>
{/if}
