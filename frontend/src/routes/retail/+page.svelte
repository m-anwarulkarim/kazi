<script lang="ts">
	import StorefrontVertical from '$lib/components/verticals/storefront-vertical.svelte';
	import SeoHead from '$lib/components/shared/SeoHead.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';

	let isBn = $derived(i18n.isBangla);
</script>

<SeoHead
	seoEntity="vertical"
	seoSlug="retail"
	fallbackTitle={t('ui_retail_trolley_stores_kazi_superapp')}
	fallbackDescription="Shop super stores, pound stores, electronics, fashion, and local corner shops delivered fast to your door on KAZI."
	fallbackKeywords={['retail delivery', 'super store', 'online shopping', 'KAZI Retail']}
/>

<StorefrontVertical
	vertical="retail"
	title="Retail & Trolley Stores"
	titleBn="Retail & Trolley Stores"
	subtitle="Shop super stores, pound stores, and local corner shops delivered fast to your door"
	subtitleBn="Shop super stores, pound stores, and local corner shops delivered fast to your door"
	badgeText="Retail · Trolley"
	badgeTextBn="Retail · Trolley"
	accent="from-[#072B1F] via-[#0B3D2C] to-[#062218] border border-[#00EB79]/25"
	categories={[
		{ key: 'super_store', en: 'Super Store', bn: '' },
		{ key: 'pound_store', en: 'Pound Store', bn: '' },
		{ key: 'corner_shop', en: 'Corner Shop', bn: '' }
	]}
/>
