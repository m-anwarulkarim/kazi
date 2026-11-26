<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		PlayCircle,
		Download,
		Loader2,
		ShieldCheck,
		CheckCircle2,
		AlertTriangle,
		AlertCircle,
		Calendar,
		ExternalLink,
		Search,
		Clock,
		Zap,
		Copy,
		Check,
		CircleDollarSign,
		Info,
		Layers,
		TrendingUp,
		Package,
		Car,
		Truck,
		Receipt,
		ArrowRight
	} from 'lucide-svelte';
	import { bdt, downloadAuthed } from '$lib/utils/finance-ui';

	interface Total {
		id: string;
		label: string;
		count: number;
		gov: number;
		would_credit: number;
		legacy_credit: number;
		delta: number;
		commission: number;
		cash_held: number;
	}

	interface BackfillRow {
		kind: string; // 'order' | 'ride' | 'parcel'
		id: string;
		reference: string;
		at?: string;
		gov: number;
		merchant_id?: string;
		merchant_net: number;
		legacy_merchant_net?: number;
		rider_id?: string;
		rider_pay: number;
		legacy_rider_pay: number;
		commission: number;
		tax: number;
		subsidy: number;
		cash_held: number;
	}

	interface Plan {
		generated_at: string;
		dry_run: boolean;
		orders: number;
		rides: number;
		parcels: number;
		truncated: boolean;
		per_merchant: Total[];
		per_rider: Total[];
		rows: BackfillRow[];
		total_gov: number;
		total_commission: number;
		total_subsidy: number;
		total_tax: number;
	}

	interface ApplyResult {
		settled: number;
		skipped: number;
		failed: number;
		errors?: string[];
		riders_cash_aligned: number;
		cash_aligned_amount: number;
	}

	const isBn = $derived(i18n.isBangla);

	// Core State
	let plan = $state<Plan | null>(null);
	let loading = $state(true);
	let applying = $state(false);
	let settlingId = $state<string | null>(null);
	let error = $state<string | null>(null);

	// Navigation & Filtering
	let tab = $state<'merchants' | 'riders' | 'items'>('merchants');
	let itemKindFilter = $state<'all' | 'order' | 'ride' | 'parcel'>('all');
	let searchQuery = $state('');
	let copiedId = $state<string | null>(null);

	// Confirmation Modal State
	let showApplyModal = $state(false);
	let applyResult = $state<ApplyResult | null>(null);

	function fmt(d?: string) {
		return d ? new Date(d).toLocaleString(isBn ? 'bn-BD' : 'en-GB') : '—';
	}

	async function runDryRun() {
		loading = true;
		error = null;
		try {
			const res = await api.get<Plan>('/admin/finance/backfill/dry-run');
			if (res.success && res.data) {
				plan = res.data;
				const total = res.data.orders + res.data.rides + res.data.parcels;
				if (total > 0) {
					toast.info(
						t('p4_dry_run_complete_p0_unsettled_records', { p0: total })
					);
				}
			} else {
				error = res.error || res.message || t('could_not_compute');
			}
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		} finally {
			loading = false;
		}
	}

	async function applyBackfill() {
		applying = true;
		try {
			const res = await api.post<ApplyResult>('/admin/finance/backfill/apply');
			if (res.success && res.data) {
				applyResult = res.data;
				toast.success(
					t('p4_backfill_applied_p0_records_settled_into', { p0: res.data.settled })
				);
				// Re-run dry run to refresh plan
				await runDryRun();
			} else {
				toast.error(res.error || res.message || 'Backfill apply failed');
			}
		} catch (e) {
			toast.error(e instanceof Error ? e.message : 'Backfill apply failed');
		} finally {
			applying = false;
		}
	}

	async function settleSingleItem(kind: string, id: string) {
		settlingId = id;
		try {
			const res = await api.post(`/admin/finance/reconciliation/settle/${kind}/${id}`);
			if (res.success) {
				toast.success(t('p4_item_settled_successfully'));
				await runDryRun();
			} else {
				toast.error(res.error || res.message || 'Settlement failed');
			}
		} catch (e) {
			toast.error(e instanceof Error ? e.message : 'Settlement failed');
		} finally {
			settlingId = null;
		}
	}

	async function csv(view: 'merchants' | 'riders' | 'rows') {
		try {
			await downloadAuthed(`/admin/finance/backfill/dry-run?format=csv&view=${view}`, `kazi-backfill-${view}.csv`);
			toast.success(t('p4_downloading_csv_report'));
		} catch {
			toast.error(t('download_failed'));
		}
	}

	function copyToClipboard(text: string) {
		navigator.clipboard.writeText(text);
		copiedId = text;
		toast.success(t('p4_copied_to_clipboard'));
		setTimeout(() => {
			if (copiedId === text) copiedId = null;
		}, 2000);
	}

	const totalItems = $derived(plan ? plan.orders + plan.rides + plan.parcels : 0);

	// Filtered Merchants List
	const filteredMerchants = $derived.by(() => {
		if (!plan?.per_merchant) return [];
		if (!searchQuery.trim()) return plan.per_merchant;
		const q = searchQuery.toLowerCase().trim();
		return plan.per_merchant.filter(
			(m) => (m.label && m.label.toLowerCase().includes(q)) || m.id.toLowerCase().includes(q)
		);
	});

	// Filtered Riders List
	const filteredRiders = $derived.by(() => {
		if (!plan?.per_rider) return [];
		if (!searchQuery.trim()) return plan.per_rider;
		const q = searchQuery.toLowerCase().trim();
		return plan.per_rider.filter(
			(r) => (r.label && r.label.toLowerCase().includes(q)) || r.id.toLowerCase().includes(q)
		);
	});

	// Filtered Raw Items / Rows List
	const filteredRows = $derived.by(() => {
		if (!plan?.rows) return [];
		let list = plan.rows;
		if (itemKindFilter !== 'all') {
			list = list.filter((r) => r.kind === itemKindFilter);
		}
		if (searchQuery.trim()) {
			const q = searchQuery.toLowerCase().trim();
			list = list.filter(
				(r) =>
					(r.reference && r.reference.toLowerCase().includes(q)) ||
					r.id.toLowerCase().includes(q) ||
					r.kind.toLowerCase().includes(q)
			);
		}
		return list;
	});

	onMount(runDryRun);
