<script lang="ts">
	import {
		ClipboardList,
		ShoppingBag,
		Car,
		Package,
		Bike,
		Users,
		Globe2,
		Sparkles,
		ArrowRight,
		Clock,
		ChevronLeft,
		ChevronRight,
		Phone,
		Copy,
		Check,
		Eye,
		CreditCard,
		AlertTriangle,
		Receipt,
		CheckCircle2,
		X,
		Unlock,
		XCircle,
		Trash2,
		RotateCcw
	} from 'lucide-svelte';
	import { Card } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import FilterDropdown, { type FilterOption } from '$lib/components/admin/FilterDropdown.svelte';
	import ArchiveAction from '$lib/components/admin/ArchiveAction.svelte';
	import BookingStatusSelect from './BookingStatusSelect.svelte';
	import { getRiderEta } from '$lib/utils/rider-eta';
	import { formatNumber, t } from '$lib/i18n/index.svelte.js';
	import {
		type Booking,
		type BookingsResponse,
		kindBadgeClass,
		kindLabel,
		statusBadgeProps,
		riderState,
		detailHref,
		formatBookingMoney,
		formatBookingDate,
		formatBookingDateCompact,
		formatWaitDuration,
		timeAgo
	} from '../_lib/constants';

	interface Props {
		isBn: boolean;
		loading: boolean;
		data: BookingsResponse | null;
		offset: number;
		pageSize: number;
		showArchived: boolean;
		selectedOrderIds: string[];
		bulkProcessing: boolean;
		unlockingGroupId: string | null;
		restoringGroupId: string | null;
		canEditOrders: boolean;
		canDeleteOrders: boolean;
		onToggleSelectOrder: (id: string) => void;
		onToggleSelectAllOrders: () => void;
		onClearSelection: () => void;
		onBulkConfirm: () => void;
		onOpenJournal: (orderId: string) => void;
		onUnlockGroup: (groupId: string) => void;
		onCancelGroup: (groupId: string) => void;
		onDeleteGroup: (groupId: string) => void;
		onRestoreGroup: (groupId: string) => void;
		onReloadQuiet: () => void;
		onPageChange: (nextOffset: number) => void;
		onPageSizeChange: (nextSize: number) => void;
	}

	let {
		isBn,
		loading,
		data,
		offset,
		pageSize,
		showArchived,
		selectedOrderIds,
		bulkProcessing,
		unlockingGroupId,
		restoringGroupId,
		canEditOrders,
		canDeleteOrders,
		onToggleSelectOrder,
		onToggleSelectAllOrders,
		onClearSelection,
		onBulkConfirm,
		onOpenJournal,
		onUnlockGroup,
		onCancelGroup,
		onDeleteGroup,
		onRestoreGroup,
		onReloadQuiet,
		onPageChange,
		onPageSizeChange
	}: Props = $props();

	let copiedRef = $state<string | null>(null);

	const perPageOptions: FilterOption[] = [
		{ value: '20', label: '20 / page' },
		{ value: '30', label: '30 / page' },
		{ value: '50', label: '50 / page' },
		{ value: '100', label: '100 / page' }
	];

	const selectableOrdersOnPage = $derived(
		(data?.items ?? []).filter((b) => b.kind === 'food')
	);
	const allPageOrdersSelected = $derived(
		selectableOrdersOnPage.length > 0 &&
			selectableOrdersOnPage.every((b) => selectedOrderIds.includes(b.id))
	);
	const selectedPendingCount = $derived(
		selectableOrdersOnPage.filter(
			(b) =>
				selectedOrderIds.includes(b.id) &&
				['pending', 'placed'].includes((b.status || '').toLowerCase())
		).length
	);

	function copyRef(ref: string, e: MouseEvent) {
		e.stopPropagation();
		if (typeof navigator !== 'undefined' && navigator.clipboard) {
			void navigator.clipboard.writeText(ref);
			copiedRef = ref;
			setTimeout(() => {
				if (copiedRef === ref) copiedRef = null;
			}, 1600);
		}
	}

	function awaitingMinutes(b: Booking): number {
		if (!b.awaiting_rider || !b.created_at) return 0;
		const ts = Date.parse(b.created_at);
		if (!Number.isFinite(ts)) return 0;
		return Math.max(0, Math.floor((Date.now() - ts) / 60000));
	}

	function formatPaymentMethod(pm?: string): string {
		const v = (pm || '').trim().toLowerCase();
		if (!v) return '';
		if (v === 'cod' || v === 'cash' || v === 'cash_on_delivery' || v === 'cod_advance_pending') return 'COD';
		if (v === 'bkash') return 'bKash';
		if (v === 'nagad') return 'Nagad';
		if (v === 'rocket') return 'Rocket';
		if (v === 'wallet') return 'Wallet';
		if (v === 'card' || v === 'sslcommerz' || v === 'stripe') return 'Card';
		if (v === 'manual_bank') return 'Bank';
		if (v === 'single') return 'Single payer';
		if (v === 'equal') return 'Equal split';
		if (v === 'per_item') return 'Per item';
		return v.toUpperCase();
	}

	function getCallBadge(cs?: string): { label: string; cls: string } | null {
		if (!cs) return null;
		const u = cs.toUpperCase();
		if (u === 'CONFIRMED' || u === 'VERIFIED') {
			return { label: 'Call Verified', cls: 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 border-emerald-500/25' };
		}
		if (u === 'NO_ANSWER' || u === 'FAILED') {
			return { label: 'No Answer', cls: 'bg-rose-500/10 text-rose-600 dark:text-rose-400 border-rose-500/25' };
		}
		return { label: 'Call Pending', cls: 'bg-amber-500/10 text-amber-700 dark:text-amber-400 border-amber-500/25' };
	}

	function getGroupDeadlineInfo(b: Booking): { text: string; late: boolean } | null {
		if (b.kind !== 'group' || !b.deadline) return null;
		const st = (b.status || '').toLowerCase();
		if (st !== 'open' && st !== 'locked') return null;
		const mins = Math.round((new Date(b.deadline).getTime() - Date.now()) / 60000);
		if (mins <= 0) return { text: 'Deadline passed', late: true };
		return { text: mins < 60 ? `${mins}m left` : `${Math.floor(mins / 60)}h left`, late: false };
	}
</script>

{#if selectedOrderIds.length > 0}
	<div class="flex flex-wrap items-center justify-between gap-3 px-4 py-2.5 rounded-2xl bg-[#5B4DFF] text-white shadow-lg shadow-[#5B4DFF]/25">
		<span class="px-2.5 py-1 rounded-full bg-white/20 text-xs font-bold">
			{selectedOrderIds.length} store order{selectedOrderIds.length === 1 ? '' : 's'} selected
		</span>
		<div class="flex items-center gap-2">
			<Button
				size="sm"
				class="h-8 px-3.5 rounded-xl bg-white text-[#5B4DFF] hover:bg-slate-100 text-xs font-bold flex items-center gap-1.5 cursor-pointer"
				onclick={onBulkConfirm}
				disabled={bulkProcessing || selectedPendingCount === 0}
			>
				<CheckCircle2 class="w-3.5 h-3.5" />
				<span>Bulk Confirm {selectedPendingCount > 0 ? `(${selectedPendingCount})` : ''}</span>
			</Button>
			<button
				type="button"
				onclick={onClearSelection}
				aria-label="Clear selection"
				class="h-8 w-8 rounded-xl bg-white/15 hover:bg-white/25 flex items-center justify-center cursor-pointer"
			>
				<X class="w-4 h-4" />
			</button>
		</div>
	</div>
{/if}

<Card
	class="rounded-2xl border-border bg-card overflow-hidden shadow-xs {loading && data ? 'opacity-70 transition-opacity' : ''}"
	aria-busy={loading}
>
	<!-- Mobile Cards -->
	<div class="md:hidden divide-y divide-border">
		{#if loading && !data}
			{#each [1, 2, 3, 4] as n (n)}
				<div class="p-3.5 space-y-3 animate-pulse">
					<div class="h-5 w-28 bg-muted-foreground/15 rounded-lg"></div>
					<div class="h-4 w-3/4 bg-muted-foreground/15 rounded"></div>
					<div class="h-4 w-1/2 bg-muted rounded"></div>
				</div>
			{/each}
		{:else if !data || data.items.length === 0}
			<div class="py-12 px-4 text-center space-y-2">
				<div class="w-12 h-12 rounded-full bg-muted text-muted-foreground flex items-center justify-center mx-auto">
					<ClipboardList class="w-6 h-6" />
				</div>
				<p class="text-sm font-bold text-foreground">{t('no_bookings_or_orders_found')}</p>
				<p class="text-xs text-muted-foreground">{t('try_adjusting_your_filters_or_search_keywords')}</p>
			</div>
		{:else}
			{#each data.items as b (b.kind + b.id)}
				{@const badgeKey = b.kind === 'food' && b.vertical ? b.vertical : b.kind}
				{@const stBadge = statusBadgeProps(b, isBn)}
				{@const pmLabel = formatPaymentMethod(b.payment_method)}
				{@const dl = getGroupDeadlineInfo(b)}
				<div class="p-3.5 space-y-2.5">
					<div class="flex items-center justify-between gap-2">
						<div class="flex items-center gap-2 min-w-0">
							<span class="px-2 py-0.5 rounded-lg text-[10px] font-bold shrink-0 {kindBadgeClass[badgeKey] || kindBadgeClass.food}">
								{kindLabel(b.kind, isBn, b.order_type, b.vertical)}
							</span>
							<a href={detailHref(b)} class="font-mono font-black text-xs text-primary hover:underline truncate">
								{b.ref}
							</a>
						</div>
						{#if b.kind === 'group' || b.kind === 'sourcing'}
							<span class="px-2 py-0.5 rounded-full text-[10px] font-bold border {stBadge.class}">
								{stBadge.label}
							</span>
						{:else}
							<BookingStatusSelect booking={b} onChanged={onReloadQuiet} />
						{/if}
					</div>

					<div class="p-2.5 rounded-xl bg-muted/70 text-xs space-y-1 border border-border">
						<div class="flex items-center gap-2 min-w-0">
							<span class="w-2 h-2 rounded-full bg-emerald-500 shrink-0"></span>
							<span class="truncate font-medium text-foreground">{b.pickup || '—'}</span>
						</div>
						{#if b.dropoff}
							<div class="flex items-center gap-2 min-w-0">
								<span class="w-2 h-2 rounded-full bg-rose-500 shrink-0"></span>
								<span class="truncate font-semibold text-foreground">{b.dropoff}</span>
							</div>
						{/if}
						{#if b.items_summary}
							<div class="text-[11px] text-muted-foreground truncate pt-0.5">{b.items_summary}</div>
						{/if}
					</div>

					<div class="flex items-center justify-between gap-2 pt-1">
						<div>
							<div class="text-sm font-black text-foreground font-mono">
								{formatBookingMoney(b.amount, b.currency)}
							</div>
							<div class="text-[10px] text-muted-foreground flex items-center gap-1.5">
								<span>{b.customer_name || 'Customer'}</span>
								{#if pmLabel}<span>• {pmLabel}</span>{/if}
								{#if dl}
									<span class={dl.late ? 'text-rose-600 font-bold' : 'text-amber-600 font-bold'}>• {dl.text}</span>
								{/if}
							</div>
						</div>
						<div class="flex items-center gap-1.5">
							{#if b.kind === 'food'}
								<a
									href={`/orders/${b.id}/invoice`}
									target="_blank"
									rel="noopener noreferrer"
									title="VAT Invoice"
									class="inline-flex h-8 w-8 items-center justify-center rounded-xl border border-border bg-card text-muted-foreground hover:text-emerald-600"
								>
									<Receipt class="w-3.5 h-3.5" />
								</a>
							{/if}
							<a
								href={detailHref(b)}
								class="inline-flex items-center gap-1 px-3 py-1.5 rounded-xl bg-primary text-white text-xs font-bold"
							>
								<span>{t('view')}</span>
								<ArrowRight class="w-3 h-3" />
							</a>
						</div>
					</div>
				</div>
			{/each}
		{/if}
	</div>

	<!-- Desktop Table -->
	<div class="hidden md:block overflow-x-auto relative">
		<table class="w-full min-w-[960px] text-left border-collapse text-xs">
			<thead class="bg-muted/70 border-b border-border text-[11px] font-bold text-muted-foreground uppercase tracking-wider">
				<tr>
					<th scope="col" class="w-9 py-3 px-2.5">
						<input
							type="checkbox"
							checked={allPageOrdersSelected}
							onchange={onToggleSelectAllOrders}
							disabled={selectableOrdersOnPage.length === 0}
							aria-label="Select store orders on page"
							class="h-3.5 w-3.5 rounded border-border text-[#5B4DFF] focus:ring-[#5B4DFF] cursor-pointer disabled:opacity-40"
						/>
					</th>
					<th scope="col" class="py-3 px-2.5">{t('admin_col_type')}</th>
					<th scope="col" class="py-3 px-2.5">{t('ref')} & Items</th>
					<th scope="col" class="py-3 px-2.5">{t('admin_col_customer')}</th>
					<th scope="col" class="py-3 px-2.5 min-w-[180px] max-w-[260px]">{t('pickup_drop')}</th>
					<th scope="col" class="py-3 px-2.5">Rider / Split</th>
					<th scope="col" class="py-3 px-2.5 whitespace-nowrap">{t('admin_col_status')}</th>
					<th scope="col" class="py-3 px-2.5 text-right whitespace-nowrap">{t('ref_col_amount')}</th>
					<th scope="col" class="py-3 px-2.5 whitespace-nowrap">{t('time')}</th>
					<th
						scope="col"
						class="py-3 px-3 text-right sticky right-0 z-20 bg-muted border-l border-border shadow-[-6px_0_12px_-4px_rgba(0,0,0,0.08)] whitespace-nowrap"
					>
						{t('admin_col_action')}
					</th>
				</tr>
			</thead>
			<tbody class="divide-y divide-border">
				{#if loading && !data}
					{#each [1, 2, 3, 4, 5, 6] as n (n)}
						<tr class="animate-pulse">
							{#each [1, 2, 3, 4, 5, 6, 7, 8, 9, 10] as c (c)}
								<td class="py-3 px-2.5"><div class="h-4 bg-muted-foreground/15 rounded w-16"></div></td>
							{/each}
						</tr>
					{/each}
				{:else if !data || data.items.length === 0}
					<tr>
						<td colspan="10" class="py-14 text-center space-y-2">
							<div class="w-12 h-12 rounded-full bg-muted text-muted-foreground flex items-center justify-center mx-auto">
								<ClipboardList class="w-6 h-6" />
							</div>
							<p class="text-sm font-bold text-foreground">{t('no_bookings_or_orders_found')}</p>
							<p class="text-xs text-muted-foreground">{t('try_adjusting_your_filters_or_search_keywords')}</p>
						</td>
					</tr>
				{:else}
					{#each data.items as b (b.kind + b.id)}
						{@const badgeKey = b.kind === 'food' && b.vertical ? b.vertical : b.kind}
						{@const stBadge = statusBadgeProps(b, isBn)}
						{@const waitMin = awaitingMinutes(b)}
						{@const pmLabel = formatPaymentMethod(b.payment_method)}
						{@const callBadge = b.kind === 'food' ? getCallBadge(b.call_status) : null}
						{@const dl = getGroupDeadlineInfo(b)}
						{@const rState = riderState(b)}
						{@const isSelected = b.kind === 'food' && selectedOrderIds.includes(b.id)}
						{@const riderEta =
							b.kind === 'food' && !['delivered', 'cancelled', 'refunded'].includes(b.unified_status)
								? getRiderEta(
										b.rider_lat ?? undefined,
										b.rider_lng ?? undefined,
										b.delivery_lat ?? undefined,
										b.delivery_lng ?? undefined,
										b.rider_location_updated_at ?? undefined
									)
								: null}
						<tr class="hover:bg-accent/50 transition-colors group {isSelected ? 'bg-[#5B4DFF]/[0.05]' : ''}">
							<!-- 1. Checkbox (Store Orders) -->
							<td class="w-9 py-2.5 px-2.5">
								{#if b.kind === 'food'}
									<input
										type="checkbox"
										checked={isSelected}
										onchange={() => onToggleSelectOrder(b.id)}
										aria-label="Select #{b.ref}"
										class="h-3.5 w-3.5 rounded border-border text-[#5B4DFF] focus:ring-[#5B4DFF] cursor-pointer"
									/>
								{/if}
							</td>

							<!-- 2. Type / Vertical Badge -->
							<td class="py-2.5 px-2.5 whitespace-nowrap">
								<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg text-[10px] font-bold {kindBadgeClass[badgeKey] || kindBadgeClass.food}">
									{#if b.kind === 'ride'}
										<Car class="w-3 h-3" />
									{:else if b.kind === 'parcel'}
										<Package class="w-3 h-3" />
									{:else if b.kind === 'group'}
										<Users class="w-3 h-3" />
									{:else if b.kind === 'sourcing'}
										<Globe2 class="w-3 h-3" />
									{:else if b.kind === 'service'}
										<Sparkles class="w-3 h-3" />
									{:else}
										<ShoppingBag class="w-3 h-3" />
									{/if}
									<span>{kindLabel(b.kind, isBn, b.order_type, b.vertical)}</span>
								</span>
								{#if b.country_code}
									<span class="ml-1 text-[9px] font-mono font-bold text-muted-foreground">{b.country_code}</span>
								{/if}
							</td>

							<!-- 3. Reference + Thumbnail + Items Summary + Journal -->
							<td class="py-2.5 px-2.5">
								<div class="flex items-center gap-2.5">
									{#if b.item_image}
										<div class="relative shrink-0">
											<img
												src={b.item_image}
												alt={b.items_summary || b.ref}
												class="w-9 h-9 rounded-xl object-cover border border-border bg-muted"
											/>
											{#if (b.item_count || 0) > 1}
												<span class="absolute -bottom-1 -right-1 bg-slate-900 text-white text-[9px] font-bold px-1 rounded-full">
													+{(b.item_count || 1) - 1}
												</span>
											{/if}
										</div>
									{/if}
									<div class="min-w-0">
										<div class="flex items-center gap-1">
											<a href={detailHref(b)} class="font-mono font-black text-primary hover:underline text-xs truncate max-w-[135px]">
												{b.ref}
											</a>
											<button
												type="button"
												onclick={(e) => copyRef(b.share_code || b.ref, e)}
												title="Copy reference"
												class="text-muted-foreground hover:text-foreground cursor-pointer p-0.5"
											>
												{#if copiedRef === (b.share_code || b.ref)}
													<Check class="w-3 h-3 text-emerald-600" />
												{:else}
													<Copy class="w-3 h-3 opacity-0 group-hover:opacity-100 transition-opacity" />
												{/if}
											</button>
										</div>
										{#if b.items_summary}
											<div class="text-[11px] text-muted-foreground truncate max-w-[165px]" title={b.items_summary}>
												{b.items_summary}
											</div>
										{/if}
										{#if b.kind === 'food'}
											<div class="flex items-center gap-1.5 mt-0.5">
												<button
													type="button"
													onclick={() => onOpenJournal(b.id)}
													class="text-[10px] font-bold text-emerald-600 dark:text-emerald-400 hover:underline cursor-pointer"
												>
													{t('ord_journal_ledger')}
												</button>
												{#if callBadge}
													<span class="px-1.5 py-0 rounded text-[9px] font-bold border {callBadge.cls}">
														{callBadge.label}
													</span>
												{/if}
											</div>
										{:else if b.kind === 'sourcing' && b.source_domain}
											<div class="text-[10px] font-semibold text-cyan-600 dark:text-cyan-400 truncate max-w-[160px]">
												Tier {b.source_tier || 3} · {b.source_domain}
											</div>
										{/if}
									</div>
								</div>
							</td>

							<!-- 4. Customer / Host -->
							<td class="py-2.5 px-2.5 max-w-[155px]">
								<div class="font-bold text-foreground truncate" title={b.customer_name}>
									{b.customer_name || t('admin_col_customer')}
								</div>
								<div class="flex items-center gap-1 text-[10px] text-muted-foreground font-mono">
									<span class="truncate">{b.customer_phone || '—'}</span>
									{#if b.customer_phone}
										<a
											href="tel:{String(b.customer_phone).replace(/[^\d+]/g, '')}"
											title="Dial customer"
											class="inline-flex h-4 w-4 items-center justify-center rounded-full bg-emerald-500/15 text-emerald-600 hover:bg-emerald-500/25 shrink-0"
										>
											<Phone class="w-2.5 h-2.5" />
										</a>
									{/if}
								</div>
							</td>

							<!-- 5. Store / Pickup → Dropoff -->
							<td class="py-2.5 px-2.5 min-w-[180px] max-w-[260px]">
								<div class="space-y-1 text-[11px]">
									<div class="flex items-center gap-1.5 min-w-0" title={b.pickup || '—'}>
										<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 shrink-0"></span>
										<span class="truncate font-semibold text-foreground">{b.pickup || '—'}</span>
									</div>
									{#if b.dropoff}
										<div class="flex items-center gap-1.5 min-w-0" title={b.dropoff}>
											<span class="w-1.5 h-1.5 rounded-full bg-rose-500 shrink-0"></span>
											<span class="truncate text-muted-foreground">{b.dropoff}</span>
										</div>
									{/if}
								</div>
							</td>

							<!-- 6. Rider / Group Members & Split -->
							<td class="py-2.5 px-2.5">
								{#if b.kind === 'group'}
									<div class="text-xs font-bold text-foreground">
										{b.member_count || 1}/{b.max_members || 10} members
									</div>
									<div class="text-[10px] text-muted-foreground">
										{formatPaymentMethod(b.bill_split_mode || b.payment_method)}
									</div>
									{#if dl}
										<span class="inline-block mt-0.5 text-[10px] font-bold {dl.late ? 'text-rose-600' : 'text-amber-600'}">
											{dl.text}
										</span>
									{/if}
								{:else if b.driver_name}
									<div class="inline-flex items-center gap-1 font-bold text-foreground">
										<Bike class="w-3 h-3 text-emerald-500 shrink-0" />
										<span class="truncate max-w-[120px]">{b.driver_name}</span>
									</div>
									{#if b.driver_phone}
										<div class="text-[10px] font-mono text-muted-foreground">{b.driver_phone}</div>
									{/if}
									{#if riderEta}
										<div class="text-[10px] font-semibold text-emerald-600 dark:text-emerald-400">
											{riderEta.distanceText} · ~{riderEta.minutesText}
										</div>
									{/if}
								{:else if rState === 'awaiting'}
									<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-rose-500/10 text-rose-600 dark:text-rose-400 border border-rose-500/20 text-[10px] font-bold">
										<span class="w-1.5 h-1.5 rounded-full bg-rose-500 animate-pulse"></span>
										<span>Awaiting Rider</span>
									</span>
								{:else if rState === 'merchant'}
									<span class="text-[10px] text-muted-foreground">Awaiting Store</span>
								{:else if rState === 'not_needed'}
									<span class="text-[10px] text-muted-foreground uppercase">{b.order_type}</span>
								{:else}
									<span class="text-muted-foreground">—</span>
								{/if}
							</td>

							<!-- 7. Status + SLA Warning -->
							<td class="py-2.5 px-2.5 whitespace-nowrap">
								<div class="flex flex-col items-start gap-1">
									{#if b.kind === 'group' || b.kind === 'sourcing'}
										<span class="px-2.5 py-1 rounded-full text-[11px] font-bold border {stBadge.class}">
											{stBadge.label}
										</span>
									{:else}
										<BookingStatusSelect booking={b} onChanged={onReloadQuiet} />
									{/if}
									{#if waitMin >= 10}
										<span
											class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-md bg-rose-500/10 text-rose-600 dark:text-rose-400 border border-rose-500/20 text-[9px] font-bold"
											title={t('ui_long_rider_wait_sla')}
										>
											<AlertTriangle class="w-2.5 h-2.5" />
											<span>{formatWaitDuration(waitMin)}</span>
										</span>
									{/if}
								</div>
							</td>

							<!-- 8. Amount (Per-Row Native Currency!) + Payment -->
							<td class="py-2.5 px-2.5 text-right whitespace-nowrap">
								<span class="text-xs sm:text-sm font-black text-foreground font-mono block">
									{formatBookingMoney(b.amount, b.currency)}
								</span>
								{#if pmLabel}
									<span class="inline-flex items-center gap-1 text-[10px] font-semibold text-muted-foreground mt-0.5">
										<CreditCard class="w-2.5 h-2.5" />
										<span>{pmLabel}</span>
										{#if b.payment_status === 'paid'}
											<span class="text-emerald-600 dark:text-emerald-400 font-bold">• Paid</span>
										{:else if b.payment_status === 'partial_advance'}
											<span class="text-indigo-600 dark:text-indigo-400 font-bold">• Advance</span>
										{:else if b.payment_status === 'refunded'}
											<span class="text-rose-600 dark:text-rose-400 font-bold">• Refunded</span>
										{/if}
									</span>
								{/if}
							</td>

							<!-- 9. Time -->
							<td class="py-2.5 px-2.5 whitespace-nowrap text-muted-foreground" title={formatBookingDate(b.created_at)}>
								<div class="text-[11px] font-semibold text-foreground">
									{formatBookingDateCompact(b.created_at)}
								</div>
								<div class="text-[10px] text-muted-foreground flex items-center gap-1 mt-0.5">
									<Clock class="w-2.5 h-2.5 shrink-0" />
									<span>{timeAgo(b.created_at, isBn)}</span>
								</div>
							</td>

							<!-- 10. Context-Aware Row Actions -->
							<td
								class="py-2.5 px-3 text-right sticky right-0 z-10 bg-card group-hover:bg-accent/50 border-l border-border shadow-[-6px_0_12px_-4px_rgba(0,0,0,0.08)] whitespace-nowrap"
							>
								<div class="inline-flex items-center justify-end gap-1">
									{#if b.kind === 'group'}
										{#if showArchived}
											<Button
												variant="ghost"
												size="sm"
												class="h-7 px-2 text-emerald-600 hover:bg-emerald-500/10 text-xs font-bold cursor-pointer"
												disabled={restoringGroupId === b.id}
												onclick={() => onRestoreGroup(b.id)}
											>
												<RotateCcw class="w-3.5 h-3.5 mr-1" />
												Restore
											</Button>
										{:else}
											{#if (b.status || '').toLowerCase() === 'locked' && canEditOrders}
												<button
													type="button"
													disabled={unlockingGroupId === b.id}
													onclick={() => onUnlockGroup(b.id)}
													title="Unlock Group Order to Open"
													class="inline-flex h-7 w-7 items-center justify-center rounded-lg border border-amber-300 bg-amber-500/10 text-amber-700 hover:bg-amber-500/20 cursor-pointer"
												>
													<Unlock class="w-3.5 h-3.5" />
												</button>
											{/if}
											{#if canEditOrders && !['cancelled', 'completed'].includes((b.status || '').toLowerCase())}
												<button
													type="button"
													onclick={() => onCancelGroup(b.id)}
													title="Cancel Group Order"
													class="inline-flex h-7 w-7 items-center justify-center rounded-lg border border-border hover:border-rose-400 text-rose-600 hover:bg-rose-500/10 cursor-pointer"
												>
													<XCircle class="w-3.5 h-3.5" />
												</button>
											{/if}
											{#if canDeleteOrders}
												<button
													type="button"
													onclick={() => onDeleteGroup(b.id)}
													title="Move Group Order to Trash"
													class="inline-flex h-7 w-7 items-center justify-center rounded-lg border border-border hover:border-rose-400 text-rose-600 hover:bg-rose-500/10 cursor-pointer"
												>
													<Trash2 class="w-3.5 h-3.5" />
												</button>
											{/if}
											<a
												href={detailHref(b)}
												class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-primary/10 hover:bg-primary text-primary hover:text-white text-[11px] font-bold transition-all cursor-pointer"
											>
												<Eye class="w-3.5 h-3.5" />
												<span>{t('view')}</span>
											</a>
										{/if}
									{:else}
										{#if b.kind === 'food'}
											<a
												href={`/orders/${b.id}/invoice`}
												target="_blank"
												rel="noopener noreferrer"
												title={t('ui_view_vat_invoice')}
												class="inline-flex h-7 w-7 items-center justify-center rounded-lg border border-border bg-card text-muted-foreground hover:text-emerald-600 hover:border-emerald-400 transition-colors"
											>
												<Receipt class="w-3.5 h-3.5" />
											</a>
										{/if}
										{#if b.kind !== 'sourcing' && b.kind !== 'service'}
											<ArchiveAction
												entityType={b.kind === 'food' ? 'order' : b.kind}
												id={b.id}
												label={b.ref}
												archived={Boolean(b.archived)}
												allowed={['delivered', 'cancelled', 'refunded', 'completed', 'pending', 'placed', 'confirmed'].includes(
													String(b.status || b.unified_status).toLowerCase()
												)}
												size="sm"
												iconOnly
												onDone={onReloadQuiet}
											/>
										{/if}
										<a
											href={detailHref(b)}
											class="inline-flex items-center justify-center gap-1 px-2.5 py-1.5 rounded-lg bg-primary/10 hover:bg-primary text-primary hover:text-white text-[11px] font-bold transition-all cursor-pointer"
											title={t('view_full_details')}
										>
											<span>{t('view')}</span>
											<ArrowRight class="w-3 h-3" />
										</a>
									{/if}
								</div>
							</td>
						</tr>
					{/each}
				{/if}
			</tbody>
		</table>
	</div>

	<!-- Pagination Footer (Zero Native <select> — uses FilterDropdown) -->
	{#if data && data.total > 0}
		<div class="p-3.5 sm:p-4 border-t border-border flex flex-col sm:flex-row items-center justify-between gap-3 text-xs">
			<div class="w-full sm:w-auto text-muted-foreground flex items-center justify-between sm:justify-start gap-2.5 flex-wrap">
				<span>
					{t('showing')}
					<strong class="text-foreground font-mono">{formatNumber(offset + 1)}</strong>–<strong class="text-foreground font-mono"
						>{formatNumber(Math.min(offset + pageSize, data.total))}</strong
					>
					{t('of')}
					<strong class="text-foreground font-mono">{formatNumber(data.total)}</strong>
				</span>
				<FilterDropdown
					value={String(pageSize)}
					options={perPageOptions}
					allLabel={`${pageSize} / page`}
					searchable={false}
					widthClass="w-32"
					menuWidthClass="w-36"
					onchange={(v) => {
						const parsed = parseInt(v, 10);
						if ([20, 30, 50, 100].includes(parsed)) onPageSizeChange(parsed);
					}}
				/>
			</div>

			<div class="flex items-center gap-2 w-full sm:w-auto justify-end">
				<Button
					variant="outline"
					size="sm"
					disabled={offset === 0 || loading}
					onclick={() => onPageChange(Math.max(0, offset - pageSize))}
					class="flex-1 sm:flex-none justify-center rounded-xl border-border text-xs font-bold cursor-pointer gap-1"
				>
					<ChevronLeft class="w-3.5 h-3.5" />
					<span>{t('prev')}</span>
				</Button>
				<Button
					variant="outline"
					size="sm"
					disabled={offset + pageSize >= data.total || loading}
					onclick={() => onPageChange(offset + pageSize)}
					class="flex-1 sm:flex-none justify-center rounded-xl border-border text-xs font-bold cursor-pointer gap-1"
				>
					<span>{t('next')}</span>
					<ChevronRight class="w-3.5 h-3.5" />
				</Button>
			</div>
		</div>
	{/if}
</Card>
