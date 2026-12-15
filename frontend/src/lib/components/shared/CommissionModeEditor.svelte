<script lang="ts" module>
	export interface TierDraft {
		min_major: string;
		max_major: string; // empty = unbounded (∞)
		rate_type: 'percentage' | 'flat_amount';
		rate_value: string; // % for percentage, major currency units for flat_amount
	}

	export function validateTierDrafts(tiers: TierDraft[], basis: 'amount' | 'quantity'): string | null {
		if (!tiers || tiers.length === 0) {
			return 'Add at least one tiered slab.';
		}
		const parsed: Array<{ min: number; max: number | null; rateType: string; rateVal: number }> = [];
		for (let i = 0; i < tiers.length; i++) {
			const t = tiers[i];
			const minStr = String(t.min_major ?? '').trim();
			const maxStr = String(t.max_major ?? '').trim();
			const rateStr = String(t.rate_value ?? '').trim();
			const min = minStr === '' ? NaN : parseFloat(minStr);
			const max = maxStr === '' ? null : parseFloat(maxStr);
			const rv = rateStr === '' ? NaN : parseFloat(rateStr);
			if (!Number.isFinite(min) || min < 0) {
				return `Tier ${i + 1}: enter a valid non-negative Min ${basis === 'quantity' ? 'quantity' : 'amount'}.`;
			}
			if (basis === 'quantity' && min === 0 && max !== null && max <= 0) {
				return `Tier ${i + 1}: Max quantity must be greater than 0.`;
			}
			if (max !== null && (!Number.isFinite(max) || max <= min)) {
				return `Tier ${i + 1}: Max must be greater than Min.`;
			}
			if (!Number.isFinite(rv) || rv < 0) {
				return `Tier ${i + 1}: enter a valid non-negative rate.`;
			}
			if (t.rate_type === 'percentage' && rv > 100) {
				return `Tier ${i + 1}: percentage rate cannot exceed 100%.`;
			}
			parsed.push({ min, max, rateType: t.rate_type, rateVal: rv });
		}
		parsed.sort((a, b) => a.min - b.min);
		for (let i = 1; i < parsed.length; i++) {
			const prev = parsed[i - 1];
			if (prev.max === null) {
				return `Tier ${i + 1}: cannot add another slab after an open-ended (∞) tier.`;
			}
			if (parsed[i].min < prev.max) {
				return `Tier ${i + 1} overlaps Tier ${i} (${parsed[i].min} < ${prev.max}).`;
			}
		}
		return null;
	}
</script>

