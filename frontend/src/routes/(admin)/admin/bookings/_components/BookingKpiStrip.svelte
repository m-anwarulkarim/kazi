<!--
  BookingKpiStrip.svelte
  Displays the 4 interactive executive KPI cards at the top of /admin/bookings:
  Today's Volume & Revenue, Awaiting Rider Queue, Food & Mart (30d), and
  Rides/Parcels/Services (30d). Clicking any card toggles the matching filter.
-->
<script lang="ts">
	import { TrendingUp, Bike, ShoppingBag, Car } from 'lucide-svelte';
	import { formatNumber } from '$lib/i18n/index.svelte.js';
	import { taka, type BookingsResponse, type KindFilter } from '../_lib/constants';

	interface Props {
		counts: BookingsResponse['counts'];
		isBn: boolean;
		activeDatePreset: string;
		assigned: '' | 'no' | 'yes';
		type: KindFilter;
		onToggleToday: () => void;
		onToggleUnassigned: () => void;
		onSetType: (next: KindFilter) => void;
	}

	let {
		counts,
		isBn,
		activeDatePreset,
		assigned,
		type,
		onToggleToday,
		onToggleUnassigned,
		onSetType
	}: Props = $props();

	let total30d = $derived(
		(counts.food || 0) + (counts.ride || 0) + (counts.parcel || 0) + (counts.service || 0)
	);
</script>

