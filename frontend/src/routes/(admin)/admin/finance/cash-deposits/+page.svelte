<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { formatDateTimeInCountryTz } from '$lib/utils/country-time';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Separator } from '$lib/components/ui/separator/index.js';
	import { toast } from 'svelte-sonner';
	import {
		RefreshCw,
		Loader2,
		Check,
		X,
		Search,
		Copy,
		CheckCircle2,
		AlertCircle,
		ShieldAlert,
		Banknote,
		Wallet,
		Download,
		Plus,
		Phone,
		User,
		ExternalLink,
		Clock,
		Layers,
		ArrowRight,
		FileSpreadsheet,
		Radio
	} from 'lucide-svelte';
	import { bdt } from '$lib/utils/finance-ui';

	interface Deposit {
		id: string;
		driver_id: string;
		amount: number;
		received_amount?: number;
		method: string;
		reference: string;
		status: 'pending' | 'confirmed' | 'rejected' | 'cancelled';
		admin_note?: string;
		confirmed_at?: string;
		created_at: string;
		driver_name?: string;
		driver_phone?: string;
		cash_held?: number;
		is_blocked?: boolean;
		cash_limit?: number;
		confirmed_by_name?: string;
		source?: 'request' | 'gateway';
		currency?: string;
	}

	interface DepositSummary {
		pending_count: number;
		pending_amount: number;
		today_confirmed_count: number;
		today_confirmed_amount: number;
		high_risk_riders_count: number;
		total_collected_amount: number;
		method_breakdown: Record<string, number>;
		currency?: string;
	}

	interface DriverCashItem {
		driver_id: string;
		driver_name: string;
		driver_phone: string;
		cash_held: number;
		cash_limit: number;
		is_blocked: boolean;
		currency?: string;
	}

	const isBn = $derived(i18n.isBangla);
	const fmtAmount = (minor: number | null | undefined, cur?: string) =>
		bdt(minor, cur || summary?.currency || country.currencyCode);

	// Filters
	let status = $state<'pending' | 'confirmed' | 'rejected' | 'cancelled' | 'all'>('pending');
	let methodFilter = $state<string>('all');
	let searchQuery = $state('');
	let dateFilter = $state<'all' | 'today' | 'yesterday' | '7days' | 'month'>('all');

	let items = $state<Deposit[]>([]);
	let summary = $state<DepositSummary | null>(null);
	let summaryError = $state<string | null>(null);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let busyId = $state<string | null>(null);
	let copiedId = $state<string | null>(null);

	// Modals
	let confirmModal = $state<{ deposit: Deposit; receivedTaka: string; note: string } | null>(null);
	let rejectModal = $state<{ deposit: Deposit; presetReason: string; customNote: string } | null>(null);

	// Manual Office Deposit Modal
	let manualModalOpen = $state(false);
	let manualRiderSearch = $state('');
	let manualRidersList = $state<DriverCashItem[]>([]);
	let manualSelectedRider = $state<DriverCashItem | null>(null);
	let manualAmountTaka = $state('');
	let manualMethod = $state<string>('agent_hub');
	let manualReceiptNo = $state('');
	let manualNote = $state('');
	let manualSearching = $state(false);
	let manualSaving = $state(false);

	const PRESET_REASONS = $derived([
		t('p4_invalid_or_mismatched_trxid_reference_number'),
		t('p4_funds_not_received_in_bank_or'),
		t('p4_amount_discrepancy_sent_less_than_requested'),
		t('p4_duplicate_deposit_request_already_settled'),
		t('p4_rider_name_phone_does_not_match')
	]);

	function getDateRange(preset: string): { from: string; to: string } {
		const now = new Date();
		const y = now.getFullYear();
		const m = now.getMonth();
		const d = now.getDate();

		if (preset === 'today') {
			const start = new Date(y, m, d, 0, 0, 0);
			return { from: start.toISOString(), to: now.toISOString() };
		}
		if (preset === 'yesterday') {
			const start = new Date(y, m, d - 1, 0, 0, 0);
			const end = new Date(y, m, d - 1, 23, 59, 59);
			return { from: start.toISOString(), to: end.toISOString() };
		}
		if (preset === '7days') {
			const start = new Date(now.getTime() - 7 * 24 * 60 * 60 * 1000);
			return { from: start.toISOString(), to: now.toISOString() };
		}
		if (preset === 'month') {
			const start = new Date(y, m, 1, 0, 0, 0);
			return { from: start.toISOString(), to: now.toISOString() };
		}
		return { from: '', to: '' };
	}

	async function loadSummary() {
		summaryError = null;
		try {
			const res = await api.get<DepositSummary>('/admin/cash-deposits/summary');
			if (res.success && res.data) {
				summary = res.data;
			} else {
				summaryError = res.error || 'Could not load summary';
			}
		} catch (e: any) {
			summaryError = e instanceof Error ? e.message : String(e);
		}
	}

	async function loadDeposits() {
		loading = true;
		error = null;
		try {
			const params = new URLSearchParams();
			if (status !== 'all') params.set('status', status);
			if (methodFilter !== 'all') params.set('method', methodFilter);
			if (searchQuery.trim()) params.set('search', searchQuery.trim());

			const { from, to } = getDateRange(dateFilter);
			if (from) params.set('date_from', from);
			if (to) params.set('date_to', to);
			params.set('limit', '100');

			const res = await api.get<Deposit[]>(`/admin/cash-deposits?${params.toString()}`);
			if (res.success && Array.isArray(res.data)) {
				items = res.data;
			} else {
				error = res.error || res.message || (t('could_not_load'));
			}
		} catch (e: any) {
			error = e instanceof Error ? e.message : String(e);
		} finally {
			loading = false;
		}
	}

	async function refreshAll() {
		await Promise.all([loadDeposits(), loadSummary()]);
	}

	function copyReference(id: string, ref: string) {
		if (!ref) return;
		navigator.clipboard.writeText(ref).then(() => {
			copiedId = id;
			toast.success(t('p4_trxid_copied_to_clipboard'));
			setTimeout(() => {
				if (copiedId === id) copiedId = null;
			}, 2000);
		});
	}

	// 1-Click Quick Full Confirm
	async function quickConfirm(d: Deposit) {
		busyId = d.id;
		try {
			const res = await api.post(`/admin/cash-deposits/${d.id}/confirm`, {
				received_amount: d.amount,
				note: t('p4_1_click_full_deposit_confirmation')
			});
			if (res.success) {
				toast.success(t('p4_p0_deposit_confirmed', { p0: (d.amount / 100).toLocaleString(), currency: country.currencySymbol }));
				await refreshAll();
			} else {
				toast.error(res.error || res.message || (t('p4_approval_failed')));
			}
		} catch (err: any) {
			toast.error(err?.message || (t('p4_approval_failed')));
		} finally {
			busyId = null;
		}
	}

	// Open Edit/Partial Confirm Modal
	function openConfirmModal(d: Deposit) {
		const factor = country.current?.config?.minor_units_per_major ?? 100;
		const decimals = country.current?.currency_decimals ?? 2;
		confirmModal = {
			deposit: d,
			receivedTaka: (d.amount / factor).toFixed(decimals),
			note: ''
		};
	}

	async function submitConfirmModal(e: SubmitEvent) {
		e.preventDefault();
		if (!confirmModal) return;
		const { deposit, receivedTaka, note } = confirmModal;
		const takaNum = parseFloat(receivedTaka);
		if (!Number.isFinite(takaNum) || takaNum <= 0) {
			toast.error(t('enter_a_valid_amount'));
			return;
		}
		const paisa = Math.round(takaNum * 100);

		busyId = deposit.id;
		try {
			const res = await api.post(`/admin/cash-deposits/${deposit.id}/confirm`, {
				received_amount: paisa,
				note: note.trim()
			});
			if (res.success) {
				toast.success(t('p4_deposit_confirmed_successfully'));
				confirmModal = null;
				await refreshAll();
			} else {
				toast.error(res.error || res.message || (t('p4_operation_failed')));
			}
		} catch (err: any) {
			toast.error(err?.message || (t('p4_operation_failed')));
		} finally {
			busyId = null;
		}
	}

	// Open Reject Modal
	function openRejectModal(d: Deposit) {
		rejectModal = {
			deposit: d,
			presetReason: PRESET_REASONS[0],
			customNote: ''
		};
	}

	async function submitRejectModal(e: SubmitEvent) {
		e.preventDefault();
		if (!rejectModal) return;
		const { deposit, presetReason, customNote } = rejectModal;
		const finalReason = customNote.trim() ? `${presetReason} — ${customNote.trim()}` : presetReason;

		busyId = deposit.id;
		try {
			const res = await api.post(`/admin/cash-deposits/${deposit.id}/reject`, {
				note: finalReason
			});
			if (res.success) {
				toast.success(t('p4_deposit_request_rejected'));
				rejectModal = null;
				await refreshAll();
			} else {
				toast.error(res.error || res.message || (t('p4_rejection_failed')));
			}
		} catch (err: any) {
			toast.error(err?.message || (t('p4_rejection_failed')));
		} finally {
			busyId = null;
		}
	}

	// Search Drivers for Manual Office Deposit
	let searchTimeout: ReturnType<typeof setTimeout>;
	function onSearchDriverInput() {
		clearTimeout(searchTimeout);
		if (!manualRiderSearch.trim()) {
			manualRidersList = [];
			return;
		}
		searchTimeout = setTimeout(async () => {
			manualSearching = true;
			try {
				const res = await api.get<DriverCashItem[]>(`/admin/cash-deposits/riders?q=${encodeURIComponent(manualRiderSearch.trim())}`);
				if (res.success && Array.isArray(res.data)) {
					manualRidersList = res.data;
				}
			} catch {
				// silent
			} finally {
				manualSearching = false;
			}
		}, 300);
	}

	function selectRiderForManual(r: DriverCashItem) {
		manualSelectedRider = r;
		manualRidersList = [];
		manualRiderSearch = `${r.driver_name} (${r.driver_phone})`;
		if (r.cash_held > 0) {
			const factor = country.current?.config?.minor_units_per_major ?? 100;
			const decimals = country.current?.currency_decimals ?? 2;
			manualAmountTaka = (r.cash_held / factor).toFixed(decimals);
		}
	}

	async function submitManualDeposit(e: SubmitEvent) {
		e.preventDefault();
		if (!manualSelectedRider) {
			toast.error(t('p4_please_select_a_rider'));
			return;
		}
		const takaNum = parseFloat(manualAmountTaka);
		if (!Number.isFinite(takaNum) || takaNum <= 0) {
			toast.error(t('p4_enter_a_valid_amount'));
			return;
		}
		const paisa = Math.round(takaNum * 100);

		manualSaving = true;
		try {
			const res = await api.post('/admin/cash-deposits/manual', {
				driver_id: manualSelectedRider.driver_id,
				amount: paisa,
				method: manualMethod,
				reference: manualReceiptNo.trim() || `HUB-${Date.now().toString().slice(-6)}`,
				note: manualNote.trim() || (t('p4_direct_cash_deposit_at_office_hub'))
			});
			if (res.success) {
				toast.success(t('p4_office_cash_deposit_recorded_and_approved'));
				manualModalOpen = false;
				manualSelectedRider = null;
				manualRiderSearch = '';
				manualAmountTaka = '';
				manualReceiptNo = '';
				manualNote = '';
				await refreshAll();
			} else {
				toast.error(res.error || res.message || (t('p4_failed_to_record_deposit')));
			}
		} catch (err: any) {
			toast.error(err?.message || (t('p4_operation_failed')));
		} finally {
			manualSaving = false;
		}
	}

	// CSV Export
	function exportToCSV() {
		if (items.length === 0) {
			toast.info(t('p4_no_data_available_to_export'));
			return;
		}
		const cc = country.current?.currency_code || 'BDT';
		const factor = country.current?.config?.minor_units_per_major ?? 100;
		const headers = ['Date & Time', 'Rider Name', 'Phone Number', 'Method', 'Reference / TrxID', `Requested Amount (${cc})`, `Received Amount (${cc})`, 'Status', 'Admin Note', 'Confirmed By'];

		const rows = items.map((d) => [
			formatDateTimeInCountryTz(d.created_at),
			`"${(d.driver_name || 'Rider').replace(/"/g, '""')}"`,
			`"${d.driver_phone || ''}"`,
			d.method.toUpperCase(),
			`"${d.reference || ''}"`,
			(d.amount / factor).toFixed(2),
			d.received_amount ? (d.received_amount / factor).toFixed(2) : '',
			d.status,
			`"${(d.admin_note || '').replace(/"/g, '""')}"`,
			`"${(d.confirmed_by_name || '').replace(/"/g, '""')}"`
		]);

		const csvContent = '\uFEFF' + [headers.join(','), ...rows.map((e) => e.join(','))].join('\n');
		const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
		const url = URL.createObjectURL(blob);
		const link = document.createElement('a');
		link.setAttribute('href', url);
		link.setAttribute('download', `kazi_cash_deposits_${status}_${new Date().toISOString().slice(0, 10)}.csv`);
		document.body.appendChild(link);
		link.click();
		document.body.removeChild(link);
		toast.success(t('p4_csv_file_downloaded_successfully'));
	}

	function getMethodBadgeStyle(method: string) {
		const m = method.toLowerCase();
		if (m === 'bkash') return 'bg-pink-50 text-pink-700 border-pink-200 dark:bg-pink-950/40 dark:text-pink-300 dark:border-pink-800';
		if (m === 'nagad') return 'bg-orange-50 text-orange-700 border-orange-200 dark:bg-orange-950/40 dark:text-orange-300 dark:border-orange-800';
		if (m === 'rocket') return 'bg-purple-50 text-purple-700 border-purple-200 dark:bg-purple-950/40 dark:text-purple-300 dark:border-purple-800';
		if (m === 'bank') return 'bg-blue-50 text-blue-700 border-blue-200 dark:bg-blue-950/40 dark:text-blue-300 dark:border-blue-800';
		if (m === 'sslcommerz') return 'bg-teal-50 text-teal-700 border-teal-200 dark:bg-teal-950/40 dark:text-teal-300 dark:border-teal-800';
		return 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-800';
	}

	function getMethodDisplayName(method: string) {
		const m = method.toLowerCase();
		if (m === 'bkash') return 'bKash';
		if (m === 'nagad') return 'Nagad';
		if (m === 'rocket') return 'Rocket';
		if (m === 'bank') return 'Bank Transfer';
		if (m === 'agent_hub') return t('p4_office_hub_cash');
		if (m === 'sslcommerz') return 'SSLCommerz';
		return method.toUpperCase();
	}

	onMount(() => {
		refreshAll();
	});
