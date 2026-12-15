<script lang="ts">
	import type { CommissionRule, MerchantCommissionRequest, RuleTargets, SimulationResult } from './types';
	import RulesKpiCards from './_components/RulesKpiCards.svelte';
	import CommissionSimulator from './_components/CommissionSimulator.svelte';
	import RulesTable from './_components/RulesTable.svelte';
	import CommissionRequestsPanel from './_components/CommissionRequestsPanel.svelte';
	import DeleteRuleDialog from './_components/DeleteRuleDialog.svelte';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { t, i18n } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { Plus, BadgeDollarSign, RefreshCw, MessageSquare } from 'lucide-svelte';

	interface SimBasketItem {
		name: string;
		product_id: string;
		product_category_id: string;
		quantity: number;
		unit_price_major: number;
	}

	let activeView = $state<'rules' | 'requests'>('rules');
	let rules = $state<CommissionRule[]>([]);
	let commissionRequests = $state<MerchantCommissionRequest[]>([]);
	let targets = $state<RuleTargets>({ zones: [], merchants: [], categories: [], products: [], product_categories: [] });
	let loading = $state(true);
	let togglingId = $state<string | null>(null);

	// Filter & search state
	let typeFilter = $state<'all' | 'global' | 'zone' | 'merchant' | 'category' | 'product'>('all');
	let searchQuery = $state('');
	let merchantIdFilter = $state('');

	// Simulator state
	let simulatorOpen = $state(true);
	let simAmountBDT = $state<number>(500);
	let simMerchantId = $state('');
	let simZoneId = $state('');
	let simCategoryId = $state('');
	let simItems = $state<SimBasketItem[]>([]);
	let simulating = $state(false);
	let simResult = $state<SimulationResult | null>(null);

	// Delete modal state
	let deleteModalOpen = $state(false);
	let deleteTarget = $state<CommissionRule | null>(null);
	let deleting = $state(false);

	async function loadAll() {
		loading = true;
		try {
			const [rulesRes, targetsRes, requestsRes] = await Promise.all([
				api.get<CommissionRule[]>('/admin/commission-rules'),
				api.get<RuleTargets>('/admin/commission-rules/targets').catch(() => ({
					success: false,
					message: '',
					data: undefined
				})),
				api.get<MerchantCommissionRequest[]>('/admin/commission-requests').catch(() => ({
					success: false,
					message: '',
					data: undefined
				}))
			]);

			if (rulesRes.success && Array.isArray(rulesRes.data)) {
				rules = rulesRes.data;
			} else if (!rulesRes.success) {
				toast.error(
					rulesRes.error ||
						rulesRes.message ||
						(t('failed_to_load_commission_rules'))
				);
			}

			if (targetsRes.success && targetsRes.data) {
				targets = {
					zones: targetsRes.data.zones ?? [],
					merchants: targetsRes.data.merchants ?? [],
					categories: targetsRes.data.categories ?? [],
					products: targetsRes.data.products ?? [],
					product_categories: targetsRes.data.product_categories ?? []
				};
			}

			if (requestsRes.success && Array.isArray(requestsRes.data)) {
				commissionRequests = requestsRes.data;
			}
		} catch (err: unknown) {
			const msg =
				err instanceof Error
					? err.message
					: t('failed_to_load_commission_rules');
			toast.error(msg);
		} finally {
			loading = false;
		}
	}

	function resolveTargetLabel(rule: CommissionRule): string {
		if (rule.rule_type === 'country') {
			if (rule.country_name) return rule.country_code ? `${rule.country_name} (${rule.country_code})` : rule.country_name;
			const cn = (targets.countries ?? []).find((item) => item.id === rule.country_id);
			return cn ? `${cn.name} (${cn.code})` : rule.country_id?.slice(0, 8) || '—';
		}
		if (rule.rule_type === 'city') {
			return rule.city_name || '—';
		}
		if (rule.rule_type === 'zone') {
			if (rule.zone_name) return rule.zone_name;
			const z = targets.zones.find((item) => item.id === rule.zone_id);
			return z?.name || rule.zone_id?.slice(0, 8) || '—';
		}
		if (rule.rule_type === 'merchant') {
			if (rule.merchant_name) return rule.merchant_name;
			const m = targets.merchants.find((item) => item.id === rule.merchant_id);
			return m?.name || rule.merchant_id?.slice(0, 8) || '—';
		}
		if (rule.rule_type === 'product') {
			const p = (targets.products ?? []).find((item) => item.id === rule.product_id);
			const pName = rule.product_name || p?.name || rule.product_id?.slice(0, 8) || '—';
			if (rule.merchant_name) return `${rule.merchant_name} → ${pName}`;
			return pName;
		}
		if (rule.rule_type === 'category') {
			const pc = (targets.product_categories ?? []).find((item) => item.id === rule.product_category_id);
			const c = targets.categories.find((item) => item.id === rule.category_id);
			const catName =
				rule.product_category_name ||
				pc?.name ||
				(c ? (i18n.isBangla ? c.name_bn || c.name : c.name) : '') ||
				rule.category_name ||
				rule.category_id?.slice(0, 8) ||
				'—';
			if (rule.merchant_name) return `${rule.merchant_name} → ${catName}`;
			return catName;
		}
		return t('admin_tab_all');
	}


	async function toggleActive(rule: CommissionRule) {
		togglingId = rule.id;
		try {
			const res = await api.put(`/admin/commission-rules/${rule.id}`, {
				is_active: !rule.is_active
			});
			if (res.success) {
				toast.success(
					rule.is_active
						? t('rule_deactivated')
						: t('rule_activated')
				);
				await loadAll();
			} else {
				toast.error(
					res.error ||
						res.message ||
						(t('failed_to_toggle_status'))
				);
			}
		} catch (err: unknown) {
			const msg =
				err instanceof Error
					? err.message
					: t('failed_to_toggle_status');
			toast.error(msg);
		} finally {
			togglingId = null;
		}
	}

	function confirmDelete(rule: CommissionRule) {
		deleteTarget = rule;
		deleteModalOpen = true;
	}

	async function executeDelete() {
		if (!deleteTarget) return;
		deleting = true;
		try {
			const res = await api.delete(`/admin/commission-rules/${deleteTarget.id}`);
			if (res.success) {
				toast.success(
					t('commission_rule_deleted')
				);
				deleteModalOpen = false;
				deleteTarget = null;
				await loadAll();
			} else {
				toast.error(
					res.error ||
						res.message ||
						(t('failed_to_delete_rule'))
				);
			}
		} catch (err: unknown) {
			const msg =
				err instanceof Error
					? err.message
					: t('failed_to_delete_rule');
			toast.error(msg);
		} finally {
			deleting = false;
		}
	}

	async function runSimulation() {
		const validItems = simItems.filter((it) => it.quantity > 0 && it.unit_price_major > 0);
		const amt =
			validItems.length > 0
				? validItems.reduce((sum, it) => sum + it.quantity * it.unit_price_major, 0)
				: Number(simAmountBDT);
		if (!Number.isFinite(amt) || amt <= 0) {
			toast.error(
				t('enter_a_valid_order_amount')
			);
			return;
		}
		simulating = true;
		try {
			const payload: Record<string, unknown> = {
				order_amount_paisa: Math.round(amt * 100)
			};
			if (simMerchantId) payload.merchant_id = simMerchantId;
			if (simZoneId) payload.zone_id = simZoneId;
			if (simCategoryId) payload.category_id = simCategoryId;
			if (validItems.length > 0) {
				payload.items = validItems.map((it) => ({
					name: it.name || 'Item',
					product_id: it.product_id || undefined,
					product_category_id: it.product_category_id || undefined,
					quantity: Math.max(1, Math.round(it.quantity)),
					unit_price: Math.round(it.unit_price_major * 100)
				}));
			}

			const res = await api.post<SimulationResult>('/admin/commission-rules/simulate', payload);
			if (res.success && res.data) {
				simResult = res.data;
			} else {
				toast.error(
					res.error ||
						res.message ||
						(t('simulation_failed'))
				);
			}
		} catch (err: unknown) {
			const msg =
				err instanceof Error
					? err.message
					: t('simulation_failed');
			toast.error(msg);
		} finally {
			simulating = false;
		}
	}

	// Derived KPIs & filtering
	let activeCount = $derived(rules.filter((r) => r.is_active).length);
	let scopedCount = $derived(rules.filter((r) => r.rule_type !== 'global').length);
	let avgCommissionPct = $derived.by(() => {
		const active = rules.filter((r) => r.is_active);
		const pool = active.length > 0 ? active : rules;
		if (pool.length === 0) return 0;
		return pool.reduce((sum, r) => sum + Number(r.commission_pct || 0), 0) / pool.length;
	});

	let typeTabs = $derived([
		{ key: 'all' as const, label: t('comm_type_all'), count: rules.length },
		{
			key: 'global' as const,
			label: t('comm_type_global'),
			count: rules.filter((r) => r.rule_type === 'global').length
		},
		{
			key: 'country' as const,
			label: 'Country',
			count: rules.filter((r) => r.rule_type === 'country').length
		},
		{
			key: 'city' as const,
			label: 'City',
			count: rules.filter((r) => r.rule_type === 'city').length
		},
		{
			key: 'zone' as const,
			label: t('comm_type_zone'),
			count: rules.filter((r) => r.rule_type === 'zone').length
		},
		{
			key: 'merchant' as const,
			label: t('comm_type_merchant'),
			count: rules.filter((r) => r.rule_type === 'merchant').length
		},
		{
			key: 'category' as const,
			label: t('comm_type_category'),
			count: rules.filter((r) => r.rule_type === 'category').length
		},
		{
			key: 'product' as const,
			label: 'Product',
			count: rules.filter((r) => r.rule_type === 'product').length
		}
	]);

	let pendingRequestsCount = $derived(
		commissionRequests.filter((r) => r.status === 'pending').length
	);

	let filteredRules = $derived.by(() => {
		let list = [...rules];
		if (merchantIdFilter) {
			list = list.filter((r) => r.merchant_id === merchantIdFilter);
		}
		if (typeFilter !== 'all') {
			list = list.filter((r) => r.rule_type === typeFilter);
		}
		if (searchQuery.trim()) {
			const q = searchQuery.trim().toLowerCase();
			list = list.filter(
				(r) =>
					r.name.toLowerCase().includes(q) ||
					r.rule_type.toLowerCase().includes(q) ||
					resolveTargetLabel(r).toLowerCase().includes(q)
			);
		}
		return list;
	});

	const filteredMerchantName = $derived.by(() => {
		if (!merchantIdFilter) return '';
		const found = targets.merchants.find((m) => m.id === merchantIdFilter);
		return found?.name || merchantIdFilter.slice(0, 8);
	});

	onMount(() => {
		const mid = page.url.searchParams.get('merchant_id')?.trim() || '';
		if (mid) {
			merchantIdFilter = mid;
			simMerchantId = mid;
		}
		void loadAll();
	});