<div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
	<!-- Today's Volume & Revenue -->
	<button
		type="button"
		onclick={onToggleToday}
		class="text-left p-3.5 sm:p-4 rounded-2xl border bg-white dark:bg-slate-900 shadow-2xs hover:border-[#5B4DFF]/50 transition-all cursor-pointer {activeDatePreset ===
		'today'
			? 'border-[#5B4DFF] ring-1 ring-[#5B4DFF]/30'
			: 'border-slate-200/80 dark:border-slate-800'}"
	>
		<div class="flex items-center justify-between gap-2">
			<span class="text-[11px] font-bold text-slate-500 dark:text-slate-400">
				{isBn ? 'আজকের বুকিং ও আয়' : "Today's Bookings"}
			</span>
			<div class="w-8 h-8 rounded-xl bg-indigo-50 dark:bg-indigo-500/15 text-[#5B4DFF] dark:text-indigo-400 flex items-center justify-center shrink-0">
				<TrendingUp class="w-4 h-4" />
			</div>
		</div>
		<div class="mt-2 flex items-baseline gap-2 flex-wrap">
			<span class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white font-mono">
				{formatNumber(counts.today_total ?? 0)}
			</span>
			<span class="text-xs font-bold text-emerald-600 dark:text-emerald-400 font-mono">
				{taka(counts.today_revenue ?? 0)}
			</span>
		</div>
		<div class="text-[10px] text-slate-400 mt-1">
			{isBn ? `গত ৩০ দিনে মোট ${formatNumber(total30d)}টি` : `${formatNumber(total30d)} in last 30 days`}
		</div>
	</button>

	<!-- Awaiting Rider (Actionable Queue) -->
	<button
		type="button"
		onclick={onToggleUnassigned}
		class="text-left p-3.5 sm:p-4 rounded-2xl border bg-white dark:bg-slate-900 shadow-2xs transition-all cursor-pointer {assigned ===
		'no'
			? 'border-rose-500 ring-1 ring-rose-500/30 bg-rose-50/30 dark:bg-rose-950/20'
			: (counts.unassigned || 0) > 0
				? 'border-rose-200/90 dark:border-rose-900/50 hover:border-rose-400'
				: 'border-slate-200/80 dark:border-slate-800 hover:border-slate-300'}"
	>
		<div class="flex items-center justify-between gap-2">
			<span class="text-[11px] font-bold text-slate-500 dark:text-slate-400">
				{isBn ? 'রাইডার অপেক্ষমাণ' : 'Awaiting Rider'}
			</span>
			<div
				class="w-8 h-8 rounded-xl flex items-center justify-center shrink-0 {(counts.unassigned || 0) > 0
					? 'bg-rose-500/15 text-rose-600 dark:text-rose-400'
					: 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400'}"
			>
				<Bike class="w-4 h-4" />
			</div>
		</div>
		<div class="mt-2 flex items-center gap-2">
			<span
				class="text-xl sm:text-2xl font-black font-mono {(counts.unassigned || 0) > 0
					? 'text-rose-600 dark:text-rose-400'
					: 'text-emerald-600 dark:text-emerald-400'}"
			>
				{formatNumber(counts.unassigned || 0)}
			</span>
			{#if (counts.unassigned || 0) > 0}
				<span class="w-2 h-2 rounded-full bg-rose-500 animate-pulse"></span>
			{/if}
		</div>
		<div class="text-[10px] text-slate-400 mt-1">
			{(counts.unassigned || 0) > 0
				? isBn
					? 'ক্লিক করে দ্রুত রাইডার অ্যাসাইন করুন'
					: 'Click to filter & assign riders'
				: isBn
					? 'সব অ্যাক্টিভ বুকিংয়ে রাইডার যুক্ত'
					: 'All active bookings covered'}
		</div>
	</button>

	<!-- Food & Mart (30d) -->
	<button
		type="button"
		onclick={() => onSetType(type === 'food' ? 'all' : 'food')}
		class="text-left p-3.5 sm:p-4 rounded-2xl border bg-white dark:bg-slate-900 shadow-2xs hover:border-amber-400/70 transition-all cursor-pointer {type ===
		'food'
			? 'border-amber-500 ring-1 ring-amber-500/30'
			: 'border-slate-200/80 dark:border-slate-800'}"
	>
		<div class="flex items-center justify-between gap-2">
			<span class="text-[11px] font-bold text-slate-500 dark:text-slate-400">
				{isBn ? 'ফুড ও মার্ট (৩০ দিন)' : 'Food & Mart (30d)'}
			</span>
			<div class="w-8 h-8 rounded-xl bg-amber-500/10 text-amber-600 dark:text-amber-400 flex items-center justify-center shrink-0">
				<ShoppingBag class="w-4 h-4" />
			</div>
		</div>
		<div class="mt-2 text-xl sm:text-2xl font-black text-slate-900 dark:text-white font-mono">
			{formatNumber(counts.food || 0)}
		</div>
		<div class="text-[10px] text-slate-400 mt-1">
			{isBn ? 'রেস্টুরেন্ট, সুপারশপ ও ফার্মেসি' : 'Restaurants, Mart & Pharmacy'}
		</div>
	</button>

	<!-- Rides, Parcels & Services (30d) -->
	<button
		type="button"
		onclick={() =>
			onSetType(
				type === 'ride' ? 'parcel' : type === 'parcel' ? 'service' : type === 'service' ? 'all' : 'ride'
			)}
		class="text-left p-3.5 sm:p-4 rounded-2xl border bg-white dark:bg-slate-900 shadow-2xs hover:border-blue-400/70 transition-all cursor-pointer {type ===
			'ride' || type === 'parcel' || type === 'service'
			? 'border-blue-500 ring-1 ring-blue-500/30'
			: 'border-slate-200/80 dark:border-slate-800'}"
	>
		<div class="flex items-center justify-between gap-2">
			<span class="text-[11px] font-bold text-slate-500 dark:text-slate-400">
				{isBn ? 'রাইড, পার্সেল ও সার্ভিস (৩০ দিন)' : 'Rides, Parcels & Services (30d)'}
			</span>
			<div class="w-8 h-8 rounded-xl bg-blue-500/10 text-blue-600 dark:text-blue-400 flex items-center justify-center shrink-0">
				<Car class="w-4 h-4" />
			</div>
		</div>
		<div class="mt-2 text-xl sm:text-2xl font-black text-slate-900 dark:text-white font-mono">
			{formatNumber((counts.ride || 0) + (counts.parcel || 0) + (counts.service || 0))}
		</div>
		<div class="text-[10px] text-slate-400 mt-1 flex items-center gap-1.5 flex-wrap font-semibold">
			<span class="text-blue-600 dark:text-blue-400">{isBn ? 'রাইড' : 'Ride'}: {formatNumber(counts.ride || 0)}</span>
			<span>•</span>
			<span class="text-purple-600 dark:text-purple-400">{isBn ? 'পার্সেল' : 'Parcel'}: {formatNumber(counts.parcel || 0)}</span>
			<span>•</span>
			<span class="text-teal-600 dark:text-teal-400">{isBn ? 'সার্ভিস' : 'Services'}: {formatNumber(counts.service || 0)}</span>
		</div>
	</button>
</div>
