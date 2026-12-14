<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { page } from '$app/state';
	import { replaceState } from '$app/navigation';
	import { api } from '$lib/api';
	import { t, i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import ArchiveAction from '$lib/components/admin/ArchiveAction.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import { getRiderEta } from '$lib/utils/rider-eta';
	import JournalModal from '$lib/components/admin/journal-modal.svelte';
	let journalOrderId = $state<string | null>(null);
	import {
		Search,
		RefreshCw,
		Eye,
		ShoppingBag,
		ChevronLeft,
		ChevronRight,
		RotateCcw,
		CheckCircle2,
		Bike,
		X,
		Radio,
		Phone,
		Receipt,
		Store,
		CreditCard,
		Wallet,
		Calendar
	} from 'lucide-svelte';
	import FilterDropdown, { type FilterOption } from '$lib/components/admin/FilterDropdown.svelte';
	import OrderStatusSelect from './_components/OrderStatusSelect.svelte';
	import PresenceAvatars from '$lib/components/shared/PresenceAvatars.svelte';
	import { presence } from '$lib/stores/presence.svelte';

	interface OrderRow {
		id: string | number;
		order_number: string;
		customer_name: string;
		customer_phone: string;
		restaurant_name?: string;
		merchant_name?: string;
		grand_total?: number;
		total_amount?: number;
		currency?: string;
		payment_method: string;
		payment_status: string;
		status: string;
		call_status?: string;
		driver_id?: string | null;
		driver_name?: string | null;
		order_type: string;
		created_at: string;
		delivery_lat?: number;
		delivery_lng?: number;
		rider_lat?: number;
		rider_lng?: number;
		rider_location_updated_at?: string;
		item_images?: string[];
		items_summary?: string;
	}

	interface OrdersResponseData {
		orders: OrderRow[];
		total: number;
		page: number;
		limit: number;
		total_pages: number;
		counts_by_tab: Record<string, number>;
	}

	interface MerchantFilterItem {
		id: string;
		business_name: string;
		business_type?: string;
		logo_url?: string;
		order_count?: number;
		country?: { code?: string };
	}

	let loading = $state(true);
	let orders = $state<OrderRow[]>([]);
	let merchants = $state<MerchantFilterItem[]>([]);
	let total = $state(0);
	let currentPage = $state(1);
	let totalPages = $state(1);
	let tabCounts = $state<Record<string, number>>({});

	// Filter state (synced with URL query params)
	let selectedStatus = $state('PLACED');
	let searchQuery = $state('');
	let selectedMerchant = $state('ALL');
	let paymentMethod = $state('ALL');
	let paymentStatus = $state('ALL');
	let dateFrom = $state('');
	let dateTo = $state('');

	// Auto-refresh state
	let autoRefresh = $state(false);
	let refreshTimer: ReturnType<typeof setInterval> | null = null;

	// Bulk selection state
	let selectedIds = $state<string[]>([]);
	let bulkProcessing = $state(false);

	const tabs = $derived([
		{ id: 'PLACED', label: t('status_placed') },
		{ id: 'PREPARING', label: t('status_preparing') },
		{ id: 'READY_FOR_PICKUP', label: t('status_ready') },
		{ id: 'RIDER_ASSIGNED', label: t('status_rider_assigned') },
		{ id: 'PICKED_UP', label: t('status_on_the_way') },
		{ id: 'DELIVERED', label: t('status_delivered') },
		{ id: 'CANCELLED', label: t('status_cancelled') },
		{ id: 'ALL', label: t('admin_tab_all') }
	]);

	const hasActiveFilters = $derived(
		selectedStatus !== 'PLACED' ||
			searchQuery.trim() !== '' ||
			selectedMerchant !== 'ALL' ||
			paymentMethod !== 'ALL' ||
			paymentStatus !== 'ALL' ||
			dateFrom !== '' ||
			dateTo !== ''
	);

	const merchantFilterOptions = $derived.by((): FilterOption[] =>
		[...merchants]
			.sort((a, b) => (b.order_count ?? 0) - (a.order_count ?? 0) || a.business_name.localeCompare(b.business_name))
			.map((m) => ({
				value: m.id,
				label: m.business_name,
				sublabel: m.business_type ? m.business_type.replace(/_/g, ' ') : undefined,
				badge: m.country?.code ? m.country.code.toUpperCase() : undefined,
				count: m.order_count ?? 0,
				imageUrl: m.logo_url || null
			}))
	);

	const paymentMethodOptions = $derived<FilterOption[]>([
		{ value: 'cod', label: t('pm_cod'), dotColor: 'amber' },
		{ value: 'bkash', label: t('pm_bkash'), dotColor: 'rose' },
		{ value: 'nagad', label: t('pm_nagad'), dotColor: 'amber' },
		{ value: 'rocket', label: t('pm_rocket'), dotColor: 'indigo' },
		{ value: 'wallet', label: t('pm_wallet'), dotColor: 'emerald' },
		{ value: 'card', label: t('pm_card'), dotColor: 'indigo' }
	]);

	const paymentStatusOptions = $derived<FilterOption[]>([
		{ value: 'paid', label: t('paid'), dotColor: 'emerald' },
		{ value: 'pending', label: t('admin_unpaid'), dotColor: 'amber' },
		{ value: 'refunded', label: t('status_refunded'), dotColor: 'rose' }
	]);

	async function loadMerchants() {
		try {
			const res = await api.get<unknown>('/admin/stores');
			if (res.success && res.data) {
				const raw = Array.isArray(res.data)
					? res.data
					: ((res.data as any).stores ?? (res.data as any).items ?? (res.data as any).data ?? []);
				if (Array.isArray(raw)) {
					merchants = raw;
				}
			}
		} catch {
			// non-blocking
		}
	}

	function applyDatePreset(days: number) {
		const now = new Date();
		const toStr = now.toISOString().slice(0, 10);
		const from = new Date(now);
		from.setDate(now.getDate() - (days - 1));
		dateFrom = from.toISOString().slice(0, 10);
		dateTo = toStr;
		handleFilterChange();
	}

	const allSelected = $derived(
		orders.length > 0 && orders.every((o) => selectedIds.includes(String(o.id)))
	);

	const selectedPendingCount = $derived(
		orders.filter(
			(o) =>
				selectedIds.includes(String(o.id)) &&
				['PENDING', 'PLACED'].includes((o.status || '').toUpperCase())
		).length
	);

	function getTabCount(id: string): number {
		if (tabCounts[id] !== undefined) return tabCounts[id];
		const lower = id.toLowerCase();
		if (tabCounts[lower] !== undefined) return tabCounts[lower];
		return 0;
	}

	function syncUrlQuery(targetPage: number) {
		const params = new URLSearchParams();
		if (selectedStatus) params.set('status', selectedStatus);
		if (searchQuery.trim()) params.set('search', searchQuery.trim());
		if (targetPage > 1) params.set('page', String(targetPage));
		if (selectedMerchant && selectedMerchant !== 'ALL') params.set('merchant_id', selectedMerchant);
		if (paymentMethod && paymentMethod !== 'ALL') params.set('payment_method', paymentMethod);
		if (paymentStatus && paymentStatus !== 'ALL') params.set('payment_status', paymentStatus);
		if (dateFrom) params.set('date_from', dateFrom);
		if (dateTo) params.set('date_to', dateTo);

		const qs = params.toString();
		const nextUrl = qs ? `/admin/orders?${qs}` : '/admin/orders';
		try {
			replaceState(nextUrl, {});
		} catch {
			// ignore navigation race
		}
	}

	let activeRequestId = 0;

	async function loadOrders(targetPage = 1, opts: { silent?: boolean; skipUrlSync?: boolean } = {}) {
		const reqId = ++activeRequestId;
		try {
			if (!opts.silent) loading = true;
			currentPage = targetPage;

			if (!opts.skipUrlSync) {
				syncUrlQuery(currentPage);
			}

			const params = new URLSearchParams();
			params.set('page', String(currentPage));
			params.set('limit', '12');
			params.set('status', selectedStatus);
			if (searchQuery.trim()) params.set('search', searchQuery.trim());
			if (selectedMerchant !== 'ALL') params.set('merchant_id', selectedMerchant);
			if (paymentMethod !== 'ALL') params.set('payment_method', paymentMethod);
			if (paymentStatus !== 'ALL') params.set('payment_status', paymentStatus);
			if (dateFrom) params.set('date_from', dateFrom);
			if (dateTo) params.set('date_to', dateTo);

			const res = await api.get<OrdersResponseData>(`/admin/orders?${params.toString()}`);
			if (reqId !== activeRequestId) return;

			if (res.success && res.data) {
				orders = res.data.orders || [];
				total = res.data.total ?? 0;
				totalPages = res.data.total_pages ?? 1;
				tabCounts = res.data.counts_by_tab || {};

				if (currentPage > totalPages && totalPages > 0) {
					loadOrders(totalPages, opts);
					return;
				}

				if (opts.silent) {
					// Retain only IDs that still exist on the current page
					const currentIds = new Set(orders.map((o) => String(o.id)));
					selectedIds = selectedIds.filter((id) => currentIds.has(id));
				} else {
					selectedIds = [];
				}
			} else if (!opts.silent) {
				toast.error(
					res.error ||
						(t('failed_to_load_orders_list'))
				);
			}
		} catch (err: any) {
			if (reqId !== activeRequestId) return;
			if (!opts.silent) {
				toast.error(
					err?.message ||
						(t('could_not_connect_to_server'))
				);
			}
		} finally {
			if (reqId === activeRequestId && !opts.silent) loading = false;
		}
	}

	$effect(() => {
		presence.setPresenceContext({
			routeKey: '/admin/orders',
			subTab: selectedStatus
		});
	});

	function handleTabChange(status: string) {
		selectedStatus = status;
		loadOrders(1);
	}

	let searchDebounceTimer: ReturnType<typeof setTimeout> | null = null;
	function handleSearchInput() {
		if (searchDebounceTimer) clearTimeout(searchDebounceTimer);
		searchDebounceTimer = setTimeout(() => {
			loadOrders(1);
		}, 350);
	}

	function handleSearch(e: Event) {
		e.preventDefault();
		if (searchDebounceTimer) clearTimeout(searchDebounceTimer);
		loadOrders(1);
	}

	function handleFilterChange() {
		if (dateFrom && dateTo && dateFrom > dateTo) {
			toast.error(
				t('from_date_cannot_be_after_to_date')
			);
			return;
		}
		loadOrders(1);
	}

	onDestroy(() => {
		if (searchDebounceTimer) clearTimeout(searchDebounceTimer);
		if (refreshTimer) clearInterval(refreshTimer);
	});

	function clearFilters() {
		selectedStatus = 'PLACED';
		searchQuery = '';
		selectedMerchant = 'ALL';
		paymentMethod = 'ALL';
		paymentStatus = 'ALL';
		dateFrom = '';
		dateTo = '';
		loadOrders(1);
	}

	function toggleAutoRefresh() {
		autoRefresh = !autoRefresh;
		if (refreshTimer) {
			clearInterval(refreshTimer);
			refreshTimer = null;
		}
		if (autoRefresh) {
			refreshTimer = setInterval(() => {
				if (!loading && !bulkProcessing) {
					loadOrders(currentPage, { silent: true, skipUrlSync: true });
				}
			}, 30000);
			toast.success(
				t('autorefresh_enabled_every_30s')
			);
		} else {
			toast.info(
				t('autorefresh_paused')
			);
		}
	}

	function toggleSelectAll() {
		if (allSelected) {
			selectedIds = [];
		} else {
			selectedIds = orders.map((o) => String(o.id));
		}
	}

	function toggleSelectOne(id: string | number) {
		const key = String(id);
		if (selectedIds.includes(key)) {
			selectedIds = selectedIds.filter((item) => item !== key);
		} else {
			selectedIds = [...selectedIds, key];
		}
	}

	async function bulkConfirmSelected() {
		const selectedRows = orders.filter((o) => selectedIds.includes(String(o.id)));
		const pendingOrders = selectedRows.filter(
			(o) => ['PENDING', 'PLACED'].includes((o.status || '').toUpperCase())
		);
		const alreadyConfirmed = selectedRows.filter(
			(o) => (o.status || '').toUpperCase() === 'CONFIRMED' && !o.driver_id
		);

		if (pendingOrders.length === 0) {
			if (alreadyConfirmed.length > 0) {
				toast.info(
					t('selected_orders_are_already_confirmed_awaiting_rid')
				);
			} else {
				toast.info(
					t('no_newplaced_orders_among_the_selected_rows')
				);
			}
			return;
		}

		try {
			bulkProcessing = true;
			const succeededList: string[] = [];
			const failedList: { num: string; reason: string }[] = [];

			// Limit concurrency to 4 requests at a time
			const concurrency = 4;
			for (let i = 0; i < pendingOrders.length; i += concurrency) {
				const chunk = pendingOrders.slice(i, i + concurrency);
				const chunkResults = await Promise.allSettled(
					chunk.map((ord) =>
						api.put(`/admin/orders/${ord.id}/status`, { status: 'CONFIRMED' })
					)
				);
				chunkResults.forEach((res, idx) => {
					const ord = chunk[idx];
					if (res.status === 'fulfilled' && res.value?.success) {
						succeededList.push(ord.order_number);
					} else {
						const errReason =
							res.status === 'fulfilled'
								? res.value?.error || res.value?.message || 'Failed'
								: String(res.reason);
						failedList.push({ num: ord.order_number, reason: errReason });
					}
				});
			}

			if (succeededList.length > 0 && failedList.length === 0) {
				toast.success(
					t('ui_order_s_confirmed_successfully', { p0: succeededList.length })
				);
			} else if (succeededList.length > 0 && failedList.length > 0) {
				const failedDetails = failedList
					.slice(0, 2)
					.map((f) => `#${f.num}: ${f.reason}`)
					.join('; ');
				toast.warning(
					t('ui_confirmed_failed', { p0: succeededList.length, p1: failedList.length, p2: failedDetails })
				);
			} else {
				const failedDetails = failedList
					.slice(0, 2)
					.map((f) => `#${f.num}: ${f.reason}`)
					.join('; ');
				toast.error(
					t('ui_all_orders_failed_to_confirm', { p0: failedDetails })
				);
			}
			selectedIds = [];
			await loadOrders(currentPage, { skipUrlSync: true });
		} finally {
			bulkProcessing = false;
		}
	}

	function formatDhakaDateTime(dateStr: string): string {
		try {
			const d = new Date(dateStr);
			if (isNaN(d.getTime())) return dateStr;
			return new Intl.DateTimeFormat(i18n.intlLocale, {
				timeZone: i18n.timezone,
				year: 'numeric',
				month: '2-digit',
				day: '2-digit',
				hour: '2-digit',
				minute: '2-digit',
				second: '2-digit',
				hour12: true
			}).format(d);
		} catch {
			return dateStr;
		}
	}

	function readFiltersFromUrl() {
		const sp = page.url.searchParams;
		selectedStatus = sp.get('status') || 'PLACED';
		searchQuery = sp.get('search') || '';
		selectedMerchant = sp.get('merchant_id') || 'ALL';
		paymentMethod = sp.get('payment_method') || 'ALL';
		paymentStatus = sp.get('payment_status') || 'ALL';
		dateFrom = sp.get('date_from') || '';
		dateTo = sp.get('date_to') || '';
		const parsedPage = parseInt(sp.get('page') || '1', 10);
		return Number.isFinite(parsedPage) && parsedPage > 0 ? parsedPage : 1;
	}

	onMount(() => {
		const initialPage = readFiltersFromUrl();
		loadMerchants();
		loadOrders(initialPage);

		const onPopState = () => {
			const targetPage = readFiltersFromUrl();
			loadOrders(targetPage, { skipUrlSync: true });
		};
		window.addEventListener('popstate', onPopState);

		return () => {
			window.removeEventListener('popstate', onPopState);
		};
	});

	onDestroy(() => {
		if (refreshTimer) {
			clearInterval(refreshTimer);
			refreshTimer = null;
		}
	});

	function getStatusBadgeClass(status: string): string {
		const s = (status || '').toUpperCase();
		switch (s) {
			case 'PENDING':
			case 'PLACED':
				return 'bg-blue-50 text-blue-700 border-blue-200';
			case 'CONFIRMED':
			case 'ACCEPTED_BY_RESTAURANT':
				return 'bg-indigo-50 text-indigo-700 border-indigo-200';
			case 'PREPARING':
				return 'bg-purple-50 text-purple-700 border-purple-200';
			case 'READY':
			case 'READY_FOR_PICKUP':
				return 'bg-amber-50 text-amber-700 border-amber-200';
			case 'RIDER_ASSIGNED':
			case 'ASSIGNED':
				return 'bg-indigo-50 text-indigo-700 border-indigo-200';
			case 'PICKED_UP':
			case 'ON_THE_WAY':
				return 'bg-cyan-50 text-cyan-700 border-cyan-200';
			case 'DELIVERED':
				return 'bg-emerald-50 text-emerald-700 border-emerald-200';
			case 'CANCELLED':
			case 'REFUNDED':
				return 'bg-rose-50 text-rose-700 border-rose-200';
			default:
				return 'bg-slate-50 text-slate-700 border-slate-200';
		}
	}

	function getStatusLabel(status: string): string {
		const s = (status || '').toUpperCase();
		switch (s) {
			case 'PENDING':
			case 'PLACED':
				return t('status_placed');
			case 'CONFIRMED':
			case 'ACCEPTED_BY_RESTAURANT':
				return t('status_confirmed');
			case 'PREPARING':
				return t('status_preparing');
			case 'READY':
			case 'READY_FOR_PICKUP':
				return t('status_ready');
			case 'RIDER_ASSIGNED':
			case 'ASSIGNED':
				return t('status_rider_assigned');
			case 'PICKED_UP':
				return t('status_picked_up');
			case 'ON_THE_WAY':
				return t('status_on_the_way');
			case 'DELIVERED':
				return t('status_delivered');
			case 'CANCELLED':
				return t('status_cancelled');
			case 'REFUNDED':
				return t('status_refunded');
			default:
				return status;
		}
	}

	function getPaymentMethodLabel(pm: string): string {
		const m = (pm || '').toLowerCase();
		switch (m) {
			case 'bkash':
				return t('pm_bkash');
			case 'nagad':
				return t('pm_nagad');
			case 'rocket':
				return t('pm_rocket');
			case 'card':
				return t('pm_card');
			case 'wallet':
				return t('pm_wallet');
			case 'cod':
			case 'cash':
				return t('pm_cod');
			default:
				return pm ? pm.toUpperCase() : t('pm_cod');
		}
	}

	function getPaymentStatusMeta(ps: string) {
		const s = (ps || '').toLowerCase();
		if (s === 'paid') {
			return { label: t('paid'), class: 'text-emerald-600' };
		}
		if (s === 'refunded') {
			return { label: t('status_refunded'), class: 'text-rose-600' };
		}
		return { label: t('admin_unpaid'), class: 'text-amber-600' };
	}

	function getOrderTypeLabel(orderType?: string): string {
		const ot = (orderType || '').toLowerCase();
		switch (ot) {
			case 'delivery':
				return t('otype_delivery');
			case 'pickup':
				return t('otype_pickup');
			case 'dine_in':
				return t('otype_dine_in');
			case 'mart':
			case 'grocery':
				return t('otype_mart');
			default:
				return orderType || t('otype_delivery');
		}
	}

	function getCallStatusBadge(callStatus?: string) {
		const cs = (callStatus || '').toUpperCase();
		switch (cs) {
			case 'CONFIRMED_BY_PHONE':
				return {
					label: t('admin_call_confirmed'),
					class: 'bg-emerald-50 text-emerald-700 border-emerald-200'
				};
			case 'BUSY':
				return {
					label: t('admin_call_busy'),
					class: 'bg-amber-50 text-amber-700 border-amber-200'
				};
			case 'NO_RESPONSE':
				return {
					label: t('admin_call_no_resp'),
					class: 'bg-rose-50 text-rose-700 border-rose-200'
				};
			case 'CANCELLED_BY_CUSTOMER':
				return {
					label: t('ord_call_cancelled_by_customer'),
					class: 'bg-rose-100 text-rose-800 border-rose-300'
				};
			default:
				return {
					label: t('admin_call_pending'),
					class: 'bg-slate-100 text-slate-600 border-slate-200'
				};
		}
	}

	function formatShortDate(iso: string): string {
		const localeTag = i18n.locale === 'bn' ? 'bn-BD' : 'en-US';
		const d = new Date(iso);
		const datePart = d.toLocaleDateString(localeTag, { day: 'numeric', month: 'short' });
		const timePart = d.toLocaleTimeString(localeTag, { hour: '2-digit', minute: '2-digit' });
		return `${datePart} · ${timePart}`;
	}
</script>

<svelte:head>
	<title>{t('admin_title_orders')} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-5 max-w-7xl mx-auto">
	<!-- Status Pipeline Tabs -->
	<div class="bg-white p-2 rounded-2xl border border-slate-200/80 shadow-xs overflow-x-auto">
		<div class="flex items-center gap-1.5 min-w-max" role="tablist" aria-label={t('admin_tab_all')}>
			{#each tabs as tab}
				{@const active = selectedStatus === tab.id}
				{@const count = getTabCount(tab.id)}
				<button
					type="button"
					role="tab"
					aria-selected={active}
					onclick={() => handleTabChange(tab.id)}
					class="px-3.5 py-2 rounded-xl text-xs font-semibold transition-all flex items-center gap-1.5 {active
						? 'bg-[#5B4DFF] text-white shadow-md shadow-[#5B4DFF]/25'
						: 'text-slate-600 hover:bg-slate-100 hover:text-slate-900'}"
				>
					<span>{tab.label}</span>
					<span
						class="text-[10px] px-1.5 py-0.5 rounded-full {active
							? 'bg-white/20 text-white font-bold'
							: 'bg-slate-100 text-slate-500'}"
					>
						{formatNumber(count)}
					</span>
					<PresenceAvatars users={presence.othersOnTab('/admin/orders', tab.id)} size="xs" max={2} />
				</button>
			{/each}
		</div>
	</div>

	<!-- Search & Advanced Filter Bar -->
	<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
		<CardContent class="p-4 space-y-3">
			<form onsubmit={handleSearch} class="flex flex-col sm:flex-row items-center gap-2.5">
				<div class="relative flex-1 w-full">
					<Search class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
					<Input
						bind:value={searchQuery}
						oninput={handleSearchInput}
						placeholder={t('admin_orders_search_ph')}
						class="pl-10 h-10 bg-slate-50/70 border-slate-200/80 rounded-xl text-xs focus-visible:ring-[#5B4DFF]"
					/>
				</div>
				<Button
					type="submit"
					class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-10 px-5 rounded-xl text-xs font-medium w-full sm:w-auto cursor-pointer"
				>
					<Search class="w-3.5 h-3.5 mr-1.5" />
					<span>{t('admin_search_btn')}</span>
				</Button>
				<Button
					type="button"
					variant="outline"
					class="rounded-xl border-slate-200 bg-white hover:bg-slate-50 text-slate-700 shadow-2xs h-10 px-3.5 flex items-center gap-1.5 text-xs font-medium cursor-pointer"
					onclick={() => loadOrders(currentPage)}
					disabled={loading}
				>
					<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-[#5B4DFF]' : ''}" />
					<span>{t('refresh')}</span>
				</Button>
				<Button
					type="button"
					variant="outline"
					class="rounded-xl h-10 px-3.5 text-xs font-semibold flex items-center gap-1.5 transition-colors cursor-pointer {autoRefresh
						? 'border-emerald-300 bg-emerald-50 text-emerald-700 hover:bg-emerald-100'
						: 'border-slate-200 bg-white hover:bg-slate-50 text-slate-700'}"
					onclick={toggleAutoRefresh}
				>
					<Radio class="w-3.5 h-3.5 {autoRefresh ? 'animate-pulse text-emerald-600' : 'text-slate-400'}" />
					<span>{t('ord_auto_refresh')} ({formatNumber(30)}s)</span>
				</Button>
			</form>

			<div class="flex flex-wrap items-center gap-2.5 pt-1">
				<!-- Store / Merchant Filter (Searchable + Logo + Country + Order Count) -->
				<FilterDropdown
					bind:value={selectedMerchant}
					options={merchantFilterOptions}
					allLabel="All Stores / Merchants"
					allCount={merchants.length}
					placeholder="Search store or merchant..."
					icon={Store}
					widthClass="w-full sm:w-56"
					menuWidthClass="w-72"
					onchange={() => handleFilterChange()}
				/>

				<!-- Payment Method Filter -->
				<FilterDropdown
					bind:value={paymentMethod}
					options={paymentMethodOptions}
					allLabel={t('ord_filter_payment_method')}
					searchable={false}
					icon={CreditCard}
					widthClass="w-full sm:w-44"
					menuWidthClass="w-52"
					onchange={() => handleFilterChange()}
				/>

				<!-- Payment Status Filter -->
				<FilterDropdown
					bind:value={paymentStatus}
					options={paymentStatusOptions}
					allLabel={t('ord_filter_payment_status')}
					searchable={false}
					icon={Wallet}
					widthClass="w-full sm:w-44"
					menuWidthClass="w-48"
					onchange={() => handleFilterChange()}
				/>

				<!-- Unified Date Range Pill -->
				<div
					class="flex flex-wrap sm:flex-nowrap items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/90 dark:bg-slate-800/80 px-2.5 h-auto sm:h-10 py-1.5 sm:py-0"
				>
					<Calendar class="size-3.5 text-slate-400 shrink-0" />
					<input
						id="filter-date-from"
						type="date"
						bind:value={dateFrom}
						max={dateTo || undefined}
						onchange={handleFilterChange}
						aria-label={t('ord_filter_from_date')}
						title={t('ord_filter_from_date')}
						class="bg-transparent text-xs font-semibold text-slate-700 dark:text-slate-200 focus:outline-none w-[112px] cursor-pointer"
					/>
					<span class="text-slate-300 dark:text-slate-600 text-xs font-bold">→</span>
					<input
						id="filter-date-to"
						type="date"
						bind:value={dateTo}
						min={dateFrom || undefined}
						onchange={handleFilterChange}
						aria-label={t('ord_filter_to_date')}
						title={t('ord_filter_to_date')}
						class="bg-transparent text-xs font-semibold text-slate-700 dark:text-slate-200 focus:outline-none w-[112px] cursor-pointer"
					/>
					{#if dateFrom || dateTo}
						<button
							type="button"
							onclick={() => {
								dateFrom = '';
								dateTo = '';
								handleFilterChange();
							}}
							aria-label="Clear dates"
							class="p-0.5 rounded-md text-slate-400 hover:text-rose-600 hover:bg-rose-50 cursor-pointer"
						>
							<X class="size-3.5" />
						</button>
					{/if}
				</div>

				<!-- Quick Date Presets -->
				<div class="inline-flex items-center rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 p-0.5 h-10 shrink-0">
					{#each [
						{ label: 'Today', days: 1 },
						{ label: '7D', days: 7 },
						{ label: '30D', days: 30 }
					] as preset}
						<button
							type="button"
							onclick={() => applyDatePreset(preset.days)}
							class="px-2.5 h-full rounded-lg text-[11px] font-bold text-slate-600 dark:text-slate-300 hover:bg-[#5B4DFF]/10 hover:text-[#5B4DFF] transition-colors cursor-pointer"
						>
							{preset.label}
						</button>
					{/each}
				</div>

				{#if hasActiveFilters}
					<Button
						type="button"
						variant="outline"
						class="h-10 px-3.5 rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 text-xs font-bold flex items-center gap-1.5 cursor-pointer ml-auto"
						onclick={clearFilters}
					>
						<RotateCcw class="w-3.5 h-3.5" />
						<span>{t('ord_clear_filters')}</span>
					</Button>
				{/if}
			</div>

			{#if selectedMerchant !== 'ALL' || paymentMethod !== 'ALL' || paymentStatus !== 'ALL' || dateFrom || dateTo}
				<div class="flex flex-wrap items-center gap-2 pt-2 border-t border-slate-100 dark:border-slate-800 text-[11px]">
					<span class="text-slate-400 font-bold uppercase tracking-wider text-[10px]">Active:</span>
					{#if selectedMerchant !== 'ALL'}
						{@const activeM = merchants.find((m) => m.id === selectedMerchant)}
						<button
							type="button"
							onclick={() => {
								selectedMerchant = 'ALL';
								handleFilterChange();
							}}
							class="inline-flex items-center gap-1.5 rounded-full border border-[#5B4DFF]/30 bg-[#5B4DFF]/10 px-2.5 py-0.5 font-bold text-[#4338CA] cursor-pointer"
						>
							<Store class="size-3" />
							<span>{activeM?.business_name || 'Store'}</span>
							<span class="opacity-70">({formatNumber(total)})</span>
							<X class="size-3" />
						</button>
					{/if}
					{#if paymentMethod !== 'ALL'}
						<button
							type="button"
							onclick={() => {
								paymentMethod = 'ALL';
								handleFilterChange();
							}}
							class="inline-flex items-center gap-1.5 rounded-full border border-slate-200 bg-slate-100 px-2.5 py-0.5 font-bold text-slate-700 cursor-pointer"
						>
							<CreditCard class="size-3" />
							<span>{getPaymentMethodLabel(paymentMethod)}</span>
							<X class="size-3" />
						</button>
					{/if}
					{#if paymentStatus !== 'ALL'}
						<button
							type="button"
							onclick={() => {
								paymentStatus = 'ALL';
								handleFilterChange();
							}}
							class="inline-flex items-center gap-1.5 rounded-full border border-emerald-200 bg-emerald-50 px-2.5 py-0.5 font-bold text-emerald-700 cursor-pointer"
						>
							<span>{getPaymentStatusMeta(paymentStatus).label}</span>
							<X class="size-3" />
						</button>
					{/if}
					{#if dateFrom || dateTo}
						<button
							type="button"
							onclick={() => {
								dateFrom = '';
								dateTo = '';
								handleFilterChange();
							}}
							class="inline-flex items-center gap-1.5 rounded-full border border-indigo-200 bg-indigo-50 px-2.5 py-0.5 font-bold text-indigo-700 cursor-pointer"
						>
							<Calendar class="size-3" />
							<span>{dateFrom || '...'} → {dateTo || '...'}</span>
							<X class="size-3" />
						</button>
					{/if}
				</div>
			{/if}
		</CardContent>
	</Card>

	<!-- Bulk Actions Bar -->
	{#if selectedIds.length > 0}
		<div
			class="flex flex-wrap items-center justify-between gap-3 px-4 py-2.5 rounded-2xl bg-[#5B4DFF] text-white shadow-lg shadow-[#5B4DFF]/25"
		>
			<div class="flex items-center gap-2.5 text-xs font-bold">
				<span class="px-2.5 py-1 rounded-full bg-white/20">
					{t('ord_bulk_selected', { count: selectedIds.length })}
				</span>
			</div>
			<div class="flex items-center gap-2">
				<Button
					size="sm"
					class="h-8 px-3.5 rounded-xl bg-white text-[#5B4DFF] hover:bg-slate-100 text-xs font-bold flex items-center gap-1.5"
					onclick={bulkConfirmSelected}
					disabled={bulkProcessing || selectedPendingCount === 0}
				>
					<CheckCircle2 class="w-3.5 h-3.5" />
					<span>
						{t('ord_bulk_confirm')}
						{#if selectedPendingCount > 0}
							({formatNumber(selectedPendingCount)})
						{/if}
					</span>
				</Button>
				<button
					type="button"
					onclick={() => (selectedIds = [])}
					aria-label={t('cancel')}
					class="h-8 w-8 rounded-xl bg-white/15 hover:bg-white/25 flex items-center justify-center transition-colors"
				>
					<X class="w-4 h-4" />
				</button>
			</div>
		</div>
	{/if}

	<!-- Orders Table Card -->
	<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white overflow-hidden">
		<div class="overflow-x-auto">
			<Table.Root class="w-full">
				<Table.Header class="bg-slate-50/70 border-b border-slate-100">
					<Table.Row>
						<Table.Head class="w-9 px-2.5 py-3">
							<input
								type="checkbox"
								checked={allSelected}
								onchange={toggleSelectAll}
								disabled={orders.length === 0}
								aria-label={t('ord_select_all')}
								class="h-3.5 w-3.5 rounded border-slate-300 text-[#5B4DFF] focus:ring-[#5B4DFF] cursor-pointer"
							/>
						</Table.Head>
						<Table.Head class="px-3 py-3 font-bold text-slate-700 text-xs whitespace-nowrap">
							{t('admin_col_order_no')}
						</Table.Head>
						<Table.Head class="px-3 py-3 font-bold text-slate-700 text-xs whitespace-nowrap">
							{t('admin_col_customer')}
						</Table.Head>
						<Table.Head class="px-3 py-3 font-bold text-slate-700 text-xs whitespace-nowrap">
							{t('admin_col_store_type')}
						</Table.Head>
						<Table.Head class="px-3 py-3 font-bold text-slate-700 text-xs whitespace-nowrap">
							{t('admin_col_total_amount')}
						</Table.Head>
						<Table.Head class="px-3 py-3 font-bold text-slate-700 text-xs whitespace-nowrap">
							{t('admin_col_payment')}
						</Table.Head>
						<Table.Head class="px-3 py-3 font-bold text-slate-700 text-xs whitespace-nowrap">
							{t('admin_col_call_verify')}
						</Table.Head>
						<Table.Head class="px-3 py-3 font-bold text-slate-700 text-xs whitespace-nowrap">
							{t('admin_col_status')}
						</Table.Head>
						<Table.Head class="px-3 py-3 font-bold text-slate-700 text-xs text-right whitespace-nowrap">
							{t('admin_col_action')}
						</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#if loading}
						<Table.Row>
							<Table.Cell colspan={9} class="text-center py-12 text-slate-400 text-xs" role="status" aria-live="polite">
								<RefreshCw class="w-5 h-5 animate-spin mx-auto mb-2 text-[#5B4DFF]" />
								<span>{t('loading')}</span>
							</Table.Cell>
						</Table.Row>
					{:else if orders.length > 0}
						{#each orders as ord (ord.id)}
							{@const callBadge = getCallStatusBadge(ord.call_status)}
							{@const payStatus = getPaymentStatusMeta(ord.payment_status)}
							{@const isSelected = selectedIds.includes(String(ord.id))}
							<Table.Row
								class="hover:bg-slate-50/60 transition-colors {isSelected ? 'bg-[#5B4DFF]/[0.04]' : ''}"
							>
								<!-- Checkbox -->
								<Table.Cell class="w-9 px-2.5 py-3">
									<input
										type="checkbox"
										checked={isSelected}
										onchange={() => toggleSelectOne(ord.id)}
										aria-label="{t('ord_select_row')} #{ord.order_number}"
										class="h-3.5 w-3.5 rounded border-slate-300 text-[#5B4DFF] focus:ring-[#5B4DFF] cursor-pointer"
									/>
								</Table.Cell>

								<!-- Order Number + Date & Time combined -->
								<Table.Cell class="px-3 py-3 whitespace-nowrap">
									<div class="flex items-center gap-2.5">
										{#if ord.item_images && ord.item_images.length > 0}
											<div class="relative shrink-0">
												<img
													src={ord.item_images[0]}
													alt={ord.items_summary || ord.order_number}
													class="w-10 h-10 rounded-xl object-cover border border-slate-200/80 shadow-2xs bg-slate-50"
												/>
												{#if ord.item_images.length > 1}
													<span class="absolute -bottom-1 -right-1 bg-slate-800 text-white text-[9px] font-bold px-1 rounded-full">
														+{ord.item_images.length - 1}
													</span>
												{/if}
											</div>
										{:else}
											<div class="w-10 h-10 rounded-xl bg-slate-100 border border-slate-200/60 flex items-center justify-center text-slate-400 shrink-0">
												<ShoppingBag class="w-4 h-4" />
											</div>
										{/if}
										<div class="min-w-0">
											<a
												href="/admin/orders/{ord.id}"
												class="font-bold text-xs text-[#5B4DFF] hover:underline block"
											>
												{ord.order_number}
											</a>
											{#if ord.items_summary}
												<div class="text-[11px] font-medium text-slate-700 truncate max-w-[140px]" title={ord.items_summary}>
													{ord.items_summary}
												</div>
											{/if}
											<div class="flex items-center gap-1.5 mt-0.5">
												<button type="button" class="text-[10px] font-semibold text-emerald-600 hover:underline" onclick={() => (journalOrderId = String(ord.id))}>{t('ord_journal_ledger')}</button>
												<span class="text-[10px] text-slate-300">•</span>
												<span class="text-[10px] text-slate-400 font-mono">{formatShortDate(ord.created_at)}</span>
											</div>
										</div>
									</div>
								</Table.Cell>

								<!-- Customer -->
								<Table.Cell class="px-3 py-3 text-xs max-w-[155px]">
									<div class="font-semibold text-slate-800 truncate" title={ord.customer_name}>
										{ord.customer_name}
									</div>
									<div class="flex items-center gap-1 text-[11px] text-slate-400 whitespace-nowrap">
										{ord.customer_phone}
										{#if ord.customer_phone}
											<a
												href="tel:{String(ord.customer_phone).replace(/[^\d+]/g, '')}"
												title={t('call')}
												aria-label="{t('call_61')}{ord.customer_name}"
												class="inline-flex h-5 w-5 items-center justify-center rounded-full bg-emerald-50 text-emerald-600 transition hover:bg-emerald-100 focus:outline-none focus-visible:ring-2 focus-visible:ring-emerald-400"
											>
												<Phone class="h-3 w-3" aria-hidden="true" />
											</a>
										{/if}
									</div>
								</Table.Cell>

								<!-- Restaurant / Merchant + Order Type + Rider Chip -->
								<Table.Cell class="px-3 py-3 text-xs text-slate-700 max-w-[175px]">
									<div
										class="font-medium truncate"
										title={ord.restaurant_name || ord.merchant_name || (ord.order_type === 'parcel' ? t('parcel_delivery') : t('direct_order'))}
									>
										{ord.restaurant_name || ord.merchant_name || (ord.order_type === 'parcel' ? t('parcel_delivery') : t('direct_order'))}
									</div>
									<div class="flex flex-wrap items-center gap-1 mt-0.5">
										<Badge
											variant="outline"
											class="text-[9px] px-1.5 py-0 border-slate-200 text-slate-500"
										>
											{getOrderTypeLabel(ord.order_type)}
										</Badge>
										{#if ord.driver_name}
											<span
												class="inline-flex items-center gap-1 px-1.5 py-0 rounded-md bg-emerald-50 text-emerald-700 border border-emerald-200 text-[9px] font-semibold max-w-[125px] truncate"
												title="{t('ord_rider_assigned_label')}: {ord.driver_name}"
											>
												<Bike class="w-2.5 h-2.5 shrink-0" />
												<span class="truncate">{ord.driver_name}</span>
											</span>
										{/if}
									</div>
									{@const riderEta = ['DELIVERED', 'CANCELLED', 'REFUNDED'].includes((ord.status || '').toUpperCase())
										? null
										: getRiderEta(ord.rider_lat, ord.rider_lng, ord.delivery_lat, ord.delivery_lng, ord.rider_location_updated_at)}
									{#if riderEta}
										<div class="mt-0.5 text-[10px] font-semibold text-slate-500 whitespace-nowrap {riderEta.stale ? 'opacity-60' : ''}">
											{t('ord_to_customer')}: {riderEta.distanceText} · ~{riderEta.minutesText}{riderEta.stale ? ` (${t('stale_label')})` : ''}
										</div>
									{/if}
								</Table.Cell>

								<!-- Grand Total -->
								<Table.Cell class="px-3 py-3 font-extrabold text-slate-900 text-xs whitespace-nowrap">
									{formatPrice(ord.grand_total ?? ord.total_amount ?? 0, ord.currency)}
								</Table.Cell>

								<!-- Payment -->
								<Table.Cell class="px-3 py-3 text-xs whitespace-nowrap">
									<div class="font-medium text-slate-700">
										{getPaymentMethodLabel(ord.payment_method)}
									</div>
									<span class="text-[10px] font-bold {payStatus.class}">
										{payStatus.label}
									</span>
								</Table.Cell>

								<!-- Call Verification -->
								<Table.Cell class="px-3 py-3 whitespace-nowrap">
									<span
										class="inline-block px-2 py-0.5 rounded-md text-[10px] font-medium border {callBadge.class}"
									>
										{callBadge.label}
									</span>
								</Table.Cell>

								<!-- Status -->
								<Table.Cell class="px-3 py-3 whitespace-nowrap">
									<OrderStatusSelect
											id={String(ord.id)}
											orderNumber={ord.order_number}
											status={ord.status}
											orderType={ord.order_type}
											hasRider={!!ord.driver_id}
											statusLabel={getStatusLabel}
											badgeClass={getStatusBadgeClass}
											onChanged={() => loadOrders(currentPage)}
									/>
								</Table.Cell>

								<!-- Action -->
								<Table.Cell class="px-3 py-3 text-right whitespace-nowrap">
									<a
										href="/admin/orders/{ord.id}"
										title={t("admin_details")}
										aria-label="{t('admin_details')} #{ord.order_number}"
										class="inline-flex h-8 w-8 items-center justify-center rounded-xl border border-slate-200 hover:border-[#5B4DFF] bg-white text-slate-700 hover:text-[#5B4DFF] h-8 px-2.5 text-xs font-medium transition-colors shadow-2xs"
									>
										<Eye class="h-4 w-4" aria-hidden="true" />
									</a>
									<a
										href={`/orders/${ord.id}/invoice`}
										target="_blank"
										rel="noopener noreferrer"
										title={t('ui_view_vat_invoice')}
										class="ml-1.5 inline-flex h-8 w-8 items-center justify-center rounded-xl border border-slate-200 hover:border-emerald-500 bg-white text-slate-700 hover:text-emerald-600 h-8 px-2.5 text-xs font-medium transition-colors shadow-2xs"
									>
										<Receipt class="h-3.5 w-3.5" aria-hidden="true" />
									</a>
									<span class="ml-1.5 inline-block align-middle">
										<ArchiveAction
											entityType="order"
											id={String(ord.id)}
											label={'#' + ord.order_number}
																						allowed={['delivered', 'cancelled', 'refunded', 'completed', 'pending', 'placed', 'confirmed'].includes(String(ord.status).toLowerCase())}
											size="sm" iconOnly
											onDone={() => loadOrders(currentPage)}
										/>
									</span>
								</Table.Cell>
							</Table.Row>
						{/each}
					{:else}
						<Table.Row>
							<Table.Cell colspan={9} class="text-center py-12 text-slate-400 text-xs">
								{t('admin_no_recent_orders')}
							</Table.Cell>
						</Table.Row>
					{/if}
				</Table.Body>
			</Table.Root>
		</div>

		<!-- Pagination Footer -->
		<div class="p-4 border-t border-slate-100 flex items-center justify-between">
			<div class="text-xs text-slate-500">
				{t('admin_page_of', { current: formatNumber(currentPage), total: formatNumber(totalPages || 1) })}
				({formatNumber(total)})
			</div>
			<div class="flex items-center gap-2">
				<Button
					variant="outline"
					size="sm"
					class="rounded-xl border-slate-200 text-xs h-8 px-3"
					onclick={() => loadOrders(currentPage - 1)}
					disabled={currentPage <= 1 || loading}
				>
					<ChevronLeft class="w-3.5 h-3.5 mr-1" />
					<span>{t('admin_prev')}</span>
				</Button>
				<Button
					variant="outline"
					size="sm"
					class="rounded-xl border-slate-200 text-xs h-8 px-3"
					onclick={() => loadOrders(currentPage + 1)}
					disabled={currentPage >= totalPages || loading}
				>
					<span>{t('admin_next')}</span>
					<ChevronRight class="w-3.5 h-3.5 ml-1" />
				</Button>
			</div>
		</div>
	</Card>
</div>

{#if journalOrderId}
	<JournalModal kind="order" id={journalOrderId} onclose={() => (journalOrderId = null)} />
{/if}
