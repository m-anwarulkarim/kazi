<script lang="ts">
	import { onMount } from 'svelte';
	import { ArrowLeft, Globe2, Loader2, Package, Search } from 'lucide-svelte';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { toast } from 'svelte-sonner';
	import { merchantStore } from '../../_lib/merchant.svelte';
	import MasterCatalogPickCard, { type MasterPickItem } from '$lib/components/catalog/MasterCatalogPickCard.svelte';

	let items = $state<MasterPickItem[]>([]);
	let loading = $state(true);
	let search = $state('');
	let adoptingId = $state<string | null>(null);

	const storeCurrency = $derived(
		(merchantStore.merchant as unknown as { currency?: string })?.currency || country.current.currency
	);

	const storeVerticalLabel = $derived.by(() => {
		const bt = ((merchantStore.merchant as unknown as { business_type?: string })?.business_type || '').toLowerCase();
		if (['restaurant', 'cafe', 'cafe_tea', 'bakery', 'cloud_kitchen', 'food', 'dessert', 'sweet_shop'].includes(bt)) {
			return 'Food & Dining';
		}
		if (['pharmacy', 'medical', 'healthcare', 'medicine'].includes(bt)) return 'Pharmacy';
		if (['grocery', 'supermarket', 'super_store', 'mart', 'grocery_mart', 'dark_store'].includes(bt)) return 'Grocery & Mart';
		if (['convenience', 'convenience_store', 'retail', 'retail_shop'].includes(bt)) return 'Retail & Convenience';
		return merchantStore.terminology?.portalTitle || 'Your Store Vertical';
	});

	async function loadCatalog() {
		loading = true;
		try {
			const qs = search.trim() ? `?search=${encodeURIComponent(search.trim())}` : '';
			const res = await api.get<MasterPickItem[]>(`/restaurants/my/master-catalog${qs}`);
			items = Array.isArray(res.data) ? res.data : [];
		} catch (err: unknown) {
			toast.error((err as Error)?.message || 'Failed to load Master Catalog');
		} finally {
			loading = false;
		}
	}

	async function handleQuickAdd(payload: {
		item: MasterPickItem;
		price: number;
		shortName: string;
		stockQuantity: number;
	}) {
		adoptingId = payload.item.id;
		try {
			await api.post('/restaurants/my/master-catalog/adopt', {
				master_product_id: payload.item.id,
				price: payload.price,
				short_name: payload.shortName || undefined,
				stock_quantity: payload.stockQuantity,
				is_available: true
			});
			toast.success(`"${payload.item.name}" added to your store!`);
			items = items.map((it) => (it.id === payload.item.id ? { ...it, already_added: true } : it));
		} catch (err: unknown) {
			toast.error((err as Error)?.message || 'Failed to add product to store');
		} finally {
			adoptingId = null;
		}
	}

	$effect(() => {
		void merchantStore.storeVersion;
		void loadCatalog();
	});

	onMount(() => {
		void loadCatalog();
	});
</script>

<div class="max-w-6xl mx-auto p-4 sm:p-6 space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="flex items-center gap-3">
			<a
				href="/merchant/menu"
				class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold text-slate-700 dark:text-slate-200 hover:border-emerald-400"
			>
				<ArrowLeft class="w-3.5 h-3.5" /> Back to Menu
			</a>
			<div>
				<div class="inline-flex items-center gap-1.5 text-[11px] font-bold uppercase tracking-wider text-emerald-600 dark:text-emerald-400">
					<Globe2 class="w-3.5 h-3.5" /> {storeVerticalLabel}
				</div>
				<h1 class="text-xl font-black text-slate-900 dark:text-white tracking-tight">Pick from Master Dictionary</h1>
			</div>
		</div>
	</div>

	<form
		onsubmit={(e) => {
			e.preventDefault();
			void loadCatalog();
		}}
		class="flex gap-2"
	>
		<div class="relative flex-1">
			<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
			<input
				type="text"
				bind:value={search}
				placeholder="Search canonical dishes & products (e.g. Chicken Korma, Paracetamol)..."
				class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 pl-9 pr-3 py-2.5 text-sm text-slate-900 dark:text-white"
			/>
		</div>
		<button
			type="submit"
			class="px-4 py-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-sm font-bold cursor-pointer"
		>
			Search
		</button>
	</form>

	{#if loading}
		<div class="py-16 flex items-center justify-center gap-2 text-sm text-slate-500">
			<Loader2 class="w-5 h-5 animate-spin text-emerald-600" /> Loading Master Dictionary...
		</div>
	{:else if items.length === 0}
		<div class="py-16 rounded-2xl border border-dashed border-slate-300 dark:border-slate-700 text-center space-y-2">
			<Package class="w-8 h-8 text-slate-400 mx-auto" />
			<p class="text-sm font-bold text-slate-700 dark:text-slate-200">No matching master items found</p>
			<p class="text-xs text-slate-500">Try another search or add a new item directly from your Menu page.</p>
		</div>
	{:else}
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
			{#each items as item (item.id)}
				<MasterCatalogPickCard
					{item}
					{storeCurrency}
					adopting={adoptingId === item.id}
					onQuickAdd={handleQuickAdd}
				/>
			{/each}
		</div>
	{/if}
</div>