<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import { fieldErrorClass } from '$lib/utils/form-errors';
	import {
		AlertCircle,
		Banknote,
		Calculator,
		ChevronDown,
		ChevronUp,
		Infinity as InfinityIcon,
		Layers,
		Package,
		Percent,
		Plus,
		Trash2
	} from 'lucide-svelte';

	let {
		calcType = $bindable<'percentage' | 'flat_amount' | 'tiered'>('percentage'),
		tierBasis = $bindable<'amount' | 'quantity'>('amount'),
		applyPer = $bindable<'order' | 'item'>('order'),
		commissionPct = $bindable<number>(15),
		flatAmountMajor = $bindable<number>(0),
		tiers = $bindable<TierDraft[]>([
			{ min_major: '0', max_major: '500', rate_type: 'percentage', rate_value: '15' },
			{ min_major: '500', max_major: '', rate_type: 'percentage', rate_value: '12' }
		]),
		currencyCode = 'BDT',
		currencySymbol = '৳',
		samplePriceMajor = 500,
		showApplyPer = true,
		errors = {},
		onClearError
	}: {
		calcType: 'percentage' | 'flat_amount' | 'tiered';
		tierBasis?: 'amount' | 'quantity';
		applyPer?: 'order' | 'item';
		commissionPct: number;
		flatAmountMajor: number;
		tiers: TierDraft[];
		currencyCode?: string;
		currencySymbol?: string;
		samplePriceMajor?: number;
		showApplyPer?: boolean;
		errors?: { commission_pct?: string; flat_amount?: string; tiers?: string };
		onClearError?: (field: string) => void;
	} = $props();

	let previewAmount = $state<number>(samplePriceMajor > 0 ? samplePriceMajor : 500);
	let previewQty = $state<number>(1);
	let lastSamplePrice = samplePriceMajor;

	$effect(() => {
		if (samplePriceMajor > 0 && samplePriceMajor !== lastSamplePrice) {
			lastSamplePrice = samplePriceMajor;
			previewAmount = samplePriceMajor;
		}
	});

	function sanitizeNumericDraft(raw: string, allowDecimal = true): string {
		let s = String(raw ?? '').replace(allowDecimal ? /[^0-9.]/g : /[^0-9]/g, '');
		if (allowDecimal) {
			const firstDot = s.indexOf('.');
			if (firstDot !== -1) {
				s = s.slice(0, firstDot + 1) + s.slice(firstDot + 1).replace(/\./g, '');
			}
		}
		return s;
	}

	function stepTierField(
		idx: number,
		field: 'min_major' | 'max_major' | 'rate_value',
		delta: number,
		maxCap?: number
	) {
		const row = tiers[idx];
		if (!row) return;
		const curStr = String(row[field] ?? '').trim();
		const cur = curStr === '' ? 0 : parseFloat(curStr);
		const base = Number.isFinite(cur) ? cur : 0;
		let next = Math.max(0, base + delta);
		if (maxCap !== undefined) next = Math.min(maxCap, next);
		const formatted = Number.isInteger(next) ? String(next) : String(Number(next.toFixed(2)));
		row[field] = formatted;
		onClearError?.('tiers');
	}

	function addTier() {
		onClearError?.('tiers');
		const last = tiers[tiers.length - 1];
		const lastMax = String(last?.max_major ?? '').trim();
		const nextMin = lastMax !== '' ? lastMax : tierBasis === 'quantity' ? '1' : '0';
		tiers = [
			...tiers,
			{ min_major: nextMin, max_major: '', rate_type: 'percentage', rate_value: '10' }
		];
	}

	function removeTier(idx: number) {
		if (tiers.length <= 1) return;
		onClearError?.('tiers');
		tiers = tiers.filter((_, i) => i !== idx);
	}

	function switchBasis(next: 'amount' | 'quantity') {
		if (tierBasis === next) return;
		tierBasis = next;
		onClearError?.('tiers');
		// If user is on quantity basis, default to item-level qty=5 for a meaningful preview
		if (next === 'quantity' && previewQty === 1) {
			previewQty = 5;
		}
	}

	const liveTierError = $derived(
		calcType === 'tiered' ? validateTierDrafts(tiers, tierBasis) : null
	);
	const effectiveTierError = $derived(errors.tiers || liveTierError);

	const previewResult = $derived.by(() => {
		const unitPrice = Math.max(0, Number(previewAmount) || 0);
		const qty = Math.max(1, Math.round(Number(previewQty) || 1));
		const totalBase = unitPrice * qty;
		let commission = 0;
		let label = '';

		if (calcType === 'percentage') {
			const pct = Math.max(0, Math.min(100, Number(commissionPct) || 0));
			commission = (totalBase * pct) / 100;
			label = `${pct}%`;
		} else if (calcType === 'flat_amount') {
			const flat = Math.max(0, Number(flatAmountMajor) || 0);
			commission = applyPer === 'item' ? flat * qty : flat;
			label = `${currencySymbol}${flat.toFixed(2)}/${applyPer}`;
		} else {
			const metric = tierBasis === 'quantity' ? qty : totalBase;
			const matched = tiers.find((t) => {
				const min = parseFloat(String(t.min_major ?? '').trim());
				const maxStr = String(t.max_major ?? '').trim();
				const max = maxStr === '' ? null : parseFloat(maxStr);
				if (!Number.isFinite(min)) return false;
				return metric >= min && (max === null || metric < max);
			});
			if (matched) {
				const rv = Math.max(0, parseFloat(String(matched.rate_value ?? '').trim()) || 0);
				if (matched.rate_type === 'flat_amount') {
					commission = applyPer === 'item' ? rv * qty : rv;
					label = `${currencySymbol}${rv.toFixed(2)} flat`;
				} else {
					const pct = Math.min(100, rv);
					commission = (totalBase * pct) / 100;
					label = `${pct}%`;
				}
			} else {
				label = 'No matching slab';
			}
		}

		commission = Math.max(0, Math.min(totalBase, commission));
		const netPayout = Math.max(0, totalBase - commission);
		return { totalBase, qty, commission, netPayout, label };
	});
</script>

