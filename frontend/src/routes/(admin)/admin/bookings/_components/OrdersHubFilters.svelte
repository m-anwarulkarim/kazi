<script lang="ts">
	import {
		Search,
		X,
		Calendar,
		SlidersHorizontal,
		Store,
		Bike,
		CreditCard,
		Wallet,
		Globe2,
		MapPin,
		Tag,
		RefreshCw,
		RotateCcw,
		Archive,
		ShoppingBag,
		Users,
		Sparkles,
		Car,
		Package,
		Flame,
		AlarmClock
	} from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import * as Popover from '$lib/components/ui/popover/index.js';
	import FilterDropdown, { type FilterOption } from '$lib/components/admin/FilterDropdown.svelte';
	import PresenceAvatars from '$lib/components/shared/PresenceAvatars.svelte';
	import { presence } from '$lib/stores/presence.svelte';
	import { formatNumber, t } from '$lib/i18n/index.svelte.js';
	import { SERVICE_VERTICALS, type KindCounts, type KindFilter } from '../_lib/constants';

	interface Props {
		isBn: boolean;
		loading: boolean;
		type: KindFilter;
		verticalFilter: string;
		statusFilter: string;
		dispatchState: string;
		paymentMethod: string;
		paymentStatus: string;
		merchantId: string;
		driverId: string;
		countryCode: string;
		zoneId: string;
		city: string;
		minAmountMajor: string;
		maxAmountMajor: string;
		hasPromo: string;
		splitMode: string;
		groupOverdue: boolean;
		groupAtRisk: boolean;
		q: string;
		dateFrom: string;
		dateTo: string;
		showArchived: boolean;
		sort: 'newest' | 'oldest' | 'amount_desc' | 'amount_asc';
		activeDatePreset: string;
		hasActiveFilters: boolean;
		kindCounts?: KindCounts;
		statusCounts?: Record<string, number>;
		merchantOptions: FilterOption[];
		driverOptions: FilterOption[];
		zoneOptions: FilterOption[];
		onTypeChange: (next: KindFilter) => void;
		onStatusChange: (next: string) => void;
		onSearchInput: (val: string) => void;
		onDatePreset: (preset: 'all' | 'today' | '7d' | '30d') => void;
		onDateChange: (from: string, to: string) => void;
		onFilterPatch: (patch: Record<string, any>) => void;
		onRefresh: () => void;
		onResetAll: () => void;
	}

	let {
		isBn,
		loading,
		type,
		verticalFilter,
		statusFilter,
		dispatchState,
		paymentMethod,
		paymentStatus,
		merchantId,
		driverId,
		countryCode,
		zoneId,
		city,
		minAmountMajor,
		maxAmountMajor,
		hasPromo,
		splitMode,
		groupOverdue,
		groupAtRisk,
		q,
		dateFrom,
		dateTo,
		showArchived,
		sort,
		activeDatePreset,
		hasActiveFilters,
		kindCounts,
		statusCounts = {},
		merchantOptions,
		driverOptions,
		zoneOptions,
		onTypeChange,
		onStatusChange,
		onSearchInput,
		onDatePreset,
		onDateChange,
		onFilterPatch,
		onRefresh,
		onResetAll
	}: Props = $props();

	let advancedOpen = $state(false);

	const kindTabs = $derived([
		{ id: 'all' as KindFilter, label: isBn ? 'সব' : 'All', icon: Sparkles, count: kindCounts?.all },
		{ id: 'order' as KindFilter, label: isBn ? 'সব স্টোর' : 'All Stores', icon: Store, count: kindCounts?.order },
		{ id: 'food' as KindFilter, label: isBn ? 'ফুড' : 'Food', icon: ShoppingBag, count: kindCounts?.food },
		{ id: 'grocery_mart' as KindFilter, label: isBn ? 'গ্রোসারি' : 'Grocery', icon: ShoppingBag, count: kindCounts?.grocery_mart },
		{ id: 'pharmacy' as KindFilter, label: isBn ? 'ফার্মেসি' : 'Pharmacy', icon: ShoppingBag, count: kindCounts?.pharmacy },
		{ id: 'retail' as KindFilter, label: isBn ? 'রিটেইল' : 'Retail', icon: Store, count: kindCounts?.retail },
		{ id: 'group' as KindFilter, label: isBn ? 'গ্রুপ অর্ডার' : 'Group Orders', icon: Users, count: kindCounts?.group },
		{ id: 'sourcing' as KindFilter, label: isBn ? 'সোর্সিং' : 'Sourcing', icon: Globe2, count: kindCounts?.sourcing },
		{ id: 'ride' as KindFilter, label: t('ride'), icon: Car, count: kindCounts?.ride },
		{ id: 'parcel' as KindFilter, label: t('parcel'), icon: Package, count: kindCounts?.parcel },
		{ id: 'service' as KindFilter, label: t('ui_services_2'), icon: Sparkles, count: kindCounts?.service }
	]);

	const statusTabs = $derived.by(() => {
		if (type === 'group') {
			return [
				{ id: '', label: isBn ? 'সব' : 'All' },
				{ id: 'open', label: isBn ? 'ওপেন' : 'Open' },
				{ id: 'locked', label: isBn ? 'লকড' : 'Locked' },
				{ id: 'submitted', label: isBn ? 'সাবমিটেড' : 'Submitted' },
				{ id: 'completed', label: isBn ? 'সম্পন্ন' : 'Completed' },
				{ id: 'cancelled', label: isBn ? 'বাতিল' : 'Cancelled' }
			];
		}
		if (type === 'sourcing') {
			return [
				{ id: '', label: isBn ? 'সব' : 'All' },
				{ id: 'quoted', label: 'Quoted' },
				{ id: 'advance_paid', label: 'Advance Paid' },
				{ id: 'purchasing', label: 'Purchasing' },
				{ id: 'inbound_transit', label: 'Inbound Transit' },
				{ id: 'arrived_hub', label: 'Arrived Hub' },
				{ id: 'out_for_delivery', label: 'Out for Delivery' },
				{ id: 'delivered', label: 'Delivered' },
				{ id: 'cancelled', label: 'Cancelled' }
			];
		}
		return [
			{ id: '', label: isBn ? 'সব স্ট্যাটাস' : 'All Statuses' },
			{ id: 'placed', label: isBn ? 'নতুন / প্লেসড' : 'New / Placed' },
			{ id: 'confirmed', label: isBn ? 'কনফার্মড' : 'Confirmed' },
			{ id: 'preparing', label: isBn ? 'প্রস্তুত হচ্ছে' : 'Preparing' },
			{ id: 'ready', label: isBn ? 'পিকআপ রেডি' : 'Ready for Pickup' },
			{ id: 'assigned', label: isBn ? 'রাইডার অ্যাসাইনড' : 'Rider Assigned' },
			{ id: 'picked_up', label: isBn ? 'পিকআপ হয়েছে' : 'Picked Up' },
			{ id: 'in_transit', label: isBn ? 'পথে আছে' : 'In Transit' },
			{ id: 'delivered', label: isBn ? 'ডেলিভারড' : 'Delivered' },
			{ id: 'cancelled', label: isBn ? 'বাতিল' : 'Cancelled' },
			{ id: 'refunded', label: isBn ? 'রিফান্ডেড' : 'Refunded' }
		];
	});

	const dispatchOptions: FilterOption[] = [
		{ value: 'unassigned', label: 'Awaiting Rider / Unassigned', dotColor: 'rose' },
		{ value: 'assigned', label: 'Rider Assigned', dotColor: 'emerald' },
		{ value: 'overdue', label: 'Overdue SLA (>15m)', dotColor: 'amber' },
		{ value: 'scheduled', label: 'Scheduled Order', dotColor: 'indigo' },
		{ value: 'instant', label: 'Instant On-Demand', dotColor: 'slate' }
	];

	const paymentMethodOptions: FilterOption[] = [
		{ value: 'cod', label: 'Cash on Delivery (COD)', dotColor: 'amber' },
		{ value: 'bkash', label: 'bKash', dotColor: 'rose' },
		{ value: 'nagad', label: 'Nagad', dotColor: 'amber' },
		{ value: 'rocket', label: 'Rocket', dotColor: 'indigo' },
		{ value: 'wallet', label: 'KAZI Wallet', dotColor: 'emerald' },
		{ value: 'card', label: 'Card / Online Gateway', dotColor: 'indigo' },
		{ value: 'manual_bank', label: 'Bank Transfer', dotColor: 'slate' }
	];

	const paymentStatusOptions: FilterOption[] = [
		{ value: 'paid', label: 'Paid', dotColor: 'emerald' },
		{ value: 'pending', label: 'Pending / Unpaid', dotColor: 'amber' },
		{ value: 'partial_advance', label: 'Partial Advance Paid', dotColor: 'indigo' },
		{ value: 'refunded', label: 'Refunded', dotColor: 'rose' }
	];

	const countryOptions: FilterOption[] = [
		{ value: 'BD', label: 'Bangladesh (BD)', badge: 'BDT' },
		{ value: 'GB', label: 'United Kingdom (GB)', badge: 'GBP' },
		{ value: 'US', label: 'United States (US)', badge: 'USD' },
		{ value: 'AE', label: 'UAE (AE)', badge: 'AED' },
		{ value: 'SA', label: 'Saudi Arabia (SA)', badge: 'SAR' }
	];

	const promoOptions: FilterOption[] = [
		{ value: '1', label: 'Promo / Discount Applied', dotColor: 'emerald' },
		{ value: '0', label: 'No Promo Applied', dotColor: 'slate' }
	];

	const splitOptions: FilterOption[] = [
		{ value: 'single', label: 'Single Payer', dotColor: 'indigo' },
		{ value: 'equal', label: 'Equal Split', dotColor: 'emerald' },
		{ value: 'per_item', label: 'Per Item Split', dotColor: 'amber' }
	];

	const sortOptions: FilterOption[] = [
		{ value: 'newest', label: 'Newest First' },
		{ value: 'oldest', label: 'Oldest First' },
		{ value: 'amount_desc', label: 'Amount: High → Low' },
		{ value: 'amount_asc', label: 'Amount: Low → High' }
	];

	const serviceVerticalOptions = $derived<FilterOption[]>(
		SERVICE_VERTICALS.map((sv) => ({ value: sv.v, label: isBn && sv.bn ? sv.bn : sv.en }))
	);

	const advancedCount = $derived(
		[
			paymentMethod !== '',
			paymentStatus !== '',
			countryCode !== '',
			zoneId !== '',
			city.trim() !== '',
			minAmountMajor.trim() !== '',
			maxAmountMajor.trim() !== '',
			hasPromo !== '',
			splitMode !== '',
			verticalFilter !== '',
			sort !== 'newest'
		].filter(Boolean).length
	);
