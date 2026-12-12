<script lang="ts">
	import { Input } from '$lib/components/ui/input/index.js';
	import { country } from '$lib/stores/country.svelte';
	import { formatCurrency } from '$lib/utils/formatters';
	import { AlertTriangle, Percent, Tag } from 'lucide-svelte';

	let {
		basePrice = $bindable<number>(0),
		compareAtPrice = $bindable<number>(0),
		costPrice = $bindable<number>(0),
		currencySymbol = country.currencySymbol,
		showValidation = false
	}: {
		basePrice: number;
		compareAtPrice: number;
		costPrice: number;
		currencySymbol?: string;
		showValidation?: boolean;
	} = $props();

	let offerMode = $state<'fixed' | 'percent'>('fixed');
	let discountPercent = $state<number>(0);

	// Sync percent display when compareAtPrice & basePrice are loaded/edited in fixed mode
	$effect(() => {
		if (offerMode === 'fixed') {
			const p = Number(basePrice) || 0;
			const c = Number(compareAtPrice) || 0;
			if (p > 0 && c > p) {
				discountPercent = Math.round(((c - p) / c) * 100);
			} else {
				discountPercent = 0;
			}
		}
	});

	function handlePercentInput(e: Event) {
		const raw = parseFloat((e.currentTarget as HTMLInputElement).value);
		const pct = Number.isFinite(raw) ? Math.max(0, Math.min(95, raw)) : 0;
		discountPercent = pct;
		const p = Number(basePrice) || 0;
		if (p > 0 && pct > 0) {
			// If customer pays `basePrice` after `pct%` off, original strikethrough compareAtPrice = basePrice / (1 - pct/100)
			compareAtPrice = Number((p / (1 - pct / 100)).toFixed(2));
		} else {
			compareAtPrice = 0;
		}
	}

	function handleBasePriceChange() {
		if (offerMode === 'percent' && discountPercent > 0 && Number(basePrice) > 0) {
			compareAtPrice = Number((Number(basePrice) / (1 - discountPercent / 100)).toFixed(2));
		}
	}

	const netSellingPrice = $derived(Number(basePrice) || 0);
	const originalComparePrice = $derived(Number(compareAtPrice) || 0);
	const numericCostPrice = $derived(Number(costPrice) || 0);

	const computedDiscountPct = $derived(
		netSellingPrice > 0 && originalComparePrice > netSellingPrice
			? Math.round(((originalComparePrice - netSellingPrice) / originalComparePrice) * 100)
			: 0
	);

	const lossPerItem = $derived(
		numericCostPrice > 0 && netSellingPrice > 0 && netSellingPrice < numericCostPrice
			? Number((numericCostPrice - netSellingPrice).toFixed(2))
			: 0
	);

	const priceInvalid = $derived(showValidation && netSellingPrice < 0);
</script>

