<script lang="ts">
	import { TrendingUp, Bike, ShoppingBag, Car, Users } from 'lucide-svelte';
	import { formatNumber, t } from '$lib/i18n/index.svelte.js';
	import { taka, type BookingCounts, type KindFilter } from '../_lib/constants';

	interface Props {
		counts: BookingCounts;
		isBn: boolean;
		activeDatePreset: string;
		dispatchState: string;
		type: KindFilter;
		onToggleToday: () => void;
		onToggleUnassigned: () => void;
		onSetType: (next: KindFilter) => void;
	}

	let {
		counts,
		isBn,
		activeDatePreset,
		dispatchState,
		type,
		onToggleToday,
		onToggleUnassigned,
		onSetType
	}: Props = $props();

	let total30d = $derived(
		(counts.food || 0) +
			(counts.group || 0) +
			(counts.sourcing || 0) +
			(counts.ride || 0) +
			(counts.parcel || 0) +
			(counts.service || 0)
	);
	let mobilityTotal = $derived((counts.ride || 0) + (counts.parcel || 0) + (counts.service || 0));
	let groupSourcingTotal = $derived((counts.group || 0) + (counts.sourcing || 0));
</script>

<div class="grid grid-cols-2 lg:grid-cols-5 gap-3.5">
	<!-- 1. Today's Volume & Revenue -->
	<button
		type="button"
		onclick={onToggleToday}
		class="text-left p-4 rounded-2xl border bg-card shadow-2xs hover:border-primary/50 transition-all cursor-pointer {activeDatePreset ===
		'today'
			? 'border-primary ring-1 ring-primary/30'
			: 'border-border'}"
	>
		<div class="flex items-center justify-between gap-2">
			<span class="text-[11px] font-bold text-muted-foreground">
				{t('ui_today_s_bookings')}
			</span>
			<div class="size-9 rounded-xl bg-primary/10 text-primary flex items-center justify-center shrink-0">
				<TrendingUp class="size-4" />
			</div>
		</div>
		<div class="mt-2 flex items-baseline gap-2 flex-wrap">
			<span class="text-xl font-black text-foreground font-mono">
				{formatNumber(counts.today_total ?? 0)}
			</span>
			<span class="text-xs font-bold text-emerald-600 dark:text-emerald-400 font-mono">
				{taka(counts.today_revenue ?? 0)}
			</span>
		</div>
		<div class="text-[10px] text-muted-foreground mt-1">
			{t('ui_in_last_30_days', { p0: total30d })}
		</div>
	</button>

	<!-- 2. Awaiting Rider Queue -->
	<button
		type="button"
		onclick={onToggleUnassigned}
		class="text-left p-4 rounded-2xl border bg-card shadow-2xs transition-all cursor-pointer {dispatchState ===
		'unassigned'
			? 'border-rose-500 ring-1 ring-rose-500/30 bg-rose-50/30 dark:bg-rose-950/20'
			: (counts.unassigned || 0) > 0
				? 'border-rose-200/90 dark:border-rose-900/50 hover:border-rose-400'
				: 'border-border hover:border-muted-foreground/40'}"
	>
		<div class="flex items-center justify-between gap-2">
			<span class="text-[11px] font-bold text-muted-foreground">
				{t('ui_awaiting_rider')}
			</span>
			<div
				class="size-9 rounded-xl flex items-center justify-center shrink-0 {(counts.unassigned || 0) > 0
					? 'bg-rose-500/15 text-rose-600 dark:text-rose-400'
					: 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400'}"
			>
				<Bike class="size-4" />
			</div>
		</div>
		<div class="mt-2 flex items-center gap-2">
			<span
				class="text-xl font-black font-mono {(counts.unassigned || 0) > 0
					? 'text-rose-600 dark:text-rose-400'
					: 'text-emerald-600 dark:text-emerald-400'}"
			>
				{formatNumber(counts.unassigned || 0)}
			</span>
			{#if (counts.unassigned || 0) > 0}
				<span class="w-2 h-2 rounded-full bg-rose-500 animate-pulse"></span>
			{/if}
		</div>
		<div class="text-[10px] text-muted-foreground mt-1 truncate">
			{(counts.unassigned || 0) > 0
				? t('ui_click_to_filter_assign_riders')
				: t('ui_all_active_bookings_covered')}
		</div>
	</button>

	<!-- 3. Store Orders (Food · Mart · Pharmacy · Retail) -->
	<button
		type="button"
		onclick={() => onSetType(type === 'order' ? 'all' : 'order')}
		class="text-left p-4 rounded-2xl border bg-card shadow-2xs hover:border-amber-400/70 transition-all cursor-pointer {['order', 'food', 'grocery_mart', 'pharmacy', 'retail'].includes(
			type
		)
			? 'border-amber-500 ring-1 ring-amber-500/30'
			: 'border-border'}"
	>
		<div class="flex items-center justify-between gap-2">
			<span class="text-[11px] font-bold text-muted-foreground">
				{isBn ? 'স্টোর অর্ডার (৩০ দিন)' : 'Store Orders (30d)'}
			</span>
			<div class="size-9 rounded-xl bg-amber-500/10 text-amber-600 dark:text-amber-400 flex items-center justify-center shrink-0">
				<ShoppingBag class="size-4" />
			</div>
		</div>
		<div class="mt-2 text-xl font-black text-foreground font-mono">
			{formatNumber(counts.food || 0)}
		</div>
		<div class="text-[10px] text-muted-foreground mt-1 truncate">
			Food · Mart {formatNumber(counts.grocery_mart || 0)} · Pharma {formatNumber(counts.pharmacy || 0)} · Retail {formatNumber(counts.retail || 0)}
		</div>
	</button>

	<!-- 4. Rides, Parcels & On-Demand Services -->
	<button
		type="button"
		onclick={() => onSetType(type === 'ride' ? 'all' : 'ride')}
		class="text-left p-4 rounded-2xl border bg-card shadow-2xs hover:border-blue-400/70 transition-all cursor-pointer {['ride', 'parcel', 'service'].includes(
			type
		)
			? 'border-blue-500 ring-1 ring-blue-500/30'
			: 'border-border'}"
	>
		<div class="flex items-center justify-between gap-2">
			<span class="text-[11px] font-bold text-muted-foreground">
				{isBn ? 'রাইড, পার্সেল ও সার্ভিস' : 'Mobility & Services'}
			</span>
			<div class="size-9 rounded-xl bg-blue-500/10 text-blue-600 dark:text-blue-400 flex items-center justify-center shrink-0">
				<Car class="size-4" />
			</div>
		</div>
		<div class="mt-2 text-xl font-black text-foreground font-mono">
			{formatNumber(mobilityTotal)}
		</div>
		<div class="text-[10px] text-muted-foreground mt-1 truncate">
			Ride: {formatNumber(counts.ride || 0)} · Parcel: {formatNumber(counts.parcel || 0)} · Services: {formatNumber(counts.service || 0)}
		</div>
	</button>

	<!-- 5. Group Orders & Verified Sourcing -->
	<button
		type="button"
		onclick={() => onSetType(type === 'group' ? 'all' : 'group')}
		class="col-span-2 lg:col-span-1 text-left p-4 rounded-2xl border bg-card shadow-2xs hover:border-violet-400/70 transition-all cursor-pointer {['group', 'sourcing'].includes(
			type
		)
			? 'border-violet-500 ring-1 ring-violet-500/30'
			: 'border-border'}"
	>
		<div class="flex items-center justify-between gap-2">
			<span class="text-[11px] font-bold text-muted-foreground">
				{isBn ? 'গ্রুপ ও সোর্সিং' : 'Group & Sourcing'}
			</span>
			<div class="size-9 rounded-xl bg-violet-500/10 text-violet-600 dark:text-violet-400 flex items-center justify-center shrink-0">
				<Users class="size-4" />
			</div>
		</div>
		<div class="mt-2 flex items-center gap-2">
			<span class="text-xl font-black text-foreground font-mono">
				{formatNumber(groupSourcingTotal)}
			</span>
			{#if (counts.group_overdue || 0) > 0}
				<span class="px-1.5 py-0.5 rounded-full bg-rose-500/15 text-rose-600 dark:text-rose-400 text-[9px] font-bold">
					{formatNumber(counts.group_overdue || 0)} overdue
				</span>
			{/if}
		</div>
		<div class="text-[10px] text-muted-foreground mt-1 truncate">
			Group: {formatNumber(counts.group || 0)} · Sourcing: {formatNumber(counts.sourcing || 0)}
		</div>
	</button>
</div>
