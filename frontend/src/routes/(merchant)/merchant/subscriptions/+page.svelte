<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatPrice, t } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';
	import { Package, ShieldAlert, TrendingUp, Loader2, Check, RefreshCw } from 'lucide-svelte';

	interface MerchantBox {
		id: string;
		name: string;
		frequency: string;
		customer_name: string;
		customer_phone: string;
		price_per_delivery_bdt: number;
		is_active: boolean;
		total_deliveries: number;
		next_delivery_at?: string;
		paused_reason?: string;
	}

	interface AllergenProduct {
		id: string;
		name: string;
		name_bn?: string;
		price_bdt: number;
		is_available: boolean;
		allergens: string[];
	}

	const ALLERGENS: ReadonlyArray<{ id: string; en: string; bn: string }> = [
		{ id: 'peanuts', en: 'Peanuts', bn: 'চিনাবাদাম' },
		{ id: 'tree_nuts', en: 'Tree Nuts', bn: 'বাদাম (Tree Nuts)' },
		{ id: 'dairy', en: 'Dairy', bn: 'দুগ্ধজাত' },
		{ id: 'shellfish', en: 'Shellfish', bn: 'শেলফিশ / চিংড়ি' },
		{ id: 'gluten', en: 'Gluten', bn: 'গ্লুটেন' },
		{ id: 'egg', en: 'Egg', bn: 'ডিম' },
		{ id: 'soy', en: 'Soy', bn: 'সয়া' },
		{ id: 'fish', en: 'Fish', bn: 'মাছ' },
		{ id: 'sesame', en: 'Sesame', bn: 'তিল' }
	];

	function allergenLabel(tag: { id: string; en: string; bn: string }): string {
		return i18n.isBangla ? tag.bn : tag.en;
	}

	let activeTab = $state<'boxes' | 'allergens'>('boxes');
	let loading = $state(true);
	let searchQuery = $state('');

	let filteredBoxes = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return boxes;
		return boxes.filter((b) =>
			(b.name ?? '').toLowerCase().includes(q) ||
			(b.customer_name ?? '').toLowerCase().includes(q) ||
			(b.customer_phone ?? '').toLowerCase().includes(q) ||
			(b.frequency ?? '').toLowerCase().includes(q) ||
			(b.paused_reason ?? '').toLowerCase().includes(q) ||
			(b.is_active ? 'active' : 'paused').includes(q) ||
			(b.id ?? '').toLowerCase().includes(q)
		);
	});

	let filteredProducts = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return products;
		return products.filter((p) => {
			const allergenText = Array.isArray(p.allergens)
				? p.allergens
						.map((id) => {
							const found = ALLERGENS.find((a) => a.id === id);
							return found ? `${id} ${found.en} ${found.bn}` : id;
						})
						.join(' ')
				: '';
			return (
				(p.name ?? '').toLowerCase().includes(q) ||
				(p.name_bn ?? '').toLowerCase().includes(q) ||
				allergenText.toLowerCase().includes(q) ||
				(p.id ?? '').toLowerCase().includes(q)
			);
		});
	});
	let activeCount = $state(0);
	let estimatedMrr = $state(0);
	let boxes = $state<MerchantBox[]>([]);
	let products = $state<AllergenProduct[]>([]);
	let savingId = $state<string | null>(null);

	async function loadAll() {
		loading = true;
		try {
			const [bRes, pRes] = await Promise.all([
				api.get<{ active_count: number; estimated_mrr_bdt: number; boxes: MerchantBox[] }>('/restaurants/my/subscription-boxes'),
				api.get<AllergenProduct[]>('/restaurants/my/allergens/products')
			]);
			if (bRes.success && bRes.data) {
				activeCount = bRes.data.active_count || 0;
				estimatedMrr = bRes.data.estimated_mrr_bdt || 0;
				boxes = bRes.data.boxes || [];
			}
			if (pRes.success && Array.isArray(pRes.data)) {
				products = pRes.data;
			}
		} catch {
			// quiet
		} finally {
			loading = false;
		}
	}

	function toggleTag(prod: AllergenProduct, tag: string) {
		const has = prod.allergens.includes(tag);
		const updated = has ? prod.allergens.filter((t) => t !== tag) : [...prod.allergens, tag];
		products = products.map((p) => (p.id === prod.id ? { ...p, allergens: updated } : p));
	}

	async function saveAllergens(prod: AllergenProduct) {
		savingId = prod.id;
		try {
			const res = await api.put(`/restaurants/my/products/${prod.id}/allergens`, { allergens: prod.allergens });
			if (res.success) {
				toast.success(t('p4_saved_allergen_tags_for_p0', { p0: prod.name }));
			} else {
				toast.error(res.error || 'Failed to save allergen tags');
			}
		} finally {
			savingId = null;
		}
	}

	onMount(loadAll);
