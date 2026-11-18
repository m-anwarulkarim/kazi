<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { BarChart3, TrendingUp, ShoppingCart, Clock, Users, ArrowUpRight, ArrowDownRight } from 'lucide-svelte';

	let loading = $state(true);
	let summary = $state<any>(null);
	let topItems = $state<any[]>([]);
	let revenueChart = $state<any[]>([]);
	let peakHours = $state<any[]>([]);
	let chartDays = $state(30);

	function paisa(amount: number): string {
		return '৳' + (amount / 100).toLocaleString('bn-BD', { minimumFractionDigits: 0 });
	}

	async function loadAll() {
		loading = true;
		try {
			const [sRes, tRes, rRes, pRes] = await Promise.all([
				api.get<any>('/restaurants/my/analytics'),
				api.get<any[]>('/restaurants/my/analytics/top-items?days=' + chartDays),
				api.get<any[]>('/restaurants/my/analytics/revenue-chart?days=' + chartDays),
				api.get<any[]>('/restaurants/my/analytics/peak-hours?days=' + chartDays)
			]);
			if (sRes.success) summary = sRes.data;
			if (tRes.success) topItems = tRes.data || [];
			if (rRes.success) revenueChart = rRes.data || [];
			if (pRes.success) peakHours = pRes.data || [];
		} catch {
			toast.error('অ্যানালিটিক্স লোড করতে সমস্যা');
		} finally {
			loading = false;
		}
	}

	onMount(loadAll);

	let maxRevenue = $derived(Math.max(...revenueChart.map((r: any) => r.revenue), 1));
	let maxPeakOrders = $derived(Math.max(...peakHours.map((h: any) => h.order_count), 1));
</script>

