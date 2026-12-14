<script lang="ts">
	import {
		Store,
		Bike,
		Globe2,
		MapPin,
		CreditCard,
		Wallet,
		Radio,
		ArrowUpDown,
		Tag,
		CheckCircle2,
		RotateCcw
	} from 'lucide-svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import FilterDropdown, { type FilterOption } from '$lib/components/admin/FilterDropdown.svelte';
	import type { OrdersHubController, OrdersHubFilters } from '../_lib/orders-hub.svelte';

	interface Props {
		hub: OrdersHubController;
	}

	let { hub }: Props = $props();

	const STATUS_OPTIONS: FilterOption[] = [
		{ value: 'placed', label: 'Placed / Requested', dotColor: 'slate' },
		{ value: 'confirmed', label: 'Confirmed', dotColor: 'indigo' },
		{ value: 'preparing', label: 'Preparing', dotColor: 'amber' },
		{ value: 'ready', label: 'Ready for Pickup', dotColor: 'indigo' },
		{ value: 'assigned', label: 'Rider Assigned', dotColor: 'indigo' },
		{ value: 'picked_up', label: 'Picked Up', dotColor: 'indigo' },
		{ value: 'in_transit', label: 'In Transit / Progress', dotColor: 'indigo' },
		{ value: 'delivered', label: 'Delivered / Completed', dotColor: 'emerald' },
		{ value: 'cancelled', label: 'Cancelled', dotColor: 'rose' },
		{ value: 'refunded', label: 'Refunded', dotColor: 'amber' }
	];

	const PAYMENT_STATUS_OPTIONS: FilterOption[] = [
		{ value: 'paid', label: 'Paid', dotColor: 'emerald' },
		{ value: 'unpaid', label: 'Unpaid', dotColor: 'amber' },
		{ value: 'pending', label: 'Pending', dotColor: 'slate' },
		{ value: 'advance_paid', label: 'Advance Paid', dotColor: 'indigo' },
		{ value: 'refunded', label: 'Refunded', dotColor: 'rose' }
	];

	const PAYMENT_METHOD_OPTIONS: FilterOption[] = [
		{ value: 'cod', label: 'Cash on Delivery (COD)', dotColor: 'amber' },
		{ value: 'bkash', label: 'bKash', dotColor: 'rose' },
		{ value: 'nagad', label: 'Nagad', dotColor: 'amber' },
		{ value: 'rocket', label: 'Rocket', dotColor: 'indigo' },
		{ value: 'wallet', label: 'Wallet', dotColor: 'emerald' },
		{ value: 'card', label: 'Card / Online', dotColor: 'indigo' },
		{ value: 'manual_bank', label: 'Manual Bank', dotColor: 'slate' }
	];

	const DISPATCH_OPTIONS: FilterOption[] = [
		{ value: 'unassigned', label: 'Unassigned', dotColor: 'rose' },
		{ value: 'assigned', label: 'Assigned', dotColor: 'emerald' },
		{ value: 'overdue', label: 'Overdue (> 10m / Deadline)', dotColor: 'amber' },
		{ value: 'scheduled', label: 'Scheduled', dotColor: 'indigo' },
		{ value: 'instant', label: 'Instant', dotColor: 'slate' }
	];

	const PROMO_OPTIONS: FilterOption[] = [
		{ value: '1', label: 'With Promo', dotColor: 'emerald' },
		{ value: '0', label: 'No Promo', dotColor: 'slate' }
	];

	const SORT_OPTIONS: FilterOption[] = [
		{ value: 'newest', label: 'Newest First', dotColor: 'indigo' },
		{ value: 'oldest', label: 'Oldest First', dotColor: 'slate' },
		{ value: 'amount_desc', label: 'Highest Amount', dotColor: 'emerald' },
		{ value: 'amount_asc', label: 'Lowest Amount', dotColor: 'amber' },
		{ value: 'sla_wait', label: 'Longest SLA Wait', dotColor: 'rose' }
	];

	const toDropdown = (v: string) => (v ? v : 'ALL');
	const fromDropdown = (v: string) => (v === 'ALL' ? '' : v);

	function onSelectChange<K extends keyof OrdersHubFilters>(key: K, raw: string) {
		(hub.filters as unknown as Record<string, unknown>)[key] = fromDropdown(raw);
		hub.applyAndReload(true);
	}

	const inputCls =
		'h-10 w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/90 dark:bg-slate-800/80 px-3 text-xs font-semibold text-foreground placeholder:text-muted-foreground outline-none focus:border-primary focus:bg-background transition-colors';