</script>

<svelte:head>
	<title>{t('p4_subscription_boxes_allergens_merchant')}</title>
</svelte:head>

<div class="space-y-6 p-4 sm:p-6">
	<div class="flex items-center justify-between flex-wrap gap-3">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-foreground dark:text-white flex items-center gap-2">
				<Package class="w-6 h-6 text-[#00EB79]" />
				<span>{t('p4_subscription_boxes_mrr_allergen_tags')}</span>
			</h1>
			<p class="text-xs text-muted-foreground mt-0.5">
				{t('p4_track_recurring_customer_boxes_and_tag')}
			</p>
		</div>

		<div class="flex items-center gap-2">
			<button
				type="button"
				onclick={() => (activeTab = 'boxes')}
				class={`px-3.5 py-2 rounded-xl text-xs font-bold cursor-pointer border ${activeTab === 'boxes' ? 'bg-[#00EB79] text-[#04110D] border-[#00EB79]' : 'bg-background border-border text-muted-foreground'}`}
			>
				{t('p4_subscriber_boxes')}
			</button>
			<button
				type="button"
				onclick={() => (activeTab = 'allergens')}
				class={`px-3.5 py-2 rounded-xl text-xs font-bold cursor-pointer border ${activeTab === 'allergens' ? 'bg-[#00EB79] text-[#04110D] border-[#00EB79]' : 'bg-background border-border text-muted-foreground'}`}
			>
				{t('p4_product_allergen_tagging')}
			</button>
		</div>
	</div>

	<SearchToolbar bind:value={searchQuery} placeholder={activeTab === 'boxes' ? t('ui_search_subscriptions') : t('ui_search_products')} compact resultCount={activeTab === 'boxes' ? filteredBoxes.length : filteredProducts.length} totalCount={activeTab === 'boxes' ? boxes.length : products.length} />

	{#if loading}
		<div class="py-16 flex items-center justify-center gap-2 text-muted-foreground">
			<Loader2 class="w-5 h-5 animate-spin text-[#00EB79]" />
			<span class="text-xs">{t('p4_loading_merchant_subscription_data')}</span>
		</div>
	{:else if activeTab === 'boxes'}
		<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
			<Card class="rounded-2xl border-border">
				<CardContent class="p-4 flex items-center gap-3">
					<div class="w-10 h-10 rounded-xl bg-emerald-100 dark:bg-emerald-950/60 flex items-center justify-center text-[#00c766]">
						<TrendingUp class="w-5 h-5" />
					</div>
					<div>
						<p class="text-[11px] font-bold text-muted-foreground">{t('p4_estimated_mrr')}</p>
						<p class="text-xl font-black text-foreground dark:text-white">{formatPrice(estimatedMrr)}</p>
					</div>
				</CardContent>
			</Card>
			<Card class="rounded-2xl border-border">
				<CardContent class="p-4 flex items-center gap-3">
					<div class="w-10 h-10 rounded-xl bg-blue-100 dark:bg-blue-950/60 flex items-center justify-center text-blue-600">
						<RefreshCw class="w-5 h-5" />
					</div>
					<div>
						<p class="text-[11px] font-bold text-muted-foreground">{t('p4_active_subscribers')}</p>
						<p class="text-xl font-black text-foreground dark:text-white">{activeCount}</p>
					</div>
				</CardContent>
			</Card>
			<Card class="rounded-2xl border-border">
				<CardContent class="p-4 flex items-center gap-3">
					<div class="w-10 h-10 rounded-xl bg-muted flex items-center justify-center text-muted-foreground">
						<Package class="w-5 h-5" />
					</div>
					<div>
						<p class="text-[11px] font-bold text-muted-foreground">{t('p4_total_boxes')}</p>
						<p class="text-xl font-black text-foreground dark:text-white">{boxes.length}</p>
					</div>
				</CardContent>
			</Card>
		</div>

		<Card class="rounded-3xl border-border">
			<CardHeader class="pb-2">
				<CardTitle class="text-base font-black">{t('p4_subscriber_boxes_list')}</CardTitle>
			</CardHeader>
			<CardContent>
				{#if filteredBoxes.length === 0}
					<div class="py-10 text-center space-y-2.5">
						<p class="text-xs text-muted-foreground">
							{searchQuery.trim().length > 0 ? 'No subscription boxes match your search.' : t('p4_no_active_customer_subscription_boxes_for')}
						</p>
						{#if searchQuery.trim().length > 0}
							<Button type="button" variant="outline" size="sm" onclick={() => (searchQuery = '')} class="rounded-xl text-xs cursor-pointer">
								Clear search
							</Button>
						{/if}
					</div>
				{:else}
					<div class="overflow-x-auto">
						<table class="w-full text-xs text-left">
							<thead class="border-b border-border text-muted-foreground">
								<tr>
									<th class="py-2.5 pr-3">Box</th>
									<th class="py-2.5 pr-3">Customer</th>
									<th class="py-2.5 pr-3">Frequency</th>
									<th class="py-2.5 pr-3">Price</th>
									<th class="py-2.5 pr-3">Deliveries</th>
									<th class="py-2.5">Status</th>
								</tr>
							</thead>
							<tbody class="divide-y divide-border">
								{#each filteredBoxes as b}
									<tr>
										<td class="py-3 pr-3 font-bold text-foreground dark:text-white">{b.name}</td>
										<td class="py-3 pr-3">{b.customer_name} ({b.customer_phone || '—'})</td>
										<td class="py-3 pr-3 uppercase font-semibold">{b.frequency}</td>
										<td class="py-3 pr-3 font-bold">{formatPrice(b.price_per_delivery_bdt)}</td>
										<td class="py-3 pr-3">{b.total_deliveries}</td>
										<td class="py-3">
											<span class={`px-2 py-0.5 rounded-full text-[10px] font-bold ${b.is_active ? 'bg-emerald-100 text-emerald-700' : 'bg-amber-100 text-amber-800'}`}>
												{b.is_active ? 'ACTIVE' : 'PAUSED'}
											</span>
										</td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				{/if}
			</CardContent>
		</Card>
	{:else}
		<div class="space-y-3">
			{#if filteredProducts.length === 0}
				<div class="py-10 text-center space-y-2.5">
					<p class="text-xs text-muted-foreground">
						{searchQuery.trim().length > 0 ? 'No products match your search.' : t('p4_no_products_to_tag')}
					</p>
					{#if searchQuery.trim().length > 0}
						<Button type="button" variant="outline" size="sm" onclick={() => (searchQuery = '')} class="rounded-xl text-xs cursor-pointer">
							Clear search
						</Button>
					{/if}
				</div>
			{/if}
			{#each filteredProducts as prod}
				<div class="rounded-2xl p-4 bg-background border border-border flex flex-col md:flex-row md:items-center justify-between gap-4">
					<div>
						<h3 class="text-sm font-black text-foreground dark:text-white flex items-center gap-2">
							<ShieldAlert class="w-4 h-4 text-rose-500" />
							{prod.name}
						</h3>
						<p class="text-xs text-muted-foreground">{formatPrice(prod.price_bdt)} · {prod.allergens.length} tag(s)</p>
					</div>
					<div class="flex flex-wrap items-center gap-1.5">
						{#each ALLERGENS as tag (tag.id)}
							{@const active = prod.allergens.includes(tag.id)}
							<button
								type="button"
								onclick={() => toggleTag(prod, tag.id)}
								class={`px-2.5 py-1 rounded-lg text-[11px] font-bold border cursor-pointer inline-flex items-center gap-1 transition-colors ${active ? 'bg-rose-600 text-white border-rose-600' : 'bg-muted text-muted-foreground border-border hover:border-slate-300 dark:hover:border-slate-600'}`}
							>
								{#if active}<Check class="w-3 h-3" />{/if}
								{allergenLabel(tag)}
							</button>
						{/each}
					</div>
					<Button
						type="button"
						size="sm"
						disabled={savingId === prod.id}
						onclick={() => saveAllergens(prod)}
						class="bg-[#00EB79] hover:bg-[#00d16b] text-[#04110D] font-bold text-xs rounded-xl h-9 px-4 shrink-0 cursor-pointer"
					>
						{#if savingId === prod.id}<Loader2 class="w-3.5 h-3.5 animate-spin mr-1" />{/if}
						{t('p4_save_tags')}
					</Button>
				</div>
			{/each}
		</div>
	{/if}
</div>
