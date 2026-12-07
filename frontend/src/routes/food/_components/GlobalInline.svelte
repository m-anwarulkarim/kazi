<script lang="ts">
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { sectionSize } from '$lib/utils/section-size.svelte';
	import GlobalProductsGrid from './GlobalProductsGrid.svelte';
	import type { GlobalProductItem } from '../_lib/types';

	/** Worldwide products opened inside the food page. */
	let { searchQuery = '' }: { searchQuery?: string } = $props();
	const tr = (bn: string, en: string) => (i18n.isBangla ? bn : en);

	let products = $state<GlobalProductItem[]>([]);
	let category = $state('all');
	let loading = $state(true);
	let failed = $state(false);
	let attempt = $state(0);
	let pages = $state(1);
	let seq = 0;

	$effect(() => {
		const params = new URLSearchParams({ limit: '60' });
		if (category !== 'all') params.set('shipping_type', category);
		if (searchQuery.trim()) params.set('q', searchQuery.trim());
		if (country.code) params.set('country', country.code);
		void attempt;
		const mine = ++seq;
		loading = true;
		failed = false;
		pages = 1;
		api
			.get<GlobalProductItem[]>(`/restaurants/global-products?${params}`)
			.then((res) => {
				if (mine === seq) products = res.success && Array.isArray(res.data) ? res.data : [];
			})
			.catch(() => {
				if (mine === seq) failed = true;
			})
			.finally(() => {
				if (mine === seq) loading = false;
			});
	});

	const shown = $derived(products.slice(0, pages * sectionSize()));
</script>

{#if failed}
	<div class="rounded-2xl border border-dashed py-12 text-center text-sm text-muted-foreground" role="alert">
		{tr('পণ্য আনা যায়নি।', 'Could not load products.')}
		<Button variant="link" onclick={() => attempt++}>{tr('আবার চেষ্টা করুন', 'Try again')}</Button>
	</div>
{:else}
	<GlobalProductsGrid products={shown} {loading} {searchQuery} selectedCategory={category} onCategoryChange={(c) => (category = c)} />
	{#if !loading && shown.length < products.length}
		<div class="flex justify-center">
			<Button variant="outline" onclick={() => pages++}>{tr('আরও দেখুন', 'See more')} ({products.length - shown.length})</Button>
		</div>
	{/if}
{/if}
