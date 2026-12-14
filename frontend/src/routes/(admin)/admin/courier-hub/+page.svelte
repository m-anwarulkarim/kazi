<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { formatCurrency } from '$lib/utils/formatters';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Truck,
		RefreshCw,
		Wallet,
		CheckCircle2,
		Package,
		Search,
		Copy,
		ExternalLink,
		Settings,
		Printer,
		Plus,
		X,
		Phone,
		MapPin,
		AlertTriangle,
		ShieldCheck,
		ChevronLeft,
		ChevronRight
	} from 'lucide-svelte';

	interface ConsignmentView {
		id: string;
		order_id: string;
		order_number: string;
		order_status: string;
		payment_method: string;
		payment_status: string;
		order_total: number;
		customer_name: string;
		customer_phone: string;
		delivery_address: string;
		delivery_notes: string;
		merchant_name: string;
		courier_name: string;
		consignment_id: string;
		tracking_code: string;
		courier_status: string;
		cod_amount: number;
		courier_charge: number;
		mode: string;
		created_at: string;
		updated_at: string;
	}

	interface ProviderStatus {
		name: string;
		label: string;
		enabled: boolean;
		configured: boolean;
		mode: string;
	}

	interface CourierHubSummary {
		total_count: number;
		placed_count: number;
		in_transit_count: number;
		delivered_count: number;
		cancelled_count: number;
		delivered_cod_taka: number;
		pending_cod_taka: number;
		total_charges_taka: number;
		net_settlement_taka: number;
		last_synced_at: string;
		mode: string;
		api_connected: boolean;
		dhaka_charge: number;
		outside_dhaka_charge: number;
		providers: ProviderStatus[];
	}

	interface ConsignmentsResponse {
		consignments: ConsignmentView[];
		total: number;
		page: number;
		limit: number;
		total_pages: number;
		summary: CourierHubSummary;
	}

	interface EligibleOrder {
		id: string;
		order_number: string;
		status: string;
		customer_name: string;
		customer_phone: string;
		delivery_address: string;
		merchant_name: string;
		total_amount: number;
		payment_method: string;
		created_at: string;
	}

	let loading = $state(true);
	let syncing = $state(false);
	let consignments = $state<ConsignmentView[]>([]);
	let total = $state(0);
	let page = $state(1);
	let limit = $state(20);
	let totalPages = $state(1);
	let summary = $state<CourierHubSummary>({
		total_count: 0,
		placed_count: 0,
		in_transit_count: 0,
		delivered_count: 0,
		cancelled_count: 0,
		delivered_cod_taka: 0,
		pending_cod_taka: 0,
		total_charges_taka: 0,
		net_settlement_taka: 0,
		last_synced_at: '',
		mode: 'sandbox',
		api_connected: false,
		dhaka_charge: 60,
		outside_dhaka_charge: 120,
		providers: []
	});

	// Filters
	let statusFilter = $state('all');
	let providerFilter = $state('all');
	let searchQuery = $state('');
	let searchDebounce: ReturnType<typeof setTimeout> | null = null;
	let updatingId = $state<string | null>(null);

	// Direct Book Courier Modal
	let showBookModal = $state(false);
	let loadingEligible = $state(false);
	let booking = $state(false);
	let eligibleOrders = $state<EligibleOrder[]>([]);
	let selectedOrderId = $state('');
	let bookProvider = $state('steadfast');
	let bookZone = $state('inside_dhaka');
	let bookCOD = $state(0);
	let bookNote = $state('');

	async function loadConsignments(targetPage = page) {
		try {
			loading = true;
			const params = new URLSearchParams({
				page: String(targetPage),
				limit: String(limit)
			});
			if (statusFilter !== 'all') params.set('status', statusFilter);
			if (providerFilter !== 'all') params.set('provider', providerFilter);
			if (searchQuery.trim()) params.set('search', searchQuery.trim());

			const res = await api.get<ConsignmentsResponse>(`/admin/courier/consignments?${params.toString()}`);
			if (res.success && res.data) {
				consignments = res.data.consignments || [];
				total = res.data.total || 0;
				page = res.data.page || 1;
				totalPages = res.data.total_pages || 1;
				if (res.data.summary) {
					summary = res.data.summary;
				}
			} else {
				toast.error(t('p4_failed_to_load_consignments_list'));
			}
		} catch (err) {
			toast.error(t('p4_could_not_connect_to_server'));
		} finally {
			loading = false;
		}
	}

	function handleSearchInput() {
		if (searchDebounce) clearTimeout(searchDebounce);
		searchDebounce = setTimeout(() => {
			page = 1;
			loadConsignments(1);
		}, 300);
	}

	function selectStatusFilter(next: string) {
		statusFilter = next;
		page = 1;
		loadConsignments(1);
	}

	function selectProviderFilter(next: string) {
		providerFilter = next;
		page = 1;
		loadConsignments(1);
	}

	async function syncWith3PL(simulateAdvance = false) {
		try {
			syncing = true;
			const res = await api.post<{ message?: string; updated_count?: number }>(
				'/admin/courier/sync',
				{ simulate_advance: simulateAdvance }
			);
			if (res.success) {
				toast.success(res.message || (t('p4_3pl_courier_status_synced_successfully')));
				await loadConsignments(page);
			} else {
				toast.error(res.error || (t('p4_sync_failed')));
			}
		} catch (err) {
			toast.error(t('p4_an_error_occurred_during_sync'));
		} finally {
			syncing = false;
		}
	}

	async function updateConsignmentStatus(c: ConsignmentView, newStatus: string) {
		if (!newStatus || newStatus === c.courier_status) return;
		try {
			updatingId = c.id;
			const res = await api.put(`/admin/courier/consignments/${c.id}/status`, {
				status: newStatus,
				note: `Admin updated 3PL status to ${newStatus}`,
				sync_order: true
			});
			if (res.success) {
				toast.success(t('p4_status_updated_p0', { p0: getCourierBadge(newStatus).label }));
				await loadConsignments(page);
			} else {
				toast.error(res.error || (t('p4_failed_to_update_status')));
			}
		} catch {
			toast.error(t('p4_could_not_update_status'));
		} finally {
			updatingId = null;
		}
	}

	async function openBookModal() {
		showBookModal = true;
		selectedOrderId = '';
		bookProvider = 'steadfast';
		bookZone = 'inside_dhaka';
		bookCOD = 0;
		bookNote = '';
		try {
			loadingEligible = true;
			const res = await api.get<EligibleOrder[]>('/admin/courier/eligible-orders?limit=40');
			if (res.success && Array.isArray(res.data)) {
				eligibleOrders = res.data;
				if (eligibleOrders.length > 0) {
					onSelectOrder(eligibleOrders[0].id);
				}
			} else {
				eligibleOrders = [];
			}
		} catch {
			eligibleOrders = [];
			toast.error(t('p4_failed_to_load_eligible_orders'));
		} finally {
			loadingEligible = false;
		}
	}

	function onSelectOrder(orderId: string) {
		selectedOrderId = orderId;
		const ord = eligibleOrders.find((o) => o.id === orderId);
		if (ord) {
			bookCOD = Math.round(ord.total_amount || 0);
		}
	}

	async function submitDirectBooking() {
		if (!selectedOrderId) {
			toast.error(t('p4_please_select_an_order'));
			return;
		}
		try {
			booking = true;
			const res = await api.post(`/admin/orders/${selectedOrderId}/book-courier`, {
				courier_provider: bookProvider,
				delivery_zone: bookZone,
				cod_amount: Number(bookCOD) || 0,
				delivery_notes: bookNote.trim()
			});
			if (res.success) {
				toast.success(t('p4_p0_3pl_courier_booked_successfully', { p0: bookProvider.toUpperCase() }));
				showBookModal = false;
				await loadConsignments(1);
			} else {
				toast.error(res.error || (t('p4_courier_booking_failed')));
			}
		} catch {
			toast.error(t('p4_an_error_occurred_during_booking'));
		} finally {
			booking = false;
		}
	}

	function copyText(txt: string, label: string) {
		navigator.clipboard.writeText(txt);
		toast.success(t('p4_p0_copied_p1', { p0: label, p1: txt }));
	}

	function getCourierBadge(status: string): { label: string; class: string } {
		const s = (status || '').toLowerCase();
		switch (s) {
			case 'placed':
				return {
					label: t('p4_booked_ready'),
					class: 'bg-blue-50 text-blue-700 border-blue-200 dark:bg-blue-950/40 dark:text-blue-400'
				};
			case 'in_transit':
			case 'picked_up':
				return {
					label: t('p4_in_transit'),
					class: 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/40 dark:text-amber-400'
				};
			case 'delivered':
				return {
					label: t('p4_delivered'),
					class: 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-400'
				};
			case 'cancelled':
				return {
					label: t('p4_cancelled'),
					class: 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950/40 dark:text-rose-400'
				};
			default:
				return {
					label: status.toUpperCase(),
					class: 'bg-slate-50 text-slate-700 border-slate-200 dark:bg-slate-800 dark:text-slate-300'
				};
		}
	}

	function getProviderColor(name: string): string {
		switch ((name || '').toLowerCase()) {
			case 'pathao':
				return 'bg-rose-50 text-rose-700 border-rose-200';
			case 'redx':
				return 'bg-red-50 text-red-700 border-red-200';
			default:
				return 'bg-indigo-50 text-indigo-700 border-indigo-200';
		}
	}

	function escapeHtml(str: string): string {
		return (str || '')
			.replace(/&/g, '&amp;')
			.replace(/</g, '&lt;')
			.replace(/>/g, '&gt;')
			.replace(/"/g, '&quot;');
	}

	function printChalan(c: ConsignmentView) {
		const w = window.open('', '_blank', 'width=700,height=850');
		if (!w) {
			toast.error(t('p4_pop_up_blocked_please_allow_pop'));
			return;
		}
		const cod = Math.round((c.cod_amount || 0) / 100);
		const charge = Math.round((c.courier_charge || 0) / 100);
		const orderRef = c.order_number || '#' + c.order_id.slice(0, 8);
		const html = `
			<!DOCTYPE html>
			<html>
			<head>
				<meta charset="utf-8" />
				<title>Invoice - ${escapeHtml(c.tracking_code)}</title>
				<style>
					body { font-family: 'Segoe UI', Tahoma, sans-serif; padding: 28px; color: #0f172a; }
					.box { border: 2px solid #0f172a; padding: 22px; max-width: 560px; margin: 0 auto; border-radius: 10px; }
					.header { display: flex; justify-content: space-between; align-items: center; border-bottom: 2px dashed #cbd5e1; padding-bottom: 14px; margin-bottom: 16px; }
					.logo { font-size: 20px; font-weight: 800; color: #5B4DFF; }
					.badge { background: #eef2ff; color: #4338ca; padding: 4px 10px; border-radius: 6px; font-size: 12px; font-weight: 700; text-transform: uppercase; }
					.section { background: #f8fafc; border: 1px solid #e2e8f0; border-radius: 8px; padding: 12px 14px; margin-bottom: 14px; }
					.section-title { font-size: 11px; font-weight: 700; color: #64748b; text-transform: uppercase; margin-bottom: 6px; letter-spacing: 0.4px; }
					.row { display: flex; justify-content: space-between; padding: 6px 0; border-bottom: 1px solid #f1f5f9; font-size: 13px; gap: 12px; }
					.row:last-child { border-bottom: none; }
					.label { color: #64748b; font-weight: 500; }
					.val { font-weight: 700; color: #0f172a; text-align: right; }
					.cod { background: #ecfdf5; border: 1px solid #a7f3d0; padding: 12px; text-align: center; border-radius: 8px; margin: 14px 0; font-size: 18px; font-weight: 800; color: #065f46; }
					.tracking { background: #0f172a; color: #fff; text-align: center; padding: 10px; border-radius: 8px; font-family: monospace; font-size: 16px; letter-spacing: 2px; margin-bottom: 14px; }
					.footer { text-align: center; font-size: 11px; color: #64748b; margin-top: 16px; }
				</style>
			</head>
			<body>
				<div class="box">
					<div class="header">
						<div>
							<div class="logo">KAZI SuperApp</div>
							<div style="font-size:11px;color:#64748b;margin-top:2px;">3PL Delivery Chalan / Parcel Slip</div>
						</div>
						<span class="badge">${escapeHtml(c.courier_name)} (${escapeHtml(c.mode || 'sandbox')})</span>
					</div>

					<div class="tracking">${escapeHtml(c.tracking_code)}</div>

					<div class="section">
						<div class="section-title">Recipient Information (Customer Details)</div>
						<div class="row"><span class="label">Name:</span><span class="val">${escapeHtml(c.customer_name || 'N/A')}</span></div>
						<div class="row"><span class="label">Phone:</span><span class="val">${escapeHtml(c.customer_phone || 'N/A')}</span></div>
						<div class="row"><span class="label">Delivery Address:</span><span class="val">${escapeHtml(c.delivery_address || 'N/A')}</span></div>
						${c.delivery_notes ? `<div class="row"><span class="label">Notes:</span><span class="val">${escapeHtml(c.delivery_notes)}</span></div>` : ''}
					</div>

					<div class="section">
						<div class="section-title">Consignment & Order Details</div>
						<div class="row"><span class="label">Order Ref:</span><span class="val">${escapeHtml(orderRef)}</span></div>
						<div class="row"><span class="label">Merchant / Store:</span><span class="val">${escapeHtml(c.merchant_name || 'KAZI Partner')}</span></div>
						<div class="row"><span class="label">Consignment ID:</span><span class="val">${escapeHtml(c.consignment_id)}</span></div>
						<div class="row"><span class="label">Courier Charge:</span><span class="val">${formatCurrency(charge, country.current)}</span></div>
						<div class="row"><span class="label">Status:</span><span class="val">${escapeHtml(c.courier_status.toUpperCase())}</span></div>
						<div class="row"><span class="label">Booked Date:</span><span class="val">${new Date(c.created_at).toLocaleString()}</span></div>
					</div>

					<div class="cod">Collectible COD: ${formatCurrency(cod, country.current)}</div>
					<div class="footer">KAZI SuperApp 3PL Logistics Hub • Printed ${new Date().toLocaleDateString()}</div>
				</div>
				<script>window.onload = function() { window.print(); };<\/script>
			</body>
			</html>
		`;
		w.document.open();
		w.document.write(html);
		w.document.close();
	}

	onMount(() => {
		loadConsignments(1);
	});
</script>

<svelte:head>
	<title>{t('p4_3pl_courier_hub_kazi_admin')}</title>
</svelte:head>

<div class="space-y-6">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<h1 class="text-2xl lg:text-3xl font-bold text-slate-900 dark:text-white tracking-tight flex items-center gap-2.5">
				<Truck class="w-7 h-7 text-[#5B4DFF]" />
				<span>{t('p4_3pl_courier_consignment_hub')}</span>
			</h1>
			<p class="text-sm text-slate-500 dark:text-slate-400 mt-1">
				{t('p4_steadfast_pathao_redx_courier_booking_live')}
				{#if summary.last_synced_at}
					<span class="ml-2 text-xs text-slate-400">• {t('p4_last_synced')}: {summary.last_synced_at}</span>
				{/if}
			</p>
		</div>

		<div class="flex flex-wrap items-center gap-2.5">
			<Button
				class="bg-emerald-600 hover:bg-emerald-700 text-white rounded-xl h-10 px-4 text-xs font-semibold shadow-sm flex items-center gap-1.5"
				onclick={openBookModal}
			>
				<Plus class="w-4 h-4" />
				<span>{t('p4_book_new_courier')}</span>
			</Button>

			<Button
				class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-4 text-xs font-medium shadow-md shadow-[#5B4DFF]/25 flex items-center gap-1.5"
				onclick={() => syncWith3PL(false)}
				disabled={syncing}
			>
				<RefreshCw class="w-3.5 h-3.5 {syncing ? 'animate-spin' : ''}" />
				<span>{syncing ? (t('p4_syncing')) : (t('p4_sync_3pl_status'))}</span>
			</Button>

			<a href="/admin/settings/courier">
				<Button
					variant="outline"
					class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 text-xs h-10 px-4 flex items-center gap-1.5"
				>
					<Settings class="w-3.5 h-3.5" />
					<span>{t('p4_api_settings')}</span>
				</Button>
			</a>
		</div>
	</div>

	<!-- Honest Mode Banner (Live vs Sandbox vs Not Configured) -->
	{#if summary.mode === 'live'}
		<div class="p-3.5 rounded-2xl bg-emerald-50 border border-emerald-200 text-emerald-800 flex flex-wrap items-center justify-between gap-3 text-xs">
			<div class="flex items-center gap-2.5">
				<ShieldCheck class="w-4 h-4 text-emerald-600 shrink-0" />
				<span class="font-semibold">{t('p4_live_3pl_api_is_active')}</span>
				<span class="text-emerald-700">{t('p4_real_parcels_are_booked_and_statuses')}</span>
			</div>
			<div class="flex items-center gap-1.5">
				{#each summary.providers as p}
					<span class="px-2 py-0.5 rounded-full text-[10px] font-bold border {p.mode === 'live' ? 'bg-emerald-100 text-emerald-800 border-emerald-300' : p.enabled ? 'bg-amber-100 text-amber-800 border-amber-300' : 'bg-white text-slate-400 border-slate-200'}">
						{p.label}: {p.mode === 'live' ? 'LIVE' : p.enabled ? 'SANDBOX' : 'OFF'}
					</span>
				{/each}
			</div>
		</div>
	{:else}
		<div class="p-3.5 rounded-2xl bg-amber-50 border border-amber-200 text-amber-900 flex flex-wrap items-center justify-between gap-3 text-xs">
			<div class="flex items-center gap-2.5">
				<AlertTriangle class="w-4 h-4 text-amber-600 shrink-0" />
				<div>
					<span class="font-bold">
						{summary.mode === 'not_configured' ? (t('p4_api_not_configured')) : (t('p4_sandbox_test_mode_active'))}
					</span>
					<span class="ml-1 text-amber-800">
						{t('p4_live_provider_keys_are_not_yet')}
						<a href="/admin/settings/courier" class="underline font-bold text-amber-950">{t('p4_api_settings')}</a>.
					</span>
				</div>
			</div>
			<div class="flex items-center gap-2">
				<Button
					variant="outline"
					size="sm"
					class="h-7 text-[11px] rounded-lg border-amber-300 bg-white text-amber-800 hover:bg-amber-100"
					onclick={() => syncWith3PL(true)}
					disabled={syncing}
				>
					{t('p4_sandbox_test_step_1')}
				</Button>
			</div>
		</div>
	{/if}

	<!-- Metrics Strip -->
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 shadow-xs bg-white dark:bg-slate-900">
			<CardContent class="p-5 flex items-center gap-4">
				<div class="w-12 h-12 rounded-2xl bg-emerald-50 dark:bg-emerald-950/40 text-emerald-600 dark:text-emerald-400 flex items-center justify-center shrink-0">
					<Wallet class="w-6 h-6" />
				</div>
				<div>
					<p class="text-xs font-medium text-slate-500 dark:text-slate-400">{t('p4_net_settlement_delivered')}</p>
					<h3 class="text-2xl font-bold text-slate-900 dark:text-white mt-0.5">
						{formatCurrency(Math.round(summary.net_settlement_taka || 0), country.current)}
					</h3>
					<p class="text-[11px] text-slate-400 mt-0.5">
						{t('p4_pending_cod')}: {formatCurrency(Math.round(summary.pending_cod_taka || 0), country.current)} • {t('p4_charges')}: {formatCurrency(Math.round(summary.total_charges_taka || 0), country.current)}
					</p>
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 shadow-xs bg-white dark:bg-slate-900">
			<CardContent class="p-5 flex items-center gap-4">
				<div class="w-12 h-12 rounded-2xl bg-amber-50 dark:bg-amber-950/40 text-amber-600 dark:text-amber-400 flex items-center justify-center shrink-0">
					<Package class="w-6 h-6" />
				</div>
				<div>
					<p class="text-xs font-medium text-slate-500 dark:text-slate-400">{t('p4_active_in_transit')}</p>
					<h3 class="text-2xl font-bold text-slate-900 dark:text-white mt-0.5">
						{(summary.placed_count || 0) + (summary.in_transit_count || 0)}
					</h3>
					<p class="text-[11px] text-slate-400 mt-0.5">
						{t('p4_booked')}: {summary.placed_count || 0} • {t('p4_in_transit_2')}: {summary.in_transit_count || 0}
					</p>
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 shadow-xs bg-white dark:bg-slate-900">
			<CardContent class="p-5 flex items-center gap-4">
				<div class="w-12 h-12 rounded-2xl bg-blue-50 dark:bg-blue-950/40 text-blue-600 dark:text-blue-400 flex items-center justify-center shrink-0">
					<CheckCircle2 class="w-6 h-6" />
				</div>
				<div>
					<p class="text-xs font-medium text-slate-500 dark:text-slate-400">{t('p4_delivered_orders')}</p>
					<h3 class="text-2xl font-bold text-slate-900 dark:text-white mt-0.5">{summary.delivered_count || 0}</h3>
					<p class="text-[11px] text-slate-400 mt-0.5">
						{t('p4_total')}: {summary.total_count || 0} • {t('p4_cancelled')}: {summary.cancelled_count || 0}
					</p>
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 shadow-xs bg-white dark:bg-slate-900">
			<CardContent class="p-5 flex items-center gap-4">
				<div class="w-12 h-12 rounded-2xl {summary.api_connected ? 'bg-emerald-50 text-emerald-600' : 'bg-amber-50 text-amber-600'} flex items-center justify-center shrink-0">
					<Truck class="w-6 h-6" />
				</div>
				<div>
					<p class="text-xs font-medium text-slate-500 dark:text-slate-400">{t('p4_integration_rates')}</p>
					<h3 class="text-lg font-bold mt-0.5 flex items-center gap-1.5 {summary.api_connected ? 'text-emerald-600' : 'text-amber-600'}">
						<span class="w-2 h-2 rounded-full {summary.api_connected ? 'bg-emerald-500 animate-pulse' : 'bg-amber-500'}"></span>
						<span>{summary.api_connected ? (t('p4_live_api_connected')) : summary.mode === 'not_configured' ? (t('p4_not_configured')) : (t('p4_sandbox_mode'))}</span>
					</h3>
					<p class="text-[11px] text-slate-400 mt-0.5">
						{t('p4_dhaka')} {formatCurrency(summary.dhaka_charge || 60, country.current)} • {t('p4_outside')} {formatCurrency(summary.outside_dhaka_charge || 120, country.current)}
					</p>
				</div>
			</CardContent>
		</Card>
	</div>

	<!-- Consignments Table -->
	<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 shadow-xs bg-white dark:bg-slate-900 overflow-hidden">
		<CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800 space-y-4">
			<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
				<div>
					<CardTitle class="text-base font-bold text-slate-900 dark:text-white">
						{t('p4_all_courier_consignments_p0', { p0: total })}
					</CardTitle>
					<p class="text-xs text-slate-400 mt-0.5">
						{t('p4_order_numbers_customer_info_tracking_codes')}
					</p>
				</div>

				<div class="flex flex-wrap items-center gap-2.5">
					<select
						value={providerFilter}
						onchange={(e) => selectProviderFilter((e.target as HTMLSelectElement).value)}
						class="h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs font-medium text-slate-700 dark:text-slate-200"
					>
						<option value="all">{t('p4_all_providers')}</option>
						<option value="steadfast">Steadfast</option>
						<option value="pathao">Pathao</option>
						<option value="redx">RedX</option>
					</select>

					<div class="relative w-full sm:w-72">
						<Search class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
						<Input
							bind:value={searchQuery}
							oninput={handleSearchInput}
							placeholder={t('p4_search_tracking_order_customer_name_or')}
							class="pl-10 h-10 bg-slate-50 dark:bg-slate-800 border-slate-200/80 dark:border-slate-700 rounded-xl text-xs focus-visible:ring-[#5B4DFF]"
						/>
					</div>
				</div>
			</div>

			<!-- Status Filter Tabs -->
			<div class="flex flex-wrap items-center gap-2">
				{#each [
					{ key: 'all', label: t('p4_all_2'), count: summary.total_count },
					{ key: 'placed', label: t('p4_booked_ready'), count: summary.placed_count },
					{ key: 'in_transit', label: t('p4_in_transit'), count: summary.in_transit_count },
					{ key: 'delivered', label: t('p4_delivered'), count: summary.delivered_count },
					{ key: 'cancelled', label: t('p4_cancelled'), count: summary.cancelled_count }
				] as tab}
					<button
						type="button"
						onclick={() => selectStatusFilter(tab.key)}
						class="px-3 py-1.5 rounded-xl text-xs font-semibold transition-all border {statusFilter === tab.key
							? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-xs'
							: 'bg-slate-50 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-[#5B4DFF]/50'}"
					>
						<span>{tab.label}</span>
						<span class="ml-1.5 px-1.5 py-0.2 rounded-md text-[10px] {statusFilter === tab.key ? 'bg-white/20 text-white' : 'bg-slate-200/70 dark:bg-slate-700 text-slate-600 dark:text-slate-300'}">
							{tab.count || 0}
						</span>
					</button>
				{/each}
			</div>
		</CardHeader>

		<div class="overflow-x-auto">
			<Table.Root>
				<Table.Header class="bg-slate-50/70 dark:bg-slate-800/50 border-b border-slate-100 dark:border-slate-800">
					<Table.Row>
						<Table.Head class="font-bold text-slate-700 dark:text-slate-300 text-xs">{t('p4_consignment_tracking')}</Table.Head>
						<Table.Head class="font-bold text-slate-700 dark:text-slate-300 text-xs">{t('p4_order_customer')}</Table.Head>
						<Table.Head class="font-bold text-slate-700 dark:text-slate-300 text-xs">{t('p4_courier')}</Table.Head>
						<Table.Head class="font-bold text-slate-700 dark:text-slate-300 text-xs">{t('p4_cod_charge')}</Table.Head>
						<Table.Head class="font-bold text-slate-700 dark:text-slate-300 text-xs">{t('p4_status_control')}</Table.Head>
						<Table.Head class="font-bold text-slate-700 dark:text-slate-300 text-xs text-right">{t('p4_action')}</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#if loading}
						<Table.Row>
							<Table.Cell colspan={6} class="text-center py-12 text-slate-400 text-xs">
								<RefreshCw class="w-5 h-5 animate-spin mx-auto mb-2 text-[#5B4DFF]" />
								<span>{t('p4_loading_consignments')}</span>
							</Table.Cell>
						</Table.Row>
					{:else if consignments.length > 0}
						{#each consignments as c}
							{@const badge = getCourierBadge(c.courier_status)}
							<Table.Row class="hover:bg-slate-50/50 dark:hover:bg-slate-800/40">
								<!-- Consignment ID & Tracking Code -->
								<Table.Cell class="text-xs">
									<div class="font-mono font-bold text-slate-900 dark:text-white flex items-center gap-1.5">
										<span>{c.consignment_id}</span>
										<span class="px-1.5 py-0.5 rounded text-[9px] font-bold uppercase {c.mode === 'live' ? 'bg-emerald-50 text-emerald-700 border border-emerald-200' : 'bg-amber-50 text-amber-700 border border-amber-200'}">
											{c.mode || 'sandbox'}
										</span>
									</div>
									<button
										type="button"
										onclick={() => copyText(c.tracking_code, t('p4_tracking_code'))}
										class="font-mono text-[11px] font-semibold text-[#5B4DFF] hover:underline flex items-center gap-1 mt-1"
									>
										<span>{c.tracking_code}</span>
										<Copy class="w-3 h-3 text-slate-400" />
									</button>
								</Table.Cell>

								<!-- Order & Customer -->
								<Table.Cell class="text-xs">
									<a
										href="/admin/orders/{c.order_id}"
										class="font-mono font-bold text-slate-800 dark:text-slate-200 hover:text-[#5B4DFF] hover:underline inline-flex items-center gap-1"
									>
										<span>{c.order_number || '#' + c.order_id.slice(0, 8)}</span>
										<ExternalLink class="w-3 h-3 text-slate-400" />
									</a>
									{#if c.customer_name || c.customer_phone}
										<div class="text-slate-700 dark:text-slate-300 font-medium mt-0.5">
											{c.customer_name || 'Customer'}
											{#if c.customer_phone}
												<span class="text-slate-400 font-normal inline-flex items-center gap-0.5 ml-1">
													<Phone class="w-2.5 h-2.5" />{c.customer_phone}
												</span>
											{/if}
										</div>
									{/if}
									{#if c.delivery_address}
										<div class="text-[11px] text-slate-400 truncate max-w-[240px] flex items-center gap-1 mt-0.5" title={c.delivery_address}>
											<MapPin class="w-3 h-3 shrink-0" />
											<span class="truncate">{c.delivery_address}</span>
										</div>
									{/if}
								</Table.Cell>

								<!-- Provider -->
								<Table.Cell class="text-xs">
									<span class="inline-block px-2.5 py-0.5 rounded-lg text-[11px] font-bold uppercase border {getProviderColor(c.courier_name)}">
										{c.courier_name}
									</span>
									{#if c.merchant_name}
										<div class="text-[10px] text-slate-400 mt-1 truncate max-w-[130px]">{c.merchant_name}</div>
									{/if}
								</Table.Cell>

								<!-- COD & Charge -->
								<Table.Cell class="text-xs">
									<div class="font-bold text-slate-900 dark:text-white">
										{formatCurrency(Math.round((c.cod_amount || 0) / 100), country.current)}
									</div>
									<div class="text-[11px] text-slate-400">
										{t('p4_charge')}: {formatCurrency(Math.round((c.courier_charge || 0) / 100), country.current)}
									</div>
								</Table.Cell>

								<!-- Inline Status Selector -->
								<Table.Cell class="text-xs">
									<div class="flex flex-col gap-1">
										<select
											value={c.courier_status}
											disabled={updatingId === c.id}
											onchange={(e) => updateConsignmentStatus(c, (e.target as HTMLSelectElement).value)}
											class="h-8 px-2 rounded-lg border text-[11px] font-semibold cursor-pointer {badge.class}"
										>
											<option value="placed">{t('p4_booked_ready')}</option>
											<option value="in_transit">{t('p4_in_transit')}</option>
											<option value="delivered">{t('p4_delivered')}</option>
											<option value="cancelled">{t('p4_cancelled')}</option>
										</select>
										{#if c.order_status}
											<span class="text-[10px] text-slate-400">{t('p4_order')}: {c.order_status}</span>
										{/if}
									</div>
								</Table.Cell>

								<!-- Actions -->
								<Table.Cell class="text-right">
									<Button
										variant="outline"
										size="sm"
										class="rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:border-[#5B4DFF] hover:text-[#5B4DFF] text-xs h-8 px-2.5"
										onclick={() => printChalan(c)}
									>
										<Printer class="w-3.5 h-3.5 mr-1" />
										<span>{t('p4_print_invoice')}</span>
									</Button>
								</Table.Cell>
							</Table.Row>
						{/each}
					{:else}
						<Table.Row>
							<Table.Cell colspan={6} class="text-center py-12 text-slate-400 text-xs">
								{t('p4_no_courier_consignments_found_for_this')}
							</Table.Cell>
						</Table.Row>
					{/if}
				</Table.Body>
			</Table.Root>
		</div>

		<!-- Pagination Footer -->
		{#if totalPages > 1}
			<div class="px-6 py-4 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between text-xs text-slate-500">
				<span>{t('p4_page_p0_of_p1_p2_total', { p0: page, p1: totalPages, p2: total })}</span>
				<div class="flex items-center gap-2">
					<Button
						variant="outline"
						size="sm"
						class="h-8 rounded-lg"
						disabled={page <= 1}
						onclick={() => loadConsignments(page - 1)}
					>
						<ChevronLeft class="w-4 h-4" />
					</Button>
					<Button
						variant="outline"
						size="sm"
						class="h-8 rounded-lg"
						disabled={page >= totalPages}
						onclick={() => loadConsignments(page + 1)}
					>
						<ChevronRight class="w-4 h-4" />
					</Button>
				</div>
			</div>
		{/if}
	</Card>
</div>

<!-- Direct Book Courier Modal -->
{#if showBookModal}
	<div class="fixed inset-0 z-50 bg-slate-900/50 backdrop-blur-xs flex items-center justify-center p-4">
		<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-800 shadow-2xl w-full max-w-lg overflow-hidden">
			<div class="px-6 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between">
				<div class="flex items-center gap-2">
					<Truck class="w-5 h-5 text-[#5B4DFF]" />
					<h3 class="font-bold text-slate-900 dark:text-white text-base">{t('p4_book_3pl_courier')}</h3>
				</div>
				<button
					type="button"
					onclick={() => (showBookModal = false)}
					class="p-1.5 rounded-lg text-slate-400 hover:text-slate-600 hover:bg-slate-100"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<div class="p-6 space-y-4">
				{#if loadingEligible}
					<div class="py-8 text-center text-xs text-slate-400">
						<RefreshCw class="w-5 h-5 animate-spin mx-auto mb-2 text-[#5B4DFF]" />
						<span>{t('p4_loading_eligible_orders')}</span>
					</div>
				{:else if eligibleOrders.length === 0}
					<div class="p-4 rounded-xl bg-slate-50 border border-slate-200 text-xs text-slate-600 text-center">
						{t('p4_no_eligible_pending_orders_found_for')}
					</div>
				{:else}
					<div>
						<label for="book-order-select" class="text-xs font-semibold text-slate-700 dark:text-slate-300 block mb-1.5">
							{t('p4_select_order')}
						</label>
						<select
							id="book-order-select"
							value={selectedOrderId}
							onchange={(e) => onSelectOrder((e.target as HTMLSelectElement).value)}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs"
						>
							{#each eligibleOrders as o}
								<option value={o.id}>
									{o.order_number || o.id.slice(0, 8)} — {o.customer_name} ({o.customer_phone || 'N/A'}) — {formatCurrency(Math.round(o.total_amount), country.current)} [{o.status}]
								</option>
							{/each}
						</select>
					</div>

					<div class="grid grid-cols-2 gap-3">
						<div>
							<label for="book-provider-select" class="text-xs font-semibold text-slate-700 dark:text-slate-300 block mb-1.5">
								{t('p4_courier_provider')}
							</label>
							<select
								id="book-provider-select"
								bind:value={bookProvider}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs font-semibold"
							>
								<option value="steadfast">Steadfast 3PL</option>
								<option value="pathao">Pathao Courier</option>
								<option value="redx">RedX Logistics</option>
							</select>
						</div>

						<div>
							<label for="book-zone-select" class="text-xs font-semibold text-slate-700 dark:text-slate-300 block mb-1.5">
								{t('p4_delivery_zone_charge')}
							</label>
							<select
								id="book-zone-select"
								bind:value={bookZone}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs font-semibold"
							>
								<option value="inside_dhaka">{t('p4_inside_dhaka_p0', { p0: summary.dhaka_charge || 60, currency: country.currencySymbol })}</option>
								<option value="outside_dhaka">{t('p4_outside_dhaka_p0', { p0: summary.outside_dhaka_charge || 120, currency: country.currencySymbol })}</option>
							</select>
						</div>
					</div>

					<div>
						<label for="book-cod-input" class="text-xs font-semibold text-slate-700 dark:text-slate-300 block mb-1.5">
							{t('p4_cod_amount_bdt')}
						</label>
						<Input
							id="book-cod-input"
							type="number"
							min="0"
							step="0.01"
							inputmode="decimal"
							bind:value={bookCOD}
							class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs"
						/>
					</div>

					<div>
						<label for="book-note-input" class="text-xs font-semibold text-slate-700 dark:text-slate-300 block mb-1.5">
							{t('p4_delivery_notes_optional')}
						</label>
						<Input
							id="book-note-input"
							bind:value={bookNote}
							placeholder={t('p4_e_g_call_before_delivery')}
							class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs"
						/>
					</div>
				{/if}
			</div>

			<div class="px-6 py-4 bg-slate-50 dark:bg-slate-800/50 border-t border-slate-100 dark:border-slate-800 flex items-center justify-end gap-2.5">
				<Button variant="outline" class="rounded-xl text-xs h-9" onclick={() => (showBookModal = false)}>
					{t('p4_cancel')}
				</Button>
				<Button
					class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs h-9 px-5"
					onclick={submitDirectBooking}
					disabled={booking || !selectedOrderId}
				>
					{booking ? (t('p4_booking')) : (t('p4_confirm_booking'))}
				</Button>
			</div>
		</div>
	</div>
{/if}
