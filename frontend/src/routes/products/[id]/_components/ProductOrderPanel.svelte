<script lang="ts">
	import { goto } from '$app/navigation';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { cart, type CartAddon, type CartItemModifier } from '$lib/stores/cart.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import ProductSaveShareBar from '$lib/components/product/ProductSaveShareBar.svelte';
	import { isFoodVertical } from '$lib/utils/food-vertical';
	import { cn } from '$lib/utils.js';
	import { toast } from 'svelte-sonner';
	import type { ProductMerchantInfo } from './ProductMerchantCard.svelte';
	import { ShoppingBag, ArrowRight, Minus, Plus, ShieldAlert, Check, Sparkles } from 'lucide-svelte';

	let {
		product,
		merchant,
		isFood,
		modifierGroups = [],
		variants = [],
		addons = []
	}: {
		product: any;
		merchant: ProductMerchantInfo;
		isFood?: boolean;
		modifierGroups?: any[];
		variants?: any[];
		addons?: any[];
	} = $props();

	const foodItem = $derived(typeof isFood === 'boolean' ? isFood : isFoodVertical(merchant?.vertical));

	// Deduplicate standalone addons against modifier group option names so add-ons never show twice
	const dedupedAddons = $derived.by(() => {
		const modNames = new Set<string>();
		for (const g of modifierGroups) {
			for (const o of g.options || []) {
				const n = String(o?.name || '').trim().toLowerCase();
				if (n) modNames.add(n);
			}
		}
		return (addons || []).filter((a) => !modNames.has(String(a?.name || '').trim().toLowerCase()));
	});

	let qty = $state(1);
	let selectedVariantId = $state<string>('');
	let selectedMods = $state<Record<string, string[]>>({});
	let selectedAddonIds = $state<string[]>([]);
	let validationError = $state('');

	$effect(() => {
		if (variants.length > 0 && !selectedVariantId) {
			selectedVariantId = variants[0].id;
		}
		const initMods: Record<string, string[]> = {};
		for (const g of modifierGroups) {
			const defaults = (g.options || []).filter((o: any) => o.is_default).map((o: any) => o.id);
			if (defaults.length > 0) {
				initMods[g.id] = defaults;
			} else if (g.is_required && (g.options || []).length > 0) {
				initMods[g.id] = [g.options[0].id];
			}
		}
		if (Object.keys(initMods).length > 0 && Object.keys(selectedMods).length === 0) {
			selectedMods = initMods;
		}
	});

	const activeVariant = $derived(variants.find((v) => v.id === selectedVariantId) ?? null);
	const currency = $derived(product.currency || merchant.currency || 'GBP');
	const baseMinor = $derived(activeVariant ? Number(activeVariant.price_minor || 0) : Number(product.price_minor || 0));
	const compareMinor = $derived(
		activeVariant ? Number(activeVariant.compare_at_price_minor || 0) : Number(product.compare_at_price_minor || 0)
	);
	const discountPct = $derived(
		compareMinor > baseMinor && baseMinor > 0 ? Math.round(((compareMinor - baseMinor) / compareMinor) * 100) : 0
	);

	const extrasMinor = $derived.by(() => {
		let sum = 0;
		for (const g of modifierGroups) {
			const picked = selectedMods[g.id] || [];
			for (const o of g.options || []) {
				if (picked.includes(o.id)) sum += Number(o.price_delta_minor || 0);
			}
		}
		for (const a of addons) {
			if (selectedAddonIds.includes(a.id)) sum += Number(a.price_minor || 0);
		}
		return sum;
	});

	const lineTotalMinor = $derived((baseMinor + extrasMinor) * qty);
	const isOutOfStock = $derived(
		!product.is_available || (product.track_stock && Number(product.stock_quantity || 0) <= 0)
	);

	function toggleModOption(group: any, optId: string) {
		validationError = '';
		const current = selectedMods[group.id] || [];
		const isSingle = group.selection_type === 'single' || group.max_select === 1;
		if (isSingle) {
			selectedMods = { ...selectedMods, [group.id]: [optId] };
			return;
		}
		if (current.includes(optId)) {
			selectedMods = { ...selectedMods, [group.id]: current.filter((x) => x !== optId) };
		} else {
			if (group.max_select > 0 && current.length >= group.max_select) {
				toast.info(`Maximum ${group.max_select} option(s) for ${group.name}`);
				return;
			}
			selectedMods = { ...selectedMods, [group.id]: [...current, optId] };
		}
	}

	function toggleAddon(id: string) {
		selectedAddonIds = selectedAddonIds.includes(id)
			? selectedAddonIds.filter((x) => x !== id)
			: [...selectedAddonIds, id];
	}

	function addToCart(goCheckout: boolean) {
		validationError = '';
		for (const g of modifierGroups) {
			const count = (selectedMods[g.id] || []).length;
			const minReq = g.is_required ? Math.max(1, Number(g.min_select || 1)) : Number(g.min_select || 0);
			if (count < minReq) {
				validationError = `Please select at least ${minReq} option(s) for "${g.name}".`;
				return;
			}
		}

		if (cart.isCrossCountryAddition(merchant.country_id)) {
			const ok =
				typeof window !== 'undefined' &&
				window.confirm(
					`Your cart has items from another country. Clear your cart to order from ${merchant.name}?`
				);
			if (!ok) return;
			cart.clearForNewCountry(merchant.country_id || '', merchant.country_code || '', merchant.zone_id || null);
		}

		// Verified MAJOR units for cart.addItem (cart.svelte.ts multiplies by 100 for minor math)
		const cartAddons: CartAddon[] = addons
			.filter((a) => selectedAddonIds.includes(a.id))
			.map((a) => ({ id: a.id, name: a.name, price: Number(a.price_minor || 0) / 100, quantity: 1 }));

		const cartModifiers: CartItemModifier[] = modifierGroups
			.map((g) => {
				const pickedIds = selectedMods[g.id] || [];
				const opts = (g.options || [])
					.filter((o: any) => pickedIds.includes(o.id))
					.map((o: any) => ({ id: o.id, name: o.name, price: Number(o.price_delta_minor || 0) / 100 }));
				return { group_id: g.id, group_name: g.name, option_ids: pickedIds, options: opts };
			})
			.filter((m) => m.option_ids.length > 0);

		const itemTitle = activeVariant ? `${product.name} (${activeVariant.name})` : product.name;
		const nextUrl = `/checkout?mode=${foodItem ? 'food' : 'shopping'}`;
		const added = cart.addItem(
			merchant.id,
			merchant.name,
			{
				id: product.id,
				name: itemTitle,
				price: baseMinor / 100,
				image: activeVariant?.image_url || product.image_urls?.[0] || '',
				currency,
				unit: product.unit || undefined,
				discount_mode: product.discount_mode,
				discount_tiers: Array.isArray(product.discount_tiers) ? product.discount_tiers : undefined,
				discount_starts_at: product.discount_starts_at,
				discount_ends_at: product.discount_ends_at
			},
			qty,
			cartAddons,
			cartModifiers,
			merchant.country_id,
			merchant.country_code,
			merchant.zone_id,
			foodItem,
			() => {
				if (goCheckout) void goto(nextUrl);
				else toast.success(`Added ${qty} × "${itemTitle}" to cart`);
			}
		);
		if (!added) return;

		if (goCheckout) {
			void goto(nextUrl);
		} else {
			toast.success(`Added ${qty} × "${itemTitle}" to cart`);
		}
	}
