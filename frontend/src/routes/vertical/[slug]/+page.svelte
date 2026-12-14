<script lang="ts">
	import { page } from '$app/state';
	import StorefrontVertical from '$lib/components/verticals/storefront-vertical.svelte';
	import SeoHead from '$lib/components/shared/SeoHead.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';

	let isBn = $derived(i18n.isBangla);
	let slug = $derived((page.params.slug || 'retail').trim());

	function humanize(raw: string): string {
		return raw
			.replace(/[-_]+/g, ' ')
			.replace(/\b\w/g, (ch) => ch.toUpperCase());
	}

	let title = $derived(humanize(slug));
</script>

<SeoHead
	seoEntity="vertical"
	seoSlug={slug}
	fallbackTitle={`${title} | KAZI SuperApp`}
	fallbackDescription={`Explore verified ${title.toLowerCase()} stores near you with fast doorstep delivery on KAZI SuperApp.`}
	fallbackKeywords={[title.toLowerCase(), 'delivery', 'KAZI SuperApp']}
/>

<StorefrontVertical
	vertical={slug}
	{title}
	titleBn={title}
	subtitle={`Explore verified ${title.toLowerCase()} stores near you with fast doorstep delivery`}
	subtitleBn={`Explore verified ${title.toLowerCase()} stores near you with fast doorstep delivery`}
	badgeText={t('ui_verified_stores')}
	badgeTextBn={t('ui_verified_stores')}
	accent="from-[#072B1F] via-[#0B3D2C] to-[#062218] border border-[#00EB79]/25"
/>
