<script lang="ts">
	import StorefrontVertical from '$lib/components/verticals/storefront-vertical.svelte';
	import WetMarketShopper from '$lib/components/grocery/WetMarketShopper.svelte';
	import VerticalAdsSlot from '$lib/components/ads/VerticalAdsSlot.svelte';
	import SeoHead from '$lib/components/shared/SeoHead.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
</script>

<SeoHead
	seoEntity="vertical"
	seoSlug="grocery"
	fallbackTitle={t('fresh_grocery_supermarkets_kazi_superapp')}
	fallbackDescription="Handpicked fresh vegetables, fish, meat, seasonal fruits, and authentic spices delivered straight to your door on KAZI."
	fallbackKeywords={['grocery delivery', 'fresh vegetables', 'supermarket', 'KAZI Grocery']}
/>

<div class="max-w-7xl mx-auto pt-3">
	<VerticalAdsSlot vertical="grocery" />
</div>

<StorefrontVertical
	vertical="grocery"
	title="Fresh Market & Groceries"
	titleBn="Fresh Market & Groceries"
	subtitle="Handpicked fresh vegetables, fish, meat, seasonal fruits, and authentic spices delivered straight from the market"
	subtitleBn="Handpicked fresh vegetables, fish, meat, seasonal fruits, and authentic spices delivered straight from the market"
	badgeText="Morning Fresh Collection"
	badgeTextBn="Morning Fresh Collection"
	accent="from-[#062A20] via-[#0B4030] to-[#052018] border border-[#00EB79]/25"
	categories={[
		{ key: 'vegetables', en: 'Vegetables', bn: '' },
		{ key: 'fish_meat', en: 'Fish & Meat', bn: '' },
		{ key: 'fruits', en: 'Fruits', bn: '' },
		{ key: 'oil_spices', en: 'Oil & Spices', bn: '' }
	]}
/>

<WetMarketShopper />
