<script lang="ts">
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { country } from '$lib/stores/country.svelte';
	import { toast } from 'svelte-sonner';
	import { BadgeDollarSign, Calendar, Plus, SlidersHorizontal, Target, Trash2 } from 'lucide-svelte';
	import type { CommissionRule, CommissionTier, RuleTargets } from '../types';
	import { toDateTimeLocal } from '../helpers';

	let {
		mode,
		initialRule = null,
		targets,
		saving = false,
		onSave
	}: {
		mode: 'create' | 'edit';
		initialRule?: CommissionRule | null;
		targets: RuleTargets;
		saving?: boolean;
		onSave: (payload: Record<string, unknown>) => void | Promise<void>;
	} = $props();

	type ScopeType = 'product' | 'category' | 'merchant' | 'zone' | 'global';
	type CalcType = 'percentage' | 'flat_amount' | 'tiered';

	interface TierDraft {
		min_major: string;
		max_major: string; // empty = unbounded
		rate_type: 'percentage' | 'flat_amount';
		rate_value: string; // % for percentage, major currency units for flat_amount
	}

	const activeCurrency = $derived(country.current?.currency_code || 'BDT');
	const initialRuleType = (
		initialRule && ['product', 'category', 'merchant', 'zone', 'global'].includes(initialRule.rule_type)
			? initialRule.rule_type
			: 'global'
	) as ScopeType;
	const initialCalcType = (
		initialRule && ['percentage', 'flat_amount', 'tiered'].includes(initialRule.calc_type || '')
			? initialRule.calc_type
			: 'percentage'
	) as CalcType;

	const hadScheduleOnEdit = Boolean(initialRule?.starts_at || initialRule?.ends_at);

	let name = $state(initialRule?.name ?? '');
	let ruleType = $state<ScopeType>(initialRuleType);
	let calcType = $state<CalcType>(initialCalcType);
	let applyPer = $state<'order' | 'item'>((initialRule?.apply_per === 'item' ? 'item' : 'order'));
	let zoneId = $state(initialRule?.zone_id ?? '');
	let merchantId = $state(initialRule?.merchant_id ?? '');
	let categoryId = $state(initialRule?.category_id ?? '');
	let productCategoryId = $state(initialRule?.product_category_id ?? '');
	let productId = $state(initialRule?.product_id ?? '');
	let commissionPct = $state<number>(Number(initialRule?.commission_pct ?? 15));
	let flatAmountMajor = $state<number>(Number((((initialRule?.flat_amount ?? 0) as number) / 100).toFixed(2)));
	let serviceFeeAmount = $state<number>(Number((((initialRule?.service_fee ?? 0) as number) / 100).toFixed(2)));
	let minOrderAmount = $state<number>(Number((((initialRule?.min_order ?? 0) as number) / 100).toFixed(2)));
	let priority = $state<number>(Number(initialRule?.priority ?? 10));
	let startsAt = $state(toDateTimeLocal(initialRule?.starts_at));
	let endsAt = $state(toDateTimeLocal(initialRule?.ends_at));
	let isActive = $state(initialRule ? Boolean(initialRule.is_active) : true);

	let tiers = $state<TierDraft[]>(
		Array.isArray(initialRule?.tiers) && initialRule.tiers.length > 0
			? initialRule.tiers.map((t) => ({
					min_major: String((t.min_amount || 0) / 100),
					max_major: t.max_amount != null ? String(t.max_amount / 100) : '',
					rate_type: t.rate_type === 'flat_amount' ? 'flat_amount' : 'percentage',
					rate_value:
						t.rate_type === 'flat_amount'
							? String(((t.rate_value || 0) / 100).toFixed(2))
							: String(t.rate_value ?? 0)
				}))
			: [
					{ min_major: '0', max_major: '10', rate_type: 'percentage', rate_value: '5' },
					{ min_major: '10', max_major: '', rate_type: 'percentage', rate_value: '10' }
				]
	);

	const filteredProducts = $derived.by(() => {
		const all = targets.products ?? [];
		if (!merchantId) return all;
		return all.filter((p) => p.merchant_id === merchantId);
	});

	const filteredProductCategories = $derived.by(() => {
		const all = targets.product_categories ?? [];
		if (!merchantId) return all;
		return all.filter((c) => c.merchant_id === merchantId);
	});

	function addTier() {
		const last = tiers[tiers.length - 1];
		const nextMin = last?.max_major || '0';
		tiers = [...tiers, { min_major: nextMin, max_major: '', rate_type: 'percentage', rate_value: '10' }];
	}

	function removeTier(idx: number) {
		if (tiers.length <= 1) return;
		tiers = tiers.filter((_, i) => i !== idx);
	}

	async function handleSubmit() {
		const trimmedName = name.trim();
		if (!trimmedName) {
			toast.error('Rule name is required');
			return;
		}
		if (ruleType === 'zone' && !zoneId) {
			toast.error('Please select a target zone');
			return;
		}
		if (ruleType === 'merchant' && !merchantId) {
			toast.error('Please select a target store / merchant');
			return;
		}
		if (ruleType === 'category' && !categoryId && !productCategoryId) {
			toast.error('Please select a store menu category or global category');
			return;
		}
		if (ruleType === 'product' && !productId) {
			toast.error('Please select a target product');
			return;
		}

		const pct = Number(commissionPct);
		if (calcType === 'percentage' && (!Number.isFinite(pct) || pct < 0 || pct > 100)) {
			toast.error('Commission rate must be between 0 and 100');
			return;
		}
		const flatMajor = Number(flatAmountMajor);
		if (calcType === 'flat_amount' && (!Number.isFinite(flatMajor) || flatMajor < 0)) {
			toast.error('Flat amount must be >= 0');
			return;
		}

		let builtTiers: CommissionTier[] = [];
		if (calcType === 'tiered') {
			for (let i = 0; i < tiers.length; i++) {
				const td = tiers[i];
				const minM = parseFloat(td.min_major);
				const maxM = td.max_major.trim() === '' ? null : parseFloat(td.max_major);
				const rv = parseFloat(td.rate_value);
				if (!Number.isFinite(minM) || minM < 0) {
					toast.error(`Tier ${i + 1}: valid Min Amount is required`);
					return;
				}
				if (maxM !== null && (!Number.isFinite(maxM) || maxM <= minM)) {
					toast.error(`Tier ${i + 1}: Max Amount must be greater than Min Amount`);
					return;
				}
				if (!Number.isFinite(rv) || rv < 0 || (td.rate_type === 'percentage' && rv > 100)) {
					toast.error(`Tier ${i + 1}: invalid rate value`);
					return;
				}
				builtTiers.push({
					min_amount: Math.round(minM * 100),
					max_amount: maxM === null ? null : Math.round(maxM * 100),
					rate_type: td.rate_type,
					rate_value: td.rate_type === 'flat_amount' ? Math.round(rv * 100) : rv
				});
			}
			builtTiers.sort((a, b) => a.min_amount - b.min_amount);
			for (let i = 1; i < builtTiers.length; i++) {
				const prev = builtTiers[i - 1];
				if (prev.max_amount === null || builtTiers[i].min_amount < prev.max_amount) {
					toast.error(`Tier ${i + 1} overlaps with Tier ${i}`);
					return;
				}
			}
		}

		const fee = Number(serviceFeeAmount);
		const minOrder = Number(minOrderAmount);
		if (!Number.isFinite(fee) || fee < 0 || !Number.isFinite(minOrder) || minOrder < 0) {
			toast.error('Service fee and minimum order amount cannot be negative');
			return;
		}

		const payload: Record<string, unknown> = {
			name: trimmedName,
			rule_type: ruleType,
			calc_type: calcType,
			apply_per: applyPer,
			commission_pct: calcType === 'percentage' ? pct : 0,
			flat_amount: calcType === 'flat_amount' ? Math.round(flatMajor * 100) : 0,
			tiers: calcType === 'tiered' ? builtTiers : [],
			service_fee: Math.round(fee * 100),
			min_order: Math.round(minOrder * 100),
			priority: Math.round(Number(priority) || 0),
			is_active: isActive
		};

		if (ruleType === 'zone') payload.zone_id = zoneId;
		if (ruleType === 'merchant') payload.merchant_id = merchantId;
		if (ruleType === 'category') {
			if (categoryId) payload.category_id = categoryId;
			if (productCategoryId) payload.product_category_id = productCategoryId;
			if (merchantId) payload.merchant_id = merchantId;
		}
		if (ruleType === 'product') {
			payload.product_id = productId;
			if (merchantId) payload.merchant_id = merchantId;
		}

		if (startsAt) payload.starts_at = new Date(startsAt).toISOString();
		if (endsAt) payload.ends_at = new Date(endsAt).toISOString();
		if (mode === 'edit' && hadScheduleOnEdit && !startsAt && !endsAt) {
			payload.clear_schedule = true;
		}

		await onSave(payload);
	}
