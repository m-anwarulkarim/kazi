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
	import PayoutReviewModal from './_components/PayoutReviewModal.svelte';
	import CancelPayoutModal from './_components/CancelPayoutModal.svelte';
	import { onMount } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import PayoutStatement from '$lib/components/merchant/payout-statement.svelte';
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
	let activeTab = $state<'history' | 'commission' | 'statement'>('history');
	let statusFilter = $state<HistoryFilter>('all');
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
					text: i18n.isBangla
						? `সর্বনিম্ন ${formatMoney(minPayoutPaisa)} • দৈনিক বাকি ${formatMoney(dailyRemainingPaisa)}`
						: `Min ${formatMoney(minPayoutPaisa)} • Daily remaining ${formatMoney(dailyRemainingPaisa)}`
				};
			}
			if (!Number.isFinite(parsedAmountTaka) || parsedAmountPaisa <= 0) {
				return {
					tone: 'error',
					text: i18n.isBangla ? 'সঠিক সংখ্যা লিখুন' : 'Please enter a valid number'
				};
			}
			if (parsedAmountPaisa < minPayoutPaisa) {
				return {
					tone: 'error',
					text: i18n.isBangla
						? `সর্বনিম্ন উত্তোলনের পরিমাণ ${formatMoney(minPayoutPaisa)}`
						: `Minimum payout amount is ${formatMoney(minPayoutPaisa)}`
				};
			}
			if (parsedAmountPaisa > availableBalancePaisa) {
				return {
					tone: 'error',
					text: i18n.isBangla
						? `উত্তোলনযোগ্য ব্যালেন্স (${formatMoney(availableBalancePaisa)}) অতিক্রম করেছে`
						: `Exceeds available balance (${formatMoney(availableBalancePaisa)})`
				};
			}
			if (parsedAmountPaisa > dailyRemainingPaisa) {
				return {
					tone: 'warn',
					text: i18n.isBangla
						? `আজকের দৈনিক সীমা অতিক্রম করেছে (বাকি: ${formatMoney(dailyRemainingPaisa)})`
						: `Exceeds today's daily limit (Remaining: ${formatMoney(dailyRemainingPaisa)})`
				};
			}
			return {
				tone: 'ok',
				text: i18n.isBangla
					? `প্রসেসিং ফি: ${estimatedFeePaisa > 0 ? formatMoney(estimatedFeePaisa) : '৳০'} • নেট প্রাপ্য: ${formatMoney(estimatedNetPaisa)}`
					: `Processing fee: ${estimatedFeePaisa > 0 ? formatMoney(estimatedFeePaisa) : '৳0'} • Net receivable: ${formatMoney(estimatedNetPaisa)}`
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
						? i18n.isBangla
							? 'সেভড অ্যাকাউন্ট থেকে তথ্য পূরণ করা হয়েছে'
							: 'Filled from your saved payout account'
						: i18n.isBangla
							? 'সর্বশেষ পেআউট অ্যাকাউন্ট থেকে তথ্য পূরণ করা হয়েছে'
							: 'Filled from your most recent payout'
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
		{ key: 'all', label: i18n.isBangla ? 'সব' : 'All' },
		{ key: 'pending', label: i18n.isBangla ? 'অপেক্ষমান' : 'Pending' },
		{ key: 'processing', label: i18n.isBangla ? 'প্রসেসিং' : 'Processing' },
		{ key: 'completed', label: i18n.isBangla ? 'সম্পন্ন' : 'Completed' },
		{ key: 'failed_rejected', label: i18n.isBangla ? 'ব্যর্থ/রিজেক্ট' : 'Failed / Rejected' },
		{ key: 'cancelled', label: i18n.isBangla ? 'বাতিল' : 'Cancelled' }
	]);

	const filteredPayouts = $derived.by(() => {
		if (statusFilter === 'all') return payouts;
		if (statusFilter === 'failed_rejected') {
			return payouts.filter((p) => p.status === 'failed' || p.status === 'rejected');
		}
		return payouts.filter((p) => p.status === statusFilter);
	});

	// Commission ledger totals
	const commissionTotals = $derived.by(() => {
		let gross = 0;
		let commission = 0;
		let tax = 0;
		let net = 0;
		for (const c of commissions) {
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
				msg || (i18n.isBangla ? 'সামারি লোড হয়নি' : 'Failed to load summary')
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
				msg || (i18n.isBangla ? 'পেআউট হিস্টোরি লোড হয়নি' : 'Failed to load payout history')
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
				msg || (i18n.isBangla ? 'কমিশন ব্রেকডাউন লোড হয়নি' : 'Failed to load commissions')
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
		exportPayoutsCsv(activeTab, filteredPayouts, commissions);
	}

	// Client-side validation before opening confirmation modal
	function validateAndOpenReview(e?: SubmitEvent) {
		if (e) e.preventDefault();

		if (!Number.isFinite(parsedAmountTaka) || parsedAmountPaisa < minPayoutPaisa) {
			toast.error(
				i18n.isBangla
					? `সর্বনিম্ন উত্তোলনের পরিমাণ ${formatMoney(minPayoutPaisa)}`
					: `Minimum payout amount is ${formatMoney(minPayoutPaisa)}`
			);
			return;
		}

		if (parsedAmountPaisa > availableBalancePaisa) {
			toast.error(
				i18n.isBangla
					? `অপর্যাপ্ত ব্যালেন্স! সর্বোচ্চ উত্তোলনযোগ্য: ${formatMoney(availableBalancePaisa)}`
					: `Insufficient balance! Maximum available: ${formatMoney(availableBalancePaisa)}`
			);
			return;
		}

		if (parsedAmountPaisa > dailyRemainingPaisa) {
			toast.error(
				i18n.isBangla
					? `আজকের দৈনিক সীমা অতিক্রম করেছে (বাকি: ${formatMoney(dailyRemainingPaisa)})`
					: `Exceeds daily payout limit (Remaining: ${formatMoney(dailyRemainingPaisa)})`
			);
			return;
		}

		if (selectedMethod === 'bkash' || selectedMethod === 'nagad') {
			const cleanNum = normalizeDigits(accountNumber).replace(/[\s-]/g, '');
			if (!/^01[3-9]\d{8}$/.test(cleanNum)) {
				toast.error(
					i18n.isBangla
						? 'সঠিক ১১ ডিজিটের বাংলাদেশি মোবাইল নম্বর দিন (যেমন: 017XXXXXXXX)'
						: 'Enter a valid 11-digit BD mobile number (e.g. 017XXXXXXXX)'
				);
				return;
			}
			accountNumber = cleanNum;
		} else if (selectedMethod === 'rocket') {
			const cleanNum = normalizeDigits(accountNumber).replace(/[\s-]/g, '');
			if (!/^01[3-9]\d{8,9}$/.test(cleanNum)) {
				toast.error(
					i18n.isBangla
						? 'সঠিক ১১ বা ১২ ডিজিটের রকেট নম্বর দিন (যেমন: 017XXXXXXXXX)'
						: 'Enter a valid 11 or 12-digit Rocket number'
				);
				return;
			}
			accountNumber = cleanNum;
		} else if (selectedMethod === 'bank') {
			if (!bankName.trim()) {
				toast.error(
					i18n.isBangla ? 'ব্যাংকের নাম লিখুন' : 'Please enter your bank name'
				);
				return;
			}
			const cleanAcc = normalizeDigits(accountNumber).trim();
			if (cleanAcc.length < 6) {
				toast.error(
					i18n.isBangla
						? 'সঠিক ব্যাংক অ্যাকাউন্ট নম্বর দিন (কমপক্ষে ৬ অক্ষর)'
						: 'Enter a valid bank account number (min 6 characters)'
				);
				return;
			}
			accountNumber = cleanAcc;
			if (!accountName.trim()) {
				toast.error(
					i18n.isBangla
						? 'অ্যাকাউন্ট হোল্ডারের নাম লিখুন'
						: 'Please enter the account holder name'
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
						i18n.isBangla
							? `${netLabel} তাৎক্ষণিকভাবে আপনার কাজী ওয়ালেটে যুক্ত হয়েছে!`
							: `${netLabel} has been instantly credited to your KAZI Wallet!`
					);
				} else {
					toast.success(
						i18n.isBangla
							? `${netLabel} পেআউট অনুরোধ সফলভাবে জমা হয়েছে!`
							: `${netLabel} payout request submitted successfully!`
					);
				}
				await loadAll(true);
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'পেআউট অনুরোধ ব্যর্থ হয়েছে' : 'Payout request failed')
				);
			}
		} catch (err) {
			toast.error(
				err instanceof ApiError && err.status > 0
					? err.message
					: i18n.isBangla
						? 'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে'
						: 'Server connection error'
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
					i18n.isBangla
						? `পেআউট বাতিল হয়েছে — ${refundedAmt} উত্তোলনযোগ্য ব্যালেন্সে ফেরত এসেছে`
						: `Payout cancelled — ${refundedAmt} restored to your available balance`
				);
				await loadAll(true);
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'বাতিল করতে সমস্যা হয়েছে' : 'Failed to cancel payout')
				);
			}
		} catch (err) {
			toast.error(
				err instanceof ApiError && err.status > 0
					? err.message
					: i18n.isBangla
						? 'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে'
						: 'Server connection error'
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
				i18n.isBangla ? `TrxID কপি হয়েছে: ${refId}` : `Copied TrxID: ${refId}`
			);
			setTimeout(() => {
				if (copiedId === rowId) copiedId = null;
			}, 1800);
		} catch {
			toast.error(i18n.isBangla ? 'কপি করা যায়নি' : 'Failed to copy');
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
	<title>{i18n.isBangla ? 'পেআউট ও সেটলমেন্ট' : 'Payouts & Settlement'} | KAZI Merchant</title>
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
						{i18n.isBangla
							? 'কিছু তথ্য লোড করতে সমস্যা হয়েছে'
							: 'Some payout data could not be loaded'}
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
				<span>{i18n.isBangla ? 'পুনরায় চেষ্টা করুন' : 'Retry'}</span>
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
						<span>{i18n.isBangla ? 'নতুন উত্তোলন অনুরোধ' : 'New Payout Request'}</span>
					</h2>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
						{i18n.isBangla
							? 'পেমেন্ট মাধ্যম বেছে নিন, পরিমাণ লিখুন এবং লাইভ ফি ও নেট প্রাপ্য দেখে নিশ্চিত করুন'
							: 'Choose your payout channel, enter the amount, and review live fees before confirming'}
					</p>
				</div>
				<span
					class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-slate-100 dark:bg-slate-800 text-[11px] font-bold text-slate-600 dark:text-slate-300 self-start sm:self-auto"
				>
					<ShieldCheck class="w-3.5 h-3.5 text-emerald-500" />
					<span>
						{i18n.isBangla
							? `সর্বনিম্ন ${formatMoney(minPayoutPaisa)}`
							: `Min ${formatMoney(minPayoutPaisa)}`}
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

			{#if activeTab === 'history'}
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
			{:else if activeTab === 'statement'}
				<PayoutStatement />
			{:else}
				<CommissionLedgerTab {payouts} {commissions} {commissionTotals} />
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
