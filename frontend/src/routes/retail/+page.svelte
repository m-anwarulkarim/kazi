<script lang="ts">
	import StorefrontVertical from '$lib/components/verticals/storefront-vertical.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';

	let isBn = $derived(i18n.isBangla);
</script>

<svelte:head>
	<title>{isBn ? 'রিটেইল ও ট্রলি স্টোর | KAZI SuperApp' : 'Retail & Trolley Stores | KAZI SuperApp'}</title>
</svelte:head>

<StorefrontVertical
	vertical="retail"
	title="Retail & Trolley Stores"
	titleBn="রিটেইল ও ট্রলি স্টোর"
	subtitle="Shop super stores, pound stores, and local corner shops delivered fast to your door"
	subtitleBn="সুপার স্টোর, পাউন্ড স্টোর এবং পাড়ার কর্নার শপ থেকে দ্রুত ডেলিভারি"
	badgeText="Retail · Trolley"
	badgeTextBn="রিটেইল · ট্রলি"
	accent="from-[#072B1F] via-[#0B3D2C] to-[#062218] border border-[#00EB79]/25"
	categories={[
		{ key: 'super_store', en: 'Super Store', bn: 'সুপার স্টোর' },
		{ key: 'pound_store', en: 'Pound Store', bn: 'পাউন্ড স্টোর' },
		{ key: 'corner_shop', en: 'Corner Shop', bn: 'কর্নার শপ' }
	]}
/>
