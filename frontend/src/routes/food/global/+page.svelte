<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { syncUrl } from '$lib/utils/sync-url';
	import { ArrowLeft, Search } from 'lucide-svelte';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import GlobalProductsGrid from '../_components/GlobalProductsGrid.svelte';
	import type { GlobalProductItem } from '../_lib/types';

	const tr = (bn: string, en: string) => (i18n.isBangla ? bn : en);

	let search = $state(page.url.searchParams.get('q') ?? '');
	let category = $state(page.url.searchParams.get('type') ?? 'all');
	let products = $state<GlobalProductItem[]>([]);
	let loading = $state(true);
	let failed = $state(false);
	let attempt = $state(0);
	let mounted = $state(false);
	onMount(() => {
		mounted = true;
	});

	let seq = 0;
	async function load(q: string, type: string, code: string) {
		const mine = ++seq;
		loading = true;
		failed = false;
		const params = new URLSearchParams({ limit: '60' });
		if (type !== 'all') params.set('shipping_type', type);
		if (q) params.set('q', q);
		if (code) params.set('country', code);
		try {
			const res = await api.get<GlobalProductItem[]>(`/restaurants/global-products?${params}`);
			if (mine === seq) products = res.success && Array.isArray(res.data) ? res.data : [];
		} catch {
			if (mine === seq) failed = true;
		} finally {
			if (mine === seq) loading = false;
		}
	}

	$effect(() => {
		const q = search.trim();
		const type = category;
		const code = country.code;
		void attempt;
		const timer = setTimeout(() => void load(q, type, code), q ? 350 : 0);
		return () => clearTimeout(timer);
	});

	// keep the filters in the address, so Back and shared links restore them
	$effect(() => {
		const params = new URLSearchParams();
		if (search.trim()) params.set('q', search.trim());
		if (category !== 'all') params.set('type', category);
		if (!mounted) return;
		syncUrl(`/food/global${params.size ? `?${params}` : ''}`);
	});
</script>

<svelte:head><title>{tr('গ্লোবাল পণ্য', 'Worldwide products')} | KAZI</title></svelte:head>

<div class="mx-auto max-w-7xl space-y-5 px-4 py-6 sm:px-6 lg:px-8">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<Button variant="outline" size="sm" href="/food"><ArrowLeft />{tr('ফুডে ফিরুন', 'Back to food')}</Button>
		<div class="relative w-full sm:w-80">
			<Search class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
			<Input type="search" class="pl-9" bind:value={search} placeholder={tr('গ্লোবাল পণ্য খুঁজুন', 'Search worldwide products')} aria-label={tr('খুঁজুন', 'Search')} />
		</div>
	</div>

	{#if failed}
		<div class="rounded-2xl border border-dashed py-14 text-center text-sm text-muted-foreground" role="alert">
			{tr('পণ্য আনা যায়নি।', 'Could not load products.')}
			<Button variant="link" onclick={() => attempt++}>{tr('আবার চেষ্টা করুন', 'Try again')}</Button>
		</div>
	{:else}
		<GlobalProductsGrid {products} {loading} searchQuery={search} selectedCategory={category} onCategoryChange={(c) => (category = c)} />
	{/if}
</div>