</script>

<EntityFormLayout
	title={mode === 'create'
		? 'Create Hybrid Commission Rule'
		: `Edit Commission Rule: ${initialRule?.name || ''}`}
	subtitle="Priority order: Individual Product > Category > Store > Zone > Global"
	backHref="/admin/commission-rules"
	backLabel="Back to Commission Rules"
	submitLabel={mode === 'create' ? 'Create Rule' : 'Save Changes'}
	{saving}
	formId="admin-commission-rule-form"
	onsubmit={handleSubmit}
>
	{#snippet main()}
		<!-- 1. Scope & Target -->
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-5">
			<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div class="w-8 h-8 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
					<Target class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Rule Scope &amp; Target</h2>
					<p class="text-[11px] text-slate-500">Product rules override Category rules, which override Store, Zone &amp; Global rules</p>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
				<div class="space-y-1.5 sm:col-span-2">
					<label for="comm-name" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
						Rule Name <span class="text-rose-500">*</span>
					</label>
					<input
						id="comm-name"
						type="text"
						required
						bind:value={name}
						placeholder="e.g. High-Ticket Electronics 2% Cap or Superstore Hot Food 10%"
						class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
					/>
				</div>

				<div class="space-y-1.5 sm:col-span-2">
					<label for="comm-type" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Rule Scope</label>
					<select
						id="comm-type"
						bind:value={ruleType}
						class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm font-semibold text-slate-900 dark:text-white"
					>
						<option value="product">Individual Product (Highest Priority)</option>
						<option value="category">Category (Store-Specific or Global)</option>
						<option value="merchant">Specific Store / Merchant</option>
						<option value="zone">Service Zone</option>
						<option value="global">Global (All Orders)</option>
					</select>
				</div>

				{#if ruleType === 'zone'}
					<div class="space-y-1.5 sm:col-span-2">
						<label for="comm-zone" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Target Zone *</label>
						<select id="comm-zone" bind:value={zoneId} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm">
							<option value="">Select Zone...</option>
							{#each targets.zones as z (z.id)}
								<option value={z.id}>{z.name}</option>
							{/each}
						</select>
					</div>
				{/if}

				{#if ruleType === 'merchant' || ruleType === 'category' || ruleType === 'product'}
					<div class="space-y-1.5 sm:col-span-2">
						<label for="comm-merchant" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
							{ruleType === 'merchant' ? 'Target Store / Merchant *' : 'Restrict to Specific Store (Optional — Hybrid Override)'}
						</label>
						<select id="comm-merchant" bind:value={merchantId} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm">
							<option value="">{ruleType === 'merchant' ? 'Select Merchant...' : 'All Stores (Global Scope)'}</option>
							{#each targets.merchants as m (m.id)}
								<option value={m.id}>{m.name}</option>
							{/each}
						</select>
					</div>
				{/if}

				{#if ruleType === 'category'}
					<div class="space-y-1.5">
						<label for="comm-prod-cat" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Store / Product Category</label>
						<select id="comm-prod-cat" bind:value={productCategoryId} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm">
							<option value="">— None —</option>
							{#each filteredProductCategories as pc (pc.id)}
								<option value={pc.id}>{pc.name}</option>
							{/each}
						</select>
					</div>
					<div class="space-y-1.5">
						<label for="comm-cat" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Global Platform Category</label>
						<select id="comm-cat" bind:value={categoryId} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm">
							<option value="">— None —</option>
							{#each targets.categories as c (c.id)}
								<option value={c.id}>{c.name}</option>
							{/each}
						</select>
					</div>
				{/if}

				{#if ruleType === 'product'}
					<div class="space-y-1.5 sm:col-span-2">
						<label for="comm-product" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Target Product *</label>
						<select id="comm-product" bind:value={productId} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm">
							<option value="">Select Product...</option>
							{#each filteredProducts as p (p.id)}
								<option value={p.id}>{p.name} ({activeCurrency} {(p.price / 100).toFixed(2)})</option>
							{/each}
						</select>
					</div>
				{/if}
			</div>
		</section>

		<!-- 2. Calculation Model -->
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-5">
			<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div class="w-8 h-8 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
					<BadgeDollarSign class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Commission Calculation Model ({activeCurrency})</h2>
					<p class="text-[11px] text-slate-500">Choose Fixed Percentage, Fixed Flat Amount, or Tiered Range Slabs</p>
				</div>
			</div>

			<!-- Calc Type Tabs -->
			<div class="grid grid-cols-3 gap-2">
				{#each [
					{ id: 'percentage', label: 'Fixed %' },
					{ id: 'flat_amount', label: `Fixed Flat (${activeCurrency})` },
					{ id: 'tiered', label: 'Tiered / Range-Based' }
				] as tab}
					<button
						type="button"
						onclick={() => (calcType = tab.id as CalcType)}
						class="h-10 rounded-xl text-xs font-bold border transition-all cursor-pointer {calcType === tab.id
							? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-xs'
							: 'bg-slate-50 text-slate-700 border-slate-200 hover:bg-slate-100'}"
					>
						{tab.label}
					</button>
				{/each}
			</div>

			{#if calcType === 'percentage'}
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
					<div>
						<label for="comm-pct" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Commission Rate (%)</label>
						<input id="comm-pct" type="number" step="0.01" min={0} max={100} bind:value={commissionPct} class="w-full h-10 px-3.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-mono font-bold" />
					</div>
				</div>
			{:else if calcType === 'flat_amount'}
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
					<div>
						<label for="comm-flat" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Flat Commission ({activeCurrency})</label>
						<input id="comm-flat" type="number" step="0.01" min={0} bind:value={flatAmountMajor} class="w-full h-10 px-3.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-mono font-bold" />
					</div>
					<div>
						<span class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Apply Per</span>
						<div class="grid grid-cols-2 gap-2">
							<button type="button" onclick={() => (applyPer = 'order')} class="h-10 rounded-xl text-xs font-bold border cursor-pointer {applyPer === 'order' ? 'bg-emerald-600 text-white border-emerald-600' : 'bg-slate-50 text-slate-700 border-slate-200'}">Per Order</button>
							<button type="button" onclick={() => (applyPer = 'item')} class="h-10 rounded-xl text-xs font-bold border cursor-pointer {applyPer === 'item' ? 'bg-emerald-600 text-white border-emerald-600' : 'bg-slate-50 text-slate-700 border-slate-200'}">Per Item</button>
						</div>
					</div>
				</div>
			{:else}
				<div class="space-y-3">
					<div class="flex items-center justify-between">
						<span class="text-xs font-bold text-slate-600">Range Slabs ({activeCurrency} — Min ≤ Amount &lt; Max; blank Max = ∞)</span>
						<Button type="button" size="sm" variant="outline" onclick={addTier} class="h-8 text-xs gap-1 cursor-pointer">
							<Plus class="w-3.5 h-3.5" /> Add Tier
						</Button>
					</div>
					<div class="space-y-2">
						{#each tiers as tier, idx (idx)}
							<div class="grid grid-cols-12 gap-2 items-center p-2.5 rounded-xl bg-slate-50 border border-slate-200">
								<input type="number" step="0.01" min={0} bind:value={tier.min_major} placeholder="Min" class="col-span-3 h-9 px-2.5 rounded-lg border border-slate-200 bg-white text-xs font-mono" />
								<input type="number" step="0.01" min={0} bind:value={tier.max_major} placeholder="Max (∞)" class="col-span-3 h-9 px-2.5 rounded-lg border border-slate-200 bg-white text-xs font-mono" />
								<select bind:value={tier.rate_type} class="col-span-3 h-9 px-2 rounded-lg border border-slate-200 bg-white text-xs font-semibold">
									<option value="percentage">%</option>
									<option value="flat_amount">Flat ({activeCurrency})</option>
								</select>
								<input type="number" step="0.01" min={0} bind:value={tier.rate_value} placeholder="Rate" class="col-span-2 h-9 px-2 rounded-lg border border-slate-200 bg-white text-xs font-mono font-bold" />
								<button type="button" onclick={() => removeTier(idx)} disabled={tiers.length <= 1} class="col-span-1 h-9 flex items-center justify-center text-rose-500 hover:text-rose-700 disabled:opacity-30 cursor-pointer">
									<Trash2 class="w-4 h-4" />
								</button>
							</div>
						{/each}
					</div>
				</div>
			{/if}

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-2 border-t border-slate-100">
				<div>
					<label for="comm-fee" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Additional Service Fee ({activeCurrency})</label>
					<input id="comm-fee" type="number" step="0.01" min={0} bind:value={serviceFeeAmount} class="w-full h-10 px-3.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-mono" />
				</div>
				<div>
					<label for="comm-min-order" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Min Order Threshold ({activeCurrency})</label>
					<input id="comm-min-order" type="number" step="0.01" min={0} bind:value={minOrderAmount} class="w-full h-10 px-3.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-mono" />
				</div>
			</div>
		</section>
	{/snippet}

	{#snippet sidebar()}
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2 pb-2 border-b border-slate-100">
				<SlidersHorizontal class="w-4 h-4 text-[#5B4DFF]" />
				<h3 class="text-xs font-black uppercase tracking-wider text-slate-700">Priority &amp; Schedule</h3>
			</div>
			<div>
				<label for="comm-priority" class="block text-xs font-bold text-slate-700 mb-1">Priority (Higher wins within same scope)</label>
				<input id="comm-priority" type="number" bind:value={priority} class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-slate-50 text-sm font-mono" />
			</div>
			<div>
				<label for="comm-starts" class="block text-xs font-bold text-slate-700 mb-1"><Calendar class="w-3.5 h-3.5 inline mr-1" />Starts At (Optional)</label>
				<input id="comm-starts" type="datetime-local" bind:value={startsAt} class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-slate-50 text-xs" />
			</div>
			<div>
				<label for="comm-ends" class="block text-xs font-bold text-slate-700 mb-1">Ends At (Optional)</label>
				<input id="comm-ends" type="datetime-local" bind:value={endsAt} class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-slate-50 text-xs" />
			</div>
			<label class="flex items-center justify-between pt-2 border-t border-slate-100 cursor-pointer">
				<span class="text-xs font-bold text-slate-700">Rule Active</span>
				<Switch bind:checked={isActive} />
			</label>
		</section>
	{/snippet}
</EntityFormLayout>
