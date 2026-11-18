<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		TrendingUp,
		TrendingDown,
		Wallet,
		RefreshCw,
		DollarSign,
		Truck,
		ShoppingBag,
		ArrowDownRight,
		ArrowUpRight,
		BarChart3
	} from 'lucide-svelte';

	interface ProfitabilitySummary {
		total_gmv: number;
		total_commission: number;
		total_delivery_fees: number;
		total_payouts: number;
		total_refunds: number;
		net_revenue: number;
		avg_order_value: number;
		order_count: number;
		contribution_margin_pct: number;
	}

	let summary = $state<ProfitabilitySummary | null>(null);
	let loading = $state(true);
	let days = $state(30);

	async function loadSummary() {
		loading = true;
		try {
			const res = await api.get(`/admin/profitability?days=${days}`);
			summary = res.data as ProfitabilitySummary;
		} catch {
			toast.error('প্রফিটেবিলিটি ডেটা লোড ব্যর্থ');
		} finally {
			loading = false;
		}
	}

	function formatTaka(paisa: number): string {
		return `৳${(paisa / 100).toLocaleString('bn-BD', { minimumFractionDigits: 0 })}`;
	}

	onMount(loadSummary);
</script>

<div class="space-y-6">
	<div class="flex items-center justify-between">
		<div class="flex items-center gap-3">
			<div class="w-10 h-10 rounded-xl bg-emerald-100 flex items-center justify-center">
				<BarChart3 class="w-5 h-5 text-emerald-600" />
			</div>
			<div>
				<h2 class="text-lg font-bold text-slate-900">প্রফিটেবিলিটি ড্যাশবোর্ড</h2>
				<p class="text-sm text-slate-500">ইউনিট ইকোনমিক্স ও রেভিনিউ বিশ্লেষণ</p>
			</div>
		</div>
		<div class="flex gap-2">
			<select bind:value={days} onchange={loadSummary} class="h-9 rounded-md border border-input bg-background px-3 text-sm">
				<option value={7}>গত ৭ দিন</option>
				<option value={30}>গত ৩০ দিন</option>
				<option value={90}>গত ৯০ দিন</option>
				<option value={365}>গত ১ বছর</option>
			</select>
			<Button variant="outline" size="sm" onclick={loadSummary}>
				<RefreshCw class="w-4 h-4" />
			</Button>
		</div>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-20">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
		</div>
	{:else if summary}
		<!-- Key KPI Cards -->
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
			<Card class="border-l-4 border-l-[#5B4DFF]">
				<CardContent class="p-5">
					<div class="flex items-center justify-between">
						<div>
							<p class="text-sm text-slate-500">মোট GMV</p>
							<p class="text-2xl font-bold text-slate-900">{formatTaka(summary.total_gmv)}</p>
							<p class="text-xs text-slate-400 mt-1">{summary.order_count.toLocaleString('bn-BD')} অর্ডার</p>
						</div>
						<div class="w-12 h-12 rounded-xl bg-violet-100 flex items-center justify-center">
							<ShoppingBag class="w-6 h-6 text-[#5B4DFF]" />
						</div>
					</div>
				</CardContent>
			</Card>

			<Card class="border-l-4 border-l-emerald-500">
				<CardContent class="p-5">
					<div class="flex items-center justify-between">
						<div>
							<p class="text-sm text-slate-500">নেট রেভিনিউ</p>
							<p class="text-2xl font-bold {summary.net_revenue >= 0 ? 'text-emerald-600' : 'text-rose-600'}">{formatTaka(summary.net_revenue)}</p>
							<p class="text-xs text-slate-400 mt-1 flex items-center gap-1">
								{#if summary.contribution_margin_pct >= 0}
									<ArrowUpRight class="w-3 h-3 text-emerald-500" />
								{:else}
									<ArrowDownRight class="w-3 h-3 text-rose-500" />
								{/if}
								মার্জিন: {summary.contribution_margin_pct.toFixed(1)}%
							</p>
						</div>
						<div class="w-12 h-12 rounded-xl bg-emerald-100 flex items-center justify-center">
							<TrendingUp class="w-6 h-6 text-emerald-600" />
						</div>
					</div>
				</CardContent>
			</Card>

			<Card class="border-l-4 border-l-amber-500">
				<CardContent class="p-5">
					<div class="flex items-center justify-between">
						<div>
							<p class="text-sm text-slate-500">কমিশন আয়</p>
							<p class="text-2xl font-bold text-slate-900">{formatTaka(summary.total_commission)}</p>
							<p class="text-xs text-slate-400 mt-1">মার্চেন্ট কমিশন</p>
						</div>
						<div class="w-12 h-12 rounded-xl bg-amber-100 flex items-center justify-center">
							<DollarSign class="w-6 h-6 text-amber-600" />
						</div>
					</div>
				</CardContent>
			</Card>

			<Card class="border-l-4 border-l-blue-500">
				<CardContent class="p-5">
					<div class="flex items-center justify-between">
						<div>
							<p class="text-sm text-slate-500">ডেলিভারি ফি</p>
							<p class="text-2xl font-bold text-slate-900">{formatTaka(summary.total_delivery_fees)}</p>
							<p class="text-xs text-slate-400 mt-1">মোট ডেলিভারি চার্জ</p>
						</div>
						<div class="w-12 h-12 rounded-xl bg-blue-100 flex items-center justify-center">
							<Truck class="w-6 h-6 text-blue-600" />
						</div>
					</div>
				</CardContent>
			</Card>
		</div>

		<!-- Breakdown -->
		<div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
			<Card>
				<CardContent class="p-6">
					<h3 class="font-bold text-slate-900 mb-4">রেভিনিউ ব্রেকডাউন</h3>
					<div class="space-y-4">
						<div class="flex items-center justify-between">
							<span class="text-sm text-slate-600">কমিশন আয়</span>
							<span class="font-bold text-emerald-600">{formatTaka(summary.total_commission)}</span>
						</div>
						<div class="flex items-center justify-between">
							<span class="text-sm text-slate-600">ডেলিভারি ফি আয়</span>
							<span class="font-bold text-emerald-600">{formatTaka(summary.total_delivery_fees)}</span>
						</div>
						<hr class="border-slate-200" />
						<div class="flex items-center justify-between">
							<span class="text-sm text-slate-600">রিফান্ড খরচ</span>
							<span class="font-bold text-rose-600">-{formatTaka(summary.total_refunds)}</span>
						</div>
						<div class="flex items-center justify-between">
							<span class="text-sm text-slate-600">মার্চেন্ট পে-আউট</span>
							<span class="font-bold text-rose-600">-{formatTaka(summary.total_payouts)}</span>
						</div>
						<hr class="border-slate-900" />
						<div class="flex items-center justify-between">
							<span class="font-bold text-slate-900">নেট রেভিনিউ</span>
							<span class="font-bold text-lg {summary.net_revenue >= 0 ? 'text-emerald-600' : 'text-rose-600'}">{formatTaka(summary.net_revenue)}</span>
						</div>
					</div>
				</CardContent>
			</Card>

			<Card>
				<CardContent class="p-6">
					<h3 class="font-bold text-slate-900 mb-4">মূল মেট্রিক্স</h3>
					<div class="space-y-4">
						<div class="flex items-center justify-between">
							<span class="text-sm text-slate-600">গড় অর্ডার ভ্যালু</span>
							<span class="font-bold">{formatTaka(summary.avg_order_value)}</span>
						</div>
						<div class="flex items-center justify-between">
							<span class="text-sm text-slate-600">মোট অর্ডার</span>
							<span class="font-bold">{summary.order_count.toLocaleString('bn-BD')}</span>
						</div>
						<div class="flex items-center justify-between">
							<span class="text-sm text-slate-600">কন্ট্রিবিউশন মার্জিন</span>
							<Badge class="{summary.contribution_margin_pct >= 10 ? 'bg-emerald-100 text-emerald-700' : summary.contribution_margin_pct >= 0 ? 'bg-amber-100 text-amber-700' : 'bg-rose-100 text-rose-700'}">
								{summary.contribution_margin_pct.toFixed(1)}%
							</Badge>
						</div>
						<div class="flex items-center justify-between">
							<span class="text-sm text-slate-600">প্রতি অর্ডারে নেট আয়</span>
							<span class="font-bold {summary.order_count > 0 && summary.net_revenue / summary.order_count > 0 ? 'text-emerald-600' : 'text-rose-600'}">
								{summary.order_count > 0 ? formatTaka(Math.round(summary.net_revenue / summary.order_count)) : '৳০'}
							</span>
						</div>
					</div>
				</CardContent>
			</Card>
		</div>
	{/if}
</div>
