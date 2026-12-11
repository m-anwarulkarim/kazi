<script lang="ts">
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { mediaUrl } from '$lib/utils/media-url';
	import { PLACEHOLDER_IMG } from '$lib/utils/placeholder';
	import { t } from '$lib/i18n/index.svelte.js';
	import SponsoredBannerAds from './sponsored-banner-ads.svelte';
	import { resolveAdHref } from './ad-styles';
	import { observeViewability, trackAdClick } from './ad-attribution';
	import { Megaphone, Star, ArrowRight } from 'lucide-svelte';

	interface Props {
		vertical: string;
		showBanners?: boolean;
		showSponsoredStrip?: boolean;
	}

	let { vertical, showBanners = true, showSponsoredStrip = true }: Props = $props();

	let ads = $state<any[]>([]);
	let trackedIds = new Set<string>();

	const sponsoredListings = $derived(
		ads.filter(
			(a) =>
				a.type === 'sponsored_search' ||
				a.type === 'featured' ||
				(Array.isArray(a.placements) &&
					(a.placements.includes('sponsored_search') || a.placements.includes('featured')))
		)
	);

	function trackImp(ad: any) {
		if (trackedIds.has(ad.id)) return;
		trackedIds.add(ad.id);
		api
			.post(`/ads/${ad.id}/event`, {
				event_type: 'impression',
				placement: 'sponsored_search',
				ad_set_id: ad.ad_set_id,
				ad_id: ad.ad_id
			})
			.catch(() => {});
	}

	$effect(() => {
		const cc = country.code || '';
		const v = vertical;
		if (!v) return;
		const params = new URLSearchParams({
			limit: '8',
			device: 'web',
			vertical: v
		});
		if (cc && cc !== 'ALL') params.set('country', cc);
		api
			.get<any[]>(`/ads/active?${params.toString()}`)
			.then((res) => {
				if (res.success && Array.isArray(res.data)) {
					ads = res.data;
				}
			})
			.catch(() => {});
	});
</script>

{#if ads.length > 0}
	<div class="space-y-4">
		{#if showBanners}
			<SponsoredBannerAds {ads} />
		{/if}

		{#if showSponsoredStrip && sponsoredListings.length > 0}
			<section class="px-4" aria-label={t('sponsored')}>
				<div class="flex items-center gap-2 mb-2.5">
					<span class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-amber-100 dark:bg-amber-900/30 text-amber-800 dark:text-amber-300 text-[11px] font-bold">
						<Megaphone class="w-3 h-3" />
						{t('sponsored')}
					</span>
				</div>
				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3.5">
					{#each sponsoredListings.slice(0, 3) as ad (ad.id)}
						<a
							use:observeViewability={() => trackImp(ad)}
							href={resolveAdHref(ad)}
							onclick={() => trackAdClick(ad, 'sponsored_search')}
							class="group rounded-2xl border border-amber-300/50 dark:border-amber-500/20 bg-amber-50/40 dark:bg-amber-950/15 p-3 flex items-center gap-3 hover:shadow-md transition-all"
						>
							<img
								src={mediaUrl(ad.media_url || ad.banner_url || ad.logo_url) || PLACEHOLDER_IMG}
								alt={ad.merchant_name}
								onerror={(e) => ((e.currentTarget as HTMLImageElement).src = PLACEHOLDER_IMG)}
								class="w-16 h-16 rounded-xl object-cover shrink-0 bg-slate-100"
							/>
							<div class="min-w-0 flex-1 space-y-0.5">
								<div class="flex items-center justify-between gap-2">
									<span class="text-sm font-bold text-slate-900 dark:text-white truncate group-hover:text-amber-600">
										{ad.merchant_name}
									</span>
									<span class="inline-flex items-center gap-0.5 text-[11px] font-bold text-amber-600 shrink-0">
										<Star class="w-3 h-3 fill-amber-500 text-amber-500" />
										{Number(ad.rating_avg || 0).toFixed(1)}
									</span>
								</div>
								{#if ad.headline}
									<p class="text-xs text-slate-600 dark:text-slate-300 line-clamp-1">{ad.headline}</p>
								{/if}
								<span class="inline-flex items-center gap-1 text-[11px] font-bold text-amber-700 dark:text-amber-400">
									{ad.cta_text || t('view_menu')}
									<ArrowRight class="w-3 h-3" />
								</span>
							</div>
						</a>
					{/each}
				</div>
			</section>
		{/if}
	</div>
{/if}