</script>

<svelte:head>
	<title>{t('p4_historical_financial_backfill')} — KAZI Admin</title>
</svelte:head>

<div class="p-4 sm:p-6 space-y-6 max-w-7xl mx-auto">
	<!-- Top Header & Action Controls -->
	<div class="flex flex-col md:flex-row md:items-center justify-between gap-4 bg-white dark:bg-slate-900 p-5 rounded-2xl border border-slate-200 dark:border-slate-800 shadow-sm">
		<div>
			<div class="flex items-center gap-2.5">
				<div class="w-10 h-10 rounded-xl bg-purple-50 dark:bg-purple-950/60 border border-purple-200 dark:border-purple-800 flex items-center justify-center text-purple-600 dark:text-purple-400">
					<Layers class="w-5 h-5" />
				</div>
				<div>
					<h1 class="text-xl font-black text-slate-900 dark:text-white">
						{t('p4_historical_financial_backfill')}
					</h1>
					<p class="text-xs text-slate-500 mt-0.5">
						{t('p4_simulates_and_writes_double_entry_journal')}
					</p>
				</div>
			</div>
		</div>

		<!-- Action Controls -->
		<div class="flex flex-wrap items-center gap-2.5">
			<!-- Re-run Simulation -->
			<Button variant="outline" size="sm" onclick={runDryRun} disabled={loading} class="h-9">
				{#if loading}
					<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
				{:else}
					<PlayCircle class="w-3.5 h-3.5 mr-1.5" />
				{/if}
				{t('p4_re_run_dry_run')}
			</Button>

			<!-- Apply Backfill Button -->
			{#if plan && totalItems > 0}
				<Button
					size="sm"
					onclick={() => (showApplyModal = true)}
					disabled={applying || loading}
					class="h-9 bg-emerald-600 hover:bg-emerald-700 text-white font-semibold shadow-sm shadow-emerald-500/20"
				>
					<Zap class="w-3.5 h-3.5 mr-1.5" />
					{t('p4_apply_backfill')}
				</Button>
			{/if}
		</div>
	</div>

	<!-- Mode / Safety Notice Banner -->
	{#if plan}
		{#if totalItems === 0}
			<div class="p-4 rounded-xl border border-emerald-200 dark:border-emerald-800/60 bg-emerald-50/70 dark:bg-emerald-950/30 flex items-center gap-3">
				<div class="w-8 h-8 rounded-full bg-emerald-100 dark:bg-emerald-900/60 text-emerald-600 flex items-center justify-center shrink-0">
					<CheckCircle2 class="w-5 h-5" />
				</div>
				<div>
					<h3 class="text-xs font-bold text-emerald-800 dark:text-emerald-300">
						{t('p4_all_historical_work_is_fully_settled')}
					</h3>
					<p class="text-[11px] text-emerald-700 dark:text-emerald-400 mt-0.5">
						{t('p4_no_unbooked_historical_deliveries_or_completed')}
					</p>
				</div>
			</div>
		{:else}
			<div class="p-4 rounded-xl border border-blue-200 dark:border-blue-800/60 bg-blue-50/70 dark:bg-blue-950/30 flex items-center justify-between gap-3 flex-wrap">
				<div class="flex items-center gap-3">
					<div class="w-8 h-8 rounded-full bg-blue-100 dark:bg-blue-900/60 text-blue-600 flex items-center justify-center shrink-0">
						<ShieldCheck class="w-5 h-5" />
					</div>
					<div>
						<h3 class="text-xs font-bold text-blue-900 dark:text-blue-300">
							{t('p4_simulation_mode_dry_run_strictly_read')}
						</h3>
						<p class="text-[11px] text-blue-700 dark:text-blue-400 mt-0.5">
							{t('p4_shows_what_settling_historical_completed_work')}
						</p>
					</div>
				</div>
				<Badge variant="outline" class="border-blue-300 text-blue-700 bg-blue-100/50 text-[11px] font-bold">
					{totalItems} {t('p4_items_pending')}
				</Badge>
			</div>
		{/if}
	{/if}

	{#if loading && !plan}
		<div class="flex flex-col items-center justify-center py-24 text-slate-500 bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-800">
			<Loader2 class="w-8 h-8 animate-spin text-purple-600 mb-3" />
			<p class="text-sm font-semibold">{t('p4_computing_backfill_preview')}</p>
		</div>
	{:else if error}
		<Card class="border-rose-200 dark:border-rose-900/50 bg-rose-50/50 dark:bg-rose-950/20">
			<CardContent class="p-6 flex items-center gap-3 text-sm text-rose-600 dark:text-rose-400">
				<AlertCircle class="w-5 h-5 shrink-0" />
				<span>{error}</span>
			</CardContent>
		</Card>
	{:else if plan}
		<!-- TOP 4 OVERVIEW KPI CARDS -->
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
			<!-- KPI 1: Unsettled Items -->
			<div class="p-4 rounded-xl border bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-800 shadow-sm">
				<div class="flex items-center justify-between">
					<span class="text-xs font-bold text-slate-600 dark:text-slate-400 uppercase tracking-wider">
						{t('p4_unsettled_work')}
					</span>
					<div class="w-7 h-7 rounded-full bg-purple-50 dark:bg-purple-950/60 text-purple-600 border border-purple-200 dark:border-purple-800 flex items-center justify-center">
						<Package class="w-4 h-4" />
					</div>
				</div>
				<div class="mt-2">
					<div class="text-lg font-black text-slate-900 dark:text-white">
						{totalItems} {t('p4_items')}
					</div>
					<div class="text-[11px] text-slate-500 mt-1 flex items-center gap-1.5 flex-wrap">
						<span class="text-emerald-600 font-semibold">{plan.orders} {t('p4_orders_2')}</span>
						<span>·</span>
						<span class="text-purple-600 font-semibold">{plan.rides} {t('p4_rides')}</span>
						<span>·</span>
						<span class="text-blue-600 font-semibold">{plan.parcels} {t('p4_parcels')}</span>
					</div>
				</div>
			</div>

			<!-- KPI 2: Total Gross Order Value (GOV) -->
			<div class="p-4 rounded-xl border bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-800 shadow-sm">
				<div class="flex items-center justify-between">
					<span class="text-xs font-bold text-slate-600 dark:text-slate-400 uppercase tracking-wider">
						{t('p4_total_gross_volume')}
					</span>
					<div class="w-7 h-7 rounded-full bg-emerald-50 dark:bg-emerald-950/60 text-emerald-600 border border-emerald-200 dark:border-emerald-800 flex items-center justify-center">
						<CircleDollarSign class="w-4 h-4" />
					</div>
				</div>
				<div class="mt-2">
					<div class="text-lg font-black text-slate-900 dark:text-white">
						{bdt(plan.total_gov)}
					</div>
					<p class="text-[11px] text-slate-500 mt-0.5">
						{t('p4_gross_customer_paid_volume')}
					</p>
				</div>
			</div>

			<!-- KPI 3: Total Platform Commission -->
			<div class="p-4 rounded-xl border bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-800 shadow-sm">
				<div class="flex items-center justify-between">
					<span class="text-xs font-bold text-slate-600 dark:text-slate-400 uppercase tracking-wider">
						{t('p4_platform_commission')}
					</span>
					<div class="w-7 h-7 rounded-full bg-amber-50 dark:bg-amber-950/60 text-amber-600 border border-amber-200 dark:border-amber-800 flex items-center justify-center">
						<TrendingUp class="w-4 h-4" />
					</div>
				</div>
				<div class="mt-2">
					<div class="text-lg font-black text-amber-700 dark:text-amber-400">
						{bdt(plan.total_commission)}
					</div>
					<p class="text-[11px] text-slate-500 mt-0.5">
						{t('p4_earned_platform_commission_fee')}
					</p>
				</div>
			</div>

			<!-- KPI 4: Subsidy & Tax Impact -->
			<div class="p-4 rounded-xl border bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-800 shadow-sm">
				<div class="flex items-center justify-between">
					<span class="text-xs font-bold text-slate-600 dark:text-slate-400 uppercase tracking-wider">
						{t('p4_subsidy_tax')}
					</span>
					<div class="w-7 h-7 rounded-full bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 flex items-center justify-center">
						<Receipt class="w-4 h-4" />
					</div>
				</div>
				<div class="mt-2">
					<div class="text-sm font-black text-slate-900 dark:text-white truncate">
						{bdt(plan.total_subsidy)} <span class="text-xs font-normal text-slate-400">/</span> {bdt(plan.total_tax)}
					</div>
					<p class="text-[11px] text-slate-500 mt-0.5">
						{t('p4_subsidy_discount_government_tax')}
					</p>
				</div>
			</div>
		</div>

		{#if plan.truncated}
			<div class="p-3 bg-amber-50 dark:bg-amber-950/40 border border-amber-200 dark:border-amber-800 rounded-xl text-xs text-amber-700 dark:text-amber-300 flex items-center justify-between">
				<span>
					{t('p4_preview_list_capped_for_performance_download')}
				</span>
				<Button size="xs" variant="outline" onclick={() => csv('rows')} class="h-6 text-[11px]">
					{t('p4_download_all_csv')}
				</Button>
			</div>
		{/if}

		<!-- MAIN TABS CONTAINER -->
		<Card class="bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
			<!-- Tab Switcher & Export Actions -->
			<div class="p-4 border-b border-slate-100 dark:border-slate-800 flex flex-col md:flex-row md:items-center justify-between gap-3">
				<!-- Tabs -->
				<div class="inline-flex rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/70 dark:bg-slate-800/50 p-1 text-xs">
					<button
						class="px-3.5 py-1.5 rounded-lg font-bold transition-all {tab === 'merchants' ? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-sm' : 'text-slate-500 hover:text-slate-800 dark:hover:text-slate-200'}"
						onclick={() => (tab = 'merchants')}
					>
						{t('p4_merchants')} ({plan.per_merchant.length})
					</button>
					<button
						class="px-3.5 py-1.5 rounded-lg font-bold transition-all {tab === 'riders' ? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-sm' : 'text-slate-500 hover:text-slate-800 dark:hover:text-slate-200'}"
						onclick={() => (tab = 'riders')}
					>
						{t('p4_riders_2')} ({plan.per_rider.length})
					</button>
					<button
						class="px-3.5 py-1.5 rounded-lg font-bold transition-all {tab === 'items' ? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-sm' : 'text-slate-500 hover:text-slate-800 dark:hover:text-slate-200'}"
						onclick={() => (tab = 'items')}
					>
						{t('p4_unsettled_items')} ({plan.rows.length})
					</button>
				</div>

				<!-- CSV Exports -->
				<div class="flex items-center gap-2 flex-wrap">
					{#if tab === 'merchants'}
						<Button variant="outline" size="sm" onclick={() => csv('merchants')} class="h-8 text-xs font-semibold">
							<Download class="w-3.5 h-3.5 mr-1 text-slate-500" />
							{t('p4_export_merchants')}
						</Button>
					{:else if tab === 'riders'}
						<Button variant="outline" size="sm" onclick={() => csv('riders')} class="h-8 text-xs font-semibold">
							<Download class="w-3.5 h-3.5 mr-1 text-slate-500" />
							{t('p4_export_riders')}
						</Button>
					{:else}
						<Button variant="outline" size="sm" onclick={() => csv('rows')} class="h-8 text-xs font-semibold">
							<Download class="w-3.5 h-3.5 mr-1 text-slate-500" />
							{t('p4_export_all_items')}
						</Button>
					{/if}
				</div>
			</div>

			<!-- Filter Bar (Search & Kind) -->
			<div class="p-3 bg-slate-50/70 dark:bg-slate-800/40 border-b border-slate-100 dark:border-slate-800 flex flex-wrap items-center justify-between gap-3">
				<!-- Search -->
				<div class="relative flex-1 min-w-[200px] max-w-sm">
					<Search class="w-3.5 h-3.5 absolute left-2.5 top-1/2 -translate-y-1/2 text-slate-400" />
					<Input
						type="text"
						placeholder={tab === 'merchants'
							? t('p4_search_merchant_name_or_id')
							: tab === 'riders'
								? t('p4_search_rider_name_or_id')
								: t('p4_search_order_number_or_ref')}
						bind:value={searchQuery}
						class="pl-8 h-8 text-xs bg-white dark:bg-slate-900"
					/>
				</div>

				<!-- Kind Filter for Items Tab -->
				{#if tab === 'items'}
					<div class="flex items-center gap-1 bg-white dark:bg-slate-900 p-0.5 rounded-lg border border-slate-200 dark:border-slate-700 text-[11px] font-semibold">
						<button
							class="px-2.5 py-1 rounded-md transition-colors {itemKindFilter === 'all' ? 'bg-slate-800 dark:bg-slate-200 text-white dark:text-slate-900' : 'text-slate-500 hover:text-slate-900'}"
							onclick={() => (itemKindFilter = 'all')}
						>
							{t('p4_all')}
						</button>
						<button
							class="px-2.5 py-1 rounded-md transition-colors {itemKindFilter === 'order' ? 'bg-emerald-600 text-white' : 'text-slate-500 hover:text-emerald-600'}"
							onclick={() => (itemKindFilter = 'order')}
						>
							{t('p4_orders_3')}
						</button>
						<button
							class="px-2.5 py-1 rounded-md transition-colors {itemKindFilter === 'ride' ? 'bg-purple-600 text-white' : 'text-slate-500 hover:text-purple-600'}"
							onclick={() => (itemKindFilter = 'ride')}
						>
							{t('p4_rides_2')}
						</button>
						<button
							class="px-2.5 py-1 rounded-md transition-colors {itemKindFilter === 'parcel' ? 'bg-blue-600 text-white' : 'text-slate-500 hover:text-blue-600'}"
							onclick={() => (itemKindFilter = 'parcel')}
						>
							{t('p4_parcels_2')}
						</button>
					</div>
				{/if}
			</div>

			<CardContent class="p-0">
				<!-- TAB 1: MERCHANTS -->
				{#if tab === 'merchants'}
					{#if filteredMerchants.length === 0}
						<div class="py-12 text-center text-xs text-slate-500">
							{t('p4_no_merchant_records_found')}
						</div>
					{:else}
						<div class="overflow-x-auto max-h-[32rem] overflow-y-auto">
							<table class="w-full text-xs">
								<thead class="bg-slate-50 dark:bg-slate-800/60 text-slate-500 uppercase tracking-wider text-[10px] font-bold sticky top-0 z-10 border-b border-slate-200 dark:border-slate-800">
									<tr>
										<th class="py-2.5 px-3 text-left">{t('p4_merchant_business')}</th>
										<th class="py-2.5 px-3 text-right">{t('p4_orders_4')}</th>
										<th class="py-2.5 px-3 text-right">GOV</th>
										<th class="py-2.5 px-3 text-right">{t('p4_would_credit')}</th>
										<th class="py-2.5 px-3 text-right">{t('p4_legacy_credit')}</th>
										<th class="py-2.5 px-3 text-right">{t('p4_balance_delta')}</th>
										<th class="py-2.5 px-3 text-right">{t('p4_commission')}</th>
									</tr>
								</thead>
								<tbody class="divide-y divide-slate-100 dark:divide-slate-800">
									{#each filteredMerchants as m (m.id)}
										<tr class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40 transition-colors">
											<td class="py-2.5 px-3">
												<div class="font-bold text-slate-900 dark:text-slate-100">
													{m.label || isBn ? 'মার্চেন্ট #' + m.id.slice(0, 8) : 'Merchant #' + m.id.slice(0, 8)}
												</div>
												<div class="flex items-center gap-1.5 mt-0.5">
													<span class="font-mono text-[10px] text-slate-400">{m.id.slice(0, 8)}</span>
													<button
														onclick={() => copyToClipboard(m.id)}
														class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200"
														title="Copy UUID"
													>
														{#if copiedId === m.id}
															<Check class="w-3 h-3 text-emerald-600" />
														{:else}
															<Copy class="w-3 h-3" />
														{/if}
													</button>
												</div>
											</td>
											<td class="py-2.5 px-3 text-right font-semibold">{m.count}</td>
											<td class="py-2.5 px-3 text-right font-medium">{bdt(m.gov)}</td>
											<td class="py-2.5 px-3 text-right font-semibold text-emerald-600 dark:text-emerald-400">
												{bdt(m.would_credit)}
											</td>
											<td class="py-2.5 px-3 text-right text-slate-500">{bdt(m.legacy_credit)}</td>
											<td class="py-2.5 px-3 text-right font-bold {m.delta < 0 ? 'text-rose-600' : m.delta > 0 ? 'text-emerald-600' : 'text-slate-500'}">
												{m.delta > 0 ? '+' : ''}{bdt(m.delta)}
											</td>
											<td class="py-2.5 px-3 text-right text-slate-600 dark:text-slate-400">{bdt(m.commission)}</td>
										</tr>
									{/each}
								</tbody>
							</table>
						</div>
					{/if}

				<!-- TAB 2: RIDERS -->
				{:else if tab === 'riders'}
					{#if filteredRiders.length === 0}
						<div class="py-12 text-center text-xs text-slate-500">
							{t('p4_no_rider_records_found')}
						</div>
					{:else}
						<div class="overflow-x-auto max-h-[32rem] overflow-y-auto">
							<table class="w-full text-xs">
								<thead class="bg-slate-50 dark:bg-slate-800/60 text-slate-500 uppercase tracking-wider text-[10px] font-bold sticky top-0 z-10 border-b border-slate-200 dark:border-slate-800">
									<tr>
										<th class="py-2.5 px-3 text-left">{t('p4_rider_name_id')}</th>
										<th class="py-2.5 px-3 text-right">{t('p4_trips')}</th>
										<th class="py-2.5 px-3 text-right">GOV</th>
										<th class="py-2.5 px-3 text-right">{t('p4_would_credit')}</th>
										<th class="py-2.5 px-3 text-right">{t('p4_legacy_earnings')}</th>
										<th class="py-2.5 px-3 text-right">{t('p4_balance_delta')}</th>
										<th class="py-2.5 px-3 text-right">{t('p4_cash_held')}</th>
										<th class="py-2.5 px-3 text-right">{t('p4_commission')}</th>
									</tr>
								</thead>
								<tbody class="divide-y divide-slate-100 dark:divide-slate-800">
									{#each filteredRiders as r (r.id)}
										<tr class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40 transition-colors">
											<td class="py-2.5 px-3">
												<div class="font-bold text-slate-900 dark:text-slate-100">
													{r.label || (isBn ? 'রাইডার #' + r.id.slice(0, 8) : 'Rider #' + r.id.slice(0, 8))}
												</div>
												<div class="flex items-center gap-1.5 mt-0.5">
													<span class="font-mono text-[10px] text-slate-400">{r.id.slice(0, 8)}</span>
													<button
														onclick={() => copyToClipboard(r.id)}
														class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200"
														title="Copy UUID"
													>
														{#if copiedId === r.id}
															<Check class="w-3 h-3 text-emerald-600" />
														{:else}
															<Copy class="w-3 h-3" />
														{/if}
													</button>
												</div>
											</td>
											<td class="py-2.5 px-3 text-right font-semibold">{r.count}</td>
											<td class="py-2.5 px-3 text-right font-medium">{bdt(r.gov)}</td>
											<td class="py-2.5 px-3 text-right font-semibold text-purple-600 dark:text-purple-400">
												{bdt(r.would_credit)}
											</td>
											<td class="py-2.5 px-3 text-right text-slate-500">{bdt(r.legacy_credit)}</td>
											<td class="py-2.5 px-3 text-right font-bold {r.delta < 0 ? 'text-rose-600' : r.delta > 0 ? 'text-emerald-600' : 'text-slate-500'}">
												{r.delta > 0 ? '+' : ''}{bdt(r.delta)}
											</td>
											<td class="py-2.5 px-3 text-right font-bold text-amber-700 dark:text-amber-400">
												{bdt(r.cash_held)}
											</td>
											<td class="py-2.5 px-3 text-right text-slate-600 dark:text-slate-400">{bdt(r.commission)}</td>
										</tr>
									{/each}
								</tbody>
							</table>
						</div>
					{/if}

				<!-- TAB 3: UNSETTLED ROWS / INDIVIDUAL ITEMS -->
				{:else if tab === 'items'}
					{#if filteredRows.length === 0}
						<div class="py-12 text-center text-xs text-slate-500">
							{t('p4_no_unsettled_item_rows_found')}
						</div>
					{:else}
						<div class="overflow-x-auto max-h-[32rem] overflow-y-auto">
							<table class="w-full text-xs">
								<thead class="bg-slate-50 dark:bg-slate-800/60 text-slate-500 uppercase tracking-wider text-[10px] font-bold sticky top-0 z-10 border-b border-slate-200 dark:border-slate-800">
									<tr>
										<th class="py-2.5 px-3 text-left">{t('p4_type_ref')}</th>
										<th class="py-2.5 px-3 text-left">{t('p4_completed_at')}</th>
										<th class="py-2.5 px-3 text-right">GOV</th>
										<th class="py-2.5 px-3 text-right">{t('p4_merchant_net')}</th>
										<th class="py-2.5 px-3 text-right">{t('p4_rider_pay')}</th>
										<th class="py-2.5 px-3 text-right">{t('p4_commission')}</th>
										<th class="py-2.5 px-3 text-center">{t('p4_action_3')}</th>
									</tr>
								</thead>
								<tbody class="divide-y divide-slate-100 dark:divide-slate-800">
									{#each filteredRows as row (row.id)}
										<tr class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40 transition-colors align-top">
											<!-- Kind & Ref -->
											<td class="py-2.5 px-3">
												<div class="flex items-center gap-1.5 flex-wrap">
													{#if row.kind === 'order'}
														<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/50 dark:text-emerald-400 text-[10px] font-bold">
															<Package class="w-3 h-3 mr-1" />
															Order
														</Badge>
														<a
															href="/admin/orders/{row.id}"
															target="_blank"
															class="font-bold text-emerald-600 dark:text-emerald-400 hover:underline inline-flex items-center gap-1"
														>
															<span>{row.reference || '#' + row.id.slice(0, 8)}</span>
															<ExternalLink class="w-3 h-3" />
														</a>
													{:else if row.kind === 'ride'}
														<Badge class="bg-purple-50 text-purple-700 border-purple-200 dark:bg-purple-950/50 dark:text-purple-400 text-[10px] font-bold">
															<Car class="w-3 h-3 mr-1" />
															Ride
														</Badge>
														<span class="font-bold text-purple-700 dark:text-purple-400">
															Ride #{row.reference || row.id.slice(0, 8)}
														</span>
													{:else}
														<Badge class="bg-blue-50 text-blue-700 border-blue-200 dark:bg-blue-950/50 dark:text-blue-400 text-[10px] font-bold">
															<Truck class="w-3 h-3 mr-1" />
															Parcel
														</Badge>
														<a
															href="/admin/courier-hub"
															target="_blank"
															class="font-bold text-blue-600 dark:text-blue-400 hover:underline inline-flex items-center gap-1"
														>
															<span>{row.reference || '#' + row.id.slice(0, 8)}</span>
															<ExternalLink class="w-3 h-3" />
														</a>
													{/if}

													<button
														onclick={() => copyToClipboard(row.id)}
														class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 ml-1"
														title="Copy UUID"
													>
														{#if copiedId === row.id}
															<Check class="w-3 h-3 text-emerald-600" />
														{:else}
															<Copy class="w-3 h-3" />
														{/if}
													</button>
												</div>
												<div class="text-[10px] font-mono text-slate-400 mt-0.5 truncate max-w-[150px]">
													{row.id}
												</div>
											</td>

											<!-- Completed At -->
											<td class="py-2.5 px-3 text-slate-500 whitespace-nowrap">
												{fmt(row.at)}
											</td>

											<!-- GOV -->
											<td class="py-2.5 px-3 text-right font-medium">
												{bdt(row.gov)}
											</td>

											<!-- Merchant Net -->
											<td class="py-2.5 px-3 text-right font-semibold text-emerald-600 dark:text-emerald-400">
												{row.merchant_net > 0 ? bdt(row.merchant_net) : '—'}
											</td>

											<!-- Rider Pay -->
											<td class="py-2.5 px-3 text-right font-semibold text-purple-600 dark:text-purple-400">
												{row.rider_pay > 0 ? bdt(row.rider_pay) : '—'}
											</td>

											<!-- Commission -->
											<td class="py-2.5 px-3 text-right text-slate-600 dark:text-slate-400">
												{bdt(row.commission)}
											</td>

											<!-- Single Settle Action -->
											<td class="py-2.5 px-3 text-center">
												<Button
													size="xs"
													variant="outline"
													class="h-7 text-xs font-semibold text-emerald-700 dark:text-emerald-400 border-emerald-300 dark:border-emerald-800 hover:bg-emerald-50 dark:hover:bg-emerald-950/60"
													disabled={settlingId === row.id}
													onclick={() => settleSingleItem(row.kind, row.id)}
												>
													{#if settlingId === row.id}
														<Loader2 class="w-3 h-3 mr-1 animate-spin" />
														{t('p4_settling')}
													{:else}
														<Zap class="w-3 h-3 mr-1 text-emerald-600 fill-emerald-600" />
														{t('p4_settle')}
													{/if}
												</Button>
											</td>
										</tr>
									{/each}
								</tbody>
							</table>
						</div>
					{/if}
				{/if}
			</CardContent>
		</Card>
	{/if}
</div>

<!-- BACKFILL APPLY CONFIRMATION MODAL -->
{#if showApplyModal}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-900/60 backdrop-blur-sm animate-in fade-in duration-200">
		<div class="bg-white dark:bg-slate-900 rounded-2xl max-w-lg w-full border border-slate-200 dark:border-slate-800 shadow-2xl overflow-hidden">
			<div class="p-5 border-b border-slate-100 dark:border-slate-800 flex items-center gap-3">
				<div class="w-10 h-10 rounded-xl bg-amber-50 dark:bg-amber-950/60 border border-amber-200 dark:border-amber-800 text-amber-600 flex items-center justify-center shrink-0">
					<AlertTriangle class="w-5 h-5" />
				</div>
				<div>
					<h3 class="text-base font-black text-slate-900 dark:text-white">
						{t('p4_confirm_historical_backfill_execution')}
					</h3>
					<p class="text-xs text-slate-500 mt-0.5">
						{t('p4_books_unrecorded_historical_work_into_double')}
					</p>
				</div>
			</div>

			<div class="p-5 space-y-4 text-xs text-slate-600 dark:text-slate-300">
				<!-- Summary Pill Box -->
				<div class="p-3.5 bg-slate-50 dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/80 space-y-2">
					<div class="flex items-center justify-between font-semibold">
						<span>{t('p4_total_items_to_settle')}</span>
						<span class="font-bold text-slate-900 dark:text-white">{totalItems} {t('p4_records_2')}</span>
					</div>
					<div class="flex items-center justify-between text-slate-500 text-[11px]">
						<span>{t('p4_food_orders')}</span>
						<span>{plan?.orders || 0}</span>
					</div>
					<div class="flex items-center justify-between text-slate-500 text-[11px]">
						<span>{t('p4_completed_rides')}</span>
						<span>{plan?.rides || 0}</span>
					</div>
					<div class="flex items-center justify-between text-slate-500 text-[11px]">
						<span>{t('p4_courier_parcels')}</span>
						<span>{plan?.parcels || 0}</span>
					</div>
					<div class="pt-2 border-t border-slate-200 dark:border-slate-700 flex items-center justify-between font-bold text-emerald-700 dark:text-emerald-400 text-xs">
						<span>{t('p4_total_gross_volume_2')}</span>
						<span>{bdt(plan?.total_gov || 0)}</span>
					</div>
				</div>

				<!-- Safety Highlights -->
				<div class="space-y-1.5 text-[11px] leading-relaxed text-slate-500">
					<p class="flex items-start gap-1.5">
						<Check class="w-3.5 h-3.5 text-emerald-600 shrink-0 mt-0.5" />
						<span>{t('p4_entries_are_preserved_with_their_original')}</span>
					</p>
					<p class="flex items-start gap-1.5">
						<Check class="w-3.5 h-3.5 text-emerald-600 shrink-0 mt-0.5" />
						<span>{t('p4_rider_cash_counters_are_aligned_safely')}</span>
					</p>
					<p class="flex items-start gap-1.5">
						<Check class="w-3.5 h-3.5 text-emerald-600 shrink-0 mt-0.5" />
						<span>{t('p4_idempotent_and_safe_replaying_a_second')}</span>
					</p>
				</div>
			</div>

			<!-- Modal Footer -->
			<div class="p-4 bg-slate-50 dark:bg-slate-800/40 border-t border-slate-100 dark:border-slate-800 flex items-center justify-end gap-2.5">
				<Button
					variant="outline"
					size="sm"
					disabled={applying}
					onclick={() => (showApplyModal = false)}
					class="h-9 font-semibold"
				>
					{t('p4_cancel')}
				</Button>
				<Button
					size="sm"
					disabled={applying}
					onclick={async () => {
						await applyBackfill();
						showApplyModal = false;
					}}
					class="h-9 bg-emerald-600 hover:bg-emerald-700 text-white font-bold"
				>
					{#if applying}
						<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						{t('p4_applying')}
					{:else}
						<Zap class="w-3.5 h-3.5 mr-1.5" />
						{t('p4_confirm_apply')}
					{/if}
				</Button>
			</div>
		</div>
	</div>
{/if}