</script>

<svelte:head>
	<title>{t('comm_page_title')} | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div class="flex items-start gap-3">
			<div
				class="w-11 h-11 rounded-2xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center shrink-0"
			>
				<BadgeDollarSign class="w-5 h-5" />
			</div>
			<div>
				<h1 class="text-xl font-extrabold text-slate-900 tracking-tight">
					{t('comm_heading')}
				</h1>
				<p class="text-xs sm:text-sm text-slate-500 mt-0.5">{t('comm_subtitle')}</p>
				{#if merchantIdFilter}
					<div class="mt-2 inline-flex items-center gap-2 px-2.5 py-1 rounded-lg bg-indigo-50 border border-indigo-200 text-xs font-bold text-[#5B4DFF]">
						<span>Filtered by store:</span>
						<a href="/admin/stores/{merchantIdFilter}" class="underline">{filteredMerchantName}</a>
						<button
							type="button"
							onclick={() => (merchantIdFilter = '')}
							class="ml-1 text-indigo-400 hover:text-indigo-700 cursor-pointer"
							aria-label="Clear store filter"
						>
							×
						</button>
					</div>
				{/if}
			</div>
		</div>
		<div class="flex items-center gap-2 self-start sm:self-auto">
			<Button
				variant="outline"
				class="rounded-xl border-slate-200 h-9 px-3.5 text-xs font-semibold gap-1.5 cursor-pointer"
				onclick={loadAll}
				disabled={loading}
			>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
				{t('refresh')}
			</Button>
			<a href="/admin/commission-rules/new">
				<Button
					class="rounded-xl h-9 px-4 text-xs font-bold gap-1.5 bg-[#5B4DFF] hover:bg-[#493CE6] text-white shadow-xs cursor-pointer"
				>
					<Plus class="w-4 h-4" />
					{t('comm_new_rule')}
				</Button>
			</a>
		</div>
	</div>

	<!-- Top View Switcher: Rules vs Merchant Requests -->
	<div class="flex items-center gap-2 border-b border-slate-200/80 pb-3">
		<button
			type="button"
			onclick={() => (activeView = 'rules')}
			class="px-4 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer inline-flex items-center gap-2 {activeView === 'rules'
				? 'bg-[#5B4DFF] text-white shadow-xs'
				: 'bg-white border border-slate-200 text-slate-600 hover:bg-slate-50'}"
		>
			<BadgeDollarSign class="w-3.5 h-3.5" />
			Commission Rules
			<span class="px-1.5 py-0.5 rounded-md text-[10px] font-mono {activeView === 'rules' ? 'bg-white/20 text-white' : 'bg-slate-100 text-slate-600'}">
				{rules.length}
			</span>
		</button>
		<button
			type="button"
			onclick={() => (activeView = 'requests')}
			class="px-4 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer inline-flex items-center gap-2 {activeView === 'requests'
				? 'bg-[#5B4DFF] text-white shadow-xs'
				: 'bg-white border border-slate-200 text-slate-600 hover:bg-slate-50'}"
		>
			<MessageSquare class="w-3.5 h-3.5" />
			Merchant Requests
			{#if pendingRequestsCount > 0}
				<span class="px-1.5 py-0.5 rounded-md text-[10px] font-mono font-bold {activeView === 'requests' ? 'bg-amber-300 text-slate-900' : 'bg-amber-100 text-amber-800'}">
					{pendingRequestsCount} pending
				</span>
			{:else}
				<span class="px-1.5 py-0.5 rounded-md text-[10px] font-mono {activeView === 'requests' ? 'bg-white/20 text-white' : 'bg-slate-100 text-slate-600'}">
					{commissionRequests.length}
				</span>
			{/if}
		</button>
	</div>

	{#if activeView === 'rules'}
		<!-- 4 KPI Stat Cards -->
		<RulesKpiCards {rules} {activeCount} {scopedCount} {avgCommissionPct} />

		<!-- Live Commission Rate Simulator Card -->
		<CommissionSimulator
			{targets}
			bind:simulatorOpen
			bind:simAmountBDT
			bind:simMerchantId
			bind:simZoneId
			bind:simCategoryId
			bind:simItems
			{simulating}
			{simResult}
			{runSimulation}
		/>

		<!-- Filter Bar + Rules Table -->
		<RulesTable
			{loading}
			{togglingId}
			bind:typeFilter
			bind:searchQuery
			bind:merchantIdFilter
			{targets}
			allRules={rules}
			{resolveTargetLabel}
			{toggleActive}
			{confirmDelete}
			{typeTabs}
			{filteredRules}
		/>
	{:else}
		<CommissionRequestsPanel requests={commissionRequests} {loading} onReviewed={loadAll} />
	{/if}
</div>

<!-- Styled Delete Confirmation Modal -->
<DeleteRuleDialog bind:deleteModalOpen {deleteTarget} {deleting} {executeDelete} />
