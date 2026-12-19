<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { mediaUrl } from '$lib/utils/media-url';
	import FilterDropdown, { type FilterOption } from '$lib/components/admin/FilterDropdown.svelte';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { RefreshCw, Calculator, ChevronDown, ChevronUp, Plus, Trash2, Store, MapPin, Tag, Package, CircleAlert } from 'lucide-svelte';
	import {
		categoryDisplayName,
		cleanRuleText,
		formatBusinessTypeBadge,
		formatPaisa,
		ruleTypeBadgeClass,
		ruleTypeLabel
	} from '../helpers';
	import type { RuleTargets } from '../types';
	import type { SimulationBasketItem, SimulationState } from '../_lib/simulation';
	import * as Alert from '$lib/components/ui/alert/index.js';
	import { Spinner } from '$lib/components/ui/spinner/index.js';

	let {
		targets,
		simulatorOpen = $bindable(),
		simAmountBDT = $bindable(),
		simMerchantId = $bindable(),
		simZoneId = $bindable(),
		simCategoryId = $bindable(),
		simItems = $bindable<SimulationBasketItem[]>([]),
		simState,
		runSimulation
	}: {
		targets: RuleTargets;
		simulatorOpen: boolean;
		simAmountBDT: number;
		simMerchantId: string;
		simZoneId: string;
		simCategoryId: string;
		simItems?: SimulationBasketItem[];
		simState: SimulationState;
		runSimulation: () => void | Promise<void>;
	} = $props();

	const simulating = $derived(simState.status === 'loading');
	const simResult = $derived(simState.status === 'success' ? simState.result : null);

	const selectedMerchant = $derived(
		simMerchantId ? targets.merchants.find((m) => m.id === simMerchantId) ?? null : null
	);
	const selectedZone = $derived(
		simZoneId ? targets.zones.find((z) => z.id === simZoneId) ?? null : null
	);
	const activeCurrency = $derived(
		selectedMerchant?.currency || selectedZone?.currency || country.current?.currency_code || 'BDT'
	);
	const storeProducts = $derived(
		simMerchantId ? (targets.products ?? []).filter((p) => p.merchant_id === simMerchantId) : targets.products ?? []
	);
	const storeCategories = $derived(
		simMerchantId
			? (targets.product_categories ?? []).filter((c) => c.merchant_id === simMerchantId)
			: targets.product_categories ?? []
	);

	const merchantOptions = $derived<FilterOption[]>(
		targets.merchants.map((m) => ({
			value: m.id,
			label: m.name,
			imageUrl: m.logo_url ? mediaUrl(m.logo_url) : null,
			badge: formatBusinessTypeBadge(m.business_type),
			sublabel: [
				m.zone_name || 'All Zones',
				m.currency || '',
				typeof m.commission_rate === 'number' ? `${m.commission_rate}% base` : ''
			]
				.filter(Boolean)
				.join(' · ')
		}))
	);

	const zoneOptions = $derived<FilterOption[]>(
		targets.zones.map((z) => ({
			value: z.id,
			label: z.name,
			sublabel: z.city_name || undefined,
			badge: z.currency || undefined,
			dotColor: 'emerald'
		}))
	);

	const categoryOptions = $derived<FilterOption[]>(
		targets.categories.map((c) => ({
			value: c.id,
			label: categoryDisplayName(c),
			imageUrl: c.icon_url ? mediaUrl(c.icon_url) : null,
			badge: formatBusinessTypeBadge(c.vertical_slug)
		}))
	);

	const basketProductOptions = $derived<FilterOption[]>(
		storeProducts.map((p) => ({
			value: p.id,
			label: p.name,
			imageUrl: p.image_url ? mediaUrl(p.image_url) : null,
			sublabel: p.merchant_name || undefined,
			badge: formatPaisa(p.price, p.currency)
		}))
	);

	const basketCategoryOptions = $derived<FilterOption[]>(
		storeCategories.map((c) => ({
			value: c.id,
			label: c.name,
			imageUrl: c.icon_url ? mediaUrl(c.icon_url) : null,
			sublabel: c.merchant_name || undefined
		}))
	);

	function addBasketItem() {
		simItems = [
			...simItems,
			{ name: `Item ${simItems.length + 1}`, product_id: '', product_category_id: '', quantity: 1, unit_price_major: 25 }
		];
	}

	function removeBasketItem(idx: number) {
		simItems = simItems.filter((_, i) => i !== idx);
	}