</script>

{#if hub.advancedOpen}
	<Card class="rounded-2xl border-border bg-card shadow-xs animate-in fade-in slide-in-from-top-1 duration-150">
		<CardContent class="p-4 space-y-4">
			<div class="flex items-center justify-between gap-2 border-b border-border/60 pb-2.5">
				<div>
					<h2 class="text-xs font-black uppercase tracking-wider text-foreground">
						Advanced Filters
					</h2>
					<p class="text-[11px] text-muted-foreground">
						Refine across status, payments, dispatch, merchant, rider, geography, amount &amp; SLA
					</p>
				</div>
				<button
					type="button"
					onclick={() => hub.clearAllFilters()}
					class="inline-flex items-center gap-1.5 rounded-xl border border-border px-2.5 py-1.5 text-[11px] font-bold text-muted-foreground hover:text-foreground hover:bg-muted cursor-pointer transition-colors"
				>
					<RotateCcw class="size-3" />
					<span>Reset All</span>
				</button>
			</div>

			<!-- Row 1: Status, Payment Status, Payment Method, Dispatch State -->
			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
				<div class="space-y-1">
					<span class="inline-flex items-center gap-1 text-[10px] font-bold uppercase tracking-wider text-muted-foreground"><CheckCircle2 class="size-3" /> Status</span>
					<FilterDropdown
						value={toDropdown(hub.filters.status)}
						options={STATUS_OPTIONS}
						allLabel="All Statuses"
						searchable={false}
						widthClass="w-full"
						onchange={(v) => onSelectChange('status', v)}
					/>
				</div>

				<div class="space-y-1">
					<span class="inline-flex items-center gap-1 text-[10px] font-bold uppercase tracking-wider text-muted-foreground"><Wallet class="size-3" /> Payment Status</span>
					<FilterDropdown
						value={toDropdown(hub.filters.payment_status)}
						options={PAYMENT_STATUS_OPTIONS}
						allLabel="All Payment States"
						searchable={false}
						widthClass="w-full"
						onchange={(v) => onSelectChange('payment_status', v)}
					/>
				</div>

				<div class="space-y-1">
					<span class="inline-flex items-center gap-1 text-[10px] font-bold uppercase tracking-wider text-muted-foreground"><CreditCard class="size-3" /> Payment Method</span>
					<FilterDropdown
						value={toDropdown(hub.filters.payment_method)}
						options={PAYMENT_METHOD_OPTIONS}
						allLabel="All Methods"
						searchable={false}
						widthClass="w-full"
						onchange={(v) => onSelectChange('payment_method', v)}
					/>
				</div>

				<div class="space-y-1">
					<span class="inline-flex items-center gap-1 text-[10px] font-bold uppercase tracking-wider text-muted-foreground"><Radio class="size-3" /> Dispatch State</span>
					<FilterDropdown
						value={toDropdown(hub.filters.dispatch_state)}
						options={DISPATCH_OPTIONS}
						allLabel="All Dispatch States"
						searchable={false}
						widthClass="w-full"
						onchange={(v) => onSelectChange('dispatch_state', v)}
					/>
				</div>
			</div>

			<!-- Row 2: Merchant, Driver, Country, Zone -->
			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
				<div class="space-y-1">
					<span class="inline-flex items-center gap-1 text-[10px] font-bold uppercase tracking-wider text-muted-foreground"><Store class="size-3" /> Merchant / Store</span>
					<FilterDropdown
						value={toDropdown(hub.filters.merchant_id)}
						options={hub.merchants}
						allLabel="All Merchants"
						placeholder="Search merchant..."
						searchable={true}
						widthClass="w-full"
						onchange={(v) => onSelectChange('merchant_id', v)}
					/>
				</div>

				<div class="space-y-1">
					<span class="inline-flex items-center gap-1 text-[10px] font-bold uppercase tracking-wider text-muted-foreground"><Bike class="size-3" /> Driver / Rider</span>
					<FilterDropdown
						value={toDropdown(hub.filters.driver_id)}
						options={hub.drivers}
						allLabel="All Riders"
						placeholder="Search rider or phone..."
						searchable={true}
						widthClass="w-full"
						onchange={(v) => onSelectChange('driver_id', v)}
					/>
				</div>

				<div class="space-y-1">
					<span class="inline-flex items-center gap-1 text-[10px] font-bold uppercase tracking-wider text-muted-foreground"><Globe2 class="size-3" /> Country</span>
					<FilterDropdown
						value={toDropdown(hub.filters.country_code)}
						options={hub.countries}
						allLabel="All Countries"
						placeholder="Search country..."
						searchable={true}
						widthClass="w-full"
						onchange={(v) => onSelectChange('country_code', v)}
					/>
				</div>

				<div class="space-y-1">
					<span class="inline-flex items-center gap-1 text-[10px] font-bold uppercase tracking-wider text-muted-foreground"><MapPin class="size-3" /> Working Zone</span>
					<FilterDropdown
						value={toDropdown(hub.filters.zone_id)}
						options={hub.zones}
						allLabel="All Zones"
						placeholder="Search zone..."
						searchable={true}
						widthClass="w-full"
						onchange={(v) => onSelectChange('zone_id', v)}
					/>
				</div>
			</div>

			<!-- Row 3: City, Date From/To, Min/Max Amount, Promo, Sort -->
			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-6 gap-3">
				<div class="space-y-1">
					<label for="hub-city" class="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">City</label>
					<input
						id="hub-city"
						type="text"
						bind:value={hub.filters.city}
						onchange={() => hub.applyAndReload(true)}
						placeholder="e.g. Dhaka"
						class={inputCls}
					/>
				</div>

				<div class="space-y-1">
					<label for="hub-date-from" class="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">Date From</label>
					<input
						id="hub-date-from"
						type="date"
						bind:value={hub.filters.date_from}
						onchange={() => hub.applyAndReload(true)}
						class={inputCls}
					/>
				</div>

				<div class="space-y-1">
					<label for="hub-date-to" class="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">Date To</label>
					<input
						id="hub-date-to"
						type="date"
						bind:value={hub.filters.date_to}
						onchange={() => hub.applyAndReload(true)}
						class={inputCls}
					/>
				</div>

				<div class="space-y-1">
					<label for="hub-min-amt" class="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">Amount Range</label>
					<div class="grid grid-cols-2 gap-1.5">
						<input
							id="hub-min-amt"
							type="number"
							min="0"
							step="1"
							bind:value={hub.filters.min_amount}
							onchange={() => hub.applyAndReload(true)}
							placeholder="Min"
							class={inputCls}
						/>
						<input
							aria-label="Maximum amount"
							type="number"
							min="0"
							step="1"
							bind:value={hub.filters.max_amount}
							onchange={() => hub.applyAndReload(true)}
							placeholder="Max"
							class={inputCls}
						/>
					</div>
				</div>

				<div class="space-y-1">
					<span class="inline-flex items-center gap-1 text-[10px] font-bold uppercase tracking-wider text-muted-foreground"><Tag class="size-3" /> Promo</span>
					<FilterDropdown
						value={toDropdown(hub.filters.has_promo)}
						options={PROMO_OPTIONS}
						allLabel="All (Promo)"
						searchable={false}
						widthClass="w-full"
						onchange={(v) => onSelectChange('has_promo', v)}
					/>
				</div>

				<div class="space-y-1">
					<span class="inline-flex items-center gap-1 text-[10px] font-bold uppercase tracking-wider text-muted-foreground"><ArrowUpDown class="size-3" /> Sort By</span>
					<FilterDropdown
						value={hub.filters.sort}
						options={SORT_OPTIONS}
						allLabel="Newest First"
						searchable={false}
						widthClass="w-full"
						onchange={(v) => {
							hub.filters.sort = (v === 'ALL' ? 'newest' : v) as OrdersHubFilters['sort'];
							hub.applyAndReload(true);
						}}
					/>
				</div>
			</div>
		</CardContent>
	</Card>
{/if}
