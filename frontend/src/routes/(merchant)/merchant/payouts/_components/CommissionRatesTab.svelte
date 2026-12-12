<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { merchantStore } from '../../_lib/merchant.svelte';
	import { formatCurrency } from '$lib/utils/formatters';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Percent,
		Calculator,
		MessageSquarePlus,
		RefreshCw,
		Layers,
		Store,
		Tag,
		Package,
		Clock,
		CheckCircle2,
		XCircle,
		Plus,
		Trash2,
		X
	} from 'lucide-svelte';

	interface TierSlab {
		min_amount: number;
		max_amount: number | null;
		rate_type: 'percentage' | 'flat_amount';
		rate_value: number;
	}

	interface MerchantRuleView {
		id: string;
		name: string;
		rule_type: string;
		calc_type: string;
		commission_pct: number;
		flat_amount: number;
		apply_per: string;
		tiers: TierSlab[];
		category_name?: string;
		product_name?: string;
		min_order: number;
		priority: number;
		is_active: boolean;
	}

	interface MerchantCommissionReq {
		id: string;
		scope: 'merchant' | 'category' | 'product';
		category_id?: string | null;
		category_name?: string;
		product_id?: string | null;
		product_name?: string;
		proposed_calc_type: 'percentage' | 'flat_amount' | 'tiered';
		proposed_pct?: number | null;
		proposed_flat_amount: number;
		proposed_apply_per: string;
		proposed_tiers?: TierSlab[];
		reason: string;
		status: 'pending' | 'approved' | 'rejected';
		admin_note?: string | null;
		reviewed_at?: string | null;
		created_at: string;
	}

	interface MyCommissionPayload {
		default_rate_pct: number;
		store_rules: MerchantRuleView[];
		category_rules: MerchantRuleView[];
		product_rules: MerchantRuleView[];
		recent_requests: MerchantCommissionReq[];
	}

	interface PreviewResult {
		total_commission: number;
		effective_rate_pct: number;
		is_hybrid: boolean;
		winning_scope: string;
		winning_rule_name: string;
		lines: Array<{
			name: string;
			line_total: number;
			commission_amount: number;
			scope: string;
			rule_name: string;
			calc_type: string;
		}>;
	}

	interface SimpleOption {
		id: string;
		name: string;
	}

	let loading = $state(true);
	let data = $state<MyCommissionPayload | null>(null);
	let myCategories = $state<SimpleOption[]>([]);
	let myProducts = $state<SimpleOption[]>([]);

	// Earnings estimator state
	let estAmountMajor = $state<number>(50);
	let estimating = $state(false);
	let preview = $state<PreviewResult | null>(null);

	// Negotiation modal state
	let modalOpen = $state(false);
	let submittingReq = $state(false);
	let reqScope = $state<'merchant' | 'category' | 'product'>('merchant');
	let reqCategoryId = $state('');
	let reqProductId = $state('');
	let reqCalcType = $state<'percentage' | 'flat_amount' | 'tiered'>('percentage');
	let reqPct = $state<number>(10);
	let reqFlatMajor = $state<number>(1.5);
	let reqApplyPer = $state<'order' | 'item'>('order');
	let reqTiers = $state<
		Array<{
			min_major: number;
			max_major: number | '';
			rate_type: 'percentage' | 'flat_amount';
			rate_value: number;
		}>
	>([
		{ min_major: 0, max_major: 10, rate_type: 'flat_amount', rate_value: 1 },
		{ min_major: 10, max_major: '', rate_type: 'percentage', rate_value: 10 }
	]);
	let reqReason = $state('');

	const storeCountry = $derived(merchantStore.storeCountry);
	const currencyCode = $derived(merchantStore.currencyCode);
	const fmt = (minor: number) =>
		formatCurrency((Number(minor) || 0) / (storeCountry?.config?.minor_units_per_major ?? 100), storeCountry);

	const allActiveRules = $derived.by(() => {
		if (!data) return [];
		return [
			...(data.product_rules ?? []),
			...(data.category_rules ?? []),
			...(data.store_rules ?? [])
		];
	});

	function formatRuleSummary(rule: MerchantRuleView): string {
		if (rule.calc_type === 'flat_amount') {
			return `${fmt(rule.flat_amount)} / ${rule.apply_per === 'item' ? 'item' : 'order'}`;
		}
		if (rule.calc_type === 'tiered') {
			const n = Array.isArray(rule.tiers) ? rule.tiers.length : 0;
			return `${n} range tier${n === 1 ? '' : 's'}`;
		}
		return `${Number(rule.commission_pct || 0).toFixed(2).replace(/\.00$/, '')}%`;
	}

	function formatReqProposal(req: MerchantCommissionReq): string {
		if (req.proposed_calc_type === 'flat_amount') {
			return `${fmt(req.proposed_flat_amount)} / ${req.proposed_apply_per === 'item' ? 'item' : 'order'}`;
		}
		if (req.proposed_calc_type === 'tiered') {
			const n = Array.isArray(req.proposed_tiers) ? req.proposed_tiers.length : 0;
			return `${n} range tier${n === 1 ? '' : 's'}`;
		}
		return `${req.proposed_pct ?? 0}%`;
	}

	async function loadAll() {
		loading = true;
		try {
			const [commRes, catRes, prodRes] = await Promise.all([
				api.get<MyCommissionPayload>('/restaurants/my/commission'),
				api.get<SimpleOption[]>('/restaurants/my/categories').catch(() => ({ success: false, data: [] })),
				api.get<{ items?: SimpleOption[] } | SimpleOption[]>('/restaurants/my/products?limit=200').catch(() => ({ success: false, data: [] }))
			]);
			if (commRes.success && commRes.data) {
				data = commRes.data;
			}
			if (catRes.success && Array.isArray(catRes.data)) {
				myCategories = catRes.data.map((c) => ({ id: c.id, name: c.name }));
			}
			if (prodRes.success && prodRes.data) {
				const arr = Array.isArray(prodRes.data)
					? prodRes.data
					: Array.isArray((prodRes.data as { items?: SimpleOption[] }).items)
						? (prodRes.data as { items: SimpleOption[] }).items
						: [];
				myProducts = arr.map((p) => ({ id: p.id, name: p.name }));
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to load commission rates');
		} finally {
			loading = false;
		}
	}

	async function runEstimate() {
		const amt = Number(estAmountMajor);
		if (!Number.isFinite(amt) || amt <= 0) {
			toast.error('Enter a valid order amount');
			return;
		}
		estimating = true;
		try {
			const res = await api.post<PreviewResult>('/restaurants/my/commission/preview', {
				order_amount_paisa: Math.round(amt * 100)
			});
			if (res.success && res.data) {
				preview = res.data;
			} else {
				toast.error(res.error || res.message || 'Failed to estimate commission');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to estimate commission');
		} finally {
			estimating = false;
		}
	}

	function addTierRow() {
		const last = reqTiers[reqTiers.length - 1];
		const nextMin = last && last.max_major !== '' ? Number(last.max_major) : (last?.min_major ?? 0) + 10;
		reqTiers = [...reqTiers, { min_major: nextMin, max_major: '', rate_type: 'percentage', rate_value: 10 }];
	}

	function removeTierRow(idx: number) {
		if (reqTiers.length <= 1) return;
		reqTiers = reqTiers.filter((_, i) => i !== idx);
	}

	async function submitNegotiation(e: Event) {
		e.preventDefault();
		if (!reqReason.trim()) {
			toast.error('Please provide a reason for your commission rate request');
			return;
		}
		if (reqScope === 'category' && !reqCategoryId) {
			toast.error('Please select a category');
			return;
		}
		if (reqScope === 'product' && !reqProductId) {
			toast.error('Please select a product');
			return;
		}

		const payload: Record<string, unknown> = {
			scope: reqScope,
			proposed_calc_type: reqCalcType,
			reason: reqReason.trim()
		};
		if (reqScope === 'category') payload.category_id = reqCategoryId;
		if (reqScope === 'product') payload.product_id = reqProductId;

		if (reqCalcType === 'percentage') {
			payload.proposed_pct = Number(reqPct);
		} else if (reqCalcType === 'flat_amount') {
			payload.proposed_flat_amount = Math.round(Number(reqFlatMajor) * 100);
			payload.proposed_apply_per = reqApplyPer;
		} else if (reqCalcType === 'tiered') {
			payload.proposed_tiers = reqTiers.map((row) => ({
				min_amount: Math.round(Number(row.min_major) * 100),
				max_amount: row.max_major === '' ? null : Math.round(Number(row.max_major) * 100),
				rate_type: row.rate_type,
				rate_value:
					row.rate_type === 'flat_amount'
						? Math.round(Number(row.rate_value) * 100)
						: Number(row.rate_value)
			}));
		}

		submittingReq = true;
		try {
			const res = await api.post('/restaurants/my/commission/requests', payload);
			if (res.success) {
				toast.success('Commission negotiation request submitted for admin review');
				modalOpen = false;
				reqReason = '';
				await loadAll();
			} else {
				toast.error(res.error || res.message || 'Failed to submit request');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to submit request');
		} finally {
			submittingReq = false;
		}
	}

	onMount(() => {
		void loadAll();
	});
</script>

<div class="p-5 space-y-6">
	{#if loading}
		<div class="py-12 text-center text-xs text-slate-400">
			<RefreshCw class="w-5 h-5 animate-spin mx-auto mb-2 text-[#5B4DFF]" />
			Loading your commission structure...
		</div>
	{:else}
		<!-- Top Summary & Action Bar -->
		<div class="flex flex-col md:flex-row md:items-center justify-between gap-4 p-4 rounded-2xl bg-gradient-to-r from-[#5B4DFF]/10 via-violet-50/70 to-emerald-50/60 dark:from-[#5B4DFF]/20 dark:via-slate-900 dark:to-emerald-950/30 border border-[#5B4DFF]/20">
			<div class="flex items-start gap-3">
				<div class="w-11 h-11 rounded-2xl bg-[#5B4DFF] text-white flex items-center justify-center shrink-0 shadow-xs">
					<Percent class="w-5 h-5" />
				</div>
				<div>
					<p class="text-[11px] font-bold uppercase tracking-wider text-[#5B4DFF]">
						Store Base Commission Rate (Read-Only)
					</p>
					<div class="flex items-baseline gap-2 mt-0.5">
						<span class="text-2xl font-black font-mono text-slate-900 dark:text-white">
							{data?.default_rate_pct ?? 15}%
						</span>
						<span class="text-xs text-slate-500 dark:text-slate-400">
							Hybrid priority: Product &gt; Category &gt; Store &gt; Zone &gt; Global
						</span>
					</div>
				</div>
			</div>

			<div class="flex items-center gap-2">
				<Button
					type="button"
					variant="outline"
					size="sm"
					onclick={loadAll}
					class="rounded-xl text-xs font-semibold gap-1.5 cursor-pointer"
				>
					<RefreshCw class="w-3.5 h-3.5" />
					Refresh
				</Button>
				<Button
					type="button"
					size="sm"
					onclick={() => (modalOpen = true)}
					class="rounded-xl text-xs font-bold gap-1.5 bg-[#5B4DFF] hover:bg-[#493CE6] text-white cursor-pointer"
				>
					<MessageSquarePlus class="w-3.5 h-3.5" />
					Request Rate Negotiation
				</Button>
			</div>
		</div>

		<!-- Read-Only Earnings Estimator -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 p-4 space-y-3 bg-slate-50/60 dark:bg-slate-950/40">
			<div class="flex items-center gap-2">
				<Calculator class="w-4 h-4 text-[#5B4DFF]" />
				<h3 class="text-xs font-extrabold uppercase tracking-wider text-slate-700 dark:text-slate-200">
					Earnings & Commission Estimator
				</h3>
			</div>
			<div class="flex flex-col sm:flex-row items-stretch sm:items-end gap-3">
				<div class="flex-1 max-w-xs space-y-1">
					<label for="est-amt" class="text-[11px] font-semibold text-slate-500">
						Sample Order Subtotal ({currencyCode})
					</label>
					<Input
						id="est-amt"
						type="number"
						min="1"
						step="0.5"
						bind:value={estAmountMajor}
						class="h-9 rounded-xl bg-white dark:bg-slate-900 text-xs font-mono"
					/>
				</div>
				<Button
					type="button"
					onclick={runEstimate}
					disabled={estimating}
					class="h-9 px-4 rounded-xl bg-slate-900 hover:bg-slate-800 dark:bg-white dark:text-slate-900 text-white text-xs font-bold cursor-pointer"
				>
					{estimating ? 'Calculating...' : 'Estimate Payout'}
				</Button>
			</div>

			{#if preview}
				<div class="grid grid-cols-2 sm:grid-cols-4 gap-3 pt-2">
					<div class="p-3 rounded-xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800">
						<p class="text-[10px] font-bold uppercase text-slate-400">Order Subtotal</p>
						<p class="text-sm font-black font-mono text-slate-900 dark:text-white mt-0.5">
							{fmt(Math.round(estAmountMajor * 100))}
						</p>
					</div>
					<div class="p-3 rounded-xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800">
						<p class="text-[10px] font-bold uppercase text-slate-400">Platform Commission</p>
						<p class="text-sm font-black font-mono text-rose-600 mt-0.5">
							-{fmt(preview.total_commission)}
						</p>
						<p class="text-[10px] text-slate-400">{(preview.effective_rate_pct ?? 0).toFixed(2)}% effective</p>
					</div>
					<div class="p-3 rounded-xl bg-white dark:bg-slate-900 border border-emerald-200 dark:border-emerald-800/60">
						<p class="text-[10px] font-bold uppercase text-emerald-600">Estimated Net Payout</p>
						<p class="text-sm font-black font-mono text-emerald-700 dark:text-emerald-400 mt-0.5">
							{fmt(Math.max(0, Math.round(estAmountMajor * 100) - preview.total_commission))}
						</p>
					</div>
					<div class="p-3 rounded-xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800">
						<p class="text-[10px] font-bold uppercase text-slate-400">Applied Rule</p>
						<p class="text-xs font-bold text-slate-800 dark:text-slate-200 mt-0.5 truncate" title={preview.winning_rule_name}>
							{preview.winning_rule_name || 'Default Rate'}
						</p>
						<p class="text-[10px] text-slate-400 uppercase">{preview.winning_scope}</p>
					</div>
				</div>
			{/if}
		</div>

		<!-- Active Commission Rules Table -->
		<div class="space-y-3">
			<div class="flex items-center justify-between">
				<div class="flex items-center gap-2">
					<Layers class="w-4 h-4 text-[#5B4DFF]" />
					<h3 class="text-xs font-extrabold uppercase tracking-wider text-slate-700 dark:text-slate-200">
						Active Commission Rules ({allActiveRules.length})
					</h3>
				</div>
				<span class="text-[11px] text-slate-400">Managed by Platform Admin</span>
			</div>

			{#if allActiveRules.length === 0}
				<div class="p-6 rounded-2xl border border-dashed border-slate-200 dark:border-slate-800 text-center text-xs text-slate-500">
					Your store uses the standard base commission rate of <strong>{data?.default_rate_pct ?? 15}%</strong>.
				</div>
			{:else}
				<div class="overflow-x-auto rounded-2xl border border-slate-200/80 dark:border-slate-800">
					<table class="w-full text-left border-collapse">
						<thead class="bg-slate-50 dark:bg-slate-800/60 border-b border-slate-200/80 dark:border-slate-800">
							<tr>
								<th class="px-3.5 py-2.5 text-[11px] font-bold text-slate-500">Rule</th>
								<th class="px-3.5 py-2.5 text-[11px] font-bold text-slate-500">Scope</th>
								<th class="px-3.5 py-2.5 text-[11px] font-bold text-slate-500">Target</th>
								<th class="px-3.5 py-2.5 text-[11px] font-bold text-slate-500">Rate / Structure</th>
								<th class="px-3.5 py-2.5 text-[11px] font-bold text-slate-500">Min Order</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-slate-100 dark:divide-slate-800 text-xs">
							{#each allActiveRules as r (r.id)}
								<tr class="hover:bg-slate-50/70 dark:hover:bg-slate-800/30">
									<td class="px-3.5 py-2.5 font-bold text-slate-900 dark:text-white">{r.name}</td>
									<td class="px-3.5 py-2.5">
										<Badge class="text-[10px] font-bold capitalize gap-1 bg-slate-100 text-slate-700 border border-slate-200">
											{#if r.rule_type === 'product'}
												<Package class="w-3 h-3" />
											{:else if r.rule_type === 'category'}
												<Tag class="w-3 h-3" />
											{:else}
												<Store class="w-3 h-3" />
											{/if}
											{r.rule_type}
										</Badge>
									</td>
									<td class="px-3.5 py-2.5 text-slate-600 dark:text-slate-300">
										{r.product_name || r.category_name || 'All Store Orders'}
									</td>
									<td class="px-3.5 py-2.5">
										<span class="font-mono font-black text-[#5B4DFF]">{formatRuleSummary(r)}</span>
										{#if r.calc_type === 'tiered' && r.tiers?.length}
											<div class="mt-1 space-y-0.5 text-[10px] text-slate-500 font-mono">
												{#each r.tiers as slab}
													<div>
														{fmt(slab.min_amount)} – {slab.max_amount == null ? '∞' : fmt(slab.max_amount)}:
														{slab.rate_type === 'flat_amount' ? fmt(slab.rate_value) : `${slab.rate_value}%`}
													</div>
												{/each}
											</div>
										{/if}
									</td>
									<td class="px-3.5 py-2.5 font-mono text-slate-600 dark:text-slate-400">
										{r.min_order > 0 ? fmt(r.min_order) : '—'}
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			{/if}
		</div>

		<!-- Negotiation Request History -->
		<div class="space-y-3">
			<h3 class="text-xs font-extrabold uppercase tracking-wider text-slate-700 dark:text-slate-200">
				Rate Negotiation Requests ({data?.recent_requests?.length ?? 0})
			</h3>
			{#if !data?.recent_requests?.length}
				<div class="p-6 rounded-2xl border border-dashed border-slate-200 dark:border-slate-800 text-center text-xs text-slate-500">
					No commission negotiation requests submitted yet. Click <strong>Request Rate Negotiation</strong> above to propose a custom rate.
				</div>
			{:else}
				<div class="space-y-2.5">
					{#each data.recent_requests as req (req.id)}
						<div class="p-3.5 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
							<div class="space-y-1">
								<div class="flex items-center gap-2 flex-wrap">
									<Badge class="text-[10px] font-bold uppercase bg-indigo-50 text-indigo-700 border border-indigo-200">
										{req.scope}
									</Badge>
									{#if req.product_name || req.category_name}
										<span class="text-xs font-bold text-slate-800 dark:text-slate-200">
											{req.product_name || req.category_name}
										</span>
									{/if}
									<span class="text-xs font-mono font-black text-[#5B4DFF]">
										Proposed: {formatReqProposal(req)}
									</span>
								</div>
								<p class="text-xs text-slate-600 dark:text-slate-300">{req.reason}</p>
								{#if req.admin_note}
									<p class="text-[11px] text-slate-500 bg-slate-50 dark:bg-slate-800/60 px-2.5 py-1.5 rounded-lg">
										<strong>Admin note:</strong> {req.admin_note}
									</p>
								{/if}
							</div>
							<div class="flex items-center gap-2 shrink-0">
								{#if req.status === 'approved'}
									<Badge class="bg-emerald-50 text-emerald-700 border border-emerald-200 text-[10px] font-bold gap-1">
										<CheckCircle2 class="w-3 h-3" /> Approved
									</Badge>
								{:else if req.status === 'rejected'}
									<Badge class="bg-rose-50 text-rose-700 border border-rose-200 text-[10px] font-bold gap-1">
										<XCircle class="w-3 h-3" /> Rejected
									</Badge>
								{:else}
									<Badge class="bg-amber-50 text-amber-700 border border-amber-200 text-[10px] font-bold gap-1">
										<Clock class="w-3 h-3" /> Pending Review
									</Badge>
								{/if}
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</div>
	{/if}
</div>

<!-- Request Rate Negotiation Modal -->
{#if modalOpen}
	<div class="fixed inset-0 z-[100] bg-slate-900/50 backdrop-blur-xs flex items-center justify-center p-4">
		<div class="w-full max-w-lg rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-2xl overflow-hidden max-h-[90vh] flex flex-col">
			<div class="px-5 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between">
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Request Commission Negotiation</h2>
					<p class="text-[11px] text-slate-500">Propose a store, category, or product commission rate for Admin approval.</p>
				</div>
				<button
					type="button"
					onclick={() => (modalOpen = false)}
					class="p-1.5 rounded-xl text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<form onsubmit={submitNegotiation} class="p-5 space-y-4 overflow-y-auto">
				<!-- Scope -->
				<div class="space-y-1.5">
					<span class="text-xs font-bold text-slate-700 dark:text-slate-300 block">Scope</span>
					<div class="grid grid-cols-3 gap-2">
						{#each (['merchant', 'category', 'product'] as const) as sc}
							<button
								type="button"
								onclick={() => (reqScope = sc)}
								class="py-2 px-3 rounded-xl text-xs font-bold capitalize border transition-all cursor-pointer {reqScope === sc
									? 'bg-[#5B4DFF] text-white border-[#5B4DFF]'
									: 'bg-slate-50 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700'}"
							>
								{sc === 'merchant' ? 'Whole Store' : sc}
							</button>
						{/each}
					</div>
				</div>

				{#if reqScope === 'category'}
					<div class="space-y-1">
						<label for="neg-cat" class="text-xs font-bold text-slate-700 dark:text-slate-300">Select Category</label>
						<select
							id="neg-cat"
							bind:value={reqCategoryId}
							class="w-full h-9 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 text-xs"
						>
							<option value="">-- Choose category --</option>
							{#each myCategories as c (c.id)}
								<option value={c.id}>{c.name}</option>
							{/each}
						</select>
					</div>
				{:else if reqScope === 'product'}
					<div class="space-y-1">
						<label for="neg-prod" class="text-xs font-bold text-slate-700 dark:text-slate-300">Select Product</label>
						<select
							id="neg-prod"
							bind:value={reqProductId}
							class="w-full h-9 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 text-xs"
						>
							<option value="">-- Choose product --</option>
							{#each myProducts as p (p.id)}
								<option value={p.id}>{p.name}</option>
							{/each}
						</select>
					</div>
				{/if}

				<!-- Calc Type -->
				<div class="space-y-1.5">
					<span class="text-xs font-bold text-slate-700 dark:text-slate-300 block">Proposed Model</span>
					<div class="grid grid-cols-3 gap-2">
						{#each [
							{ id: 'percentage', label: 'Fixed %' },
							{ id: 'flat_amount', label: 'Flat Fee' },
							{ id: 'tiered', label: 'Tiered Range' }
						] as opt}
							<button
								type="button"
								onclick={() => (reqCalcType = opt.id as 'percentage' | 'flat_amount' | 'tiered')}
								class="py-2 px-3 rounded-xl text-xs font-bold border transition-all cursor-pointer {reqCalcType === opt.id
									? 'bg-[#5B4DFF] text-white border-[#5B4DFF]'
									: 'bg-slate-50 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700'}"
							>
								{opt.label}
							</button>
						{/each}
					</div>
				</div>

				{#if reqCalcType === 'percentage'}
					<div class="space-y-1">
						<label for="neg-pct" class="text-xs font-bold text-slate-700 dark:text-slate-300">Proposed Percentage (%)</label>
						<Input id="neg-pct" type="number" min="0" max="100" step="0.25" bind:value={reqPct} class="h-9 rounded-xl text-xs font-mono" />
					</div>
				{:else if reqCalcType === 'flat_amount'}
					<div class="grid grid-cols-2 gap-3">
						<div class="space-y-1">
							<label for="neg-flat" class="text-xs font-bold text-slate-700 dark:text-slate-300">
								Flat Fee ({currencyCode})
							</label>
							<Input id="neg-flat" type="number" min="0" step="0.1" bind:value={reqFlatMajor} class="h-9 rounded-xl text-xs font-mono" />
						</div>
						<div class="space-y-1">
							<label for="neg-per" class="text-xs font-bold text-slate-700 dark:text-slate-300">Apply Per</label>
							<select
								id="neg-per"
								bind:value={reqApplyPer}
								class="w-full h-9 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 text-xs"
							>
								<option value="order">Per Order</option>
								<option value="item">Per Item</option>
							</select>
						</div>
					</div>
				{:else}
					<div class="space-y-2">
						<div class="flex items-center justify-between">
							<span class="text-xs font-bold text-slate-700 dark:text-slate-300">
								Order Range Tiers ({currencyCode})
							</span>
							<Button type="button" variant="outline" size="sm" onclick={addTierRow} class="h-7 px-2.5 text-[11px] rounded-lg gap-1 cursor-pointer">
								<Plus class="w-3 h-3" /> Add Tier
							</Button>
						</div>
						{#each reqTiers as row, idx (idx)}
							<div class="grid grid-cols-12 gap-1.5 items-center">
								<Input type="number" min="0" step="0.5" bind:value={row.min_major} placeholder="Min" class="col-span-3 h-8 text-xs font-mono rounded-lg" />
								<Input type="number" min="0" step="0.5" bind:value={row.max_major} placeholder="∞" class="col-span-3 h-8 text-xs font-mono rounded-lg" />
								<select bind:value={row.rate_type} class="col-span-3 h-8 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-1.5 text-[11px]">
									<option value="percentage">%</option>
									<option value="flat_amount">{currencyCode}</option>
								</select>
								<Input type="number" min="0" step="0.1" bind:value={row.rate_value} class="col-span-2 h-8 text-xs font-mono rounded-lg" />
								<button
									type="button"
									onclick={() => removeTierRow(idx)}
									disabled={reqTiers.length <= 1}
									class="col-span-1 h-8 flex items-center justify-center text-rose-500 hover:bg-rose-50 rounded-lg disabled:opacity-30 cursor-pointer"
								>
									<Trash2 class="w-3.5 h-3.5" />
								</button>
							</div>
						{/each}
					</div>
				{/if}

				<!-- Justification -->
				<div class="space-y-1">
					<label for="neg-reason" class="text-xs font-bold text-slate-700 dark:text-slate-300">
						Justification / Business Case *
					</label>
					<textarea
						id="neg-reason"
						rows="3"
						bind:value={reqReason}
						placeholder="Explain your order volume, category margin, or promotional partnership..."
						class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 p-3 text-xs focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
					></textarea>
				</div>

				<div class="flex items-center justify-end gap-2 pt-2">
					<Button type="button" variant="outline" onclick={() => (modalOpen = false)} class="rounded-xl text-xs cursor-pointer">
						Cancel
					</Button>
					<Button
						type="submit"
						disabled={submittingReq}
						class="rounded-xl text-xs font-bold bg-[#5B4DFF] hover:bg-[#493CE6] text-white cursor-pointer"
					>
						{submittingReq ? 'Submitting...' : 'Submit Request'}
					</Button>
				</div>
			</form>
		</div>
	</div>
{/if}
