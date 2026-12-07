<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { syncUrl } from '$lib/utils/sync-url';
	import { ArrowLeft, Search } from 'lucide-svelte';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { NativeSelect, NativeSelectOption } from '$lib/components/ui/native-select/index.js';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import GlobalProductsGrid from '../_components/GlobalProductsGrid.svelte';
	import type { GlobalProductItem } from '../_lib/types';

	const tr = (bn: string, en: string) => (i18n.isBangla ? bn : en);

	let search = $state(page.url.searchParams.get('q') ?? '');
	let category = $state(page.url.searchParams.get('type') ?? 'all');
	let products = $state<GlobalProductItem[]>([]);
	let origin = $state(page.url.searchParams.get('from') ?? '');
	let sort = $state(page.url.searchParams.get('sort') === 'fastest' ? 'fastest' : 'default');
	const origins = $derived([...new Set(products.map((p) => p.country_code).filter((c): c is string => !!c))].sort());
	const shown = $derived.by(() => {
		const list = origin ? products.filter((p) => p.country_code === origin) : [...products];
		return sort === 'fastest' ? list.sort((a, b) => (a.estimated_days || 999) - (b.estimated_days || 999)) : list;
	});
	const countryName = (code: string) => {
		try {
			return new Intl.DisplayNames([i18n.isBangla ? 'bn' : 'en'], { type: 'region' }).of(code) ?? code;
		} catch {
			return code;
		}
	};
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
		if (origin) params.set('from', origin);
		if (sort !== 'default') params.set('sort', sort);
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

	<div class="flex flex-wrap gap-2">
		<NativeSelect bind:value={origin} aria-label={tr('কোন দেশের', 'Origin country')}>
			<NativeSelectOption value="">{tr('সব দেশ', 'All countries')}</NativeSelectOption>
			{#each origins as code (code)}<NativeSelectOption value={code}>{countryName(code)}</NativeSelectOption>{/each}
			{#if origin && !origins.includes(origin)}<NativeSelectOption value={origin}>{countryName(origin)}</NativeSelectOption>{/if}
		</NativeSelect>
		<NativeSelect bind:value={sort} aria-label={tr('সাজান', 'Sort')}>
			<NativeSelectOption value="default">{tr('সাধারণ ক্রম', 'Default order')}</NativeSelectOption>
			<NativeSelectOption value="fastest">{tr('দ্রুত পৌঁছায় আগে', 'Fastest delivery first')}</NativeSelectOption>
		</NativeSelect>
	</div>

	{#if failed}
		<div class="rounded-2xl border border-dashed py-14 text-center text-sm text-muted-foreground" role="alert">
			{tr('পণ্য আনা যায়নি।', 'Could not load products.')}
			<Button variant="link" onclick={() => attempt++}>{tr('আবার চেষ্টা করুন', 'Try again')}</Button>
		</div>
	{:else}
		<GlobalProductsGrid products={shown} {loading} searchQuery={search} selectedCategory={category} onCategoryChange={(c) => (category = c)} />
	{/if}
</div>