</script>

<div class="space-y-4">
	<nav aria-label="Breadcrumb" class="flex flex-wrap items-center gap-1.5 text-[11px] font-semibold text-slate-500 dark:text-slate-400">
		<a href="/" class="hover:text-[#5845eb] transition-colors">Home</a>
		<span>/</span>
		<a href={`/restaurants/${merchant.slug || merchant.id}`} class="hover:text-[#5845eb] transition-colors truncate max-w-[180px]">{merchant.name}</a>
		{#if product.category_name || merchant.vertical}
			<span>/</span>
			<span class="text-slate-700 dark:text-slate-300 capitalize">{product.category_name || merchant.vertical}</span>
		{/if}
	</nav>

	<div class="space-y-2">
		<div class="flex flex-wrap items-center gap-1.5">
			{#if product.is_featured}
				<Badge class="bg-indigo-100 text-[#5845eb] dark:bg-indigo-950 dark:text-indigo-300 text-[10px] font-bold gap-1">
					<Sparkles class="h-3 w-3" /> Featured Pick
				</Badge>
			{/if}
			{#if product.unit}
				<Badge variant="outline" class="text-[10px] font-bold">{product.unit_value ? `${product.unit_value} ` : ''}{product.unit}</Badge>
			{/if}
			{#if product.requires_prescription}
				<Badge class="bg-rose-100 text-rose-700 dark:bg-rose-950 dark:text-rose-300 text-[10px] font-bold gap-1">
					<ShieldAlert class="h-3 w-3" /> Prescription Required
				</Badge>
			{/if}
			{#each (product.dietary_tags || []) as tag (tag)}
				<Badge variant="outline" class="text-[10px] font-semibold capitalize">{tag}</Badge>
			{/each}
		</div>

		<h1 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white tracking-tight leading-tight">
			{product.name}
		</h1>

		<div class="flex flex-wrap items-center justify-between gap-2.5">
			<div class="flex flex-wrap items-baseline gap-2.5">
				<span class="text-2xl font-black text-slate-900 dark:text-white font-mono">
					{i18n.formatMinorPrice(baseMinor, currency)}
				</span>
				{#if compareMinor > baseMinor}
					<span class="text-sm font-semibold text-slate-400 line-through font-mono">
						{i18n.formatMinorPrice(compareMinor, currency)}
					</span>
					<Badge class="bg-emerald-100 text-emerald-700 dark:bg-emerald-950 dark:text-emerald-300 text-[10px] font-black">
						Save {discountPct}%
					</Badge>
				{/if}
			</div>
			<ProductSaveShareBar productId={product.id} productName={product.name} />
		</div>
	</div>

	{#if product.description || product.ai_description}
		<p class="text-sm text-slate-600 dark:text-slate-300 leading-relaxed whitespace-pre-line">
			{product.description || product.ai_description}
		</p>
	{/if}

	<!-- Primary Quantity + Add to Cart / Order Now CTAs placed up top for instant ordering -->
	<div class="flex flex-wrap items-center gap-3 pt-1">
		<div class="inline-flex items-center rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 p-1">
			<Button type="button" size="icon-xs" variant="ghost" onclick={() => (qty = Math.max(1, qty - 1))} aria-label="Decrease quantity" class="cursor-pointer">
				<Minus class="h-3.5 w-3.5" />
			</Button>
			<span class="w-9 text-center text-sm font-black font-mono text-slate-900 dark:text-white">{qty}</span>
			<Button type="button" size="icon-xs" variant="ghost" onclick={() => (qty = Math.min(50, qty + 1))} aria-label="Increase quantity" class="cursor-pointer">
				<Plus class="h-3.5 w-3.5" />
			</Button>
		</div>

		<Button
			type="button"
			variant="outline"
			disabled={isOutOfStock}
			onclick={() => addToCart(false)}
			class="h-11 flex-1 min-w-[140px] rounded-xl border-slate-300 dark:border-slate-700 text-xs sm:text-sm font-black gap-2 cursor-pointer"
		>
			<ShoppingBag class="h-4 w-4" />
			<span>{isOutOfStock ? 'Out of Stock' : `Add to Cart · ${i18n.formatMinorPrice(lineTotalMinor, currency)}`}</span>
		</Button>

		<Button
			type="button"
			disabled={isOutOfStock}
			onclick={() => addToCart(true)}
			class="h-11 flex-1 min-w-[140px] rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs sm:text-sm font-black gap-2 shadow-sm cursor-pointer"
		>
			<span>Order Now</span>
			<ArrowRight class="h-4 w-4" />
		</Button>
	</div>

	{#if validationError}
		<p class="text-xs font-bold text-rose-600">{validationError}</p>
	{/if}

	<!-- Neatly Organized Customization Options Card below CTAs -->
	{#if variants.length > 0 || modifierGroups.length > 0 || dedupedAddons.length > 0}
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/60 divide-y divide-slate-200/70 dark:divide-slate-800 overflow-hidden">
			{#if variants.length > 0}
				<div class="p-3.5 space-y-2">
					<span class="block text-[11px] font-black uppercase tracking-wider text-slate-500">Select Option</span>
					<div class="flex flex-wrap gap-1.5">
						{#each variants as v (v.id)}
							<Button
								type="button"
								size="xs"
								variant={selectedVariantId === v.id ? 'default' : 'outline'}
								onclick={() => (selectedVariantId = v.id)}
								class={cn('h-8 rounded-xl text-xs font-bold cursor-pointer', selectedVariantId === v.id && 'bg-[#5845eb] hover:bg-[#4937d6] text-white')}
							>
								<span>{v.name}</span>
								<span class="font-mono text-[10px] opacity-85">· {i18n.formatMinorPrice(v.price_minor, currency)}</span>
							</Button>
						{/each}
					</div>
				</div>
			{/if}

			{#each modifierGroups as g (g.id)}
				<div class="p-3.5 space-y-2">
					<div class="flex items-center justify-between gap-2">
						<span class="text-xs font-black text-slate-900 dark:text-white">{g.name}</span>
						<Badge variant="outline" class="text-[10px] font-bold">
							{g.is_required ? 'Required' : 'Optional'}
						</Badge>
					</div>
					<div class="flex flex-wrap gap-1.5">
						{#each (g.options || []) as opt (opt.id)}
							{@const active = (selectedMods[g.id] || []).includes(opt.id)}
							<Button
								type="button"
								size="xs"
								variant={active ? 'default' : 'outline'}
								onclick={() => toggleModOption(g, opt.id)}
								class={cn('h-8 rounded-xl text-xs font-semibold cursor-pointer gap-1', active && 'bg-[#5845eb] hover:bg-[#4937d6] text-white')}
							>
								{#if active}<Check class="h-3 w-3" />{/if}
								<span>{opt.name}</span>
								{#if opt.price_delta_minor > 0}
									<span class="font-mono text-[10px] opacity-85">+{i18n.formatMinorPrice(opt.price_delta_minor, currency)}</span>
								{/if}
							</Button>
						{/each}
					</div>
				</div>
			{/each}

			{#if dedupedAddons.length > 0}
				<div class="p-3.5 space-y-2">
					<span class="block text-xs font-black text-slate-900 dark:text-white">Optional Add-ons</span>
					<div class="flex flex-wrap gap-1.5">
						{#each dedupedAddons as a (a.id)}
							{@const active = selectedAddonIds.includes(a.id)}
							<Button
								type="button"
								size="xs"
								variant={active ? 'default' : 'outline'}
								onclick={() => toggleAddon(a.id)}
								class={cn('h-8 rounded-xl text-xs font-semibold cursor-pointer gap-1', active && 'bg-emerald-600 hover:bg-emerald-700 text-white')}
							>
								{#if active}<Check class="h-3 w-3" />{/if}
								<span>{a.name}</span>
								{#if a.price_minor > 0}
									<span class="font-mono text-[10px] opacity-85">+{i18n.formatMinorPrice(a.price_minor, currency)}</span>
								{/if}
							</Button>
						{/each}
					</div>
				</div>
			{/if}
		</div>
	{/if}
</div>
