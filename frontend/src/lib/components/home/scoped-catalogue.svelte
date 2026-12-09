<script lang="ts">
	import PartChain from '$lib/components/discovery/part-chain.svelte';
	import type { Part } from '$lib/components/discovery/part-chain';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import HomeStoreRail from './home-store-rail.svelte';
	import OutOfZoneState from '$lib/components/shared/OutOfZoneState.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import type { HomeScope } from './home-types';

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
	const doors = $derived(scopes.filter((s): s is Part => s !== 'local'));

	const META: Record<HomeScope, { en: string; bn: string; hintEn: string; hintBn: string }> = {
		local: { en: 'Near you', bn: '', hintEn: 'From stores that deliver to your area', hintBn: '' },
		global: { en: 'Global', bn: '', hintEn: 'Ships to you from beyond your area', hintBn: '' },
		collection: { en: 'Collection', bn: '', hintEn: 'Local and global together', hintBn: '' }
	};
</script>

{#snippet part(s: HomeScope)}
	{@const M = META[s]}
	{#if s === 'local' && userLocation.isServiceable === false}
		<div class="catalogue-part">
			<OutOfZoneState />
		</div>
	{:else}
		<div class="catalogue-part">
			<HomeStoreRail mode="recommended" scope={s} cards="products" {businessType} {service} showOutOfZoneFallback={false} eyebrow={isBn ? M.bn : M.en} title={t('ui_picked_for_you')} subtitle={isBn ? M.hintBn : M.hintEn} />
			<HomeStoreRail mode="trending" scope={s} cards="products" {businessType} {service} showOutOfZoneFallback={false} title={t('ui_trending')} />
			<HomeStoreRail mode="popular" scope={s} cards="products" {businessType} {service} showOutOfZoneFallback={false} title={t('ui_popular')} />
		</div>
	{/if}
{/snippet}

<div class="space-y-2">
	{#if scopes.includes('local')}
		{@render part('local')}
	{/if}

	{#if doors.length > 0}
		<PartChain parts={doors} anchor="catalogue-chooser" pictures={false} content={part} />
	{/if}
</div>
