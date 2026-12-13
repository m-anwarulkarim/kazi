<script lang="ts">
	import { Input } from '$lib/components/ui/input/index.js';
	import { country } from '$lib/stores/country.svelte';
	import { formatCurrency } from '$lib/utils/formatters';
	import {
		type ProductDiscountMode,
		type ProductDiscountTierMajor,
		type ProductTierRewardType
	} from '$lib/utils/product-tiers';
	import { AlertTriangle, Calendar, Layers, Percent, Plus, Tag, Trash2 } from 'lucide-svelte';

	let {
		basePrice = $bindable<number>(0),
		compareAtPrice = $bindable<number>(0),
		costPrice = $bindable<number>(0),
		discountMode = $bindable<ProductDiscountMode>('none'),
		discountTiers = $bindable<ProductDiscountTierMajor[]>([]),
		discountStartsAt = $bindable<string>(''),
		discountEndsAt = $bindable<string>(''),
		unitLabel = 'pcs',
		currencySymbol = country.currencySymbol,
		showValidation = false,
		requirePositive = false,
		hideCompareAndCost = false,
		hasError = $bindable<boolean>(false)
	}: {
		basePrice: number;
		compareAtPrice: number;
		costPrice: number;
		discountMode?: ProductDiscountMode;
		discountTiers?: ProductDiscountTierMajor[];
		discountStartsAt?: string;
		discountEndsAt?: string;
		unitLabel?: string;
		currencySymbol?: string;
		showValidation?: boolean;
		requirePositive?: boolean;
		hideCompareAndCost?: boolean;
		hasError?: boolean;
	} = $props();

	let showSchedule = $state(false);
	$effect(() => {
		if ((discountStartsAt || '').trim() || (discountEndsAt || '').trim()) {
			showSchedule = true;
		}
	});

	const cleanUnit = $derived((unitLabel || '').trim() || 'pcs');
	const isTieredMode = $derived(discountMode === 'tiered_quantity' || discountMode === 'tiered_amount');

	function selectDiscountMode(next: ProductDiscountMode) {
		discountMode = next;
		if (next === 'tiered_quantity' && discountTiers.length === 0) {
			const sampleUnit = numericRegular > 0 ? Number((numericRegular * 0.9).toFixed(2)) : 0;
			discountTiers = [{ min_value: 3, reward_type: sampleUnit > 0 ? 'unit_price' : 'percent_off', reward_value: sampleUnit > 0 ? sampleUnit : 10 }];
		} else if (next === 'tiered_amount' && discountTiers.length === 0) {
			const sampleMin = numericRegular > 0 ? Number((numericRegular * 3).toFixed(2)) : (country.isBd ? 500 : 30);
			discountTiers = [{ min_value: sampleMin, reward_type: 'percent_off', reward_value: 10 }];
		}
	}

	function addTierRow() {
		const last = discountTiers[discountTiers.length - 1];
		if (discountMode === 'tiered_quantity') {
			const nextMin = last ? Math.max(2, Math.round(last.min_value) + 3) : 3;
			discountTiers = [...discountTiers, { min_value: nextMin, reward_type: 'percent_off', reward_value: 15 }];
		} else {
			const step = numericRegular > 0 ? Math.max(1, Math.round(numericRegular * 2)) : (country.isBd ? 500 : 25);
			const nextMin = last ? Number((last.min_value + step).toFixed(2)) : step;
			discountTiers = [...discountTiers, { min_value: nextMin, reward_type: 'percent_off', reward_value: 15 }];
		}
	}

	function removeTierRow(idx: number) {
		discountTiers = discountTiers.filter((_, i) => i !== idx);
	}

	function updateTier(idx: number, patch: Partial<ProductDiscountTierMajor>) {
		discountTiers = discountTiers.map((row, i) => (i === idx ? { ...row, ...patch } : row));
	}

	function tierPreviewText(row: ProductDiscountTierMajor): string {
		if (!row || !(Number(row.min_value) > 0) || !(Number(row.reward_value) > 0)) return '';
		const rewardTxt =
			row.reward_type === 'unit_price'
				? `${formatCurrency(Number(row.reward_value), country.current)}/${cleanUnit}`
				: row.reward_type === 'flat_off'
					? `${formatCurrency(Number(row.reward_value), country.current)} off`
					: `${row.reward_value}% off`;
		if (discountMode === 'tiered_quantity') {
			return `Buy ${Math.round(Number(row.min_value))}+ ${cleanUnit} → ${rewardTxt}`;
		}
		return `Spend ${formatCurrency(Number(row.min_value), country.current)}+ → ${rewardTxt}`;
	}

	let offerMode = $state<'fixed' | 'percent'>('fixed');
	let regularPrice = $state<number | string>(0);
	let offerPrice = $state<number | string>('');
	let discountPercent = $state<number>(0);

	// Track last synced external pair to avoid circular $effect loops while supporting async loads/resets
	let lastSyncedBase = NaN;
	let lastSyncedCompare = NaN;

	$effect(() => {
		const extBase = Number(basePrice) || 0;
		const extCmp = Number(compareAtPrice) || 0;
		if (extBase !== lastSyncedBase || extCmp !== lastSyncedCompare) {
			lastSyncedBase = extBase;
			lastSyncedCompare = extCmp;
			if (extCmp > extBase && extCmp > 0) {
				regularPrice = extCmp;
				offerPrice = extBase;
				discountPercent = Math.round(((extCmp - extBase) / extCmp) * 100);
			} else {
				regularPrice = extBase;
				offerPrice = '';
				discountPercent = 0;
			}
		}
	});

	function syncToParent() {
		const reg = Math.max(0, Number(regularPrice) || 0);
		const rawOff = offerPrice === '' || offerPrice === null ? 0 : Number(offerPrice) || 0;
		const off = Math.max(0, rawOff);

		let nextBase = reg;
		let nextCmp = 0;
		if (off > 0 && reg > 0 && off < reg) {
			nextBase = off;
			nextCmp = reg;
			if (offerMode === 'fixed') {
				discountPercent = Math.round(((reg - off) / reg) * 100);
			}
		} else {
			if (offerMode === 'fixed') {
				discountPercent = 0;
			}
		}

		lastSyncedBase = nextBase;
		lastSyncedCompare = nextCmp;
		basePrice = nextBase;
		compareAtPrice = nextCmp;
	}

	function handleRegularInput() {
		const reg = Math.max(0, Number(regularPrice) || 0);
		if (offerMode === 'percent' && discountPercent > 0 && reg > 0) {
			offerPrice = Number((reg * (1 - discountPercent / 100)).toFixed(2));
		}
		syncToParent();
	}

	function handleOfferInput() {
		syncToParent();
	}

	function handlePercentInput(e: Event) {
		const raw = parseFloat((e.currentTarget as HTMLInputElement).value);
		const pct = Number.isFinite(raw) ? Math.max(0, Math.min(95, raw)) : 0;
		discountPercent = pct;
		const reg = Number(regularPrice) || 0;
		if (reg > 0 && pct > 0) {
			offerPrice = Number((reg * (1 - pct / 100)).toFixed(2));
		} else {
			offerPrice = '';
		}
		syncToParent();
	}

	const numericRegular = $derived(Number(regularPrice) || 0);
	const numericOffer = $derived(offerPrice === '' || offerPrice === null ? 0 : Number(offerPrice) || 0);
	const netSellingPrice = $derived(Number(basePrice) || 0);
	const originalComparePrice = $derived(Number(compareAtPrice) || 0);
	const numericCostPrice = $derived(Number(costPrice) || 0);

	const computedDiscountPct = $derived(
		netSellingPrice > 0 && originalComparePrice > netSellingPrice
			? Math.round(((originalComparePrice - netSellingPrice) / originalComparePrice) * 100)
			: 0
	);

	const offerExceedsRegular = $derived(
		numericOffer > 0 && numericRegular > 0 && numericOffer > numericRegular
	);
	const priceNegative = $derived(numericRegular < 0 || numericOffer < 0);
	const priceRequiredMissing = $derived(showValidation && requirePositive && netSellingPrice <= 0);
	const regularInvalid = $derived(priceNegative || priceRequiredMissing);

	$effect(() => {
		hasError = offerExceedsRegular || priceNegative || priceRequiredMissing;
	});

	const lossPerItem = $derived(
		numericCostPrice > 0 && netSellingPrice > 0 && netSellingPrice < numericCostPrice
			? Number((numericCostPrice - netSellingPrice).toFixed(2))
			: 0
	);
