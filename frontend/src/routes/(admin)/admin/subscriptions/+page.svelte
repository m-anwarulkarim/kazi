<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatPrice, t } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Package, TrendingUp, AlertTriangle, RefreshCw, Loader2 } from 'lucide-svelte';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';

	interface AdminSubBox {
		id: string;
		name: string;
		merchant_name: string;
		customer_name: string;
		frequency: string;
		price_per_delivery_bdt: number;
		is_active: boolean;
		total_deliveries: number;
		paused_reason?: string;
		next_delivery_at?: string;
	}

	let loading = $state(true);
	let activeCount = $state(0);
	let pausedChurn = $state(0);
	let mrrBdt = $state(0);
	interface SubAnalytics {
		runs_30d: { ordered: number; skipped: number; failed: number; paused: number };
		failure_rate_pct: number;
		churn_rate_pct: number;
		pause_reasons: { reason: string; count: number }[];
	}
	let analytics = $state<SubAnalytics | null>(null);
	let boxes = $state<AdminSubBox[]>([]);
	let filter = $state<'all' | 'active' | 'paused'>('all');
	let searchQuery = $state('');

	const visibleBoxes = $derived.by(() => {
		let list = boxes;
		if (filter === 'active') list = list.filter((b) => b.is_active);
		if (filter === 'paused') list = list.filter((b) => !b.is_active);
		const q = searchQuery.trim().toLowerCase();
		if (q) {
			list = list.filter(
				(b) =>
					(b.name ?? '').toLowerCase().includes(q) ||
					(b.merchant_name ?? '').toLowerCase().includes(q) ||
					(b.customer_name ?? '').toLowerCase().includes(q) ||
					(b.frequency ?? '').toLowerCase().includes(q) ||
					(b.paused_reason ?? '').toLowerCase().includes(q) ||
					(b.id ?? '').toLowerCase().includes(q)
			);
		}
		return list;
	});

	async function loadAdminBoxes() {
		loading = true;
		try {
			const res = await api.get<{
				active_count: number;
				paused_churn_risk: number;
				estimated_mrr_bdt: number;
				analytics?: SubAnalytics;
				boxes: AdminSubBox[];
			}>('/admin/subscription-boxes');
			if (res.success && res.data) {
				activeCount = res.data.active_count || 0;
				pausedChurn = res.data.paused_churn_risk || 0;
				mrrBdt = res.data.estimated_mrr_bdt || 0;
				analytics = res.data.analytics ?? null;
				boxes = res.data.boxes || [];
			}
		} catch {
			// quiet
		} finally {
			loading = false;
		}
	}

	onMount(loadAdminBoxes);
</script>

<svelte:head>
	<title>{t('p4_subscription_boxes_mrr_admin')}</title>
</svelte:head>

