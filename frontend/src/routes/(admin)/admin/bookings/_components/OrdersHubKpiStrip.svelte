<script lang="ts">
	import { TrendingUp, Bike, AlertTriangle, ShoppingBag, Layers } from 'lucide-svelte';
	import { formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import type { KindTab, OrdersHubSummary } from '../_lib/orders-hub.svelte';

	interface Props {
		counts: OrdersHubSummary;
		activeDatePreset: string;
		dispatchState: string;
		kind: KindTab;
		onToggleToday: () => void;
		onToggleUnassigned: () => void;
		onToggleOverdue: () => void;
		onSetKind: (next: KindTab) => void;
	}

	let {
		counts,
		activeDatePreset,
		dispatchState,
		kind,
		onToggleToday,
		onToggleUnassigned,
		onToggleOverdue,
		onSetKind
	}: Props = $props();

	const storeTotal = $derived(
		(counts.food ?? 0) +
			(counts.grocery_mart ?? 0) +
			(counts.pharmacy ?? 0) +
			(counts.retail ?? 0)
	);
	const otherTotal = $derived(
		(counts.group ?? 0) +
			(counts.sourcing ?? 0) +
			(counts.ride ?? 0) +
			(counts.parcel ?? 0) +
			(counts.service ?? 0)
	);
	const unassignedCount = $derived(counts.unassigned ?? 0);
	const overdueCount = $derived(counts.overdue ?? 0);
	const isStoreKind = $derived(
		kind === 'food' || kind === 'grocery_mart' || kind === 'pharmacy' || kind === 'retail'
	);
	const isOtherKind = $derived(
		kind === 'group' || kind === 'sourcing' || kind === 'ride' || kind === 'parcel' || kind === 'service'
	);
</script>

<div class="grid grid-cols-2 lg:grid-cols-5 gap-3 sm:gap-4">
	<!-- 1. Today's Volume & Revenue -->
	<button
		type="button"
		onclick={onToggleToday}
		class="text-left p-3.5 sm:p-4 rounded-2xl border bg-card shadow-2xs hover:border-primary/50 transition-all cursor-pointer {activeDatePreset ===
		'today'
			? 'border-primary ring-1 ring-primary/30'
			: 'border-border'}"
	>
		<div class="flex items-center justify-between gap-2">
			<span class="text-[11px] font-bold text-muted-foreground">Today's Volume</span>
			<div class="size-9 rounded-xl bg-primary/10 text-primary flex items-center justify-center shrink-0">
				<TrendingUp class="size-4" />
			</div>
		</div>
		<div class="mt-2 flex items-baseline gap-2 flex-wrap">
			<span class="text-xl sm:text-2xl font-black text-foreground font-mono">
				{formatNumber(counts.today_total ?? 0)}
			</span>
			<span class="text-xs font-bold text-emerald-600 dark:text-emerald-400 font-mono">
				{formatPrice((counts.today_revenue ?? 0) / 100, counts.today_currency)}
			</span>
		</div>
		<p class="mt-1 text-[10px] font-medium text-muted-foreground">Click to filter Today</p>
	</button>

	<!-- 2. Awaiting Rider Queue -->
	<button
		type="button"
		onclick={onToggleUnassigned}
		class="text-left p-3.5 sm:p-4 rounded-2xl border bg-card shadow-2xs hover:border-rose-500/50 transition-all cursor-pointer {dispatchState ===
		'unassigned'
			? 'border-rose-500 ring-1 ring-rose-500/30 bg-rose-500/[0.04]'
			: unassignedCount > 0
				? 'border-rose-500/30'
				: 'border-border'}"
	>
		<div class="flex items-center justify-between gap-2">
			<span class="text-[11px] font-bold text-muted-foreground">Awaiting Rider</span>
			<div
				class="size-9 rounded-xl flex items-center justify-center shrink-0 {unassignedCount > 0
					? 'bg-rose-500/15 text-rose-600 dark:text-rose-400'
					: 'bg-muted text-muted-foreground'}"
			>
				<Bike class="size-4" />
			</div>
		</div>
		<div class="mt-2 flex items-center gap-2">
			<span
				class="text-xl sm:text-2xl font-black font-mono {unassignedCount > 0
					? 'text-rose-600 dark:text-rose-400'
					: 'text-foreground'}"
			>
				{formatNumber(unassignedCount)}
			</span>
			{#if unassignedCount > 0}
				<span class="inline-flex items-center gap-1 rounded-full bg-rose-500/15 px-2 py-0.5 text-[10px] font-bold text-rose-600 dark:text-rose-400">
					<span class="size-1.5 rounded-full bg-rose-500 animate-pulse"></span>
					Queue
				</span>
			{/if}
		</div>
		<p class="mt-1 text-[10px] font-medium text-muted-foreground">Needs rider dispatch</p>
	</button>

	<!-- 3. Overdue / SLA Alerts -->
	<button
		type="button"
		onclick={onToggleOverdue}
		class="text-left p-3.5 sm:p-4 rounded-2xl border bg-card shadow-2xs hover:border-amber-500/50 transition-all cursor-pointer {dispatchState ===
		'overdue'
			? 'border-amber-500 ring-1 ring-amber-500/30 bg-amber-500/[0.04]'
			: overdueCount > 0
				? 'border-amber-500/30'
				: 'border-border'}"
	>
		<div class="flex items-center justify-between gap-2">
			<span class="text-[11px] font-bold text-muted-foreground">Overdue / SLA</span>
			<div
				class="size-9 rounded-xl flex items-center justify-center shrink-0 {overdueCount > 0
					? 'bg-amber-500/15 text-amber-600 dark:text-amber-400'
					: 'bg-muted text-muted-foreground'}"
			>
				<AlertTriangle class="size-4" />
			</div>
		</div>
		<div class="mt-2 flex items-center gap-2">
			<span
				class="text-xl sm:text-2xl font-black font-mono {overdueCount > 0
					? 'text-amber-600 dark:text-amber-400'
					: 'text-foreground'}"
			>
				{formatNumber(overdueCount)}
			</span>
			{#if overdueCount > 0}
				<span class="rounded-full bg-amber-500/15 px-2 py-0.5 text-[10px] font-bold text-amber-700 dark:text-amber-300">
					&gt; 30m
				</span>
			{/if}
		</div>
		<p class="mt-1 text-[10px] font-medium text-muted-foreground">Unassigned &amp; overdue</p>
	</button>

	<!-- 4. Store Orders -->
	<button
		type="button"
		onclick={() => onSetKind(kind === 'food' ? 'all' : 'food')}
		class="text-left p-3.5 sm:p-4 rounded-2xl border bg-card shadow-2xs hover:border-amber-500/40 transition-all cursor-pointer {isStoreKind
			? 'border-amber-500 ring-1 ring-amber-500/25'
			: 'border-border'}"
	>
		<div class="flex items-center justify-between gap-2">
			<span class="text-[11px] font-bold text-muted-foreground">Store Orders (30d)</span>
			<div class="size-9 rounded-xl bg-amber-500/10 text-amber-600 dark:text-amber-400 flex items-center justify-center shrink-0">
				<ShoppingBag class="size-4" />
			</div>
		</div>
		<div class="mt-2 text-xl sm:text-2xl font-black text-foreground font-mono">
			{formatNumber(storeTotal)}
		</div>
		<p class="mt-1 text-[10px] font-semibold text-muted-foreground truncate">
			Food {formatNumber(counts.food ?? 0)} · Groc {formatNumber(counts.grocery_mart ?? 0)} · Pharm {formatNumber(counts.pharmacy ?? 0)} · Ret {formatNumber(counts.retail ?? 0)}
		</p>
	</button>

	<!-- 5. Mobility, Group & Sourcing -->
	<button
		type="button"
		onclick={() => onSetKind(kind === 'ride' ? 'all' : 'ride')}
		class="text-left p-3.5 sm:p-4 rounded-2xl border bg-card shadow-2xs hover:border-indigo-500/40 transition-all cursor-pointer col-span-2 lg:col-span-1 {isOtherKind
			? 'border-indigo-500 ring-1 ring-indigo-500/25'
			: 'border-border'}"
	>
		<div class="flex items-center justify-between gap-2">
			<span class="text-[11px] font-bold text-muted-foreground">Mobility, Group &amp; Sourcing</span>
			<div class="size-9 rounded-xl bg-indigo-500/10 text-indigo-600 dark:text-indigo-400 flex items-center justify-center shrink-0">
				<Layers class="size-4" />
			</div>
		</div>
		<div class="mt-2 text-xl sm:text-2xl font-black text-foreground font-mono">
			{formatNumber(otherTotal)}
		</div>
		<p class="mt-1 text-[10px] font-semibold text-muted-foreground truncate">
			Grp {formatNumber(counts.group ?? 0)} · Src {formatNumber(counts.sourcing ?? 0)} · Ride {formatNumber(counts.ride ?? 0)} · Prc {formatNumber(counts.parcel ?? 0)} · Svc {formatNumber(counts.service ?? 0)}
		</p>
	</button>
</div>
