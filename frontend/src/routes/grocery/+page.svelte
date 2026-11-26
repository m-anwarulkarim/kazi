<script lang="ts">
	import StorefrontVertical from '$lib/components/verticals/storefront-vertical.svelte';
	import WetMarketShopper from '$lib/components/grocery/WetMarketShopper.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
</script>

<svelte:head>
	<title>{t('fresh_grocery_supermarkets_kazi_superapp')}</title>
</svelte:head>

<StorefrontVertical
	vertical="grocery"
	title="Fresh Market & Groceries"
	titleBn="তাজা কাঁচাবাজার ও গ্রোসারি"
	subtitle="Handpicked fresh vegetables, fish, meat, seasonal fruits, and authentic spices delivered straight from the market"
	subtitleBn="সরাসরি বাজার থেকে বাছাইকৃত তাজা সবজি, মাছ, মাংস, ফলমূল ও খাঁটি মসলা"
	badgeText="Morning Fresh Collection"
	badgeTextBn="সকালের ফ্রেশ কালেকশন"
	accent="from-[#062A20] via-[#0B4030] to-[#052018] border border-[#00EB79]/25"
	categories={[
		{ key: 'vegetables', en: 'Vegetables', bn: 'সবজি' },
		{ key: 'fish_meat', en: 'Fish & Meat', bn: 'মাছ ও মাংস' },
		{ key: 'fruits', en: 'Fruits', bn: 'ফলমূল' },
		{ key: 'oil_spices', en: 'Oil & Spices', bn: 'তেল ও মসলা' }
	]}
/>

<WetMarketShopper />
