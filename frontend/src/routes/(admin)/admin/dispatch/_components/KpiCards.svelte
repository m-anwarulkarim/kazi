<script lang="ts">
	import { Radio } from 'lucide-svelte';
	import { formatDigits, isOrderTerminal, isParcelTerminal, isRideTerminal } from '../_lib/helpers';
	import type { DispatchOrder, DispatchParcel, DispatchRide, DispatchStats, StatusFilter, VerticalTab } from '../_lib/types';
	import { i18n } from '$lib/i18n/index.svelte.js';

	let isBn = $derived(i18n.isBangla);

	let {
		showMapPanel = $bindable(),
		fleetStatusFilter = $bindable(),
		activeTab = $bindable(),
		statusFilter = $bindable(),
		searchQuery = $bindable(),
		stats,
		orders,
		rides,
		parcels,
		offlineDriverCount
	}: {
		showMapPanel: boolean;
		fleetStatusFilter: 'all' | 'online' | 'busy' | 'offline';
		activeTab: VerticalTab;
		statusFilter: StatusFilter;
		searchQuery: string;
		stats: DispatchStats;
		orders: DispatchOrder[];
		rides: DispatchRide[];
		parcels: DispatchParcel[];
		offlineDriverCount: number;
	} = $props();

	// "Total" = jobs still in flight (the lists also carry recently finished ones).
	let activeOrders = $derived(orders.filter((o) => !isOrderTerminal(o)).length);
	let activeRides = $derived(rides.filter((r) => !isRideTerminal(r)).length);
	let activeParcels = $derived(parcels.filter((p) => !isParcelTerminal(p)).length);
</script>