</script>

<svelte:head>
	<title>{t('p4_rider_cash_deposits_settlements_kazi_admin')}</title>
</svelte:head>

<div class="p-4 sm:p-6 space-y-6 max-w-7xl mx-auto">
	<!-- Top Navigation & Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<div class="flex items-center gap-2">
				<h1 class="text-2xl font-black text-slate-900 dark:text-white tracking-tight">
					{t('p4_rider_cash_deposits_collection')}
				</h1>
				<Badge variant="outline" class="border-emerald-500/40 text-emerald-600 bg-emerald-50/50 dark:bg-emerald-950/30 font-semibold text-xs">
					COD Liability
				</Badge>
			</div>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
				{t('p4_cash_on_delivery_cod_liability_settlements')}
			</p>
		</div>

		<div class="flex items-center gap-2.5 flex-wrap">
			<Button
				variant="outline"
				size="sm"
				onclick={exportToCSV}
				disabled={loading || items.length === 0}
				class="text-xs h-9 font-medium shadow-xs"
			>
				<Download class="w-3.5 h-3.5 mr-1.5 text-slate-500" />
				{t('p4_export_csv')}
			</Button>

			<Button
				size="sm"
				onclick={() => {
					manualModalOpen = true;
					manualSelectedRider = null;
					manualRiderSearch = '';
					manualAmountTaka = '';
					manualReceiptNo = `HUB-${Date.now().toString().slice(-6)}`;
				}}
				class="bg-emerald-600 hover:bg-emerald-700 text-white text-xs h-9 font-bold shadow-xs transition-all cursor-pointer"
			>
				<Plus class="w-4 h-4 mr-1.5" />
				{t('p4_office_cash_entry')}
			</Button>

			<Button
				variant="outline"
				size="sm"
				onclick={refreshAll}
				disabled={loading}
				class="h-9 w-9 p-0 shadow-xs cursor-pointer"
				aria-label={t('p4_refresh')}
				title={t('p4_refresh')}
			>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			</Button>
		</div>
	</div>

	<!-- Summary Error Banner -->
	{#if summaryError}
		<div class="flex items-center gap-2 p-3 rounded-xl bg-rose-50 dark:bg-rose-950/30 border border-rose-200 dark:border-rose-800 text-xs text-rose-700 dark:text-rose-300">
			<AlertCircle class="w-4 h-4 shrink-0" />
			<span class="font-medium">{t('ui_could_not_load_summary')}: {summaryError}</span>
			<button type="button" onclick={loadSummary} class="ml-auto text-rose-600 hover:text-rose-800 font-bold cursor-pointer">
				<RefreshCw class="w-3.5 h-3.5" />
			</button>
		</div>
	{/if}

	<!-- Top Metric KPI Cards -->
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
		<!-- 1. Pending Queue -->
		<button
			type="button"
			onclick={() => { status = 'pending'; loadDeposits(); }}
			class="text-left p-4 rounded-2xl border transition-all cursor-pointer shadow-xs hover:shadow-md {status === 'pending'
				? 'border-amber-300 bg-amber-50/40 dark:bg-amber-950/20 dark:border-amber-800/80 ring-2 ring-amber-400/30'
				: 'border-slate-200/90 bg-white dark:bg-slate-900 dark:border-slate-800'}"
		>
			<div class="flex items-center justify-between text-xs font-semibold text-slate-500 dark:text-slate-400 mb-1.5">
				<span>{t('p4_pending_deposits')}</span>
				<div class="h-7 w-7 rounded-lg bg-amber-100 dark:bg-amber-950/60 text-amber-600 flex items-center justify-center">
					<Clock class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl font-black text-slate-900 dark:text-white tracking-tight">
				{summaryError ? '—' : fmtAmount(summary?.pending_amount || 0)}
			</div>
			<div class="text-xs text-amber-700 dark:text-amber-400 font-semibold mt-1 flex items-center gap-1">
				<span class="inline-block w-2 h-2 rounded-full bg-amber-500 animate-pulse"></span>
				{summaryError ? '—' : t('p4_p0_requests_awaiting_approval', { p0: summary?.pending_count || 0 })}
			</div>
		</button>

		<!-- 2. Today's Collected -->
		<div class="p-4 rounded-2xl border border-slate-200/90 bg-white dark:bg-slate-900 dark:border-slate-800 shadow-xs">
			<div class="flex items-center justify-between text-xs font-semibold text-slate-500 dark:text-slate-400 mb-1.5">
				<span>{t('p4_today_s_collected_cash')}</span>
				<div class="h-7 w-7 rounded-lg bg-emerald-100 dark:bg-emerald-950/60 text-emerald-600 flex items-center justify-center">
					<CheckCircle2 class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl font-black text-emerald-700 dark:text-emerald-400 tracking-tight">
				{summaryError ? '—' : fmtAmount(summary?.today_confirmed_amount || 0)}
			</div>
			<div class="text-xs text-slate-500 dark:text-slate-400 mt-1">
				{summaryError ? '—' : t('p4_p0_deposits_settled_today', { p0: summary?.today_confirmed_count || 0 })}
			</div>
		</div>

		<!-- 3. High Risk Riders -->
		<div class="p-4 rounded-2xl border border-slate-200/90 bg-white dark:bg-slate-900 dark:border-slate-800 shadow-xs">
			<div class="flex items-center justify-between text-xs font-semibold text-slate-500 dark:text-slate-400 mb-1.5">
				<span>{t('p4_high_risk_riders')}</span>
				<div class="h-7 w-7 rounded-lg bg-rose-100 dark:bg-rose-950/60 text-rose-600 flex items-center justify-center">
					<ShieldAlert class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl font-black text-rose-600 dark:text-rose-400 tracking-tight">
				{summaryError ? '—' : `${summary?.high_risk_riders_count || 0} ${t('p4_riders')}`}
			</div>
			<div class="text-xs text-slate-500 dark:text-slate-400 mt-1">
				{t('p4_exceeded_80_limit_or_blocked_riders')}
			</div>
		</div>

		<!-- 4. Total Collected -->
		<div class="p-4 rounded-2xl border border-slate-200/90 bg-white dark:bg-slate-900 dark:border-slate-800 shadow-xs">
			<div class="flex items-center justify-between text-xs font-semibold text-slate-500 dark:text-slate-400 mb-1.5">
				<span>{t('p4_total_settled_cash')}</span>
				<div class="h-7 w-7 rounded-lg bg-indigo-100 dark:bg-indigo-950/60 text-indigo-600 flex items-center justify-center">
					<Banknote class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl font-black text-slate-900 dark:text-white tracking-tight">
				{summaryError ? '—' : fmtAmount(summary?.total_collected_amount || 0)}
			</div>
			<div class="text-xs text-slate-500 dark:text-slate-400 mt-1">
				{t('p4_all_time_total_platform_deposits')}
			</div>
		</div>
	</div>

	<!-- Unified Filter & Search Toolbar -->
	<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-slate-800 p-3.5 shadow-xs space-y-3">
		<!-- Row 1: Search & Status Tabs -->
		<div class="flex flex-col lg:flex-row lg:items-center justify-between gap-3">
			<!-- Search Bar -->
			<div class="relative flex-1 max-w-md">
				<Search class="w-4 h-4 absolute left-3 top-2.5 text-slate-400" />
				<input
					type="text"
					bind:value={searchQuery}
					oninput={() => {
						clearTimeout(searchTimeout);
						searchTimeout = setTimeout(loadDeposits, 300);
					}}
					placeholder={t('p4_search_by_rider_name_phone_or')}
					class="w-full h-9 pl-9 pr-4 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/60 dark:bg-slate-950 text-xs text-slate-900 dark:text-slate-100 placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-emerald-500/20 focus:border-emerald-500"
				/>
				{#if searchQuery}
					<button
						type="button"
						onclick={() => { searchQuery = ''; loadDeposits(); }}
						class="absolute right-2.5 top-2.5 text-slate-400 hover:text-slate-600 cursor-pointer"
					>
						<X class="w-3.5 h-3.5" />
					</button>
				{/if}
			</div>

			<!-- Status Filter Pills -->
			<div class="inline-flex rounded-xl p-1 bg-slate-100 dark:bg-slate-800 text-xs font-bold gap-1 self-start sm:self-auto overflow-x-auto max-w-full">
				{#each [
					{ key: 'pending', label: t('p4_pending'), count: summary?.pending_count },
					{ key: 'confirmed', label: t('p4_confirmed') },
					{ key: 'rejected', label: t('p4_rejected') },
					{ key: 'cancelled', label: t('status_cancelled') },
					{ key: 'all', label: t('p4_all_records') }
				] as tab}
					<button
						type="button"
						onclick={() => { status = tab.key as typeof status; loadDeposits(); }}
						class="px-3 py-1.5 rounded-lg transition-all flex items-center gap-1.5 whitespace-nowrap cursor-pointer {status === tab.key
							? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-xs'
							: 'text-slate-600 dark:text-slate-400 hover:text-slate-900'}"
					>
						<span>{tab.label}</span>
						{#if tab.count != null && tab.count > 0}
							<span class="px-1.5 py-0.2 rounded-full text-[10px] font-black bg-amber-500 text-white">
								{tab.count}
							</span>
						{/if}
					</button>
				{/each}
			</div>
		</div>

		<!-- Row 2: Method & Date Filters -->
		<div class="flex flex-wrap items-center justify-between gap-2.5 pt-2 border-t border-slate-100 dark:border-slate-800/80 text-xs">
			<!-- Payment Method Chips -->
			<div class="flex items-center gap-1.5 flex-wrap">
				<span class="text-slate-400 font-medium text-[11px] mr-1">{t('p4_method')}</span>
				{#each [
					{ key: 'all', label: t('p4_all_methods') },
					{ key: 'bkash', label: 'bKash' },
					{ key: 'nagad', label: 'Nagad' },
					{ key: 'rocket', label: 'Rocket' },
					{ key: 'bank', label: 'Bank' },
					{ key: 'agent_hub', label: t('p4_office_hub') },
					{ key: 'sslcommerz', label: 'SSLCommerz' }
				] as m}
					<button
						type="button"
						onclick={() => { methodFilter = m.key; loadDeposits(); }}
						class="px-2.5 py-1 rounded-lg border text-[11px] font-semibold transition-all cursor-pointer {methodFilter === m.key
							? 'bg-emerald-50 text-emerald-800 border-emerald-300 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-700'
							: 'bg-white text-slate-600 border-slate-200 hover:bg-slate-50 dark:bg-slate-900 dark:border-slate-800 dark:text-slate-400'}"
					>
						{m.label}
					</button>
				{/each}
			</div>

			<!-- Date Filter Dropdown -->
			<div class="flex items-center gap-1.5">
				<span class="text-slate-400 font-medium text-[11px]">{t('p4_period')}</span>
				<select
					bind:value={dateFilter}
					onchange={loadDeposits}
					class="h-8 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-medium text-slate-700 dark:text-slate-300 focus:outline-none focus:ring-1 focus:ring-emerald-500 cursor-pointer"
				>
					<option value="all">{t('p4_all_time')}</option>
					<option value="today">{t('p4_today_s_deposits')}</option>
					<option value="yesterday">{t('p4_yesterday_s_deposits')}</option>
					<option value="7days">{t('p4_last_7_days')}</option>
					<option value="month">{t('p4_this_month')}</option>
				</select>
			</div>
		</div>
	</div>

	<!-- Content Area / List -->
	{#if loading && items.length === 0}
		<div class="space-y-3">
			{#each [1, 2, 3] as i}
				<div class="p-5 rounded-2xl border border-slate-200/80 bg-white dark:bg-slate-900 animate-pulse space-y-3">
					<div class="h-4 w-40 bg-slate-200 dark:bg-slate-800 rounded"></div>
					<div class="h-6 w-72 bg-slate-200 dark:bg-slate-800 rounded"></div>
					<div class="h-3 w-48 bg-slate-100 dark:bg-slate-800 rounded"></div>
				</div>
			{/each}
		</div>
	{:else if error}
		<Card class="border-rose-200 bg-rose-50/30">
			<CardContent class="p-6 text-sm text-rose-700 flex items-center gap-2">
				<AlertCircle class="w-5 h-5 shrink-0" />
				<span>{error}</span>
			</CardContent>
		</Card>
	{:else if items.length === 0}
		<Card class="border-dashed border-slate-200 dark:border-slate-800">
			<CardContent class="p-12 text-center space-y-3">
				<div class="w-12 h-12 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-400 flex items-center justify-center mx-auto">
					<Wallet class="w-6 h-6" />
				</div>
				<div class="space-y-1">
					<h3 class="text-base font-bold text-slate-800 dark:text-slate-200">
						{t('p4_no_deposit_requests_found')}
					</h3>
					<p class="text-xs text-slate-500 max-w-sm mx-auto">
						{#if status === 'pending'}
							{t('p4_no_pending_deposit_requests_all_requests')}
						{:else}
							{t('p4_no_deposit_records_match_your_current')}
						{/if}
					</p>
				</div>
			</CardContent>
		</Card>
	{:else}
		<div class="space-y-3.5">
			{#each items as d (d.id)}
				<div
					class="p-4 sm:p-5 rounded-2xl border transition-all bg-white dark:bg-slate-900 shadow-xs hover:shadow-md {d.status === 'pending'
						? 'border-amber-200/90 dark:border-amber-900/50 bg-gradient-to-r from-amber-50/20 via-white to-white dark:from-amber-950/10'
						: 'border-slate-200/80 dark:border-slate-800'}"
				>
					<div class="flex flex-col lg:flex-row lg:items-center justify-between gap-4">
						<!-- Left: Rider & Method Details -->
						<div class="space-y-2.5 min-w-0 flex-1">
							<!-- Header: Method Badge + TrxID + Status -->
							<div class="flex flex-wrap items-center gap-2">
								<span class="inline-flex items-center px-2.5 py-0.5 rounded-lg text-xs font-bold border {getMethodBadgeStyle(d.method)}">
									{getMethodDisplayName(d.method)}
								</span>

								{#if d.reference}
									<div class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-lg bg-slate-100 dark:bg-slate-800 text-slate-800 dark:text-slate-200 font-mono text-xs font-semibold">
										<span>TrxID: {d.reference}</span>
										<button
											type="button"
											onclick={() => copyReference(d.id, d.reference)}
											class="p-0.5 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 transition-colors cursor-pointer"
											title={t('p4_copy')}
										>
											{#if copiedId === d.id}
												<span class="text-emerald-600 font-bold text-[10px]">{t('p4_copied')}</span>
											{:else}
												<Copy class="w-3 h-3" />
											{/if}
										</button>
									</div>
								{/if}

								<span
									class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-bold border {d.status === 'confirmed'
										? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300'
										: d.status === 'rejected'
											? 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950/40 dark:text-rose-300'
											: d.status === 'cancelled'
												? 'bg-slate-100 text-slate-500 border-slate-300 dark:bg-slate-800 dark:text-slate-400 dark:border-slate-700'
												: 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/40 dark:text-amber-300'}"
								>
									{d.status === 'confirmed'
										? (t('p4_confirmed_2'))
										: d.status === 'rejected'
											? (t('p4_rejected_2'))
											: d.status === 'cancelled'
												? (t('status_cancelled'))
												: (t('p4_pending_2'))}
								</span>

								{#if d.source === 'gateway'}
									<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-bold border bg-indigo-50 text-indigo-700 border-indigo-200 dark:bg-indigo-950/40 dark:text-indigo-300 dark:border-indigo-700">
										<Radio class="w-3 h-3" />
										{t('ui_app_payment')}
									</span>
								{/if}

								<span class="text-[11px] text-slate-400 ml-auto sm:ml-0">
									{new Date(d.created_at).toLocaleString(isBn ? 'bn-BD' : 'en-US', { dateStyle: 'medium', timeStyle: 'short' })}
								</span>
							</div>

							<!-- Rider Info & Profile Link -->
							<div class="flex flex-wrap items-center gap-3 text-xs">
								<div class="flex items-center gap-1.5 font-bold text-slate-900 dark:text-white">
									<User class="w-3.5 h-3.5 text-slate-400" />
									<span class="text-sm">{d.driver_name || 'Rider'}</span>
								</div>

								{#if d.driver_phone}
									<a
										href="tel:{d.driver_phone}"
										class="flex items-center gap-1 text-slate-500 hover:text-emerald-600 dark:hover:text-emerald-400 transition-colors"
									>
										<Phone class="w-3 h-3" />
										<span>{d.driver_phone}</span>
									</a>
								{/if}

								{#if d.driver_id}
									<a
										href="/admin/fleet/live-map"
										class="text-blue-600 dark:text-blue-400 hover:underline inline-flex items-center gap-0.5 text-[11px] font-medium"
									>
										<span>{t('p4_profile')}</span>
										<ExternalLink class="w-2.5 h-2.5" />
									</a>
								{/if}
							</div>

							<!-- Rider Cash-in-Hand Context Box -->
							<div class="p-2.5 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/80 dark:border-slate-800 flex flex-wrap items-center gap-x-5 gap-y-1.5 text-xs">
								<div>
									<span class="text-slate-400 text-[11px]">{t('p4_deposit_request')}</span>
									<span class="font-black text-slate-900 dark:text-white ml-1 text-sm">{fmtAmount(d.amount, d.currency)}</span>
								</div>

								{#if d.cash_held != null}
									<div>
										<span class="text-slate-400 text-[11px]">{t('p4_cash_in_hand')}</span>
										<span class="font-bold text-slate-800 dark:text-slate-200 ml-1">{fmtAmount(d.cash_held, d.currency)}</span>
									</div>

									<div>
										<span class="text-slate-400 text-[11px]">{t('p4_remaining_after_approval')}</span>
										<span class="font-bold ml-1 {d.cash_held - d.amount < 0 ? 'text-amber-600' : 'text-emerald-600 dark:text-emerald-400'}">
											{fmtAmount(Math.max(0, d.cash_held - d.amount), d.currency)}
										</span>
									</div>
								{/if}

								{#if d.is_blocked}
									<div class="ml-auto flex items-center gap-1 text-[11px] font-bold text-rose-600 bg-rose-50 dark:bg-rose-950/40 px-2 py-0.5 rounded border border-rose-200 dark:border-rose-800">
										<ShieldAlert class="w-3 h-3" />
										<span>{t('p4_blocked_by_cash_limit_unblocks_on')}</span>
									</div>
								{/if}
							</div>

							<!-- Confirmed / Rejected Audit Information -->
							{#if d.status === 'confirmed' || d.status === 'rejected'}
								<div class="text-[11px] text-slate-500 dark:text-slate-400 flex flex-wrap items-center gap-x-3 gap-y-1 pt-0.5">
									{#if d.received_amount != null}
										<span class="font-semibold text-emerald-700 dark:text-emerald-400">
											{t('p4_received_amount')} {fmtAmount(d.received_amount, d.currency)}
											{#if d.received_amount !== d.amount}
												<span class="text-amber-600 font-normal">
													({fmtAmount(Math.abs(d.amount - d.received_amount), d.currency)} {d.received_amount < d.amount ? (t('p4_less')) : (t('p4_more'))})
												</span>
											{/if}
										</span>
										<span>•</span>
									{/if}

									{#if d.confirmed_at}
										<span>{t('p4_settled')} {new Date(d.confirmed_at).toLocaleString(isBn ? 'bn-BD' : 'en-US', { dateStyle: 'short', timeStyle: 'short' })}</span>
										<span>•</span>
									{/if}

									{#if d.confirmed_by_name}
										<span>{t('p4_confirmed_by')} <strong class="text-slate-700 dark:text-slate-300">{d.confirmed_by_name}</strong></span>
									{:else if d.status === 'confirmed' && d.source === 'gateway'}
										<span class="text-indigo-600 dark:text-indigo-400 font-semibold">{t('ui_auto_confirmed_app_payment')}</span>
									{/if}

									{#if d.admin_note}
										<div class="w-full text-slate-600 dark:text-slate-300 bg-slate-100/60 dark:bg-slate-800/40 px-2.5 py-1 rounded text-xs mt-1">
											{t('p4_note')} {d.admin_note}
										</div>
									{/if}
								</div>
							{/if}
						</div>

						<!-- Right: Actions for Pending Items -->
						{#if d.status === 'pending'}
							<div class="flex flex-row lg:flex-col gap-2 shrink-0 pt-2 lg:pt-0 border-t lg:border-t-0 border-slate-100 dark:border-slate-800">
								<!-- 1-Click Quick Full Confirm -->
								<Button
									size="sm"
									onclick={() => quickConfirm(d)}
									disabled={busyId === d.id}
									class="bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-xs h-9 shadow-xs cursor-pointer"
								>
									{#if busyId === d.id}
										<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
										{t('p4_verifying')}
									{:else}
										<Check class="w-3.5 h-3.5 mr-1.5" />
										{t('p4_quick_full_confirm')}
									{/if}
								</Button>

								<div class="flex gap-2">
									<!-- Partial / Note Confirm -->
									<Button
										size="sm"
										variant="outline"
										onclick={() => openConfirmModal(d)}
										disabled={busyId === d.id}
										class="text-xs h-8 text-slate-700 dark:text-slate-300 cursor-pointer"
										title={t('p4_modify_received_amount_or_add_note')}
									>
										{t('p4_partial_custom')}
									</Button>

									<!-- Reject -->
									<Button
										size="sm"
										variant="outline"
										onclick={() => openRejectModal(d)}
										disabled={busyId === d.id}
										class="text-xs h-8 border-rose-200 text-rose-600 hover:bg-rose-50 dark:border-rose-900/60 dark:hover:bg-rose-950/30 cursor-pointer"
									>
										<X class="w-3 h-3 mr-1" />
										{t('p4_reject')}
									</Button>
								</div>
							</div>
						{/if}
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>

<!-- Modal 1: Confirm / Partial Deposit -->
{#if confirmModal}
	<div class="fixed inset-0 z-50 bg-slate-950/60 backdrop-blur-xs flex items-center justify-center p-4" role="dialog" aria-modal="true">
		<form
			onsubmit={submitConfirmModal}
			class="bg-white dark:bg-slate-900 rounded-2xl p-6 w-full max-w-md space-y-4 shadow-xl border border-slate-200 dark:border-slate-800"
		>
			<div class="flex items-center justify-between">
				<h3 class="font-bold text-base text-slate-900 dark:text-white">
					{t('p4_approve_cash_deposit')}
				</h3>
				<button type="button" onclick={() => (confirmModal = null)} class="text-slate-400 hover:text-slate-600 cursor-pointer"><X class="w-4 h-4" /></button>
			</div>

			<div class="p-3 rounded-xl bg-slate-50 dark:bg-slate-800/60 space-y-1.5 text-xs">
				<div class="flex justify-between">
					<span class="text-slate-400">{t('p4_rider')}</span>
					<strong class="text-slate-800 dark:text-slate-200">{confirmModal.deposit.driver_name || 'Rider'} ({confirmModal.deposit.driver_phone})</strong>
				</div>
				<div class="flex justify-between">
					<span class="text-slate-400">{t('p4_method_trxid')}</span>
					<span class="font-mono">{confirmModal.deposit.method.toUpperCase()} · {confirmModal.deposit.reference}</span>
				</div>
				<div class="flex justify-between">
					<span class="text-slate-400">{t('p4_requested_amount')}</span>
					<strong class="text-slate-900 dark:text-white">{fmtAmount(confirmModal.deposit.amount, confirmModal.deposit.currency)}</strong>
				</div>
				{#if confirmModal.deposit.cash_held != null}
					<div class="flex justify-between pt-1 border-t border-slate-200 dark:border-slate-700">
						<span class="text-slate-400">{t('p4_rider_s_current_cash')}</span>
						<span class="font-bold text-emerald-600">{fmtAmount(confirmModal.deposit.cash_held, confirmModal.deposit.currency)}</span>
					</div>
				{/if}
			</div>

			<div class="space-y-1.5">
				<label for="received-taka-input" class="text-xs font-semibold text-slate-700 dark:text-slate-300">
					{t('p4_actual_received_amount')} <span class="text-rose-500">*</span>
				</label>
				<input
					id="received-taka-input"
					type="number"
					step="0.01"
					min="0.01"
					inputmode="decimal"
					bind:value={confirmModal.receivedTaka}
					class="w-full h-10 px-3.5 rounded-xl border border-slate-200 bg-white text-sm font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-emerald-500/20 focus:border-emerald-500 dark:bg-slate-950 dark:border-slate-800 dark:text-slate-100"
					required
				/>
				<div class="flex gap-2 pt-1">
					<button
						type="button"
						onclick={() => (confirmModal!.receivedTaka = (confirmModal!.deposit.amount / 100).toFixed(0))}
						class="text-[11px] text-emerald-600 hover:underline font-semibold cursor-pointer"
					>
						{t('p4_full_amount_p0', { p0: (confirmModal.deposit.amount / 100).toLocaleString(), currency: country.currencySymbol })}
					</button>
				</div>
			</div>

			<div class="space-y-1.5">
				<label for="confirm-note-input" class="text-xs font-semibold text-slate-700 dark:text-slate-300">
					{t('p4_admin_note_optional')}
				</label>
				<input
					id="confirm-note-input"
					type="text"
					bind:value={confirmModal.note}
					placeholder={t('p4_e_g_bank_statement_verified_partial')}
					class="w-full h-10 px-3.5 rounded-xl border border-slate-200 bg-white text-xs text-slate-900 focus:outline-none focus:ring-2 focus:ring-emerald-500/20 focus:border-emerald-500 dark:bg-slate-950 dark:border-slate-800 dark:text-slate-100"
				/>
			</div>

			<div class="flex justify-end gap-2.5 pt-2">
				<Button type="button" variant="outline" size="sm" onclick={() => (confirmModal = null)} class="cursor-pointer">
					{t('p4_cancel')}
				</Button>
				<Button
					type="submit"
					size="sm"
					disabled={busyId !== null}
					class="bg-emerald-600 hover:bg-emerald-700 text-white font-bold cursor-pointer"
				>
					{#if busyId}
						<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
					{/if}
					{t('p4_confirm_approval')}
				</Button>
			</div>
		</form>
	</div>
{/if}

<!-- Modal 2: Reject Deposit -->
{#if rejectModal}
	<div class="fixed inset-0 z-50 bg-slate-950/60 backdrop-blur-xs flex items-center justify-center p-4" role="dialog" aria-modal="true">
		<form
			onsubmit={submitRejectModal}
			class="bg-white dark:bg-slate-900 rounded-2xl p-6 w-full max-w-md space-y-4 shadow-xl border border-slate-200 dark:border-slate-800"
		>
			<div class="flex items-center justify-between">
				<h3 class="font-bold text-base text-rose-600 dark:text-rose-400 flex items-center gap-1.5">
					<X class="w-4 h-4" />
					{t('p4_reject_deposit_request')}
				</h3>
				<button type="button" onclick={() => (rejectModal = null)} class="text-slate-400 hover:text-slate-600 cursor-pointer"><X class="w-4 h-4" /></button>
			</div>

			<div class="p-3 rounded-xl bg-slate-50 dark:bg-slate-800/60 space-y-1 text-xs">
				<div class="flex justify-between">
					<span class="text-slate-400">{t('p4_rider')}</span>
					<strong>{rejectModal.deposit.driver_name || 'Rider'} ({rejectModal.deposit.driver_phone})</strong>
				</div>
				<div class="flex justify-between">
					<span class="text-slate-400">{t('p4_requested_amount')}</span>
					<strong>{fmtAmount(rejectModal.deposit.amount, rejectModal.deposit.currency)}</strong>
				</div>
				<div class="flex justify-between">
					<span class="text-slate-400">TrxID:</span>
					<span class="font-mono">{rejectModal.deposit.reference}</span>
				</div>
			</div>

			<div class="space-y-1.5">
				<label for="reject-preset-select" class="text-xs font-semibold text-slate-700 dark:text-slate-300">
					{t('p4_select_rejection_reason')} <span class="text-rose-500">*</span>
				</label>
				<select
					id="reject-preset-select"
					bind:value={rejectModal.presetReason}
					class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-xs font-medium text-slate-800 focus:outline-none focus:ring-2 focus:ring-rose-500/20 focus:border-rose-500 dark:bg-slate-950 dark:border-slate-800 dark:text-slate-200 cursor-pointer"
				>
					{#each PRESET_REASONS as reason}
						<option value={reason}>{reason}</option>
					{/each}
				</select>
			</div>

			<div class="space-y-1.5">
				<label for="reject-custom-input" class="text-xs font-semibold text-slate-700 dark:text-slate-300">
					{t('p4_detailed_reason_or_additional_note_optional')}
				</label>
				<textarea
					id="reject-custom-input"
					bind:value={rejectModal.customNote}
					rows="2"
					placeholder={t('p4_e_g_no_matching_transaction_found')}
					class="w-full p-3 rounded-xl border border-slate-200 bg-white text-xs text-slate-900 focus:outline-none focus:ring-2 focus:ring-rose-500/20 focus:border-rose-500 dark:bg-slate-950 dark:border-slate-800 dark:text-slate-100 resize-none"
				></textarea>
			</div>

			<div class="flex justify-end gap-2.5 pt-2">
				<Button type="button" variant="outline" size="sm" onclick={() => (rejectModal = null)} class="cursor-pointer">
					{t('p4_cancel')}
				</Button>
				<Button
					type="submit"
					size="sm"
					disabled={busyId !== null}
					class="bg-rose-600 hover:bg-rose-700 text-white font-bold cursor-pointer"
				>
					{#if busyId}
						<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
					{/if}
					{t('p4_confirm_rejection')}
				</Button>
			</div>
		</form>
	</div>
{/if}

<!-- Modal 3: Manual Office Cash Collection -->
{#if manualModalOpen}
	<div class="fixed inset-0 z-50 bg-slate-950/60 backdrop-blur-xs flex items-center justify-center p-4" role="dialog" aria-modal="true">
		<form
			onsubmit={submitManualDeposit}
			class="bg-white dark:bg-slate-900 rounded-2xl p-6 w-full max-w-lg space-y-4 shadow-xl border border-slate-200 dark:border-slate-800"
		>
			<div class="flex items-center justify-between">
				<div class="flex items-center gap-2">
					<div class="h-8 w-8 rounded-lg bg-emerald-100 dark:bg-emerald-950/60 text-emerald-600 flex items-center justify-center">
						<Plus class="w-4 h-4" />
					</div>
					<div>
						<h3 class="font-bold text-base text-slate-900 dark:text-white">
							{t('p4_office_hub_cash_collection_entry')}
						</h3>
						<p class="text-[11px] text-slate-500">
							{t('p4_record_immediate_cash_deposit_when_rider')}
						</p>
					</div>
				</div>
				<button type="button" onclick={() => (manualModalOpen = false)} class="text-slate-400 hover:text-slate-600 cursor-pointer"><X class="w-4 h-4" /></button>
			</div>

			<!-- Search Rider -->
			<div class="space-y-1.5 relative">
				<label for="manual-rider-search" class="text-xs font-semibold text-slate-700 dark:text-slate-300">
					{t('p4_search_rider_name_or_phone')} <span class="text-rose-500">*</span>
				</label>
				<div class="relative">
					<Search class="w-4 h-4 absolute left-3 top-2.5 text-slate-400" />
					<input
						id="manual-rider-search"
						type="text"
						bind:value={manualRiderSearch}
						oninput={onSearchDriverInput}
						placeholder={t('p4_type_rider_name_or_mobile_number')}
						class="w-full h-10 pl-9 pr-4 rounded-xl border border-slate-200 bg-white text-xs text-slate-900 focus:outline-none focus:ring-2 focus:ring-emerald-500/20 focus:border-emerald-500 dark:bg-slate-950 dark:border-slate-800 dark:text-slate-100"
					/>
					{#if manualSearching}
						<Loader2 class="w-4 h-4 absolute right-3 top-3 animate-spin text-slate-400" />
					{/if}
				</div>

				<!-- Live Search Dropdown -->
				{#if manualRidersList.length > 0}
					<div class="absolute left-0 right-0 top-full mt-1 bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-lg z-20 max-h-48 overflow-y-auto divide-y divide-slate-100 dark:divide-slate-800">
						{#each manualRidersList as r}
							<button
								type="button"
								onclick={() => selectRiderForManual(r)}
								class="w-full p-2.5 text-left text-xs hover:bg-slate-50 dark:hover:bg-slate-800/60 flex items-center justify-between cursor-pointer"
							>
								<div>
									<div class="font-bold text-slate-900 dark:text-white">{r.driver_name}</div>
									<div class="text-[11px] text-slate-500">{r.driver_phone}</div>
								</div>
								<div class="text-right">
									<div class="font-bold text-emerald-600">{fmtAmount(r.cash_held, r.currency)}</div>
									<div class="text-[10px] text-slate-400">{t('p4_cash_in_hand_2')}</div>
								</div>
							</button>
						{/each}
					</div>
				{/if}
			</div>

			{#if manualSelectedRider}
				<div class="p-3 rounded-xl bg-emerald-50/60 dark:bg-emerald-950/20 border border-emerald-200 dark:border-emerald-800/60 flex items-center justify-between text-xs">
					<div>
						<div class="font-bold text-emerald-900 dark:text-emerald-200">{manualSelectedRider.driver_name}</div>
						<div class="text-[11px] text-emerald-700 dark:text-emerald-400">{manualSelectedRider.driver_phone}</div>
					</div>
					<div class="text-right">
						<div class="text-[10px] text-emerald-700 dark:text-emerald-400">{t('p4_current_cash_liability')}</div>
						<div class="font-black text-sm text-emerald-900 dark:text-emerald-200">{fmtAmount(manualSelectedRider.cash_held, manualSelectedRider.currency)}</div>
					</div>
				</div>
			{/if}

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
				<!-- Amount in Taka -->
				<div class="space-y-1.5">
					<label for="manual-amount-input" class="text-xs font-semibold text-slate-700 dark:text-slate-300">
						{t('p4_deposit_amount')} <span class="text-rose-500">*</span>
					</label>
					<input
						id="manual-amount-input"
						type="number"
						step="0.01"
						min="0.01"
						inputmode="decimal"
						bind:value={manualAmountTaka}
						placeholder="e.g. 2000"
						class="w-full h-10 px-3.5 rounded-xl border border-slate-200 bg-white text-sm font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-emerald-500/20 focus:border-emerald-500 dark:bg-slate-950 dark:border-slate-800 dark:text-slate-100"
						required
					/>
				</div>

				<!-- Payment Method -->
				<div class="space-y-1.5">
					<label for="manual-method-select" class="text-xs font-semibold text-slate-700 dark:text-slate-300">
						{t('p4_payment_method')}
					</label>
					<select
						id="manual-method-select"
						bind:value={manualMethod}
						class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-xs font-medium text-slate-800 focus:outline-none focus:ring-2 focus:ring-emerald-500/20 focus:border-emerald-500 dark:bg-slate-950 dark:border-slate-800 dark:text-slate-200 cursor-pointer"
					>
						<option value="agent_hub">{t('p4_office_hub_cash_counter')}</option>
						<option value="bank">{t('p4_bank_deposit')}</option>
						<option value="bkash">bKash Merchant</option>
						<option value="nagad">Nagad Merchant</option>
						<option value="rocket">Rocket Merchant</option>
					</select>
				</div>
			</div>

			<!-- Quick Amount Buttons -->
			{#if manualSelectedRider && manualSelectedRider.cash_held > 0}
				<div class="flex items-center gap-1.5 flex-wrap text-xs">
					<span class="text-slate-400 text-[11px]">{t('p4_quick_select')}</span>
					<button
						type="button"
						onclick={() => {
							const factor = country.current?.config?.minor_units_per_major ?? 100;
							const decimals = country.current?.currency_decimals ?? 2;
							manualAmountTaka = (manualSelectedRider!.cash_held / factor).toFixed(decimals);
						}}
						class="px-2 py-0.5 rounded bg-emerald-50 text-emerald-700 border border-emerald-200 text-[11px] font-semibold cursor-pointer"
					>
						{t('p4_full_amount')} ({fmtAmount(manualSelectedRider.cash_held, manualSelectedRider.currency)})
					</button>
					{#each [1000, 2000, 3000, 5000] as amt}
						<button
							type="button"
							onclick={() => (manualAmountTaka = amt.toString())}
							class="px-2 py-0.5 rounded bg-slate-100 hover:bg-slate-200 text-slate-700 dark:bg-slate-800 dark:text-slate-300 dark:hover:bg-slate-700 text-[11px] cursor-pointer"
						>
							{i18n.formatPrice(amt, manualSelectedRider.currency || country.currencyCode)}
						</button>
					{/each}
				</div>
			{/if}

			<!-- Receipt No -->
			<div class="space-y-1.5">
				<label for="manual-receipt-input" class="text-xs font-semibold text-slate-700 dark:text-slate-300">
					{t('p4_money_receipt_voucher_no')}
				</label>
				<input
					id="manual-receipt-input"
					type="text"
					bind:value={manualReceiptNo}
					placeholder="e.g. MR-2026-0012"
					class="w-full h-10 px-3.5 rounded-xl border border-slate-200 bg-white text-xs font-mono text-slate-900 focus:outline-none focus:ring-2 focus:ring-emerald-500/20 focus:border-emerald-500 dark:bg-slate-950 dark:border-slate-800 dark:text-slate-100"
				/>
			</div>

			<!-- Note -->
			<div class="space-y-1.5">
				<label for="manual-note-input" class="text-xs font-semibold text-slate-700 dark:text-slate-300">
					{t('p4_admin_note')}
				</label>
				<input
					id="manual-note-input"
					type="text"
					bind:value={manualNote}
					placeholder={t('p4_e_g_handed_over_at_office')}
					class="w-full h-10 px-3.5 rounded-xl border border-slate-200 bg-white text-xs text-slate-900 focus:outline-none focus:ring-2 focus:ring-emerald-500/20 focus:border-emerald-500 dark:bg-slate-950 dark:border-slate-800 dark:text-slate-100"
				/>
			</div>

			<div class="flex justify-end gap-2.5 pt-2">
				<Button type="button" variant="outline" size="sm" onclick={() => (manualModalOpen = false)} class="cursor-pointer">
					{t('p4_cancel')}
				</Button>
				<Button
					type="submit"
					size="sm"
					disabled={manualSaving || !manualSelectedRider}
					class="bg-emerald-600 hover:bg-emerald-700 text-white font-bold cursor-pointer"
				>
					{#if manualSaving}
						<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
					{/if}
					{t('p4_confirm_cash_received_approved')}
				</Button>
			</div>
		</form>
	</div>
{/if}
