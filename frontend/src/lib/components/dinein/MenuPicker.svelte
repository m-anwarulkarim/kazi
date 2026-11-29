<!--
  Shared menu-browsing cart used wherever a dine-in flow needs to collect food
  items against a merchant's live menu: advance pre-order on a booking, and
  round-by-round QR table ordering. Keeps the two call sites from re-building
  the same category list + qty stepper + cart summary twice.
-->
<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { formatPrice } from '$lib/i18n/index.svelte.js';
	import { PLACEHOLDER_IMG } from '$lib/utils/placeholder';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Minus, Plus, Search, Loader2, ShoppingBag } from 'lucide-svelte';

	export interface CartItem {
		product_id: string;
		name: string;
		name_bn?: string;
		qty: number;
		unit_price: number; // taka, decimal — matches dinein_* NUMERIC(12,2) columns
	}

	interface MenuItem {
		id: string;
		name: string;
		name_bn?: string;
		price: number; // paisa, matches Product.Price
		image_urls?: string[];
		is_available: boolean;
	}
	interface CategoryWithItems {
		id: string;
		name: string;
		products?: MenuItem[];
	}

	let {
		merchantId,
		isBn = false,
		ctaLabel,
		submitting = false,
		onsubmit,
		onskip
	}: {
		merchantId: string;
		isBn?: boolean;
		ctaLabel: string;
		submitting?: boolean;
		onsubmit: (items: CartItem[], subtotal: number) => void;
		onskip?: () => void;
	} = $props();

	let loading = $state(true);
	let categories = $state<CategoryWithItems[]>([]);
	let search = $state('');
	let qty = $state<Record<string, number>>({});

	const allItems = $derived.by(() => {
		const map = new Map<string, MenuItem>();
		for (const c of categories) for (const p of c.products ?? []) map.set(p.id, p);
		return map;
	});

	const cartItems = $derived.by((): CartItem[] => {
		const out: CartItem[] = [];
		for (const [id, q] of Object.entries(qty)) {
			if (q <= 0) continue;
			const item = allItems.get(id);
			if (!item) continue;
			out.push({
				product_id: id,
				name: item.name,
				name_bn: item.name_bn,
				qty: q,
				unit_price: Math.round(item.price) / 100
			});
		}
		return out;
	});

	const subtotal = $derived(cartItems.reduce((sum, it) => sum + it.qty * it.unit_price, 0));
	const totalQty = $derived(cartItems.reduce((sum, it) => sum + it.qty, 0));

	function filteredProducts(c: CategoryWithItems): MenuItem[] {
		const items = c.products ?? [];
		if (!search.trim()) return items;
		const q = search.toLowerCase();
		return items.filter((i) => i.name.toLowerCase().includes(q) || (i.name_bn ?? '').includes(search));
	}

	function setQty(id: string, next: number) {
		qty = { ...qty, [id]: Math.max(0, next) };
	}

	async function load() {
		loading = true;
		try {
			const res = await api.get<CategoryWithItems[]>(`/restaurants/${merchantId}/menu`);
			if (res.success && res.data) categories = res.data.filter((c) => (c.products ?? []).length);
		} finally {
			loading = false;
		}
	}

	onMount(load);
</script>

<div class="space-y-3">
	<div class="relative">
		<Search class="absolute left-3 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400" />
		<Input bind:value={search} placeholder={isBn ? 'মেনু খুঁজুন...' : 'Search the menu...'} class="h-9 rounded-xl pl-9 text-sm" />
	</div>

	{#if loading}
		<div class="space-y-2">
			{#each Array(4) as _}
				<div class="h-14 rounded-xl bg-slate-100 dark:bg-slate-900 animate-pulse"></div>
			{/each}
		</div>
	{:else if categories.length === 0}
		<p class="text-sm text-slate-500 text-center py-6">{isBn ? 'মেনু পাওয়া যায়নি' : 'No menu available'}</p>
	{:else}
		<div class="max-h-80 overflow-y-auto space-y-4 pr-1">
			{#each categories as cat (cat.id)}
				{@const items = filteredProducts(cat)}
				{#if items.length}
					<div class="space-y-1.5">
						<div class="text-[11px] font-extrabold uppercase tracking-wider text-slate-400">{cat.name}</div>
						{#each items as item (item.id)}
							<div class="flex items-center gap-2.5 p-2 rounded-xl border border-slate-100 dark:border-slate-800">
								<img src={item.image_urls?.[0] || PLACEHOLDER_IMG} alt={item.name} class="w-10 h-10 rounded-lg object-cover shrink-0" />
								<div class="flex-1 min-w-0">
									<div class="text-sm font-bold truncate {!item.is_available ? 'text-slate-400' : 'text-slate-900 dark:text-white'}">{item.name}</div>
									<div class="text-xs font-semibold text-slate-500">{formatPrice(Math.round(item.price) / 100)}</div>
								</div>
								{#if !item.is_available}
									<span class="text-[10px] font-bold text-rose-500 shrink-0">{isBn ? 'নেই' : 'Unavailable'}</span>
								{:else}
									<div class="flex items-center gap-1.5 shrink-0">
										<button type="button" onclick={() => setQty(item.id, (qty[item.id] ?? 0) - 1)} disabled={!(qty[item.id] > 0)}
											class="w-7 h-7 rounded-lg border border-slate-200 dark:border-slate-700 flex items-center justify-center cursor-pointer disabled:opacity-30">
											<Minus class="w-3 h-3" />
										</button>
										<span class="w-5 text-center text-sm font-black tabular-nums">{qty[item.id] ?? 0}</span>
										<button type="button" onclick={() => setQty(item.id, (qty[item.id] ?? 0) + 1)}
											class="w-7 h-7 rounded-lg border border-slate-200 dark:border-slate-700 flex items-center justify-center cursor-pointer">
											<Plus class="w-3 h-3" />
										</button>
									</div>
								{/if}
							</div>
						{/each}
					</div>
				{/if}
			{/each}
		</div>
	{/if}

	<div class="flex items-center justify-between gap-2 pt-2 border-t border-slate-100 dark:border-slate-800">
		<div class="flex items-center gap-1.5 text-sm">
			<ShoppingBag class="w-4 h-4 text-slate-400" />
			<span class="font-bold text-slate-900 dark:text-white">{totalQty}</span>
			<span class="text-slate-400">·</span>
			<span class="font-bold text-slate-900 dark:text-white">{formatPrice(subtotal)}</span>
		</div>
		<div class="flex items-center gap-2">
			{#if onskip}
				<button type="button" onclick={onskip} class="text-xs font-bold text-slate-500 cursor-pointer px-2">{isBn ? 'স্কিপ করুন' : 'Skip'}</button>
			{/if}
			<Button type="button" disabled={submitting || totalQty === 0} onclick={() => onsubmit(cartItems, subtotal)}
				class="h-9 rounded-xl bg-[#00EB79] text-[#04110D] hover:bg-[#00c766] font-bold text-xs gap-1.5 cursor-pointer">
				{#if submitting}<Loader2 class="w-3.5 h-3.5 animate-spin" />{/if}
				{ctaLabel}
			</Button>
		</div>
	</div>
</div>
