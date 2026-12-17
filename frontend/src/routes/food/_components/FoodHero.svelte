<script lang="ts">
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { Zap } from 'lucide-svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import VerticalAiHero, { type VerticalPromptPill } from '$lib/components/shared/VerticalAiHero.svelte';
	import type { RestaurantNearby } from '../_lib/types';

	interface Props {
		currentLocationName: any;
		handleFoodHeroSearch: (...args: any[]) => any;
		isBn: any;
		isMartMode: any;
		restaurants: RestaurantNearby[];
		scrollToFoodDiscovery: (...args: any[]) => any;
		searchQuery: string;
		clearSearch: () => void;
		showLocationModal: boolean;
	}

	let {
		currentLocationName,
		handleFoodHeroSearch,
		isBn,
		isMartMode,
		restaurants,
		scrollToFoodDiscovery,
		searchQuery = $bindable(),
		clearSearch,
		showLocationModal = $bindable()
	}: Props = $props();

	let activeLocationLabel = $derived(userLocation.areaName || currentLocationName || 'Set area');
	let badgeDetail = $derived(
		restaurants.length > 0
			? `${restaurants.length} live kitchens near ${activeLocationLabel}`
			: `Fast delivery across ${activeLocationLabel}`
	);

	function runQuickFoodSearch(term: string) {
		searchQuery = term;
		handleFoodHeroSearch();
	}

	let foodPrompts = $derived<VerticalPromptPill[]>([
		{
			emoji: '🍜',
			mobileLabel: isBn ? 'বিরিয়ানি' : 'Biryani',
			label: isBn ? 'কাছাকাছি গরম বিরিয়ানি' : 'Hot biryani near me',
			onClick: () => runQuickFoodSearch('biryani')
		},
		{
			emoji: '🍔',
			mobileLabel: isBn ? 'বার্গার' : 'Burgers',
			label: isBn ? 'বার্গার ও ফাস্ট ফুড' : 'Burgers & fast food',
			onClick: () => runQuickFoodSearch('burger')
		},
		{
			emoji: '⭐',
			mobileLabel: isBn ? 'রেস্টুরেন্ট' : 'Explore All',
			label: isBn ? 'সব রেস্টুরেন্ট দেখুন' : 'Browse all nearby kitchens',
			highlight: true,
			onClick: () => scrollToFoodDiscovery('food-sticky-categories')
		}
	]);
</script>

{#if !isMartMode}
	<VerticalAiHero
		badgeTitle={t('kazi_food')}
		{badgeDetail}
		title={isBn ? 'পছন্দের খাবার পৌঁছে যাবে' : 'Get your food on time,'}
		titleAccent={isBn ? 'দ্রুত ও গরম' : 'anytime'}
		subtitle={t('your_favourite_restaurants_delivered_in_minutes')}
		accent="emerald"
		bind:query={searchQuery}
		placeholder={t('search_for_restaurants_or_dish')}
		ctaLabel={isBn ? 'খুঁজুন' : 'Search'}
		locationLabel={activeLocationLabel}
		onLocationClick={() => (showLocationModal = true)}
		onSearchSubmit={() => handleFoodHeroSearch()}
		onClearSearch={clearSearch}
		prompts={foodPrompts}
	>
		{#snippet extraActions()}
			<span
				class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-emerald-50/90 dark:bg-emerald-500/12 border border-emerald-200/80 dark:border-emerald-500/30 text-[11px] sm:text-xs font-bold text-emerald-800 dark:text-emerald-200"
			>
				<Zap class="w-3.5 h-3.5 text-[#059669] dark:text-[#00EB79]" />
				<span>{t('fast_delivery')}</span>
			</span>
			<span
				class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-white/90 dark:bg-slate-900/85 border border-slate-200/90 dark:border-slate-700/80 text-[11px] sm:text-xs font-bold text-slate-700 dark:text-slate-200"
			>
				<span class="text-[#059669] dark:text-[#00EB79] font-black">{i18n.formatPrice(0)}</span>
				<span>{t('delivery_with_kazi')}</span>
			</span>
		{/snippet}
	</VerticalAiHero>
{/if}