<div class="space-y-4">
	<!-- 1. 3-Tab Segmented Pill Switcher -->
	<div
		class="grid grid-cols-3 gap-1 p-1 rounded-2xl bg-slate-100 dark:bg-slate-800/90 border border-slate-200/80 dark:border-slate-700/80"
		role="tablist"
		aria-label="Commission calculation mode"
	>
		{#each [
			{ id: 'flat_amount', label: 'Fixed', Icon: Banknote },
			{ id: 'percentage', label: 'Percentage (%)', Icon: Percent },
			{ id: 'tiered', label: 'Tiered Rules', Icon: Layers }
		] as tab}
			{@const active = calcType === tab.id}
			<button
				type="button"
				role="tab"
				aria-selected={active}
				onclick={() => (calcType = tab.id as 'percentage' | 'flat_amount' | 'tiered')}
				class="h-10 px-2 rounded-xl text-xs font-bold transition-all cursor-pointer flex items-center justify-center gap-1.5 {active
					? 'bg-white dark:bg-slate-900 text-[#5B4DFF] dark:text-indigo-300 shadow-xs ring-1 ring-slate-200/80 dark:ring-slate-700'
					: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200'}"
			>
				<tab.Icon class="w-3.5 h-3.5 shrink-0" />
				<span class="truncate">{tab.label}</span>
			</button>
		{/each}
	</div>

	<!-- 2. Mode-Specific Inputs -->
	{#if calcType === 'percentage'}
		<div class="space-y-2.5" data-field="commission_pct">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<label for="cme-pct" class="text-xs font-bold text-slate-700 dark:text-slate-200">
					Platform Commission Rate (%)
				</label>
				<div class="flex items-center gap-1">
					{#each [5, 10, 15, 20, 25] as preset}
						<button
							type="button"
							onclick={() => {
								commissionPct = preset;
								onClearError?.('commission_pct');
							}}
							class="px-2 py-0.5 rounded-md text-[11px] font-bold border transition-colors cursor-pointer {Number(commissionPct) === preset
								? 'bg-[#5B4DFF]/10 border-[#5B4DFF]/40 text-[#5B4DFF] dark:text-indigo-300'
								: 'bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-slate-500 dark:text-slate-400 hover:text-slate-800 dark:hover:text-slate-200'}"
						>
							{preset}%
						</button>
					{/each}
				</div>
			</div>
			<div class="relative max-w-xs">
				<input
					id="cme-pct"
					type="number"
					step="0.01"
					min={0}
					max={100}
					bind:value={commissionPct}
					oninput={() => onClearError?.('commission_pct')}
					class="w-full h-10 pl-3.5 pr-9 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 text-sm font-mono font-bold text-slate-900 dark:text-slate-100 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/40 {fieldErrorClass(Boolean(errors.commission_pct))}"
				/>
				<span class="absolute right-3 top-1/2 -translate-y-1/2 text-xs font-black text-slate-400">%</span>
			</div>
			{#if errors.commission_pct}
				<p class="text-xs font-medium text-rose-600 dark:text-rose-400">{errors.commission_pct}</p>
			{/if}
		</div>
	{:else if calcType === 'flat_amount'}
		<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
			<div data-field="flat_amount">
				<label for="cme-flat" class="block text-xs font-bold text-slate-700 dark:text-slate-200 mb-1.5">
					Fixed Commission ({currencyCode})
				</label>
				<div class="relative">
					<span class="absolute left-3 top-1/2 -translate-y-1/2 text-xs font-black text-slate-400">{currencySymbol}</span>
					<input
						id="cme-flat"
						type="number"
						step="0.01"
						min={0}
						bind:value={flatAmountMajor}
						oninput={() => onClearError?.('flat_amount')}
						class="w-full h-10 pl-8 pr-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 text-sm font-mono font-bold text-slate-900 dark:text-slate-100 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/40 {fieldErrorClass(Boolean(errors.flat_amount))}"
					/>
				</div>
				{#if errors.flat_amount}
					<p class="mt-1 text-xs font-medium text-rose-600 dark:text-rose-400">{errors.flat_amount}</p>
				{/if}
			</div>
			{#if showApplyPer}
				<div>
					<span class="block text-xs font-bold text-slate-700 dark:text-slate-200 mb-1.5">Apply Per</span>
					<div class="grid grid-cols-2 gap-2">
						<button
							type="button"
							onclick={() => (applyPer = 'order')}
							class="h-10 rounded-xl text-xs font-bold border transition-colors cursor-pointer {applyPer === 'order'
								? 'bg-emerald-600 text-white border-emerald-600 shadow-2xs'
								: 'bg-slate-50 dark:bg-slate-900 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700'}"
						>
							Per Order
						</button>
						<button
							type="button"
							onclick={() => (applyPer = 'item')}
							class="h-10 rounded-xl text-xs font-bold border transition-colors cursor-pointer {applyPer === 'item'
								? 'bg-emerald-600 text-white border-emerald-600 shadow-2xs'
								: 'bg-slate-50 dark:bg-slate-900 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700'}"
						>
							Per Item
						</button>
					</div>
				</div>
			{/if}
		</div>
	{:else}
		<div class="space-y-3" data-field="tiers">
			<!-- Tier Basis Toggle + Add Tier -->
			<div class="flex flex-wrap items-center justify-between gap-2">
				<div class="inline-flex rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-100 dark:bg-slate-800 p-0.5 text-[11px] font-bold">
					<button
						type="button"
						onclick={() => switchBasis('amount')}
						class="px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors inline-flex items-center gap-1.5 {tierBasis === 'amount'
							? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-2xs'
							: 'text-slate-500 dark:text-slate-400'}"
					>
						<Banknote class="w-3.5 h-3.5" /> By Price / Order Value
					</button>
					<button
						type="button"
						onclick={() => switchBasis('quantity')}
						class="px-2.5 py-1.5 rounded-lg cursor-pointer transition-colors inline-flex items-center gap-1.5 {tierBasis === 'quantity'
							? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-2xs'
							: 'text-slate-500 dark:text-slate-400'}"
					>
						<Package class="w-3.5 h-3.5" /> By Quantity / Unit
					</button>
				</div>

				<Button type="button" size="sm" variant="outline" onclick={addTier} class="h-8 text-xs gap-1 cursor-pointer">
					<Plus class="w-3.5 h-3.5" /> Add Tier
				</Button>
			</div>

			<p class="text-[11px] text-slate-500 dark:text-slate-400">
				{#if tierBasis === 'quantity'}
					Matches <span class="font-semibold text-slate-700 dark:text-slate-300">Min Qty ≤ Quantity &lt; Max Qty</span> (leave Max blank for <span class="font-mono font-bold">∞</span>).
				{:else}
					Matches <span class="font-semibold text-slate-700 dark:text-slate-300">Min ({currencySymbol}) ≤ Amount &lt; Max ({currencySymbol})</span> (leave Max blank for <span class="font-mono font-bold">∞</span>).
				{/if}
			</p>

			<!-- Tier Slab Rows -->
			<div class="space-y-2 rounded-xl {effectiveTierError ? 'p-2 border border-rose-500/80 ring-2 ring-rose-500/15 bg-rose-50/30 dark:bg-rose-950/20' : ''}">
				{#each tiers as tier, idx (idx)}
					<div class="grid grid-cols-1 sm:grid-cols-12 gap-2 items-center p-2.5 rounded-xl bg-slate-50/90 dark:bg-slate-900/70 border border-slate-200 dark:border-slate-700/80">
						<div class="sm:col-span-3">
							<label for="tier-min-{idx}" class="block text-[10px] font-bold uppercase tracking-wider text-slate-400 mb-0.5 sm:hidden">
								Min {tierBasis === 'quantity' ? 'Qty' : currencySymbol}
							</label>
							<div class="relative flex items-center">
								<input
									id="tier-min-{idx}"
									type="text"
									inputmode={tierBasis === 'quantity' ? 'numeric' : 'decimal'}
									value={tier.min_major}
									oninput={(e) => {
										const clean = sanitizeNumericDraft((e.currentTarget as HTMLInputElement).value, tierBasis !== 'quantity');
										tier.min_major = clean;
										(e.currentTarget as HTMLInputElement).value = clean;
										onClearError?.('tiers');
									}}
									placeholder={tierBasis === 'quantity' ? 'Min qty' : `Min (${currencySymbol})`}
									class="w-full h-9 pl-2.5 pr-7 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-xs font-mono text-slate-900 dark:text-slate-100 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
								/>
								<div class="absolute right-1 inset-y-1 flex flex-col justify-center">
									<button
										type="button"
										tabindex={-1}
										aria-label="Increase min"
										onclick={() => stepTierField(idx, 'min_major', tierBasis === 'quantity' ? 1 : 50)}
										class="h-3.5 w-4 flex items-center justify-center rounded-sm text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
									>
										<ChevronUp class="w-3 h-3" />
									</button>
									<button
										type="button"
										tabindex={-1}
										aria-label="Decrease min"
										onclick={() => stepTierField(idx, 'min_major', tierBasis === 'quantity' ? -1 : -50)}
										class="h-3.5 w-4 flex items-center justify-center rounded-sm text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
									>
										<ChevronDown class="w-3 h-3" />
									</button>
								</div>
							</div>
						</div>

						<div class="sm:col-span-3">
							<label for="tier-max-{idx}" class="block text-[10px] font-bold uppercase tracking-wider text-slate-400 mb-0.5 sm:hidden">
								Max {tierBasis === 'quantity' ? 'Qty' : currencySymbol}
							</label>
							<div class="relative flex items-center">
								<input
									id="tier-max-{idx}"
									type="text"
									inputmode={tierBasis === 'quantity' ? 'numeric' : 'decimal'}
									value={tier.max_major}
									oninput={(e) => {
										const clean = sanitizeNumericDraft((e.currentTarget as HTMLInputElement).value, tierBasis !== 'quantity');
										tier.max_major = clean;
										(e.currentTarget as HTMLInputElement).value = clean;
										onClearError?.('tiers');
									}}
									placeholder="Max (∞)"
									class="w-full h-9 pl-2.5 pr-11 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-xs font-mono text-slate-900 dark:text-slate-100 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
								/>
								{#if String(tier.max_major ?? '').trim() === ''}
									<InfinityIcon class="w-3.5 h-3.5 text-slate-400 absolute right-6 top-1/2 -translate-y-1/2 pointer-events-none" />
								{/if}
								<div class="absolute right-1 inset-y-1 flex flex-col justify-center">
									<button
										type="button"
										tabindex={-1}
										aria-label="Increase max"
										onclick={() => stepTierField(idx, 'max_major', tierBasis === 'quantity' ? 1 : 50)}
										class="h-3.5 w-4 flex items-center justify-center rounded-sm text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
									>
										<ChevronUp class="w-3 h-3" />
									</button>
									<button
										type="button"
										tabindex={-1}
										aria-label="Decrease max"
										onclick={() => stepTierField(idx, 'max_major', tierBasis === 'quantity' ? -1 : -50)}
										class="h-3.5 w-4 flex items-center justify-center rounded-sm text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
									>
										<ChevronDown class="w-3 h-3" />
									</button>
								</div>
							</div>
						</div>

						<div class="sm:col-span-3">
							<Select.Root
								type="single"
								value={tier.rate_type}
								onValueChange={(v) => {
									if (v === 'percentage' || v === 'flat_amount') {
										tier.rate_type = v;
										onClearError?.('tiers');
									}
								}}
							>
								<Select.Trigger
									aria-label="Tier {idx + 1} rate type"
									class="w-full h-9 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-xs font-semibold text-slate-900 dark:text-slate-100"
								>
									{tier.rate_type === 'flat_amount' ? `Fixed (${currencySymbol})` : 'Percentage (%)'}
								</Select.Trigger>
								<Select.Content>
									<Select.Item value="percentage" label="Percentage (%)">Percentage (%)</Select.Item>
									<Select.Item value="flat_amount" label="Fixed ({currencySymbol})">Fixed ({currencySymbol})</Select.Item>
								</Select.Content>
							</Select.Root>
						</div>

						<div class="sm:col-span-2 relative flex items-center">
							<input
								type="text"
								inputmode="decimal"
								value={tier.rate_value}
								oninput={(e) => {
									const clean = sanitizeNumericDraft((e.currentTarget as HTMLInputElement).value, true);
									tier.rate_value = clean;
									(e.currentTarget as HTMLInputElement).value = clean;
									onClearError?.('tiers');
								}}
								placeholder="Rate"
								aria-label="Tier {idx + 1} rate value"
								class="w-full h-9 pl-2.5 pr-9 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-xs font-mono font-bold text-slate-900 dark:text-slate-100 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
							/>
							<span class="absolute right-5 top-1/2 -translate-y-1/2 text-[10px] font-bold text-slate-400 pointer-events-none">
								{tier.rate_type === 'percentage' ? '%' : currencySymbol}
							</span>
							<div class="absolute right-0.5 inset-y-1 flex flex-col justify-center">
								<button
									type="button"
									tabindex={-1}
									aria-label="Increase rate"
									onclick={() => stepTierField(idx, 'rate_value', 1, tier.rate_type === 'percentage' ? 100 : undefined)}
									class="h-3.5 w-4 flex items-center justify-center rounded-sm text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
								>
									<ChevronUp class="w-3 h-3" />
								</button>
								<button
									type="button"
									tabindex={-1}
									aria-label="Decrease rate"
									onclick={() => stepTierField(idx, 'rate_value', -1, tier.rate_type === 'percentage' ? 100 : undefined)}
									class="h-3.5 w-4 flex items-center justify-center rounded-sm text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
								>
									<ChevronDown class="w-3 h-3" />
								</button>
							</div>
						</div>

						<div class="sm:col-span-1 flex justify-end sm:justify-center">
							<button
								type="button"
								onclick={() => removeTier(idx)}
								disabled={tiers.length <= 1}
								aria-label="Remove tier {idx + 1}"
								class="h-9 w-9 rounded-lg flex items-center justify-center text-rose-500 hover:bg-rose-50 dark:hover:bg-rose-950/40 hover:text-rose-700 disabled:opacity-30 cursor-pointer transition-colors"
							>
								<Trash2 class="w-4 h-4" />
							</button>
						</div>
					</div>
				{/each}
			</div>

			{#if effectiveTierError}
				<p class="flex items-center gap-1.5 text-xs font-medium text-rose-600 dark:text-rose-400" role="alert">
					<AlertCircle class="w-3.5 h-3.5 shrink-0" />
					<span>{effectiveTierError}</span>
				</p>
			{/if}
		</div>
	{/if}

	<!-- 3. Compact Live Commission Preview -->
	<div class="rounded-xl border border-indigo-200/70 dark:border-indigo-900/60 bg-indigo-50/50 dark:bg-indigo-950/25 px-3.5 py-2.5 space-y-2">
		<div class="flex flex-wrap items-center justify-between gap-2">
			<div class="flex items-center gap-1.5 text-[11px] font-bold text-indigo-900 dark:text-indigo-200">
				<Calculator class="w-3.5 h-3.5 text-[#5B4DFF] dark:text-indigo-400" />
				<span>Live Preview</span>
			</div>
			<div class="flex flex-wrap items-center gap-2 text-[11px]">
				<label class="inline-flex items-center gap-1 text-slate-600 dark:text-slate-300 font-medium">
					<span>Price:</span>
					<input
						type="number"
						min={0}
						step="1"
						bind:value={previewAmount}
						class="w-20 h-7 px-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-mono font-bold text-slate-900 dark:text-slate-100"
					/>
				</label>
				<label class="inline-flex items-center gap-1 text-slate-600 dark:text-slate-300 font-medium">
					<span>Qty:</span>
					<input
						type="number"
						min={1}
						step="1"
						bind:value={previewQty}
						class="w-14 h-7 px-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-mono font-bold text-slate-900 dark:text-slate-100"
					/>
				</label>
			</div>
		</div>

		<div class="flex flex-wrap items-center justify-between gap-2 pt-1.5 border-t border-indigo-200/50 dark:border-indigo-900/50 text-xs">
			<div class="flex items-center gap-1.5 flex-wrap">
				<span class="text-slate-500 dark:text-slate-400">Total:</span>
				<span class="font-mono font-bold text-slate-900 dark:text-white">{currencySymbol}{previewResult.totalBase.toFixed(2)}</span>
				<span class="text-slate-400">→</span>
				<span class="text-slate-500 dark:text-slate-400">Commission ({previewResult.label}):</span>
				<span class="font-mono font-black text-[#5B4DFF] dark:text-indigo-300">{currencySymbol}{previewResult.commission.toFixed(2)}</span>
			</div>
			<div class="text-[11px] font-bold text-emerald-700 dark:text-emerald-400">
				Net to Merchant: <span class="font-mono">{currencySymbol}{previewResult.netPayout.toFixed(2)}</span>
			</div>
		</div>
	</div>
</div>
