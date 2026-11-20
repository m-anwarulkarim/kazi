<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { page } from '$app/state';
	import { replaceState } from '$app/navigation';
	import { api } from '$lib/api';
	import { t, i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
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
		Download,
		RotateCcw,
		CheckCircle2,
		Bike,
		X,
		Radio
	} from 'lucide-svelte';

	interface OrderRow {
		id: string | number;
		order_number: string;
		customer_name: string;
		customer_phone: string;
		restaurant_name?: string;
		merchant_name?: string;
		grand_total?: number;
		total_amount?: number;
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
	}

	interface OrdersResponseData {
		orders: OrderRow[];
		total: number;
		page: number;
		limit: number;
		total_pages: number;
		counts_by_tab: Record<string, number>;
	}

	let loading = $state(true);
	let orders = $state<OrderRow[]>([]);
	let total = $state(0);
	let currentPage = $state(1);
	let totalPages = $state(1);
	let tabCounts = $state<Record<string, number>>({});

	// Filter state (synced with URL query params)
	let selectedStatus = $state('ALL');
	let searchQuery = $state('');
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
		selectedStatus !== 'ALL' ||
			searchQuery.trim() !== '' ||
			paymentMethod !== 'ALL' ||
			paymentStatus !== 'ALL' ||
			dateFrom !== '' ||
			dateTo !== ''
	);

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
		if (selectedStatus && selectedStatus !== 'ALL') params.set('status', selectedStatus);
		if (searchQuery.trim()) params.set('search', searchQuery.trim());
		if (targetPage > 1) params.set('page', String(targetPage));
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
						(i18n.isBangla ? 'অর্ডার লিস্ট লোড করা যায়নি' : 'Failed to load orders list')
				);
			}
		} catch (err: any) {
			if (reqId !== activeRequestId) return;
			if (!opts.silent) {
				toast.error(
					err?.message ||
						(i18n.isBangla
							? 'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে'
							: 'Could not connect to server')
				);
			}
		} finally {
			if (reqId === activeRequestId && !opts.silent) loading = false;
		}
	}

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
				i18n.isBangla
					? 'শুরুর তারিখ শেষের তারিখের চেয়ে পরের হতে পারবে না'
					: 'From Date cannot be after To Date'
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
		selectedStatus = 'ALL';
		searchQuery = '';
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
				i18n.isBangla
					? 'অটো রিফ্রেশ চালু হয়েছে (প্রতি ৩০ সেকেন্ডে)'
					: 'Auto-refresh enabled (every 30s)'
			);
		} else {
			toast.info(
				i18n.isBangla ? 'অটো রিফ্রেশ বন্ধ করা হয়েছে' : 'Auto-refresh paused'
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
					i18n.isBangla
						? 'নির্বাচিত অর্ডারগুলো ইতিমধ্যে কনফার্ম করা হয়েছে (রাইডার অ্যাসাইনের অপেক্ষায়)'
						: 'Selected orders are already confirmed (awaiting rider assignment)'
				);
			} else {
				toast.info(
					i18n.isBangla
						? 'কনফার্ম করার মতো কোনো নতুন অর্ডার নির্বাচিত নেই'
						: 'No new/placed orders among the selected rows'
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
					i18n.isBangla
						? `${formatNumber(succeededList.length)}টি অর্ডার সফলভাবে কনফার্ম হয়েছে`
						: `${succeededList.length} order(s) confirmed successfully`
				);
			} else if (succeededList.length > 0 && failedList.length > 0) {
				const failedDetails = failedList
					.slice(0, 2)
					.map((f) => `#${f.num}: ${f.reason}`)
					.join('; ');
				toast.warning(
					i18n.isBangla
						? `${formatNumber(succeededList.length)}টি কনফার্ম হয়েছে, ${formatNumber(failedList.length)}টি ব্যর্থ (${failedDetails})`
						: `${succeededList.length} confirmed, ${failedList.length} failed (${failedDetails})`
				);
			} else {
				const failedDetails = failedList
					.slice(0, 2)
					.map((f) => `#${f.num}: ${f.reason}`)
					.join('; ');
				toast.error(
					i18n.isBangla
						? `সবগুলো অর্ডার কনফার্ম ব্যর্থ হয়েছে (${failedDetails})`
						: `All orders failed to confirm (${failedDetails})`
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
			return new Intl.DateTimeFormat('en-GB', {
				timeZone: 'Asia/Dhaka',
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

	function escapeCsvCell(val: unknown, isPhone = false): string {
		let str = String(val ?? '');
		if (isPhone) {
			return `="${str.replace(/"/g, '""')}"`;
		}
		if (/^[=\+\-@\t\r]/.test(str)) {
			str = `'${str}`;
		}
		if (str.includes('"') || str.includes(',') || str.includes('\n') || str.includes('\r')) {
			return `"${str.replace(/"/g, '""')}"`;
		}
		return str;
	}

	async function exportCsv() {
		if (orders.length === 0) {
			toast.info(
				i18n.isBangla ? 'এক্সপোর্ট করার মতো কোনো অর্ডার নেই' : 'No orders to export'
			);
			return;
		}

		let exportList = orders;
		if (total > orders.length) {
			try {
				const params = new URLSearchParams();
				params.set('page', '1');
				params.set('limit', String(Math.min(total, 5000)));
				params.set('export', 'true');
				params.set('status', selectedStatus);
				if (searchQuery.trim()) params.set('search', searchQuery.trim());
				if (paymentMethod !== 'ALL') params.set('payment_method', paymentMethod);
				if (paymentStatus !== 'ALL') params.set('payment_status', paymentStatus);
				if (dateFrom) params.set('date_from', dateFrom);
				if (dateTo) params.set('date_to', dateTo);

				const allRes = await api.get<OrdersResponseData>(`/admin/orders?${params.toString()}`);
				if (allRes.success && allRes.data?.orders?.length) {
					exportList = allRes.data.orders;
				} else {
					toast.error(
						allRes.error ||
							(i18n.isBangla
								? 'সম্পূর্ণ ডেটা এক্সপোর্ট ব্যর্থ হয়েছে'
								: 'Failed to export full orders dataset')
					);
					return;
				}
			} catch (err: any) {
				toast.error(
					err?.message ||
						(i18n.isBangla
							? 'সম্পূর্ণ ডেটা এক্সপোর্ট ব্যর্থ হয়েছে'
							: 'Failed to export full orders dataset')
				);
				return;
			}
		}

		const headers = [
			'Order Number',
			'Date & Time (BST)',
			'Customer Name',
			'Customer Phone',
			'Store / Merchant',
			'Order Type',
			'Assigned Rider',
			'Total Amount (BDT)',
			'Payment Method',
			'Payment Status',
			'Call Verification',
			'Order Status'
		];

		const rows = exportList.map((ord) => [
			escapeCsvCell(ord.order_number),
			escapeCsvCell(formatDhakaDateTime(ord.created_at)),
			escapeCsvCell(ord.customer_name || ''),
			escapeCsvCell(ord.customer_phone || '', true),
			escapeCsvCell(ord.restaurant_name || ord.merchant_name || ''),
			escapeCsvCell(ord.order_type || ''),
			escapeCsvCell(ord.driver_name || ''),
			escapeCsvCell(ord.grand_total ?? ord.total_amount ?? 0),
			escapeCsvCell((ord.payment_method || 'cod').toUpperCase()),
			escapeCsvCell((ord.payment_status || 'pending').toUpperCase()),
			escapeCsvCell(ord.call_status || 'PENDING'),
			escapeCsvCell(ord.status || '')
		]);

		const csvContent =
			'\uFEFF' +
			[headers.map((h) => escapeCsvCell(h)), ...rows].map((row) => row.join(',')).join('\r\n');

		const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
		const url = URL.createObjectURL(blob);
		const a = document.createElement('a');
		const today = new Date().toISOString().slice(0, 10);
		a.href = url;
		a.download = `kazi-orders-${today}.csv`;
		document.body.appendChild(a);
		a.click();
		document.body.removeChild(a);
		URL.revokeObjectURL(url);

		toast.success(
			i18n.isBangla
				? `${formatNumber(exportList.length)}টি অর্ডার CSV হিসেবে এক্সপোর্ট হয়েছে`
				: `Exported ${exportList.length} order(s) to CSV`
		);
	}

	function readFiltersFromUrl() {
		const sp = page.url.searchParams;
		selectedStatus = sp.get('status') || 'ALL';
		searchQuery = sp.get('search') || '';
		paymentMethod = sp.get('payment_method') || 'ALL';
		paymentStatus = sp.get('payment_status') || 'ALL';
		dateFrom = sp.get('date_from') || '';
		dateTo = sp.get('date_to') || '';
		const parsedPage = parseInt(sp.get('page') || '1', 10);
		return Number.isFinite(parsedPage) && parsedPage > 0 ? parsedPage : 1;
	}

	onMount(() => {
		const initialPage = readFiltersFromUrl();
		loadOrders(initialPage, { skipUrlSync: true });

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
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<h1
				class="text-2xl lg:text-3xl font-bold text-slate-900 tracking-tight flex items-center gap-2.5"
			>
				<ShoppingBag class="w-7 h-7 text-[#5B4DFF]" />
				<span>{t('admin_orders_title')}</span>
			</h1>
			<p class="text-sm text-slate-500 mt-1">
				{t('admin_orders_subtitle')}
			</p>
		</div>

		<div class="flex flex-wrap items-center gap-2 self-start sm:self-auto">
			<Button
				variant="outline"
				class="rounded-xl h-9 px-3.5 text-xs font-semibold flex items-center gap-1.5 transition-colors {autoRefresh
					? 'border-emerald-300 bg-emerald-50 text-emerald-700 hover:bg-emerald-100'
					: 'border-slate-200 bg-white hover:bg-slate-50 text-slate-700'}"
				onclick={toggleAutoRefresh}
			>
				<Radio class="w-3.5 h-3.5 {autoRefresh ? 'animate-pulse text-emerald-600' : 'text-slate-400'}" />
				<span>{t('ord_auto_refresh')} ({formatNumber(30)}s)</span>
			</Button>

			<Button
				variant="outline"
				class="rounded-xl border-slate-200 bg-white hover:bg-slate-50 text-slate-700 shadow-2xs h-9 px-3.5 flex items-center gap-1.5 text-xs font-medium"
				onclick={exportCsv}
				disabled={loading || orders.length === 0}
			>
				<Download class="w-3.5 h-3.5" />
				<span>{t('ord_export_csv')}</span>
			</Button>

			<Button
				variant="outline"
				class="rounded-xl border-slate-200 bg-white hover:bg-slate-50 text-slate-700 shadow-2xs h-9 px-3.5 flex items-center gap-1.5 text-xs font-medium"
				onclick={() => loadOrders(currentPage)}
				disabled={loading}
			>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
				<span>{t('refresh')}</span>
			</Button>
		</div>
	</div>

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
					class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-10 px-5 rounded-xl text-xs font-medium w-full sm:w-auto"
				>
					<Search class="w-3.5 h-3.5 mr-1.5" />
					<span>{t('admin_search_btn')}</span>
				</Button>
			</form>

			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-2.5 items-end">
				<!-- Payment Method -->
				<select
					bind:value={paymentMethod}
					onchange={handleFilterChange}
					aria-label={t('ord_filter_payment_method')}
					class="h-9 px-3 rounded-xl bg-slate-50/80 border border-slate-200/80 text-xs font-medium text-slate-700 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
				>
					<option value="ALL">{t('ord_filter_payment_method')}</option>
					<option value="cod">{t('pm_cod')}</option>
					<option value="bkash">{t('pm_bkash')}</option>
					<option value="nagad">{t('pm_nagad')}</option>
					<option value="rocket">{t('pm_rocket')}</option>
					<option value="wallet">{t('pm_wallet')}</option>
					<option value="card">{t('pm_card')}</option>
				</select>

				<!-- Payment Status -->
				<select
					bind:value={paymentStatus}
					onchange={handleFilterChange}
					aria-label={t('ord_filter_payment_status')}
					class="h-9 px-3 rounded-xl bg-slate-50/80 border border-slate-200/80 text-xs font-medium text-slate-700 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
				>
					<option value="ALL">{t('ord_filter_payment_status')}</option>
					<option value="paid">{t('paid')}</option>
					<option value="pending">{t('admin_unpaid')}</option>
					<option value="refunded">{t('status_refunded')}</option>
				</select>

				<!-- Date From -->
				<div class="flex flex-col gap-0.5">
					<label for="filter-date-from" class="text-[10px] font-semibold text-slate-400 px-1">
						{t('ord_filter_from_date')}
					</label>
					<input
						id="filter-date-from"
						type="date"
						bind:value={dateFrom}
						max={dateTo || undefined}
						onchange={handleFilterChange}
						class="h-9 px-3 rounded-xl bg-slate-50/80 border border-slate-200/80 text-xs font-medium text-slate-700 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
					/>
				</div>

				<!-- Date To -->
				<div class="flex flex-col gap-0.5">
					<label for="filter-date-to" class="text-[10px] font-semibold text-slate-400 px-1">
						{t('ord_filter_to_date')}
					</label>
					<input
						id="filter-date-to"
						type="date"
						bind:value={dateTo}
						min={dateFrom || undefined}
						onchange={handleFilterChange}
						class="h-9 px-3 rounded-xl bg-slate-50/80 border border-slate-200/80 text-xs font-medium text-slate-700 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
					/>
				</div>

				<!-- Reset Filters -->
				<div class="flex items-end">
					{#if hasActiveFilters}
						<Button
							type="button"
							variant="outline"
							class="w-full h-9 rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 text-xs font-medium flex items-center justify-center gap-1.5"
							onclick={clearFilters}
						>
							<RotateCcw class="w-3.5 h-3.5" />
							<span>{t('ord_clear_filters')}</span>
						</Button>
					{/if}
				</div>
			</div>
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
									<a
										href="/admin/orders/{ord.id}"
										class="font-bold text-xs text-[#5B4DFF] hover:underline block"
									>
										{ord.order_number}
									</a>
									<button type="button" class="text-[10px] font-semibold text-emerald-600 hover:underline" onclick={() => (journalOrderId = String(ord.id))}>{t('ord_journal_ledger')}</button>
									<div class="text-[11px] text-slate-400 mt-0.5">
										{formatShortDate(ord.created_at)}
									</div>
								</Table.Cell>

								<!-- Customer -->
								<Table.Cell class="px-3 py-3 text-xs max-w-[155px]">
									<div class="font-semibold text-slate-800 truncate" title={ord.customer_name}>
										{ord.customer_name}
									</div>
									<div class="text-[11px] text-slate-400 whitespace-nowrap">
										{ord.customer_phone}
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
									{formatPrice(ord.grand_total ?? ord.total_amount ?? 0)}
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
									<span
										class="inline-block px-2 py-0.5 rounded-full text-[11px] font-semibold border {getStatusBadgeClass(ord.status)}"
									>
										{getStatusLabel(ord.status)}
									</span>
								</Table.Cell>

								<!-- Action -->
								<Table.Cell class="px-3 py-3 text-right whitespace-nowrap">
									<a
										href="/admin/orders/{ord.id}"
										class="inline-flex items-center justify-center rounded-xl border border-slate-200 hover:border-[#5B4DFF] bg-white text-slate-700 hover:text-[#5B4DFF] h-8 px-2.5 text-xs font-medium transition-colors shadow-2xs"
									>
										<Eye class="w-3.5 h-3.5 mr-1" />
										<span>{t('admin_details')}</span>
									</a>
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
