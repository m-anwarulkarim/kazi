<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { t, i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Search,
		Filter,
		RefreshCw,
		Eye,
		ShoppingBag,
		ChevronLeft,
		ChevronRight,
		PhoneCall,
		ArrowUpRight,
		Clock,
		CheckCircle2,
		XCircle,
		Truck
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
		order_type: string;
		created_at: string;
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

	let selectedStatus = $state('ALL');
	let searchQuery = $state('');

	const tabs = $derived([
		{ id: 'ALL', label: t('admin_tab_all') },
		{ id: 'PLACED', label: t('status_placed') },
		{ id: 'PREPARING', label: t('status_preparing') },
		{ id: 'READY_FOR_PICKUP', label: t('status_ready') },
		{ id: 'RIDER_ASSIGNED', label: t('status_rider_assigned') },
		{ id: 'PICKED_UP', label: t('status_on_the_way') },
		{ id: 'DELIVERED', label: t('status_delivered') },
		{ id: 'CANCELLED', label: t('status_cancelled') }
	]);

	function getTabCount(id: string): number {
		if (tabCounts[id] !== undefined) return tabCounts[id];
		const lower = id.toLowerCase();
		if (tabCounts[lower] !== undefined) return tabCounts[lower];
		if (id === 'PLACED') return (tabCounts['pending'] ?? 0) + (tabCounts['confirmed'] ?? 0);
		if (id === 'READY_FOR_PICKUP') return tabCounts['ready'] ?? 0;
		if (id === 'PICKED_UP') return (tabCounts['on_the_way'] ?? 0) + (tabCounts['picked_up'] ?? 0);
		if (id === 'RIDER_ASSIGNED') return tabCounts['on_the_way'] ?? 0;
		return 0;
	}

	async function loadOrders(targetPage = 1) {
		try {
			loading = true;
			currentPage = targetPage;
			let query = `/admin/orders?page=${currentPage}&limit=12&status=${selectedStatus}`;
			if (searchQuery.trim()) {
				query += `&search=${encodeURIComponent(searchQuery.trim())}`;
			}

			const res = await api.get<OrdersResponseData>(query);
			if (res.success && res.data) {
				orders = res.data.orders || [];
				total = res.data.total;
				totalPages = res.data.total_pages;
				tabCounts = res.data.counts_by_tab || {};
			} else {
				toast.error('অর্ডার লিস্ট লোড করা যায়নি');
			}
		} catch (err) {
			toast.error('সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে');
		} finally {
			loading = false;
		}
	}

	function handleTabChange(status: string) {
		selectedStatus = status;
		loadOrders(1);
	}

	function handleSearch(e: Event) {
		e.preventDefault();
		loadOrders(1);
	}

	onMount(() => {
		loadOrders(1);
	});

	function getStatusBadgeClass(status: string): string {
		const s = (status || '').toUpperCase();
		switch (s) {
			case 'PENDING':
			case 'PLACED':
				return 'bg-blue-50 text-blue-700 border-blue-200';
			case 'CONFIRMED':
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
			case 'card':
				return t('pm_card');
			case 'wallet':
				return t('pm_wallet');
			case 'cod':
				return t('pm_cod');
			default:
				return pm ? pm.toUpperCase() : t('pm_cod');
		}
	}

	function getCallStatusBadge(callStatus?: string) {
		const cs = (callStatus || '').toUpperCase();
		switch (cs) {
			case 'CONFIRMED_BY_PHONE':
				return { label: t('admin_call_confirmed'), class: 'bg-emerald-50 text-emerald-700 border-emerald-200' };
			case 'BUSY':
				return { label: t('admin_call_busy'), class: 'bg-amber-50 text-amber-700 border-amber-200' };
			case 'NO_RESPONSE':
				return { label: t('admin_call_no_resp'), class: 'bg-rose-50 text-rose-700 border-rose-200' };
			default:
				return { label: t('admin_call_pending'), class: 'bg-slate-100 text-slate-600 border-slate-200' };
		}
	}
</script>

<svelte:head>
	<title>{t('admin_title_orders')} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<h1 class="text-2xl lg:text-3xl font-bold text-slate-900 tracking-tight flex items-center gap-2.5">
				<ShoppingBag class="w-7 h-7 text-[#5B4DFF]" />
				<span>{t('admin_orders_title')}</span>
			</h1>
			<p class="text-sm text-slate-500 mt-1">
				{t('admin_orders_subtitle')}
			</p>
		</div>

		<Button
			variant="outline"
			class="rounded-xl border-slate-200 bg-white hover:bg-slate-50 text-slate-700 shadow-xs h-10 px-4 flex items-center gap-2 text-xs font-medium self-start sm:self-auto"
			onclick={() => loadOrders(currentPage)}
			disabled={loading}
		>
			<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			<span>{t('refresh')}</span>
		</Button>
	</div>

	<!-- Status Pipeline Tabs -->
	<div class="bg-white p-2 rounded-2xl border border-slate-200/80 shadow-xs overflow-x-auto">
		<div class="flex items-center gap-1.5 min-w-max">
			{#each tabs as tab}
				{@const active = selectedStatus === tab.id}
				{@const count = getTabCount(tab.id)}
				<button
					type="button"
					onclick={() => handleTabChange(tab.id)}
					class="px-4 py-2 rounded-xl text-xs font-semibold transition-all flex items-center gap-2 {active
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

	<!-- Search & Filter Bar -->
	<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
		<CardContent class="p-4">
			<form onsubmit={handleSearch} class="flex flex-col sm:flex-row items-center gap-3">
				<div class="relative flex-1 w-full">
					<Search class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
					<Input
						bind:value={searchQuery}
						placeholder={t('admin_orders_search_ph')}
						class="pl-10 h-11 bg-slate-50/70 border-slate-200/80 rounded-xl text-xs focus-visible:ring-[#5B4DFF]"
					/>
				</div>
				<Button type="submit" class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-11 px-6 rounded-xl text-xs font-medium w-full sm:w-auto">
					<Search class="w-4 h-4 mr-1.5" />
					<span>{t('admin_search_btn')}</span>
				</Button>
			</form>
		</CardContent>
	</Card>

	<!-- Orders Table Card -->
	<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white overflow-hidden">
		<div class="overflow-x-auto">
			<Table.Root>
				<Table.Header class="bg-slate-50/70 border-b border-slate-100">
					<Table.Row>
						<Table.Head class="font-bold text-slate-700 text-xs">{t('admin_col_order_no')}</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">{t('admin_col_date_time')}</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">{t('admin_col_customer')}</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">{t('admin_col_store_type')}</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">{t('admin_col_total_amount')}</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">{t('admin_col_payment')}</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">{t('admin_col_call_verify')}</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">{t('admin_col_status')}</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs text-right">{t('admin_col_action')}</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#if loading}
						<Table.Row>
							<Table.Cell colspan={9} class="text-center py-12 text-slate-400 text-xs">
								<RefreshCw class="w-5 h-5 animate-spin mx-auto mb-2 text-[#5B4DFF]" />
								<span>{t('loading')}</span>
							</Table.Cell>
						</Table.Row>
					{:else if orders.length > 0}
						{#each orders as ord}
							{@const callBadge = getCallStatusBadge(ord.call_status)}
							<Table.Row class="hover:bg-slate-50/50 transition-colors">
								<!-- Order Number -->
								<Table.Cell class="font-bold text-slate-900 text-xs">
									<a href="/admin/orders/{ord.id}" class="text-[#5B4DFF] hover:underline flex items-center gap-1">
										<span>{ord.order_number}</span>
									</a>
								</Table.Cell>

								<!-- Date -->
								<Table.Cell class="text-xs text-slate-500 whitespace-nowrap">
									<div>{new Date(ord.created_at).toLocaleDateString(i18n.locale === 'bn' ? 'bn-BD' : 'en-US', { day: 'numeric', month: 'short' })}</div>
									<div class="text-[10px] text-slate-400">{new Date(ord.created_at).toLocaleTimeString(i18n.locale === 'bn' ? 'bn-BD' : 'en-US', { hour: '2-digit', minute: '2-digit' })}</div>
								</Table.Cell>

								<!-- Customer -->
								<Table.Cell class="text-xs">
									<div class="font-semibold text-slate-800">{ord.customer_name}</div>
									<div class="text-[11px] text-slate-400">{ord.customer_phone}</div>
								</Table.Cell>

								<!-- Restaurant / Merchant -->
								<Table.Cell class="text-xs text-slate-700">
									<div class="font-medium">{ord.restaurant_name || ord.merchant_name || t('restaurants')}</div>
									<Badge variant="outline" class="text-[9px] px-1.5 py-0 mt-0.5 border-slate-200 text-slate-500">
										{ord.order_type === 'delivery' ? t('otype_delivery') : ord.order_type === 'pickup' ? t('otype_pickup') : ord.order_type}
									</Badge>
								</Table.Cell>

								<!-- Grand Total -->
								<Table.Cell class="font-extrabold text-slate-900 text-xs">
									{formatPrice(ord.grand_total ?? ord.total_amount ?? 0)}
								</Table.Cell>

								<!-- Payment -->
								<Table.Cell class="text-xs">
									<div class="font-medium text-slate-700">
										{getPaymentMethodLabel(ord.payment_method)}
									</div>
									<span class="text-[10px] font-bold {ord.payment_status?.toUpperCase() === 'PAID' ? 'text-emerald-600' : 'text-amber-600'}">
										{ord.payment_status?.toUpperCase() === 'PAID' ? t('paid') : t('admin_unpaid')}
									</span>
								</Table.Cell>

								<!-- Call Verification -->
								<Table.Cell>
									<span class="inline-block px-2 py-0.5 rounded-md text-[10px] font-medium border {callBadge.class}">
										{callBadge.label}
									</span>
								</Table.Cell>

								<!-- Status -->
								<Table.Cell>
									<span class="inline-block px-2.5 py-1 rounded-full text-[11px] font-semibold border {getStatusBadgeClass(ord.status)}">
										{getStatusLabel(ord.status)}
									</span>
								</Table.Cell>

								<!-- Action (100% No-Popup full page link) -->
								<Table.Cell class="text-right">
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
				{t('admin_page_of', { current: formatNumber(currentPage), total: formatNumber(totalPages || 1) })} ({formatNumber(total)})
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