</script>

<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden">
	<button
		type="button"
		onclick={() => (simulatorOpen = !simulatorOpen)}
		class="w-full px-5 py-4 flex items-center justify-between text-left hover:bg-slate-50/70 transition-colors cursor-pointer"
	>
		<div class="flex items-center gap-3">
			<div class="w-9 h-9 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center shrink-0">
				<Calculator class="w-4 h-4" />
			</div>
			<div>
				<h2 class="text-sm font-extrabold text-slate-900">Hybrid Commission Rate Simulator ({activeCurrency})</h2>
				<p class="text-xs text-slate-500">Test single orders or mixed multi-item baskets across Product &gt; Category &gt; Store &gt; Zone &gt; Global rules</p>
			</div>
		</div>
		{#if simulatorOpen}
			<ChevronUp class="w-4 h-4 text-slate-400" />
		{:else}
			<ChevronDown class="w-4 h-4 text-slate-400" />
		{/if}
	</button>

	{#if simulatorOpen}
		<div class="px-5 pb-5 pt-2 border-t border-slate-100 space-y-4">
			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-3 items-end">
				<div>
					<label for="sim-amount" class="block text-[11px] font-bold text-slate-600 mb-1">
						Order Amount ({activeCurrency})
					</label>
					<input
						id="sim-amount"
						type="number"
						min={1}
						step="0.5"
						bind:value={simAmountBDT}
						disabled={simItems.length > 0}
						class="w-full h-9 px-3 rounded-xl border border-slate-200 text-xs font-mono font-bold text-slate-900 disabled:bg-slate-100"
					/>
				</div>

				<div>
					<span class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1">
						Store / Merchant
					</span>
					<FilterDropdown
						value={simMerchantId || 'ALL'}
						options={merchantOptions}
						allLabel="All Stores"
						allCount={targets.merchants.length}
						placeholder="Search store or merchant..."
						icon={Store}
						widthClass="w-full"
						menuWidthClass="w-80"
						onchange={(v) => {
							simMerchantId = v === 'ALL' ? '' : v;
						}}
					/>
				</div>

				<div>
					<span class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1">
						Service Zone
					</span>
					<FilterDropdown
						value={simZoneId || 'ALL'}
						options={zoneOptions}
						allLabel="All Zones"
						allCount={targets.zones.length}
						placeholder="Search delivery zone..."
						icon={MapPin}
						widthClass="w-full"
						menuWidthClass="w-72"
						onchange={(v) => {
							simZoneId = v === 'ALL' ? '' : v;
						}}
					/>
				</div>

				<div>
					<span class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1">
						Platform Category
					</span>
					<FilterDropdown
						value={simCategoryId || 'ALL'}
						options={categoryOptions}
						allLabel="All Categories"
						allCount={targets.categories.length}
						placeholder="Search category..."
						icon={Tag}
						widthClass="w-full"
						menuWidthClass="w-72"
						onchange={(v) => {
							simCategoryId = v === 'ALL' ? '' : v;
						}}
					/>
				</div>

				<div class="flex gap-1.5">
					<Button
						type="button"
						variant="outline"
						class="h-9 px-2.5 rounded-xl text-xs font-bold cursor-pointer"
						onclick={addBasketItem}
						title="Add hybrid basket item"
					>
						<Plus class="w-3.5 h-3.5" />
					</Button>
					<Button
						class="flex-1 h-9 rounded-xl text-xs font-bold bg-[#5B4DFF] hover:bg-[#493CE6] text-white cursor-pointer"
						onclick={runSimulation}
						disabled={simulating}
					>
						{#if simulating}
							<RefreshCw class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						{:else}
							<Calculator class="w-3.5 h-3.5 mr-1.5" />
						{/if}
						{t('comm_sim_btn')}
					</Button>
				</div>
			</div>

			{#if simItems.length > 0}
				<div class="p-3 rounded-xl bg-slate-50 border border-slate-200/80 space-y-2">
					<div class="flex items-center justify-between">
						<span class="text-[11px] font-extrabold text-slate-700 uppercase">Hybrid Basket Items ({simItems.length})</span>
						<button type="button" onclick={() => (simItems = [])} class="text-[11px] font-bold text-rose-500 hover:underline cursor-pointer">
							Clear basket
						</button>
					</div>
					{#each simItems as item, idx (idx)}
						<div class="grid grid-cols-12 gap-2 items-center">
							<div class="col-span-12 sm:col-span-4">
								<FilterDropdown
									value={item.product_id || 'ALL'}
									options={basketProductOptions}
									allLabel="Any Product"
									placeholder="Search product..."
									icon={Package}
									widthClass="w-full"
									menuWidthClass="w-80"
									onchange={(v) => {
										const pid = v === 'ALL' ? '' : v;
										item.product_id = pid;
										if (pid) {
											const prod = storeProducts.find((p) => p.id === pid);
											if (prod) {
												item.name = prod.name;
												if (prod.price > 0) item.unit_price_major = Number((prod.price / 100).toFixed(2));
											}
										}
									}}
								/>
							</div>
							<div class="col-span-12 sm:col-span-3">
								<FilterDropdown
									value={item.product_category_id || 'ALL'}
									options={basketCategoryOptions}
									allLabel="Any Store Category"
									placeholder="Search menu category..."
									icon={Tag}
									widthClass="w-full"
									menuWidthClass="w-72"
									onchange={(v) => {
										item.product_category_id = v === 'ALL' ? '' : v;
									}}
								/>
							</div>
							<input type="number" min={1} bind:value={item.quantity} placeholder="Qty" class="col-span-5 sm:col-span-2 h-9 px-2.5 rounded-xl border border-slate-200 bg-white text-xs font-mono" />
							<input type="number" step="0.01" min={0} bind:value={item.unit_price_major} placeholder={activeCurrency} class="col-span-5 sm:col-span-2 h-9 px-2.5 rounded-xl border border-slate-200 bg-white text-xs font-mono font-bold" />
							<button type="button" onclick={() => removeBasketItem(idx)} class="col-span-2 sm:col-span-1 h-9 flex items-center justify-center rounded-xl text-rose-500 hover:bg-rose-50 cursor-pointer" aria-label="Remove item">
								<Trash2 class="w-3.5 h-3.5" />
							</button>
						</div>
					{/each}
				</div>
			{/if}

			<div aria-live="polite" aria-busy={simulating}>
				{#if simState.status === 'loading'}
					<div class="flex items-center gap-2 p-4 rounded-xl border border-slate-200/80 bg-slate-50 text-xs font-semibold text-slate-600">
						<Spinner aria-hidden="true" />
						{t('comm_sim_calculating')}
					</div>
				{:else if simState.status === 'outdated'}
					<Alert.Root>
						<RefreshCw />
						<Alert.Description>{t('comm_sim_outdated')}</Alert.Description>
					</Alert.Root>
				{:else if simState.status === 'error'}
					<Alert.Root variant="destructive">
						<CircleAlert />
						<Alert.Title>{t('simulation_failed')}</Alert.Title>
						{#if simState.error !== t('simulation_failed')}
							<Alert.Description>{simState.error}</Alert.Description>
						{/if}
					</Alert.Root>
				{:else if simResult}
				<div class="p-4 rounded-xl bg-gradient-to-r from-[#5B4DFF]/5 via-violet-50/50 to-emerald-50/40 border border-[#5B4DFF]/20 space-y-3">
					<div class="grid grid-cols-2 lg:grid-cols-5 gap-3">
						<div class="col-span-2 lg:col-span-1">
							<div class="text-[10px] font-bold text-slate-400 uppercase">{t('comm_sim_matched')}</div>
							<div class="text-xs font-extrabold text-[#5B4DFF] mt-1 truncate">
								{cleanRuleText(simResult.winning_rule_name || simResult.matched_rule?.name || t('comm_sim_fallback'))}
							</div>
							<Badge class="{ruleTypeBadgeClass(simResult.winning_scope || simResult.matched_rule?.rule_type || 'global')} border text-[10px] mt-1">
								{ruleTypeLabel(simResult.winning_scope || simResult.matched_rule?.rule_type || 'global')}
							</Badge>
						</div>

						<div>
							<div class="text-[10px] font-bold text-slate-400 uppercase">Order Base</div>
							<div class="text-sm font-black font-mono text-slate-900 mt-1">{formatPaisa(simResult.order_amount_paisa, activeCurrency)}</div>
						</div>
						<div>
							<div class="text-[10px] font-bold text-slate-400 uppercase">Effective Rate</div>
							<div class="text-sm font-black font-mono text-[#5B4DFF] mt-1">{Number(simResult.commission_pct || 0).toFixed(2)}%</div>
						</div>
						<div>
							<div class="text-[10px] font-bold text-slate-400 uppercase">Platform Commission</div>
							<div class="text-sm font-black font-mono text-rose-600 mt-1">{formatPaisa(simResult.commission_amount_paisa, activeCurrency)}</div>
						</div>
						<div>
							<div class="text-[10px] font-bold text-slate-400 uppercase">Net to Merchant</div>
							<div class="text-sm font-black font-mono text-emerald-700 mt-1">{formatPaisa(simResult.net_to_merchant_paisa, activeCurrency)}</div>
						</div>
					</div>

					{#if Array.isArray(simResult.lines) && simResult.lines.length > 0}
						<div class="pt-2 border-t border-slate-200/70 overflow-x-auto">
							<table class="w-full text-xs">
								<thead>
									<tr class="text-[10px] text-slate-500 uppercase text-left">
										<th class="py-1 pr-3">Item</th>
										<th class="py-1 pr-3">Winning Rule</th>
										<th class="py-1 pr-3">Scope</th>
										<th class="py-1 pr-3">Calc</th>
										<th class="py-1 text-right">Line Total</th>
										<th class="py-1 text-right">Commission</th>
									</tr>
								</thead>
								<tbody class="divide-y divide-slate-200/50">
									{#each simResult.lines as line}
										<tr>
											<td class="py-1.5 pr-3 font-semibold text-slate-800">{line.name || 'Order'} × {line.quantity}</td>
											<td class="py-1.5 pr-3 text-slate-700">{cleanRuleText(line.rule_name)}</td>
											<td class="py-1.5 pr-3">
												<Badge class="{ruleTypeBadgeClass(line.scope)} border text-[10px]">{ruleTypeLabel(line.scope)}</Badge>
											</td>
											<td class="py-1.5 pr-3 font-mono text-[11px] text-slate-600">{line.rate_label}</td>
											<td class="py-1.5 text-right font-mono">{formatPaisa(line.line_total, activeCurrency)}</td>
											<td class="py-1.5 text-right font-mono font-bold text-rose-600">{formatPaisa(line.commission_amount, activeCurrency)}</td>
										</tr>
									{/each}
								</tbody>
							</table>
						</div>
					{/if}
				</div>
				{/if}
			</div>
		</div>
	{/if}
</div>
