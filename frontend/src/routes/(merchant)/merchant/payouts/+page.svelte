<script lang="ts">
	import type { MethodKey, HistoryFilter, PayoutSummary, MerchantPayout, CommissionEntry } from './types';
	import { normalizeDigits, formatMoney, isValidMethod, getMethodConfig } from './helpers';
	import { exportPayoutsCsv } from './csv-export';
	import PayoutsHeader from './_components/PayoutsHeader.svelte';
	import PayoutKpiCards from './_components/PayoutKpiCards.svelte';
	import PayoutReserveInfo from './_components/PayoutReserveInfo.svelte';
	import PayoutMethodPicker from './_components/PayoutMethodPicker.svelte';
	import PayoutAmountFields from './_components/PayoutAmountFields.svelte';
	import PayoutTabsHeader from './_components/PayoutTabsHeader.svelte';
	import PayoutHistoryTab from './_components/PayoutHistoryTab.svelte';
	import CommissionLedgerTab from './_components/CommissionLedgerTab.svelte';
	import CommissionRatesTab from './_components/CommissionRatesTab.svelte';
	import PayoutReviewModal from './_components/PayoutReviewModal.svelte';
	import CancelPayoutModal from './_components/CancelPayoutModal.svelte';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api, ApiError } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import PayoutStatement from '$lib/components/merchant/payout-statement.svelte';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';
	import { toast } from 'svelte-sonner';
	import { Wallet, History, AlertTriangle, RefreshCw, ShieldCheck, Calculator } from 'lucide-svelte';



	// Core data state
	let summary = $state<PayoutSummary | null>(null);
	let payouts = $state<MerchantPayout[]>([]);
	let commissions = $state<CommissionEntry[]>([]);
	let loading = $state(true);
	let refreshing = $state(false);
	let loadError = $state<string | null>(null);
	let hasInitializedMethod = $state(false);

	// Form state (strictly empty initial values — never hardcoded)
	let selectedMethod = $state<MethodKey>('bkash');
	let amountInput = $state('');
	let accountNumber = $state('');
	let accountName = $state('');
	let bankName = $state('');
	let saveAccount = $state(true);

	// Tabs, filters, modals & actions state
	let activeTab = $state<'history' | 'commission' | 'rates' | 'statement'>('history');

	$effect(() => {
		const tabParam = page.url.searchParams.get('tab');
		if (tabParam === 'rates' || tabParam === 'commission-rates') {
			activeTab = 'rates';
		} else if (tabParam === 'commission') {
			activeTab = 'rates';
		} else if (tabParam === 'statement') {
			activeTab = 'statement';
		}
	});
	let statusFilter = $state<HistoryFilter>('all');
	let searchQuery = $state('');
	let copiedId = $state<string | null>(null);
	let showConfirmModal = $state(false);
	let submitting = $state(false);
	let cancelTarget = $state<MerchantPayout | null>(null);
	let cancelling = $state(false);


	// Derived summary metrics
	const availableBalancePaisa = $derived(summary?.available_balance ?? 0);
	const pendingPayoutsPaisa = $derived(summary?.pending_payouts ?? 0);
	const totalPaidOutPaisa = $derived(summary?.total_paid_out ?? 0);
	const totalFeesPaidPaisa = $derived(summary?.total_fees_paid ?? 0);
	const thisMonthRevenuePaisa = $derived(summary?.this_month_revenue ?? 0);
	const thisMonthCommissionPaisa = $derived(summary?.this_month_commission ?? 0);
	const commissionRate = $derived(summary?.commission_rate ?? 15);
	const walletBalancePaisa = $derived(summary?.wallet_balance ?? 0);
	const mfsFeePercent = $derived(
		typeof summary?.mfs_fee_percent === 'number' && summary.mfs_fee_percent >= 0
			? summary.mfs_fee_percent
			: 1.5
	);
	const minPayoutPaisa = $derived(
		summary?.min_payout && summary.min_payout > 0 ? summary.min_payout : 5000
	);
	const maxDailyPayoutPaisa = $derived(
		summary?.max_daily_payout && summary.max_daily_payout > 0
			? summary.max_daily_payout
			: 10000000
	);
	const todayPayoutsPaisa = $derived(summary?.today_payouts ?? 0);
	const dailyRemainingPaisa = $derived(Math.max(0, maxDailyPayoutPaisa - todayPayoutsPaisa));
	const dailyProgressPct = $derived(
		maxDailyPayoutPaisa > 0
			? Math.min(100, Math.round((todayPayoutsPaisa / maxDailyPayoutPaisa) * 100))
			: 0
	);
	const pendingCount = $derived(
		summary?.pending_count ??
			payouts.filter((p) => p.status === 'pending' || p.status === 'processing' || p.status === 'awaiting_second_approval').length
	);

	const activeMethodConfig = $derived(getMethodConfig(selectedMethod));

	// Parsed amount & live fee/net calculator
	const parsedAmountTaka = $derived.by(() => {
		const cleaned = normalizeDigits(amountInput).replace(/,/g, '').trim();
		if (!cleaned) return NaN;
		const n = Number(cleaned);
		return Number.isFinite(n) ? n : NaN;
	});

	const parsedAmountPaisa = $derived(
		Number.isFinite(parsedAmountTaka) && parsedAmountTaka > 0
			? Math.round(parsedAmountTaka * 100)
			: 0
	);

	const activeFeePercent = $derived(activeMethodConfig.isMfs ? mfsFeePercent : 0);
	const estimatedFeePaisa = $derived(
		parsedAmountPaisa > 0 && activeFeePercent > 0
			? Math.round((parsedAmountPaisa * activeFeePercent) / 100)
			: 0
	);
	const estimatedNetPaisa = $derived(Math.max(0, parsedAmountPaisa - estimatedFeePaisa));
	const projectedWalletBalancePaisa = $derived(walletBalancePaisa + parsedAmountPaisa);

	const amountFeedback = $derived.by(
		(): { tone: 'idle' | 'error' | 'warn' | 'ok'; text: string } => {
			if (!amountInput.trim()) {
				return {
					tone: 'idle',
					text: t('ui_min_daily_remaining', { p0: formatMoney(minPayoutPaisa), p1: formatMoney(dailyRemainingPaisa) })
				};
			}
			if (!Number.isFinite(parsedAmountTaka) || parsedAmountPaisa <= 0) {
				return {
					tone: 'error',
					text: t('please_enter_a_valid_number')
				};
			}
			if (parsedAmountPaisa < minPayoutPaisa) {
				return {
					tone: 'error',
					text: t('ui_minimum_payout_amount_is', { p0: formatMoney(minPayoutPaisa) })
				};
			}
			if (parsedAmountPaisa > availableBalancePaisa) {
				return {
					tone: 'error',
					text: t('ui_exceeds_available_balance', { p0: formatMoney(availableBalancePaisa) })
				};
			}
			if (parsedAmountPaisa > dailyRemainingPaisa) {
				return {
					tone: 'warn',
					text: t('ui_exceeds_today_s_daily_limit_remaining', { p0: formatMoney(dailyRemainingPaisa) })
				};
			}
			return {
				tone: 'ok',
				text: `Processing fee: ${estimatedFeePaisa > 0 ? formatMoney(estimatedFeePaisa) : '৳0'} • Net receivable: ${formatMoney(estimatedNetPaisa)}`
			};
		}
	);

	// Saved account & recent payout lookup (zero hardcoded defaults)
	function getSavedDataForMethod(method: MethodKey): {
		number: string;
		name: string;
		bank: string;
		hasAny: boolean;
		source: 'saved' | 'recent' | 'none';
	} {
		if (method === 'wallet') {
			return { number: '', name: '', bank: '', hasAny: false, source: 'none' };
		}

		const saved = summary?.saved_payout_account;
		if (saved) {
			if (method === 'bkash' && (saved.bkash_number || '').trim()) {
				return {
					number: saved.bkash_number!.trim(),
					name: '',
					bank: '',
					hasAny: true,
					source: 'saved'
				};
			}
			if (method === 'nagad' && (saved.nagad_number || '').trim()) {
				return {
					number: saved.nagad_number!.trim(),
					name: '',
					bank: '',
					hasAny: true,
					source: 'saved'
				};
			}
			if (method === 'rocket' && (saved.rocket_number || '').trim()) {
				return {
					number: saved.rocket_number!.trim(),
					name: '',
					bank: '',
					hasAny: true,
					source: 'saved'
				};
			}
			if (method === 'bank') {
				const num = (saved.bank_account_number || '').trim();
				const name = (saved.bank_account_name || '').trim();
				const bank = (saved.bank_name || '').trim();
				if (num || name || bank) {
					return { number: num, name, bank, hasAny: true, source: 'saved' };
				}
			}
		}

		// Fallback to most recent payout for the same method
		const recent = payouts.find(
			(p) => (p.method || '').trim().toLowerCase() === method && (p.account_number || '').trim()
		);
		if (recent) {
			return {
				number: (recent.account_number || '').trim(),
				name: (recent.account_name || '').trim(),
				bank: '',
				hasAny: true,
				source: 'recent'
			};
		}

		return { number: '', name: '', bank: '', hasAny: false, source: 'none' };
	}

	const savedForSelected = $derived(getSavedDataForMethod(selectedMethod));

	function applySavedAccount(method: MethodKey, notify = false) {
		if (method === 'wallet') {
			accountNumber = '';
			accountName = '';
			bankName = '';
			return;
		}
		const data = getSavedDataForMethod(method);
		if (data.hasAny) {
			accountNumber = data.number;
			accountName = data.name;
			bankName = method === 'bank' ? data.bank : '';
			if (notify) {
				toast.success(
					data.source === 'saved'
						? t('filled_from_your_saved_payout_account')
						: t('filled_from_your_most_recent_payout')
				);
			}
		} else if (!notify) {
			accountNumber = '';
			accountName = '';
			bankName = '';
		}
	}

	function selectMethod(method: MethodKey) {
		selectedMethod = method;
		applySavedAccount(method, false);
	}

	function setAmountFromTaka(taka: number) {
		if (taka <= 0) return;
		amountInput = String(taka);
	}

	function setPercentageAmount(pct: number) {
		const maxAllowed = Math.min(availableBalancePaisa, dailyRemainingPaisa);
		const targetPaisa = Math.floor((availableBalancePaisa * pct) / 100);
		const clampedPaisa = Math.min(targetPaisa, maxAllowed);
		const wholeTaka = Math.floor(clampedPaisa / 100);
		if (wholeTaka > 0) {
			amountInput = String(wholeTaka);
		}
	}

	// History filters & counts
	const historyCounts = $derived({
		all: payouts.length,
		pending: payouts.filter((p) => p.status === 'pending' || p.status === 'awaiting_second_approval').length,
		processing: payouts.filter((p) => p.status === 'processing').length,
		completed: payouts.filter((p) => p.status === 'completed').length,
		failed_rejected: payouts.filter((p) => p.status === 'failed' || p.status === 'rejected').length,
		cancelled: payouts.filter((p) => p.status === 'cancelled').length
	});

	const filterTabs = $derived<{ key: HistoryFilter; label: string }[]>([
		{ key: 'all', label: t('ref_tab_all') },
		{ key: 'pending', label: t('ref_tab_pending') },
		{ key: 'processing', label: t('processing_105') },
		{ key: 'completed', label: t('ref_tab_completed') },
		{ key: 'failed_rejected', label: t('failed_rejected') },
		{ key: 'cancelled', label: t('cancelled') }
	]);

	const statusFilteredPayouts = $derived.by(() => {
		if (statusFilter === 'all') return payouts;
		if (statusFilter === 'failed_rejected') {
			return payouts.filter((p) => p.status === 'failed' || p.status === 'rejected');
		}
		return payouts.filter((p) => p.status === statusFilter);
	});

	const filteredPayouts = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return statusFilteredPayouts;
		return statusFilteredPayouts.filter((p) =>
			(p.id ?? '').toLowerCase().includes(q) ||
			(p.reference_id ?? '').toLowerCase().includes(q) ||
			(p.method ?? '').toLowerCase().includes(q) ||
			(p.account_number ?? '').toLowerCase().includes(q) ||
			(p.account_name ?? '').toLowerCase().includes(q) ||
			(p.status ?? '').toLowerCase().includes(q) ||
			(p.failure_reason ?? '').toLowerCase().includes(q)
		);
	});

	const filteredCommissions = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return commissions;
		return commissions.filter((c) =>
			(c.id ?? '').toLowerCase().includes(q) ||
			(c.order_id ?? '').toLowerCase().includes(q) ||
			(c.order_number ?? '').toLowerCase().includes(q) ||
			(c.order_status ?? '').toLowerCase().includes(q) ||
			(c.payment_method ?? '').toLowerCase().includes(q)
		);
	});

	// Commission ledger totals
	const commissionTotals = $derived.by(() => {
		let gross = 0;
		let commission = 0;
		let tax = 0;
		let net = 0;
		for (const c of filteredCommissions) {
			gross += Number(c.order_total) || 0;
			commission += Number(c.commission_amt) || 0;
			tax += Number(c.tax_on_commission) || 0;
			net += Number(c.net_to_merchant) || 0;
		}
		return { gross, commission, tax, net };
	});

	// Data loading via Promise.allSettled with inline error banner
	async function loadAll(isManualRefresh = false) {
		if (isManualRefresh) {
			refreshing = true;
		} else {
			loading = true;
		}
		loadError = null;

		const [sumRes, histRes, commRes] = await Promise.allSettled([
			api.get<PayoutSummary>('/restaurants/my/payouts/summary'),
			api.get<MerchantPayout[]>('/restaurants/my/payouts/history?limit=50'),
			api.get<CommissionEntry[]>('/restaurants/my/payouts/commissions?limit=50')
		]);

		const errors: string[] = [];

		if (sumRes.status === 'fulfilled' && sumRes.value.success && sumRes.value.data) {
			summary = sumRes.value.data;
		} else {
			const msg =
				sumRes.status === 'fulfilled'
					? sumRes.value.error || sumRes.value.message
					: undefined;
			errors.push(
				msg || (t('failed_to_load_summary'))
			);
		}

		if (histRes.status === 'fulfilled' && histRes.value.success && Array.isArray(histRes.value.data)) {
			payouts = histRes.value.data;
		} else if (histRes.status === 'fulfilled' && histRes.value.success) {
			payouts = [];
		} else {
			const msg =
				histRes.status === 'fulfilled'
					? histRes.value.error || histRes.value.message
					: undefined;
			errors.push(
				msg || (t('failed_to_load_payout_history'))
			);
		}

		if (commRes.status === 'fulfilled' && commRes.value.success && Array.isArray(commRes.value.data)) {
			commissions = commRes.value.data;
		} else if (commRes.status === 'fulfilled' && commRes.value.success) {
			commissions = [];
		} else {
			const msg =
				commRes.status === 'fulfilled'
					? commRes.value.error || commRes.value.message
					: undefined;
			errors.push(
				msg || (t('failed_to_load_commissions'))
			);
		}

		if (!hasInitializedMethod && (summary || payouts.length > 0)) {
			hasInitializedMethod = true;
			const saved = summary?.saved_payout_account;
			if (isValidMethod(saved?.default_method)) {
				selectedMethod = saved.default_method;
			} else if (saved?.bkash_number) {
				selectedMethod = 'bkash';
			} else if (saved?.nagad_number) {
				selectedMethod = 'nagad';
			} else if (saved?.rocket_number) {
				selectedMethod = 'rocket';
			} else if (saved?.bank_account_number) {
				selectedMethod = 'bank';
			} else if (payouts.length > 0 && isValidMethod(payouts[0].method)) {
				selectedMethod = payouts[0].method;
			}
			applySavedAccount(selectedMethod, false);
		}

		if (errors.length > 0) {
			loadError = errors.join(' • ');
		}

		loading = false;
		refreshing = false;
	}

	// CSV Export (UTF-8 BOM Blob for active tab)
	function exportCsv() {
		exportPayoutsCsv(activeTab, filteredPayouts, filteredCommissions);
	}

	// Client-side validation before opening confirmation modal
	function validateAndOpenReview(e?: SubmitEvent) {
		if (e) e.preventDefault();

		if (!Number.isFinite(parsedAmountTaka) || parsedAmountPaisa < minPayoutPaisa) {
			toast.error(
				t('ui_minimum_payout_amount_is', { p0: formatMoney(minPayoutPaisa) })
			);
			return;
		}

		if (parsedAmountPaisa > availableBalancePaisa) {
			toast.error(
				t('ui_insufficient_balance_maximum_available', { p0: formatMoney(availableBalancePaisa) })
			);
			return;
		}

		if (parsedAmountPaisa > dailyRemainingPaisa) {
			toast.error(
				t('ui_exceeds_daily_payout_limit_remaining', { p0: formatMoney(dailyRemainingPaisa) })
			);
			return;
		}

		if (selectedMethod === 'bkash' || selectedMethod === 'nagad') {
			const cleanNum = normalizeDigits(accountNumber).replace(/[\s-]/g, '');
			if (!/^01[3-9]\d{8}$/.test(cleanNum)) {
				toast.error(
					t('enter_a_valid_11digit_bd_mobile_number_eg_017xxxxx')
				);
				return;
			}
			accountNumber = cleanNum;
		} else if (selectedMethod === 'rocket') {
			const cleanNum = normalizeDigits(accountNumber).replace(/[\s-]/g, '');
			if (!/^01[3-9]\d{8,9}$/.test(cleanNum)) {
				toast.error(
					t('enter_a_valid_11_or_12digit_rocket_number')
				);
				return;
			}
			accountNumber = cleanNum;
		} else if (selectedMethod === 'bank') {
			if (!bankName.trim()) {
				toast.error(
					t('please_enter_your_bank_name')
				);
				return;
			}
			const cleanAcc = normalizeDigits(accountNumber).trim();
			if (cleanAcc.length < 6) {
				toast.error(
					t('enter_a_valid_bank_account_number_min_6_characters')
				);
				return;
			}
			accountNumber = cleanAcc;
			if (!accountName.trim()) {
				toast.error(
					t('please_enter_the_account_holder_name')
				);
				return;
			}
		}

		showConfirmModal = true;
	}

	async function submitPayout() {
		submitting = true;
		try {
			const payload = {
				amount: parsedAmountPaisa,
				method: selectedMethod,
				account_number: selectedMethod === 'wallet' ? '' : accountNumber.trim(),
				account_name: selectedMethod === 'wallet' ? '' : accountName.trim(),
				bank_name: selectedMethod === 'bank' ? bankName.trim() : '',
				save_account: selectedMethod !== 'wallet' ? saveAccount : false
			};

			const res = await api.post('/restaurants/my/payouts/request', payload);
			if (res.success) {
				const wasWallet = selectedMethod === 'wallet';
				const netLabel = formatMoney(estimatedNetPaisa);
				showConfirmModal = false;
				amountInput = '';
				if (wasWallet) {
					toast.success(
						t('ui_has_been_instantly_credited_to_your_kazi_w', { p0: netLabel })
					);
				} else {
					toast.success(
						t('ui_payout_request_submitted_successfully', { p0: netLabel })
					);
				}
				await loadAll(true);
			} else {
				toast.error(
					res.error ||
						res.message ||
						(t('payout_request_failed'))
				);
			}
		} catch (err) {
			toast.error(
				err instanceof ApiError && err.status > 0
					? err.message
					: t('server_connection_error')
			);
		} finally {
			submitting = false;
		}
	}

	async function confirmCancelPayout() {
		if (!cancelTarget) return;
		cancelling = true;
		try {
			const res = await api.post(`/restaurants/my/payouts/${cancelTarget.id}/cancel`, {});
			if (res.success) {
				const refundedAmt = formatMoney(cancelTarget.amount);
				cancelTarget = null;
				toast.success(
					t('ui_payout_cancelled_restored_to_your_availabl', { p0: refundedAmt })
				);
				await loadAll(true);
			} else {
				toast.error(
					res.error ||
						res.message ||
						(t('failed_to_cancel_payout'))
				);
			}
		} catch (err) {
			toast.error(
				err instanceof ApiError && err.status > 0
					? err.message
					: t('server_connection_error')
			);
		} finally {
			cancelling = false;
		}
	}

	async function copyReference(refId: string, rowId: string) {
		try {
			await navigator.clipboard.writeText(refId);
			copiedId = rowId;
			toast.success(
				t('ui_copied_trxid', { p0: refId })
			);
			setTimeout(() => {
				if (copiedId === rowId) copiedId = null;
			}, 1800);
		} catch {
			toast.error(t('failed_to_copy'));
		}
	}

	function closeModals() {
		if (submitting || cancelling) return;
		showConfirmModal = false;
		cancelTarget = null;
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape' && (showConfirmModal || cancelTarget)) {
			closeModals();
		}
	}

	onMount(() => {
		loadAll(false);
	});