<!-- 5 Clickable Live KPI Cards -->
<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3.5">
	<button
		type="button"
		onclick={() => {
			showMapPanel = !showMapPanel;
			if (showMapPanel) fleetStatusFilter = 'online';
		}}
		class="text-left rounded-2xl border p-4 transition-all cursor-pointer border-emerald-200/80 bg-emerald-50/50 hover:bg-emerald-50 dark:border-emerald-900/70 dark:bg-emerald-950/30 dark:hover:bg-emerald-950/50 {showMapPanel && fleetStatusFilter !== 'busy'
			? 'ring-2 ring-emerald-500 ring-offset-2 dark:ring-offset-slate-950 shadow-sm'
			: ''}"
	>
		<p class="text-[11px] font-bold text-emerald-700 dark:text-emerald-400 flex items-center gap-1">
			<Radio class="w-3.5 h-3.5 animate-pulse" /> {isBn ? "অনলাইন রাইডার" : "Online Riders"}
		</p>
		<p class="text-2xl font-black text-emerald-700 dark:text-emerald-300 font-mono mt-1">{formatDigits(stats.online_drivers)}</p>
		<p class="text-[10px] text-slate-500 dark:text-slate-400">
			{isBn ? `মোট: ${formatDigits(stats.total_drivers)} · অফলাইন: ${formatDigits(offlineDriverCount)}` : `Total: ${stats.total_drivers} · Offline: ${offlineDriverCount}`}
		</p>
	</button>

	<button
		type="button"
		onclick={() => {
			showMapPanel = !showMapPanel;
			if (showMapPanel) fleetStatusFilter = 'busy';
		}}
		class="text-left rounded-2xl border p-4 transition-all cursor-pointer border-amber-200/80 bg-amber-50/50 hover:bg-amber-50 dark:border-amber-900/70 dark:bg-amber-950/30 dark:hover:bg-amber-950/50 {showMapPanel && fleetStatusFilter === 'busy'
			? 'ring-2 ring-amber-500 ring-offset-2 dark:ring-offset-slate-950 shadow-sm'
			: ''}"
	>
		<p class="text-[11px] font-bold text-amber-700 dark:text-amber-400">{isBn ? 'ব্যস্ত রাইডার' : 'Busy Riders'}</p>
		<p class="text-2xl font-black text-amber-700 dark:text-amber-300 font-mono mt-1">{formatDigits(stats.busy_drivers)}</p>
		<p class="text-[10px] text-slate-500 dark:text-slate-400">{isBn ? 'ট্রিপ/ডেলিভারিতে আছে' : 'On trip / delivery'}</p>
	</button>

	<button
		type="button"
		onclick={() => {
			activeTab = 'orders';
			statusFilter = 'unassigned';
			searchQuery = '';
		}}
		class="text-left rounded-2xl border p-4 transition-all cursor-pointer border-slate-200 bg-white hover:border-[#5B4DFF]/50 dark:border-slate-800 dark:bg-slate-900 dark:hover:border-[#5B4DFF]/60 {activeTab === 'orders' && statusFilter === 'unassigned' && !searchQuery
			? 'ring-2 ring-[#5B4DFF] ring-offset-2 dark:ring-offset-slate-950 shadow-sm'
			: ''}"
	>
		<p class="text-[11px] font-bold text-slate-600 dark:text-slate-300">{isBn ? 'অ্যাসাইন বাকি অর্ডার' : 'Unassigned Orders'}</p>
		<p class="text-2xl font-black text-[#5B4DFF] dark:text-indigo-400 font-mono mt-1">{formatDigits(stats.unassigned_orders)}</p>
		<p class="text-[10px] text-slate-500 dark:text-slate-400">{isBn ? `চলমান: ${formatDigits(activeOrders)}` : `In flight: ${activeOrders}`}</p>
	</button>

	<button
		type="button"
		onclick={() => {
			activeTab = 'rides';
			statusFilter = 'unassigned';
			searchQuery = '';
		}}
		class="text-left rounded-2xl border p-4 transition-all cursor-pointer border-slate-200 bg-white hover:border-indigo-400 dark:border-slate-800 dark:bg-slate-900 dark:hover:border-indigo-500 {activeTab === 'rides' && statusFilter === 'unassigned' && !searchQuery
			? 'ring-2 ring-indigo-500 ring-offset-2 dark:ring-offset-slate-950 shadow-sm'
			: ''}"
	>
		<p class="text-[11px] font-bold text-slate-600 dark:text-slate-300">{isBn ? 'অ্যাসাইন বাকি রাইড' : 'Unassigned Rides'}</p>
		<p class="text-2xl font-black text-indigo-600 dark:text-indigo-400 font-mono mt-1">{formatDigits(stats.unassigned_rides)}</p>
		<p class="text-[10px] text-slate-500 dark:text-slate-400">{isBn ? `চলমান: ${formatDigits(activeRides)}` : `In flight: ${activeRides}`}</p>
	</button>

	<button
		type="button"
		onclick={() => {
			activeTab = 'parcels';
			statusFilter = 'unassigned';
			searchQuery = '';
		}}
		class="text-left rounded-2xl border p-4 transition-all cursor-pointer border-slate-200 bg-white hover:border-rose-400 dark:border-slate-800 dark:bg-slate-900 dark:hover:border-rose-500 {activeTab === 'parcels' && statusFilter === 'unassigned' && !searchQuery
			? 'ring-2 ring-rose-500 ring-offset-2 dark:ring-offset-slate-950 shadow-sm'
			: ''}"
	>
		<p class="text-[11px] font-bold text-slate-600 dark:text-slate-300">{isBn ? 'অ্যাসাইন বাকি পার্সেল' : 'Unassigned Parcels'}</p>
		<p class="text-2xl font-black text-rose-600 dark:text-rose-400 font-mono mt-1">{formatDigits(stats.unassigned_parcels)}</p>
		<p class="text-[10px] text-slate-500 dark:text-slate-400">{isBn ? `চলমান: ${formatDigits(activeParcels)}` : `In flight: ${activeParcels}`}</p>
	</button>
</div>
