<script lang="ts">
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { PLACEHOLDER_IMG } from '$lib/utils/placeholder';
	import { Megaphone } from 'lucide-svelte';

	interface SponsoredAd {
		id: string;
		merchant_id: string;
		merchant_name: string;
		merchant_slug: string;
		logo_url: string;
		banner_url: string;
		rating_avg: number;
		rating_count: number;
		name: string;
		type: string;
		bid_amount: number;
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
	let bannerAds = $derived(ads.filter(a => a.type === 'banner'));
	let currentSlide = $state(0);
	let slideTimer: any = null;

	$effect(() => {
		if (bannerAds.length > 1) {
			slideTimer = setInterval(() => {
				currentSlide = (currentSlide + 1) % bannerAds.length;
			}, 5000);
			return () => clearInterval(slideTimer);
		}
	});

	function trackImpression(ad: SponsoredAd) {
		api.post(`/ads/${ad.id}/event`, { event_type: 'impression', placement: 'home_banner' }).catch(() => {});
	}

	function handleClick(ad: SponsoredAd) {
		api.post(`/ads/${ad.id}/event`, { event_type: 'click', placement: 'home_banner' }).catch(() => {});
		if (ad.cta_link) {
			window.location.href = ad.cta_link;
		} else if (ad.merchant_slug) {
			window.location.href = `/food/${ad.merchant_slug}`;
		}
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
				<button
					type="button"
					class="w-full transition-all duration-500 cursor-pointer {idx === currentSlide ? 'block' : 'hidden'}"
					onclick={() => handleClick(ad)}
				>
					<div class="relative h-40 sm:h-48 md:h-56 w-full">
						<img
							src={ad.media_url || ad.banner_url || PLACEHOLDER_IMG}
							alt={ad.name}
							class="w-full h-full object-cover"
						/>
						<!-- Gradient overlay -->
						<div class="absolute inset-0 bg-gradient-to-t from-black/70 via-black/20 to-transparent"></div>

						<!-- Sponsored badge -->
						<div class="absolute top-3 left-3 flex items-center gap-1.5 bg-white/90 dark:bg-white/20 backdrop-blur-sm px-2.5 py-1 rounded-full">
							<Megaphone class="w-3 h-3 text-amber-600" />
							<span class="text-[10px] font-bold text-amber-700 dark:text-amber-400 uppercase tracking-wider">
								{t('sponsored')}
							</span>
						</div>

						<!-- Content -->
						<div class="absolute bottom-0 left-0 right-0 p-4">
							<div class="flex items-end justify-between">
								<div class="flex-1">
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
											<img src={ad.logo_url} alt="" class="w-6 h-6 rounded-full border border-white/30" />
										{/if}
										<span class="text-white/90 text-xs font-medium">{ad.merchant_name}</span>
									</div>
								</div>
								{#if ad.cta_text}
									<span class="bg-emerald-500 text-white text-xs font-bold px-3 py-1.5 rounded-full whitespace-nowrap ml-3">
										{ad.cta_text}
									</span>
								{/if}
							</div>
						</div>
					</div>
				</button>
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
