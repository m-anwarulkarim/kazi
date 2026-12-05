<script lang="ts">
	import { page } from '$app/state';
	import StorefrontVertical from '$lib/components/verticals/storefront-vertical.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';

	let isBn = $derived(i18n.isBangla);
	let slug = $derived((page.params.slug || 'retail').trim());

	function humanize(raw: string): string {
		return raw
			.replace(/[-_]+/g, ' ')
			.replace(/\b\w/g, (ch) => ch.toUpperCase());
	}

	let title = $derived(humanize(slug));
</script>

<svelte:head>
	<title>{title} | KAZI SuperApp</title>
</svelte:head>

<StorefrontVertical
	vertical={slug}
	{title}
	titleBn={title}
	subtitle={`Explore verified ${title.toLowerCase()} stores near you with fast doorstep delivery`}
	subtitleBn={`আপনার এলাকার ভেরিফায়েড ${title} স্টোর থেকে দ্রুত ডেলিভারি`}
	badgeText={isBn ? 'ভেরিফায়েড স্টোর' : 'Verified Stores'}
	badgeTextBn="ভেরিফায়েড স্টোর"
	accent="from-[#072B1F] via-[#0B3D2C] to-[#062218] border border-[#00EB79]/25"
/>
