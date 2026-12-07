<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { syncUrl } from '$lib/utils/sync-url';
	import { ArrowLeft, Search, X } from 'lucide-svelte';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { NativeSelect, NativeSelectOption } from '$lib/components/ui/native-select/index.js';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import GlobalProductsGrid from '../_components/GlobalProductsGrid.svelte';
	import type { GlobalProductItem } from '../_lib/types';

	const tr = (bn: string, en: string) => (i18n.isBangla ? bn : en);
	const VALID_SORTS = ['default', 'fastest', 'price_asc', 'price_desc'] as const;

	let search = $state(page.url.searchParams.get('q') ?? '');
	let category = $state(page.url.searchParams.get('type') ?? 'all');
	let products = $state<GlobalProductItem[]>([]);
	let origin = $state(page.url.searchParams.get('from') ?? '');
	let sort = $state<string>(
		VALID_SORTS.find((s) => s === page.url.searchParams.get('sort')) ?? 'default'
	);
	let minPrice = $state(page.url.searchParams.get('min') ?? '');
	let maxPrice = $state(page.url.searchParams.get('max') ?? '');

	/** Convert any global product's minor-unit price into the viewer's active display currency (major units). */
	function normalizedPrice(p: GlobalProductItem): number {
		const minor = p.global_price && p.global_price > 0 ? p.global_price : p.price || 0;
		const srcCode = (p.global_currency || p.currency || 'BDT').toUpperCase();
		const dstCode = (i18n.currency || 'BDT').toUpperCase();
		const srcRate = i18n.fxRates[srcCode]?.rate_from_bdt || 1;
		const dstRate = i18n.fxRates[dstCode]?.rate_from_bdt || 1;
		return ((minor / 100) / srcRate) * dstRate;
	}

	const currencySymbol = $derived(i18n.fxRates[i18n.currency]?.symbol ?? i18n.currency);
	const origins = $derived([...new Set(products.map((p) => p.country_code).filter((c): c is string => !!c))].sort());

	const shown = $derived.by(() => {
		const minVal = minPrice.trim() !== '' ? Number(minPrice) : null;
		const maxVal = maxPrice.trim() !== '' ? Number(maxPrice) : null;

		let list = origin ? products.filter((p) => p.country_code === origin) : [...products];
		if (minVal !== null && Number.isFinite(minVal) && minVal >= 0) {
			list = list.filter((p) => normalizedPrice(p) >= minVal);
		}
		if (maxVal !== null && Number.isFinite(maxVal) && maxVal >= 0) {
			list = list.filter((p) => normalizedPrice(p) <= maxVal);
		}

		if (sort === 'fastest') {
			return list.sort((a, b) => (a.estimated_days || 999) - (b.estimated_days || 999));
		}
		if (sort === 'price_asc') {
			return list.sort((a, b) => normalizedPrice(a) - normalizedPrice(b));
		}
		if (sort === 'price_desc') {
			return list.sort((a, b) => normalizedPrice(b) - normalizedPrice(a));
		}
		return list;
	});

	const hasActivePriceFilter = $derived(minPrice.trim() !== '' || maxPrice.trim() !== '');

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
		if (minPrice.trim()) params.set('min', minPrice.trim());
		if (maxPrice.trim()) params.set('max', maxPrice.trim());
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

	<div class="flex flex-wrap items-center gap-2">
		<NativeSelect bind:value={origin} aria-label={tr('কোন দেশের', 'Origin country')}>
			<NativeSelectOption value="">{tr('সব দেশ', 'All countries')}</NativeSelectOption>
			{#each origins as code (code)}<NativeSelectOption value={code}>{countryName(code)}</NativeSelectOption>{/each}
			{#if origin && !origins.includes(origin)}<NativeSelectOption value={origin}>{countryName(origin)}</NativeSelectOption>{/if}
		</NativeSelect>

		<NativeSelect bind:value={sort} aria-label={tr('সাজান', 'Sort')}>
			<NativeSelectOption value="default">{tr('সাধারণ ক্রম', 'Default order')}</NativeSelectOption>
			<NativeSelectOption value="fastest">{tr('দ্রুত পৌঁছায় আগে', 'Fastest delivery first')}</NativeSelectOption>
			<NativeSelectOption value="price_asc">{tr('কম দাম আগে', 'Price: Low to High')}</NativeSelectOption>
			<NativeSelectOption value="price_desc">{tr('বেশি দাম আগে', 'Price: High to Low')}</NativeSelectOption>
		</NativeSelect>

		<!-- Currency-normalized Min / Max Price Range Filter -->
		<div class="flex items-center gap-1.5 rounded-xl border border-border bg-background px-2.5 py-1">
			<span class="text-xs font-semibold text-muted-foreground">{currencySymbol}</span>
			<input
				type="number"
				min="0"
				value={minPrice}
				oninput={(e) => (minPrice = e.currentTarget.value)}
				placeholder={tr('সর্বনিম্ন', 'Min')}
				aria-label={tr('সর্বনিম্ন দাম', 'Minimum price')}
				class="w-20 bg-transparent text-xs font-medium text-foreground placeholder:text-muted-foreground focus:outline-none"
			/>
			<span class="text-xs text-muted-foreground">–</span>
			<input
				type="number"
				min="0"
				value={maxPrice}
				oninput={(e) => (maxPrice = e.currentTarget.value)}
				placeholder={tr('সর্বোচ্চ', 'Max')}
				aria-label={tr('সর্বোচ্চ দাম', 'Maximum price')}
				class="w-20 bg-transparent text-xs font-medium text-foreground placeholder:text-muted-foreground focus:outline-none"
			/>
			{#if hasActivePriceFilter}
				<button
					type="button"
					onclick={() => {
						minPrice = '';
						maxPrice = '';
					}}
					class="rounded p-0.5 text-muted-foreground hover:text-foreground"
					aria-label={tr('দাম ফিল্টার মুছুন', 'Clear price filter')}
				>
					<X class="size-3.5" />
				</button>
			{/if}
		</div>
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
