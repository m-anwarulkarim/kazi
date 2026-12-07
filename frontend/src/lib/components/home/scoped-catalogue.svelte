<script lang="ts">
	import DiscoveryGateway from '$lib/components/discovery/discovery-gateway.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import HomeStoreRail from './home-store-rail.svelte';
	import type { HomeScope } from './home-types';
	import type { HomePart } from './home-parts';

	/**
	 * The one rule for every service page: what is near you shows first; Worldwide and Collection
	 * stay closed until the visitor opens one. Each part has the same sections (picked for you,
	 * trending, popular), for ONE business type.
	 *
	 * `scopes` lets a page that already renders its own local list show only the others.
	 */
	let {
		businessType,
		service = '',
		scopes = ['local', 'global', 'collection']
	}: {
		businessType: string;
		/** food | pharmacy: also include other stores that really carry this service, not only the stores of this type */
		service?: string;
		scopes?: HomeScope[];
	} = $props();

	const isBn = $derived(i18n.isBangla);
	const doors = $derived(scopes.filter((s): s is HomePart => s !== 'local'));
	let openPart = $state<HomePart | null>(null);

	const META: Record<HomeScope, { en: string; bn: string; hintEn: string; hintBn: string }> = {
		local: { en: 'Near you', bn: 'আপনার কাছে', hintEn: 'From stores that deliver to your area', hintBn: 'আপনার এলাকায় ডেলিভারি দেয় এমন স্টোর থেকে' },
		global: { en: 'Global', bn: 'গ্লোবাল', hintEn: 'Ships to you from beyond your area', hintBn: 'আপনার এলাকার বাইরে থেকে আসে' },
		collection: { en: 'Collection', bn: 'কালেকশন', hintEn: 'Local and global together', hintBn: 'লোকাল ও গ্লোবাল একসাথে' }
	};
</script>

{#snippet part(s: HomeScope)}
	{@const M = META[s]}
	<div class="catalogue-part">
		<HomeStoreRail mode="recommended" scope={s} cards="products" {businessType} {service} eyebrow={isBn ? M.bn : M.en} title={isBn ? 'আপনার জন্য বাছাই' : 'Picked for you'} subtitle={isBn ? M.hintBn : M.hintEn} />
		<HomeStoreRail mode="trending" scope={s} cards="products" {businessType} {service} title={isBn ? 'ট্রেন্ডিং' : 'Trending'} />
		<HomeStoreRail mode="popular" scope={s} cards="products" {businessType} {service} title={isBn ? 'জনপ্রিয়' : 'Popular'} />
	</div>
{/snippet}

<div class="space-y-2">
	{#if scopes.includes('local')}
		{@render part('local')}
	{/if}

	{#if doors.length > 0}
		<div class="mx-auto max-w-7xl px-3 py-6 sm:px-6 lg:px-8">
			<DiscoveryGateway parts={doors} pictures={false} selected={openPart} onselect={(p) => (openPart = openPart === p ? null : p)} />
		</div>
		{#if openPart}
			{#key openPart}
				{@render part(openPart)}
			{/key}
		{/if}
	{/if}
</div>