</script>

<Card class="rounded-2xl border-border bg-card shadow-xs">
	<CardContent class="p-3.5 sm:p-4 space-y-3">
		<!-- Row 1: Vertical / Kind Segmented Pills + Archived/Trash Toggle -->
		<div class="flex items-center justify-between gap-2 overflow-x-auto pb-0.5">
			<div class="flex items-center gap-1.5 min-w-max" role="tablist" aria-label="Order Verticals">
				{#each kindTabs as kt (kt.id)}
					{@const active = type === kt.id && !showArchived}
					{@const KtIcon = kt.icon}
					<button
						type="button"
						role="tab"
						aria-selected={active}
						onclick={() => onTypeChange(kt.id)}
						class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all inline-flex items-center gap-1.5 cursor-pointer {active
							? 'bg-primary text-white shadow-xs'
							: 'bg-muted/70 hover:bg-muted text-muted-foreground hover:text-foreground'}"
					>
						<KtIcon class="w-3.5 h-3.5 shrink-0" />
						<span>{kt.label}</span>
						{#if kt.count !== undefined}
							<span
								class="text-[10px] font-mono px-1.5 rounded-full {active
									? 'bg-white/20 text-white'
									: 'bg-background/80 text-muted-foreground'}"
							>
								{formatNumber(kt.count)}
							</span>
						{/if}
					</button>
				{/each}
			</div>

			<button
				type="button"
				onclick={() => onFilterPatch({ showArchived: !showArchived })}
				class="shrink-0 px-3 py-1.5 rounded-xl text-xs font-bold border transition-all inline-flex items-center gap-1.5 cursor-pointer {showArchived
					? 'bg-amber-500 text-white border-amber-500 shadow-xs'
					: 'bg-card border-border text-muted-foreground hover:text-foreground'}"
			>
				<Archive class="w-3.5 h-3.5" />
				<span>{type === 'group' ? 'Trash' : t('archived')}</span>
			</button>
		</div>

		<!-- Row 2: Context-Aware Status Pipeline Tabs -->
		<div class="flex items-center gap-1.5 overflow-x-auto py-0.5 border-y border-border/60">
			{#each statusTabs as st (st.id)}
				{@const active = statusFilter === st.id && !groupOverdue && !groupAtRisk}
				{@const cnt = st.id ? statusCounts[st.id] : undefined}
				<button
					type="button"
					onclick={() => onStatusChange(st.id)}
					class="px-2.5 py-1.5 rounded-lg text-[11px] font-bold transition-colors shrink-0 inline-flex items-center gap-1.5 cursor-pointer {active
						? 'bg-[#5B4DFF] text-white shadow-2xs'
						: 'text-muted-foreground hover:bg-muted hover:text-foreground'}"
				>
					<span>{st.label}</span>
					{#if cnt !== undefined}
						<span class="text-[10px] font-mono px-1.5 rounded-full {active ? 'bg-white/20 text-white' : 'bg-muted text-muted-foreground'}">
							{formatNumber(cnt)}
						</span>
					{/if}
					{#if st.id}
						<PresenceAvatars users={presence.othersOnTab('/admin/bookings', st.id.toUpperCase())} size="xs" max={2} />
					{/if}
				</button>
			{/each}

			{#if type === 'group'}
				<button
					type="button"
					onclick={() => onFilterPatch({ groupOverdue: !groupOverdue, groupAtRisk: false, statusFilter: '' })}
					class="px-2.5 py-1.5 rounded-lg text-[11px] font-bold shrink-0 inline-flex items-center gap-1 cursor-pointer {groupOverdue
						? 'bg-rose-600 text-white'
						: 'text-rose-600 hover:bg-rose-500/10'}"
				>
					<AlarmClock class="w-3 h-3" />
					<span>Overdue</span>
				</button>
				<button
					type="button"
					onclick={() => onFilterPatch({ groupAtRisk: !groupAtRisk, groupOverdue: false, statusFilter: '' })}
					class="px-2.5 py-1.5 rounded-lg text-[11px] font-bold shrink-0 inline-flex items-center gap-1 cursor-pointer {groupAtRisk
						? 'bg-amber-500 text-white'
						: 'text-amber-600 hover:bg-amber-500/10'}"
				>
					<Flame class="w-3 h-3" />
					<span>At Risk</span>
				</button>
			{/if}
		</div>

		<!-- Row 3: Search + Custom Dropdown Pickers (Zero Native <select>) -->
		<div class="flex flex-wrap items-center gap-2">
			<div class="relative flex-1 min-w-[210px]">
				<Search class="w-4 h-4 text-muted-foreground absolute left-3.5 top-1/2 -translate-y-1/2" />
				<input
					value={q}
					oninput={(e) => onSearchInput(e.currentTarget.value)}
					aria-label={t('search_bookings')}
					placeholder={isBn
						? 'অর্ডার নং, শেয়ার কোড, কাস্টমার, ফোন, স্টোর বা রাইডার খুঁজুন...'
						: 'Search order #, share code, customer, phone, store, rider or address...'}
					class="w-full h-10 pl-10 pr-8 rounded-xl border border-border bg-muted/60 text-xs font-medium text-foreground placeholder:text-muted-foreground focus:outline-none focus:border-primary focus:ring-1 focus:ring-primary"
				/>
				{#if q.trim()}
					<button
						type="button"
						onclick={() => onSearchInput('')}
						aria-label="Clear search"
						class="absolute right-2.5 top-1/2 -translate-y-1/2 p-1 text-muted-foreground hover:text-foreground cursor-pointer"
					>
						<X class="w-3.5 h-3.5" />
					</button>
				{/if}
			</div>

			<FilterDropdown
				value={merchantId || 'ALL'}
				options={merchantOptions}
				allLabel={isBn ? 'সব স্টোর / মার্চেন্ট' : 'All Stores / Merchants'}
				allCount={merchantOptions.length}
				placeholder="Search store..."
				icon={Store}
				widthClass="w-full sm:w-52"
				menuWidthClass="w-72"
				onchange={(v) => onFilterPatch({ merchantId: v === 'ALL' ? '' : v })}
			/>

			<FilterDropdown
				value={driverId || 'ALL'}
				options={driverOptions}
				allLabel={isBn ? 'সব রাইডার' : 'All Riders'}
				allCount={driverOptions.length}
				placeholder="Search rider..."
				icon={Bike}
				widthClass="w-full sm:w-44"
				menuWidthClass="w-64"
				onchange={(v) => onFilterPatch({ driverId: v === 'ALL' ? '' : v })}
			/>

			<FilterDropdown
				value={dispatchState || 'ALL'}
				options={dispatchOptions}
				allLabel={isBn ? 'ডিসপ্যাচ স্টেট' : 'Dispatch State'}
				searchable={false}
				icon={Bike}
				widthClass="w-full sm:w-44"
				menuWidthClass="w-56"
				onchange={(v) => onFilterPatch({ dispatchState: v === 'ALL' ? '' : v })}
			/>

			<!-- Date Range + Presets -->
			<div class="inline-flex items-center gap-1 bg-muted p-1 rounded-xl h-10 shrink-0">
				{#each [
					{ id: 'all', label: 'All' },
					{ id: 'today', label: 'Today' },
					{ id: '7d', label: '7D' },
					{ id: '30d', label: '30D' }
				] as p (p.id)}
					<button
						type="button"
						onclick={() => onDatePreset(p.id as 'all' | 'today' | '7d' | '30d')}
						class="px-2.5 h-full rounded-lg text-[11px] font-bold transition-all cursor-pointer {activeDatePreset === p.id
							? 'bg-card text-primary shadow-2xs'
							: 'text-muted-foreground hover:text-foreground'}"
					>
						{p.label}
					</button>
				{/each}
			</div>

			<div class="hidden xl:flex items-center gap-1.5 rounded-xl border border-border bg-muted/60 px-2.5 h-10">
				<Calendar class="w-3.5 h-3.5 text-muted-foreground shrink-0" />
				<input
					type="date"
					value={dateFrom}
					max={dateTo || undefined}
					onchange={(e) => onDateChange(e.currentTarget.value, dateTo)}
					aria-label="From date"
					class="bg-transparent text-xs font-semibold text-foreground focus:outline-none w-[110px] cursor-pointer"
				/>
				<span class="text-muted-foreground/50 text-xs font-bold">→</span>
				<input
					type="date"
					value={dateTo}
					min={dateFrom || undefined}
					onchange={(e) => onDateChange(dateFrom, e.currentTarget.value)}
					aria-label="To date"
					class="bg-transparent text-xs font-semibold text-foreground focus:outline-none w-[110px] cursor-pointer"
				/>
				{#if dateFrom || dateTo}
					<button
						type="button"
						onclick={() => onDateChange('', '')}
						aria-label="Clear dates"
						class="p-0.5 rounded-md text-muted-foreground hover:text-rose-600 cursor-pointer"
					>
						<X class="w-3.5 h-3.5" />
					</button>
				{/if}
			</div>

			<!-- Advanced Filters Popover -->
			<Popover.Root bind:open={advancedOpen}>
				<Popover.Trigger
					type="button"
					class="relative inline-flex h-10 items-center gap-1.5 rounded-xl border border-border bg-card px-3 text-xs font-bold text-foreground cursor-pointer hover:bg-accent transition-colors {advancedCount > 0 ? 'border-primary/50 text-primary' : ''}"
				>
					<SlidersHorizontal class="w-3.5 h-3.5" />
					<span>{isBn ? 'আরও ফিল্টার' : 'More Filters'}</span>
					{#if advancedCount > 0}
						<span class="inline-flex size-4 items-center justify-center rounded-full bg-primary text-[10px] font-bold text-white">
							{advancedCount}
						</span>
					{/if}
				</Popover.Trigger>
				<Popover.Content align="end" sideOffset={6} class="w-80 sm:w-96 max-h-[82vh] overflow-y-auto space-y-3 p-4 z-50">
					<div class="flex items-center justify-between border-b border-border pb-2">
						<span class="text-xs font-black text-foreground">Exhaustive Filters</span>
						{#if advancedCount > 0}
							<button
								type="button"
								onclick={() =>
									onFilterPatch({
										paymentMethod: '',
										paymentStatus: '',
										countryCode: '',
										zoneId: '',
										city: '',
										minAmountMajor: '',
										maxAmountMajor: '',
										hasPromo: '',
										splitMode: '',
										verticalFilter: '',
										sort: 'newest'
									})}
								class="text-[11px] font-bold text-rose-600 hover:underline cursor-pointer"
							>
								Clear advanced
							</button>
						{/if}
					</div>

					<div class="xl:hidden space-y-1">
						<span class="text-[11px] font-bold text-muted-foreground">Custom Date Range</span>
						<div class="flex items-center gap-2">
							<input
								type="date"
								value={dateFrom}
								max={dateTo || undefined}
								onchange={(e) => onDateChange(e.currentTarget.value, dateTo)}
								class="flex-1 h-9 px-2 rounded-lg border border-border bg-muted text-xs"
							/>
							<span class="text-xs text-muted-foreground">→</span>
							<input
								type="date"
								value={dateTo}
								min={dateFrom || undefined}
								onchange={(e) => onDateChange(dateFrom, e.currentTarget.value)}
								class="flex-1 h-9 px-2 rounded-lg border border-border bg-muted text-xs"
							/>
						</div>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
						<div class="space-y-1">
							<span class="text-[11px] font-bold text-muted-foreground">Payment Method</span>
							<FilterDropdown
								value={paymentMethod || 'ALL'}
								options={paymentMethodOptions}
								allLabel="Any Method"
								searchable={false}
								icon={CreditCard}
								widthClass="w-full"
								menuWidthClass="w-56"
								onchange={(v) => onFilterPatch({ paymentMethod: v === 'ALL' ? '' : v })}
							/>
						</div>

						<div class="space-y-1">
							<span class="text-[11px] font-bold text-muted-foreground">Payment Status</span>
							<FilterDropdown
								value={paymentStatus || 'ALL'}
								options={paymentStatusOptions}
								allLabel="Any Status"
								searchable={false}
								icon={Wallet}
								widthClass="w-full"
								menuWidthClass="w-52"
								onchange={(v) => onFilterPatch({ paymentStatus: v === 'ALL' ? '' : v })}
							/>
						</div>

						<div class="space-y-1">
							<span class="text-[11px] font-bold text-muted-foreground">Country</span>
							<FilterDropdown
								value={countryCode || 'ALL'}
								options={countryOptions}
								allLabel="All Countries"
								searchable={false}
								icon={Globe2}
								widthClass="w-full"
								menuWidthClass="w-56"
								onchange={(v) => onFilterPatch({ countryCode: v === 'ALL' ? '' : v })}
							/>
						</div>

						<div class="space-y-1">
							<span class="text-[11px] font-bold text-muted-foreground">Delivery Zone</span>
							<FilterDropdown
								value={zoneId || 'ALL'}
								options={zoneOptions}
								allLabel="All Zones"
								placeholder="Search zone..."
								icon={MapPin}
								widthClass="w-full"
								menuWidthClass="w-60"
								onchange={(v) => onFilterPatch({ zoneId: v === 'ALL' ? '' : v })}
							/>
						</div>
					</div>

					<div class="space-y-1">
						<span class="text-[11px] font-bold text-muted-foreground">City / Area</span>
						<input
							type="text"
							value={city}
							oninput={(e) => onFilterPatch({ city: e.currentTarget.value })}
							placeholder="e.g. Dhaka, London, Romford..."
							class="w-full h-9 px-3 rounded-xl border border-border bg-muted/60 text-xs text-foreground"
						/>
					</div>

					<div class="space-y-1">
						<span class="text-[11px] font-bold text-muted-foreground">Amount Range (Major Units)</span>
						<div class="flex items-center gap-2">
							<input
								type="number"
								min="0"
								step="1"
								value={minAmountMajor}
								oninput={(e) => onFilterPatch({ minAmountMajor: e.currentTarget.value })}
								placeholder="Min"
								class="flex-1 h-9 px-3 rounded-xl border border-border bg-muted/60 text-xs text-foreground"
							/>
							<span class="text-xs text-muted-foreground">—</span>
							<input
								type="number"
								min="0"
								step="1"
								value={maxAmountMajor}
								oninput={(e) => onFilterPatch({ maxAmountMajor: e.currentTarget.value })}
								placeholder="Max"
								class="flex-1 h-9 px-3 rounded-xl border border-border bg-muted/60 text-xs text-foreground"
							/>
						</div>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
						<div class="space-y-1">
							<span class="text-[11px] font-bold text-muted-foreground">Promo / Voucher</span>
							<FilterDropdown
								value={hasPromo || 'ALL'}
								options={promoOptions}
								allLabel="Any Promo State"
								searchable={false}
								icon={Tag}
								widthClass="w-full"
								menuWidthClass="w-52"
								onchange={(v) => onFilterPatch({ hasPromo: v === 'ALL' ? '' : v })}
							/>
						</div>

						<div class="space-y-1">
							<span class="text-[11px] font-bold text-muted-foreground">Sort Order</span>
							<FilterDropdown
								value={sort || 'newest'}
								options={sortOptions}
								allLabel="Newest First"
								searchable={false}
								widthClass="w-full"
								menuWidthClass="w-52"
								onchange={(v) =>
									onFilterPatch({
										sort: v === 'ALL' ? 'newest' : (v as 'newest' | 'oldest' | 'amount_desc' | 'amount_asc')
									})}
							/>
						</div>
					</div>

					{#if type === 'group' || type === 'all'}
						<div class="space-y-1">
							<span class="text-[11px] font-bold text-muted-foreground">Group Bill Split Mode</span>
							<FilterDropdown
								value={splitMode || 'ALL'}
								options={splitOptions}
								allLabel="Any Split Mode"
								searchable={false}
								widthClass="w-full"
								menuWidthClass="w-52"
								onchange={(v) => onFilterPatch({ splitMode: v === 'ALL' ? '' : v })}
							/>
						</div>
					{/if}

					{#if type === 'service'}
						<div class="space-y-1">
							<span class="text-[11px] font-bold text-muted-foreground">On-Demand Service Category</span>
							<FilterDropdown
								value={verticalFilter || 'ALL'}
								options={serviceVerticalOptions}
								allLabel="All Service Categories"
								searchable={false}
								widthClass="w-full"
								menuWidthClass="w-56"
								onchange={(v) => onFilterPatch({ verticalFilter: v === 'ALL' ? '' : v })}
							/>
						</div>
					{/if}
				</Popover.Content>
			</Popover.Root>

			<Button
				type="button"
				variant="outline"
				size="sm"
				onclick={onRefresh}
				disabled={loading}
				class="h-10 px-3 rounded-xl border-border bg-card text-xs font-bold cursor-pointer gap-1.5"
			>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-primary' : 'text-muted-foreground'}" />
				<span>{t('refresh')}</span>
			</Button>

			{#if hasActiveFilters}
				<Button
					type="button"
					variant="outline"
					size="sm"
					onclick={onResetAll}
					class="h-10 px-3 rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/30 text-xs font-bold cursor-pointer gap-1.5"
				>
					<RotateCcw class="w-3.5 h-3.5" />
					<span>{t('reset')}</span>
				</Button>
			{/if}
		</div>
	</CardContent>
</Card>
