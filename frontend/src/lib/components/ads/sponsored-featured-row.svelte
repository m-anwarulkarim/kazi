<script lang="ts">
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { mediaUrl } from '$lib/utils/media-url';
	import { PLACEHOLDER_IMG } from '$lib/utils/placeholder';
	import { getAdStyleToken, resolveAdHref, resolveAdCtaText } from './ad-styles';
	import { Star, Megaphone, ChevronRight } from 'lucide-svelte';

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
	let featuredAds = $derived(
		ads.filter((a) => a.type === 'featured' || (Array.isArray(a.placements) && a.placements.includes('featured')))
	);
	let trackedIds = new Set<string>();

	function trackImpression(ad: SponsoredAd) {
		if (trackedIds.has(ad.id)) return;
		trackedIds.add(ad.id);
		api.post(`/ads/${ad.id}/event`, {
			event_type: 'impression',
			placement: 'featured_section',
			ad_set_id: ad.ad_set_id,
			ad_id: ad.ad_id
		}).catch(() => {});
	}

	function handleClick(ad: SponsoredAd) {
		api.post(`/ads/${ad.id}/event`, {
			event_type: 'click',
			placement: 'featured_section',
			ad_set_id: ad.ad_set_id,
			ad_id: ad.ad_id
		}).catch(() => {});
	}

	// Track impressions on mount
	$effect(() => {
		featuredAds.forEach(trackImpression);
	});
</script>

{#if featuredAds.length > 0}
	<section class="px-4 py-3">
		<!-- Section header -->
		<div class="flex items-center gap-2 mb-3">
			<div class="w-7 h-7 rounded-lg bg-amber-100 dark:bg-amber-900/30 flex items-center justify-center">
				<Megaphone class="w-4 h-4 text-amber-600" />
			</div>
			<h2 class="text-base font-bold text-slate-800 dark:text-white">
				{t('featured_for_you')}
			</h2>
		</div>

		<!-- Horizontal scroll row -->
		<div class="flex gap-3 overflow-x-auto scrollbar-hide pb-2 -mx-1 px-1">
			{#each featuredAds as ad (ad.id)}
				{@const st = getAdStyleToken(ad.style_preset)}
				<a
					href={resolveAdHref(ad)}
					class="flex-shrink-0 w-56 group"
					onclick={() => handleClick(ad)}
				>
					<div class="relative rounded-xl overflow-hidden shadow-md bg-white dark:bg-slate-800 border {st.cardClass} transition-shadow group-hover:shadow-lg">
						<!-- Image -->
						<div class="relative h-28 w-full overflow-hidden">
							<img
								src={ad.media_url ? mediaUrl(ad.media_url) : ad.banner_url ? mediaUrl(ad.banner_url) : ad.logo_url ? mediaUrl(ad.logo_url) : PLACEHOLDER_IMG}
								alt={ad.merchant_name}
								style="filter: {st.imageFilter}"
								onerror={(e) => { (e.currentTarget as HTMLImageElement).src = PLACEHOLDER_IMG; }}
								class="w-full h-full object-cover transition-transform duration-300 group-hover:scale-105"
							/>
							<!-- Sponsored tag -->
							<div class="absolute top-2 left-2 text-[9px] font-bold uppercase tracking-wider px-2 py-0.5 rounded-full {st.badgeClass}">
								{t('featured')}
							</div>
						</div>

						<!-- Content -->
						<div class="p-2.5">
							<div class="flex items-center gap-2 mb-1">
								{#if ad.logo_url}
									<img
										src={mediaUrl(ad.logo_url)}
										alt=""
										onerror={(e) => { (e.currentTarget as HTMLImageElement).style.display = 'none'; }}
										class="w-7 h-7 rounded-full border border-slate-200 dark:border-slate-600 object-cover"
									/>
								{/if}
								<div class="flex-1 min-w-0">
									<h3 class="text-sm font-bold text-slate-800 dark:text-white truncate">
										{ad.merchant_name}
									</h3>
								</div>
							</div>

							{#if ad.headline}
								<p class="text-xs text-slate-600 dark:text-slate-300 line-clamp-1 mb-1.5">{ad.headline}</p>
							{/if}

							<div class="flex items-center justify-between">
								<div class="flex items-center gap-1">
									<Star class="w-3.5 h-3.5 text-amber-500 fill-amber-500" />
									<span class="text-xs font-medium text-slate-700 dark:text-slate-300">
										{ad.rating_avg.toFixed(1)}
									</span>
									{#if ad.rating_count > 0}
										<span class="text-[10px] text-slate-400">({ad.rating_count})</span>
									{/if}
								</div>
								{#if ad.cta_text || ad.merchant_slug || ad.merchant_id}
									<span class="text-[10px] font-bold text-emerald-600 dark:text-emerald-400 flex items-center gap-0.5">
										{resolveAdCtaText(ad.cta_text, isBn)}
										<ChevronRight class="w-3 h-3" />
									</span>
								{/if}
							</div>
						</div>
					</div>
				</a>
			{/each}
		</div>
	</section>
{/if}