<div class="space-y-6">
	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-xl font-black text-slate-900">অ্যানালিটিক্স</h1>
			<p class="text-sm text-slate-500 mt-1">বিক্রি, রেভিনিউ ও পারফরম্যান্স ড্যাশবোর্ড</p>
		</div>
		<select bind:value={chartDays} onchange={() => loadAll()}
			class="text-xs px-3 py-1.5 rounded-lg border border-slate-200 bg-white font-bold text-slate-700">
			<option value={7}>গত ৭ দিন</option>
			<option value={30}>গত ৩০ দিন</option>
			<option value={90}>গত ৯০ দিন</option>
		</select>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-20">
			<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
		</div>
	{:else if summary}
		<!-- KPI Cards -->
		<div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
			{#each [
				{ label: 'আজকের অর্ডার', value: summary.today_orders, icon: ShoppingCart, color: 'text-blue-600 bg-blue-50' },
				{ label: 'আজকের রেভিনিউ', value: paisa(summary.today_revenue), icon: TrendingUp, color: 'text-emerald-600 bg-emerald-50' },
				{ label: 'এই মাসের অর্ডার', value: summary.month_orders, icon: BarChart3, color: 'text-purple-600 bg-purple-50' },
				{ label: 'এই মাসের রেভিনিউ', value: paisa(summary.month_revenue), icon: TrendingUp, color: 'text-amber-600 bg-amber-50' }
			] as kpi}
				<div class="bg-white rounded-2xl border border-slate-200 p-4 space-y-2">
					<div class="flex items-center justify-between">
						<span class="text-[11px] font-bold text-slate-500">{kpi.label}</span>
						<div class="w-8 h-8 rounded-xl {kpi.color} flex items-center justify-center">
							<kpi.icon class="w-4 h-4" />
						</div>
					</div>
					<p class="text-xl font-black text-slate-900">{kpi.value}</p>
				</div>
			{/each}
		</div>

		<!-- Secondary Stats -->
		<div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
			<div class="bg-white rounded-xl border border-slate-200 p-3 text-center">
				<p class="text-[11px] text-slate-500 font-medium">গড় অর্ডার ভ্যালু</p>
				<p class="text-lg font-black text-slate-900">{paisa(summary.today_avg_order)}</p>
			</div>
			<div class="bg-white rounded-xl border border-slate-200 p-3 text-center">
				<p class="text-[11px] text-slate-500 font-medium">এই সপ্তাহ</p>
				<p class="text-lg font-black text-slate-900">{summary.week_orders} অর্ডার</p>
			</div>
			<div class="bg-white rounded-xl border border-slate-200 p-3 text-center">
				<p class="text-[11px] text-slate-500 font-medium">সর্বমোট অর্ডার</p>
				<p class="text-lg font-black text-slate-900">{summary.total_orders}</p>
			</div>
			<div class="bg-white rounded-xl border border-slate-200 p-3 text-center">
				<p class="text-[11px] text-slate-500 font-medium">সর্বমোট রেভিনিউ</p>
				<p class="text-lg font-black text-slate-900">{paisa(summary.total_revenue)}</p>
			</div>
		</div>

		<!-- Revenue Chart (Bar) -->
		{#if revenueChart.length > 0}
			<div class="bg-white rounded-2xl border border-slate-200 p-5">
				<h3 class="text-sm font-bold text-slate-800 mb-4">রেভিনিউ চার্ট</h3>
				<div class="flex items-end gap-2 h-48 overflow-x-auto pb-1">
					{#each revenueChart as point}
						{@const pct = Math.max(Math.round((point.revenue / maxRevenue) * 100), 6)}
						<div class="flex flex-col items-center justify-end gap-1 min-w-[36px] flex-1 h-full">
							<span class="text-[9px] text-slate-500 font-mono whitespace-nowrap">{paisa(point.revenue)}</span>
							<div class="w-full flex-1 flex items-end">
								<div class="w-full bg-gradient-to-t from-[#5B4DFF] to-indigo-400 rounded-t-md transition-all" style="height: {pct}%"></div>
							</div>
							<span class="text-[9px] text-slate-400 truncate">{point.date.slice(5)}</span>
						</div>
					{/each}
				</div>
			</div>
		{/if}

		<!-- Top Items & Peak Hours -->
		<div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
			{#if topItems.length > 0}
				<div class="bg-white rounded-2xl border border-slate-200 p-5">
					<h3 class="text-sm font-bold text-slate-800 mb-3">টপ সেলিং আইটেম</h3>
					<div class="space-y-2">
						{#each topItems.slice(0, 10) as item, i}
							<div class="flex items-center justify-between py-1.5">
								<div class="flex items-center gap-2">
									<span class="w-5 h-5 rounded-full bg-[#5B4DFF]/10 text-[#5B4DFF] text-[10px] font-bold flex items-center justify-center">{i + 1}</span>
									<span class="text-xs font-medium text-slate-700">{item.product_name}</span>
								</div>
								<div class="text-right">
									<span class="text-xs font-bold text-slate-900">{item.quantity}x</span>
									<span class="text-[10px] text-slate-400 ml-1">{paisa(item.revenue)}</span>
								</div>
							</div>
						{/each}
					</div>
				</div>
			{/if}

			{#if peakHours.length > 0}
				<div class="bg-white rounded-2xl border border-slate-200 p-5">
					<h3 class="text-sm font-bold text-slate-800 mb-3">পিক আওয়ার</h3>
					<div class="space-y-1.5">
						{#each peakHours as ph}
							{@const pct = (ph.order_count / maxPeakOrders) * 100}
							<div class="flex items-center gap-2">
								<span class="text-[10px] text-slate-500 w-10 font-mono">{String(ph.hour).padStart(2, '0')}:00</span>
								<div class="flex-1 h-5 bg-slate-100 rounded-full overflow-hidden">
									<div class="h-full bg-gradient-to-r from-[#5B4DFF] to-indigo-400 rounded-full transition-all" style="width: {pct}%"></div>
								</div>
								<span class="text-[10px] font-bold text-slate-700 w-6 text-right">{ph.order_count}</span>
							</div>
						{/each}
					</div>
				</div>
			{/if}
		</div>
	{/if}
</div>