</script>

<div class="space-y-4">
	<div class="grid grid-cols-1 {hideCompareAndCost ? '' : 'sm:grid-cols-3'} gap-4">
		<!-- 1. Left: Regular Price -->
		<div>
			<label for="regular-price-shared" class="text-xs font-bold text-slate-700 dark:text-slate-200 block mb-1.5">
				{hideCompareAndCost ? `Default Price (${currencySymbol})` : `Regular Price (${currencySymbol})`}{#if requirePositive} <span class="text-rose-500">*</span>{/if}
			</label>
			<Input
				id="regular-price-shared"
				type="number"
				min="0"
				step="0.01"
				inputmode="decimal"
				bind:value={regularPrice}
				oninput={handleRegularInput}
				placeholder="0"
				aria-invalid={regularInvalid}
				class="h-10 rounded-xl bg-slate-50 dark:bg-slate-900 font-black text-slate-900 dark:text-slate-100 text-sm focus-visible:ring-[#5B4DFF] {regularInvalid
					? 'border-rose-500 ring-1 ring-rose-500/30 bg-rose-50/40 dark:bg-rose-950/30'
					: 'border-slate-200 dark:border-slate-700'}"
			/>
			{#if priceNegative}
				<span class="text-[11px] font-semibold text-rose-600 dark:text-rose-400 mt-1 block">
					Price cannot be negative
				</span>
			{:else if priceRequiredMissing}
				<span class="text-[11px] font-semibold text-rose-600 dark:text-rose-400 mt-1 block">
					Regular price must be greater than 0
				</span>
			{:else}
				<span class="text-[10px] text-slate-400 dark:text-slate-500 mt-1 block">
					Standard price before any discount
				</span>
				{#if numericRegular === 0}
					<div
						class="mt-2 flex items-start gap-2 rounded-xl border border-amber-300 dark:border-amber-800/70 bg-amber-50 dark:bg-amber-950/40 px-2.5 py-2 text-[11px] font-medium text-amber-800 dark:text-amber-300"
						role="status"
					>
						<AlertTriangle class="mt-0.5 h-3.5 w-3.5 shrink-0 text-amber-600 dark:text-amber-400" />
						<span>Price is 0 — customers will see 0 unless updated before publishing.</span>
					</div>
				{/if}
			{/if}
		</div>

		{#if !hideCompareAndCost}
		<!-- 2. Right: Offer Price (Fixed | % Off) -->
		<div>
			<div class="flex items-center justify-between gap-1 mb-1.5">
				<div class="flex items-center gap-1.5 min-w-0">
					<label for="offer-price-shared" class="text-xs font-bold text-slate-700 dark:text-slate-200 truncate">
						{offerMode === 'percent' ? 'Discount (%)' : `Offer Price (${currencySymbol})`}
					</label>
					{#if computedDiscountPct > 0}
						<span class="px-1.5 py-0.5 rounded-full bg-emerald-100 dark:bg-emerald-950 text-emerald-700 dark:text-emerald-300 text-[10px] font-black shrink-0">
							{computedDiscountPct}% OFF
						</span>
					{/if}
				</div>
				<div class="inline-flex rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-100 dark:bg-slate-800 p-0.5 text-[10px] font-bold shrink-0">
					<button
						type="button"
						onclick={() => (offerMode = 'fixed')}
						class="px-1.5 py-0.5 rounded-md cursor-pointer transition-colors {offerMode === 'fixed'
							? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-2xs'
							: 'text-slate-500 dark:text-slate-400'}"
					>
						Fixed
					</button>
					<button
						type="button"
						onclick={() => (offerMode = 'percent')}
						class="px-1.5 py-0.5 rounded-md cursor-pointer transition-colors inline-flex items-center gap-0.5 {offerMode === 'percent'
							? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-2xs'
							: 'text-slate-500 dark:text-slate-400'}"
					>
						<Percent class="w-2.5 h-2.5" /> Off
					</button>
				</div>
			</div>

			{#if offerMode === 'percent'}
				<Input
					id="offer-price-shared"
					type="number"
					min="0"
					max="95"
					step="1"
					value={discountPercent}
					oninput={handlePercentInput}
					placeholder="20"
					class="h-10 rounded-xl bg-slate-50 dark:bg-slate-900 border-slate-200 dark:border-slate-700 text-xs font-semibold text-slate-900 dark:text-slate-100 focus-visible:ring-[#5B4DFF]"
				/>
				<span class="text-[10px] text-slate-400 dark:text-slate-500 mt-1 block">
					{numericOffer > 0 && numericOffer < numericRegular
						? `Offer price: ${formatCurrency(numericOffer, country.current)}`
						: 'Auto-calculates discounted Offer Price'}
				</span>
			{:else}
				<Input
					id="offer-price-shared"
					type="number"
					min="0"
					step="0.01"
					inputmode="decimal"
					bind:value={offerPrice}
					oninput={handleOfferInput}
					placeholder="Optional"
					aria-invalid={offerExceedsRegular}
					class="h-10 rounded-xl bg-slate-50 dark:bg-slate-900 text-xs font-semibold text-slate-900 dark:text-slate-100 focus-visible:ring-[#5B4DFF] {offerExceedsRegular
						? 'border-rose-500 ring-1 ring-rose-500/30 bg-rose-50/40 dark:bg-rose-950/30'
						: 'border-slate-200 dark:border-slate-700'}"
				/>
				{#if offerExceedsRegular}
					<span class="text-[11px] font-semibold text-rose-600 dark:text-rose-400 mt-1 block" role="alert">
						Offer price cannot exceed Regular price
					</span>
				{:else}
					<span class="text-[10px] text-slate-400 dark:text-slate-500 mt-1 block">
						Optional discounted price (must be &lt; Regular Price)
					</span>
				{/if}
			{/if}
		</div>

		<!-- 3. Third Column: Cost Price -->
		<div>
			<label for="cost-price-shared" class="text-xs font-bold text-slate-700 dark:text-slate-200 block mb-1.5">
				Cost Price ({currencySymbol})
			</label>
			<Input
				id="cost-price-shared"
				type="number"
				min="0"
				step="0.01"
				inputmode="decimal"
				bind:value={costPrice}
				placeholder={numericRegular > 0 ? String(Number((numericRegular * 0.7).toFixed(2))) : '0'}
				class="h-10 rounded-xl bg-slate-50 dark:bg-slate-900 border-slate-200 dark:border-slate-700 text-xs font-semibold text-slate-900 dark:text-slate-100 focus-visible:ring-[#5B4DFF]"
			/>
			<span class="text-[10px] text-slate-400 dark:text-slate-500 mt-1 block">
				Internal cost for profit &amp; loss protection
			</span>
		</div>
		{/if}
	</div>

	<!-- Live Final Customer Price vs Strikethrough Preview -->
	{#if netSellingPrice > 0}
		<div class="flex flex-wrap items-center justify-between gap-2 px-3.5 py-2.5 rounded-xl bg-slate-50 dark:bg-slate-900/70 border border-slate-200/80 dark:border-slate-800 text-xs">
			<div class="flex items-center gap-2 flex-wrap">
				<Tag class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400 shrink-0" />
				<span class="text-slate-500 dark:text-slate-400 font-medium">Customer sees:</span>
				<span class="font-black text-slate-900 dark:text-white">
					{formatCurrency(netSellingPrice, country.current)}
				</span>
				{#if computedDiscountPct > 0}
					<span class="line-through text-slate-400 dark:text-slate-500 font-semibold">
						{formatCurrency(originalComparePrice, country.current)}
					</span>
					<span class="px-2 py-0.5 rounded-full bg-emerald-100 dark:bg-emerald-950 text-emerald-700 dark:text-emerald-300 text-[10px] font-black">
						{computedDiscountPct}% OFF
					</span>
				{/if}
			</div>
			{#if numericCostPrice > 0 && netSellingPrice >= numericCostPrice}
				<span class="text-[11px] font-bold text-emerald-700 dark:text-emerald-400">
					Est. Margin: +{formatCurrency(netSellingPrice - numericCostPrice, country.current)}
				</span>
			{/if}
		</div>
	{/if}

	<!-- Cost Price Loss Guardrail Warning -->
	{#if lossPerItem > 0}
		<div
			class="flex items-start gap-2.5 p-3.5 rounded-xl border border-rose-300 dark:border-rose-800/70 bg-rose-50 dark:bg-rose-950/40 text-rose-800 dark:text-rose-200 text-xs"
			role="alert"
		>
			<AlertTriangle class="w-4 h-4 text-rose-600 dark:text-rose-400 shrink-0 mt-0.5" />
			<div>
				<p class="font-black">Warning: Offer / Selling price is below your Cost Price</p>
				<p class="text-[11px] text-rose-700 dark:text-rose-300 mt-0.5">
					At {formatCurrency(netSellingPrice, country.current)} vs cost {formatCurrency(numericCostPrice, country.current)},
					you will lose <strong>{formatCurrency(lossPerItem, country.current)}</strong> per item.
				</p>
			</div>
		</div>
	{/if}

	<!-- Multi-Mode Tiered Discount Engine -->
	{#if !hideCompareAndCost}
		<div class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-slate-50/60 dark:bg-slate-900/50 p-3.5 sm:p-4 space-y-3.5">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<div class="flex items-center gap-2">
					<Layers class="w-4 h-4 text-[#5B4DFF] shrink-0" />
					<span class="text-xs font-extrabold text-slate-800 dark:text-slate-100">Discount Mode</span>
				</div>
				<div class="inline-flex flex-wrap rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 p-0.5 text-[11px] font-bold">
					{#each [
						{ id: 'single', label: 'Single Offer' },
						{ id: 'tiered_quantity', label: `By Quantity (${cleanUnit})` },
						{ id: 'tiered_amount', label: `By Amount (${currencySymbol})` }
					] as tab (tab.id)}
						{@const active = tab.id === 'single' ? !isTieredMode : discountMode === tab.id}
						<button
							type="button"
							onclick={() => selectDiscountMode(tab.id as ProductDiscountMode)}
							class="px-2.5 py-1 rounded-lg transition-colors cursor-pointer {active
								? 'bg-[#5B4DFF] text-white shadow-2xs'
								: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
						>
							{tab.label}
						</button>
					{/each}
				</div>
			</div>

			{#if isTieredMode}
				<div class="space-y-2.5">
					<div class="flex items-center justify-between gap-2">
						<p class="text-[11px] text-slate-500 dark:text-slate-400">
							{discountMode === 'tiered_quantity'
								? `Reward customers automatically when they order higher ${cleanUnit} quantities.`
								: `Reward customers automatically when their line total reaches a ${currencySymbol} spend threshold.`}
						</p>
						<button
							type="button"
							onclick={addTierRow}
							class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-emerald-600 hover:bg-emerald-700 text-white text-[11px] font-bold shrink-0 cursor-pointer"
						>
							<Plus class="w-3 h-3" />
							Add Tier
						</button>
					</div>

					{#each discountTiers as row, idx (idx)}
						{@const preview = tierPreviewText(row)}
						<div class="rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 p-3 space-y-2">
							<div class="grid grid-cols-1 sm:grid-cols-[1fr_1.15fr_1fr_auto] gap-2.5 items-end">
								<div>
									<label for={`tier-min-${idx}`} class="block text-[10px] font-bold text-slate-500 dark:text-slate-400 mb-1">
										{discountMode === 'tiered_quantity' ? `Min Qty (${cleanUnit})` : `Min Spend (${currencySymbol})`}
									</label>
									<Input
										id={`tier-min-${idx}`}
										type="number"
										min={discountMode === 'tiered_quantity' ? '1' : '0.01'}
										step={discountMode === 'tiered_quantity' ? '1' : '0.01'}
										value={row.min_value}
										oninput={(e) => updateTier(idx, { min_value: Number((e.currentTarget as HTMLInputElement).value) || 0 })}
										placeholder={discountMode === 'tiered_quantity' ? '3' : String(numericRegular > 0 ? Number((numericRegular * 3).toFixed(2)) : 10)}
										class="h-9 text-xs font-bold"
									/>
								</div>

								<div>
									<label for={`tier-type-${idx}`} class="block text-[10px] font-bold text-slate-500 dark:text-slate-400 mb-1">
										Reward Type
									</label>
									<select
										id={`tier-type-${idx}`}
										value={row.reward_type}
										onchange={(e) => updateTier(idx, { reward_type: (e.currentTarget as HTMLSelectElement).value as ProductTierRewardType })}
										class="w-full h-9 rounded-md border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-2.5 text-xs font-semibold text-slate-800 dark:text-slate-100"
									>
										{#if discountMode === 'tiered_quantity'}
											<option value="unit_price">Unit Price ({currencySymbol}/{cleanUnit})</option>
										{/if}
										<option value="flat_off">Flat Off ({currencySymbol})</option>
										<option value="percent_off">Percent Off (%)</option>
									</select>
								</div>

								<div>
									<label for={`tier-val-${idx}`} class="block text-[10px] font-bold text-slate-500 dark:text-slate-400 mb-1">
										{row.reward_type === 'percent_off'
											? 'Discount (%)'
											: row.reward_type === 'unit_price'
												? `Price / ${cleanUnit} (${currencySymbol})`
												: `Discount (${currencySymbol})`}
									</label>
									<Input
										id={`tier-val-${idx}`}
										type="number"
										min="0"
										max={row.reward_type === 'percent_off' ? '95' : undefined}
										step={row.reward_type === 'percent_off' ? '1' : '0.01'}
										value={row.reward_value}
										oninput={(e) => updateTier(idx, { reward_value: Number((e.currentTarget as HTMLInputElement).value) || 0 })}
										placeholder={row.reward_type === 'percent_off' ? '15' : String(numericRegular > 0 ? Number((numericRegular * 0.85).toFixed(2)) : 5)}
										class="h-9 text-xs font-bold"
									/>
								</div>

								<button
									type="button"
									onclick={() => removeTierRow(idx)}
									aria-label="Remove tier"
									class="h-9 w-9 rounded-lg border border-rose-200 dark:border-rose-900/60 text-rose-600 dark:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-950/40 flex items-center justify-center cursor-pointer"
								>
									<Trash2 class="w-3.5 h-3.5" />
								</button>
							</div>
							{#if preview}
								<div class="text-[11px] font-bold text-emerald-700 dark:text-emerald-400 flex items-center gap-1.5">
									<Tag class="w-3 h-3 shrink-0" />
									<span>{preview}</span>
								</div>
							{/if}
						</div>
					{/each}

					<!-- Optional Schedule Window -->
					<div class="pt-1">
						<button
							type="button"
							onclick={() => (showSchedule = !showSchedule)}
							class="inline-flex items-center gap-1.5 text-[11px] font-bold text-slate-600 dark:text-slate-300 hover:text-[#5B4DFF] cursor-pointer"
						>
							<Calendar class="w-3.5 h-3.5" />
							<span>{showSchedule ? 'Hide offer schedule' : 'Set optional start / end schedule'}</span>
						</button>
						{#if showSchedule}
							<div class="mt-2 grid grid-cols-1 sm:grid-cols-2 gap-2.5">
								<div>
									<label for="tier-starts-at" class="block text-[10px] font-bold text-slate-500 dark:text-slate-400 mb-1">Starts At (optional)</label>
									<Input id="tier-starts-at" type="datetime-local" bind:value={discountStartsAt} class="h-9 text-xs" />
								</div>
								<div>
									<label for="tier-ends-at" class="block text-[10px] font-bold text-slate-500 dark:text-slate-400 mb-1">Ends At (optional)</label>
									<Input id="tier-ends-at" type="datetime-local" bind:value={discountEndsAt} class="h-9 text-xs" />
								</div>
							</div>
						{/if}
					</div>
				</div>
			{/if}
		</div>
	{/if}
</div>
