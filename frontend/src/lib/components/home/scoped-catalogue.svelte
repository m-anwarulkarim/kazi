<script lang="ts">
	import { Globe, Layers, MapPin } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import HomeStoreRail from './home-store-rail.svelte';
	import type { HomeScope } from './home-types';

	/**
	 * The one rule for every service page: Local first, then Global, then Collection.
	 *   Local       products from stores inside the visitor's delivery area
	 *   Global      products that ship worldwide (stores already in Local are not repeated)
	 *   Collection  everything, local and global mixed
	 * Each part shows the same rails as the home page (picked for you, trending, popular), for ONE business type.
	 *
	 * `first` lets a visitor who asked for Global or Collection see it first; the rest keep their normal order.
	 * `scopes` lets a page that already renders one part itself (for example its own Local list) show only the others.
	 */
	let {
		businessType,
		service = '',
		scopes = ['local', 'global', 'collection'],
		first = '',
		showSwitcher = true,
		onfirst
	}: {
		businessType: string;
		/** food | pharmacy: also include other stores that really carry this service, not only the stores of this type */
		service?: string;
		scopes?: HomeScope[];
		first?: HomeScope | '';
		showSwitcher?: boolean;
		/** called when the visitor picks a part, so a host page can keep its own tabs in sync */
		onfirst?: (scope: HomeScope | '') => void;
	} = $props();

	const isBn = $derived(i18n.isBangla);
	const ALL: HomeScope[] = ['local', 'global', 'collection'];
	let chosen = $state<HomeScope | ''>('');
	const lead = $derived(chosen || first);

	// default order, with the chosen part moved to the front
	const ordered = $derived.by(() => {
		const base = ALL.filter((s) => scopes.includes(s));
		return lead && base.includes(lead) ? [lead, ...base.filter((s) => s !== lead)] : base;
	});

	const META: Record<HomeScope, { en: string; bn: string; icon: typeof Globe; hintEn: string; hintBn: string }> = {
		local: { en: 'Near you', bn: 'আপনার কাছে', icon: MapPin, hintEn: 'From stores that deliver to your area', hintBn: 'আপনার এলাকায় ডেলিভারি দেয় এমন স্টোর থেকে' },
		global: { en: 'Global', bn: 'গ্লোবাল', icon: Globe, hintEn: 'Ships to you from beyond your area', hintBn: 'আপনার এলাকার বাইরে থেকে আসে' },
		collection: { en: 'Collection', bn: 'কালেকশন', icon: Layers, hintEn: 'Local and global together', hintBn: 'লোকাল ও গ্লোবাল একসাথে' }
	};

	function pick(s: HomeScope) {
		chosen = chosen === s ? '' : s;
		onfirst?.(chosen);
	}
</script>

<div class="space-y-2">
	{#if showSwitcher && scopes.length > 1}
		<div class="mx-auto flex max-w-7xl flex-wrap items-center gap-2 px-4 pt-6 sm:px-6 lg:px-8" role="group" aria-label={isBn ? 'কোন অংশ আগে দেখবেন' : 'Choose what to see first'}>
			<span class="text-xs font-bold text-muted-foreground">{isBn ? 'আগে দেখুন:' : 'See first:'}</span>
			{#each scopes as s (s)}
				{@const M = META[s]}
				<Button type="button" size="sm" variant={lead === s ? 'default' : 'outline'} aria-pressed={lead === s} onclick={() => pick(s)} class="h-8 gap-1.5 rounded-full text-xs">
					<M.icon class="h-3.5 w-3.5" aria-hidden="true" />{isBn ? M.bn : M.en}
				</Button>
			{/each}
		</div>
	{/if}

	{#each ordered as s (s)}
		{@const M = META[s]}
		<div class="catalogue-part">
			<HomeStoreRail mode="recommended" scope={s} cards="products" {businessType} {service} limit={12} eyebrow={isBn ? M.bn : M.en} title={isBn ? 'আপনার জন্য বাছাই' : 'Picked for you'} subtitle={isBn ? M.hintBn : M.hintEn} />
			<HomeStoreRail mode="trending" scope={s} cards="products" {businessType} {service} limit={12} title={isBn ? 'ট্রেন্ডিং' : 'Trending'} />
			<HomeStoreRail mode="popular" scope={s} cards="products" {businessType} {service} limit={12} title={isBn ? 'জনপ্রিয়' : 'Popular'} />
		</div>
	{/each}
</div>