<div class="space-y-6 p-4 sm:p-6">
	<div class="flex items-center justify-between flex-wrap gap-3">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 flex items-center gap-2">
				<Package class="w-6 h-6 text-[#5B4DFF]" />
				<span>{t('p4_platform_subscription_boxes_mrr_analytics')}</span>
			</h1>
			<p class="text-xs text-slate-500 mt-0.5">
				{t('p4_monitor_active_auto_replenishment_boxes_estimate')}
			</p>
		</div>

		<div class="flex items-center gap-1.5">
			{#each ['all', 'active', 'paused'] as f}
				<button
					type="button"
					onclick={() => (filter = f as any)}
					class={`px-3 py-1.5 rounded-xl text-xs font-bold capitalize border cursor-pointer ${filter === f ? 'bg-[#5B4DFF] text-white border-[#5B4DFF]' : 'bg-white text-slate-600 border-slate-200'}`}
				>
					{f}
				</button>
			{/each}
		</div>
	</div>

	<SearchToolbar bind:value={searchQuery} placeholder="Search boxes by name, merchant, customer..." resultCount={visibleBoxes.length} totalCount={boxes.length} />

	{#if loading}
		<div class="py-16 flex items-center justify-center gap-2 text-slate-400">
			<Loader2 class="w-5 h-5 animate-spin text-[#5B4DFF]" />
			<span class="text-xs">{t('p4_loading_platform_subscription_analytics')}</span>
		</div>
	{:else}
		<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
			<Card class="rounded-2xl border-slate-200">
				<CardContent class="p-4 flex items-center gap-3">
					<div class="w-10 h-10 rounded-xl bg-indigo-50 text-[#5B4DFF] flex items-center justify-center">
						<TrendingUp class="w-5 h-5" />
					</div>
					<div>
						<p class="text-[11px] font-bold text-slate-500">{t('p4_estimated_mrr')}</p>
						<p class="text-xl font-black text-slate-900">{formatPrice(mrrBdt)}</p>
					</div>
				</CardContent>
			</Card>
			<Card class="rounded-2xl border-slate-200">
				<CardContent class="p-4 flex items-center gap-3">
					<div class="w-10 h-10 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
						<RefreshCw class="w-5 h-5" />
					</div>
					<div>
						<p class="text-[11px] font-bold text-slate-500">{t('p4_active_boxes')}</p>
						<p class="text-xl font-black text-slate-900">{activeCount}</p>
					</div>
				</CardContent>
			</Card>
			<Card class="rounded-2xl border-slate-200">
				<CardContent class="p-4 flex items-center gap-3">
					<div class="w-10 h-10 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
						<AlertTriangle class="w-5 h-5" />
					</div>
					<div>
						<p class="text-[11px] font-bold text-slate-500">{t('p4_paused_churn_risk')}</p>
						<p class="text-xl font-black text-slate-900">{pausedChurn}</p>
					</div>
				</CardContent>
			</Card>
		</div>

		{#if analytics}
			<Card class="rounded-3xl border-slate-200">
				<CardHeader class="pb-2">
					<CardTitle class="text-base font-black text-slate-900">{t('p4_automation_health_30d')}</CardTitle>
				</CardHeader>
				<CardContent class="space-y-4">
					<div class="grid grid-cols-2 sm:grid-cols-4 gap-3 text-center">
						<div class="rounded-2xl bg-emerald-50 p-3">
							<p class="text-xl font-black text-emerald-700">{analytics.runs_30d.ordered}</p>
							<p class="text-[11px] font-bold text-slate-500">{t('p4_auto_orders_placed')}</p>
						</div>
						<div class="rounded-2xl bg-slate-50 p-3">
							<p class="text-xl font-black text-slate-700">{analytics.runs_30d.skipped}</p>
							<p class="text-[11px] font-bold text-slate-500">{t('p4_skipped_by_customer')}</p>
						</div>
						<div class="rounded-2xl bg-amber-50 p-3">
							<p class="text-xl font-black text-amber-700">{analytics.failure_rate_pct}%</p>
							<p class="text-[11px] font-bold text-slate-500">{t('p4_failure_rate')}</p>
						</div>
						<div class="rounded-2xl bg-rose-50 p-3">
							<p class="text-xl font-black text-rose-700">{analytics.churn_rate_pct}%</p>
							<p class="text-[11px] font-bold text-slate-500">{t('p4_churn_rate')}</p>
						</div>
					</div>
					{#if analytics.pause_reasons?.length}
						<div>
							<p class="text-[11px] font-bold text-slate-500 mb-1.5">{t('p4_top_pause_reasons')}</p>
							<ul class="space-y-1">
								{#each analytics.pause_reasons as r}
									<li class="flex justify-between text-xs text-slate-700"><span class="truncate">{r.reason}</span><span class="font-bold">{r.count}</span></li>
								{/each}
							</ul>
						</div>
					{/if}
				</CardContent>
			</Card>
		{/if}

		<Card class="rounded-3xl border-slate-200">
			<CardHeader class="pb-2">
				<CardTitle class="text-base font-black text-slate-900">{t('p4_all_subscription_boxes')} ({visibleBoxes.length})</CardTitle>
			</CardHeader>
			<CardContent>
				{#if visibleBoxes.length === 0}
					<div class="py-10 flex flex-col items-center gap-2 text-center text-xs text-slate-400">
						<p>{searchQuery.trim() ? 'No subscription boxes match your search.' : t('p4_no_subscription_boxes_match')}</p>
						{#if searchQuery.trim()}
							<button
								type="button"
								onclick={() => (searchQuery = '')}
								class="mt-1 px-3 py-1.5 rounded-xl border border-slate-200 text-xs font-bold text-slate-700 hover:bg-slate-50 cursor-pointer"
							>
								Clear search
							</button>
						{/if}
					</div>
				{:else}
					<div class="overflow-x-auto">
						<table class="w-full text-xs text-left">
							<thead class="border-b border-slate-200 text-slate-500">
								<tr>
									<th class="py-2.5 pr-3">Box Name</th>
									<th class="py-2.5 pr-3">Merchant</th>
									<th class="py-2.5 pr-3">Customer</th>
									<th class="py-2.5 pr-3">Frequency</th>
									<th class="py-2.5 pr-3">Price / Box</th>
									<th class="py-2.5 pr-3">Deliveries</th>
									<th class="py-2.5">Status</th>
								</tr>
							</thead>
							<tbody class="divide-y divide-slate-100">
								{#each visibleBoxes as box}
									<tr>
										<td class="py-3 pr-3 font-bold text-slate-900">{box.name}</td>
										<td class="py-3 pr-3">{box.merchant_name}</td>
										<td class="py-3 pr-3">{box.customer_name}</td>
										<td class="py-3 pr-3 uppercase font-semibold">{box.frequency}</td>
										<td class="py-3 pr-3 font-bold">{formatPrice(box.price_per_delivery_bdt)}</td>
										<td class="py-3 pr-3">{box.total_deliveries}</td>
										<td class="py-3">
											<span class={`px-2 py-0.5 rounded-full text-[10px] font-bold ${box.is_active ? 'bg-emerald-100 text-emerald-700' : 'bg-amber-100 text-amber-800'}`}>
												{box.is_active ? 'ACTIVE' : `PAUSED${box.paused_reason ? ` (${box.paused_reason})` : ''}`}
											</span>
										</td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				{/if}
			</CardContent>
		</Card>
	{/if}
</div>
