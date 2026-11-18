<script lang="ts">
	import { page } from '$app/state';
	import StorefrontVertical from '$lib/components/verticals/storefront-vertical.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'টার্বো মার্ট (২০ মি.) | KAZI SuperApp' : 'Turbo Mart (20 min) | KAZI SuperApp'}</title>
</svelte:head>

<StorefrontVertical
	vertical="turbo_mart"
	title="KAZI Turbo Mart — Dark Store Express"
	titleBn="কাজী টার্বো মার্ট — ডার্ক স্টোর এক্সপ্রেস"
	subtitle="Daily groceries, dairy, snacks & beverages delivered to your doorstep in 15–25 minutes!"
	subtitleBn="দৈনন্দিন গ্রোসারি, ডেইরি, স্ন্যাকস ও পানীয় মাত্র ১৫–২৫ মিনিটে আপনার দরজায়!"
	badgeText="20 min delivery"
	badgeTextBn="২০ মিনিটে ডেলিভারি"
	accent="from-[#072B1F] via-[#0B3F2D] to-[#062218] border border-[#00EB79]/25"
	categories={[
		{ key: 'dairy', en: 'Dairy', bn: 'ডেইরি' },
		{ key: 'vegetables', en: 'Vegetables', bn: 'সবজি' },
		{ key: 'bakery', en: 'Bakery', bn: 'বেকারি' },
		{ key: 'drinks', en: 'Drinks', bn: 'পানীয়' },
		{ key: 'snacks', en: 'Snacks', bn: 'স্ন্যাকস' },
		{ key: 'essentials', en: 'Essentials', bn: 'নিত্যপণ্য' },
		{ key: 'personal_care', en: 'Personal Care', bn: 'পার্সোনাল কেয়ার' }
	]}
	initialCategory={page.url.searchParams.get('cat') || 'all'}
/>