</script>

<svelte:head>
	<title>{t('payouts_settlement')} | KAZI Merchant</title>
</svelte:head>
<svelte:window onkeydown={handleKeydown} />

<div class="space-y-6 max-w-6xl pb-10">
	<!-- Header -->
	<PayoutsHeader
		{loading}
		{refreshing}
		{activeTab}
		{loadAll}
		{exportCsv}
	/>

	<!-- Inline Error Retry Banner -->
	{#if loadError}
		<div
			role="alert"
			class="rounded-2xl border border-rose-200 dark:border-rose-500/30 bg-rose-50/90 dark:bg-rose-500/10 px-4 py-3 flex flex-col sm:flex-row sm:items-center justify-between gap-3"
		>
			<div class="flex items-start gap-2.5 text-xs text-rose-700 dark:text-rose-300">
				<AlertTriangle class="w-4 h-4 shrink-0 mt-0.5" />
				<div>
					<p class="font-bold">
						{t('some_payout_data_could_not_be_loaded')}
					</p>
					<p class="opacity-90 mt-0.5">{loadError}</p>
				</div>
			</div>
			<Button
				type="button"
				variant="outline"
				size="sm"
				onclick={() => loadAll(true)}
				disabled={refreshing}
				class="rounded-xl text-xs font-bold border-rose-300 dark:border-rose-500/40 text-rose-700 dark:text-rose-200 hover:bg-rose-100 dark:hover:bg-rose-500/20 shrink-0 cursor-pointer"
			>
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {refreshing ? 'animate-spin' : ''}" />
				<span>{t('pm_retry')}</span>
			</Button>
		</div>
	{/if}

	{#if loading}
		<!-- Loading Skeletons -->
		<div class="grid grid-cols-2 lg:grid-cols-5 gap-3.5">
			{#each [1, 2, 3, 4, 5] as idx (idx)}
				<div
					class="h-36 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 animate-pulse {idx === 1 ? 'col-span-2 lg:col-span-1' : ''}"
				>
					<div class="h-3 w-24 bg-slate-200 dark:bg-slate-800 rounded mb-3"></div>
					<div class="h-7 w-28 bg-slate-200 dark:bg-slate-800 rounded mb-4"></div>
					<div class="h-2.5 w-full bg-slate-200 dark:bg-slate-800 rounded"></div>
				</div>
			{/each}
		</div>
		<div
			class="h-96 rounded-3xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 animate-pulse"
		>
			<div class="h-5 w-48 bg-slate-200 dark:bg-slate-800 rounded mb-6"></div>
			<div class="grid grid-cols-2 sm:grid-cols-5 gap-3 mb-6">
				{#each [1, 2, 3, 4, 5] as m (m)}
					<div class="h-20 rounded-2xl bg-slate-200 dark:bg-slate-800"></div>
				{/each}
			</div>
			<div class="h-28 rounded-2xl bg-slate-200 dark:bg-slate-800"></div>
		</div>
	{:else}
		<!-- 5 KPI Summary Cards -->
		<PayoutKpiCards
			{summary}
			{availableBalancePaisa}
			{pendingPayoutsPaisa}
			{totalPaidOutPaisa}
			{totalFeesPaidPaisa}
			{thisMonthRevenuePaisa}
			{thisMonthCommissionPaisa}
			{commissionRate}
			{walletBalancePaisa}
			{maxDailyPayoutPaisa}
			{todayPayoutsPaisa}
			{dailyProgressPct}
			{pendingCount}
		/>

		<PayoutReserveInfo {summary} />

		<!-- Smart Method-Aware Payout Request Form + Live Fee Calculator -->
		<form
			onsubmit={validateAndOpenReview}
			class="rounded-3xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 sm:p-6 shadow-xs space-y-6"
		>
			<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
				<div>
					<h2 class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
						<span>{t('new_payout_request')}</span>
					</h2>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
						{t('choose_your_payout_channel_enter_the_amount_and_re')}
					</p>
				</div>
				<span
					class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-slate-100 dark:bg-slate-800 text-[11px] font-bold text-slate-600 dark:text-slate-300 self-start sm:self-auto"
				>
					<ShieldCheck class="w-3.5 h-3.5 text-emerald-500" />
					<span>
						{t('ui_min_4', { p0: formatMoney(minPayoutPaisa) })}
					</span>
				</span>
			</div>

			<!-- Step 1: Payment Method Radio Group -->
			<PayoutMethodPicker {selectedMethod} {selectMethod} {mfsFeePercent} />

			<!-- Step 2: Amount + Presets + Live Fee & Net Preview Strip -->
			<PayoutAmountFields
				{payouts}
				{selectedMethod}
				bind:amountInput
				bind:accountNumber
				bind:accountName
				bind:bankName
				bind:saveAccount
				{submitting}
				{availableBalancePaisa}
				{walletBalancePaisa}
				{minPayoutPaisa}
				{activeMethodConfig}
				{parsedAmountPaisa}
				{activeFeePercent}
				{estimatedFeePaisa}
				{estimatedNetPaisa}
				{projectedWalletBalancePaisa}
				{amountFeedback}
				{savedForSelected}
				{applySavedAccount}
				{setAmountFromTaka}
				{setPercentageAmount}
			/>
		</form>

		<!-- 2-Tab History & Commission Ledger -->
		<div
			class="rounded-3xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden shadow-xs"
		>
			<!-- Tab Header Bar -->
			<PayoutTabsHeader {payouts} {commissions} bind:activeTab />

			{#if activeTab === 'history' || activeTab === 'commission'}
				<div class="px-5 py-3 border-b border-slate-100 dark:border-slate-800/80">
					<SearchToolbar
						bind:value={searchQuery}
						placeholder={activeTab === 'history'
							? 'Search by TrxID, account number, method, or status...'
							: 'Search by order number, payment method, or status...'}
						compact
						resultCount={activeTab === 'history' ? filteredPayouts.length : filteredCommissions.length}
						totalCount={activeTab === 'history' ? statusFilteredPayouts.length : commissions.length}
					/>
				</div>
			{/if}

			{#if activeTab === 'history'}
				{#if searchQuery.trim().length > 0 && filteredPayouts.length === 0}
					<div class="p-12 text-center space-y-3">
						<div class="w-12 h-12 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-400 flex items-center justify-center mx-auto">
							<History class="w-6 h-6" />
						</div>
						<p class="text-sm font-bold text-slate-700 dark:text-slate-200">
							No payout records match your search
						</p>
						<p class="text-xs text-slate-500 dark:text-slate-400">
							Try searching by another reference ID, account number, method, or status.
						</p>
						<Button
							type="button"
							variant="outline"
							size="sm"
							onclick={() => (searchQuery = '')}
							class="rounded-xl text-xs cursor-pointer"
						>
							Clear search
						</Button>
					</div>
				{:else}
					<PayoutHistoryTab
						{payouts}
						bind:statusFilter
						{copiedId}
						bind:cancelTarget
						{historyCounts}
						{filterTabs}
						{filteredPayouts}
						{copyReference}
					/>
				{/if}
			{:else if activeTab === 'rates'}
				<CommissionRatesTab />
			{:else if activeTab === 'statement'}
				<PayoutStatement />
			{:else}
				{#if searchQuery.trim().length > 0 && filteredCommissions.length === 0}
					<div class="p-12 text-center space-y-3">
						<div class="w-12 h-12 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-400 flex items-center justify-center mx-auto">
							<Calculator class="w-6 h-6" />
						</div>
						<p class="text-sm font-bold text-slate-700 dark:text-slate-200">
							No commission entries match your search
						</p>
						<p class="text-xs text-slate-500 dark:text-slate-400">
							Try another order number, payment method, or status.
						</p>
						<Button
							type="button"
							variant="outline"
							size="sm"
							onclick={() => (searchQuery = '')}
							class="rounded-xl text-xs cursor-pointer"
						>
							Clear search
						</Button>
					</div>
				{:else}
					<CommissionLedgerTab {payouts} commissions={filteredCommissions} {commissionTotals} />
				{/if}
			{/if}
		</div>
	{/if}
</div>

<!-- Confirmation Review Modal -->
<PayoutReviewModal
	{payouts}
	{selectedMethod}
	{accountNumber}
	{accountName}
	{bankName}
	{saveAccount}
	{showConfirmModal}
	{submitting}
	{walletBalancePaisa}
	{activeMethodConfig}
	{parsedAmountPaisa}
	{activeFeePercent}
	{estimatedFeePaisa}
	{estimatedNetPaisa}
	{projectedWalletBalancePaisa}
	{submitPayout}
	{closeModals}
/>

<!-- Cancel Pending Payout Confirmation Modal -->
<CancelPayoutModal {cancelTarget} {cancelling} {confirmCancelPayout} {closeModals} />