<div class="space-y-4">
	<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
		<div>
			<label for="base-price-shared" class="text-xs font-bold text-slate-700 block mb-1.5">
				Selling Price ({currencySymbol})
			</label>
			<Input
				id="base-price-shared"
				type="number"
				min="0"
				step="0.01"
				inputmode="decimal"
				bind:value={basePrice}
				oninput={handleBasePriceChange}
				placeholder="0"
				class="h-10 rounded-xl bg-slate-50 font-black text-slate-900 text-sm focus-visible:ring-[#5B4DFF] {priceInvalid
					? 'border-rose-500 ring-1 ring-rose-500/30 bg-rose-50/40'
					: 'border-slate-200'}"
			/>
			{#if priceInvalid}
				<span class="text-[11px] font-semibold text-rose-600 mt-1 block">Selling price cannot be negative</span>
			{:else}
				<span class="text-[10px] text-slate-400 mt-1 block">Optional (defaults to 0) — final net price the customer pays</span>
				{#if Number(basePrice) === 0}
					<div
						class="mt-2 flex items-start gap-2 rounded-xl border border-amber-300 bg-amber-50 px-2.5 py-2 text-[11px] font-medium text-amber-800"
						role="status"
					>
						<AlertTriangle class="mt-0.5 h-3.5 w-3.5 shrink-0 text-amber-600" />
						<span>Price is 0 — customers or merchants will see 0 unless updated before publishing.</span>
					</div>
				{/if}
			{/if}
		</div>

		<div>
			<div class="flex items-center justify-between gap-1 mb-1.5">
				<label for="compare-price-shared" class="text-xs font-bold text-slate-700">
					{offerMode === 'percent' ? 'Discount (%)' : `Compare Price (${currencySymbol})`}
				</label>
				<div class="inline-flex rounded-lg border border-slate-200 bg-slate-100 p-0.5 text-[10px] font-bold">
					<button
						type="button"
						onclick={() => (offerMode = 'fixed')}
						class="px-1.5 py-0.5 rounded-md cursor-pointer transition-colors {offerMode === 'fixed'
							? 'bg-white text-slate-900 shadow-2xs'
							: 'text-slate-500'}"
					>
						Fixed
					</button>
					<button
						type="button"
						onclick={() => (offerMode = 'percent')}
						class="px-1.5 py-0.5 rounded-md cursor-pointer transition-colors inline-flex items-center gap-0.5 {offerMode === 'percent'
							? 'bg-white text-slate-900 shadow-2xs'
							: 'text-slate-500'}"
					>
						<Percent class="w-2.5 h-2.5" /> Off
					</button>
				</div>
			</div>

			{#if offerMode === 'percent'}
				<Input
					id="compare-price-shared"
					type="number"
					min="0"
					max="95"
					step="1"
					value={discountPercent}
					oninput={handlePercentInput}
					placeholder="20"
					class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-semibold focus-visible:ring-[#5B4DFF]"
				/>
				<span class="text-[10px] text-slate-400 mt-1 block">Auto-calculates original strikethrough price</span>
			{:else}
				<Input
					id="compare-price-shared"
					type="number"
					min="0"
					step="0.01"
					inputmode="decimal"
					bind:value={compareAtPrice}
					placeholder="340"
					class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-semibold focus-visible:ring-[#5B4DFF]"
				/>
				<span class="text-[10px] text-slate-400 mt-1 block">Original strikethrough price (higher than selling)</span>
			{/if}
		</div>

		<div>
			<label for="cost-price-shared" class="text-xs font-bold text-slate-700 block mb-1.5">
				Cost Price ({currencySymbol})
			</label>
			<Input
				id="cost-price-shared"
				type="number"
				min="0"
				step="0.01"
				inputmode="decimal"
				bind:value={costPrice}
				placeholder="190"
				class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-semibold focus-visible:ring-[#5B4DFF]"
			/>
			<span class="text-[10px] text-slate-400 mt-1 block">Internal cost for profit & loss protection</span>
		</div>
	</div>

	<!-- Live Final Customer Price vs Strikethrough Preview -->
	{#if netSellingPrice > 0}
		<div class="flex flex-wrap items-center justify-between gap-2 px-3.5 py-2.5 rounded-xl bg-slate-50 border border-slate-200/80 text-xs">
			<div class="flex items-center gap-2 flex-wrap">
				<Tag class="w-3.5 h-3.5 text-emerald-600 shrink-0" />
				<span class="text-slate-500 font-medium">Customer sees:</span>
				<span class="font-black text-slate-900">
					{formatCurrency(netSellingPrice, country.current)}
				</span>
				{#if computedDiscountPct > 0}
					<span class="line-through text-slate-400 font-semibold">
						{formatCurrency(originalComparePrice, country.current)}
					</span>
					<span class="px-2 py-0.5 rounded-full bg-emerald-100 text-emerald-700 text-[10px] font-black">
						{computedDiscountPct}% OFF
					</span>
				{/if}
			</div>
			{#if numericCostPrice > 0 && netSellingPrice >= numericCostPrice}
				<span class="text-[11px] font-bold text-emerald-700">
					Est. Margin: +{formatCurrency(netSellingPrice - numericCostPrice, country.current)}
				</span>
			{/if}
		</div>
	{/if}

	<!-- Cost Price Loss Guardrail Warning -->
	{#if lossPerItem > 0}
		<div
			class="flex items-start gap-2.5 p-3.5 rounded-xl border border-rose-300 bg-rose-50 text-rose-800 text-xs"
			role="alert"
		>
			<AlertTriangle class="w-4 h-4 text-rose-600 shrink-0 mt-0.5" />
			<div>
				<p class="font-black">Warning: Selling price is below your Cost Price</p>
				<p class="text-[11px] text-rose-700 mt-0.5">
					At {formatCurrency(netSellingPrice, country.current)} vs cost {formatCurrency(numericCostPrice, country.current)},
					you will lose <strong>{formatCurrency(lossPerItem, country.current)}</strong> per item.
				</p>
			</div>
		</div>
	{/if}
</div>
